//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p39"
	"unsafe"
)

func Fn502(m *base.Module, l0 int32) int32 {
	Fn496(m, l0)
	return 0
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 34074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 24710
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, bi+98279, b)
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
	Fn1958(m, jN+34040, 1901, jN+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca + 34074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca + 24710
	m5 = m.G10
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, ca+98279, b+32)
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
	jn = j6 + 1003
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
	Fn1958(m, m4+34040, jo, jn)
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
	jW = Fn2256(m, l3, dB, b+64, ci, b+56, l2, bh, jV+34074, ci)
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
	jR = Fn2256(m, l3, dB, b+64, cf, b+56, l2, bh, jQ+34074, cf)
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
	lh = m.G64
	ah = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = m.G65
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
	Fn1958(m, fC+34040, F, fC+1003)
	a = m.M
	Fn1959(m, j, b+124, b+116, b+120)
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
	dy = mH + 1003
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
	Fn1958(m, dp+34040, bp, bq)
	a = m.M
	Fn1959(m, j, b+116, b+120, b+124)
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
	x = mV + 1003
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
	kf = m.G64
	ac = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = m.G65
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
	Fn1958(m, ej+34040, 1927, ej+1003)
	a = m.M
	Fn1959(m, j, b+124, b+120, b+116)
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
	x = kr + 1003
	y = 1929
	goto e
cr:
	ks = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j)+88))
	kt = m.G71
	aA = 0
	es = 1927
	if er != 0 {
		goto cs
	}
	w = aA
	x = ks + 1003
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
	bq = kd + 1003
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
	kv = Fn1976(m, ad, L)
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
	x = kA + 1003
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
	lt = m.G71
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
	lv = Fn1976(m, ai, S)
	a = m.M
	cX = lv
a7:
	if cX == 0 {
		V = F
		goto o
	}
ab:
	fY = m.G1
	Fn1958(m, fY+34040, F, fY+1003)
	a = m.M
	Fn1959(m, j, b+120, b+116, b+124)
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
	lS = m.G64
	ak = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = m.G65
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
	Fn1958(m, gs+34040, H, gs+1003)
	a = m.M
	Fn1959(m, aj, b+112, b+108, b+104)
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
	Fn1959(m, a2, b+92, b+96, b+100)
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
	Fn1910(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	Fn1910(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn1910(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	goto bg
dc:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	l8 = m.G71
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
	ma = Fn1976(m, am, U)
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
	Fn1958(m, bJ+34040, H, bJ+1003)
	a = m.M
	Fn1959(m, aj, b+104, b+108, b+112)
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
	gI = Fn1978(m, df)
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
	Fn1910(m, my)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	mz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1910(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	mA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn1910(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	mB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1960(m, aj, mB, mC, mD)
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
		dy = mI + 1003
		dz = V
		goto aP
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iu
	mJ = m.G1
	iv = mJ + 1003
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
	iC = mP + 1003
dX:
	w = iB
	x = iC
	y = 1934
	goto e
br:
	dr = Fn1978(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr
	mQ = m.G1
	if dr != 0 {
		at = dr
		goto b7
	}
	iB = aA
	iC = mQ + 1003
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
	x = m0 + 1003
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
	Fn1910(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1910(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	Fn1960(m, j, A, ab, B)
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
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gh, b, be, gi, aD, ca, bf, cb, bg, cc, bh, cd, bi, ce, gj, gk int32
	var bj, cf, bk, cg, bl, ch, bm, ci, aE, gl, gm, gn, gp, gq, cj, ck int32
	var bn, cl, bo, gr, cm, cn, bp, P, Q, gs, gt, gu, gv, co, cp, cq int32
	var e, d, c, i, cr, cs, bq, gw, gx, h, ct, cu, gy, cv, r, gz int32
	var br, u, gA, cw, af, cx, aF, cy, gB, R, S, E, cz, gC, gD, T int32
	var cA, cB, gE, cC, cD, cE, gF, gG, gH, cF, ag, cG, cH, gI, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, bs, cQ, cR, aG, cS, gJ, f, gK, F, gL int32
	var n, gM, gN, gO, ah, bt, bu, cT, cU, bv, bw, cV, bx, gP, by, cW int32
	var gQ, cX, bz, cY, bA, bB, cZ, c0, bC, c1, gR, j, aH, gS, gT, c2 int32
	var c3, c4, gU, gV, bD, aI, c5, c6, gW, c7, c8, c9, gX, da, gY, db int32
	var gZ, g0, U, g1, g2, g3, G, dc, dd, de, df, g4, aJ, dg, dh, di int32
	var g5, bE, g6, ai, dj, dk, g7, g8, g9, ha, hb, dl, dm, hc, g, hd int32
	var H, he, o, hf, hg, hh, aj, bF, bG, dn, do, bH, bI, dp, bJ, hi int32
	var bK, dq, hj, dr, bL, ds, bM, bN, dt, du, bO, dv, hk, k, aK, hl int32
	var hm, dw, dx, dy, V, aL, aM, hn, ho, aN, dz, dA, dB, dC, dD, dE int32
	var aO, hp, hq, dF, hr, dG, bP, bQ, bR, I, v, hs, dH, ht, hu, hv int32
	var hw, hx, bS, hy, dI, bT, dJ, hz, dK, bU, dL, hA, hB, bV, hC, l int32
	var dM, dN, hD, hE, aP, dO, dP, dQ, dR, dS, dT, hF, dU, dV, dW, hG int32
	var dX, aQ, dY, dZ, hH, hI, hJ, hK, hL, hM, W, hN, ak, al, am, bW int32
	var bX, bY, bZ, d0, d1, d2, d3, d4, d5, aR, d6, d7, d8, d9, ea, eb int32
	var ec, ed, s, hO, ee, hP, ef, hQ, hR, p, hS, b0, eg, eh, ei, hT int32
	var ej, hU, ek, hV, hW, J, hX, el, hY, hZ, b1, b2, em, en, eo, ep int32
	var eq, er, K, X, h0, L, es, an, et, eu, ev, ew, ex, ey, ez, eA int32
	var b3, eB, eC, eD, h1, h2, h3, aS, eE, eF, eG, eH, h4, b4, eI, eJ int32
	var h5, eK, h6, h7, h8, h9, ia, ao, eL, ap, aq, eM, aT, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, w, x, y, z, A, B int32
	var C, D, e0, aU, ib, aV, aW, e1, e2, e3, e4, e5, e6, ar, N, aX int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aY, fk, fl int32
	var fm, aZ, fn, fo, fp, t, ic, fq, id, fr, fs, ft, b5, fu, as, fv int32
	var b6, fw, Y, b7, Z, ie, fx, ig, fy, fz, fA, a0, fB, fC, fD, fE int32
	var fF, fG, aa, a1, a2, ih, ii, a3, fH, fI, fJ, fK, fL, fM, O, ij int32
	var a4, fN, ik, fO, il, im, at, au, av, aw, ax, ay, in, ab, io, fP int32
	var ip, fQ, fR, b8, fS, b9, ac, az, q, ad, ae, fT, fU, fV, fW, fX int32
	var fY, a5, fZ, f0, a6, f1, f2, a7, f3, f4, a8, f5, f6, aA, a9, iq int32
	var ir, is, ba, f7, f8, bb, f9, ga, bc, gb, gc, bd, gd, ge, gf, aB int32
	var aC int32
	var gg, it, iu int64
	_, _, _, _ = gn, ho, ii, is
	gh = m.G0
	b = gh - 160
	m.G0 = b
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
	be = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gi
	it = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iu
	if l3 == 0 {
		goto ab
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto ab
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 15054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 24710
	gl = m.G10
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, aE+98279, b)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		goto m
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ga
	if ga != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bc == 0 {
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gb {
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gc
	if gc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gd {
		goto o
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ge
	if ge != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	gf = m.G1
	Fn3792(m, gf+15008, 651, gf+969)
	a = m.M
	aB = b
	aC = 0
g:
	m.G0 = aB + 160
	return aC
e:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba == 0 {
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f7 {
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f8
	if f8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 15054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 24710
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, a9+98279, b+32)
	a = m.M
	goto e
aV:
	aA = Q + 2
	goto c
aW:
	aA = Q + 3
	goto c
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
aY:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	h = m.Env.PyObject_VectorcallMethod(m, gx, b+80, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gy = m.G1
	if h != 0 {
		goto aZ
	}
	at = bq
	au = c
	av = b
	aw = h
	ax = 652
	ay = gy + 969
i:
	in = m.G1
	Fn3792(m, in+15008, ax, ay)
	a = m.M
	ac = at
	az = au
	q = av
	ad = 0
	ae = aw
ag:
	if ae == 0 {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fT {
		goto p
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fU
	if fU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if ac == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	fX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fX {
		goto ah
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fY
	if fY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if a5 == 0 {
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fZ {
		goto r
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f0
	if f0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if a6 == 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f1 {
		goto s
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f2
	if f2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if a7 == 0 {
		goto t
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto t
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4
	if f4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if a8 == 0 {
		aB = q
		aC = ad
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		aB = q
		aC = ad
		goto g
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		aB = q
		aC = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aB = q
	aC = ad
	goto g
ai:
	cj = 0
	ck = (cj - l2) & 3
	if ck == cj {
		bp = l2
		goto a0
	}
	bn = b + 64 + l2<<2
	cl = ck
	bo = l2
a1:
	gr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gr == 0 {
		aA = bo
		goto c
	}
	cm = bo + 1
	cn = cl + -1
	if cn != 0 {
		bn = bn + 4
		cl = cn
		bo = cm
		goto a1
	}
	bp = cm
a0:
	if uint32(l2+-1) < 3 {
		goto h
	}
	P = b + 64 + bp<<2
	Q = bp
a2:
	gs = *(*int32)(unsafe.Add(a, uint32(P)))
	if gs == 0 {
		aA = Q
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if gt != 0 {
		goto a3
	}
	aA = Q + 1
	goto c
aS:
	gp = m.G1
	gq = Fn3958(m, l3, ca, b+80, b+64, l2, aD, gp+15054)
	a = m.M
	if gq < 0 {
		goto e
	}
	goto ai
ab:
	if l2 != 4 {
		goto aU
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cf {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cf + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cg + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ci {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ci + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto h
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	gj = m.G1
	gk = Fn3958(m, l3, ca, b+80, b+64, l2, aD, gj+15054)
	a = m.M
	if gk < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto ai
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	goto ac
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cc + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	goto ad
aT:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cb + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	goto ae
a3:
	gu = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gu == 0 {
		goto aV
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if gv == 0 {
		goto aW
	}
	co = 4
	cp = Q + co
	if cp != co {
		P = P + 16
		Q = cp
		goto a2
	}
	goto h
d:
	io = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < fP {
		goto bc
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = fP + 1
bc:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fQ {
		goto aj
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fR
	if fR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	b8 = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if fS <= 1073741823 {
		goto bd
	}
	ac = ab
	az = b8
	q = b
	ad = b8
	ae = h
	goto ag
aZ:
	if h != 0 {
		goto be
	}
	cv = 652
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(r)+92))
	br = gz
bg:
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	if u == 0 {
		goto bh
	}
	gA = m.G5
	if u != gA {
		goto bi
	}
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cw != 0 {
		br = cw
		goto bg
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = af
	R = af
	S = af
	E = af
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = m.Env.PyObject_VectorcallMethod(m, gD, b+80, int32(-2147483646), int32(0))
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	gE = m.G1
	if T == 0 {
		goto bl
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
bm:
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gF
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cF = 0
	ag = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483646), cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto am
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gI = m.G1
	if ag != 0 {
		goto bn
	}
	ak = cF
	al = 670
	am = gI + 969
j:
	bW = ak
	bX = al
	bY = am
	bZ = 0
an:
	d0 = bW
	d1 = bX
	d2 = bY
	d3 = bZ
	d4 = 0
bo:
	d5 = 0
	d6 = d5
	d7 = d0
	d8 = d1
	d9 = d2
	ea = d3
	eb = d4
	ec = d5
bp:
	w = 0
	x = d6
	y = d7
	z = d8
	A = d9
	B = ea
	C = eb
	D = ec
k:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(e0)))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ib
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aU == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aW == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == N {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e9
	if y == e9 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fc {
		goto z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fd
	if fd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto A
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fg {
		goto B
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fh
	if fh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto C
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aZ == fm {
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto E
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
E:
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	t = *(*int32)(unsafe.Add(a, uint32(fp)))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ic
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	if t == fq {
		goto bq
	}
	id = m.G5
	if t != id {
		goto br
	}
bq:
	fr = 0
	if t == fr {
		goto F
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		goto F
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	fw = 0
	Y = fw
	b7 = fr
	Z = fw
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn3793(m, ar, b+140, b+144, b+148)
	a = m.M
	ie = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < fx {
		goto bt
	}
	ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(ig))) = fx + 1
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b7
	if a0 == 0 {
		goto G
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fB {
		goto G
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fC
	if fC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	if Z == 0 {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if Y == 0 {
		goto I
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fF {
		goto I
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a2 == 0 {
		goto ap
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if ih == aa {
		goto ap
	}
	ii = m.Env.PyException_SetTraceback(m, a2, aa)
	a = m.M
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = a2
	if a3 == 0 {
		goto J
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fH {
		goto J
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fI
	if fI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto K
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fK
	if fK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	if aa == 0 {
		goto L
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	ij = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 == O {
		at = w
		au = ij
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a4)))
	ik = m.G5
	if 1073741823 < fN {
		at = w
		au = ik
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fO
	il = m.G5
	if fO != 0 {
		at = w
		au = il
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	im = m.G5
	at = w
	au = im
	av = b
	aw = h
	ax = z
	ay = A
	goto i
be:
	cv = 0
	goto bf
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cx + 1
bu:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bv:
	gB = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	R = u
	S = aF
	E = gB
	goto bj
aq:
	eZ = 0
	w = G
	x = eZ
	y = eU
	z = eV
	A = eW
	B = eX
	C = eY
	D = eZ
	goto k
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eN
	if aT == eN {
		goto M
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eO {
		goto M
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eP
	if eP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if ap == 0 {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if aq == 0 {
		ab = ao
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eS {
		ab = ao
		goto d
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eT
	if eT != 0 {
		ab = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ab = ao
	goto d
O:
	hO = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[26])))
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ef == 0 {
		goto bw
	}
	hQ = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, s, ee)
	a = m.M
	p = hQ
bx:
	hS = m.G1
	b0 = 664
	if p != 0 {
		goto by
	}
	eg = 0
	w = G
	x = s
	y = eg
	z = b0
	A = hS + 969
	B = c
	C = aJ
	D = eg
	goto k
as:
	eU = 0
	eV = 664
	eW = ed
	eX = c
	eY = aJ
	goto aq
at:
	aR = 0
	d6 = aR
	d7 = bP
	d8 = bQ
	d9 = bR
	ea = aR
	eb = aR
	ec = aR
	goto bp
bl:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	cS = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cS == aG {
		f = aG
		goto bz
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f = gJ
bz:
	gK = m.G77
	F = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = m.G76
	if f == F {
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(gL)))
	if f == n {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto au
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gO&64 == 0 {
		goto au
	}
	if F == 0 {
		goto bA
	}
	ah = 1
	if f == F {
		j = ah
		goto a
	}
	if f == n {
		j = ah
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bt != 0 {
		goto bB
	}
	bu = f
bC:
	if bu == 0 {
		goto bD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if cT != F {
		bu = cT
		goto bC
	}
	j = ah
a:
	aH = j
Q:
	c2 = aH
bE:
	if c2 == 0 {
		goto bF
	}
P:
	c3 = m.G1
	Fn3792(m, c3+15008, 654, c3+969)
	a = m.M
	Fn3793(m, r, b+156, b+152, b+136)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bD = 0
	aI = m.Env.PyObject_VectorcallMethod(m, gV, b+80, int32(-2147483646), bD)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto av
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	gW = m.G1
	if aI != 0 {
		goto bH
	}
	bW = 0
	bX = 660
	bY = gW + 969
	bZ = bD
	goto an
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto aw
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	if S == cK {
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto R
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN
	if R == cN {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	if E == bs {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ab = bs
	goto d
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if dm != 0 {
		goto bI
	}
	g = 0
bJ:
	hd = m.G64
	H = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = m.G65
	if g == H {
		goto U
	}
	o = *(*int32)(unsafe.Add(a, uint32(he)))
	if g == o {
		goto U
	}
	hf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if -1 < hg {
		goto ax
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hh&64 == 0 {
		goto ax
	}
	if H == 0 {
		goto bK
	}
	aj = 1
	if g == H {
		k = aj
		goto b
	}
	if g == o {
		k = aj
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bF != 0 {
		goto bL
	}
	bG = g
bM:
	if bG == 0 {
		goto bN
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if dn != H {
		bG = dn
		goto bM
	}
	k = aj
b:
	aK = k
V:
	dw = aK
bO:
	if dw == 0 {
		goto bP
	}
U:
	dx = m.G1
	Fn3792(m, dx+15008, 654, dx+969)
	a = m.M
	Fn3793(m, r, b+136, b+152, b+156)
	a = m.M
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aM == 0 {
		goto ay
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if hn == V {
		goto ay
	}
	ho = m.Env.PyException_SetTraceback(m, aM, V)
	a = m.M
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(dy)+88))
	*(*int32)(unsafe.Add(a, uint32(dy)+88)) = aM
	if aN == 0 {
		goto W
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto W
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	hp = m.G1
	ak = aO
	al = 666
	am = hp + 969
	goto j
au:
	gS = m.Env.PyErr_GivenExceptionMatches(m, f, F)
	a = m.M
	if gS != 0 {
		goto P
	}
	gT = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	c2 = gT
	goto bE
bA:
	cX = 1
	if f == n {
		j = cX
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bz == 0 {
		goto bQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= cY {
		goto bR
	}
	aH = 0
	goto Q
bD:
	gP = m.G14
	if F == gP {
		j = ah
		goto a
	}
	by = f
bS:
	if by == 0 {
		goto bT
	}
	cW = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if cW != n {
		by = cW
		goto bS
	}
	j = ah
	goto a
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= cU) {
		aH = 0
		goto Q
	}
	bv = bt + 16
	bw = cU + -1
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(cV == F) | base.B2i32(cV == n)
	if bx != 0 {
		j = bx
		goto a
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto bU
	}
	j = bx
	goto a
bT:
	gQ = m.G14
	aH = base.B2i32(n == gQ)
	goto Q
bQ:
	bC = f
bV:
	if bC == 0 {
		goto bW
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if c1 != n {
		bC = c1
		goto bV
	}
	j = cX
	goto a
bR:
	bA = bz + 16
	bB = cY + -1
bX:
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	c0 = base.B2i32(cZ == n)
	if cZ == n {
		j = c0
		goto a
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto bX
	}
	j = c0
	goto a
bW:
	gR = m.G14
	j = base.B2i32(n == gR)
	goto a
bH:
	c7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + 1
bY:
	gX = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[28])))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if db == 0 {
		goto bZ
	}
	gZ = m.T0[db].(func(*base.Module, int32, int32) int32)(m, d, da)
	a = m.M
	U = gZ
b0:
	g1 = m.G1
	if U != 0 {
		goto b1
	}
	bW = d
	bX = 662
	bY = g1 + 969
	bZ = bD
	goto an
bZ:
	g0 = m.Env.PyObject_GetAttr(m, d, da)
	a = m.M
	U = g0
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	G = m.Env.PyObject_VectorcallMethod(m, g3, b+80, int32(-2147483642), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto aB
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	g4 = m.G1
	aJ = 0
	if G == 0 {
		dg = 0
		d0 = dg
		d1 = 661
		d2 = g4 + 969
		d3 = dg
		d4 = aJ
		goto bo
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
b2:
	di = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[30])))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[31])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bE, g6)
	a = m.M
	if ai == 0 {
		goto b3
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		s = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj + 1
	s = ai
	goto O
b3:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aC
	}
	g7 = m.G1
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dk, g9)
	a = m.M
	if ha != 0 {
		goto b4
	}
	ed = g7 + 969
	goto as
aC:
	hb = m.G1
	dl = Fn3813(m, bE)
	a = m.M
	if dl != 0 {
		s = dl
		goto O
	}
	ed = hb + 969
	goto as
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bI:
	hc = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	g = hc
	goto bJ
bP:
	hq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(r)+88))
	hr = m.G71
	dG = 654
	bP = 0
	if dF != 0 {
		goto b5
	}
	ak = bP
	al = dG
	am = hq + 969
	goto j
ax:
	hl = m.Env.PyErr_GivenExceptionMatches(m, g, H)
	a = m.M
	if hl != 0 {
		goto U
	}
	hm = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	dw = hm
	goto bO
bK:
	dr = 1
	if g == o {
		k = dr
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bL == 0 {
		goto b6
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if 1 <= ds {
		goto b7
	}
	aK = 0
	goto V
bN:
	hi = m.G14
	if H == hi {
		k = aj
		goto b
	}
	bK = g
b8:
	if bK == 0 {
		goto b9
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dq != o {
		bK = dq
		goto b8
	}
	k = aj
	goto b
bL:
	do = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if !(1 <= do) {
		aK = 0
		goto V
	}
	bH = bF + 16
	bI = do + -1
ca:
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = base.B2i32(dp == H) | base.B2i32(dp == o)
	if bJ != 0 {
		k = bJ
		goto b
	}
	if bI != 0 {
		bH = bH + 4
		bI = bI + -1
		goto ca
	}
	k = bJ
	goto b
b9:
	hj = m.G14
	aK = base.B2i32(o == hj)
	goto V
b6:
	bO = g
cb:
	if bO == 0 {
		goto cc
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if dv != o {
		bO = dv
		goto cb
	}
	k = dr
	goto b
b7:
	bM = bL + 16
	bN = ds + -1
cd:
	dt = *(*int32)(unsafe.Add(a, uint32(bM)))
	du = base.B2i32(dt == o)
	if dt == o {
		k = du
		goto b
	}
	if bN != 0 {
		bM = bM + 4
		bN = bN + -1
		goto cd
	}
	k = du
	goto b
cc:
	hk = m.G14
	k = base.B2i32(o == hk)
	goto b
b5:
	if T != 0 {
		goto ce
	}
	bQ = 654
cf:
	if T != 0 {
		goto cg
	}
	bR = gE + 969
ch:
	I = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	v = *(*int32)(unsafe.Add(a, uint32(hr)))
	if I == v {
		goto Z
	}
	hs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if dH&67108864 == 0 {
		goto ci
	}
	ht = Fn3811(m, I, v)
	a = m.M
	bV = ht
aD:
	if bV == 0 {
		goto at
	}
Z:
	hC = m.G1
	Fn3792(m, hC+15008, bQ, bR)
	a = m.M
	Fn3793(m, r, b+156, b+152, b+136)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dM + 1
cj:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, hE, b+80, int32(-2147483646), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aE
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	if aP == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dQ {
		goto aF
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dR
	if dR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto aG
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, hF)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto aH
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3770(m, hG)
	a = m.M
	ao = dU
	eL = R
	ap = S
	aq = E
	goto ar
ce:
	bQ = cv
	goto cf
cg:
	bR = 0
	goto ch
ci:
	hu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+84))
	if -1 < hv {
		goto l
	}
	if -1 < dH {
		goto l
	}
	hw = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if hw&1073741824 == 0 {
		goto l
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if hx&64 == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bS == 0 {
		goto cm
	}
	hy = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= dI {
		goto cn
	}
	ak = bP
	al = dG
	am = hy + 969
	goto j
l:
	hB = m.Env.PyErr_GivenExceptionMatches(m, I, v)
	a = m.M
	bV = hB
	goto aD
cm:
	bU = I
co:
	if bU == 0 {
		goto cp
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dL != v {
		bU = dL
		goto co
	}
	goto Z
cn:
	bT = bS + 16
	dJ = dI
cq:
	hz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if hz == v {
		goto Z
	}
	dK = dJ + -1
	if dK != 0 {
		bT = bT + 4
		dJ = dK
		goto cq
	}
	goto at
cp:
	hA = m.G14
	bV = base.B2i32(v == hA)
	goto aD
cl:
	dX = 0
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	Fn3987(m, aQ, b+120, b+116, b+112)
	a = m.M
	Fn3793(m, aQ, b+132, b+128, b+124)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto aI
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3794(m, aQ, hH, hI, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3838(m, aQ, hK, hL, hM)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	hN = m.G1
	ak = dX
	al = 668
	am = hN + 969
	goto j
bw:
	hR = m.Env.PyObject_GetAttr(m, s, ee)
	a = m.M
	p = hR
	goto bx
by:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	hT = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[33])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ek == 0 {
		goto cr
	}
	hV = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, d, ej)
	a = m.M
	J = hV
cs:
	hX = m.G1
	if J != 0 {
		goto ct
	}
	el = 0
	w = G
	x = el
	y = el
	z = b0
	A = hX + 969
	B = c
	C = aJ
	D = p
	goto k
cr:
	hW = m.Env.PyObject_GetAttr(m, d, ej)
	a = m.M
	J = hW
	goto cs
ct:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hZ = m.G43
	if hY == hZ {
		goto cu
	}
	eq = -2147483646
	er = b + 80 | 4
	K = 0
	X = p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	h0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[34])))
	if L == 0 {
		eB = J
		eC = K
		eD = X
		goto cw
	}
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = es + 1
cx:
	an = m.Env.PyObject_Vectorcall(m, X, er, eq, L)
	a = m.M
	if K == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	ev = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ev {
		goto aK
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto aL
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto aM
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aM:
	if an != 0 {
		goto cy
	}
	b3 = 0
	eB = b3
	eC = b3
	eD = b3
cw:
	h1 = m.G1
	w = G
	x = eB
	y = 0
	z = b0
	A = h1 + 969
	B = c
	C = eC
	D = eD
	goto k
cu:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < em {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = em + 1
cz:
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = en + 1
cA:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto aN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ep
	if ep != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	eq = 3
	er = b + 80
	K = b2
	X = b1
	goto cv
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, h3, b+80, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	h4 = m.G1
	if aS == 0 {
		b4 = 0
		eU = b4
		eV = 663
		eW = h4 + 969
		eX = b4
		eY = b4
		goto aq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto aQ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3770(m, h5)
	a = m.M
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eK
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3770(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eK
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3770(m, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ao = G
	eL = h9
	ap = ia
	aq = h8
	goto ar
br:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fu {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fu + 1
cB:
	as = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if as != 0 {
		goto cC
	}
	b6 = 0
aR:
	Y = b6
	b7 = t
	Z = b5
	goto bs
cC:
	fv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fv {
		b6 = as
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fv + 1
	b6 = as
	goto aR
bd:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = fS + 1
	ac = ab
	az = b9
	q = b
	ad = b9
	ae = h
	goto ag
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	nc = *(*int64)(unsafe.Add(a, uint32(jc)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 70554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 98896
	jn = m.G10
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bn+98279, b+32)
	a = m.M
g:
	ja = m.G1
	Fn3792(m, ja+70505, 1146, ja+969)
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
	Fn3792(m, i3+70505, bi, i3+969)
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
	df = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[37])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[38])))
	b4 = 0
	jx = m.G23
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	Fn3842(m, jy, jw, b4, b4)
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[39])))
	if jj == ax {
		goto aq
	}
	jk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[40])))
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
	je = Fn3958(m, l3, l1+l2<<2, b+88, b+84, l2, b2, jd+70554)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 70554
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 98896
	jf = m.G10
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bl+98279, b+64)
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
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[40])))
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
	lM = m.G77
	aH = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = m.G76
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
	Fn3792(m, cx+70505, T, cx+969)
	a = m.M
	Fn3793(m, S, b+124, b+120, b+116)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[40])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[41])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[42])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[43])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[40])))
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
	j4 = Fn3988(m, j3)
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
		jZ = Fn4083(m, d, B)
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
	eA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[44])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[45])))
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
	kB = m.Env.PyErr_Format(m, kA, ky+67404, b+16)
	a = m.M
	aG = i
	f = e
	g = d
	T = 1155
	goto D
s:
	kf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[46])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[47])))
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
	aB = Fn4079(m, aA, d)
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
	ei = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[46])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[48])))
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
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[40])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[49])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[50])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[50])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[25])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[51])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[37])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[37])))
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[52])))
	aE = Fn3974(m, aD, lj, 1)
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
	fk = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[37])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[53])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[54])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[42])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[55])))
	ai = Fn3796(m, lE)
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
	fI = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[56])))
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
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[57])))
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
	mf = m.G64
	aI = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = m.G65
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
	Fn3792(m, g1+70505, T, g1+969)
	a = m.M
	Fn3793(m, S, b+116, b+120, b+124)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = gs + 35121
		lZ = m.G27
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
		l5 = m.Env.PyErr_Format(m, l4, gs+11032, b)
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[47])))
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
	mr = m.G71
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
	mt = Fn3811(m, aJ, al)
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
	Fn3792(m, hf+70505, T, hf+969)
	a = m.M
	Fn3793(m, S, b+124, b+120, b+116)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hg + 1
do:
	mB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[44])))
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
	Fn3793(m, bc, b+112, b+108, b+104)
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
	hk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[45])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[49])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[40])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[58])))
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
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[59])))
	hG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[46])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[61])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[50])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[50])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[32])))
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
	Fn3770(m, m7)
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
	Fn3770(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h9
	Fn3794(m, S, q, ah, r)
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
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, bB, je, cv, cw, dh, cx, di, cy, dj, cz, dk, cA, dl, cB int32
	var dm, cC, jf, jg, dn, jh, do, ji, dp, aH, dq, jj, dr, jk, ds, aI int32
	var jl, cD, jm, cE, jn, cF, jo, cG, bC, dt, du, bD, dv, cH, cI, cJ int32
	var dw, cK, dx, cL, dy, cM, dz, jp, dA, jq, dB, cN, jr, dC, js, dD int32
	var a7, jt, dE, dF, ju, jv, jw, ag, U, ah, jx, jy, jz, c, dG, dH int32
	var B, jA, dI, dJ, bE, cO, jB, jC, jD, dK, dL, jE, jF, u, dM, dN int32
	var dO, dP, jG, jH, bF, dQ, cP, dR, dS, dT, dU, dV, jI, dW, jJ, dX int32
	var jK, jL, ai, dY, jM, jN, jO, dZ, d0, jP, d1, jQ, d2, jR, jS, d3 int32
	var d4, d5, jT, jU, aj, d6, d7, jV, d8, jW, d9, jX, jY, ea, eb, ec int32
	var ed, jZ, ee, j0, ef, j1, j2, eg, j3, ak, j4, eh, j5, ei, j6, j7 int32
	var ej, ek, el, em, en, eo, ep, j8, eq, j9, ka, er, kb, es, kc, et int32
	var kd, ke, kf, kg, eu, kh, ki, V, kj, ev, kk, ew, kl, km, w, x int32
	var ex, ey, kn, ez, ko, eA, kp, kq, aJ, cQ, kr, ks, cR, cS, eB, eC int32
	var eD, eE, cT, eF, eG, a8, n, eH, eI, eJ, eK, kt, eL, ku, eM, kv int32
	var kw, o, kx, ky, W, kz, eN, kA, eO, kB, kC, C, X, eP, eQ, kD int32
	var kE, cU, cV, eR, eS, eT, eU, a9, eV, cW, eW, f, eX, eY, eZ, kF int32
	var kG, Y, kH, e0, kI, e1, kJ, kK, D, e2, e3, e4, e5, e6, bG, e7 int32
	var e8, kL, kM, cX, cY, e9, fa, fb, fc, ba, fd, fe, cZ, d, ff, fg int32
	var c0, kN, kO, Z, kP, fh, kQ, fi, kR, kS, E, fj, fk, kT, kU, c1 int32
	var c2, fl, fm, fn, fo, bb, fp, fq, c3, e, fr, fs, c4, kV, kW, kX int32
	var kY, ft, fu, kZ, k0, k1, k2, fv, fw, k3, k4, k5, k6, fx, fy, k7 int32
	var fz, k8, fA, k9, la, lb, lc, fB, fC, ld, fD, le, fE, lf, lg, lh int32
	var li, fF, fG, lj, fH, lk, fI, ll, lm, ln, lo, fJ, fK, bH, lp, lq int32
	var bI, lr, ls, bc, aK, fL, fM, lt, lu, aa, lv, fN, lw, fO, lx, ly int32
	var y, fP, fQ, lz, fR, lA, fS, lB, lC, aL, fT, fU, fV, bJ, lD, lE int32
	var c5, c6, fW, fX, fY, fZ, f0, c7, f1, bd, lF, bK, f2, f3, f4, f5 int32
	var f6, f7, f8, lG, f9, lH, ga, lI, lJ, r, gb, lK, gc, lL, gd, lM int32
	var lN, F, lO, ge, lP, gf, lQ, lR, aM, gg, gh, gi, gj, lS, lT, bL int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, lU, lV, ab, lW, gu, lX, gv int32
	var lY, lZ, q, gw, gx, c8, gy, l4, l5, gz, gA, l6, l7, gB, gC, l8 int32
	var l9, gD, gE, ma, mb, gF, gG, mc, md, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, me, mf, mg, mh, gP, gQ, gR, gS, mi, gT, mj, gU, mk, ml, al int32
	var mm, mn, G, gV, gW, be, g, mo, mp, mq, mr, gX, gY, ms, mt, mu int32
	var mv, gZ, g0, mw, mx, ac, my, g1, mz, g2, mA, mB, v, g3, g4, g5 int32
	var g6, mC, mD, z, g7, c9, g8, g9, ha, mE, mF, mG, mH, hb, hc, hd int32
	var he, mI, mJ, mK, mL, hf, hg, mM, hh, mN, hi, mO, mP, p, hj, mQ int32
	var hk, mR, hl, mS, mT, H, da, mU, hm, mV, hn, mW, mX, ad, ho, hp int32
	var hq, mY, hr, mZ, hs, m0, m1, am, ht, m2, hu, m3, hv, m4, m5, aN int32
	var m6, m7, bM, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, m8 int32
	var m9, hI, na, hJ, nb, nc, s, hK, nd, ne, ae, nf, hL, ng, hM, nh int32
	var ni, aO, hN, hO, hP, nj, nk, nl, bN, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, bO, h1, h2, h3, h4, h5, h6, h7, bf, h8, h9, ia int32
	var ib, ic, id, db, h, i, j, k, l, ie, I, J, K, L, N, O int32
	var P, Q, A, R, S, T, ig, ih, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, ii, ij, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, ik, il, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, b0, b1, b2, b3, b4, b5, b6, b7, b8, im, in, an int32
	var ao, ap, aq, ar, as, at, au, io, ip, dc, dd, de, bz, b9, ca, cb int32
	var cc, cd, ce, cf, cg, iq, ir, is, it, iu, iv, iw, ix, iy, iz, av int32
	var aw, ax, aZ, ay, az, aA, iA, df, a0, a1, a2, a3, a4, a5, a6, iB int32
	var iC, aB, aC, aD, aE, aF, aG, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, t, iN, af, ch, iO, iP, ci, iQ, iR, cj, iS, iT, ck, iU, iV int32
	var cl, iW, iX, cm, iY, iZ, cn, co, nm, nn, no, cp, i0, i1, cq, i2 int32
	var i3, cr, i4, i5, cs, i6, i7, ct, i8, i9, cu, ja, jb, jc, bA int32
	var dg, np, nq, nr int64
	_, _, _ = jt, jw, no
	jd = m.G0
	b = jd - 128
	m.G0 = b
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	bB = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	np = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nr
	if l3 == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto p
	}
	if cv == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 24710
	jt = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a9
	}
	dE = a7 + 5792
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	if l2 < 4 {
		goto bb
	}
	dF = 6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	ju = m.G10
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, a7+98279, b)
	a = m.M
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i2 {
		goto q
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i3
	if i3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto r
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i4 {
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i5
	if i5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
r:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i6 {
		goto s
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i7
	if i7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto u
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ja {
		goto u
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jb
	if jb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	jc = m.G1
	Fn5456(m, jc+79081, 632, jc+939)
	a = m.M
	bA = 0
i:
	m.G0 = b + 128
	return bA
p:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto h
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i0 {
		goto h
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i1
	if i1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 24710
	nm = m.G10
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, co+98279, b+32)
	a = m.M
	goto p
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 0 {
		goto bd
	}
	jx = m.G1
	jy = m.G6
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.Env.PyErr_SetString(m, jz, jx+46286)
	a = m.M
	t = 633
b:
	iN = m.G1
	Fn5456(m, iN+79081, t, iN+939)
	a = m.M
	af = 0
k:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ch == 0 {
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iO {
		goto v
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iP
	if iP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ci == 0 {
		goto w
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		goto w
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cj == 0 {
		goto x
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iS {
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT
	if iT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ck == 0 {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cl == 0 {
		goto z
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto z
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cm == 0 {
		bA = af
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iY {
		bA = af
		goto i
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iZ
	if iZ != 0 {
		bA = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bA = af
	goto i
O:
	cG = 0
	switch l2 + -4 {
	case 0:
		cH = cG
		cI = cG
		goto V
	case 1:
		du = cG
		goto W
	case 2:
		goto be
	default:
		goto a8
	}
P:
	cC = 0
	jf = m.G1
	jg = Fn5575(m, l3, l1+l2<<2, b+64, cC, b+96, l2, cv, jf+81865, cC)
	a = m.M
	if jg < cC {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn != 0 {
		aH = dn
		goto bf
	}
	jh = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < do {
		goto bg
	}
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(ji))) = do + 1
bg:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
	aH = dp
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		aI = dq
		goto bh
	}
	jj = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < dr {
		goto bi
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = dr + 1
bi:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	aI = ds
bh:
	if 3 < uint32(l2) {
		ag = aI
		U = aH
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jl != 0 {
		goto bj
	}
	cn = l2
	goto j
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	goto P
R:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	goto Q
S:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dk {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dk + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	goto R
T:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dj + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	goto S
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	di = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < di {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = di + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	goto T
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dh {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dh + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	goto U
bj:
	cD = l2 + 1
	if cD == 4 {
		ag = aI
		U = aH
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b+96+cD<<2)))
	if jm == 0 {
		cn = cD
		goto j
	}
	cE = l2 + 2
	if cE == 4 {
		ag = aI
		U = aH
		goto c
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b+96+cE<<2)))
	if jn == 0 {
		cn = cE
		goto j
	}
	cF = l2 + 3
	if cF == 4 {
		ag = aI
		U = aH
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if jo == 0 {
		cn = cF
		goto j
	}
	ag = aI
	U = aH
	goto c
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dy {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = dy + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	if cI != 0 {
		cN = cI
		goto bu
	}
	jp = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < dA {
		goto bv
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = dA + 1
bv:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	cN = dB
bu:
	if cH != 0 {
		ag = cH
		U = cN
		goto c
	}
	jr = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < dC {
		goto bw
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = dC + 1
bw:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	ag = dD
	U = cN
	goto c
W:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	cH = du
	cI = bD
	goto V
be:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	du = bC
	goto W
a9:
	dE = a7 + 6863
	goto ba
bb:
	dF = 4
	goto bc
bd:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dI = b + 68
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[66])))
	cO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[67])))
	if cO != jB {
		goto bA
	}
	dK = 24
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(bE+dK)))
	if dL == 0 {
		goto X
	}
	jE = m.T0[dL].(func(*base.Module, int32, int32, int32, int32) int32)(m, bE, dI, -2147483646, 0)
	a = m.M
	u = jE
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	dO = 633
	if u == 0 {
		t = dO
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bF = m.Env.PyObject_VectorcallMethod(m, jH, b+64, int32(-2147483645), int32(0))
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto A
	}
	cP = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		dS = cP
		goto bE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bE:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bF == 0 {
		t = dO
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dU {
		goto Z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dV
	if dV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	jI = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[69])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if dX == 0 {
		goto bF
	}
	jK = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	ai = jK
bG:
	if ai != 0 {
		goto bH
	}
	t = 634
	goto b
X:
	jF = m.Env.PyObject_VectorcallDict(m, bE, dI, int32(-2147483646), int32(0))
	a = m.M
	u = jF
	goto bC
bA:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+85)))
	if jC&8 == 0 {
		goto X
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	dK = jD
	goto bB
bF:
	jL = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	ai = jL
	goto bG
bH:
	dY = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[70])))
	jO = m.Env.PyObject_SetItem(m, ai, jN, B)
	a = m.M
	if dY <= jO {
		goto bI
	}
	dc = ai
	dd = dY
	de = 634
aa:
	bz = 0
	b9 = dc
	ca = dd
	cb = bz
	cc = bz
	cd = de
	ce = bz
	cf = bz
	cg = bz
bJ:
	iq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iq {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ir
	if ir != 0 {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	is = b9
	it = ca
	iu = cb
	iv = cc
	iw = cd
	ix = ce
	iy = cf
	iz = cg
bK:
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	av = it
	aw = iu
	ax = iv
	aZ = iw
	ay = ix
	az = iy
	aA = iz
g:
	iA = m.G1
	Fn5456(m, iA+79081, aZ, iA+939)
	a = m.M
	df = 0
	if av == df {
		aB = df
		aC = aw
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto B
	}
	a0 = df
	a1 = av
	a2 = aw
	a3 = ax
	a4 = ay
	a5 = az
	a6 = aA
C:
	iB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iB {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iC
	if iC != 0 {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aB = a0
	aC = a2
	aD = a3
	aE = a4
	aF = a5
	aG = a6
B:
	if aC == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aD == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if aG == 0 {
		af = aB
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iL {
		af = aB
		goto k
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iM
	if iM != 0 {
		af = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = aB
	goto k
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto ab
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	jP = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[71])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(jQ)+76))
	if d2 == 0 {
		goto bL
	}
	jR = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, B)
	a = m.M
	d3 = jR
bM:
	if 0 <= d3 {
		goto bN
	}
	t = 635
	goto b
bL:
	jS = m.Env.PyObject_SetAttr(m, c, d1, B)
	a = m.M
	d3 = jS
	goto bM
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d4 + 1
bO:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aj = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto ac
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if aj == 0 {
		t = 636
		goto b
	}
	jV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[73])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if d9 == 0 {
		goto bP
	}
	jX = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, c, d8, aj)
	a = m.M
	ea = jX
bQ:
	eb = 0
	if eb <= ea {
		goto bR
	}
	dc = aj
	dd = eb
	de = 636
	goto aa
bP:
	jY = m.Env.PyObject_SetAttr(m, c, d8, aj)
	a = m.M
	ea = jY
	goto bQ
bR:
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ec {
		goto ad
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ed
	if ed != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	jZ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[74])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if ef == 0 {
		goto bS
	}
	j1 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, dH)
	a = m.M
	eg = j1
bT:
	if 0 <= eg {
		goto bU
	}
	t = 637
	goto b
bS:
	j2 = m.Env.PyObject_SetAttr(m, c, ee, dH)
	a = m.M
	eg = j2
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j3 = m.G38
	ak = Fn5445(m, j3, b+68, -2147483648, 0)
	a = m.M
	if ak == 0 {
		t = 638
		goto b
	}
	j4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[75])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if ei == 0 {
		goto bV
	}
	j6 = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, ak)
	a = m.M
	ej = j6
bW:
	ek = 0
	if ek <= ej {
		goto bX
	}
	dc = ak
	dd = ek
	de = 638
	goto aa
bV:
	j7 = m.Env.PyObject_SetAttr(m, c, eh, ak)
	a = m.M
	ej = j7
	goto bW
bX:
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto ae
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[76])))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[77])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if eq == 0 {
		goto bY
	}
	j9 = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, eo)
	a = m.M
	er = j9
bZ:
	if 0 <= er {
		goto b0
	}
	t = 639
	goto b
bY:
	ka = m.Env.PyObject_SetAttr(m, c, ep, eo)
	a = m.M
	er = ka
	goto bZ
b0:
	kb = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[78])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if et == 0 {
		goto b1
	}
	kd = m.G30
	ke = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, es, kd)
	a = m.M
	eu = ke
b2:
	if 0 <= eu {
		goto b3
	}
	t = 640
	goto b
b1:
	kf = m.G30
	kg = m.Env.PyObject_SetAttr(m, c, es, kf)
	a = m.M
	eu = kg
	goto b2
b3:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[79])))
	V = Fn5443(m, ki)
	a = m.M
	if V == 0 {
		t = 642
		goto b
	}
	kj = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[80])))
	kk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if ew == 0 {
		goto b4
	}
	kl = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, V, ev)
	a = m.M
	w = kl
b5:
	if w != 0 {
		goto b6
	}
	x = 0
	I = x
	J = x
	K = x
	L = x
	N = 642
	O = x
	P = x
	Q = x
	A = V
	R = x
	S = x
	T = x
d:
	ig = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ig {
		goto af
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ih
	if ih != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if T == 0 {
		bg = I
		bh = J
		bi = K
		bj = L
		bk = N
		bl = O
		bm = P
		bn = Q
		bo = R
		bp = S
		goto H
	}
	bP = I
	bQ = J
	bR = K
	bS = L
	bT = N
	bU = O
	bV = P
	bW = Q
	bX = R
	bY = S
	bZ = T
b7:
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ii {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ij
	if ij != 0 {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bg = bP
	bh = bQ
	bi = bR
	bj = bS
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	bp = bY
H:
	if bp == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		goto I
	}
	aP = bg
	aQ = bh
	aR = bi
	aS = bj
	aT = bk
	aU = bl
	aV = bm
	aW = bn
	aX = bo
	aY = bp
J:
	ik = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ik {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = il
	if il != 0 {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	bq = aP
	br = aQ
	bs = aR
	bt = aS
	bu = aT
	bv = aU
	bw = aV
	bx = aW
	by = aX
I:
	if by == 0 {
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = bx
		goto K
	}
	b0 = bq
	b1 = br
	b2 = bs
	b3 = bt
	b4 = bu
	b5 = bv
	b6 = bw
	b7 = bx
	b8 = by
b8:
	im = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < im {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = in
	if in != 0 {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	an = b0
	ao = b1
	ap = b2
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = b7
K:
	if an == 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	is = an
	it = ao
	iu = ap
	iv = aq
	iw = ar
	ix = as
	iy = at
	iz = au
	goto bK
b4:
	km = m.Env.PyObject_GetAttr(m, V, ev)
	a = m.M
	w = km
	goto b5
b6:
	ex = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	kn = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[73])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eA == 0 {
		goto b9
	}
	kp = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	aJ = kp
ca:
	if aJ != 0 {
		goto cb
	}
	cQ = 0
	e2 = cQ
	e3 = cQ
	e4 = cQ
	e5 = 642
	e6 = w
cc:
	bG = 0
	b0 = bG
	b1 = e2
	b2 = e3
	b3 = e4
	b4 = e5
	b5 = bG
	b6 = bG
	b7 = bG
	b8 = e6
	goto b8
b9:
	kq = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	aJ = kq
	goto ca
a:
	ie = m.G1
	Fn5456(m, ie+79081, h, ie+939)
	a = m.M
	a0 = 0
	a1 = n
	a2 = o
	a3 = i
	a4 = j
	a5 = k
	a6 = l
	goto C
ah:
	db = 0
	h = ic
	i = db
	j = db
	k = db
	l = id
	goto a
ai:
	ic = ib
	id = 0
	goto ah
aj:
	ia = 0
	h = 645
	i = f
	j = ia
	k = ia
	l = h9
	goto a
cd:
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	kL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kM = m.G43
	if kL == kM {
		goto ce
	}
	ba = D
	fd = -2147483647
	fe = b + 68
	cZ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	d = Fn5445(m, ba, fe, fd, 0)
	a = m.M
	Fn5428(m, cZ)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	c0 = 0
	if d == c0 {
		h9 = c0
		goto aj
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[81])))
	Z = Fn5443(m, kO)
	a = m.M
	if Z == 0 {
		h8 = c0
		goto am
	}
	kP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[82])))
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fi == 0 {
		goto cg
	}
	kR = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, Z, fh)
	a = m.M
	E = kR
ch:
	if E != 0 {
		goto ci
	}
	fT = 646
	fU = 0
	fV = Z
cj:
	bJ = 0
	bP = bJ
	bQ = n
	bR = o
	bS = f
	bT = fT
	bU = fU
	bV = d
	bW = bJ
	bX = bJ
	bY = bJ
	bZ = fV
	goto b7
cb:
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ks = m.G43
	if kr == ks {
		goto ck
	}
	cT = 0
	eF = b + 68
	eG = -2147483647
	a8 = w
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	n = Fn5445(m, a8, eF, eG, 0)
	a = m.M
	Fn5428(m, cT)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto an
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ao:
	if n != 0 {
		goto cm
	}
	t = 642
	goto b
ck:
	cR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eB {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eB + 1
cn:
	eC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eC {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eC + 1
co:
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto ap
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	cT = cS
	eF = b + 64
	eG = 2
	a8 = cR
	goto cl
cm:
	kt = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[83])))
	ku = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if eM == 0 {
		goto cp
	}
	kv = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, n, eL)
	a = m.M
	o = kv
cq:
	if o != 0 {
		goto cr
	}
	ib = 643
	goto ai
cp:
	kw = m.Env.PyObject_GetAttr(m, n, eL)
	a = m.M
	o = kw
	goto cq
cr:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[81])))
	W = Fn5443(m, ky)
	a = m.M
	if W == 0 {
		ib = 644
		goto ai
	}
	kz = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[84])))
	kA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if eO == 0 {
		goto cs
	}
	kB = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, W, eN)
	a = m.M
	C = kB
ct:
	if C != 0 {
		goto cu
	}
	X = 0
	I = X
	J = n
	K = o
	L = X
	N = 644
	O = X
	P = X
	Q = X
	A = W
	R = X
	S = X
	T = X
	goto d
cs:
	kC = m.Env.PyObject_GetAttr(m, W, eN)
	a = m.M
	C = kC
	goto ct
cu:
	eP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eP {
		goto aq
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eQ
	if eQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	kD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kE = m.G43
	if kD == kE {
		goto cv
	}
	a9 = C
	eV = b + 68
	cW = 0
	eW = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	f = Fn5445(m, a9, eV, eW, 0)
	a = m.M
	Fn5428(m, cW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eX {
		goto ar
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eY
	if eY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ar:
	eZ = 0
	if f != 0 {
		goto cx
	}
	ic = 644
	id = eZ
	goto ah
cv:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eR + 1
cy:
	eS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eS {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eS + 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	a9 = cU
	eV = b + 64
	cW = cV
	eW = 2
	goto cw
cx:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[81])))
	Y = Fn5443(m, kG)
	a = m.M
	if Y == 0 {
		h9 = eZ
		goto aj
	}
	kH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[85])))
	kI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e1 == 0 {
		goto cA
	}
	kJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, Y, e0)
	a = m.M
	D = kJ
cB:
	if D != 0 {
		goto cd
	}
	e2 = n
	e3 = o
	e4 = f
	e5 = 645
	e6 = Y
	goto cc
cA:
	kK = m.Env.PyObject_GetAttr(m, Y, e0)
	a = m.M
	D = kK
	goto cB
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e9 + 1
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fa {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fa + 1
cD:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto at
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ba = cX
	fd = 2
	fe = b + 64
	cZ = cY
	goto cf
am:
	h = 646
	i = f
	j = 0
	k = d
	l = h8
	goto a
cg:
	kS = m.Env.PyObject_GetAttr(m, Z, fh)
	a = m.M
	E = kS
	goto ch
L:
	h = 647
	i = f
	j = e
	k = d
	l = 0
	goto a
au:
	bf = 0
	I = bf
	J = n
	K = o
	L = f
	N = h6
	O = e
	P = d
	Q = bf
	A = h7
	R = bf
	S = bf
	T = bf
	goto d
cE:
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = m.G43
	if lD == lE {
		goto cF
	}
	f0 = b + 68
	c7 = 0
	f1 = -2147483646
	bd = y
cG:
	lF = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bK = Fn5445(m, bd, f0, f1, 0)
	a = m.M
	Fn5428(m, c7)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto aw
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	f6 = 0
	if bK != 0 {
		goto cH
	}
	h = 654
	i = f
	j = e
	k = d
	l = f6
	goto a
ci:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto ax
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kU = m.G43
	if kT == kU {
		goto cI
	}
	bb = E
	fp = -2147483647
	fq = b + 68
	c3 = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	e = Fn5445(m, bb, fq, fp, 0)
	a = m.M
	Fn5428(m, c3)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	c4 = 0
	if e == c4 {
		h8 = c4
		goto am
	}
	kV = m.G31
	if f == kV {
		goto az
	}
	kW = m.G30
	if f == kW {
		goto az
	}
	kX = m.G5
	if f != kX {
		goto cK
	}
az:
	kY = m.G31
	fu = base.B2i32(f == kY)
cL:
	if fu != 0 {
		goto M
	}
	kZ = m.G31
	if d == kZ {
		goto aA
	}
	k0 = m.G30
	if d == k0 {
		goto aA
	}
	k1 = m.G5
	if d != k1 {
		goto cM
	}
aA:
	k2 = m.G31
	fw = base.B2i32(d == k2)
cN:
	if fw != 0 {
		goto M
	}
	k3 = m.G31
	if e == k3 {
		goto aB
	}
	k4 = m.G30
	if e == k4 {
		goto aB
	}
	k5 = m.G5
	if e != k5 {
		goto cO
	}
aB:
	k6 = m.G31
	fy = base.B2i32(e == k6)
cP:
	if fy != 0 {
		goto M
	}
	k7 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[71])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(k8)+76))
	if fA == 0 {
		goto cQ
	}
	k9 = m.G5
	la = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, c, fz, k9)
	a = m.M
	fB = la
cR:
	fC = 0
	if fC <= fB {
		goto cS
	}
	h = 648
	i = f
	j = e
	k = d
	l = fC
	goto a
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fl {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fl + 1
cT:
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	bb = c1
	fp = 2
	fq = b + 64
	c3 = c2
	goto cJ
cK:
	ft = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ft < 0 {
		goto L
	}
	fu = ft
	goto cL
M:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[79])))
	aa = Fn5443(m, lu)
	a = m.M
	if aa != 0 {
		goto cV
	}
	h = 654
	i = f
	j = e
	k = d
	l = c4
	goto a
cM:
	fv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fv < 0 {
		goto L
	}
	fw = fv
	goto cN
cO:
	fx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx < 0 {
		goto L
	}
	fy = fx
	goto cP
cQ:
	lb = m.G5
	lc = m.Env.PyObject_SetAttr(m, c, fz, lb)
	a = m.M
	fB = lc
	goto cR
cS:
	ld = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[73])))
	le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if fE == 0 {
		goto cW
	}
	lf = m.G5
	lg = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, c, fD, lf)
	a = m.M
	fF = lg
cX:
	fG = 0
	if fG <= fF {
		goto cY
	}
	h = 649
	i = f
	j = e
	k = d
	l = fG
	goto a
cW:
	lh = m.G5
	li = m.Env.PyObject_SetAttr(m, c, fD, lh)
	a = m.M
	fF = li
	goto cX
cY:
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[74])))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lk)+76))
	if fI == 0 {
		goto cZ
	}
	ll = m.G5
	lm = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, c, fH, ll)
	a = m.M
	fJ = lm
c0:
	fK = 0
	if fK <= fJ {
		goto c1
	}
	h = 650
	i = f
	j = e
	k = d
	l = fK
	goto a
cZ:
	ln = m.G5
	lo = m.Env.PyObject_SetAttr(m, c, fH, ln)
	a = m.M
	fJ = lo
	goto c0
c1:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	bI = 651
	lr = m.G25
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	bc = Fn5445(m, ls, b+68, -2147483647, bH)
	a = m.M
	if bc == bH {
		h = bI
		i = f
		j = e
		k = d
		l = bH
		goto a
	}
	aK = 0
	Fn5446(m, bc, aK, aK, aK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	h = bI
	i = f
	j = e
	k = d
	l = aK
	goto a
cV:
	lv = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[87])))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fO == 0 {
		goto c2
	}
	lx = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, aa, fN)
	a = m.M
	y = lx
c3:
	if y != 0 {
		goto c4
	}
	h6 = 654
	h7 = aa
	goto au
c2:
	ly = m.Env.PyObject_GetAttr(m, aa, fN)
	a = m.M
	y = ly
	goto c3
c4:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto aD
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	lz = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[73])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fS == 0 {
		goto c5
	}
	lB = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	aL = lB
c6:
	if aL != 0 {
		goto cE
	}
	fT = 654
	fU = e
	fV = y
	goto cj
c5:
	lC = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	aL = lC
	goto c6
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fW {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fW + 1
c7:
	fX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fX {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX + 1
c8:
	fY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	f0 = b + 64
	c7 = c6
	f1 = 3
	bd = c5
	goto cG
cH:
	f7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aF:
	lG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[88])))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if ga == 0 {
		goto c9
	}
	lI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	r = lI
da:
	if r != 0 {
		goto db
	}
	h = 655
	i = f
	j = e
	k = d
	l = f6
	goto a
c9:
	lJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	r = lJ
	goto da
db:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gb + 1
dc:
	lK = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[74])))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gd == 0 {
		goto dd
	}
	lM = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, c, gc)
	a = m.M
	F = lM
de:
	if F != 0 {
		goto df
	}
	gg = 0
dg:
	gh = 0
	I = gh
	J = n
	K = o
	L = f
	N = 655
	O = e
	P = d
	Q = gh
	A = r
	R = gg
	S = 0
	T = r
	goto d
dd:
	lN = m.Env.PyObject_GetAttr(m, c, gc)
	a = m.M
	F = lN
	goto de
dh:
	gi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bL = m.Env.PyObject_VectorcallMethod(m, lT, b+64, int32(-2147483645), int32(0))
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	gr = 0
	if bL != 0 {
		goto di
	}
	h = 655
	i = f
	j = e
	k = d
	l = gr
	goto a
df:
	lO = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[90])))
	lP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gf == 0 {
		goto dj
	}
	lQ = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, F, ge)
	a = m.M
	aM = lQ
dk:
	if aM != 0 {
		goto dh
	}
	gg = F
	goto dg
dj:
	lR = m.Env.PyObject_GetAttr(m, F, ge)
	a = m.M
	aM = lR
	goto dk
di:
	gs = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aK:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[91])))
	ab = Fn5443(m, lV)
	a = m.M
	if ab == 0 {
		h = 668
		i = f
		j = e
		k = d
		l = gr
		goto a
	}
	lW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[92])))
	lX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if gv == 0 {
		goto dl
	}
	lY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, ab, gu)
	a = m.M
	q = lY
dm:
	if q != 0 {
		goto dn
	}
	h6 = 668
	h7 = ab
	goto au
dl:
	lZ = m.Env.PyObject_GetAttr(m, ab, gu)
	a = m.M
	q = lZ
	goto dm
dn:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	c8 = 0
	gy = 668
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[93])))
	gz = Fn5444(m, q, l5)
	a = m.M
	if gz < c8 {
		h2 = gy
		h3 = c8
		h4 = q
		goto aM
	}
	if gz != 0 {
		goto l
	}
	gA = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[94])))
	gB = Fn5444(m, q, l7)
	a = m.M
	if gB < gA {
		bO = gA
		goto m
	}
	if gB != 0 {
		goto l
	}
	gC = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[95])))
	gD = Fn5444(m, q, l9)
	a = m.M
	if gD < gC {
		bO = gC
		goto m
	}
	if gD != 0 {
		goto l
	}
	gE = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[96])))
	gF = Fn5444(m, q, mb)
	a = m.M
	if gF < gE {
		bO = gE
		goto m
	}
	if gF != 0 {
		goto l
	}
	gG = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[97])))
	gH = Fn5444(m, q, md)
	a = m.M
	if gH < gG {
		bO = gG
		goto m
	}
	gI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	if gH != 0 {
		goto n
	}
	gK = m.G30
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < gL {
		g = gK
		goto e
	}
	gM = m.G30
	*(*int32)(unsafe.Add(a, uint32(gM))) = gL + 1
	g = gM
e:
	mo = m.G31
	if e == mo {
		goto aO
	}
	mp = m.G30
	if e == mp {
		goto aO
	}
	mq = m.G5
	if e != mq {
		goto do
	}
aO:
	mr = m.G31
	gY = base.B2i32(e == mr)
dp:
	if gY != 0 {
		goto aP
	}
	ms = m.G31
	if d == ms {
		goto aQ
	}
	mt = m.G30
	if d == mt {
		goto aQ
	}
	mu = m.G5
	if d != mu {
		goto dq
	}
aQ:
	mv = m.G31
	g0 = base.B2i32(d == mv)
dr:
	if g0 == 0 {
		goto f
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[91])))
	ac = Fn5443(m, mx)
	a = m.M
	if ac != 0 {
		goto ds
	}
	h = 671
	i = f
	j = e
	k = d
	l = g
	goto a
aM:
	h5 = 0
	aP = h5
	aQ = n
	aR = o
	aS = f
	aT = h2
	aU = e
	aV = d
	aW = h5
	aX = h3
	aY = h4
	goto J
m:
	h1 = 0
	aP = bO
	aQ = n
	aR = o
	aS = f
	aT = gy
	aU = e
	aV = d
	aW = h1
	aX = h1
	aY = q
	goto J
n:
	me = m.G31
	if d == me {
		goto aR
	}
	mf = m.G30
	if d == mf {
		goto aR
	}
	mg = m.G5
	if d != mg {
		goto dt
	}
aR:
	mh = m.G31
	gR = base.B2i32(d == mh)
du:
	if gR != 0 {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
	g = d
	goto e
l:
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
dt:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gP <= gQ {
		gR = gQ
		goto du
	}
	h = 669
	i = f
	j = e
	k = d
	l = gP
	goto a
dv:
	mi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[98])))
	mj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gU == 0 {
		goto dw
	}
	mk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, n, gT)
	a = m.M
	al = mk
dx:
	if al != 0 {
		goto dy
	}
	h = 669
	i = f
	j = e
	k = d
	l = 0
	goto a
dw:
	ml = m.Env.PyObject_GetAttr(m, n, gT)
	a = m.M
	al = ml
	goto dx
dy:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[76])))
	G = Fn5669(m, al, mn)
	a = m.M
	if G == 0 {
		h2 = 669
		h3 = 0
		h4 = al
		goto aM
	}
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gV {
		goto aS
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gW
	if gW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	if be == 1073741823 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		g = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = G
	goto e
do:
	gX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= gX {
		gY = gX
		goto dp
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
f:
	m8 = m.G5
	if U == m8 {
		goto o
	}
	m9 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[88])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hJ == 0 {
		goto dz
	}
	nb = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, c, hI)
	a = m.M
	s = nb
dA:
	if s != 0 {
		goto dB
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
aP:
	mM = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[88])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if hi == 0 {
		goto dC
	}
	mO = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	p = mO
dD:
	if p != 0 {
		goto dE
	}
	h = 674
	i = f
	j = e
	k = d
	l = g
	goto a
dq:
	gZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto dr
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
ds:
	my = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[92])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if g2 == 0 {
		goto dF
	}
	mA = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, ac, g1)
	a = m.M
	v = mA
dG:
	if v != 0 {
		goto dH
	}
	aP = 0
	aQ = n
	aR = o
	aS = f
	aT = 671
	aU = e
	aV = d
	aW = g
	aX = c8
	aY = ac
	goto J
dF:
	mB = m.Env.PyObject_GetAttr(m, ac, g1)
	a = m.M
	v = mB
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g3 {
		goto aT
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g4
	if g4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g5 + 1
dI:
	g6 = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	z = m.Env.PyObject_VectorcallMethod(m, mD, b+64, int32(-2147483646), int32(0))
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g7 {
		goto N
	}
	c9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		g9 = c9
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g8 {
		goto N
	}
	g9 = g8
dJ:
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ha
	if ha != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if z == 0 {
		h = 671
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	mE = m.G31
	if z == mE {
		goto aU
	}
	mF = m.G30
	if z == mF {
		goto aU
	}
	mG = m.G5
	if z != mG {
		goto dK
	}
aU:
	mH = m.G31
	hc = base.B2i32(z == mH)
dL:
	hd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hd {
		goto aV
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = he
	if he != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	if hc != 0 {
		goto f
	}
	mI = m.G31
	if g == mI {
		goto aW
	}
	mJ = m.G30
	if g == mJ {
		goto aW
	}
	mK = m.G5
	if g != mK {
		goto dM
	}
aW:
	mL = m.G31
	hg = base.B2i32(g == mL)
dN:
	if hg != 0 {
		goto f
	}
	goto aP
dK:
	hb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= hb {
		hc = hb
		goto dL
	}
	b9 = z
	ca = n
	cb = o
	cc = f
	cd = 671
	ce = e
	cf = d
	cg = g
	goto bJ
dM:
	hf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto dN
	}
	h = 672
	i = f
	j = e
	k = d
	l = g
	goto a
dC:
	mP = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	p = mP
	goto dD
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hj {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hj + 1
dO:
	mQ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[88])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hl == 0 {
		goto dP
	}
	mS = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	H = mS
dQ:
	da = 0
	if H != 0 {
		goto dR
	}
	ho = 0
dS:
	I = da
	J = n
	K = o
	L = f
	N = 674
	O = e
	P = d
	Q = g
	A = p
	R = 0
	S = ho
	T = p
	goto d
dP:
	mT = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	H = mT
	goto dQ
dT:
	hp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hp {
		goto aX
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hq
	if hq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	mY = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[73])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if hs == 0 {
		goto dU
	}
	m0 = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	am = m0
dV:
	ht = 675
	if am != 0 {
		goto dW
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = 0
	T = p
	goto d
dR:
	mU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[101])))
	mV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hn == 0 {
		goto dX
	}
	mW = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, H, hm)
	a = m.M
	ad = mW
dY:
	if ad != 0 {
		goto dT
	}
	ho = H
	goto dS
dX:
	mX = m.Env.PyObject_GetAttr(m, H, hm)
	a = m.M
	ad = mX
	goto dY
dU:
	m1 = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	am = m1
	goto dV
dW:
	m2 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[102])))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if hv == 0 {
		goto dZ
	}
	m4 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, c, hu)
	a = m.M
	aN = m4
d0:
	if aN != 0 {
		goto d1
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = am
	T = p
	goto d
dZ:
	m5 = m.Env.PyObject_GetAttr(m, c, hu)
	a = m.M
	aN = m5
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bM = m.Env.PyObject_VectorcallMethod(m, m7, b+64, int32(-2147483644), int32(0))
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hC {
		goto a1
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD
	if hD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	hE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bM == 0 {
		h = 674
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto f
o:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		a0 = hY
		a1 = n
		a2 = o
		a3 = f
		a4 = e
		a5 = d
		a6 = g
		goto C
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	a0 = h0
	a1 = n
	a2 = o
	a3 = f
	a4 = e
	a5 = d
	a6 = g
	goto C
dz:
	nc = m.Env.PyObject_GetAttr(m, c, hI)
	a = m.M
	s = nc
	goto dA
dB:
	hK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hK + 1
d2:
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[103])))
	ae = Fn5443(m, ne)
	a = m.M
	if ae != 0 {
		goto d3
	}
	hN = 0
d4:
	I = s
	J = n
	K = o
	L = f
	N = 679
	O = e
	P = d
	Q = g
	A = s
	R = 0
	S = hN
	T = 0
	goto d
d5:
	hO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bN = m.Env.PyObject_VectorcallMethod(m, nl, b+64, int32(-2147483644), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hQ {
		goto a4
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hR
	if hR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	hS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hS {
		goto a5
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT
	if hT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	hU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hU {
		goto a6
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hV
	if hV != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	if bN != 0 {
		goto d6
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
d3:
	nf = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[104])))
	ng = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hM == 0 {
		goto d7
	}
	nh = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ae, hL)
	a = m.M
	aO = nh
d8:
	if aO != 0 {
		goto d5
	}
	hN = ae
	goto d4
d7:
	ni = m.Env.PyObject_GetAttr(m, ae, hL)
	a = m.M
	aO = ni
	goto d8
d6:
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto o
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto o
}
func Fn7633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, io, c, ip, cf, cg, dc, ch, iq, ir, aM, bi, is, it, iu, bj int32
	var dd, d, de, b, df, bk, iv, iw, ix, dg, dh, iy, di, iz, dj, iA int32
	var iB, ak, f, iC, ci, iD, dk, iE, iF, iG, iH, W, dl, dm, dn, bl int32
	var do, iI, iJ, dp, dq, iK, dr, iL, ds, iM, iN, al, iO, cj, iP, dt int32
	var iQ, iR, iS, iT, X, du, dv, dw, bm, dx, iU, iV, dy, dz, iW, dA int32
	var iX, dB, iY, iZ, am, dC, i0, ck, i1, dD, i2, i3, i4, i5, Y, dE int32
	var dF, dG, bn, dH, i6, i7, dI, dJ, i8, dK, i9, dL, ja, jb, an, jc int32
	var cl, jd, dM, je, jf, jg, jh, Z, dN, dO, dP, bo, dQ, ji, jj, dR int32
	var dS, jk, dT, jl, dU, jm, jn, ao, dV, jo, cm, jp, dW, jq, jr, js int32
	var jt, aa, dX, dY, dZ, bp, d0, ju, jv, d1, d2, jw, d3, jx, d4, jy int32
	var jz, ap, jA, cn, jB, d5, jC, jD, jE, jF, ab, d6, d7, d8, bq, d9 int32
	var jG, jH, ea, eb, jI, ec, jJ, ed, jK, jL, aq, co, jM, cp, jN, ee int32
	var jO, jP, jQ, jR, ac, ef, eg, eh, br, ei, jS, jT, ej, ek, el, jU int32
	var cq, jV, a3, em, en, jW, jX, jY, eo, ad, jZ, ep, j0, eq, j1, j2 int32
	var aR, j3, j4, cr, cs, er, es, et, eu, a4, ev, aS, ew, ex, aI, ey int32
	var ez, eA, eB, eC, eD, j5, ct, j6, eE, j7, j8, j9, ka, ae, eF, eG int32
	var eH, bs, eI, kb, kc, eJ, eK, kd, eL, ke, eM, kf, kg, A, eN, kh int32
	var ki, kj, kk, eO, eP, eQ, eR, eS, eT, eU, bt, kl, bu, eV, km, kn int32
	var eW, ko, eX, kp, eY, kq, kr, aT, eZ, cu, ks, kt, s, e0, e1, e2 int32
	var e3, ku, kv, e4, e5, e6, e7, cv, bv, kw, e8, kx, bw, cw, bx, by int32
	var e9, n, bz, a5, ar, B, ky, kz, fa, kA, cx, fb, cy, fc, fd, cz int32
	var cA, fe, ff, kB, kC, kD, fg, fh, as, bA, fi, fj, kE, cB, kF, fk int32
	var kG, kH, kI, kJ, af, fl, bB, fm, kK, kL, fn, fo, e, kM, fp, kN int32
	var fq, kO, kP, C, kQ, kR, kS, kT, fr, fs, ft, fu, fv, fw, bC, kU int32
	var bD, fx, kV, kW, kX, fy, kY, fz, kZ, k0, aU, fA, cC, fB, k1, k2 int32
	var t, fC, fD, fE, k3, k4, fF, fG, fH, bE, k5, fI, k6, cD, bF, bG int32
	var bH, fJ, o, bI, a6, D, at, k7, k8, fK, k9, cE, fL, cF, fM, fN int32
	var cG, cH, fO, fP, la, lb, lc, fQ, fR, au, bJ, fS, fT, ld, cI, le int32
	var fU, lf, lg, lh, li, ag, fV, fW, fX, bK, fY, lj, lk, fZ, f0, u int32
	var ll, f1, lm, f2, ln, lo, E, lp, lq, lr, ls, f3, f4, f5, f6, f7 int32
	var f8, bL, lt, bM, f9, lu, lv, lw, ga, lx, gb, ly, lz, aV, gc, gd int32
	var lA, lB, v, ge, gf, gg, lC, lD, gh, gi, gj, gk, cJ, bN, lE, gl int32
	var lF, bO, bP, cK, bQ, gm, p, bR, a7, av, F, lG, lH, gn, lI, cL int32
	var gp, cM, gq, gr, cN, cO, gs, gt, lJ, lK, lL, gu, gv, bS, aw, gw int32
	var gx, lM, cP, lN, gy, lO, lP, lQ, lR, ah, gz, bT, gA, lS, lT, gB int32
	var gC, w, lU, gD, lV, gE, lW, lX, G, lY, lZ, l4, l5, gF, gG, gH int32
	var gI, gJ, gK, bU, l6, bV, gL, l7, l8, l9, gM, ma, gN, mb, mc, aW int32
	var gO, gP, md, me, x, gQ, gR, gS, mf, mg, gT, gU, gV, gW, bW, mh int32
	var gX, mi, bX, cQ, bY, bZ, gY, q, b0, a8, H, ax, mj, mk, gZ, ml int32
	var cR, g0, cS, g1, g2, cT, cU, g3, g4, mm, mn, mo, g5, g6, ay, b1 int32
	var g7, g8, mp, cV, mq, g9, mr, ms, mt, mu, ai, ha, b2, hb, mv, mw int32
	var hc, hd, y, mx, he, my, hf, mz, mA, I, mB, mC, mD, mE, hg, hh int32
	var hi, hj, hk, b3, mF, b4, hl, mG, mH, mI, hm, mJ, hn, mK, mL, aX int32
	var ho, hp, mM, mN, z, hq, hr, hs, mO, mP, ht, hu, hv, b5, mQ, hw int32
	var mR, cW, b6, b7, b8, hx, r, b9, a9, J, az, mS, mT, hy, mU, cX int32
	var hz, cY, hA, hB, cZ, c0, hC, hD, mV, mW, mX, hE, hF, ca, aA, hG int32
	var hH, mY, c1, mZ, hI, m0, m1, m2, m3, aj, hJ, hK, hL, cb, hM, m4 int32
	var m5, hN, hO, ba, m6, m7, hP, c2, c3, c4, c5, hQ, hR, hS, hT, hU int32
	var c6, aJ, aK, hV, c7, c8, c9, da, hW, K, L, N, O, P, Q, hX int32
	var hY, aY, aZ, a0, a1, a2, R, S, T, U, V, hZ, h0, aN, aO, aP int32
	var aQ, aB, aC, aD, aE, h1, h2, aF, aG, h3, h4, bb, cc, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, g, h, i, j, k, l, id, cd, bc, bd, be int32
	var bf, ie, ig, ih, ii, ij, ik, aH, aL, ce, il, im, in, bg, bh int32
	var m8 int64
	_, _ = iu, ix
	db = 0
	io = m.G0
	c = io - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = db
	ip = m.G1
	m8 = *(*int64)(unsafe.Add(a, uint32(ip)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = m8
	if l3 == db {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf < 0 {
		goto f
	}
	if cf == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 39854
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk + 98896
	iv = m.G10
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bk+98279, c)
	a = m.M
f:
	in = m.G1
	Fn7465(m, in+39850, 246, in+1473)
	a = m.M
	bg = c
	bh = 0
k:
	m.G0 = bg + 64
	return bh
i:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if ce == 0 {
		bg = aH
		bh = aL
		goto k
	}
	il = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < il {
		bg = aH
		bh = aL
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = im
	if im != 0 {
		bg = aH
		bh = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bg = aH
	bh = aL
	goto k
bs:
	iy = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[106])))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dj == 0 {
		goto bt
	}
	iA = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	ak = iA
bu:
	f = 0
	if ak != 0 {
		goto bv
	}
	cc = 248
t:
	h5 = 0
	g = b
	h = c
	i = h5
	j = h5
	k = f
	l = cc
a:
	id = m.G1
	Fn7465(m, id+39850, l, id+1473)
	a = m.M
	cd = g
	bc = h
	bd = i
	be = j
	bf = k
bw:
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
S:
	if be == 0 {
		goto u
	}
	ih = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ih {
		goto u
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ii
	if ii != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bd == 0 {
		aH = bc
		aL = bf
		goto i
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ij {
		aH = bc
		aL = bf
		goto i
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ik
	if ik != 0 {
		aH = bc
		aL = bf
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aH = bc
	aL = bf
	goto i
bx:
	if aM == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
v:
	de = 0
	b = m.Env.PyList_New(m, de)
	a = m.M
	if b != 0 {
		goto bs
	}
	df = m.G1
	Fn7465(m, df+39850, 247, df+1473)
	a = m.M
	aH = c
	aL = de
	goto i
Q:
	if l2 != 1 {
		goto br
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bj
	d = bj
	goto v
R:
	ch = 0
	iq = m.G1
	ir = Fn7598(m, l3, l1+l2<<2, c+56, ch, c+52, l2, cf, iq+39854, ch)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ir < ch {
		goto bx
	}
	if l2 != 0 {
		d = aM
		goto v
	}
	if aM != 0 {
		d = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi + 39854
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bi + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi + 98896
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, bi+98279, c+32)
	a = m.M
	goto f
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	goto R
bt:
	iB = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	ak = iB
	goto bu
T:
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	g = h6
	h = h8
	i = h9
	j = ia
	k = ib
	l = ic
	goto a
bv:
	iC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[107])))
	iD = m.G5
	if ci == iD {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	iF = m.G17
	if dk == iF {
		goto U
	}
	if iE&268435456 == 0 {
		goto U
	}
bA:
	iG = m.Env.PyNumber_Remainder(m, ci, ak)
	a = m.M
	W = iG
bB:
	if W != 0 {
		goto bC
	}
	aF = ak
	aG = 248
g:
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h3 {
		cc = aG
		goto t
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h4
	bb = 0
	if h4 == bb {
		h6 = b
		h7 = aF
		h8 = c
		h9 = bb
		ia = bb
		ib = f
		ic = aG
		goto T
	}
	g = b
	h = c
	i = bb
	j = bb
	k = f
	l = aG
	goto a
U:
	iH = m.Env.PyUnicode_Format(m, ci, ak)
	a = m.M
	W = iH
	goto bB
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dn <= bl {
		goto W
	}
	if bl <= dn>>1 {
		goto W
	}
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = do + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+bl<<2))) = W
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	iK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[108])))
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if ds == 0 {
		goto bF
	}
	iM = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	al = iM
bG:
	if al != 0 {
		goto bH
	}
	cc = 249
	goto t
e:
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h1 {
		g = b
		h = c
		i = aC
		j = aD
		k = f
		l = aE
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h2
	if h2 != 0 {
		g = b
		h = c
		i = aC
		j = aD
		k = f
		l = aE
		goto a
	}
	h6 = b
	h7 = aB
	h8 = c
	h9 = aC
	ia = aD
	ib = f
	ic = aE
	goto T
h:
	if aN == 0 {
		g = b
		h = c
		i = aO
		j = aP
		k = f
		l = aQ
		goto a
	}
	aB = aN
	aC = aO
	aD = aP
	aE = aQ
	goto e
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		aN = S
		aO = T
		aP = U
		aQ = V
		goto h
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h0
	if h0 != 0 {
		aN = S
		aO = T
		aP = U
		aQ = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aN = S
	aO = T
	aP = U
	aQ = V
	goto h
j:
	if aY == 0 {
		aN = aZ
		aO = a0
		aP = a1
		aQ = a2
		goto h
	}
	R = aY
	S = aZ
	T = a0
	U = a1
	V = a2
	goto b
c:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		aY = K
		aZ = L
		a0 = O
		a1 = P
		a2 = Q
		goto j
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		aY = K
		aZ = L
		a0 = O
		a1 = P
		a2 = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aY = K
	aZ = L
	a0 = O
	a1 = P
	a2 = Q
	goto j
w:
	hW = 0
	K = hW
	L = hW
	N = c7
	O = c8
	P = c9
	Q = da
	goto c
d:
	hV = 0
	c7 = aJ
	c8 = hV
	c9 = hV
	da = aK
	goto w
W:
	iJ = m.Env.PyList_Append(m, b, W)
	a = m.M
	if iJ != -1 {
		goto bE
	}
	aJ = W
	aK = 248
	goto d
bF:
	iN = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	al = iN
	goto bG
bH:
	iO = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[109])))
	iP = m.G5
	if cj == iP {
		goto bI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	iR = m.G17
	if dt == iR {
		goto Y
	}
	if iQ&268435456 == 0 {
		goto Y
	}
bI:
	iS = m.Env.PyNumber_Remainder(m, cj, al)
	a = m.M
	X = iS
bJ:
	if X != 0 {
		goto bK
	}
	aJ = al
	aK = 249
	goto d
Y:
	iT = m.Env.PyUnicode_Format(m, cj, al)
	a = m.M
	X = iT
	goto bJ
bK:
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dw <= bm {
		goto aa
	}
	if bm <= dw>>1 {
		goto aa
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dx {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dx + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iU+bm<<2))) = X
bM:
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	iW = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[110])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if dB == 0 {
		goto bN
	}
	iY = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, d, dA)
	a = m.M
	am = iY
bO:
	dC = 0
	if am != 0 {
		goto bP
	}
	g = b
	h = c
	i = 0
	j = dC
	k = f
	l = 250
	goto a
aa:
	iV = m.Env.PyList_Append(m, b, X)
	a = m.M
	if iV != -1 {
		goto bM
	}
	aF = X
	aG = 249
	goto g
bN:
	iZ = m.Env.PyObject_GetAttr(m, d, dA)
	a = m.M
	am = iZ
	goto bO
bP:
	i0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[111])))
	i1 = m.G5
	if ck == i1 {
		goto bQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	i3 = m.G17
	if dD == i3 {
		goto ac
	}
	if i2&268435456 == 0 {
		goto ac
	}
bQ:
	i4 = m.Env.PyNumber_Remainder(m, ck, am)
	a = m.M
	Y = i4
bR:
	if Y != 0 {
		goto bS
	}
	aF = am
	aG = 250
	goto g
ac:
	i5 = m.Env.PyUnicode_Format(m, ck, am)
	a = m.M
	Y = i5
	goto bR
bS:
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dG <= bn {
		goto ae
	}
	if bn <= dG>>1 {
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i6+bn<<2))) = Y
bU:
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	i8 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[112])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if dL == 0 {
		goto bV
	}
	ja = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, d, dK)
	a = m.M
	an = ja
bW:
	if an != 0 {
		goto bX
	}
	g = b
	h = c
	i = 0
	j = dC
	k = f
	l = 251
	goto a
ae:
	i7 = m.Env.PyList_Append(m, b, Y)
	a = m.M
	if i7 != -1 {
		goto bU
	}
	aJ = Y
	aK = 250
	goto d
bV:
	jb = m.Env.PyObject_GetAttr(m, d, dK)
	a = m.M
	an = jb
	goto bW
bX:
	jc = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[113])))
	jd = m.G5
	if cl == jd {
		goto bY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	je = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	jf = m.G17
	if dM == jf {
		goto ag
	}
	if je&268435456 == 0 {
		goto ag
	}
bY:
	jg = m.Env.PyNumber_Remainder(m, cl, an)
	a = m.M
	Z = jg
bZ:
	if Z != 0 {
		goto b0
	}
	aJ = an
	aK = 251
	goto d
ag:
	jh = m.Env.PyUnicode_Format(m, cl, an)
	a = m.M
	Z = jh
	goto bZ
b0:
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dP <= bo {
		goto ai
	}
	if bo <= dP>>1 {
		goto ai
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo + 1
	ji = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ji+bo<<2))) = Z
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	jk = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[114])))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if dU == 0 {
		goto b3
	}
	jm = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	ao = jm
b4:
	dV = 0
	if ao != 0 {
		goto b5
	}
	g = b
	h = c
	i = 0
	j = dV
	k = f
	l = 252
	goto a
ai:
	jj = m.Env.PyList_Append(m, b, Z)
	a = m.M
	if jj != -1 {
		goto b2
	}
	aF = Z
	aG = 251
	goto g
b3:
	jn = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	ao = jn
	goto b4
b5:
	jo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[115])))
	jp = m.G5
	if cm == jp {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(dW)+84))
	jr = m.G17
	if dW == jr {
		goto ak
	}
	if jq&268435456 == 0 {
		goto ak
	}
b6:
	js = m.Env.PyNumber_Remainder(m, cm, ao)
	a = m.M
	aa = js
b7:
	if aa != 0 {
		goto b8
	}
	aF = ao
	aG = 252
	goto g
ak:
	jt = m.Env.PyUnicode_Format(m, cm, ao)
	a = m.M
	aa = jt
	goto b7
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dZ <= bp {
		goto am
	}
	if bp <= dZ>>1 {
		goto am
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp + 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bp<<2))) = aa
ca:
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	jw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[116])))
	jx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d4 == 0 {
		goto cb
	}
	jy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	ap = jy
cc:
	if ap != 0 {
		goto cd
	}
	g = b
	h = c
	i = 0
	j = dV
	k = f
	l = 253
	goto a
am:
	jv = m.Env.PyList_Append(m, b, aa)
	a = m.M
	if jv != -1 {
		goto ca
	}
	aJ = aa
	aK = 252
	goto d
cb:
	jz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	ap = jz
	goto cc
cd:
	jA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[117])))
	jB = m.G5
	if cn == jB {
		goto ce
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	jD = m.G17
	if d5 == jD {
		goto ao
	}
	if jC&268435456 == 0 {
		goto ao
	}
ce:
	jE = m.Env.PyNumber_Remainder(m, cn, ap)
	a = m.M
	ab = jE
cf:
	if ab != 0 {
		goto cg
	}
	aJ = ap
	aK = 253
	goto d
ao:
	jF = m.Env.PyUnicode_Format(m, cn, ap)
	a = m.M
	ab = jF
	goto cf
cg:
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d8 <= bq {
		goto aq
	}
	if bq <= d8>>1 {
		goto aq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq + 1
	jG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jG+bq<<2))) = ab
ci:
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	jI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[118])))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if ed == 0 {
		goto cj
	}
	jK = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, d, ec)
	a = m.M
	aq = jK
ck:
	co = 0
	if aq != 0 {
		goto cl
	}
	g = b
	h = c
	i = 0
	j = co
	k = f
	l = 254
	goto a
aq:
	jH = m.Env.PyList_Append(m, b, ab)
	a = m.M
	if jH != -1 {
		goto ci
	}
	aF = ab
	aG = 253
	goto g
cj:
	jL = m.Env.PyObject_GetAttr(m, d, ec)
	a = m.M
	aq = jL
	goto ck
cl:
	jM = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[119])))
	jN = m.G5
	if cp == jN {
		goto cm
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(ee)+84))
	jP = m.G17
	if ee == jP {
		goto as
	}
	if jO&268435456 == 0 {
		goto as
	}
cm:
	jQ = m.Env.PyNumber_Remainder(m, cp, aq)
	a = m.M
	ac = jQ
cn:
	if ac != 0 {
		goto co
	}
	aF = aq
	aG = 254
	goto g
as:
	jR = m.Env.PyUnicode_Format(m, cp, aq)
	a = m.M
	ac = jR
	goto cn
co:
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eh <= br {
		goto au
	}
	if br <= eh>>1 {
		goto au
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br + 1
	jS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jS+br<<2))) = ac
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	el = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[120])))
	cq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[121])))
	jV = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cq, jV)
	a = m.M
	if a3 == 0 {
		goto cr
	}
	em = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < em {
		ad = a3
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = em + 1
	ad = a3
aw:
	jZ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[122])))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if eq == 0 {
		goto cs
	}
	j1 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	aR = j1
ct:
	if aR == 0 {
		hQ = ad
		goto ax
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j4 = m.G43
	if j3 == j4 {
		goto cu
	}
	a4 = ad
	ev = c + 60
	aS = 0
	ew = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aS
	ex = 0
	aI = Fn7449(m, a4, ev, ew, ex)
	a = m.M
	if aS == ex {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
az:
	if aI != 0 {
		goto cw
	}
	c6 = 0
aA:
	g = b
	h = c
	i = 0
	j = c6
	k = f
	l = 255
	goto a
au:
	jT = m.Env.PyList_Append(m, b, ac)
	a = m.M
	if jT != -1 {
		goto cq
	}
	aJ = ac
	aK = 254
	goto d
cr:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cx
	}
	jW = m.G11
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, en, jX)
	a = m.M
	if jY == 0 {
		c6 = co
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eo = Fn7466(m, cq)
	a = m.M
	if eo == 0 {
		c6 = co
		goto aA
	}
	ad = eo
	goto aw
cs:
	j2 = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	aR = j2
	goto ct
aB:
	hU = 0
	R = hR
	S = hU
	T = hU
	U = hS
	V = hT
	goto b
ax:
	hR = hQ
	hS = 0
	hT = 255
	goto aB
cu:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < er {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = er + 1
cy:
	es = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < es {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = es + 1
cz:
	et = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < et {
		goto aC
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu
	if eu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	a4 = cr
	ev = c + 56
	aS = cs
	ew = 2
	goto cv
cw:
	j5 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[123])))
	j6 = m.G5
	if ct == j6 {
		goto cA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	j8 = m.G17
	if eE == j8 {
		goto aD
	}
	if j7&268435456 == 0 {
		goto aD
	}
cA:
	j9 = m.Env.PyNumber_Remainder(m, ct, aI)
	a = m.M
	ae = j9
cB:
	if ae != 0 {
		goto cC
	}
	aJ = aI
	aK = 255
	goto d
aD:
	ka = m.Env.PyUnicode_Format(m, ct, aI)
	a = m.M
	ae = ka
	goto cB
cC:
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eH <= bs {
		goto aF
	}
	if bs <= eH>>1 {
		goto aF
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs + 1
	kb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+bs<<2))) = ae
cE:
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	kd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[124])))
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eM == 0 {
		goto cF
	}
	kf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, d, eL)
	a = m.M
	A = kf
cG:
	if A != 0 {
		goto cH
	}
	eN = 0
	g = b
	h = c
	i = eN
	j = eN
	k = f
	l = 256
	goto a
aF:
	kc = m.Env.PyList_Append(m, b, ae)
	a = m.M
	if kc == -1 {
		hQ = ae
		goto ax
	}
	goto cE
cF:
	kg = m.Env.PyObject_GetAttr(m, d, eL)
	a = m.M
	A = kg
	goto cG
cH:
	kh = m.G31
	if A == kh {
		goto aH
	}
	ki = m.G30
	if A == ki {
		goto aH
	}
	kj = m.G5
	if A != kj {
		goto cI
	}
aH:
	kk = m.G31
	eR = base.B2i32(A == kk)
cJ:
	eS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	if eR != 0 {
		goto cK
	}
	e = 0
y:
	kM = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[125])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fq == 0 {
		goto cL
	}
	kO = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, d, fp)
	a = m.M
	C = kO
cM:
	if C != 0 {
		goto cN
	}
	g = b
	h = c
	i = 0
	j = e
	k = f
	l = 260
	goto a
cI:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eO <= eP {
		eR = eP
		goto cJ
	}
	eQ = 0
	aY = A
	aZ = eO
	a0 = eQ
	a1 = eQ
	a2 = 256
	goto j
cK:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[126])))
	if eU <= bt {
		goto aJ
	}
	if bt <= eU>>1 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eV {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eV + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt + 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(km+bt<<2))) = bu
cP:
	ko = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[124])))
	kp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eY == 0 {
		goto cQ
	}
	kq = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	aT = kq
cR:
	eZ = 258
	if aT == 0 {
		cc = eZ
		goto t
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aT
	s = Fn7449(m, kt, c+60, -2147483647, cu)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	e2 = 0
	if s == e2 {
		g = b
		h = c
		i = e2
		j = cu
		k = f
		l = eZ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ku = m.G20
	if e3 == ku {
		goto cS
	}
	kv = m.G21
	if e3 != kv {
		goto cT
	}
cS:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e4 <= 1073741823 {
		goto cU
	}
	n = s
	bz = 0
	a5 = 0
z:
	ar = bz
	B = 0
A:
	if a5 != 0 {
		goto cV
	}
	ky = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kz = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ky != kz {
		goto cW
	}
	if fa <= ar {
		goto l
	}
	kA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(kA+ar<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fb < 1073741824 {
		fd = fb
		cz = cx
		goto aL
	}
	cA = cx
aM:
	as = cA
	bA = ar + 1
cX:
	if B == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	kE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[128])))
	kF = m.G5
	if cB == kF {
		goto cY
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	kH = m.G17
	if fk == kH {
		goto aN
	}
	if kG&268435456 == 0 {
		goto aN
	}
cY:
	kI = m.Env.PyNumber_Remainder(m, cB, as)
	a = m.M
	af = kI
cZ:
	if af != 0 {
		goto c0
	}
	aB = n
	aC = 0
	aD = as
	aE = 259
	goto e
aJ:
	kn = m.Env.PyList_Append(m, b, bu)
	a = m.M
	if kn != -1 {
		goto cP
	}
	eW = 0
	g = b
	h = c
	i = eW
	j = eW
	k = f
	l = 257
	goto a
cQ:
	kr = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	aT = kr
	goto cR
aO:
	if 1073741823 < cw {
		n = bw
		bz = bx
		a5 = by
		goto z
	}
	e9 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		n = bw
		bz = bx
		a5 = by
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = bw
	bz = bx
	a5 = by
	goto z
cT:
	e7 = 258
	cv = 0
	bv = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bv == cv {
		hR = s
		hS = cv
		hT = e7
		goto aB
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kw)+112))
	if e8 != 0 {
		goto c1
	}
	R = s
	S = bv
	T = 0
	U = cv
	V = e7
	goto b
cU:
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = e5
	e6 = 0
	bw = s
	cw = e5
	bx = e6
	by = e6
	goto aO
c1:
	kx = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = bv
	cw = kx
	bx = -1
	by = e8
	goto aO
l:
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fg {
		e = B
		goto y
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fh
	if fh != 0 {
		e = B
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = B
	goto y
cV:
	fe = m.T0[a5].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if fe != 0 {
		as = fe
		bA = ar
		goto cX
	}
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto l
	}
	kB = m.G22
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn7464(m, ff, kC)
	a = m.M
	if kD != 0 {
		goto c2
	}
	aB = n
	aC = 0
	aD = B
	aE = 258
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(cz))) = fd + 1
	cA = cz
	goto aM
cW:
	if fa <= ar {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n+16+ar<<2)))
	fc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fc {
		cA = cy
		goto aM
	}
	fd = fc
	cz = cy
	goto aL
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aN:
	kJ = m.Env.PyUnicode_Format(m, cB, as)
	a = m.M
	af = kJ
	goto cZ
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fl <= bB {
		goto aP
	}
	if bB <= fl>>1 {
		goto aP
	}
	fm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fm {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fm + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB + 1
	kK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kK+bB<<2))) = af
c4:
	fn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fn {
		ar = bA
		B = as
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fo
	if fo != 0 {
		ar = bA
		B = as
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ar = bA
	B = as
	goto A
aP:
	kL = m.Env.PyList_Append(m, b, af)
	a = m.M
	if kL != -1 {
		goto c4
	}
	R = af
	S = n
	T = 0
	U = as
	V = 259
	goto b
cL:
	kP = m.Env.PyObject_GetAttr(m, d, fp)
	a = m.M
	C = kP
	goto cM
cN:
	kQ = m.G31
	if C == kQ {
		goto aQ
	}
	kR = m.G30
	if C == kR {
		goto aQ
	}
	kS = m.G5
	if C != kS {
		goto c5
	}
aQ:
	kT = m.G31
	ft = base.B2i32(C == kT)
c6:
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	if ft != 0 {
		goto c7
	}
	u = 0
C:
	ll = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[129])))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if f2 == 0 {
		goto c8
	}
	ln = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d, f1)
	a = m.M
	E = ln
c9:
	if E != 0 {
		goto da
	}
	g = b
	h = c
	i = u
	j = e
	k = f
	l = 264
	goto a
c5:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if fr <= fs {
		ft = fs
		goto c6
	}
	aN = C
	aO = fr
	aP = e
	aQ = 260
	goto h
D:
	K = 0
	L = c2
	N = c3
	O = c4
	P = e
	Q = c5
	goto c
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kU = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[130])))
	if fw <= bC {
		goto aS
	}
	if bC <= fw>>1 {
		goto aS
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fx {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fx + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC + 1
	kV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kV+bC<<2))) = bD
dc:
	kX = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[125])))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fz == 0 {
		goto dd
	}
	kZ = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, d, fy)
	a = m.M
	aU = kZ
de:
	fA = 262
	cC = 0
	if aU == cC {
		g = b
		h = c
		i = cC
		j = e
		k = f
		l = fA
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fB
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aU
	t = Fn7449(m, k2, c+60, -2147483647, fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	if t == 0 {
		g = b
		h = c
		i = cC
		j = e
		k = f
		l = fA
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k3 = m.G20
	if fE == k3 {
		goto df
	}
	k4 = m.G21
	if fE != k4 {
		goto dg
	}
df:
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if fF <= 1073741823 {
		goto dh
	}
	o = t
	bI = 0
	a6 = 0
E:
	D = 0
	at = bI
F:
	if a6 != 0 {
		goto di
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k8 = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if k7 != k8 {
		goto dj
	}
	if fK <= at {
		goto m
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(k9+at<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fL < 1073741824 {
		fN = fL
		cG = cE
		goto aU
	}
	cH = cE
aV:
	au = cH
	bJ = at + 1
dk:
	if D == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ld = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[131])))
	le = m.G5
	if cI == le {
		goto dl
	}
	fU = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	lg = m.G17
	if fU == lg {
		goto aW
	}
	if lf&268435456 == 0 {
		goto aW
	}
dl:
	lh = m.Env.PyNumber_Remainder(m, cI, au)
	a = m.M
	ag = lh
dm:
	fV = 263
	fW = 0
	if ag != 0 {
		goto dn
	}
	K = fW
	L = 0
	N = o
	O = au
	P = e
	Q = fV
	goto c
aS:
	kW = m.Env.PyList_Append(m, b, bD)
	a = m.M
	if kW != -1 {
		goto dc
	}
	g = b
	h = c
	i = 0
	j = e
	k = f
	l = 261
	goto a
dd:
	k0 = m.Env.PyObject_GetAttr(m, d, fy)
	a = m.M
	aU = k0
	goto de
aX:
	if 1073741823 < cD {
		o = bF
		bI = bG
		a6 = bH
		goto E
	}
	fJ = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fJ
	if fJ != 0 {
		o = bF
		bI = bG
		a6 = bH
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = bF
	bI = bG
	a6 = bH
	goto E
dg:
	bE = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bE != 0 {
		goto do
	}
	aB = t
	aC = 0
	aD = e
	aE = 262
	goto e
dh:
	fG = fF + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	fH = 0
	cD = fG
	bF = t
	bG = fH
	bH = fH
	goto aX
do:
	k5 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(k5)+112))
	if fI == 0 {
		c2 = t
		c3 = bE
		c4 = 0
		c5 = 262
		goto D
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(t)))
	cD = k6
	bF = bE
	bG = -1
	bH = fI
	goto aX
m:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fQ {
		u = D
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fR
	if fR != 0 {
		u = D
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = D
	goto C
di:
	fO = m.T0[a6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		au = fO
		bJ = at
		goto dk
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	la = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = Fn7464(m, fP, lb)
	a = m.M
	if lc != 0 {
		goto dp
	}
	c7 = o
	c8 = D
	c9 = e
	da = 262
	goto w
aU:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fN + 1
	cH = cG
	goto aV
dj:
	if fK <= at {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o+16+at<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fM {
		cH = cF
		goto aV
	}
	fN = fM
	cG = cF
	goto aU
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aW:
	li = m.Env.PyUnicode_Format(m, cI, au)
	a = m.M
	ag = li
	goto dm
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fX <= bK {
		goto aY
	}
	if bK <= fX>>1 {
		goto aY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fY {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lj+bK<<2))) = ag
dr:
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fZ {
		D = au
		at = bJ
		goto F
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f0
	if f0 != 0 {
		D = au
		at = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	D = au
	at = bJ
	goto F
aY:
	lk = m.Env.PyList_Append(m, b, ag)
	a = m.M
	if lk != -1 {
		goto dr
	}
	K = fW
	L = ag
	N = o
	O = au
	P = e
	Q = fV
	goto c
c8:
	lo = m.Env.PyObject_GetAttr(m, d, f1)
	a = m.M
	E = lo
	goto c9
da:
	lp = m.G31
	if E == lp {
		goto aZ
	}
	lq = m.G30
	if E == lq {
		goto aZ
	}
	lr = m.G5
	if E != lr {
		goto ds
	}
aZ:
	ls = m.G31
	f5 = base.B2i32(E == ls)
dt:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	if f5 == 0 {
		w = u
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lt = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[132])))
	if f8 <= bL {
		goto a1
	}
	if bL <= f8>>1 {
		goto a1
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f9 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL + 1
	lu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lu+bL<<2))) = bM
dv:
	lw = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[129])))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if gb == 0 {
		goto dw
	}
	ly = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, ga)
	a = m.M
	aV = ly
dx:
	gc = 266
	if aV == 0 {
		g = b
		h = c
		i = u
		j = e
		k = f
		l = gc
		goto a
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gd
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	v = Fn7449(m, lB, c+60, -2147483647, gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a2:
	if v == 0 {
		g = b
		h = c
		i = u
		j = e
		k = f
		l = gc
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lC = m.G20
	if gg == lC {
		goto dy
	}
	lD = m.G21
	if gg != lD {
		goto dz
	}
dy:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if gh <= 1073741823 {
		goto dA
	}
	p = v
	bR = 0
	a7 = 0
H:
	av = bR
	F = u
I:
	if a7 != 0 {
		goto dB
	}
	lG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lH = m.G20
	gn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if lG != lH {
		goto dC
	}
	if gn <= av {
		goto o
	}
	lI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(lI+av<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(cL)))
	if gp < 1073741824 {
		gr = gp
		cN = cL
		goto a3
	}
	cO = cL
a4:
	bS = av + 1
	aw = cO
dD:
	if F == 0 {
		goto J
	}
	gw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gw {
		goto J
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gx
	if gx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	lM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[131])))
	lN = m.G5
	if cP == lN {
		goto dE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(gy)+84))
	lP = m.G17
	if gy == lP {
		goto a5
	}
	if lO&268435456 == 0 {
		goto a5
	}
dE:
	lQ = m.Env.PyNumber_Remainder(m, cP, aw)
	a = m.M
	ah = lQ
dF:
	if ah != 0 {
		goto dG
	}
	R = p
	S = 0
	T = aw
	U = e
	V = 267
	goto b
ds:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto dt
	}
	K = f3
	L = 0
	N = E
	O = u
	P = e
	Q = 264
	goto c
n:
	lU = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[133])))
	lV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if gE == 0 {
		goto dH
	}
	lW = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, d, gD)
	a = m.M
	G = lW
dI:
	if G != 0 {
		goto dJ
	}
	g = b
	h = c
	i = w
	j = e
	k = f
	l = 268
	goto a
a1:
	lv = m.Env.PyList_Append(m, b, bM)
	a = m.M
	if lv != -1 {
		goto dv
	}
	g = b
	h = c
	i = u
	j = e
	k = f
	l = 265
	goto a
dw:
	lz = m.Env.PyObject_GetAttr(m, d, ga)
	a = m.M
	aV = lz
	goto dx
a6:
	if 1073741823 < cK {
		p = bO
		bR = bP
		a7 = bQ
		goto H
	}
	gm = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gm
	if gm != 0 {
		p = bO
		bR = bP
		a7 = bQ
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = bO
	bR = bP
	a7 = bQ
	goto H
dz:
	gk = 266
	cJ = 0
	bN = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bN == cJ {
		c2 = cJ
		c3 = v
		c4 = u
		c5 = gk
		goto D
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lE)+112))
	if gl == 0 {
		K = bN
		L = cJ
		N = v
		O = u
		P = e
		Q = gk
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(v)))
	bO = bN
	bP = -1
	cK = lF
	bQ = gl
	goto a6
dA:
	gi = gh + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	gj = 0
	bO = v
	bP = gj
	cK = gi
	bQ = gj
	goto a6
o:
	gu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gu {
		w = F
		goto n
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gv
	if gv != 0 {
		w = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = F
	goto n
dB:
	gs = m.T0[a7].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if gs != 0 {
		bS = av
		aw = gs
		goto dD
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto o
	}
	lJ = m.G22
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn7464(m, gt, lK)
	a = m.M
	if lL != 0 {
		goto dK
	}
	R = p
	S = 0
	T = F
	U = e
	V = 266
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(cN))) = gr + 1
	cO = cN
	goto a4
dC:
	if gn <= av {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p+16+av<<2)))
	gq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gq {
		cO = cM
		goto a4
	}
	gr = gq
	cN = cM
	goto a3
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
a5:
	lR = m.Env.PyUnicode_Format(m, cP, aw)
	a = m.M
	ah = lR
	goto dF
dG:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gz <= bT {
		goto a7
	}
	if bT <= gz>>1 {
		goto a7
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT + 1
	lS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(lS+bT<<2))) = ah
dM:
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		av = bS
		F = aw
		goto I
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		av = bS
		F = aw
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	av = bS
	F = aw
	goto I
a7:
	lT = m.Env.PyList_Append(m, b, ah)
	a = m.M
	if lT != -1 {
		goto dM
	}
	K = p
	L = 0
	N = ah
	O = aw
	P = e
	Q = 267
	goto c
dH:
	lX = m.Env.PyObject_GetAttr(m, d, gD)
	a = m.M
	G = lX
	goto dI
dJ:
	lY = m.G31
	if G == lY {
		goto a8
	}
	lZ = m.G30
	if G == lZ {
		goto a8
	}
	l4 = m.G5
	if G != l4 {
		goto dN
	}
a8:
	l5 = m.G31
	gH = base.B2i32(G == l5)
dO:
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	if gH == 0 {
		y = w
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l6 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[134])))
	if gK <= bU {
		goto ba
	}
	if bU <= gK>>1 {
		goto ba
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gL {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l7+bU<<2))) = bV
dQ:
	l9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[133])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gN == 0 {
		goto dR
	}
	mb = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, d, gM)
	a = m.M
	aW = mb
dS:
	gO = 270
	if aW == 0 {
		g = b
		h = c
		i = w
		j = e
		k = f
		l = gO
		goto a
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gP
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aW
	x = Fn7449(m, me, c+60, -2147483647, gP)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bb:
	if x == 0 {
		g = b
		h = c
		i = w
		j = e
		k = f
		l = gO
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mf = m.G20
	if gS == mf {
		goto dT
	}
	mg = m.G21
	if gS != mg {
		goto dU
	}
dT:
	gT = *(*int32)(unsafe.Add(a, uint32(x)))
	if gT <= 1073741823 {
		goto dV
	}
	q = x
	b0 = 0
	a8 = 0
K:
	H = w
	ax = b0
L:
	if a8 != 0 {
		goto dW
	}
	mj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mk = m.G20
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mj != mk {
		goto dX
	}
	if gZ <= ax {
		goto q
	}
	ml = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ml+ax<<2)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if g0 < 1073741824 {
		g2 = g0
		cT = cR
		goto bc
	}
	cU = cR
bd:
	ay = cU
	b1 = ax + 1
dY:
	if H == 0 {
		goto M
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g7 {
		goto M
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g8
	if g8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	mp = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[131])))
	mq = m.G5
	if cV == mq {
		goto dZ
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	ms = m.G17
	if g9 == ms {
		goto be
	}
	if mr&268435456 == 0 {
		goto be
	}
dZ:
	mt = m.Env.PyNumber_Remainder(m, cV, ay)
	a = m.M
	ai = mt
d0:
	if ai != 0 {
		goto d1
	}
	aB = q
	aC = ay
	aD = e
	aE = 271
	goto e
dN:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gF <= gG {
		gH = gG
		goto dO
	}
	aY = G
	aZ = gF
	a0 = w
	a1 = e
	a2 = 268
	goto j
p:
	mx = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[135])))
	my = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if hf == 0 {
		goto d2
	}
	mz = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, d, he)
	a = m.M
	I = mz
d3:
	if I != 0 {
		goto d4
	}
	g = b
	h = c
	i = y
	j = e
	k = f
	l = 272
	goto a
ba:
	l8 = m.Env.PyList_Append(m, b, bV)
	a = m.M
	if l8 != -1 {
		goto dQ
	}
	g = b
	h = c
	i = w
	j = e
	k = f
	l = 269
	goto a
dR:
	mc = m.Env.PyObject_GetAttr(m, d, gM)
	a = m.M
	aW = mc
	goto dS
bf:
	if 1073741823 < cQ {
		q = bX
		b0 = bY
		a8 = bZ
		goto K
	}
	gY = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gY
	if gY != 0 {
		q = bX
		b0 = bY
		a8 = bZ
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = bX
	b0 = bY
	a8 = bZ
	goto K
dU:
	gW = 270
	bW = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bW != 0 {
		goto d5
	}
	R = x
	S = 0
	T = w
	U = e
	V = gW
	goto b
dV:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gU
	gV = 0
	bX = x
	cQ = gU
	bY = gV
	bZ = gV
	goto bf
d5:
	mh = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mh)+112))
	if gX == 0 {
		R = x
		S = bW
		T = w
		U = e
		V = gW
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = bW
	cQ = mi
	bY = -1
	bZ = gX
	goto bf
q:
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g5 {
		y = H
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g6
	if g6 != 0 {
		y = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = H
	goto p
dW:
	g3 = m.T0[a8].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if g3 != 0 {
		ay = g3
		b1 = ax
		goto dY
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto q
	}
	mm = m.G22
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = Fn7464(m, g4, mn)
	a = m.M
	if mo != 0 {
		goto d6
	}
	aB = q
	aC = H
	aD = e
	aE = 270
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(cT))) = g2 + 1
	cU = cT
	goto bd
dX:
	if gZ <= ax {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q+16+ax<<2)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < g1 {
		cU = cS
		goto bd
	}
	g2 = g1
	cT = cS
	goto bc
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
be:
	mu = m.Env.PyUnicode_Format(m, cV, ay)
	a = m.M
	ai = mu
	goto d0
d1:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ha <= b2 {
		goto bg
	}
	if b2 <= ha>>1 {
		goto bg
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = hb + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2 + 1
	mv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+b2<<2))) = ai
d8:
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		H = ay
		ax = b1
		goto L
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		H = ay
		ax = b1
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	H = ay
	ax = b1
	goto L
bg:
	mw = m.Env.PyList_Append(m, b, ai)
	a = m.M
	if mw != -1 {
		goto d8
	}
	R = ai
	S = q
	T = ay
	U = e
	V = 271
	goto b
d2:
	mA = m.Env.PyObject_GetAttr(m, d, he)
	a = m.M
	I = mA
	goto d3
d4:
	mB = m.G31
	if I == mB {
		goto bh
	}
	mC = m.G30
	if I == mC {
		goto bh
	}
	mD = m.G5
	if I != mD {
		goto d9
	}
bh:
	mE = m.G31
	hh = base.B2i32(I == mE)
ea:
	hi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hi {
		goto bi
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hj
	if hj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bi:
	if hh == 0 {
		ba = y
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[136])))
	if hk <= b3 {
		goto bj
	}
	if b3 <= hk>>1 {
		goto bj
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hl {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hl + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3 + 1
	mG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mG+b3<<2))) = b4
ec:
	mI = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[135])))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if hn == 0 {
		goto ed
	}
	mK = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, d, hm)
	a = m.M
	aX = mK
ee:
	ho = 274
	if aX == 0 {
		g = b
		h = c
		i = y
		j = e
		k = f
		l = ho
		goto a
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hp
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	z = Fn7449(m, mN, c+60, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto bk
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bk:
	if z == 0 {
		g = b
		h = c
		i = y
		j = e
		k = f
		l = ho
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mO = m.G20
	if hs == mO {
		goto ef
	}
	mP = m.G21
	if hs != mP {
		goto eg
	}
ef:
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	if ht <= 1073741823 {
		goto eh
	}
	r = z
	b9 = 0
	a9 = 0
N:
	J = y
	az = b9
O:
	if a9 != 0 {
		goto ei
	}
	mS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mT = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mS != mT {
		goto ej
	}
	if hy <= az {
		goto s
	}
	mU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(mU+az<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if hz < 1073741824 {
		hB = hz
		cZ = cX
		goto bl
	}
	c0 = cX
bm:
	ca = az + 1
	aA = c0
ek:
	if J == 0 {
		goto P
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hG {
		goto P
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hH
	if hH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	mY = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[131])))
	mZ = m.G5
	if c1 == mZ {
		goto el
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	m1 = m.G17
	if hI == m1 {
		goto bn
	}
	if m0&268435456 == 0 {
		goto bn
	}
el:
	m2 = m.Env.PyNumber_Remainder(m, c1, aA)
	a = m.M
	aj = m2
em:
	hJ = 275
	hK = 0
	if aj != 0 {
		goto en
	}
	K = hK
	L = 0
	N = r
	O = aA
	P = e
	Q = hJ
	goto c
d9:
	hg = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= hg {
		hh = hg
		goto ea
	}
	aN = I
	aO = y
	aP = e
	aQ = 272
	goto h
r:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[137])))
	hP = m.Env.PyUnicode_Join(m, m7, b)
	a = m.M
	if hP == 0 {
		goto eo
	}
	cd = b
	bc = c
	bd = ba
	be = e
	bf = hP
	goto bw
bj:
	mH = m.Env.PyList_Append(m, b, b4)
	a = m.M
	if mH != -1 {
		goto ec
	}
	g = b
	h = c
	i = y
	j = e
	k = f
	l = 273
	goto a
ed:
	mL = m.Env.PyObject_GetAttr(m, d, hm)
	a = m.M
	aX = mL
	goto ee
bo:
	if 1073741823 < cW {
		r = b6
		b9 = b7
		a9 = b8
		goto N
	}
	hx = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hx
	if hx != 0 {
		r = b6
		b9 = b7
		a9 = b8
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = b6
	b9 = b7
	a9 = b8
	goto N
eg:
	b5 = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if b5 != 0 {
		goto ep
	}
	aB = z
	aC = y
	aD = e
	aE = 274
	goto e
eh:
	hu = ht + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hu
	hv = 0
	cW = hu
	b6 = z
	b7 = hv
	b8 = hv
	goto bo
ep:
	mQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	if hw == 0 {
		c2 = z
		c3 = b5
		c4 = y
		c5 = 274
		goto D
	}
	mR = *(*int32)(unsafe.Add(a, uint32(z)))
	cW = mR
	b6 = b5
	b7 = -1
	b8 = hw
	goto bo
s:
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		ba = J
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF != 0 {
		ba = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ba = J
	goto r
ei:
	hC = m.T0[a9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if hC != 0 {
		ca = az
		aA = hC
		goto ek
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto s
	}
	mV = m.G22
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn7464(m, hD, mW)
	a = m.M
	if mX != 0 {
		goto eq
	}
	c7 = r
	c8 = J
	c9 = e
	da = 274
	goto w
bl:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hB + 1
	c0 = cZ
	goto bm
ej:
	if hy <= az {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r+16+az<<2)))
	hA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hA {
		c0 = cY
		goto bm
	}
	hB = hA
	cZ = cY
	goto bl
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bn:
	m3 = m.Env.PyUnicode_Format(m, c1, aA)
	a = m.M
	aj = m3
	goto em
en:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hL <= cb {
		goto bp
	}
	if cb <= hL>>1 {
		goto bp
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hM + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb + 1
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(m4+cb<<2))) = aj
es:
	hN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hN {
		J = aA
		az = ca
		goto O
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hO
	if hO != 0 {
		J = aA
		az = ca
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	J = aA
	az = ca
	goto O
bp:
	m5 = m.Env.PyList_Append(m, b, aj)
	a = m.M
	if m5 != -1 {
		goto es
	}
	K = hK
	L = aj
	N = r
	O = aA
	P = e
	Q = hJ
	goto c
eo:
	g = b
	h = c
	i = ba
	j = e
	k = f
	l = 276
	goto a
}
func Fn8334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jc, b, jd, b7, b8, dq, b9, je, jf, aa, bn, jg, jh, ji, bo int32
	var dr, d, ds, dt, du, jj, ca, jk, aO, dv, bp, jl, jm, jn, dw, dx int32
	var dy, jo, jp, jq, dz, cb, dA, G, jr, js, bq, cc, dB, dC, dD, dE int32
	var av, aP, dF, dG, dH, c, dI, dJ, dK, dL, dM, cd, aQ, jt, ju, jv int32
	var jw, dN, dO, dP, jx, dQ, jy, dR, jz, jA, l, aR, ab, dS, jB, ce int32
	var jC, aS, dT, dU, jD, jE, jF, dV, B, jG, dW, jH, dX, jI, jJ, y int32
	var dY, dZ, jK, jL, br, cf, d0, d1, d2, d3, aT, aw, d4, d5, jM, jN int32
	var z, d6, d7, d8, d9, cg, jO, jP, ea, bs, eb, jQ, ec, jR, jS, jT int32
	var ch, bt, ed, ee, ef, eg, eh, ei, ej, ek, ax, H, jU, ci, ac, jV int32
	var el, cj, em, ck, en, jW, ad, n, o, eo, ep, jX, cl, jY, aU, eq int32
	var er, jZ, j0, j1, cm, cn, co, I, j2, j3, bu, bv, es, et, eu, ev int32
	var ay, aV, ew, ex, k, ey, ez, bw, eA, eB, eC, j4, j5, eD, eE, bx int32
	var eF, j6, eG, by, eH, eI, aW, j7, j8, j9, ka, cp, eJ, eK, kb, kc int32
	var kd, cq, aX, eL, aY, eM, cr, cs, eN, eO, eP, r, eQ, eR, ct, ke int32
	var cu, J, aZ, eS, eT, eU, eV, kf, eW, eX, kg, kh, ki, kj, kk, eY int32
	var eZ, f, e, e0, e1, e2, e3, e4, e5, e6, e7, e8, kl, km, e9, bz int32
	var fa, kn, fb, ko, kp, kq, cv, bA, fc, fd, kr, fe, ks, ff, kt, ku int32
	var s, bB, fg, cw, kv, kw, t, fh, cx, fi, fj, fk, fl, fm, kx, ky int32
	var ae, fn, cy, fo, fp, fq, cz, kz, fr, kA, fs, kB, kC, ft, fu, fv int32
	var fw, kD, kE, kF, kG, fx, fy, fz, fA, bC, h, fB, kH, fC, kI, kJ int32
	var kK, kL, a0, cA, fD, fE, kM, fF, kN, kO, kP, kQ, kR, fG, kS, fH int32
	var kT, a1, fI, fJ, kU, fK, bD, fL, fM, cB, kV, fN, kW, fO, kX, kY int32
	var cC, a2, cD, kZ, k0, K, k1, fP, k2, fQ, k3, k4, u, fR, fS, k5 int32
	var az, fT, k6, k7, cE, L, fU, fV, fW, k8, k9, fX, la, lb, lc, ld int32
	var le, lf, aA, a3, fY, fZ, cF, cG, f0, f1, bE, af, bF, bG, lg, lh int32
	var f2, f3, f4, f5, cH, a4, bH, li, f6, f7, f8, f9, bI, ga, lj, lk int32
	var N, ll, lm, a5, a6, gb, gc, cI, cJ, gd, ge, ag, a7, bJ, bK, a8 int32
	var gf, gg, gh, gi, gj, ln, lo, aB, cK, cL, lp, lq, aC, gk, gl, gm int32
	var lr, gn, gp, a9, ls, lt, O, ba, gq, gr, gs, lu, lv, lw, lx, ly int32
	var lz, lA, bb, lB, lC, lD, lE, aD, bc, gt, gu, cM, cN, gv, gw, ah int32
	var bd, bL, bM, aE, gx, gy, gz, gA, bN, lF, gB, gC, gD, gE, gF, gG int32
	var cO, cP, cQ, cR, p, q, cS, gH, gI, ai, aj, ak, gJ, v, w, bO int32
	var gK, gL, gM, gN, bP, gO, gP, gQ, gR, P, cT, gS, aF, gT, aG, gU int32
	var C, g, gV, lG, cU, lH, be, gW, gX, lI, lJ, lK, gY, D, lL, gZ int32
	var lM, g0, lN, lO, i, cV, g1, g2, lP, lQ, lR, lS, g3, lT, g4, cW int32
	var g5, cX, cY, g6, g7, cZ, g8, lU, bf, g9, c0, c1, ha, lV, hb, c2 int32
	var aH, lW, lX, lY, bQ, c3, hc, c4, hd, lZ, he, c5, hf, l4, hg, bg int32
	var c6, l5, bR, hh, hi, l6, l7, bS, hj, hk, hl, hm, hn, ho, Q, c7 int32
	var hp, l8, hq, l9, ma, j, hr, mb, c8, mc, bh, hs, ht, md, me, mf int32
	var hu, E, mg, hv, mh, hw, mi, mj, x, hx, hy, mk, aI, hz, ml, mm int32
	var c9, R, hA, hB, hC, hD, mn, mo, hE, mp, mq, mr, ms, mt, mu, da int32
	var db, hF, hG, hH, hI, bi, aJ, hJ, hK, A, hL, hM, hN, hO, hP, hQ int32
	var mv, mw, hR, bT, hS, mx, hT, my, mz, mA, hU, bU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, mB, dc, mC, bj, h3, h4, mD, mE, mF, h5, F, mG int32
	var mH, dd, de, h6, h7, h8, h9, bk, aK, ia, ib, bV, ic, id, ie, ig int32
	var ih, ii, ij, df, ik, il, dg, im, in, dh, io, ip, iq, bW, ir, is int32
	var it, iu, iv, di, iw, ix, S, T, dj, iy, bX, bY, dk, al, am, an int32
	var ao, ap, iz, bZ, iA, iB, iC, iD, iE, iF, iG, aq, ar, iH, iI, iJ int32
	var iK, iL, iM, aL, aM, U, V, W, bl, X, aN, b0, iN, iO, iP, iQ int32
	var b1, iR, iS, iT, iU, b2, iV, iW, iX, iY, iZ, i0, i1, dl, i2, i3 int32
	var dm, i4, mI, b3, b4, dn, do, b5, i5, as, at, au, i6, i7, Y, Z int32
	var i8, i9, b6, ja, jb, bm int32
	var mJ int64
	_, _, _, _, _, _, _, _, _ = ji, jn, ka, kd, ki, ld, ly, l7, ms
	dp = 0
	jc = m.G0
	b = jc - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	jd = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(jd)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mJ
	if l3 == dp {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 < 0 {
		goto g
	}
	if b7 == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp + 35613
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 98896
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, bp+98279, b+96)
	a = m.M
g:
	dA = m.G1
	Fn7966(m, dA+35586, 2759, dA+1698)
	a = m.M
	bm = 0
m:
	m.G0 = b + 176
	return bm
h:
	if Z == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b6 == 0 {
		bm = Y
		goto m
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		bm = Y
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		bm = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bm = Y
	goto m
n:
	if at == 0 {
		Y = as
		Z = au
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i6 {
		Y = as
		Z = au
		goto h
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i7
	if i7 != 0 {
		Y = as
		Z = au
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = as
	Z = au
	goto h
ap:
	if 1073741823 < do {
		as = b3
		at = b4
		au = b5
		goto n
	}
	i5 = do + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i5
	if i5 != 0 {
		as = b3
		at = b4
		au = b5
		goto n
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	as = b3
	at = b4
	au = b5
	goto n
aq:
	mI = *(*int32)(unsafe.Add(a, uint32(dm)))
	b3 = i2
	b4 = i3
	dn = dm
	do = mI
	b5 = i4
	goto ap
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b0 == 0 {
		goto u
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iN {
		goto u
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iO
	if iO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	iP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iP {
		goto v
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iQ
	if iQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b1 == 0 {
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto w
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iX {
		goto z
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iY
	if iY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iZ {
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i0
	if i0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	i1 = m.G1
	Fn7966(m, i1+35586, bl, i1+1698)
	a = m.M
	dl = 0
	if aM == dl {
		as = dl
		at = aL
		au = aN
		goto n
	}
	i2 = dl
	i3 = aL
	dm = aM
	i4 = aN
	goto aq
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = m.G31
	if d == jt {
		goto ar
	}
	ju = m.G30
	if d == ju {
		goto ar
	}
	jv = m.G5
	if d != jv {
		goto bw
	}
ar:
	jw = m.G31
	dP = base.B2i32(d == jw)
bx:
	if dP != 0 {
		goto by
	}
	jx = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[139])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dR == 0 {
		goto bz
	}
	jz = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	l = jz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l
	aR = 0
	ab = 2765
	if l == aR {
		aq = aR
		ar = ab
		goto c
	}
	dS = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[140])))
	ce = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[141])))
	jC = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jB, ce, jC)
	a = m.M
	if aS == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dT {
		B = aS
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT + 1
	B = aS
as:
	jG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[142])))
	jH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dX == 0 {
		goto bC
	}
	jI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, B, dW)
	a = m.M
	y = jI
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	if y != 0 {
		goto bE
	}
	iI = aR
	iJ = B
	iK = ab
	iL = 0
bF:
	iM = 0
	aL = iM
	aM = c
	U = iI
	V = iJ
	W = iM
	bl = iK
	X = iL
	aN = d
	goto i
B:
	aQ = 0
	aL = aQ
	aM = aQ
	U = cd
	V = aQ
	W = aQ
	bl = 2763
	X = aQ
	aN = d
	goto i
at:
	jr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	js = m.G43
	if jr == js {
		goto bG
	}
	av = 0
	aP = G
	dF = b + 156
	dG = -2147483648
bH:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	c = Fn7958(m, aP, dF, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if av == dH {
		goto C
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	if c != 0 {
		goto bv
	}
	cd = dM
	goto B
bI:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto av
	}
	jo = m.G11
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dy, jp)
	a = m.M
	if jq != 0 {
		goto bJ
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	cd = dz
	goto B
bK:
	if aa == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bL:
	du = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[140])))
	ca = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[143])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jj, ca, jk)
	a = m.M
	if aO == 0 {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	G = aO
	goto at
an:
	if l2 != 1 {
		goto bu
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	d = bo
	goto D
ao:
	b9 = 0
	je = m.G1
	jf = Fn8112(m, l3, l1+l2<<2, b+152, b9, b+148, l2, b7, je+35613, b9)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if jf < b9 {
		goto bK
	}
	if l2 != 0 {
		d = aa
		goto D
	}
	if aa != 0 {
		d = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn + 35613
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn + 98896
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, bn+98279, b+128)
	a = m.M
	goto g
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ao
av:
	cb = Fn7969(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	if cb != 0 {
		G = cb
		goto at
	}
	cd = 0
	goto B
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bG:
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dB {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dB + 1
bP:
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dC + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	av = cc
	aP = bq
	dF = b + 152
	dG = 1
	goto bH
c:
	iH = 0
	iI = aq
	iJ = iH
	iK = ar
	iL = iH
	goto bF
bw:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bx
	}
	aq = dN
	ar = 2764
	goto c
by:
	ax = b + 156
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ci = jU
bR:
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ac == 0 {
		goto bS
	}
	jV = m.G5
	if ac != jV {
		goto bT
	}
bS:
	el = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if el != 0 {
		ci = el
		goto bR
	}
	cj = 0
	ad = cj
	n = cj
	o = cj
bU:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[140])))
	cl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[144])))
	jY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cl, jY)
	a = m.M
	if aU == eo {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	I = aU
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j3 = m.G43
	if j2 == j3 {
		goto bY
	}
	ay = 0
	aV = I
	ew = ax
	ex = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	k = Fn7958(m, aV, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if ay == 0 {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ey {
		goto E
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ez
	if ez != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	if k == 0 {
		cq = bw
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j4 = m.G21
	if eC == j4 {
		goto b0
	}
	j5 = m.G20
	if eC != j5 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eD != 2 {
		aW = eD
		goto ay
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eF {
		eG = eE
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eG = j6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eH + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	cr = bx
	cs = by
az:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aA
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cr
	e = cs
G:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	if n == e2 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if ad == 0 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto J
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	km = m.G20
	if kl != km {
		goto b4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e9 <= bz {
		goto aC
	}
	if bz <= e9>>1 {
		goto aC
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fa + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kn+bz<<2))) = f
o:
	kr = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[145])))
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if ff == 0 {
		goto b6
	}
	kt = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, f, fe)
	a = m.M
	s = kt
b7:
	bB = 2776
	if s == 0 {
		cS = bB
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fg + 1
b8:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	t = m.Env.PyObject_VectorcallMethod(m, kw, b+152, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto L
	}
	cx = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		fj = cx
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto L
	}
	fj = fi
b9:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t == 0 {
		p = cw
		q = bB
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fl + 1
ca:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	ae = m.Env.PyObject_VectorcallMethod(m, ky, b+152, int32(-2147483647), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if fn < 1073741824 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
M:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	if ae == cz {
		p = cz
		q = bB
		goto a
	}
	kz = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[148])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if fs == 0 {
		goto cc
	}
	kB = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, c, fr, ae)
	a = m.M
	ft = kB
cd:
	fu = 0
	if ft < fu {
		p = fu
		q = bB
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kD = m.G31
	if e == kD {
		goto aE
	}
	kE = m.G30
	if e == kE {
		goto aE
	}
	kF = m.G5
	if e != kF {
		goto ce
	}
aE:
	kG = m.G31
	fz = base.B2i32(e == kG)
cf:
	if fz != 0 {
		goto cg
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
	S = f
	T = e
d:
	i2 = c
	i3 = S
	dm = c
	i4 = T
	goto aq
bz:
	jA = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	l = jA
	goto bA
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto ch
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dU, jE)
	a = m.M
	if jF == 0 {
		aq = aR
		ar = ab
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dV = Fn7969(m, ce)
	a = m.M
	if dV == 0 {
		aq = aR
		ar = ab
		goto c
	}
	B = dV
	goto as
bC:
	jJ = m.Env.PyObject_GetAttr(m, B, dW)
	a = m.M
	y = jJ
	goto bD
bE:
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jL = m.G43
	if jK == jL {
		goto ci
	}
	aT = y
	aw = 0
	d4 = b + 156
	d5 = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jN
	z = Fn7958(m, aT, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	if aw == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	if z == cg {
		aq = cg
		ar = ab
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jP = m.G20
	if jO != jP {
		goto ck
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ea <= bs {
		goto aH
	}
	if bs <= ea>>1 {
		goto aH
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bs + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(jQ+bs<<2))) = z
p:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej <= 1073741823 {
		goto cm
	}
	Y = c
	Z = d
	goto h
ci:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aK
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	aT = br
	aw = cf
	d4 = b + 152
	d5 = 2
	goto cj
ck:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	ch = 0
	bt = m.Env.PyObject_VectorcallMethod(m, jT, b+152, int32(-2147483646), ch)
	a = m.M
	if bt == ch {
		aq = ch
		ar = ab
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto p
aH:
	ec = 0
	jR = m.Env.PyList_Append(m, l, z)
	a = m.M
	if jR < ec {
		aq = ec
		ar = ab
		goto c
	}
	goto p
cm:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	b3 = c
	b4 = 0
	dn = c
	do = ek
	b5 = d
	goto ap
bT:
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < em {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = em + 1
cp:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < en {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = en + 1
cq:
	jW = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	n = ck
	o = jW
	goto bU
e:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ad
	if bZ == 0 {
		goto O
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		goto O
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iB
	if iB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iC {
		goto P
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iD
	if iD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	iE = 0
	if o == iE {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iF {
		goto Q
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iG
	if iG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	aL = iE
	aM = c
	U = al
	V = am
	W = an
	bl = ao
	X = ap
	aN = d
	goto i
q:
	dk = 0
	al = bX
	am = dk
	an = dk
	ao = bY
	ap = dk
	goto e
aL:
	bX = 0
	bY = 2770
	goto q
R:
	iy = 0
	al = dj
	am = j
	an = iy
	ao = 2771
	ap = iy
	goto e
S:
	bX = 0
	bY = 2773
	goto q
b:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gM {
		goto U
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gN
	if gN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto V
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gO {
		goto V
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gP
	if gP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	P = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	if P != 0 {
		goto cr
	}
	gS = 0
	C = gS
	g = gS
X:
	gV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[140])))
	cU = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[141])))
	lH = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cU, lH)
	a = m.M
	if be == 0 {
		goto cs
	}
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		D = be
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gW + 1
	D = be
aM:
	lL = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[151])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if g0 == 0 {
		goto ct
	}
	lN = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, D, gZ)
	a = m.M
	i = lN
cu:
	if i != 0 {
		goto cv
	}
	cV = 0
	al = cV
	am = cV
	an = D
	ao = 2770
	ap = cV
	goto e
bV:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aN
	}
	jZ = m.G11
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, er, j0)
	a = m.M
	if j1 != 0 {
		goto cw
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	v = cm
	w = cm
	goto b
aN:
	cn = Fn7969(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	co = 0
	if cn == co {
		v = co
		w = co
		goto b
	}
	I = cn
	goto bX
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < es {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = es + 1
cx:
	et = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < et {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = et + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	ay = bu
	aV = bv
	ew = b + 152
	ex = 2
	goto bZ
b1:
	eP = 0
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == eP {
		v = bw
		w = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	ke = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ke)+112))
	J = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if J == ct {
		eS = ct
		goto cz
	}
	aZ = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	if aZ != 0 {
		goto cA
	}
	eS = 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	eV = 0
	kf = Fn8220(m)
	a = m.M
	if kf != 0 {
		v = J
		w = eV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	eW = m.G1
	if J != 0 {
		goto cB
	}
	eX = 24710
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kg = m.G25
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, eW+49421, b+80)
	a = m.M
	v = J
	w = eV
	goto b
cD:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	eL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL + 1
cE:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		cr = aX
		cs = aY
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eM + 1
	cr = aX
	cs = aY
	goto az
F:
	v = cq
	w = 0
	goto b
ay:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	j7 = m.G1
	j8 = m.G25
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+98363, b+48)
	a = m.M
	v = bw
	w = 0
	goto b
b0:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eI == 2 {
		goto cD
	}
	aW = eI
	goto ay
cF:
	cp = 0
	if aW < cp {
		cq = cp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eJ = m.G1
	if aW == 1 {
		goto cG
	}
	eK = 24710
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	kb = m.G25
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eJ+49421, b+64)
	a = m.M
	cq = cp
	goto F
cG:
	eK = 98896
	goto cH
cA:
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kk = Fn8223(m, kj, 2)
	a = m.M
	if 0 <= kk {
		goto cI
	}
	v = J
	w = r
	goto b
cB:
	eX = 98896
	goto cC
cI:
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		f = J
		e = aZ
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		f = J
		e = aZ
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = J
	e = aZ
	goto G
f:
	gJ = 0
	aL = f
	aM = c
	U = ai
	V = gJ
	W = gJ
	bl = aj
	X = ak
	aN = e
	goto i
aR:
	ai = gI
	aj = 2775
	ak = 0
	goto f
b4:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cv = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kq, b+152, int32(-2147483646), cv)
	a = m.M
	if bA == cv {
		gI = cv
		goto aR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto o
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fd
	if fd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	fb = 0
	ko = m.Env.PyList_Append(m, c, f)
	a = m.M
	if fb <= ko {
		goto o
	}
	gI = fb
	goto aR
b6:
	ku = m.Env.PyObject_GetAttr(m, f, fe)
	a = m.M
	s = ku
	goto b7
K:
	gH = 0
	ai = gH
	aj = cS
	ak = gH
	goto f
a:
	ai = p
	aj = q
	ak = 0
	goto f
cb:
	cy = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fp = cy
cK:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto M
cJ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		goto M
	}
	fp = fo
	goto cK
cc:
	kC = m.Env.PyObject_SetAttr(m, c, fr, ae)
	a = m.M
	ft = kC
	goto cd
ce:
	fx = 0
	fy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx <= fy {
		fz = fy
		goto cf
	}
	ai = fx
	aj = 2777
	ak = 0
	goto f
cg:
	bC = 0
	h = Fn8133(m, e, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	fB = 2779
	if h == bC {
		p = bC
		q = fB
		goto a
	}
	kH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[152])))
	if h != fC {
		goto cL
	}
	bD = 0
Y:
	fL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aS:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if bD == cB {
		goto cM
	}
	kV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[139])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fO == 0 {
		goto cN
	}
	kX = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	cC = kX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	a2 = 2780
	if cC == 0 {
		cS = a2
		goto K
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[141])))
	K = Fn7955(m, k0)
	a = m.M
	if K != 0 {
		goto cP
	}
	ai = 0
	aj = a2
	ak = cD
	goto f
cL:
	kI = m.G5
	if h == kI {
		bD = 1
		goto Y
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kK = m.G17
	if kJ != kK {
		goto cQ
	}
	kL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kL != 1 {
		goto cR
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cA = a0 & 32
	fD = int32(uint32(a0)>>2) & 7
	if fD == 1 {
		goto cS
	}
	if fD != 2 {
		goto cT
	}
	if cA == 0 {
		goto cU
	}
	if a0&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(h+fE))))
	a1 = kM
r:
	if a1 == 59 {
		fI = 2
		goto cX
	}
cR:
	fI = 3
cX:
	bD = base.B2i32(3 == fI)
	goto Y
cQ:
	fJ = 0
	kU = m.Env.PyObject_RichCompare(m, h, fC, int32(3))
	a = m.M
	fK = Fn8148(m, kU)
	a = m.M
	if fK < fJ {
		p = fJ
		q = fB
		goto a
	}
	bD = fK
	goto Y
cT:
	if cA == 0 {
		goto cY
	}
	if a0&64 != 0 {
		goto cZ
	}
	fG = 28
c0:
	fH = h + fG
c1:
	kT = *(*int32)(unsafe.Add(a, uint32(fH)))
	a1 = kT
	goto r
cU:
	kQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(kQ))))
	a1 = kR
	goto r
cS:
	if cA == 0 {
		goto c2
	}
	if a0&64 != 0 {
		goto c3
	}
	fF = 28
c4:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(h+fF))))
	a1 = kN
	goto r
cV:
	fE = 20
	goto cW
c2:
	kO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	a1 = kP
	goto r
c3:
	fF = 20
	goto c4
cY:
	kS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = kS
	goto c1
cZ:
	fG = 20
	goto c0
Z:
	aL = f
	aM = c
	U = cO
	V = 0
	W = cP
	bl = cQ
	X = cR
	aN = e
	goto i
cM:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[153])))
	aB = Fn7955(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	cK = 2785
	if aB == 0 {
		p = cB
		q = cK
		goto a
	}
	cL = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[154])))
	aC = Fn7965(m, aB, lq, cL)
	a = m.M
	if aC == cL {
		p = cL
		q = cK
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aT:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gm
	lr = Fn8211(m, c, aC)
	a = m.M
	if lr == -1 {
		gE = gm
		gF = aC
		gG = cK
		goto aU
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[155])))
	O = Fn7955(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	ba = 2786
	if O == a9 {
		p = a9
		q = ba
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gr == 0 {
		goto c5
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if gs != 0 {
		goto c6
	}
c5:
	lu = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = m.G1
	lw = m.G10
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_Format(m, lx, lv+67404, b+16)
	a = m.M
	ai = a9
	aj = ba
	ak = 0
	goto f
cN:
	kY = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	cC = kY
	goto cO
cP:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[156])))
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fQ == 0 {
		goto c7
	}
	k3 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, K, fP)
	a = m.M
	u = k3
c8:
	if u == 0 {
		ai = K
		aj = a2
		ak = cD
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	k5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[157])))
	fT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fT {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fT + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	cE = 0
	L = m.Env.PyObject_VectorcallMethod(m, k7, b+152, int32(-2147483646), cE)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fU {
		goto aX
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fV
	if fV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	if L != 0 {
		goto da
	}
	cO = 0
	cP = u
	cQ = 2782
	cR = cE
	goto Z
c7:
	k4 = m.Env.PyObject_GetAttr(m, K, fP)
	a = m.M
	u = k4
	goto c8
da:
	fW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k8 = m.G17
	if fW == k8 {
		goto db
	}
	k9 = m.G5
	if L != k9 {
		fX = m.G1
		la = *(*int32)(unsafe.Add(a, uint32(fW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = la
		lb = m.G10
		lc = *(*int32)(unsafe.Add(a, uint32(lb)))
		ld = m.Env.PyErr_Format(m, lc, fX+24481, b+32)
		a = m.M
		cO = L
		cP = u
		cQ = 2782
		cR = cE
		goto Z
	}
db:
	le = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lf = m.G43
	if le == lf {
		goto dc
	}
	bE = 0
	af = u
	bF = -2147483647
	bG = ax
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	lg = Fn7958(m, af, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn7932(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f2 {
		goto aY
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aZ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	cH = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a4 == cH {
		p = cH
		q = a2
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	li = Fn8211(m, bH, a4)
	a = m.M
	if li == -1 {
		p = cH
		q = a2
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a0:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a1
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	ga = 2783
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[159])))
	N = Fn7955(m, lk)
	a = m.M
	if N == bI {
		p = bI
		q = ga
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lm = m.G43
	if ll == lm {
		goto dd
	}
	ag = N
	a7 = 0
	bJ = -2147483646
	bK = ax
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = Fn7958(m, ag, bK, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	Fn7932(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	if a8 == 0 {
		cS = ga
		goto K
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
	S = f
	T = e
	goto d
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY + 1
de:
	fZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fZ + 1
df:
	cF = 2
	cG = b + 152
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bE = aA
	af = a3
	bF = cF
	bG = cG
	goto aa
dd:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gb {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gb + 1
dg:
	gc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gc {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc + 1
dh:
	cI = 3
	cJ = b + 152
	gd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gd {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	if ge != 0 {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = a5
	a7 = a6
	bJ = cI
	bK = cJ
	goto ab
aU:
	cO = gE
	cP = gF
	cQ = gG
	cR = 0
	goto Z
c6:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[160])))
	bb = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, e, lA)
	a = m.M
	if bb == 0 {
		p = a9
		q = ba
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lC = m.G43
	if lB == lC {
		goto di
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ah = lD
	bd = lE
	bL = -2147483647
	bM = ax
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	aE = Fn7958(m, ah, bM, bL)
	a = m.M
	Fn7932(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a5:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	if aE == bN {
		p = bN
		q = ba
		goto a
	}
	lF = Fn8211(m, c, aE)
	a = m.M
	if lF == -1 {
		gE = bN
		gF = aE
		gG = ba
		goto aU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
	S = f
	T = e
	goto d
di:
	aD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gt {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt + 1
dj:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	cM = 2
	cN = b + 152
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ah = aD
	bd = bc
	bL = cM
	bM = cN
	goto ac
cr:
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	gT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gT {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT + 1
dl:
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	if aG == 0 {
		C = 0
		g = aF
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gU {
		C = aG
		g = aF
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gU + 1
	C = aG
	g = aF
	goto X
cs:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto dm
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gX, lJ)
	a = m.M
	if lK == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gY = Fn7969(m, cU)
	a = m.M
	if gY == 0 {
		goto aL
	}
	D = gY
	goto aM
ct:
	lO = m.Env.PyObject_GetAttr(m, D, gZ)
	a = m.M
	i = lO
	goto cu
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	if g == i {
		bR = 1
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto ae
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lR&64 == 0 {
		goto ae
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < g3 {
		goto a8
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lT&64 == 0 {
		goto a8
	}
	g4 = 1
	if g == i {
		bf = g4
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cW == 0 {
		goto dn
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if 1 <= g5 {
		goto do
	}
	g9 = 0
dp:
	bR = g9
ad:
	hh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	if P == 0 {
		goto ba
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if l6 == C {
		goto ba
	}
	l7 = m.Env.PyException_SetTraceback(m, P, C)
	a = m.M
ba:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = P
	if bS == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if g == 0 {
		goto ag
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hl {
		goto ag
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hm
	if hm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if C == 0 {
		goto ah
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto ah
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	if bR != 0 {
		goto dq
	}
	bX = Q
	bY = 2769
	goto q
ae:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, g, i)
	a = m.M
	bR = l5
	goto ad
a8:
	if g3&67108864 == 0 {
		goto ae
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= c0 {
		goto dr
	}
	c6 = 0
bb:
	bR = c6
	goto ad
j:
	g9 = bf
	goto dp
dn:
	cZ = g
ds:
	if cZ == 0 {
		goto dt
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if g8 != i {
		cZ = g8
		goto ds
	}
	bf = g4
	goto j
do:
	cX = cW + 16
	cY = g5 + -1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	g7 = base.B2i32(g6 == i)
	if g6 == i {
		bf = g7
		goto j
	}
	if cY != 0 {
		cX = cX + 4
		cY = cY + -1
		goto du
	}
	bf = g7
	goto j
dt:
	lU = m.G14
	bf = base.B2i32(i == lU)
	goto j
dr:
	c1 = i + 16
	ha = c0
dv:
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if g == lV {
		goto dw
	}
	hb = ha + -1
	if hb != 0 {
		c1 = c1 + 4
		ha = hb
		goto dv
	}
	c2 = 0
dx:
	aH = *(*int32)(unsafe.Add(a, uint32(i+16+c2<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if lY&64 == 0 {
		goto k
	}
	bQ = 1
	if g == aH {
		bg = bQ
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if c3 == 0 {
		goto dy
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if hc < 1 {
		goto k
	}
	c4 = c3 + 16
	hd = hc
dz:
	lZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lZ == aH {
		bg = bQ
		goto l
	}
	he = hd + -1
	if he == 0 {
		goto k
	}
	c4 = c4 + 4
	hd = he
	goto dz
dw:
	c6 = 1
	goto bb
l:
	c6 = bg
	goto bb
dA:
	bg = 0
	goto l
k:
	hg = c2 + 1
	if hg != c0 {
		c2 = hg
		goto dx
	}
	goto dA
dy:
	c5 = g
dB:
	if c5 == 0 {
		goto dC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if hf != aH {
		c5 = hf
		goto dB
	}
	bg = bQ
	goto l
dC:
	l4 = m.G14
	if aH == l4 {
		bg = bQ
		goto l
	}
	goto k
dq:
	c7 = m.G1
	Fn7966(m, c7+35586, 2769, c7+1698)
	a = m.M
	Fn8126(m, H, b+164, b+172, b+168)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[139])))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hq == 0 {
		goto dD
	}
	l9 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	j = l9
dE:
	if j != 0 {
		goto dF
	}
	bX = Q
	bY = 2771
	goto q
dD:
	ma = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	j = ma
	goto dE
dF:
	hr = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[140])))
	c8 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[141])))
	mc = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c8, mc)
	a = m.M
	if bh == 0 {
		goto dG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hs {
		E = bh
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hs + 1
	E = bh
bc:
	mg = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[156])))
	mh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hw == 0 {
		goto dH
	}
	mi = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, E, hv)
	a = m.M
	x = mi
dI:
	if x != 0 {
		goto dJ
	}
	al = Q
	am = j
	an = 0
	ao = 2771
	ap = E
	goto e
dG:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto dK
	}
	md = m.G11
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, ht, me)
	a = m.M
	if mf == 0 {
		dj = Q
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hu = Fn7969(m, c8)
	a = m.M
	if hu == 0 {
		dj = Q
		goto R
	}
	E = hu
	goto bc
dH:
	mj = m.Env.PyObject_GetAttr(m, E, hv)
	a = m.M
	x = mj
	goto dI
dJ:
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	mk = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[161])))
	hz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hz + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	c9 = 0
	R = m.Env.PyObject_VectorcallMethod(m, mm, b+152, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	hC = 2772
	if R == 0 {
		al = x
		am = j
		an = c9
		ao = hC
		ap = 0
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mn = m.G17
	if hD == mn {
		goto dM
	}
	mo = m.G5
	if R != mo {
		hE = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = mp
		mq = m.G10
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, hE+24481, b)
		a = m.M
		al = x
		am = j
		an = c9
		ao = hC
		ap = R
		goto e
	}
dM:
	mt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mu = m.G43
	if mt == mu {
		goto dN
	}
	bi = x
	aJ = 0
	hJ = -2147483647
	hK = ax
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	A = Fn7958(m, bi, hK, hJ)
	a = m.M
	if aJ == 0 {
		goto ai
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hL {
		goto ai
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hM
	if hM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	hN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	hP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hP {
		goto bg
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hQ
	if hQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	if A != 0 {
		goto dP
	}
	dj = 0
	goto R
dN:
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
dQ:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
dR:
	hH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hH {
		goto bh
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hI
	if hI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bh:
	bi = da
	aJ = db
	hJ = 2
	hK = b + 152
	goto dO
dP:
	mv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mw = m.G20
	if mv != mw {
		goto dS
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hR <= bT {
		goto bi
	}
	if bT <= hR>>1 {
		goto bi
	}
	hS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hS {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hS + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = A
s:
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hY {
		goto bj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ
	if hZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	h2 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[140])))
	dc = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[159])))
	mC = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dc, mC)
	a = m.M
	if bj == 0 {
		goto dU
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		F = bj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h3 + 1
	F = bj
bl:
	mG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mH = m.G43
	if mG == mH {
		goto dV
	}
	bk = F
	aK = 0
	ia = -2147483646
	ib = ax
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	bV = Fn7958(m, bk, ib, ia)
	a = m.M
	if aK == 0 {
		goto aj
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	ie = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ie {
		goto bm
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ig
	if ig != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bm:
	if bV == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ih {
		goto bn
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ii
	if ii != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bn:
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ij + 1
dX:
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ik = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	im = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	io = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bq:
	iq = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ad
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ir
	if bW == ir {
		goto ak
	}
	is = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < is {
		goto ak
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = it
	if it != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	if n == 0 {
		goto al
	}
	iu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iu {
		goto al
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iv
	if iv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	di = 0
	if o == di {
		goto am
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto am
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	S = di
	T = d
	goto d
dY:
	hW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hW {
		goto s
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hX
	if hX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto s
br:
	al = hV
	am = j
	an = A
	ao = 2771
	ap = 0
	goto e
dS:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	hU = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+152, int32(-2147483646), hU)
	a = m.M
	if bU != 0 {
		goto dY
	}
	hV = hU
	goto br
bi:
	hT = 0
	my = m.Env.PyList_Append(m, j, A)
	a = m.M
	if my < hT {
		hV = hT
		goto br
	}
	goto s
dU:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto dZ
	}
	mD = m.G11
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, h4, mE)
	a = m.M
	if mF == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	h5 = Fn7969(m, dc)
	a = m.M
	if h5 == 0 {
		goto S
	}
	F = h5
	goto bl
dV:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < h6 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = h6 + 1
d0:
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h7 + 1
d1:
	h8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	bk = dd
	aK = de
	ia = 3
	ib = b + 152
	goto dW
am:
	S = di
	T = d
	goto d
}
