//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p46"
	"unsafe"
)

func Fn1151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bR, jT, b, dT, jU, cH, jV, bd, dU, dV, jW, jX, jY, dW, P, jZ int32
	var dX, j0, dY, j1, j2, I, cI, dZ, d0, d1, d2, j3, cJ, j4, be, d3 int32
	var d4, j5, j6, j7, d5, aL, j8, j9, bS, cK, d6, d7, d8, d9, bf, aM int32
	var ea, eb, e, ec, ed, ee, ef, eg, eh, q, ka, kb, kc, kd, ei, ej int32
	var ek, el, ke, cL, em, kf, aN, kg, kh, h, bg, en, eo, ep, eq, er int32
	var ki, kj, aO, kk, kl, i, bh, es, et, cM, eu, km, cN, kn, bi, ev int32
	var ew, ko, kp, kq, ex, Q, kr, ey, ks, ez, kt, ku, r, bj, cO, eA int32
	var eB, eC, kv, kw, bk, bl, eD, eE, cP, cQ, eF, eG, bT, al, aw, bU int32
	var eH, bV, eI, eJ, eK, eL, cR, eM, kx, ky, aP, bm, eN, eO, cS, cT int32
	var eP, eQ, am, ax, bW, bX, eR, cU, eS, eT, eU, eV, cV, bY, eW, kz int32
	var kA, bZ, cW, eX, eY, eZ, e0, e1, e2, e3, bn, kB, b0, e4, e5, cX int32
	var e6, e7, e8, e9, fa, b1, fb, kC, cY, fc, kD, aQ, kE, kF, d, bo int32
	var fd, fe, ff, f, bp, fg, fh, kG, kH, cZ, x, fi, fj, c0, fk, kI int32
	var kJ, fl, fm, fn, b2, kK, fo, c1, kL, c2, b3, b4, b5, fp, b6, g int32
	var bq, aR, fq, s, J, kM, kN, fr, kO, c3, fs, c4, ft, fu, c5, c6 int32
	var c7, fv, kP, kQ, kR, fw, fx, fy, fz, kS, c8, kT, br, fA, fB, kU int32
	var kV, kW, fC, c9, fD, ay, kX, fE, kY, fF, kZ, k0, K, fG, fH, fI int32
	var fJ, k1, k2, aS, aT, fK, fL, da, db, fM, fN, an, b7, az, b8, fO int32
	var fP, fQ, dc, fR, fS, aA, fT, fU, dd, t, bs, fV, fW, fX, fY, k3 int32
	var k4, c, fZ, f0, f1, f2, f3, f4, f5, f6, k5, k6, y, f7, f8, b9 int32
	var k7, bt, k8, k9, de, la, lb, lc, R, ld, le, lf, lg, lh, df, f9 int32
	var ga, gb, li, bu, gc, gd, ge, gf, gg, lj, dg, lk, bv, gh, gi, ll int32
	var lm, ln, gj, dh, aU, lo, di, aB, lp, gk, dj, gl, dk, gm, lq, aV int32
	var S, T, gn, lr, ls, bw, bx, gp, gq, dl, dm, gr, gs, z, ca, u int32
	var cb, gt, lt, aC, gu, ao, gv, gw, gx, gy, gz, gA, aD, gB, gC, gD int32
	var gE, L, gF, gG, gH, gI, lu, lv, ap, gJ, dn, gK, gL, gM, lw, lx int32
	var cc, cd, gN, gO, gP, gQ, by, gR, aW, gS, gT, v, gU, gV, gW, gX int32
	var gY, gZ, ce, g0, ly, lz, g1, g2, g3, g4, g5, g6, g7, g8, g9, do int32
	var ha, hb, cf, hc, hd, cg, he, hf, lA, lB, lC, lD, lE, aE, aF, hg int32
	var hh, hi, hj, dp, hk, hl, o, ch, hm, hn, w, dq, lF, aq, ar, lG int32
	var ho, lH, lI, lJ, lK, lL, dr, hp, ds, hq, lM, hr, dt, hs, lN, lO int32
	var du, lP, dv, lQ, as, lR, at, lS, ht, lT, lU, lV, lW, lX, dw, hu int32
	var dx, hv, lY, hw, dy, hx, lZ, l2, dz, ci, l3, dA, l4, bz, hy, hz int32
	var l5, l6, l7, hA, U, l8, hB, l9, hC, ma, mb, V, hD, hE, hF, mc int32
	var md, dB, dC, hG, hH, hI, hJ, aX, bA, hK, hL, me, mf, cj, hM, hN int32
	var hO, hP, hQ, hR, hS, aY, ck, cl, mg, mh, cm, hT, hU, hV, hW, hX int32
	var hY, cn, hZ, dD, mi, h0, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, co, j, h1, dE, bB, bC, au, mu, h2, h3, h4, dF, mv, p, aG int32
	var h5, h6, mw, cp, cq, dG, W, dH, h7, mx, h8, h9, dI, my, bD, dJ int32
	var ia, mz, ib, ic, mA, id, cr, cs, dK, ie, mB, ig, ih, mC, ii, mD int32
	var mE, mF, ij, ik, il, im, bE, mG, mH, N, in, io, ip, iq, mI, ir int32
	var bF, aZ, is, it, iu, mJ, mK, mL, mM, mN, mO, mP, mQ, iv, iw, ix int32
	var iy, a0, a1, k, l, n, iz, ct, iA, iB, iC, iD, bG, iE, iF, aH int32
	var mR, iG, mS, iH, mT, mU, X, iI, iJ, iK, iL, mV, mW, a2, bH, iM int32
	var iN, dL, dM, iO, iP, aI, cu, cv, cw, mX, mY, mZ, cx, iQ, iR, iS int32
	var iT, iU, cy, iV, iW, cz, m0, m1, av, cA, m2, iX, m3, iY, m4, m5 int32
	var O, iZ, i0, dN, a3, m6, m7, cB, dO, i1, i2, i3, i4, bI, dP, i5 int32
	var i6, bJ, i7, i8, i9, ja, jb, jc, cC, jd, je, dQ, jf, jg, Y, Z int32
	var aa, jh, cD, bK, bL, a4, A, B, C, D, E, F, G, H, ji, jj int32
	var jk, dR, bM, bN, bO, bP, bQ, dS, aJ, jl, jm, jn, jo, jp, jq, jr int32
	var aK, ab, a5, a6, a7, ac, ad, a8, ae, a9, ba, bb, cE, js, jt, ju int32
	var jv, jw, jx, cF, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, af, ag int32
	var ah, ai, aj, bc, ak, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS int32
	_, _, _ = lE, mh, mN
	bR = 0
	jT = m.G0
	b = jT - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	dT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	cH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	jV = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cH, jV)
	a = m.M
	if bd == bR {
		goto bC
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dU {
		P = bd
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dU + 1
	P = bd
ap:
	jZ = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[2])))
	j0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if dY == 0 {
		goto bD
	}
	j1 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, P, dX)
	a = m.M
	I = j1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cI = 108
	if I != 0 {
		goto bF
	}
	dZ = 0
	jo = P
	jp = cI
	jq = dZ
	jr = dZ
bG:
	aK = 0
	ab = jo
	a5 = aK
	a6 = aK
	a7 = jp
	ac = jq
	ad = jr
	a8 = aK
	ae = aK
	a9 = aK
	ba = aK
	bb = aK
g:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cE == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ab == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cF == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cG == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jE {
		goto C
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jF
	if jF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	jG = m.G1
	Fn1097(m, jG+16807, a7, jG+4038)
	a = m.M
	af = a6
	ag = ba
	ah = bb
	ai = a8
	aj = a9
	bc = 0
	ak = a5
h:
	if ah == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if ak == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	if ag == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if ai == 0 {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jN {
		goto G
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jO
	if jO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jP {
		goto H
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jQ
	if jQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if af == 0 {
		goto I
	}
	jR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jR {
		goto I
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jS
	if jS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	m.G0 = b + 48
	return bc
aq:
	jn = 0
	jo = jn
	jp = jl
	jq = jm
	jr = jn
	goto bG
ar:
	jl = 108
	jm = 0
	goto aq
bC:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bH
	}
	jW = m.G13
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dV, jX)
	a = m.M
	if jY == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dW = Fn1099(m, cH)
	a = m.M
	if dW == 0 {
		goto ar
	}
	P = dW
	goto ap
bD:
	j2 = m.Env.PyObject_GetAttr(m, P, dX)
	a = m.M
	I = j2
	goto bE
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[3])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cJ, j4)
	a = m.M
	if be == 0 {
		goto bI
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d3 {
		aL = be
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d3 + 1
	aL = be
at:
	j8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j9 = m.G27
	if j8 == j9 {
		goto bJ
	}
	bf = I
	aM = 0
	ea = b + 28
	eb = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	e = Fn1092(m, bf, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if aM == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	eg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
av:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if e == q {
		ab = q
		a5 = q
		a6 = q
		a7 = cI
		ac = q
		ad = q
		a8 = q
		ae = q
		a9 = q
		ba = q
		bb = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ka = m.G22
	if e == ka {
		goto aw
	}
	kb = m.G21
	if e == kb {
		goto aw
	}
	kc = m.G5
	if e != kc {
		goto bL
	}
aw:
	kd = m.G22
	ek = base.B2i32(e == kd)
bM:
	if ek != 0 {
		goto bN
	}
	el = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ke
	cL = 0
	em = 111
	kf = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[5])))
	aN = Fn1089(m, kf, b+24, 1)
	a = m.M
	if aN == cL {
		bK = em
		bL = cL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[4])))
	h = Fn1090(m, aN, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		bK = em
		bL = cL
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bg + 1
	if bg == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	er = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
	aO = Fn1089(m, kj, b+24, 1)
	a = m.M
	if aO == eq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[6])))
	i = Fn1090(m, aO, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bh + 1
	if bh == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
az:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	eu = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[0])))
	cN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[8])))
	kn = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, km, cN, kn)
	a = m.M
	if bi == cM {
		goto bO
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ev {
		Q = bi
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ev + 1
	Q = bi
aA:
	kr = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[9])))
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if ez == 0 {
		goto bP
	}
	kt = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, Q, ey)
	a = m.M
	r = kt
bQ:
	bj = 120
	if r != 0 {
		goto bR
	}
	cO = 0
	bM = Q
	bN = bj
	bO = cO
	bP = cO
	bQ = cO
k:
	dS = 0
	ab = bM
	a5 = h
	a6 = dS
	a7 = bN
	ac = bO
	ad = bP
	a8 = dS
	ae = bQ
	a9 = dS
	ba = i
	bb = e
	goto g
aB:
	jl = cI
	jm = 0
	goto aq
bI:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bS
	}
	j5 = m.G13
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, d4, j6)
	a = m.M
	if j7 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	d5 = Fn1099(m, cJ)
	a = m.M
	if d5 == 0 {
		goto aB
	}
	aL = d5
	goto at
bJ:
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < d6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = d6 + 1
bT:
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d8 {
		goto aC
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d9
	if d9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	bf = bS
	aM = cK
	ea = b + 24
	eb = 2
	goto bK
ay:
	aJ = 0
	ab = aJ
	a5 = h
	a6 = aJ
	a7 = 116
	ac = en
	ad = aJ
	a8 = aJ
	ae = aJ
	a9 = aJ
	ba = aJ
	bb = e
	goto g
aD:
	dR = 0
	bM = dR
	bN = jj
	bO = jk
	bP = dR
	bQ = dR
	goto k
aE:
	jj = 120
	jk = 0
	goto aD
b:
	ji = 0
	ab = A
	a5 = ji
	a6 = B
	a7 = C
	ac = D
	ad = E
	a8 = F
	ae = G
	a9 = H
	ba = ji
	bb = e
	goto g
i:
	a4 = 0
	A = a4
	B = a4
	C = bK
	D = bL
	E = a4
	F = a4
	G = a4
	H = a4
	goto b
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	bK = 109
	bL = ei
	goto i
bN:
	fb = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kC
	cY = 0
	fc = 123
	kD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[11])))
	aQ = Fn1089(m, kD, b+24, 1)
	a = m.M
	if aQ == cY {
		bK = fc
		bL = cY
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[10])))
	d = Fn1090(m, aQ, kF)
	a = m.M
	if d == 0 {
		bK = fc
		bL = cY
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
	if bo == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		goto aF
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fe
	if fe != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aF:
	ff = 0
	f = m.Env.PyList_New(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto bV
	}
	bp = 0
	A = bp
	B = bp
	C = 127
	D = ff
	E = bp
	F = d
	G = bp
	H = bp
	goto b
bO:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bW
	}
	ko = m.G13
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, ew, kp)
	a = m.M
	if kq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ex = Fn1099(m, cN)
	a = m.M
	if ex == 0 {
		goto aE
	}
	Q = ex
	goto aA
bP:
	ku = m.Env.PyObject_GetAttr(m, Q, ey)
	a = m.M
	r = ku
	goto bQ
bR:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aG
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eC + 1
bX:
	kv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kw = m.G27
	if kv == kw {
		goto bY
	}
	bT = b + 28
	al = 0
	aw = i
	bU = -2147483648
N:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	bV = Fn1092(m, aw, bT, bU)
	a = m.M
	if al == eH {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eK {
		goto aH
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eL
	if eL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if bV != 0 {
		goto bZ
	}
	cR = 0
	bM = cR
	bN = bj
	bO = cR
	bP = cR
	bQ = r
	goto k
bY:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE + 1
b1:
	cP = 1
	cQ = b + 24
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		bT = cQ
		al = bl
		aw = bk
		bU = cP
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		bT = cQ
		al = bl
		aw = bk
		bU = cP
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bT = cQ
	al = bl
	aw = bk
	bU = cP
	goto N
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eM + 1
b2:
	kx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ky = m.G27
	if kx == ky {
		goto b3
	}
	am = 0
	ax = h
	bW = b + 28
	bX = -2147483648
P:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	cU = Fn1092(m, ax, bW, bX)
	a = m.M
	if am == eR {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	eU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	if cU != 0 {
		goto b4
	}
	bM = bV
	bN = bj
	bO = cV
	bP = 0
	bQ = r
	goto k
b3:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN + 1
b5:
	eO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	cS = 1
	cT = b + 24
	eP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eP {
		am = bm
		ax = aP
		bW = cT
		bX = cS
		goto P
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ
	if eQ != 0 {
		am = bm
		ax = aP
		bW = cT
		bX = cS
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	am = bm
	ax = aP
	bW = cT
	bX = cS
	goto P
b4:
	bY = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bY
	if bY == 0 {
		bM = bV
		bN = bj
		bO = cV
		bP = cU
		bQ = r
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(eW))) = bV
	kz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kA = m.G27
	if kz == kA {
		goto b7
	}
	e1 = 0
	e2 = b + 28
	e3 = -2147483647
	bn = r
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e1
	kB = Fn1092(m, bn, e2, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kB
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b0 == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e8 {
		goto aK
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e9
	if e9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aK:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fa != 0 {
		goto b9
	}
	jj = bj
	jk = 0
	goto aD
b7:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	cW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eX + 1
ca:
	eY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eY + 1
cb:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eZ {
		goto aL
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e0
	if e0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	e1 = bZ
	e2 = b + 24
	e3 = 2
	bn = cW
	goto b8
b9:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	af = b1
	ag = i
	ah = e
	ai = b1
	aj = b1
	bc = fa
	ak = h
	goto h
bV:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fg + 1
cc:
	fh = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	cZ = 0
	x = m.Env.PyObject_VectorcallMethod(m, kH, b+24, int32(-2147483646), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	c0 = 128
	if x == 0 {
		goto aN
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kI = m.G28
	if fk == kI {
		goto cd
	}
	kJ = m.G29
	if fk != kJ {
		goto ce
	}
cd:
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	if fl <= 1073741823 {
		goto cf
	}
	b6 = 0
	g = x
	bq = 0
S:
	aR = b + 28
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fq
	s = fq
	J = b6
l:
	if bq != 0 {
		goto cg
	}
	kM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kN = m.G28
	fr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kM != kN {
		goto ch
	}
	if fr <= J {
		goto m
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(kO+J<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fs < 1073741824 {
		fu = fs
		c5 = c3
		goto aO
	}
	c6 = c3
aP:
	t = c6
	bs = J + 1
ci:
	if s == 0 {
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fV {
		goto T
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fW
	if fW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fX + 1
cj:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fY
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	c = m.Env.PyObject_VectorcallMethod(m, k4, b+24, int32(-2147483647), fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	if c != 0 {
		goto ck
	}
	f2 = 0
	A = f2
	B = t
	C = 129
	D = f1
	E = f2
	F = d
	G = g
	H = f
	goto b
aN:
	cD = 0
	A = cD
	B = cD
	C = c0
	D = cZ
	E = cD
	F = d
	G = cD
	H = f
	goto b
aR:
	if 1073741823 < c2 {
		b6 = b3
		g = b4
		bq = b5
		goto S
	}
	fp = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		b6 = b3
		g = b4
		bq = b5
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b6 = b3
	g = b4
	bq = b5
	goto S
ce:
	b2 = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if b2 == 0 {
		goto aN
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kK)+112))
	if fo != 0 {
		goto cl
	}
	c1 = 0
	A = c1
	B = c1
	C = c0
	D = cZ
	E = c1
	F = d
	G = b2
	H = f
	goto b
cf:
	fm = fl + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	fn = 0
	c2 = fm
	b3 = fn
	b4 = x
	b5 = fn
	goto aR
cl:
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	c2 = kL
	b3 = -1
	b4 = b2
	b5 = fo
	goto aR
c:
	jh = 0
	A = jh
	B = Y
	C = Z
	D = aa
	E = jh
	F = d
	G = g
	H = f
	goto b
aS:
	Y = jf
	Z = jg
	aa = 0
	goto c
U:
	Y = c
	Z = 130
	aa = dQ
	goto c
aT:
	mR = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[15])))
	mS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if iH == 0 {
		goto cm
	}
	mT = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, aH, iG)
	a = m.M
	X = mT
cn:
	iI = 131
	if X == 0 {
		jf = c
		jg = iI
		goto aS
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iJ {
		goto aU
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iK
	if iK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	mV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mW = m.G27
	if mV == mW {
		goto co
	}
	aI = X
	cu = iL
	cv = -2147483647
	cw = aR
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mY
	mZ = Fn1092(m, aI, cw, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mZ
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cx == 0 {
		goto W
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iQ {
		goto W
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iR
	if iR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
W:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cy == 0 {
		Y = c
		Z = iI
		aa = iS
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aW:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[8])))
	av = Fn1091(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	cA = 132
	if av == cz {
		Y = c
		Z = cA
		aa = cz
		goto c
	}
	m2 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[9])))
	m3 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if iY == 0 {
		goto cp
	}
	m4 = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, av, iX)
	a = m.M
	O = m4
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O == 0 {
		Y = c
		Z = cA
		aa = cz
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iZ {
		goto aX
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i0
	if i0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aX:
	dN = 0
	a3 = m.Env.PyList_New(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	if a3 == dN {
		Y = c
		Z = cA
		aa = dN
		goto c
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m7 = m.G27
	if m6 == m7 {
		goto cr
	}
	bI = O
	dP = 0
	i5 = -2147483647
	i6 = aR
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	bJ = Fn1092(m, bI, i6, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	Fn1082(m, dP)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aY:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ja {
		goto aZ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jb
	if jb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aZ:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jc
	if bJ == jc {
		Y = c
		Z = cA
		aa = i9
		goto c
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	jd = *(*int32)(unsafe.Add(a, uint32(g)))
	if jd <= 1073741823 {
		goto ct
	}
	af = c
	ag = cC
	ah = e
	ai = d
	aj = f
	bc = bJ
	ak = 0
	goto h
d:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ch == 0 {
		goto X
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hm {
		goto X
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hn
	if hn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
X:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	lF = m.G18
	if dq != 0 {
		goto cu
	}
	k = o
	l = 0
	n = w
a:
	iz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = aV
	if ct == 0 {
		goto Y
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iA {
		goto Y
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iB
	if iB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Y:
	if S == 0 {
		goto Z
	}
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iC {
		goto Z
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iD
	if iD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	bG = 0
	if T == bG {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iE {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iF
	if iF != 0 {
		A = bG
		B = c
		C = k
		D = l
		E = n
		F = d
		G = g
		H = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = bG
	B = c
	C = k
	D = l
	E = n
	F = d
	G = g
	H = f
	goto b
cv:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	dp = 136
	hk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hk {
		o = dp
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hl
	if hl != 0 {
		o = dp
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	o = dp
	goto d
a0:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	o = 142
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		o = aF
		goto d
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		o = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	o = aF
	goto d
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aE = aD
	aF = 135
	goto j
cw:
	lA = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA
	lB = m.G1
	lC = m.G10
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, lB+35994, b+16)
	a = m.M
	goto a1
cx:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hd
	cg = 137
	if u == hd {
		aE = z
		aF = cg
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		aE = z
		aF = cg
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		aE = z
		aF = cg
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aE = z
	aF = cg
	goto j
n:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hc
	o = cf
	goto d
cy:
	do = 134
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		cf = do
		goto n
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		cf = do
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	cf = do
	goto n
m:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fy
	fz = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[0])))
	c8 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[8])))
	kT = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, kS, c8, kT)
	a = m.M
	if br == fy {
		goto cz
	}
	fA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fA {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fA + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	ay = br
cB:
	kX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[9])))
	kY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fF == 0 {
		goto cC
	}
	kZ = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ay, fE)
	a = m.M
	K = kZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	fG = 149
	if K != 0 {
		goto cE
	}
	fT = fG
	fU = 0
cF:
	dd = 0
	A = dd
	B = s
	C = fT
	D = fU
	E = dd
	F = d
	G = dd
	H = f
	goto b
cg:
	c7 = m.T0[bq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	if c7 != 0 {
		t = c7
		bs = J
		goto ci
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto m
	}
	kP = m.G18
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn1096(m, fv, kQ)
	a = m.M
	if kR == 0 {
		jf = s
		jg = c0
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(c5))) = fu + 1
	c6 = c5
	goto aP
ch:
	if fr <= J {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+16+J<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ft {
		c6 = c4
		goto aP
	}
	fu = ft
	c5 = c4
	goto aO
cz:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto a3
	}
	kU = m.G13
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, fB, kV)
	a = m.M
	if kW != 0 {
		goto cG
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC
	fD = fC
cH:
	fT = 149
	fU = fD
	goto cF
a3:
	c9 = Fn1099(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c9
	if c9 != 0 {
		ay = c9
		goto cB
	}
	fD = 0
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cC:
	k0 = m.Env.PyObject_GetAttr(m, ay, fE)
	a = m.M
	K = k0
	goto cD
cE:
	fH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fH {
		goto a4
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI
	if fI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	k1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k2 = m.G27
	if k1 == k2 {
		goto cI
	}
	an = fJ
	b7 = -2147483647
	az = K
	b8 = aR
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	fO = Fn1092(m, az, b8, b7)
	a = m.M
	if an == 0 {
		goto ab
	}
	fP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fP {
		goto ab
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fQ
	if fQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ab:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto a5
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fS
	if fS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if fO != 0 {
		af = s
		ag = dc
		ah = e
		ai = d
		aj = f
		bc = fO
		ak = aA
		goto h
	}
	ab = aA
	a5 = aA
	a6 = s
	a7 = fG
	ac = dc
	ad = aA
	a8 = d
	ae = aA
	a9 = f
	ba = aA
	bb = e
	goto g
cI:
	aS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	da = 2
	db = b + 24
	fM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fM {
		an = aS
		b7 = da
		az = aT
		b8 = db
		goto aa
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fN
	if fN != 0 {
		an = aS
		b7 = da
		az = aT
		b8 = db
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	an = aS
	b7 = da
	az = aT
	b8 = db
	goto aa
ck:
	f3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f3 {
		goto a6
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f4
	if f4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f5 + 1
cL:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f6
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = m.Env.PyObject_VectorcallMethod(m, k6, b+24, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto a7
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f8
	if f8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	if y == b9 {
		dQ = b9
		goto U
	}
	k7 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[18])))
	k8 = m.G5
	if bt != k8 {
		goto cM
	}
	k9 = m.G5
	if y != k9 {
		goto o
	}
	bu = 1
p:
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gc {
		goto a8
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gd
	if gd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	if bu == ge {
		goto cN
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	gg = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[0])))
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[19])))
	lk = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lj, dg, lk)
	a = m.M
	if bv == gf {
		goto cO
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gh + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	aH = bv
	goto aT
cQ:
	li = m.Env.PyUnicode_Equal(m, y, bt)
	a = m.M
	bu = base.B2i32(li != 0)
	goto p
o:
	R = m.Env.PyObject_RichCompare(m, y, bt, int32(2))
	a = m.M
	if R == 0 {
		dQ = b9
		goto U
	}
	ld = m.G22
	if R == ld {
		goto a9
	}
	le = m.G21
	if R == le {
		goto a9
	}
	lf = m.G5
	if R != lf {
		goto cR
	}
a9:
	lg = m.G22
	df = base.B2i32(R == lg)
cS:
	f9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f9 {
		goto ba
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ga
	if ga != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	gb = 0
	if df < gb {
		dQ = gb
		goto U
	}
	bu = df
	goto p
cM:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	la = m.G25
	if de == la {
		goto o
	}
	lb = m.G24
	if de != lb {
		goto cT
	}
	if y != bt {
		goto o
	}
	bu = 1
	goto p
cT:
	lc = m.G26
	if de != lc {
		goto o
	}
	if y != bt {
		goto cQ
	}
	bu = 1
	goto p
cR:
	lh = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	df = lh
	goto cS
cN:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	di = lo
cU:
	aB = *(*int32)(unsafe.Add(a, uint32(di)))
	if aB == 0 {
		goto cV
	}
	lp = m.G5
	if aB != lp {
		goto cW
	}
cV:
	gk = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if gk != 0 {
		di = gk
		goto cU
	}
	dj = 0
	aV = dj
	S = dj
	T = dj
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gn + 1
cY:
	lr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ls = m.G27
	if lr == ls {
		goto cZ
	}
	z = d
	ca = -2147483648
	u = 0
	cb = aR
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	gt = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lt
	aC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[21])))
	if aC == 0 {
		goto cx
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gu {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu + 1
c0:
	ao = m.Env.PyObject_Vectorcall(m, z, cb, ca, aC)
	a = m.M
	if u == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gx {
		goto bb
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gy
	if gy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto bc
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bc:
	if ao != 0 {
		goto c1
	}
	cf = 137
	goto n
cO:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto bd
	}
	ll = m.G13
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, gi, lm)
	a = m.M
	if ln != 0 {
		goto c2
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	Y = c
	Z = 131
	aa = gj
	goto c
bd:
	dh = Fn1099(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	if dh != 0 {
		aH = dh
		goto aT
	}
	Y = c
	Z = 131
	aa = 0
	goto c
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cW:
	gl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gl {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl + 1
c3:
	dk = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gm {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gm + 1
c4:
	lq = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aV = aB
	S = dk
	T = lq
	goto cX
cZ:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gp + 1
c5:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gq + 1
c6:
	dl = 1
	dm = b + 24
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		z = bw
		ca = dl
		u = bx
		cb = dm
		goto ac
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		z = bw
		ca = dl
		u = bx
		cb = dm
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = bw
	ca = dl
	u = bx
	cb = dm
	goto ac
c1:
	aD = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if aD == 0 {
		goto cv
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gB {
		goto be
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gC
	if gC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	gD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if gE == 0 {
		goto cw
	}
	L = m.T0[gE].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	if L == 0 {
		Fn1152(m)
		a = m.M
		goto a1
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gF {
		goto bf
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gG
	if gG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bf:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
c7:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gI
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ap = m.Env.PyObject_VectorcallMethod(m, lv, b+24, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto ae
	}
	dn = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		gL = dn
		goto c8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto ae
	}
	gL = gK
c8:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gM
	if gM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if ap == 0 {
		goto a0
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lx = m.G27
	if lw == lx {
		goto c9
	}
	by = ap
	gR = -2147483648
	aW = 0
	gS = aR
da:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	v = Fn1092(m, by, gS, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if aW == gT {
		goto af
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gU {
		goto af
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gV
	if gV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gW {
		goto bg
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gX
	if gX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gY
	if v == gY {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gZ <= ce {
		goto bh
	}
	if ce <= gZ>>1 {
		goto bh
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g0 + 1
db:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ce + 1
	ly = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ly+ce<<2))) = v
dc:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto bi
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bi:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	if S == g3 {
		goto ag
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g4 {
		goto ag
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g5
	if g5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if aV == 0 {
		goto ah
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g6 {
		goto ah
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g7
	if g7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ah:
	if T == 0 {
		s = c
		J = bs
		goto l
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g8 {
		s = c
		J = bs
		goto l
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g9
	if g9 != 0 {
		s = c
		J = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = c
	J = bs
	goto l
c9:
	cc = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gN {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gN + 1
dd:
	gO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gO {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gO + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto bj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	by = cd
	gR = 1
	aW = cc
	gS = b + 24
	goto da
bh:
	lz = m.Env.PyList_Append(m, f, v)
	a = m.M
	if lz == -1 {
		goto cy
	}
	goto dc
cu:
	aq = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(lF)))
	if aq == ar {
		goto q
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if ho&67108864 == 0 {
		goto df
	}
	lH = Fn1153(m, aq, ar)
	a = m.M
	du = lH
bk:
	if du != 0 {
		goto q
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	dv = lP
dg:
	if dv != 0 {
		goto dh
	}
	k = o
	l = 0
	n = w
	goto a
e:
	k = a0
	l = a1
	n = 0
	goto a
q:
	hZ = m.G1
	Fn1097(m, hZ+16807, o, hZ+4038)
	a = m.M
	Fn1154(m, aU, b+44, b+36, b+40)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = m.G26
	if dD != mi {
		goto di
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h0 {
		j = c
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h0 + 1
	j = c
bl:
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[24])))
	au = 145
	mu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h2 = mu + 64
	h3 = h1<<25>>31 + int32(uint32(h1)>>2)&7
	h4 = 4
	if h3 < h4 {
		goto dj
	}
	dF = h4
dk:
	mv = *(*int32)(unsafe.Add(a, uint32(dE+171408+dF<<2)))
	p = m.Env.PyUnicode_New(m, h2, mv)
	a = m.M
	if p == 0 {
		k = au
		l = j
		n = w
		goto a
	}
	aG = dF >> 1
	h5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if h5&32 == 0 {
		goto dl
	}
	if h5&64 != 0 {
		goto dm
	}
	h6 = 28
dn:
	cp = p + h6
do:
	cq = int32(base.Ui32(int32(2147483647)) >> (uint(aG) % 32))
	if cq < h2 {
		goto r
	}
	dG = int32(1) << (uint(aG) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if W == 0 {
		goto ai
	}
	if cq < W {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if dH&32 == 0 {
		goto dp
	}
	if dH&64 != 0 {
		goto dq
	}
	h7 = 28
dr:
	h8 = bC + h7
ds:
	if int32(uint32(dH)>>2)&7 != dG {
		goto dt
	}
	h9 = W << (uint(aG) % 32)
	if h9 == 0 {
		goto ai
	}
	base.MemoryCopy(m, cp, h8, h9)
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bD == 0 {
		cr = W
		goto bm
	}
	if cq-bD < W {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if dJ&32 == 0 {
		goto du
	}
	if dJ&64 != 0 {
		goto dv
	}
	ia = 28
dw:
	ib = j + ia
dx:
	if int32(uint32(dJ)>>2)&7 == dG {
		goto dy
	}
	ic = 0
	mA = m.Env.PyUnicode_CopyCharacters(m, p, W, j, ic, bD)
	a = m.M
	if ic <= mA {
		goto aj
	}
ak:
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		k = au
		l = j
		n = w
		goto a
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		k = au
		l = j
		n = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = au
	l = j
	n = w
	goto a
bn:
	lR = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(lR)))
	if as == at {
		goto s
	}
	lS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if ht&67108864 == 0 {
		goto dz
	}
	lT = Fn1153(m, as, at)
	a = m.M
	dz = lT
bo:
	if dz != 0 {
		goto s
	}
	k = o
	l = 0
	n = w
	goto a
df:
	lI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+84))
	if -1 < lJ {
		goto t
	}
	if -1 < ho {
		goto t
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if lK&1073741824 == 0 {
		goto t
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if lL&64 == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dr == 0 {
		goto dA
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if hp < 1 {
		as = aq
		goto bn
	}
	ds = dr + 16
	hq = hp
dB:
	lM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if lM == ar {
		goto q
	}
	hr = hq + -1
	if hr == 0 {
		dv = dq
		goto dg
	}
	ds = ds + 4
	hq = hr
	goto dB
t:
	lO = m.Env.PyErr_GivenExceptionMatches(m, aq, ar)
	a = m.M
	du = lO
	goto bk
dA:
	dt = aq
dC:
	if dt == 0 {
		goto dD
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dt)+128))
	if hs == ar {
		goto q
	}
	dt = hs
	goto dC
dD:
	lN = m.G15
	du = base.B2i32(ar == lN)
	goto bk
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	as = lQ
	goto bn
s:
	ci = m.G1
	Fn1097(m, ci+16807, o, ci+4038)
	a = m.M
	Fn1154(m, aU, b+40, b+36, b+44)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[0])))
	dA = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[19])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, l3, dA, l4)
	a = m.M
	if bz == 0 {
		goto dE
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hy {
		U = bz
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hy + 1
	U = bz
bp:
	l8 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[25])))
	l9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hC == 0 {
		goto dF
	}
	ma = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, U, hB)
	a = m.M
	V = ma
dG:
	hD = 147
	if V != 0 {
		goto dH
	}
	k = hD
	l = 0
	n = U
	goto a
dz:
	lU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+84))
	if -1 < lV {
		goto u
	}
	if -1 < ht {
		goto u
	}
	lW = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if lW&1073741824 == 0 {
		goto u
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if lX&64 == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if dw == 0 {
		goto dI
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if 1 <= hu {
		goto dJ
	}
	k = o
	l = 0
	n = w
	goto a
u:
	l2 = m.Env.PyErr_GivenExceptionMatches(m, as, at)
	a = m.M
	dz = l2
	goto bo
dI:
	dy = as
dK:
	if dy == 0 {
		goto dL
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if hx == at {
		goto s
	}
	dy = hx
	goto dK
dJ:
	dx = dw + 16
	hv = hu
dM:
	lY = *(*int32)(unsafe.Add(a, uint32(dx)))
	if lY == at {
		goto s
	}
	hw = hv + -1
	if hw != 0 {
		dx = dx + 4
		hv = hw
		goto dM
	}
	k = o
	l = 0
	n = w
	goto a
dL:
	lZ = m.G15
	dz = base.B2i32(at == lZ)
	goto bo
bq:
	k = 147
	l = 0
	n = w
	goto a
dE:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto dN
	}
	l5 = m.G13
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, hz, l6)
	a = m.M
	if l7 == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hA = Fn1099(m, dA)
	a = m.M
	if hA == 0 {
		goto bq
	}
	U = hA
	goto bp
dF:
	mb = m.Env.PyObject_GetAttr(m, U, hB)
	a = m.M
	V = mb
	goto dG
dH:
	hE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	mc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	md = m.G27
	if mc == md {
		goto dO
	}
	aX = 0
	bA = V
	hK = -2147483646
	hL = aR
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mf
	cj = Fn1092(m, bA, hL, hK)
	a = m.M
	if aX == 0 {
		goto al
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hM {
		goto al
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hN
	if hN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bs:
	if cj != 0 {
		goto dQ
	}
	a0 = hD
	a1 = 0
	goto e
dO:
	dB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hG {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hG + 1
dR:
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hH {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hH + 1
dS:
	hI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	aX = dC
	bA = dB
	hK = 3
	hL = b + 24
	goto dP
dQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hQ {
		goto bu
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hR
	if hR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bu:
	hS = m.Env.PyThreadState_Get(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl == 0 {
		goto bv
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if mg == aY {
		goto bv
	}
	mh = m.Env.PyException_SetTraceback(m, cl, aY)
	a = m.M
bv:
	cm = *(*int32)(unsafe.Add(a, uint32(hS)+88))
	*(*int32)(unsafe.Add(a, uint32(hS)+88)) = cl
	if cm == 0 {
		goto am
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hT {
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hU
	if hU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
am:
	if ck == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
an:
	if aY == 0 {
		goto ao
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hX {
		goto ao
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hY
	if hY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ao:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cn
	a0 = 148
	a1 = cn
	goto e
di:
	mj = m.G24
	if dD != mj {
		goto dT
	}
	mk = m.G24
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+44))
	mm = m.T0[ml].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	co = mm
bw:
	if co != 0 {
		j = co
		goto bl
	}
	k = 145
	l = 0
	n = w
	goto a
dT:
	mn = m.G25
	if dD == mn {
		mo = m.G25
		mp = *(*int32)(unsafe.Add(a, uint32(mo)+44))
		mq = m.T0[mp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		co = mq
		goto bw
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[27])))
	mt = m.Env.PyObject_Format(m, c, ms)
	a = m.M
	co = mt
	goto bw
dj:
	dF = h3
	goto dk
dl:
	mw = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cp = mw
	goto do
dm:
	h6 = 20
	goto dn
v:
	il = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < il {
		goto bx
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = im
	if im != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bx:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	mG = m.G17
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	N = Fn1092(m, mH, b+28, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto by
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
by:
	if N == 0 {
		a0 = au
		a1 = bE
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+84))
	if iq&1073741824 == 0 {
		goto dU
	}
	m.Env.PyErr_SetObject(m, ip, N)
	a = m.M
f:
	ix = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ix {
		a0 = au
		a1 = bE
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iy
	if iy != 0 {
		a0 = au
		a1 = bE
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	a0 = au
	a1 = bE
	goto e
r:
	mD = m.G1
	mE = m.G34
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	m.Env.PyErr_SetString(m, mF, mD+54868)
	a = m.M
	goto ak
dp:
	mx = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	h8 = mx
	goto ds
dq:
	h7 = 20
	goto dr
dt:
	dI = 0
	my = m.Env.PyUnicode_CopyCharacters(m, p, dI, bC, dI, W)
	a = m.M
	if my < dI {
		goto ak
	}
	goto ai
bm:
	cs = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if cs == 0 {
		goto v
	}
	if cq-cs < cr {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if dK&32 == 0 {
		goto dV
	}
	if dK&64 != 0 {
		goto dW
	}
	ie = 28
dX:
	ig = bB + ie
dY:
	if int32(uint32(dK)>>2)&7 == dG {
		goto dZ
	}
	ih = 0
	mC = m.Env.PyUnicode_CopyCharacters(m, p, cr, bB, ih, cs)
	a = m.M
	if mC < ih {
		goto ak
	}
	goto v
du:
	mz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ib = mz
	goto dx
dv:
	ia = 20
	goto dw
aj:
	cr = bD + W
	goto bm
dy:
	id = bD << (uint(aG) % 32)
	if id == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(cp)+int64(W<<(uint(aG)%32))), ib, id)
	goto aj
dV:
	mB = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	ig = mB
	goto dY
dW:
	ie = 20
	goto dX
dZ:
	ii = cs << (uint(aG) % 32)
	if ii == 0 {
		goto v
	}
	base.MemoryCopy(m, int32(int64(cp)+int64(cr<<(uint(aG)%32))), ig, ii)
	goto v
dU:
	if -1 < iq {
		goto bz
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if mI&64 == 0 {
		goto bz
	}
	ir = 0
	bF = m.Env.PyTuple_New(m, ir)
	a = m.M
	if bF == ir {
		goto f
	}
	aZ = m.Env.PyObject_Call(m, N, bF, int32(0))
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < is {
		goto bA
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = it
	if it != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bA:
	if aZ == 0 {
		goto f
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+87)))
	if mJ&64 != 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iu
	mK = m.G1
	mL = m.G10
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+107631, b)
	a = m.M
d1:
	iv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iv {
		goto f
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iw
	if iw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto f
d0:
	m.Env.PyErr_SetObject(m, N, aZ)
	a = m.M
	goto d1
bz:
	mO = m.G1
	mP = m.G10
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	m.Env.PyErr_SetString(m, mQ, mO+47292)
	a = m.M
	goto f
cm:
	mU = m.Env.PyObject_GetAttr(m, aH, iG)
	a = m.M
	X = mU
	goto cn
co:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	bH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iM {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iM + 1
d2:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iN + 1
d3:
	dL = 2
	dM = b + 24
	iO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iO {
		aI = bH
		cu = a2
		cv = dL
		cw = dM
		goto V
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iP
	if iP != 0 {
		aI = bH
		cu = a2
		cv = dL
		cw = dM
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bH
	cu = a2
	cv = dL
	cw = dM
	goto V
cp:
	m5 = m.Env.PyObject_GetAttr(m, av, iX)
	a = m.M
	O = m5
	goto cq
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < i1 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = i1 + 1
d4:
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2 + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cB
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i3 {
		goto bB
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i4
	if i4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bB:
	bI = cB
	dP = dO
	i5 = 2
	i6 = b + 24
	goto cs
ct:
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	if je != 0 {
		af = c
		ag = cC
		ah = e
		ai = d
		aj = f
		bc = bJ
		ak = 0
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = c
	ag = cC
	ah = e
	ai = d
	aj = f
	bc = bJ
	ak = 0
	goto h
}
func Fn4615(m *base.Module, l0 int32) int32 {
	a := m.M
	var k4, W, ez, k5, di, k6, bD, eA, eB, k7, k8, k9, eC, X, la, eD int32
	var lb, eE, lc, ld, Y, L, eF, eG, le, lf, dj, dk, eH, eI, eJ, eK int32
	var eL, bE, bi, eM, eN, eO, eP, eQ, eR, eS, bj, aY, y, b, d, i int32
	var h, f, e, s, N, O, P, Q, R, S, k, l, lg, lh, li, lj int32
	var eT, eU, eV, lk, dl, ll, bF, eW, eX, lm, ln, lo, eY, eZ, e0, e1 int32
	var Z, lp, e2, lq, e3, lr, ls, aa, dm, e4, e5, lt, lu, dn, do, e6 int32
	var e7, e8, e9, bG, bk, fa, fb, bl, fc, fd, fe, ff, fg, lv, dp, lw int32
	var bH, fh, fi, lx, ly, lz, fj, ab, lA, fk, lB, fl, lC, lD, ac, fm int32
	var fn, fo, lE, lF, dq, dr, fp, fq, fr, fs, bI, bm, ft, fu, bJ, fv int32
	var fw, fx, fy, ds, fz, fA, fB, fC, lG, fD, lH, fE, lI, lJ, q, fF int32
	var fG, ay, lK, dt, aZ, lL, fH, du, fI, dv, fJ, lM, az, t, v, fK int32
	var lN, dw, lO, bK, fL, fM, lP, lQ, lR, fN, ad, lS, fO, lT, fP, lU int32
	var lV, ae, fQ, fR, lW, lX, dx, dy, fS, fT, fU, fV, fW, bL, bn, fX int32
	var r, fY, fZ, f0, f1, f2, lY, lZ, f3, f4, cn, f5, l1, f6, dz, f7 int32
	var f8, bM, l2, l3, l4, l5, f9, ga, l6, l7, l8, co, gb, dA, gc, gd int32
	var dB, ge, bN, bO, gf, gg, H, gh, gi, l9, dC, af, a0, ma, mb, gj int32
	var gk, gl, gm, gn, x, I, gp, gq, gr, gs, gt, mc, dD, md, bP, gu int32
	var gv, me, mf, mg, gw, ag, mh, gx, mi, gy, mj, mk, z, bo, gz, gA int32
	var gB, ml, mm, gC, dE, mn, gD, gE, mo, mp, mq, mr, ms, mt, mu, mv int32
	var gF, gG, gH, gI, mw, A, cp, gJ, dF, mx, gK, bQ, my, bR, gL, gM int32
	var gN, gO, mz, mA, dG, dH, gP, gQ, gR, gS, bp, bS, gT, gU, J, gV int32
	var gW, gX, gY, gZ, g0, cq, g1, g2, g3, mB, dI, mC, bT, g4, g5, mD int32
	var mE, mF, g6, ah, mG, mH, dJ, dK, g7, g8, g9, ha, bU, bq, hb, hc int32
	var aA, hd, he, hf, hg, dL, hh, hi, aB, mI, dM, a1, mJ, hj, dN, hk int32
	var dO, hl, mK, u, w, aC, hm, mL, dP, mM, bV, hn, ho, mN, mO, mP int32
	var hp, T, mQ, hq, mR, hr, mS, mT, ai, cr, hs, mU, mV, dQ, dR, ht int32
	var hu, hv, hw, br, bW, hx, hy, j, hz, hA, hB, hC, hD, hE, mW, hF int32
	var mX, hG, mY, mZ, a2, aj, hH, n, hI, hJ, hK, hL, hM, m0, dS, m1 int32
	var bX, hN, hO, m2, m3, m4, hP, ak, m5, hQ, m6, hR, m7, m8, a3, bY int32
	var hS, hT, hU, hV, hW, m9, hX, na, hY, nb, nc, B, nd, bZ, ne, nf int32
	var dT, ng, nh, ni, al, nj, nk, nl, nm, nn, dU, hZ, h0, no, b0, h1 int32
	var h2, np, h3, nq, h4, nr, ns, a4, h5, cs, h6, h7, h8, h9, o, ia int32
	var nt, dV, nu, b1, ib, ic, nv, nw, nx, id, am, ny, ie, nz, ig, nA int32
	var nB, a5, b2, ih, ii, ij, ik, il, nC, im, nD, in, nE, nF, g, nG int32
	var io, nH, ip, nI, nJ, c, b3, nK, iq, nL, nM, dW, ir, nN, is, an int32
	var nO, nP, nQ, nR, nS, ct, it, iu, nT, iv, nU, cu, dX, iw, ix, iy int32
	var iz, iA, b4, iB, iC, dY, dZ, d0, nV, nW, iD, iE, nX, d1, iF, nY int32
	var iG, ao, nZ, n0, n1, n2, n3, cv, iH, iI, n4, n5, n6, n7, n8, iJ int32
	var n9, oa, ob, oc, od, iK, oe, of, og, oh, ap, oi, oj, ok, ol, om int32
	var cw, iL, iM, d2, d3, aD, iN, d4, on, iO, a6, aE, oo, iP, op, oq int32
	var or, os, ot, d5, iQ, d6, iR, ou, iS, d7, iT, ov, ow, d8, iU, iV int32
	var cx, iW, iX, iY, cy, iZ, i0, i1, i2, i3, i4, ox, oy, oz, oA, oB int32
	var oC, oD, p, i5, i6, i7, i8, i9, ja, cz, jb, jc, jd, je, jf, jg int32
	var jh, cA, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, U, V int32
	var ju, jv, jw, jx, jy, jz, jA, jB, d9, ea, eb, C, D, E, F, G int32
	var jC, cB, jD, jE, jF, jG, jH, jI, ec, ed, ee, ef, jJ, b5, b6, b7 int32
	var b8, jK, jL, jM, oE, jN, jO, oF, oG, oH, jP, eg, jQ, jR, cC, jS int32
	var jT, jU, jV, jW, eh, oI, jX, a7, aF, oJ, jY, oK, oL, oM, oN, oO int32
	var ei, jZ, ej, j0, oP, j1, ek, j2, oQ, oR, el, j3, j4, cD, j5, j6 int32
	var j7, cE, j8, j9, ka, kb, kc, kd, em, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ke, cF, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, aG, aq, K, ar, as, at, au, aH, aI, aJ, aK, aL, aM, av int32
	var aw, ax, oS, kr, oT, ks, oU, oV, ck, kt, ku, kv, kw, kx, ky, kz int32
	var kA, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, cG, kB, kC int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, kD, kE, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, kF, kG, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, a8, a9, kH, kI, kJ, kK, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, kL, dg, ba, bb, bc, bd, be, bf, bg, bh, dh, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var oW, oX, k2, k3 int64
	var oY, oZ, o0, cl, cm float64
	_, _, _, _ = l5, l8, oB, oH
	k4 = m.G0
	W = k4 - 64
	m.G0 = W
	ez = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[28])))
	di = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[29])))
	k6 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, k5, di, k6)
	a = m.M
	if bD == 0 {
		goto bS
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eA {
		X = bD
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eA + 1
	X = bD
aB:
	la = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[30])))
	lb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eE == 0 {
		goto bT
	}
	lc = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, X, eD)
	a = m.M
	Y = lc
bU:
	if Y != 0 {
		goto bV
	}
	L = 0
	cT = W
	cU = X
	cV = 63
	cW = L
	cX = L
	cY = L
	cZ = L
	c0 = L
	c1 = L
	c2 = L
	c3 = L
	c4 = L
	c5 = L
bW:
	kF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kF {
		c6 = cT
		c7 = cV
		c8 = cW
		c9 = cX
		da = cY
		db = cZ
		dc = c0
		dd = c1
		de = c2
		df = c3
		a8 = c4
		a9 = c5
		goto y
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kG
	if kG != 0 {
		c6 = cT
		c7 = cV
		c8 = cW
		c9 = cX
		da = cY
		db = cZ
		dc = c0
		dd = c1
		de = c2
		df = c3
		a8 = c4
		a9 = c5
		goto y
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	c6 = cT
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	a8 = c4
	a9 = c5
y:
	if a9 == 0 {
		goto z
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kH {
		goto z
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kI
	if kI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto A
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	aO = c6
	aP = c7
	aQ = c8
	aR = dc
	aS = dd
	aT = de
	aU = df
	aV = c9
	aW = db
	aX = da
e:
	kL = m.G1
	Fn4561(m, kL+62668, aP, kL+2802)
	a = m.M
	dg = aO
	ba = aQ
	bb = aR
	bc = aS
	bd = aT
	be = aU
	bf = aV
	bg = aW
	bh = aX
	dh = 0
B:
	if ba == 0 {
		goto C
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kM {
		goto C
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kN
	if kN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	if bf == 0 {
		goto D
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kO {
		goto D
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kP
	if kP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
D:
	if bh == 0 {
		goto E
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kQ {
		goto E
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kR
	if kR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	if bg == 0 {
		goto F
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kS {
		goto F
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kT
	if kT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	if bb == 0 {
		goto G
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kU {
		goto G
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kV
	if kV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
G:
	if bc == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kW {
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kX
	if kX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
H:
	if bd == 0 {
		goto I
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kY {
		goto I
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kZ
	if kZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
I:
	if be == 0 {
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k0 {
		goto J
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k1
	if k1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	m.G0 = dg + 64
	return dh
K:
	aN = 0
	aO = W
	aP = 63
	aQ = aN
	aR = aN
	aS = aN
	aT = aN
	aU = aN
	aV = aN
	aW = aN
	aX = aN
	goto e
bS:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bX
	}
	k7 = m.G13
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eB, k8)
	a = m.M
	if k9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	eC = Fn4563(m, di)
	a = m.M
	if eC == 0 {
		goto K
	}
	X = eC
	goto aB
bT:
	ld = m.Env.PyObject_GetAttr(m, X, eD)
	a = m.M
	Y = ld
	goto bU
bV:
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lf = m.G27
	if le == lf {
		goto bY
	}
	eL = W + 60
	bE = Y
	bi = 0
	eM = -2147483648
bZ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = eN
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = bi
	eO = Fn4564(m, bE, eL, eM)
	a = m.M
	if bi == eN {
		goto L
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eP {
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aD:
	if eO == 0 {
		goto K
	}
	bj = W + 60
	aY = 0
	y = l0
	b = W
	d = eO
	i = aY
	h = aY
	f = aY
	e = aY
	s = aY
	N = bj
	O = bj
	P = bj
	Q = bj
	R = bj
	S = bj
	k = aY
	l = aY
M:
	lg = m.G22
	if d == lg {
		goto aE
	}
	lh = m.G21
	if d == lh {
		goto aE
	}
	li = m.G5
	if d != li {
		goto b0
	}
aE:
	lj = m.G22
	eU = base.B2i32(d == lj)
b1:
	if eU == 0 {
		goto b2
	}
	eV = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[28])))
	dl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[29])))
	ll = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dl, ll)
	a = m.M
	if bF == 0 {
		goto b3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eW {
		Z = bF
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eW + 1
	Z = bF
aF:
	lp = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[31])))
	lq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if e3 == 0 {
		goto b4
	}
	lr = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, Z, e2)
	a = m.M
	aa = lr
b5:
	if aa != 0 {
		goto b6
	}
	dm = 0
	cH = dm
	cI = Z
	cJ = 66
	cK = s
	cL = l
	cM = k
	cN = i
	cO = h
	cP = f
	cQ = e
	cR = dm
	cS = dm
b7:
	kD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kD {
		bs = cH
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		bx = cN
		by = cO
		bz = cP
		bA = cQ
		bB = cR
		bC = cS
		goto l
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kE
	if kE != 0 {
		bs = cH
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		bx = cN
		by = cO
		bz = cP
		bA = cQ
		bB = cR
		bC = cS
		goto l
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bs = cH
	bt = cJ
	bu = cK
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
l:
	if bs == 0 {
		c6 = b
		c7 = bt
		c8 = d
		c9 = bu
		da = bv
		db = bw
		dc = bx
		dd = by
		de = bz
		df = bA
		a8 = bB
		a9 = bC
		goto y
	}
	cT = b
	cU = bs
	cV = bt
	cW = d
	cX = bu
	cY = bv
	cZ = bw
	c0 = bx
	c1 = by
	c2 = bz
	c3 = bA
	c4 = bB
	c5 = bC
	goto bW
bY:
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = eH + 1
b8:
	eI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < eI {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = eI + 1
b9:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aG:
	eL = W + 56
	bE = dj
	bi = dk
	eM = 1
	goto bZ
aH:
	kB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kB {
		goto aI
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kC
	if kC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	if eo == 0 {
		bs = en
		bt = ep
		bu = eq
		bv = er
		bw = es
		bx = et
		by = eu
		bz = ev
		bA = ew
		bB = ex
		bC = ey
		goto l
	}
	cH = en
	cI = eo
	cJ = ep
	cK = eq
	cL = er
	cM = es
	cN = et
	cO = eu
	cP = ev
	cQ = ew
	cR = ex
	cS = ey
	goto b7
aJ:
	kA = 0
	en = kx
	eo = ky
	ep = kz
	eq = s
	er = l
	es = k
	et = i
	eu = h
	ev = f
	ew = e
	ex = kA
	ey = kA
	cG = bl
	goto aH
aK:
	kx = 0
	ky = kv
	kz = kw
	goto aJ
ca:
	kv = 0
	kw = 66
	goto aK
b0:
	eT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto b1
	}
	aO = b
	aP = 65
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
b2:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		dg = b
		ba = d
		bb = i
		bc = h
		bd = f
		be = e
		bf = s
		bg = k
		bh = l
		dh = eZ
		goto B
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	dg = b
	ba = d
	bb = i
	bc = h
	bd = f
	be = e
	bf = s
	bg = k
	bh = l
	dh = e1
	goto B
b3:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aL
	}
	lm = m.G13
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, eX, ln)
	a = m.M
	if lo != 0 {
		goto cb
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
aL:
	eY = Fn4563(m, dl)
	a = m.M
	if eY != 0 {
		Z = eY
		goto aF
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
b4:
	ls = m.Env.PyObject_GetAttr(m, Z, e2)
	a = m.M
	aa = ls
	goto b5
b6:
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lu = m.G27
	if lt == lu {
		goto cc
	}
	bG = aa
	bk = 0
	fa = -2147483647
	fb = N
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = Fn4564(m, bG, fb, fa)
	a = m.M
	if bk == 0 {
		goto N
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto N
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	fe = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fe {
		goto aN
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ff
	if ff != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if bl != 0 {
		goto ce
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cc:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < e6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = e6 + 1
cf:
	e7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = e7 + 1
cg:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aO
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	bG = dn
	bk = do
	fa = 2
	fb = b + 56
	goto cd
ce:
	fg = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[28])))
	dp = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[29])))
	lw = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, lv, dp, lw)
	a = m.M
	if bH == 0 {
		goto ch
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fh {
		ab = bH
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fh + 1
	ab = bH
aP:
	lA = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[31])))
	lB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fl == 0 {
		goto ci
	}
	lC = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, ab, fk)
	a = m.M
	ac = lC
cj:
	fm = 66
	if ac != 0 {
		goto ck
	}
	kx = 0
	ky = ab
	kz = fm
	goto aJ
aQ:
	goto ca
ch:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cl
	}
	lx = m.G13
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fi, ly)
	a = m.M
	if lz == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fj = Fn4563(m, dp)
	a = m.M
	if fj == 0 {
		goto aQ
	}
	ab = fj
	goto aP
ci:
	lD = m.Env.PyObject_GetAttr(m, ab, fk)
	a = m.M
	ac = lD
	goto cj
ck:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	lE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lF = m.G27
	if lE == lF {
		goto cm
	}
	bI = ac
	bm = 0
	ft = -2147483647
	fu = O
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	bJ = Fn4564(m, bI, fu, ft)
	a = m.M
	if bm == 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		goto O
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
O:
	fx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fx {
		goto aS
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fy
	if fy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aS:
	ds = 0
	if bJ == ds {
		kv = ds
		kw = fm
		goto aK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		goto aT
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	fB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aU:
	if bl == bJ {
		goto co
	}
	aG = y
	aq = b
	K = d
	ar = s
	as = l
	at = k
	au = e
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = i
	aw = f
	ax = h
j:
	oS = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[32])))
	oT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if ks == 0 {
		goto cp
	}
	oU = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, K, kr)
	a = m.M
	ck = oU
cq:
	if ck != 0 {
		goto cr
	}
	aO = aq
	aP = 89
	aQ = K
	aR = av
	aS = ax
	aT = aw
	aU = au
	aV = ar
	aW = at
	aX = as
	goto e
cm:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fp {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fp + 1
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fq {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fq + 1
ct:
	fr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fr {
		goto aV
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fs
	if fs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	bI = dq
	bm = dr
	ft = 2
	fu = b + 56
	goto cn
co:
	lG = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[33])))
	lH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fE == 0 {
		goto cu
	}
	lI = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, d, fD)
	a = m.M
	q = lI
cv:
	if q != 0 {
		goto cw
	}
	aO = b
	aP = 67
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cu:
	lJ = m.Env.PyObject_GetAttr(m, d, fD)
	a = m.M
	q = lJ
	goto cv
cw:
	if s == 0 {
		goto P
	}
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	dt = lK
cx:
	aZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if aZ == 0 {
		goto cy
	}
	lL = m.G5
	if aZ != lL {
		goto cz
	}
cy:
	fH = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if fH != 0 {
		dt = fH
		goto cx
	}
	du = 0
	az = du
	t = du
	v = du
cA:
	fK = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[28])))
	dw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[29])))
	lO = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, lN, dw, lO)
	a = m.M
	if bK == 0 {
		goto cB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fL {
		ad = bK
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fL + 1
	ad = bK
aW:
	lS = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[34])))
	lT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fP == 0 {
		goto cC
	}
	lU = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, ad, fO)
	a = m.M
	ae = lU
cD:
	if ae == 0 {
		cC = ad
		goto aX
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aY:
	lW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lX = m.G27
	if lW == lX {
		goto cE
	}
	fW = -2147483647
	bL = ae
	bn = 0
	fX = P
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	r = Fn4564(m, bL, fX, fW)
	a = m.M
	if bn == 0 {
		goto Q
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		goto Q
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fZ
	if fZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Q:
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aZ:
	if r == 0 {
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lY = m.G29
	if f2 == lY {
		goto cG
	}
	lZ = m.G28
	if f2 != lZ {
		goto cH
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f3 != 2 {
		bM = f3
		goto a0
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f5 {
		f6 = f4
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f5 + 1
	l1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f6 = l1
cI:
	dz = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if f7 <= 1073741823 {
		gd = cn
		dB = dz
		ge = f7
		goto a1
	}
	bN = cn
	bO = dz
a2:
	gf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gf {
		x = bN
		I = bO
		goto m
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gg
	if gg == 0 {
		gl = r
		gm = bN
		gn = bO
		goto a3
	}
	x = bN
	I = bO
m:
	if l == 0 {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	gt = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[28])))
	dD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[29])))
	md = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, mc, dD, md)
	a = m.M
	if bP == 0 {
		goto cJ
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gu {
		ag = bP
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gu + 1
	ag = bP
a4:
	mh = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[35])))
	mi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gy == 0 {
		goto cK
	}
	mj = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ag, gx)
	a = m.M
	z = mj
cL:
	bo = 75
	if z == 0 {
		ee = bo
		ef = ag
		goto T
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a5:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ml = m.G24
	mm = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[36])))
	if gB != ml {
		goto cM
	}
	dE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dE&1 == 0 {
		goto cN
	}
	mn = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = mn
k:
	cp = 0
	if A != 0 {
		goto cO
	}
	b5 = cp
	b6 = bo
	b7 = z
	b8 = 0
n:
	b9 = b5
	ca = b6
	cb = x
	cc = I
	cd = i
	ce = h
	cf = f
	cg = e
	ch = b7
	ci = b8
	cj = 0
U:
	ke = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = az
	if cF == 0 {
		goto V
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kf {
		goto V
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kg
	if kg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
V:
	if t == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kh {
		goto W
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ki
	if ki != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto X
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if cj == 0 {
		bs = b9
		bt = ca
		bu = q
		bv = cb
		bw = cc
		bx = cd
		by = ce
		bz = cf
		bA = cg
		bB = ch
		bC = ci
		goto l
	}
	en = b9
	eo = ds
	ep = ca
	eq = q
	er = cb
	es = cc
	et = cd
	eu = ce
	ev = cf
	ew = cg
	ex = ch
	ey = ci
	cG = cj
	goto aH
cz:
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cP:
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fJ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fJ + 1
cQ:
	lM = m.Env.PyException_GetTraceback(m, aZ)
	a = m.M
	az = aZ
	t = dv
	v = lM
	goto cA
a6:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aG = y
	aq = b
	K = d
	ar = q
	as = kl
	at = km
	au = kn
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = ko
	aw = kp
	ax = kq
	goto j
d:
	eh = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	oI = m.G51
	jX = 0
	if eh == jX {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(oI)))
	if a7 != aF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = 0
	cD = eh
cS:
	j5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j5 {
		goto Y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j6
	if j6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
Y:
	j7 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = az
	if cE == 0 {
		goto Z
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto Z
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	if t == 0 {
		goto aa
	}
	ka = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ka {
		goto aa
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kb
	if kb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if v == 0 {
		goto a7
	}
	kc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kc {
		goto a7
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kd
	if kd == 0 {
		kl = l
		km = k
		kn = e
		ko = i
		kp = f
		kq = h
		goto a6
	}
a7:
	aG = y
	aq = b
	K = d
	ar = q
	as = l
	at = k
	au = e
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = i
	aw = f
	ax = h
	goto j
cB:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cT
	}
	lP = m.G13
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fM, lQ)
	a = m.M
	if lR == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fN = Fn4563(m, dw)
	a = m.M
	if fN == 0 {
		goto d
	}
	ad = fN
	goto aW
cC:
	lV = m.Env.PyObject_GetAttr(m, ad, fO)
	a = m.M
	ae = lV
	goto cD
a8:
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	goto d
p:
	jU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jU {
		goto d
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jV
	if jV != 0 {
		goto d
	}
	jW = r
	goto a8
aX:
	jS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jS {
		goto d
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jT
	if jT != 0 {
		goto d
	}
	jW = cC
	goto a8
cE:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fS + 1
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fT {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fT + 1
cV:
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto a9
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	fW = 2
	bL = dx
	bn = dy
	fX = b + 56
	goto cF
ba:
	jQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jQ {
		goto bb
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jR
	if jR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bb:
	if eg == 0 {
		goto d
	}
	cC = eg
	goto aX
bc:
	jL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jL {
		goto bd
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jM
	if jM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bd:
	oE = Fn4623(m)
	a = m.M
	if oE != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	jN = m.G1
	if af != 0 {
		goto cX
	}
	jO = 27185
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN + jO
	oF = m.G17
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, jN+52540, b+48)
	a = m.M
cW:
	jP = 0
	if af == jP {
		goto d
	}
	eg = jP
	goto ba
T:
	jJ = 0
	b5 = jJ
	b6 = ee
	b7 = jJ
	b8 = ef
	goto n
be:
	ee = 75
	ef = 0
	goto T
cZ:
	gH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gD != 0 {
		goto c0
	}
	gI = gH
c1:
	mw = m.Env.PyLong_FromLong(m, gI+-1)
	a = m.M
	A = mw
	goto k
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gF {
		goto bf
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gG
	if gG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	eg = H
	goto ba
a3:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	x = gm
	I = gn
	goto m
cH:
	H = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if H == 0 {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gh {
		goto bg
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gi
	if gi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bg:
	l9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l9)+112))
	af = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if af != 0 {
		goto c3
	}
	jK = 0
	goto bc
a1:
	*(*int32)(unsafe.Add(a, uint32(dB))) = ge + 1
	bN = gd
	bO = dB
	goto a2
c4:
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gb {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gb + 1
c5:
	dA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741824 <= gc {
		bN = co
		bO = dA
		goto a2
	}
	gd = co
	dB = dA
	ge = gc
	goto a1
a0:
	if bM < 3 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l2 = m.G1
	l3 = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, l2+122329, b+16)
	a = m.M
	goto p
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f8 == 2 {
		goto c4
	}
	bM = f8
	goto a0
c6:
	if bM < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	f9 = m.G1
	if bM != 0 {
		goto c7
	}
	ga = 27185
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9 + ga
	l6 = m.G17
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_Format(m, l7, f9+52540, b+32)
	a = m.M
	goto p
c7:
	ga = 122704
	goto c8
c3:
	a0 = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if a0 == 0 {
		jK = 1
		goto bc
	}
	ma = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	mb = Fn4616(m, ma)
	a = m.M
	if mb < 0 {
		goto c2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gj {
		x = af
		I = a0
		goto m
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gk
	if gk != 0 {
		x = af
		I = a0
		goto m
	}
	gl = H
	gm = af
	gn = a0
	goto a3
cJ:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto c9
	}
	me = m.G13
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gv, mf)
	a = m.M
	if mg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gw = Fn4563(m, dD)
	a = m.M
	if gw == 0 {
		goto be
	}
	ag = gw
	goto a4
cK:
	mk = m.Env.PyObject_GetAttr(m, ag, gx)
	a = m.M
	z = mk
	goto cL
cM:
	mt = m.G25
	if gB != mt {
		goto da
	}
	oY = *(*float64)(unsafe.Add(a, uint32(q)+8))
	mu = m.Env.PyFloat_FromDouble(m, base.F64_add(oY, float64(-1)))
	a = m.M
	A = mu
	goto k
cN:
	gD = dE & 2
	gE = int32(uint32(dE) >> 3)
	if gE == 1 {
		goto cZ
	}
	if gE != 2 {
		goto db
	}
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	k2 = oW<<30 | oX
	if gD != 0 {
		goto dc
	}
	k3 = k2
dd:
	mo = m.Env.PyLong_FromLongLong(m, k3+-1)
	a = m.M
	A = mo
	goto k
db:
	mp = m.G24
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+48))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	ms = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, q, gC)
	a = m.M
	A = ms
	goto k
dc:
	k3 = 0 - k2
	goto dd
da:
	mv = m.Env.PyNumber_Subtract(m, q, gC)
	a = m.M
	A = mv
	goto k
c0:
	gI = 0 - gH
	goto c1
cO:
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gJ)+56))
	if dF == 0 {
		goto bh
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mx == 0 {
		goto bh
	}
	gK = m.G5
	bQ = m.Env.PySlice_New(m, A, gK, gK)
	a = m.M
	if bQ == 0 {
		b5 = cp
		b6 = bo
		b7 = z
		b8 = A
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	bR = m.T0[my].(func(*base.Module, int32, int32) int32)(m, x, bQ)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gL {
		goto bi
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gM
	if gM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bi:
	if bR == 0 {
		b5 = cp
		b6 = bo
		b7 = z
		b8 = A
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto bj
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bj:
	mz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mA = m.G27
	if mz == mA {
		goto de
	}
	bp = 0
	bS = z
	gT = -2147483647
	gU = Q
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	J = Fn4564(m, bS, gU, gT)
	a = m.M
	if bp == 0 {
		goto ab
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gV {
		goto ab
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gW
	if gW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ab:
	gX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gX {
		goto bk
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gY
	if gY != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bk:
	gZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gZ {
		goto bl
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g0
	if g0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bl:
	cq = 0
	if J == cq {
		ee = bo
		ef = cq
		goto T
	}
	if i == 0 {
		goto ac
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g1 {
		goto ac
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g2
	if g2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	g3 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[28])))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[37])))
	mC = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dI, mC)
	a = m.M
	if bT == 0 {
		goto dg
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g4 {
		ah = bT
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = g4 + 1
	ah = bT
bm:
	mG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mH = m.G27
	if mG == mH {
		goto dh
	}
	bU = ah
	bq = 0
	hb = -2147483647
	hc = R
di:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	aA = Fn4564(m, bU, hc, hb)
	a = m.M
	if bq == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hd {
		goto ad
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = he
	if he != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	hf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hf {
		goto bn
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hg
	if hg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bn:
	dL = 0
	if aA == dL {
		ec = dL
		goto ae
	}
	if h == 0 {
		goto af
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hh {
		goto af
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hi
	if hi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	dM = mI
dj:
	a1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if a1 == 0 {
		goto dk
	}
	mJ = m.G5
	if a1 != mJ {
		goto dl
	}
dk:
	hj = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if hj != 0 {
		dM = hj
		goto dj
	}
	dN = 0
	u = dN
	w = dN
	aC = dN
dm:
	hm = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[28])))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[38])))
	mM = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dP, mM)
	a = m.M
	if bV == 0 {
		goto dn
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		T = bV
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hn + 1
	T = bV
bo:
	mQ = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[39])))
	mR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hr == 0 {
		goto do
	}
	mS = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, T, hq)
	a = m.M
	ai = mS
dp:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if ai == 0 {
		goto dq
	}
	if 1073741823 < cr {
		goto bp
	}
	hs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hs
	if hs != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bp:
	mU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mV = m.G27
	if mU == mV {
		goto dr
	}
	br = 0
	bW = ai
	hx = S
	hy = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	j = Fn4564(m, bW, hx, hy)
	a = m.M
	if br == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	hB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hB {
		goto bq
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hC
	if hC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bq:
	if j == 0 {
		goto h
	}
	if f == 0 {
		goto ah
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hD {
		goto ah
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hE
	if hE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	mW = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[40])))
	mX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hG == 0 {
		goto dt
	}
	mY = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, j, hF)
	a = m.M
	a2 = mY
du:
	aj = 0
	hH = 82
	if a2 == aj {
		ea = hH
		eb = e
		goto ai
	}
	n = Fn4617(m, a2)
	a = m.M
	if n != 0 {
		goto dv
	}
	C = a2
	D = hH
	E = aj
	F = e
	G = j
c:
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = aC
	if cB == 0 {
		goto aj
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jD {
		goto aj
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jE
	if jE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aj:
	if u == 0 {
		goto ak
	}
	jF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jF {
		goto ak
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jG
	if jG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	if w == 0 {
		goto al
	}
	jH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jH {
		goto al
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jI
	if jI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	b9 = C
	ca = D
	cb = x
	cc = I
	cd = J
	ce = aA
	cf = G
	cg = F
	ch = 0
	ci = dL
	cj = E
	goto U
ae:
	ed = 0
	b9 = ed
	ca = 76
	cb = x
	cc = I
	cd = J
	ce = h
	cf = f
	cg = e
	ch = ed
	ci = ec
	cj = ed
	goto U
ai:
	C = 0
	D = ea
	E = aj
	F = eb
	G = j
	goto c
am:
	C = 0
	D = d9
	E = aj
	F = n
	G = j
	goto c
br:
	d9 = 83
	goto am
bs:
	ea = 86
	eb = o
	goto ai
q:
	dg = b
	ba = d
	bb = J
	bc = aA
	bd = j
	be = o
	bf = q
	bg = I
	bh = x
	dh = J
	goto B
dw:
	jA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jA {
		goto q
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jB
	if jB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto q
f:
	if t == 0 {
		goto an
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ju {
		goto an
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jv
	if jv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	if az == 0 {
		goto ao
	}
	jw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jw {
		goto ao
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jx
	if jx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	if v == 0 {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	kl = x
	km = I
	kn = U
	ko = J
	kp = V
	kq = aA
	goto a6
bt:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	U = js
	V = jt
	goto f
bu:
	if u == 0 {
		goto ap
	}
	jm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jm {
		goto ap
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jn
	if jn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if aC == 0 {
		goto aq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	if w == 0 {
		U = o
		V = j
		goto f
	}
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jq {
		U = o
		V = j
		goto f
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		U = o
		V = j
		goto f
	}
	js = o
	jt = j
	goto bt
a:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i5 {
		goto bv
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i6
	if i6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bv:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i7 {
		goto bw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i8
	if i8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	if p == 0 {
		goto bu
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i9 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = i9 + 1
dx:
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = aC
	if cz == 0 {
		goto ar
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jb {
		goto ar
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jc
	if jc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jd {
		goto as
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	if je != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if w == 0 {
		goto at
	}
	jf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jf {
		goto at
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jg
	if jg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	jh = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = az
	if cA == 0 {
		goto au
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ji {
		goto au
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jj
	if jj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
au:
	if t == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jk {
		goto av
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jl
	if jl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	if v != 0 {
		goto dw
	}
	goto q
b:
	p = 0
	goto a
r:
	C = g
	D = b2
	E = c
	F = o
	G = j
	goto c
s:
	C = iO
	D = 78
	E = 0
	F = e
	G = f
	goto c
dy:
	oC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(oC-oD == 0)
	goto a
bh:
	ox = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ox
	oy = m.G1
	oz = m.G10
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+64768, b)
	a = m.M
	b5 = cp
	b6 = bo
	b7 = z
	b8 = A
	goto n
de:
	dG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gP {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = gP + 1
dz:
	gQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gQ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gQ + 1
dA:
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto bx
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	bp = dH
	bS = dG
	gT = 2
	gU = b + 56
	goto df
dg:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto dB
	}
	mD = m.G13
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, g5, mE)
	a = m.M
	if mF == 0 {
		ec = cq
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g6 = Fn4563(m, dI)
	a = m.M
	if g6 == 0 {
		ec = cq
		goto ae
	}
	ah = g6
	goto bm
dh:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < g7 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = g7 + 1
dC:
	g8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < g8 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = g8 + 1
dD:
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g9 {
		goto by
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ha
	if ha != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
by:
	bU = dJ
	bq = dK
	hb = 2
	hc = b + 56
	goto di
dl:
	hk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hk {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hk + 1
dE:
	dO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hl {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hl + 1
dF:
	mK = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	u = dO
	w = mK
	aC = a1
	goto dm
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	on = m.G63
	iO = 0
	if d4 == iO {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(on)))
	if a6 != aE {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = 0
	cx = d4
dH:
	iW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aw:
	iY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = aC
	if cy == 0 {
		goto ax
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iZ {
		goto ax
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i0
	if i0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ax:
	if u == 0 {
		goto ay
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i1 {
		goto ay
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i2
	if i2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	if w != 0 {
		goto dI
	}
	U = e
	V = f
	goto f
dn:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto dJ
	}
	mN = m.G13
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, ho, mO)
	a = m.M
	if mP == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hp = Fn4563(m, dP)
	a = m.M
	if hp == 0 {
		goto h
	}
	T = hp
	goto bo
do:
	mT = m.Env.PyObject_GetAttr(m, T, hq)
	a = m.M
	ai = mT
	goto dp
dq:
	if 1073741823 < cr {
		goto h
	}
	iN = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iN
	if iN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto h
dr:
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ht {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ht + 1
dK:
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hu + 1
dL:
	hv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hv {
		goto bz
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hw
	if hw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	br = dR
	bW = dQ
	hx = b + 56
	hy = 2
	goto ds
dt:
	mZ = m.Env.PyObject_GetAttr(m, j, hF)
	a = m.M
	a2 = mZ
	goto du
dv:
	hI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hI {
		goto bA
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hJ
	if hJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bA:
	if e == 0 {
		goto az
	}
	hK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hK {
		goto az
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hL
	if hL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	hM = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[28])))
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[38])))
	m1 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, m0, dS, m1)
	a = m.M
	if bX == 0 {
		goto dM
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hN {
		ak = bX
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hN + 1
	ak = bX
bB:
	m5 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[41])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hR == 0 {
		goto dN
	}
	m7 = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, ak, hQ)
	a = m.M
	a3 = m7
dO:
	bY = 83
	if a3 != 0 {
		goto dP
	}
	C = 0
	D = bY
	E = ak
	F = n
	G = j
	goto c
dM:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dQ
	}
	m2 = m.G13
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, hO, m3)
	a = m.M
	if m4 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	hP = Fn4563(m, dS)
	a = m.M
	if hP == 0 {
		goto br
	}
	ak = hP
	goto bB
dN:
	m8 = m.Env.PyObject_GetAttr(m, ak, hQ)
	a = m.M
	a3 = m8
	goto dO
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto bC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bC:
	hU = m.Env.PyObject_IsInstance(m, n, a3)
	a = m.M
	if hU == -1 {
		C = a3
		D = bY
		E = aj
		F = n
		G = j
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		goto bD
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bD:
	if hU != 0 {
		goto dR
	}
	o = n
t:
	ia = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[28])))
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[38])))
	nu = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nt, dV, nu)
	a = m.M
	if b1 == 0 {
		goto dS
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		am = b1
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ib + 1
	am = b1
bE:
	ny = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[42])))
	nz = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if ig == 0 {
		goto dT
	}
	nA = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, am, ie)
	a = m.M
	a5 = nA
dU:
	b2 = 86
	if a5 != 0 {
		goto dV
	}
	C = 0
	D = b2
	E = am
	F = o
	G = j
	goto c
dR:
	m9 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[43])))
	na = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hY == 0 {
		goto dW
	}
	nb = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, n, hX)
	a = m.M
	B = nb
dX:
	if B == 0 {
		d9 = bY
		goto am
	}
	nd = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[44])))
	ne = m.G5
	if bZ != ne {
		goto dY
	}
	nf = m.G5
	if B != nf {
		goto u
	}
	b0 = 1
v:
	h1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h1 {
		goto bF
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h2
	if h2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bF:
	if b0 != 0 {
		goto dZ
	}
	o = n
	goto t
dW:
	nc = m.Env.PyObject_GetAttr(m, n, hX)
	a = m.M
	B = nc
	goto dX
d0:
	no = m.Env.PyUnicode_Equal(m, B, bZ)
	a = m.M
	b0 = base.B2i32(no != 0)
	goto v
u:
	al = m.Env.PyObject_RichCompare(m, B, bZ, int32(2))
	a = m.M
	if al == 0 {
		C = B
		D = bY
		E = aj
		F = n
		G = j
		goto c
	}
	nj = m.G22
	if al == nj {
		goto bG
	}
	nk = m.G21
	if al == nk {
		goto bG
	}
	nl = m.G5
	if al != nl {
		goto d1
	}
bG:
	nm = m.G22
	dU = base.B2i32(al == nm)
d2:
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hZ {
		goto bH
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h0
	if h0 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bH:
	if 0 <= dU {
		b0 = dU
		goto v
	}
	C = B
	D = bY
	E = 0
	F = n
	G = j
	goto c
dY:
	dT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ng = m.G25
	if dT == ng {
		goto u
	}
	nh = m.G24
	if dT != nh {
		goto d3
	}
	if B != bZ {
		goto u
	}
	b0 = 1
	goto v
d3:
	ni = m.G26
	if dT != ni {
		goto u
	}
	if B != bZ {
		goto d0
	}
	b0 = 1
	goto v
d1:
	nn = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	dU = nn
	goto d2
dZ:
	np = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[40])))
	nq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if h4 == 0 {
		goto d4
	}
	nr = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, n, h3)
	a = m.M
	a4 = nr
d5:
	h5 = 85
	if a4 == 0 {
		d9 = h5
		goto am
	}
	cs = Fn4617(m, a4)
	a = m.M
	if cs == 0 {
		C = a4
		D = h5
		E = aj
		F = n
		G = j
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto bI
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h7
	if h7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bI:
	h8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h8 {
		o = cs
		goto t
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h9
	if h9 != 0 {
		o = cs
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = cs
	goto t
d4:
	ns = m.Env.PyObject_GetAttr(m, n, h3)
	a = m.M
	a4 = ns
	goto d5
dS:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto d6
	}
	nv = m.G13
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, ic, nw)
	a = m.M
	if nx == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	id = Fn4563(m, dV)
	a = m.M
	if id == 0 {
		goto bs
	}
	am = id
	goto bE
dT:
	nB = m.Env.PyObject_GetAttr(m, am, ie)
	a = m.M
	a5 = nB
	goto dU
dV:
	ih = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ih {
		goto bJ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ii
	if ii != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bJ:
	ij = m.Env.PyObject_IsInstance(m, o, a5)
	a = m.M
	if ij == -1 {
		C = a5
		D = b2
		E = aj
		F = o
		G = j
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ik {
		goto bK
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = il
	if il != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	if ij == 0 {
		goto bu
	}
	nC = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[43])))
	nD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	in = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if in == 0 {
		goto d7
	}
	nE = m.T0[in].(func(*base.Module, int32, int32) int32)(m, o, im)
	a = m.M
	g = nE
d8:
	if g == 0 {
		ea = b2
		eb = o
		goto ai
	}
	nG = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[45])))
	nH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if ip == 0 {
		goto d9
	}
	nI = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, y, io)
	a = m.M
	c = nI
ea:
	if c != 0 {
		goto eb
	}
	C = g
	D = b2
	E = aj
	F = o
	G = j
	goto c
d7:
	nF = m.Env.PyObject_GetAttr(m, o, im)
	a = m.M
	g = nF
	goto d8
d9:
	nJ = m.Env.PyObject_GetAttr(m, y, io)
	a = m.M
	c = nJ
	goto ea
eb:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nK = m.G25
	if b3 != nK {
		goto ec
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G25
	if iq != nL {
		goto ed
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
	o0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(oZ, o0) != 0 {
		goto b
	}
	p = 1
	goto a
g:
	if aD < 0 {
		goto r
	}
	p = aD
	goto a
aA:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	aD = d2
	goto g
i:
	ap = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if ap == 0 {
		goto r
	}
	oi = m.G22
	if ap == oi {
		goto bL
	}
	oj = m.G21
	if ap == oj {
		goto bL
	}
	ok = m.G5
	if ap != ok {
		goto ee
	}
bL:
	ol = m.G22
	cw = base.B2i32(ap == ol)
ef:
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		aD = cw
		goto g
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		aD = cw
		goto g
	}
	d2 = cw
	d3 = ap
	goto aA
ec:
	nT = m.G24
	if b3 != nT {
		goto eg
	}
	if g == c {
		p = 1
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nU = m.G24
	if iv != nU {
		goto eh
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu != dX {
		goto ei
	}
	b4 = int32(uint32(cu) >> 3)
ej:
	if b4 == 0 {
		p = 1
		goto a
	}
	if b4 == 1 {
		goto dy
	}
	iB = b4 << 2
	iC = 8
	dY = b4
	dZ = g + iB + iC
	d0 = c + iB + iC
ek:
	nV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	nW = *(*int32)(unsafe.Add(a, uint32(d0)))
	iD = nV - nW
	if uint32(dY) < 2 {
		goto el
	}
	iE = -4
	if iD == 0 {
		dY = dY + -1
		dZ = dZ + iE
		d0 = d0 + iE
		goto ek
	}
el:
	p = base.B2i32(iD == 0)
	goto a
ed:
	nM = m.G24
	if iq != nM {
		goto i
	}
	cl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dW) {
		goto em
	}
	ir = 1
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(cl, base.F64_convert_i32_s(nN*(ir-dW&3))) != 0 {
		goto b
	}
	p = ir
	goto a
em:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cl)<<1) {
		goto b
	}
	is = dW & 3
	if base.F64_ge(cl, float64(0)) == 0 {
		goto en
	}
	if 1 < uint32(is) {
		goto b
	}
	if base.F64_lt(cl, float64(1.073741824e+09)) != 0 {
		goto b
	}
eo:
	an = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if an == 0 {
		goto r
	}
	nO = m.G22
	if an == nO {
		goto bM
	}
	nP = m.G21
	if an == nP {
		goto bM
	}
	nQ = m.G5
	if an != nQ {
		goto ep
	}
bM:
	nR = m.G22
	ct = base.B2i32(an == nR)
eq:
	it = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < it {
		aD = ct
		goto g
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iu
	if iu == 0 {
		d2 = ct
		d3 = an
		goto aA
	}
	aD = ct
	goto g
en:
	if is == 0 {
		goto b
	}
	if base.F64_gt(cl, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto eo
ep:
	nS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	ct = nS
	goto eq
eg:
	n4 = m.G26
	if b3 != n4 {
		goto er
	}
	if g != c {
		goto es
	}
	p = 1
	goto a
eh:
	nX = m.G25
	if iv != nX {
		goto i
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(d1) {
		goto et
	}
	iF = 1
	nY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(cm, base.F64_convert_i32_s(nY*(iF-d1&3))) != 0 {
		p = iF
		goto a
	}
	goto b
ei:
	iw = 3
	ix = cu & iw
	if ix != dX&iw {
		p = 0
		goto a
	}
	iy = 0
	iz = 3
	iA = int32(uint32(cu) >> (uint(iz) % 32))
	if base.B2i32(iA-int32(uint32(dX)>>(uint(iz)%32)) != iy)&base.B2i32(ix != 1) != 0 {
		p = iy
		goto a
	}
	b4 = iA
	goto ej
et:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cm)<<1) {
		goto b
	}
	iG = d1 & 3
	if base.F64_ge(cm, float64(0)) == 0 {
		goto eu
	}
	if 1 < uint32(iG) {
		goto b
	}
	if base.F64_lt(cm, float64(1.073741824e+09)) != 0 {
		goto b
	}
ev:
	ao = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if ao == 0 {
		goto r
	}
	nZ = m.G22
	if ao == nZ {
		goto bN
	}
	n0 = m.G21
	if ao == n0 {
		goto bN
	}
	n1 = m.G5
	if ao != n1 {
		goto ew
	}
bN:
	n2 = m.G22
	cv = base.B2i32(ao == n2)
ex:
	iH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iH {
		aD = cv
		goto g
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iI
	if iI == 0 {
		d2 = cv
		d3 = ao
		goto aA
	}
	aD = cv
	goto g
eu:
	if iG == 0 {
		goto b
	}
	if base.F64_gt(cm, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ev
ew:
	n3 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cv = n3
	goto ex
er:
	n8 = m.G30
	if b3 != n8 {
		goto ey
	}
	if g != c {
		goto ez
	}
	p = 1
	goto a
es:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n6 = m.G26
	if n5 != n6 {
		goto i
	}
	n7 = m.Env.PyUnicode_Equal(m, g, c)
	a = m.M
	p = base.B2i32(n7 != 0)
	goto a
ey:
	od = m.G31
	if b3 != od {
		goto i
	}
	if g != c {
		goto eA
	}
	p = 1
	goto a
ez:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = m.G30
	if iJ == n9 {
		oa = Fn4618(m, g, c)
		a = m.M
		p = oa
		goto a
	}
	ob = m.G31
	if iJ != ob {
		goto i
	}
	oc = Fn4619(m, g, c)
	a = m.M
	p = oc
	goto a
eA:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oe = m.G31
	if iK == oe {
		of = Fn4620(m, g, c)
		a = m.M
		p = of
		goto a
	}
	og = m.G30
	if iK != og {
		goto i
	}
	oh = Fn4621(m, g, c)
	a = m.M
	p = oh
	goto a
ee:
	om = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	cw = om
	goto ef
dG:
	oo = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(oo)+84))
	if iP&67108864 == 0 {
		goto eB
	}
	op = Fn4622(m, a6, aE)
	a = m.M
	d8 = op
bO:
	if d8 == 0 {
		goto s
	}
bP:
	iU = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = iV
	if iU == iV {
		goto aw
	}
	cx = iU
	goto dH
eB:
	oq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+84))
	if -1 < or {
		goto w
	}
	if -1 < iP {
		goto w
	}
	os = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	if os&1073741824 == 0 {
		goto w
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+87)))
	if ot&64 == 0 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a6)+172))
	if d5 == 0 {
		goto eC
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if iQ < 1 {
		goto s
	}
	d6 = d5 + 16
	iR = iQ
eD:
	ou = *(*int32)(unsafe.Add(a, uint32(d6)))
	if ou == aE {
		goto bP
	}
	iS = iR + -1
	if iS == 0 {
		goto s
	}
	d6 = d6 + 4
	iR = iS
	goto eD
w:
	ow = m.Env.PyErr_GivenExceptionMatches(m, a6, aE)
	a = m.M
	d8 = ow
	goto bO
eC:
	d7 = a6
eE:
	if d7 == 0 {
		goto eF
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iT != aE {
		d7 = iT
		goto eE
	}
	goto bP
eF:
	ov = m.G15
	d8 = base.B2i32(aE == ov)
	goto bO
dI:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(i3 <= 1073741823) {
		U = e
		V = f
		goto f
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i4
	if i4 != 0 {
		U = e
		V = f
		goto f
	}
	js = e
	jt = f
	goto bt
cX:
	jO = 122704
	goto cY
o:
	em = 0
	b9 = em
	ca = 69
	cb = l
	cc = k
	cd = i
	ce = h
	cf = f
	cg = e
	ch = em
	ci = jX
	cj = em
	goto U
cR:
	oJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(oJ)+84))
	if jY&67108864 == 0 {
		goto eG
	}
	oK = Fn4622(m, a7, aF)
	a = m.M
	el = oK
bQ:
	if el == 0 {
		goto o
	}
bR:
	j3 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = j4
	if j3 == j4 {
		goto Y
	}
	cD = j3
	goto cS
eG:
	oL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+84))
	if -1 < oM {
		goto x
	}
	if -1 < jY {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if oN&1073741824 == 0 {
		goto x
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if oO&64 == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if ei == 0 {
		goto eH
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if jZ < 1 {
		goto o
	}
	ej = ei + 16
	j0 = jZ
eI:
	oP = *(*int32)(unsafe.Add(a, uint32(ej)))
	if oP == aF {
		goto bR
	}
	j1 = j0 + -1
	if j1 == 0 {
		goto o
	}
	ej = ej + 4
	j0 = j1
	goto eI
x:
	oR = m.Env.PyErr_GivenExceptionMatches(m, a7, aF)
	a = m.M
	el = oR
	goto bQ
eH:
	ek = a7
eJ:
	if ek == 0 {
		goto eK
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if j2 != aF {
		ek = j2
		goto eJ
	}
	goto bR
eK:
	oQ = m.G15
	el = base.B2i32(aF == oQ)
	goto bQ
cp:
	oV = m.Env.PyObject_GetAttr(m, K, kr)
	a = m.M
	ck = oV
	goto cq
cr:
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		y = aG
		b = aq
		d = ck
		i = av
		h = ax
		f = aw
		e = au
		s = ar
		N = aH
		O = aI
		P = aJ
		Q = aK
		R = aL
		S = aM
		k = at
		l = as
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		y = aG
		b = aq
		d = ck
		i = av
		h = ax
		f = aw
		e = au
		s = ar
		N = aH
		O = aI
		P = aJ
		Q = aK
		R = aL
		S = aM
		k = at
		l = as
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = aG
	b = aq
	d = ck
	i = av
	h = ax
	f = aw
	e = au
	s = ar
	N = aH
	O = aI
	P = aJ
	Q = aK
	R = aL
	S = aM
	k = at
	l = as
	goto M
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l7, b, fa, l8, c6, fb, dN, fc, dO, fd, l9, ma, dP, fe, dQ, ff int32
	var c7, mb, mc, md, me, mf, fg, dR, dS, fh, mg, fi, fj, dT, a4, a5 int32
	var mh, mi, mj, mk, fk, fl, c8, c9, dU, fm, ml, fn, fo, ab, mm, mn int32
	var fp, fq, fr, fs, ft, c, fu, mo, da, mp, fv, mq, fw, mr, ms, o int32
	var fx, fy, fz, mt, mu, k, fA, dV, fB, fC, fD, mv, mw, mx, fE, fF int32
	var fG, a6, my, db, dW, fH, dc, fI, mz, dX, mA, bS, fJ, fK, mB, mC int32
	var mD, fL, z, mE, fM, mF, fN, mG, mH, A, fO, fP, mI, mJ, dY, dZ int32
	var fQ, fR, fS, fT, bT, fU, a7, fV, mK, fW, fX, fY, fZ, f0, mL, f1 int32
	var d0, mM, f2, mN, mO, p, d1, mP, mQ, mR, mS, f3, f4, dd, f5, f6 int32
	var f7, f8, f9, ga, gb, mT, d2, mU, bU, gc, gd, mV, mW, mX, ge, B int32
	var mY, gf, mZ, gg, m0, m1, v, gh, gi, m2, gj, d3, m3, gk, m4, m5 int32
	var a8, m6, m7, d4, d5, gl, gm, gn, gp, a9, gq, bV, gr, gs, gt, gu int32
	var gv, gw, gx, gy, h, m8, bW, m9, na, d6, nb, nc, nd, ne, C, nf int32
	var ng, nh, ni, nj, d7, gz, gA, gB, gC, d8, gD, nk, gE, nl, gF, nm int32
	var gG, nn, no, d, ac, np, gH, d9, nq, gI, nr, ns, ad, ea, gJ, gK int32
	var nt, nu, nv, bX, gL, gM, gN, nw, nx, ny, ba, gO, l, gP, gQ, nz int32
	var bb, gR, gS, D, E, nA, eb, gT, nB, bY, ec, gU, nC, bc, gV, gW int32
	var gX, gY, nD, nE, nF, gZ, g0, nG, nH, nI, bZ, b0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, ed, g9, ha, nJ, hb, nK, nL, ae, hc, ee, nM, hd int32
	var he, hf, i, hg, hh, hi, nN, ef, hj, nO, nP, hk, eg, hl, hm, hn int32
	var nQ, eh, nR, b1, ho, hp, nS, nT, nU, hq, F, nV, hr, nW, hs, nX int32
	var nY, G, ht, hu, nZ, n0, ei, ej, hv, hw, hx, hy, b2, bd, hz, hA int32
	var n1, n2, hB, hC, hD, hE, hF, af, hG, n3, hH, hI, hJ, n4, ek, hK int32
	var n5, n6, hL, el, hM, hN, n7, n8, R, n9, hO, oa, hP, ob, oc, H int32
	var be, hQ, hR, od, oe, em, en, hS, hT, hU, hV, eo, b3, hW, hX, of int32
	var og, hY, hZ, h0, ag, h1, oh, h2, h3, h4, oi, ep, h5, oj, ok, h6 int32
	var eq, h7, h8, ol, om, S, on, h9, oo, ia, op, oq, I, ib, ic, id int32
	var ie, ig, or, os, er, es, ih, ii, ij, ik, et, b4, il, im, ot, ou int32
	var in, io, ip, ov, ow, T, ox, iq, oy, ir, oz, oA, w, is, it, eu int32
	var b5, oB, oC, oD, oE, b6, oF, oG, ev, ew, iu, iv, iw, ix, ex, iy int32
	var b7, iz, iA, iB, iC, iD, iE, e, oH, oI, f, iF, de, iG, oJ, oK int32
	var oL, iH, iI, oM, oN, oO, iJ, iK, oP, oQ, oR, ey, b8, oS, oT, oU int32
	var oV, g, b9, oW, oX, U, iL, oY, iM, oZ, iN, o0, o1, n, iO, iP int32
	var iQ, J, df, ah, iR, iS, iT, iU, dg, iV, o2, iW, o3, o4, o5, iX int32
	var iY, iZ, o6, o7, ez, eA, i0, i1, i2, i3, i4, bf, dh, i5, o8, o9 int32
	var pa, pb, pc, ai, i6, j, i7, i8, i9, ja, jb, jc, eB, jd, je, jf int32
	var di, pd, jg, pe, jh, pf, pg, K, ph, ji, pi, jj, pj, pk, q, jk int32
	var jl, pl, pm, pn, po, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, pp, pq, pr, jy, jz, ps, pt, pu, jA, ca, pv, pw, px, py, r int32
	var jB, cb, pz, pA, V, jC, pB, jD, pC, jE, pD, pE, s, jF, jG, jH int32
	var jI, jJ, W, dj, aj, jK, pF, jL, pG, pH, pI, jM, jN, eC, jO, jP int32
	var pJ, pK, eD, eE, jQ, jR, jS, jT, bg, jU, dk, jV, pL, pM, ak, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, eF, j4, j5, j6, dl, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, pN, pO, X, pP, kh, pQ, ki, pR, pS, x int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, pT, pU, Y, pV int32
	var pW, eG, eH, kv, kw, kx, ky, kz, cc, eI, kA, pX, pY, bh, kB, kC int32
	var pZ, p0, eJ, eK, kD, kE, kF, kG, kH, bi, dm, kI, p1, al, kJ, dn int32
	var kK, kL, kM, kN, kO, kP, eL, kQ, kR, kS, eM, kT, kU, L, kV, kW int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, cd, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, e6 int32
	var kX, kY, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, N, O, P int32
	var Q, cp, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le, lf, lg, am, cq, bu, bv, e7, an, ao, ap, aq, ar, as, lh int32
	var li, lj, lk, Z, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, ly, lz, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, lA, lB, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var lC, lD, cN, cO, cP, cQ, cR, cS, cT, cU, cV, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, lE, lF, dH, cW, cX, cY, cZ, c0, c1, c2, lG, e8 int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, lH, lI, aW, aX, aY, aZ, a0, a1 int32
	var a2, lJ, lK, lL, lM, lN, lO, lP, lQ, t, u, lR, aa, y, a3, lS int32
	var lT, dI, lU, lV, dJ, lW, lX, c3, dK, p2, p3, p4, dL, lY, lZ, dM int32
	var l4, l5, l6, c4, c5 int32
	var p5, e9 int64
	_, _, _ = md, mm, p4
	l7 = m.G0
	b = l7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	fa = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l8
	p5 = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p5
	if l3 == 0 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 < 0 {
		goto h
	}
	if c6 == 0 {
		goto T
	}
	fb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bp
	case 1:
		goto U
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c7 + 79213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7 + 27185
	mb = m.G10
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, c7+122245, b)
	a = m.M
i:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dM == 0 {
		goto s
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < l4 {
		goto s
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = l5
	if l5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
s:
	l6 = m.G1
	Fn4944(m, l6+79162, 569, l6+3579)
	a = m.M
	c4 = 0
	c5 = b
j:
	m.G0 = c5 + 96
	return c4
h:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dL == 0 {
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < lY {
		goto i
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = lZ
	if lZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK + 79213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK + 27185
	p2 = m.G10
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dK+122245, b+32)
	a = m.M
	goto h
bs:
	c3 = a4 + 2
	goto e
bt:
	c3 = a4 + 3
	goto e
k:
	fl = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[48])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[49])))
	if fm < 1 {
		goto V
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	if ml != 28 {
		goto V
	}
	fn = m.G1
	fo = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[49]))) = fo
	ab = *(*int32)(unsafe.Add(a, uint32(fn+940308+fo<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab))) = e9
	mm = m.Env.PyObject_Init(m, ab, c8)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	c = ab
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	fu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fu {
		da = c9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fu + 1
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	da = mo
bv:
	mp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[51])))
	mq = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fw == 0 {
		goto bw
	}
	mr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, da, fv)
	a = m.M
	o = mr
bx:
	fx = 570
	if o == 0 {
		t = fx
		u = c
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fy + 1
by:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = m.Env.PyObject_VectorcallMethod(m, mu, b+64, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		goto t
	}
	dV = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		fC = dV
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto t
	}
	fC = fB
bz:
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if k == 0 {
		t = fx
		u = c
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mw = m.G28
	if mv != mw {
		goto W
	}
	mx = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if mx == 0 {
		goto W
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if fE <= 1073741823 {
		goto bA
	}
	dc = k
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	fI = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[53])))
	dX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[54])))
	mA = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, mz, dX, mA)
	a = m.M
	if bS == 0 {
		goto bB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fJ {
		z = bS
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fJ + 1
	z = bS
X:
	mE = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[55])))
	mF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fN == 0 {
		goto bC
	}
	mG = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, z, fM)
	a = m.M
	A = mG
bD:
	if A != 0 {
		goto bE
	}
	li = 572
	lj = z
	lk = 0
bF:
	Z = 0
	at = li
	au = lj
	av = Z
	aw = Z
	ax = Z
	ay = Z
	az = lk
	aA = Z
	aB = Z
	aC = Z
	aD = Z
l:
	ll = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ll {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lm
	if lm != 0 {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	ln = at
	lo = au
	lp = aw
	lq = az
	lr = aA
	ls = aD
	lt = ax
	lu = ay
	lv = aC
	lw = av
	lx = aB
bG:
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
	aE = ln
	aF = lw
	aG = lp
	aH = lt
	aI = lu
	aJ = lq
	aK = lr
	aL = lx
	aM = lv
	aN = ls
f:
	if aN == 0 {
		bw = aE
		bx = b
		by = aF
		bz = aG
		bA = aH
		bB = aI
		bC = aJ
		bD = c
		bE = aK
		bF = aL
		bG = aM
		goto m
	}
	cr = aE
	cs = b
	ct = aF
	cu = aG
	cv = aH
	cw = aI
	cx = aJ
	cy = c
	cz = aK
	cA = aL
	cB = aM
	cC = aN
Y:
	ly = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ly {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lz
	if lz != 0 {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bw = cr
	bx = cs
	by = ct
	bz = cu
	bA = cv
	bB = cw
	bC = cx
	bD = cy
	bE = cz
	bF = cA
	bG = cB
m:
	if bz == 0 {
		cD = bw
		cE = bx
		cF = by
		cG = bA
		cH = bB
		cI = bC
		cJ = bD
		cK = bE
		cL = bF
		cM = bG
		goto v
	}
	bH = bw
	bI = bx
	bJ = by
	bK = bz
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
w:
	lA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lA {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = lB
	if lB != 0 {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	cD = bH
	cE = bI
	cF = bJ
	cG = bL
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
v:
	if cF == 0 {
		cN = cD
		cO = cE
		cP = cG
		cQ = cH
		cR = cI
		cS = cJ
		cT = cK
		cU = cL
		cV = cM
		goto x
	}
	do = cD
	dp = cE
	dq = cF
	dr = cG
	ds = cH
	dt = cI
	du = cJ
	dv = cK
	dw = cL
	dx = cM
bH:
	lC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lC {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lD
	if lD != 0 {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	cN = do
	cO = dp
	cP = dr
	cQ = ds
	cR = dt
	cS = du
	cT = dv
	cU = dw
	cV = dx
x:
	if cR == 0 {
		dH = cN
		cW = cO
		cX = cP
		cY = cQ
		cZ = cS
		c0 = cT
		c1 = cU
		c2 = cV
		goto y
	}
	dy = cN
	dz = cO
	dA = cP
	dB = cQ
	dC = cR
	dD = cS
	dE = cT
	dF = cU
	dG = cV
bI:
	lE = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lE {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lF
	if lF != 0 {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	dH = dy
	cW = dz
	cX = dA
	cY = dB
	cZ = dD
	c0 = dE
	c1 = dF
	c2 = dG
y:
	lG = m.G1
	Fn4944(m, lG+79162, dH, lG+3579)
	a = m.M
	e8 = 0
	if c0 == e8 {
		aW = e8
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		a1 = c1
		a2 = c2
		goto z
	}
	aO = e8
	aP = cW
	aQ = cX
	aR = cY
	aS = cZ
	aT = c0
	aU = c1
	aV = c2
n:
	lH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lH {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lI
	if lI != 0 {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aU
	a2 = aV
z:
	if aZ == 0 {
		goto A
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lJ {
		goto A
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lK
	if lK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lL {
		goto B
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lM
	if lM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lN {
		goto C
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lO
	if lO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if aY == 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lP {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lQ
	if lQ != 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	y = aX
	a3 = a0
o:
	lS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lS {
		goto Z
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lT
	if lT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if dI == 0 {
		goto D
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lU {
		goto D
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lV
	if lV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if dJ == 0 {
		c4 = aa
		c5 = y
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < lW {
		c4 = aa
		c5 = y
		goto j
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lX
	if lX != 0 {
		c4 = aa
		c5 = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	c4 = aa
	c5 = y
	goto j
aa:
	fg = (2 - l2) & 3
	if fg == 0 {
		dT = l2
		goto bJ
	}
	dR = l2
	dS = b + 56 + l2<<2
	fh = fg
bK:
	mg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if mg == 0 {
		c3 = dR
		goto e
	}
	fi = dR + 1
	fj = fh + -1
	if fj != 0 {
		dR = fi
		dS = dS + 4
		fh = fj
		goto bK
	}
	dT = fi
bJ:
	if uint32(l2+1) < 3 {
		goto k
	}
	a4 = dT
	a5 = b + 56 + dT<<2
bL:
	mh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if mh == 0 {
		c3 = a4
		goto e
	}
	mi = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if mi != 0 {
		goto bM
	}
	c3 = a4 + 1
	goto e
bp:
	me = m.G1
	mf = Fn5146(m, l3, fb, b+64, b+56, l2, c6, me+79213)
	a = m.M
	if mf < 0 {
		goto h
	}
	goto aa
T:
	if l2 != 2 {
		goto br
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fe = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fe {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fe + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ff {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ff + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	goto k
U:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fd + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	l9 = m.G1
	ma = Fn5146(m, l3, fb, b+64, b+56, l2, c6, l9+79213)
	a = m.M
	if ma < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fc + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	goto U
bM:
	mj = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if mj == 0 {
		goto bs
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if mk == 0 {
		goto bt
	}
	fk = a4 + 4
	if fk != 2 {
		a4 = fk
		a5 = a5 + 16
		goto bL
	}
	goto k
a:
	lR = m.G1
	Fn4944(m, lR+79162, t, lR+3579)
	a = m.M
	aa = 0
	y = b
	a3 = u
	goto o
V:
	mn = *(*int32)(unsafe.Add(a, uint32(c8)+152))
	fp = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, c8, 0)
	a = m.M
	if fp != 0 {
		c = fp
		goto bu
	}
	fq = 569
	fr = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < fs {
		t = fq
		u = fr
		goto a
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = fs + 1
	t = fq
	u = ft
	goto a
bw:
	ms = m.Env.PyObject_GetAttr(m, da, fv)
	a = m.M
	o = ms
	goto bx
c:
	lh = m.G1
	Fn4944(m, lh+79162, an, lh+3579)
	a = m.M
	aO = 0
	aP = b
	aQ = ao
	aR = ap
	aS = c
	aT = aq
	aU = ar
	aV = as
	goto n
d:
	e7 = 0
	an = bu
	ao = bv
	ap = e7
	aq = d
	ar = e7
	as = e7
	goto c
ab:
	cq = 0
	aE = 579
	aF = cq
	aG = l
	aH = cq
	aI = cq
	aJ = 0
	aK = d
	aL = cq
	aM = cq
	aN = ba
	goto f
E:
	bu = 584
	bv = 0
	goto d
ac:
	am = 0
	at = le
	au = lf
	av = am
	aw = am
	ax = am
	ay = am
	az = lg
	aA = d
	aB = am
	aC = am
	aD = am
	goto l
ad:
	bu = 588
	bv = 0
	goto d
ae:
	bu = 591
	bv = 0
	goto d
af:
	ld = 0
	do = k7
	dp = b
	dq = k8
	dr = ld
	ds = k9
	dt = ld
	du = c
	dv = la
	dw = lb
	dx = lc
	goto bH
ag:
	k6 = 0
	k7 = k2
	k8 = k3
	k9 = k4
	la = k5
	lb = k6
	lc = k6
	goto af
ah:
	bu = 594
	bv = 0
	goto d
ai:
	k1 = 0
	an = kZ
	ao = k0
	ap = e
	aq = d
	ar = k1
	as = k1
	goto c
b:
	cp = 0
	cr = N
	cs = b
	ct = O
	cu = cp
	cv = cp
	cw = P
	cx = cp
	cy = c
	cz = d
	cA = cp
	cB = cp
	cC = Q
	goto Y
g:
	if bk == 0 {
		aE = bj
		aF = bl
		aG = bm
		aH = bn
		aI = bo
		aJ = bp
		aK = bq
		aL = br
		aM = bs
		aN = bt
		goto f
	}
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	goto l
F:
	e6 = 0
	kX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kX {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kY
	if kY != 0 {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bj = cf
	bk = cg
	bl = ch
	bm = ci
	bn = cj
	bo = ck
	bp = cl
	bq = cm
	br = cn
	bs = co
	bt = e6
	goto g
G:
	ce = eW
	cf = eX
	cg = eY
	ch = eZ
	ci = e0
	cj = e1
	ck = e2
	cl = 0
	cm = e3
	cn = e4
	co = e5
	goto F
aj:
	cd = 0
	at = 614
	au = x
	av = cd
	aw = cd
	ax = cd
	ay = e
	az = cd
	aA = d
	aB = g
	aC = j
	aD = cd
	goto l
ak:
	if eN != 0 {
		ce = eN
		cf = eO
		cg = eP
		ch = eQ
		ci = eR
		cj = eS
		ck = e
		cl = eT
		cm = d
		cn = eU
		co = eV
		goto F
	}
	bj = eO
	bk = eP
	bl = eQ
	bm = eR
	bn = eS
	bo = e
	bp = eT
	bq = d
	br = eU
	bs = eV
	bt = 0
	goto g
p:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if kW <= 1073741823 {
		goto bR
	}
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
bS:
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kt {
		goto al
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ku
	if ku != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[56])))
	Y = Fn4925(m, pU)
	a = m.M
	if Y == 0 {
		goto aj
	}
	pV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pW = m.G27
	if pV == pW {
		goto bT
	}
	kz = -2147483647
	cc = Y
	eI = 0
	kA = bb
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pY
	bh = Fn4931(m, cc, kA, kz)
	a = m.M
	Fn4894(m, eI)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
am:
	if bh == 0 {
		goto aj
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p0 = m.G27
	if pZ == p0 {
		goto bV
	}
	kH = -2147483646
	bi = x
	dm = 0
	kI = gR
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	p1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[58])))
	if al == 0 {
		kQ = bh
		kR = bi
		kS = dm
		goto bX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kJ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kJ + 1
bY:
	dn = m.Env.PyObject_Vectorcall(m, bi, kI, kH, al)
	a = m.M
	Fn4894(m, dm)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kK {
		goto an
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kL
	if kL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
an:
	kM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kM {
		goto ao
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kN
	if kN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	kO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ap:
	if dn != 0 {
		goto bZ
	}
	eL = 0
	kQ = eL
	kR = eL
	kS = eL
bX:
	eM = 0
	eN = kQ
	eO = 613
	eP = kR
	eQ = kS
	eR = eM
	eS = eM
	eT = eM
	eU = g
	eV = j
	goto ak
aq:
	ks = 0
	eW = kk
	eX = kl
	eY = km
	eZ = kn
	e0 = ks
	e1 = ks
	e2 = ko
	e3 = kp
	e4 = kq
	e5 = kr
	goto G
ar:
	if 1073741823 < dW {
		dc = db
		goto u
	}
	fH = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		dc = db
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dc = db
	goto u
W:
	fG = m.Env.PySequence_List(m, k)
	a = m.M
	if fG != 0 {
		goto b0
	}
	a6 = 0
	kk = k
	kl = 570
	km = a6
	kn = a6
	ko = a6
	kp = a6
	kq = a6
	kr = a6
	goto aq
bA:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	db = k
	dW = fF
	goto ar
b0:
	my = *(*int32)(unsafe.Add(a, uint32(k)))
	db = fG
	dW = my
	goto ar
bB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto as
	}
	mB = m.G13
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, fK, mC)
	a = m.M
	if mD != 0 {
		goto b1
	}
	t = 572
	u = c
	goto a
as:
	fL = Fn4947(m, dX)
	a = m.M
	if fL != 0 {
		z = fL
		goto X
	}
	t = 572
	u = c
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bC:
	mH = m.Env.PyObject_GetAttr(m, z, fM)
	a = m.M
	A = mH
	goto bD
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fO {
		goto at
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fP
	if fP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mJ = m.G27
	if mI == mJ {
		goto b2
	}
	bT = A
	fU = -2147483647
	a7 = 0
	fV = b + 68
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	mK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mK
	fW = Fn4931(m, bT, fV, fU)
	a = m.M
	if a7 == 0 {
		goto H
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	fZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fZ {
		goto au
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f0
	if f0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
au:
	if fW != 0 {
		goto b4
	}
	t = 572
	u = c
	goto a
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fQ + 1
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fR {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fR + 1
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto av
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	bT = dY
	fU = 2
	a7 = dZ
	fV = b + 64
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fW
	mL = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[59])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if f2 == 0 {
		goto b7
	}
	mN = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d0, f1)
	a = m.M
	p = mN
b8:
	d1 = 573
	if p == 0 {
		t = d1
		u = c
		goto a
	}
	mP = m.G22
	if p == mP {
		goto aw
	}
	mQ = m.G21
	if p == mQ {
		goto aw
	}
	mR = m.G5
	if p != mR {
		goto b9
	}
aw:
	mS = m.G22
	f5 = base.B2i32(p == mS)
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if f5 != 0 {
		goto cb
	}
	f8 = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < f9 {
		h = f8
		goto ay
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = f9 + 1
	h = ga
ay:
	m8 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[60])))
	m9 = m.G5
	if bW != m9 {
		goto cc
	}
	na = m.G5
	if h != na {
		goto q
	}
I:
	nk = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gE {
		goto cd
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = gE + 1
cd:
	gF = *(*int32)(unsafe.Add(a, uint32(h)))
	nm = m.G5
	if 1073741823 < gF {
		d = nm
		goto J
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	nn = m.G5
	if gG != 0 {
		d = nn
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	no = m.G5
	d = no
J:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto ce
	}
	bu = 578
	bv = 0
	goto d
b7:
	mO = m.Env.PyObject_GetAttr(m, d0, f1)
	a = m.M
	p = mO
	goto b8
az:
	kf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kf {
		goto aA
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kg
	if kg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if ke != 0 {
		goto cf
	}
	L = j
	goto p
cg:
	if f != 0 {
		goto ch
	}
	kZ = 621
	k0 = 0
	goto ai
aB:
	jv = 0
	bw = jo
	bx = b
	by = jp
	bz = jq
	bA = jv
	bB = jr
	bC = jv
	bD = c
	bE = js
	bF = jt
	bG = ju
	goto m
b9:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto ca
	}
	dd = 0
	jo = 573
	jp = f3
	jq = p
	jr = dd
	js = dd
	jt = dd
	ju = dd
	goto aB
r:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+8))
	f = m.Env.PyDict_New(m)
	a = m.M
	if oI == 0 {
		goto cg
	}
	if f != 0 {
		goto ci
	}
	kZ = 598
	k0 = 0
	goto ai
cj:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[61])))
	T = Fn4925(m, ow)
	a = m.M
	if T == 0 {
		goto ah
	}
	ox = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[62])))
	oy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if ir == 0 {
		goto ck
	}
	oz = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, iq)
	a = m.M
	w = oz
cl:
	if w != 0 {
		goto cm
	}
	le = 594
	lf = T
	lg = 0
	goto ac
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ie {
		goto aC
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ig
	if ig != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	or = *(*int32)(unsafe.Add(a, uint32(I)+4))
	os = m.G27
	if or == os {
		goto co
	}
	et = 0
	b4 = I
	il = -2147483647
	im = bb
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ou
	in = Fn4931(m, b4, im, il)
	a = m.M
	Fn4894(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < io {
		goto aD
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ip
	if ip != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aD:
	if in == 0 {
		goto ae
	}
	e = in
	goto r
aE:
	k2 = ib
	k3 = ic
	k4 = 0
	k5 = id
	goto ag
cb:
	gb = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[53])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[64])))
	mU = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, mT, d2, mU)
	a = m.M
	if bU == 0 {
		goto cq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gc {
		B = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gc + 1
	B = bU
aF:
	mY = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[65])))
	mZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gg == 0 {
		goto cr
	}
	m0 = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, B, gf)
	a = m.M
	v = m0
cs:
	if v != 0 {
		goto ct
	}
	li = 573
	lj = B
	lk = 0
	goto bF
cq:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto cu
	}
	mV = m.G13
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, gd, mW)
	a = m.M
	if mX == 0 {
		t = d1
		u = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	ge = Fn4947(m, d2)
	a = m.M
	if ge == 0 {
		t = d1
		u = c
		goto a
	}
	B = ge
	goto aF
cr:
	m1 = m.Env.PyObject_GetAttr(m, B, gf)
	a = m.M
	v = m1
	goto cs
ct:
	gh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	m2 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[59])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m3 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if gk == 0 {
		goto cv
	}
	m4 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d3, gj)
	a = m.M
	a8 = m4
cw:
	if a8 != 0 {
		goto cx
	}
	ib = 573
	ic = v
	id = 0
	goto aE
cv:
	m5 = m.Env.PyObject_GetAttr(m, d3, gj)
	a = m.M
	a8 = m5
	goto cw
cx:
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m7 = m.G27
	if m6 == m7 {
		goto cy
	}
	a9 = 0
	gq = b + 68
	bV = v
	gr = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	gs = Fn4931(m, bV, gq, gr)
	a = m.M
	if a9 == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	gv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gv {
		goto aH
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gw
	if gw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gx {
		goto aI
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gy
	if gy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if gs != 0 {
		h = gs
		goto ay
	}
	t = 573
	u = c
	goto a
cy:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gl {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gl + 1
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gm {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = gm + 1
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto aJ
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	a9 = d5
	gq = b + 64
	bV = d4
	gr = 2
	goto cz
aK:
	if gD != 0 {
		goto I
	}
	d = h
	goto J
q:
	C = m.Env.PyObject_RichCompare(m, h, bW, int32(2))
	a = m.M
	if C != 0 {
		goto cC
	}
	gC = 0
cD:
	d8 = 0
	an = 575
	ao = gC
	ap = d8
	aq = h
	ar = d8
	as = d8
	goto c
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nb = m.G25
	if d6 == nb {
		goto q
	}
	nc = m.G24
	if d6 != nc {
		goto cE
	}
	if h == bW {
		goto I
	}
	goto q
cE:
	nd = m.G26
	if d6 != nd {
		goto q
	}
	if h == bW {
		goto I
	}
	ne = m.Env.PyUnicode_Equal(m, h, bW)
	a = m.M
	gD = base.B2i32(ne != 0)
	goto aK
cC:
	nf = m.G22
	if C == nf {
		goto aL
	}
	ng = m.G21
	if C == ng {
		goto aL
	}
	nh = m.G5
	if C != nh {
		goto cF
	}
aL:
	ni = m.G22
	d7 = base.B2i32(C == ni)
cG:
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	gB = 0
	if gB <= d7 {
		gD = d7
		goto aK
	}
	gC = gB
	goto cD
cF:
	nj = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	d7 = nj
	goto cG
ce:
	np = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[66])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gI == 0 {
		goto cH
	}
	nr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, d9, gH)
	a = m.M
	ad = nr
cI:
	ea = 578
	if ad != 0 {
		goto cJ
	}
	gJ = 0
	N = ea
	O = gJ
	P = gJ
	Q = ac
	goto b
cH:
	ns = m.Env.PyObject_GetAttr(m, d9, gH)
	a = m.M
	ad = ns
	goto cI
cJ:
	gK = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[67])))
	nv = m.Env.PyDict_SetItem(m, ac, nu, ad)
	a = m.M
	if !(gK <= nv) {
		bX = 0
		cr = ea
		cs = b
		ct = gK
		cu = ad
		cv = bX
		cw = bX
		cx = bX
		cy = c
		cz = d
		cA = bX
		cB = bX
		cC = ac
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gN = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[68])))
	ny = m.Env.PyDict_SetItem(m, ac, nx, d)
	a = m.M
	if !(gN <= ny) {
		N = ea
		O = gN
		P = 0
		Q = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		bu = 579
		bv = 0
		goto d
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gO
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gP = m.Env.PyDict_Size(m, l)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gQ + 1
cK:
	nz = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP != nz {
		gZ = 0
		g0 = gO
		goto cL
	}
	bb = b + 68
	gR = b + 64 | 4
	gS = 0
	D = gS
	E = gS
cM:
	nA = m.Env.PyDict_Next(m, l, b+88, b+64, b+92)
	a = m.M
	if nA == 0 {
		goto cN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gT {
		bY = eb
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gT + 1
	nB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = nB
cO:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gU {
		bc = ec
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gU + 1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = nC
cP:
	if E == 0 {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		goto M
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gY
	if gY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	nD = m.G5
	if bc == nD {
		goto cQ
	}
	nE = m.Env.PyDict_SetItem(m, ba, bY, bc)
	a = m.M
	if nE != 0 {
		bZ = bY
		b0 = bc
		goto cR
	}
cQ:
	nF = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP == nF {
		D = bc
		E = bY
		goto cM
	}
	gZ = bY
	g0 = bc
cL:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+48271)
	a = m.M
	bZ = gZ
	b0 = g0
cR:
	if bZ == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
N:
	if b0 != 0 {
		goto cS
	}
	goto ab
cT:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		goto aO
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	if hd == 0 {
		goto cU
	}
	nN = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[69])))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		hk = ef
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[69])))
	hk = nP
cV:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hl {
		goto aP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = hm
	if hm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aP:
	hn = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[53])))
	eh = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[61])))
	nR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, eh, nR)
	a = m.M
	if b1 == 0 {
		goto cW
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		F = b1
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ho + 1
	F = b1
aQ:
	nV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[70])))
	nW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if hs == 0 {
		goto cX
	}
	nX = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, F, hr)
	a = m.M
	G = nX
cY:
	if G != 0 {
		goto cZ
	}
	le = 584
	lf = F
	lg = 0
	goto ac
cS:
	he = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hf
	i = 0
	hg = 579
	if hf == i {
		ln = hg
		lo = b0
		lp = l
		lq = i
		lr = d
		ls = ba
		lt = i
		lu = i
		lv = i
		lw = i
		lx = i
		goto bG
	}
	aE = hg
	aF = i
	aG = l
	aH = i
	aI = i
	aJ = i
	aK = d
	aL = i
	aM = i
	aN = ba
	goto f
cN:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto aR
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	if E == 0 {
		goto O
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g5 {
		goto O
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g6
	if g6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if D == 0 {
		goto P
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g7 {
		goto P
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g8
	if g8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	g9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aS:
	nJ = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < hb {
		goto c0
	}
	nK = m.G5
	*(*int32)(unsafe.Add(a, uint32(nK))) = hb + 1
c0:
	nL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nL
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hc {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hc + 1
c1:
	ee = 0
	nM = m.G24
	hd = m.Env.PyObject_IsSubclass(m, ae, nM)
	a = m.M
	if hd != -1 {
		goto cT
	}
	N = 582
	O = ee
	P = 0
	Q = ae
	goto b
cU:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hG {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hG + 1
c2:
	n3 = m.G26
	hH = m.Env.PyObject_IsSubclass(m, af, n3)
	a = m.M
	if hH != -1 {
		goto c3
	}
	N = 585
	O = ee
	P = 0
	Q = af
	goto b
cW:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto c4
	}
	nS = m.G13
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, hp, nT)
	a = m.M
	if nU == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	hq = Fn4947(m, eh)
	a = m.M
	if hq == 0 {
		goto E
	}
	F = hq
	goto aQ
cX:
	nY = m.Env.PyObject_GetAttr(m, F, hr)
	a = m.M
	G = nY
	goto cY
cZ:
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		goto aT
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hu
	if hu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n0 = m.G27
	if nZ == n0 {
		goto c5
	}
	b2 = G
	bd = 0
	hz = -2147483647
	hA = bb
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n2
	hB = Fn4931(m, b2, hA, hz)
	a = m.M
	if bd == 0 {
		goto Q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto Q
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	hE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hE {
		goto aU
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hF
	if hF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	if hB == 0 {
		goto E
	}
	e = hB
	goto r
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hv {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hv + 1
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hw + 1
c8:
	hx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hx {
		goto aV
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hy
	if hy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	b2 = ei
	bd = ej
	hz = 2
	hA = b + 64
	goto c6
c3:
	hI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hI {
		goto aW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hJ
	if hJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	if hH == 0 {
		goto c9
	}
	n4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[71])))
	hK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hK {
		hL = ek
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = hK + 1
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[71])))
	hL = n6
da:
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hM {
		goto aX
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hN
	if hN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aX:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[61])))
	R = Fn4925(m, n8)
	a = m.M
	if R == 0 {
		goto ad
	}
	n9 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[70])))
	oa = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hP == 0 {
		goto db
	}
	ob = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, R, hO)
	a = m.M
	H = ob
dc:
	if H != 0 {
		goto dd
	}
	be = 0
	bH = 588
	bI = b
	bJ = be
	bK = R
	bL = be
	bM = be
	bN = be
	bO = c
	bP = d
	bQ = be
	bR = be
	goto w
c9:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h1 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1 + 1
de:
	oh = m.G25
	h2 = m.Env.PyObject_IsSubclass(m, ag, oh)
	a = m.M
	if h2 != -1 {
		goto df
	}
	N = 589
	O = ee
	P = 0
	Q = ag
	goto b
db:
	oc = m.Env.PyObject_GetAttr(m, R, hO)
	a = m.M
	H = oc
	goto dc
dd:
	hQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hQ {
		goto aY
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hR
	if hR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	od = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oe = m.G27
	if od == oe {
		goto dg
	}
	eo = 0
	b3 = H
	hW = -2147483647
	hX = bb
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eo
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	hY = Fn4931(m, b3, hX, hW)
	a = m.M
	Fn4894(m, eo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hZ {
		goto aZ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h0
	if h0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aZ:
	if hY == 0 {
		goto ad
	}
	e = hY
	goto r
dg:
	em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	en = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hS {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hS + 1
di:
	hT = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hT + 1
dj:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hU {
		goto a0
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hV
	if hV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	eo = en
	b3 = em
	hW = 2
	hX = b + 64
	goto dh
df:
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h3 {
		goto a1
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h4
	if h4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	if h2 == 0 {
		goto cj
	}
	oi = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[63])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < h5 {
		h6 = ep
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = h5 + 1
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[63])))
	h6 = ok
dk:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < h7 {
		goto a2
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h8
	if h8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[61])))
	S = Fn4925(m, om)
	a = m.M
	if S == 0 {
		goto ae
	}
	on = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[70])))
	oo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if ia == 0 {
		goto dl
	}
	op = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, S, h9)
	a = m.M
	I = op
dm:
	if I != 0 {
		goto cn
	}
	ib = 591
	ic = S
	id = d
	goto aE
dl:
	oq = m.Env.PyObject_GetAttr(m, S, h9)
	a = m.M
	I = oq
	goto dm
co:
	er = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ih {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ih + 1
dn:
	ii = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ii {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ii + 1
do:
	ij = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ij {
		goto a3
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ik
	if ik != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	et = es
	b4 = er
	il = 2
	im = b + 64
	goto cp
ck:
	oA = m.Env.PyObject_GetAttr(m, T, iq)
	a = m.M
	w = oA
	goto cl
cm:
	is = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < is {
		goto a4
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = it
	if it != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	eu = 0
	b5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[72])))
	oC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[73])))
	oD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[53])))
	oE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	b6 = Fn4932(m, b5+808152, eu, oB, eu, oC, oD, oE)
	a = m.M
	if b6 == 0 {
		k2 = 594
		k3 = w
		k4 = eu
		k5 = d
		goto ag
	}
	oF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oG = m.G27
	if oF == oG {
		goto dp
	}
	ex = 0
	iy = -2147483647
	b7 = w
	iz = bb
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	iA = Fn4931(m, b7, iz, iy)
	a = m.M
	Fn4894(m, ex)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iB {
		goto a5
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iC
	if iC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a5:
	iD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iD {
		goto a6
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iE
	if iE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a6:
	if iA == 0 {
		goto ah
	}
	e = iA
	goto r
dp:
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iu {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iu + 1
dr:
	iv = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < iv {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = iv + 1
ds:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto a7
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ix
	if ix != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	ex = ew
	iy = 2
	b7 = ev
	iz = b + 64
	goto dq
ci:
	iF = 0
	de = 598
	iG = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[75])))
	oK = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[76])))
	oL = m.Env.PyDict_SetItem(m, f, oJ, oK)
	a = m.M
	if oL < iF {
		N = de
		O = iF
		P = e
		Q = f
		goto b
	}
	iH = 0
	iI = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[77])))
	oN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[78])))
	oO = m.Env.PyDict_SetItem(m, f, oM, oN)
	a = m.M
	if oO < iH {
		N = de
		O = iH
		P = e
		Q = f
		goto b
	}
	iJ = 0
	iK = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[79])))
	oQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[80])))
	oR = m.Env.PyDict_SetItem(m, f, oP, oQ)
	a = m.M
	if oR < iJ {
		N = de
		O = iJ
		P = e
		Q = f
		goto b
	}
	ey = 0
	b8 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[81])))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	oU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[53])))
	oV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[82])))
	g = Fn4932(m, b8+808168, ey, oS, c, oT, oU, oV)
	a = m.M
	if g == ey {
		N = de
		O = ey
		P = e
		Q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	if b9 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[61])))
	U = Fn4925(m, oX)
	a = m.M
	if U == 0 {
		iL = 0
		an = 604
		ao = iL
		ap = e
		aq = d
		ar = g
		as = iL
		goto c
	}
	oY = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[83])))
	oZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if iN == 0 {
		goto dt
	}
	o0 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, U, iM)
	a = m.M
	n = o0
du:
	if n != 0 {
		goto dv
	}
	iO = 0
	iR = 604
	iS = U
	iT = iO
	iU = iO
dw:
	dg = 0
	at = iR
	au = iS
	av = dg
	aw = iT
	ax = dg
	ay = e
	az = iU
	aA = d
	aB = g
	aC = dg
	aD = dg
	goto l
dt:
	o1 = m.Env.PyObject_GetAttr(m, U, iM)
	a = m.M
	n = o1
	goto du
dx:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iV {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iV + 1
dy:
	o2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(o2))) = g
	iW = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[84])))
	o5 = m.Env.PyDict_SetItem(m, J, o4, ah)
	a = m.M
	if iW <= o5 {
		goto dz
	}
	iX = 0
	eW = ah
	eX = 609
	eY = J
	eZ = iW
	e0 = n
	e1 = iX
	e2 = e
	e3 = d
	e4 = g
	e5 = iX
	goto G
dv:
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iP {
		goto a8
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	if iQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		df = 0
		bH = 609
		bI = b
		bJ = df
		bK = n
		bL = df
		bM = e
		bN = df
		bO = c
		bP = d
		bQ = g
		bR = df
		goto w
	}
	ah = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ah != 0 {
		goto dx
	}
	iR = 609
	iS = J
	iT = n
	iU = 0
	goto dw
dz:
	iY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iY {
		goto a9
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iZ
	if iZ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	o6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o7 = m.G27
	if o6 == o7 {
		goto dA
	}
	i4 = -2147483646
	bf = n
	dh = 0
	i5 = gR
dB:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	pa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o8
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pb
	pc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[85])))
	if ai == 0 {
		jd = J
		je = bf
		jf = dh
		goto dC
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i6 + 1
dD:
	j = m.Env.PyObject_Vectorcall(m, bf, i5, i4, ai)
	a = m.M
	Fn4894(m, dh)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i7 {
		goto ba
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i8
	if i8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ba:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto bb
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	jb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jb {
		goto bc
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jc
	if jc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bc:
	if j != 0 {
		goto dE
	}
	eB = 0
	jd = eB
	je = eB
	jf = eB
dC:
	di = 0
	bj = 604
	bk = jd
	bl = di
	bm = je
	bn = di
	bo = e
	bp = di
	bq = d
	br = g
	bs = di
	bt = jf
	goto g
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i0 + 1
dF:
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i1 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i1 + 1
dG:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		goto bd
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bd:
	i4 = 3
	bf = ez
	dh = eA
	i5 = b + 64
	goto dB
dE:
	pd = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[86])))
	pe = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jh == 0 {
		goto dH
	}
	pf = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, dU, jg)
	a = m.M
	K = pf
dI:
	if K != 0 {
		goto dJ
	}
	an = 612
	ao = 0
	ap = e
	aq = d
	ar = g
	as = j
	goto c
dH:
	pg = m.Env.PyObject_GetAttr(m, dU, jg)
	a = m.M
	K = pg
	goto dI
dJ:
	ph = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[87])))
	pi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if jj == 0 {
		goto dK
	}
	pj = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, K, ji)
	a = m.M
	q = pj
dL:
	if q != 0 {
		goto dM
	}
	k7 = 612
	k8 = K
	k9 = e
	la = d
	lb = g
	lc = j
	goto af
dK:
	pk = m.Env.PyObject_GetAttr(m, K, ji)
	a = m.M
	q = pk
	goto dL
dM:
	jk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jk {
		goto be
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jl
	if jl != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	pl = m.G22
	if q == pl {
		goto bf
	}
	pm = m.G21
	if q == pm {
		goto bf
	}
	pn = m.G5
	if q != pn {
		goto dN
	}
bf:
	po = m.G22
	ke = base.B2i32(q == po)
	goto az
dN:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jm <= jn {
		ke = jn
		goto az
	}
	jo = 612
	jp = jm
	jq = q
	jr = e
	js = d
	jt = g
	ju = j
	goto aB
ch:
	jw = 0
	jx = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[77])))
	pq = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[78])))
	pr = m.Env.PyDict_SetItem(m, f, pp, pq)
	a = m.M
	if pr < jw {
		j8 = jw
		goto bg
	}
	jy = 0
	jz = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[79])))
	pt = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[80])))
	pu = m.Env.PyDict_SetItem(m, f, ps, pt)
	a = m.M
	if pu < jy {
		j8 = jy
		goto bg
	}
	jA = 0
	ca = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[88])))
	pw = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[73])))
	px = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[53])))
	py = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[89])))
	r = Fn4932(m, ca+808184, jA, pv, c, pw, px, py)
	a = m.M
	if r != 0 {
		goto dO
	}
	jB = 0
	ka = jB
	kb = jB
	kc = jA
dP:
	kd = 0
	bH = 621
	bI = b
	bJ = kd
	bK = f
	bL = ka
	bM = e
	bN = kb
	bO = c
	bP = d
	bQ = kd
	bR = kc
	goto w
bg:
	j9 = 0
	ka = j9
	kb = j8
	kc = j9
	goto dP
dO:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = f
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
	if cb == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[61])))
	V = Fn4925(m, pA)
	a = m.M
	if V == 0 {
		jC = 0
		an = 633
		ao = r
		ap = e
		aq = d
		ar = jC
		as = jC
		goto c
	}
	pB = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[90])))
	pC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if jE == 0 {
		goto dQ
	}
	pD = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, V, jD)
	a = m.M
	s = pD
dR:
	if s != 0 {
		goto dS
	}
	jF = 0
	dy = 633
	dz = b
	dA = r
	dB = e
	dC = V
	dD = c
	dE = d
	dF = jF
	dG = jF
	goto bI
dQ:
	pE = m.Env.PyObject_GetAttr(m, V, jD)
	a = m.M
	s = pE
	goto dR
dS:
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jG {
		goto bh
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jH
	if jH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	jI = 635
	jJ = 0
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		dj = 0
		eW = s
		eX = jI
		eY = jJ
		eZ = dj
		e0 = dj
		e1 = r
		e2 = e
		e3 = d
		e4 = dj
		e5 = dj
		goto G
	}
	aj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto dT
	}
	jM = jJ
	jN = 0
dU:
	eC = 0
	ce = s
	cf = jI
	cg = jM
	ch = jN
	ci = eC
	cj = r
	ck = e
	cl = W
	cm = d
	cn = eC
	co = eC
	goto F
dV:
	jO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jO {
		goto bi
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jP
	if jP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	pJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pK = m.G27
	if pJ == pK {
		goto dW
	}
	bg = s
	jU = -2147483647
	dk = 0
	jV = bb
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	pL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pL
	pM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[91])))
	if ak == 0 {
		j4 = bg
		j5 = dk
		j6 = W
		goto dY
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = jW + 1
dZ:
	jX = m.Env.PyObject_Vectorcall(m, bg, jV, jU, ak)
	a = m.M
	Fn4894(m, dk)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jY {
		goto bj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jZ
	if jZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j0 {
		goto bk
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j1
	if j1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	j2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j2 {
		goto bl
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j3
	if j3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bl:
	if jX != 0 {
		goto d0
	}
	eF = 0
	j4 = eF
	j5 = eF
	j6 = eF
dY:
	dl = 0
	eN = j4
	eO = 633
	eP = dl
	eQ = dl
	eR = j5
	eS = r
	eT = j6
	eU = dl
	eV = dl
	goto ak
dT:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jK + 1
d1:
	pF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(pF))) = r
	jL = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[84])))
	pI = m.Env.PyDict_SetItem(m, W, pH, aj)
	a = m.M
	if jL <= pI {
		goto dV
	}
	jM = jL
	jN = aj
	goto dU
dW:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = jQ + 1
d2:
	jR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jR {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jR + 1
d3:
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto bm
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bm:
	bg = eD
	jU = 2
	dk = eE
	jV = b + 64
	goto dX
d0:
	j7 = 0
	aO = jX
	aP = b
	aQ = r
	aR = e
	aS = c
	aT = d
	aU = j7
	aV = j7
	goto n
cf:
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[61])))
	X = Fn4925(m, pO)
	a = m.M
	if X == 0 {
		an = 613
		ao = 0
		ap = e
		aq = d
		ar = g
		as = j
		goto c
	}
	pP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[92])))
	pQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if ki == 0 {
		goto d4
	}
	pR = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, X, kh)
	a = m.M
	x = pR
d5:
	if x != 0 {
		goto bS
	}
	kj = 0
	kk = X
	kl = 613
	km = kj
	kn = kj
	ko = e
	kp = d
	kq = g
	kr = j
	goto aq
d4:
	pS = m.Env.PyObject_GetAttr(m, X, kh)
	a = m.M
	x = pS
	goto d5
bT:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kv {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kv + 1
d6:
	kw = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kw {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kw + 1
d7:
	kx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kx {
		goto bn
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ky
	if ky != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	kz = 2
	cc = eG
	eI = eH
	kA = b + 64
	goto bU
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kD {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = kD + 1
d8:
	kE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kE {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kE + 1
d9:
	kF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kF {
		goto bo
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kG
	if kG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bo:
	kH = 3
	bi = eJ
	dm = eK
	kI = b + 64
	goto bW
bZ:
	kT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kT {
		L = dn
		goto p
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kU
	if kU != 0 {
		L = dn
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	L = dn
	goto p
bR:
	*(*int32)(unsafe.Add(a, uint32(L))) = kW + 1
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cq, b, cr, ai, aj, aC, cs, ct, o, N, cu, cv, cw, O, aD int32
	var i, z, cx, cy, A, cz, ak, p, cA, aE, al, P, cB, cC, cD, aF int32
	var aG, aH, am, aI, cE, an, f, g, aJ, aK, cF, ao, cG, B, aL, aM int32
	var cH, cI, cJ, ap, j, cK, cL, Q, R, aN, aO, aP, aQ, C, v, aR int32
	var aS, w, aT, aU, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, T, a4 int32
	var a5, a6, U, a7, a8, aq, a9, cM, V, q, k, cN, ba, cO, cP, cQ int32
	var cR, cS, ar, bb, bc, as, cT, bd, at, be, cU, cV, au, bf, c, bg int32
	var bh, cW, av, cX, D, bi, bj, cY, cZ, c0, bk, d, bl, l, c1, c2 int32
	var bm, bn, r, c3, c4, c5, bo, bp, c6, c7, aw, ax, bq, br, bs, bt int32
	var E, x, bu, bv, bw, c8, c9, F, bx, by, bz, bA, bB, bC, G, bD int32
	var bE, bF, W, bG, s, t, u, H, X, bH, bI, bJ, bK, bL, bM, bN int32
	var h, ay, da, bO, bP, az, bQ, I, bR, aA, bS, J, bT, K, bU, bV int32
	var bW, Y, bX, bY, bZ, b0, b1, b2, y, Z, aa, db, dc, ab, b3, b4 int32
	var b5, b6, ac, b7, b8, n, b9, ad, ca, cb, cc, cd, ce, cf, ae, cg int32
	var ch, af, ci, cj, ag, ck, cl, cm, e, ah, cn, co, cp, L int32
	var dd int64
	_, _, _ = cw, cD, dc
	aB = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == aB {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 54568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 122704
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, P+122245, b)
	a = m.M
c:
	cp = m.G1
	Fn6726(m, cp+54537, 70, cp+1482)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		L = e
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		L = e
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		L = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = e
	goto e
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = an
	if ad == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cm = m.G1
	Fn6726(m, cm+54537, n, cm+1482)
	a = m.M
	e = 0
	goto b
f:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if s == X {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	if h == ay {
		goto W
	}
	da = m.G5
	if h != da {
		goto X
	}
W:
	if h == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bS = 0
	J = bS
	bT = ay
	K = bS
Y:
	Fn6824(m, H, b+96, b+92, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	if Y == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if db == y {
		goto I
	}
	dc = m.Env.PyException_SetTraceback(m, aa, y)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aa
	if ab == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ac = 75
	if y == 0 {
		n = ac
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		n = ac
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		n = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = ac
	goto a
g:
	bG = 0
	s = bG
	t = bG
	u = W
	goto f
x:
	W = 0
	goto g
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
	e = i
	goto b
J:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
	ao = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ao, cG)
	a = m.M
	if B == aJ {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	j = B
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G27
	if cK == cL {
		goto ad
	}
	C = j
	v = 0
	aR = b + 68
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = Fn6723(m, C, aR, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if v == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if w == 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+92))
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	if S == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		e = w
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		e = w
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto b
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ai:
	cE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	an = p
	f = am
	g = cE
	goto J
aj:
	if o == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
B:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&16 == z {
		goto Z
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = cz
ak:
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	if p == 0 {
		goto al
	}
	cA = m.G5
	if p != cA {
		goto ag
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aE != 0 {
		ak = aE
		goto ak
	}
	al = 0
	an = al
	f = al
	g = al
	goto J
F:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	i = O
	goto B
G:
	cs = m.G1
	ct = Fn6817(m, l3, l1+l2<<2, b+64, b+60, l2, ai, cs+54568)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ct < 0 {
		goto aj
	}
	if l2 != 0 {
		i = o
		goto B
	}
	if o != 0 {
		i = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 54568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122704
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+122245, b+32)
	a = m.M
	goto c
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto G
d:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == a6 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cM = m.G3
	V = 73
	if a9 == aq {
		n = V
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if q == k {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if ba&67108864 == 0 {
		goto ao
	}
	cO = Fn6823(m, q, k)
	a = m.M
	au = cO
L:
	if au == 0 {
		n = V
		goto a
	}
D:
	bf = m.G1
	Fn6726(m, bf+54537, 73, bf+1482)
	a = m.M
	Fn6824(m, A, b+108, b+100, b+104)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ap:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[96])))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cW, av, cX)
	a = m.M
	if D == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		d = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bi + 1
	d = D
M:
	bl = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ar
	}
	s = d
	t = 0
	u = bl
	goto f
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto as
	}
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aM, cI)
	a = m.M
	if cJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	ap = Fn6733(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap == 0 {
		goto d
	}
	j = ap
	goto ac
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto N
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	C = R
	v = Q
	aR = b + 64
	aS = 2
	goto ae
af:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < ba {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ar == 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bb < 1 {
		n = V
		goto a
	}
	bc = bb
	as = ar + 16
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if cT == k {
		goto D
	}
	bd = bc + -1
	if bd == 0 {
		n = V
		goto a
	}
	bc = bd
	as = as + 4
	goto aw
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	au = cV
	goto L
av:
	at = q
ax:
	if at == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if be != k {
		at = be
		goto ax
	}
	goto D
ay:
	cU = m.G15
	au = base.B2i32(k == cU)
	goto L
aq:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	cY = m.G13
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn6733(m, av)
	a = m.M
	if bk == 0 {
		goto x
	}
	d = bk
	goto M
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G26
	if c1 != c2 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		r = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	r = c
O:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[97])))
	c5 = m.Env.PyDict_SetItem(m, l, c4, r)
	a = m.M
	if 0 <= c5 {
		goto aB
	}
	s = d
	t = l
	u = r
	goto f
aA:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	if bn == 0 {
		s = d
		t = l
		u = bl
		goto f
	}
	r = bn
	goto O
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G27
	if c6 == c7 {
		goto aC
	}
	E = d
	x = 0
	bu = b + 64 | 4
	bv = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bw = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	F = Fn6723(m, E, bu, bv)
	a = m.M
	if x == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F == 0 {
		goto x
	}
	G = 0
	Fn6759(m, F, G, G, c)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		W = G
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		W = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	W = G
	goto g
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aE:
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	E = aw
	x = ax
	bu = b + 64
	bv = 4
	goto aD
X:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aG:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto aH
	}
	aA = 0
T:
	J = aA
	bT = h
	K = az
	goto Y
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		aA = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	aA = I
	goto T
}
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d8, kd, b, ke, cp, cq, d9, kf, kg, aa, bH, kh, ki, kj, bI, ea int32
	var f, au, eb, ec, kk, cr, kl, aQ, ed, km, bJ, kn, ko, kp, ee, ef int32
	var eg, eh, kq, kr, ks, cs, kt, ct, aR, ei, ku, kv, ej, ek, kw, cu int32
	var kx, aS, el, em, ky, kz, kA, en, cv, T, kB, kC, bK, bL, eo, ep int32
	var eq, er, aT, av, es, et, eu, bM, ev, ew, ex, ey, ez, eA, eB, eC int32
	var k, eD, kD, cw, kE, aU, eE, eF, kF, kG, kH, eG, cx, r, kI, cy int32
	var eH, kJ, aV, cz, eI, cA, eJ, eK, eL, eM, aW, eN, cB, cC, cD, kK int32
	var kL, cE, eO, kM, kN, kO, kP, cF, eP, bN, kQ, kR, aX, eQ, bO, aY int32
	var eR, eS, eT, eU, aw, kS, kT, U, aZ, ab, kU, kV, o, cG, kW, eV int32
	var eW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bP, k8, cH, bQ int32
	var eX, v, eY, k9, la, lb, eZ, ax, ay, e0, e1, e2, lc, ld, le, e3 int32
	var e4, lf, lg, lh, az, a0, e5, e6, cI, cJ, e7, e8, a1, ac, bR, bS int32
	var e9, li, lj, aA, fa, fb, fc, fd, fe, ff, bT, fg, fh, fi, fj, lk int32
	var ll, fk, fl, lm, ln, fm, fn, fo, lo, cK, lp, a2, fp, fq, lq, lr int32
	var ls, fr, cL, fs, ft, lt, cM, lu, a3, fu, fv, lv, lw, lx, fw, I int32
	var ly, fx, lz, fy, lA, lB, w, fz, fA, lC, lD, bU, bV, fB, fC, fD int32
	var fE, aB, fF, fG, a4, c, fH, fI, fJ, fK, fL, lE, fM, lF, lG, lH int32
	var lI, lJ, fN, fO, lK, fP, lL, fQ, fR, a5, lM, lN, d, fS, fT, fU int32
	var ad, lO, fV, lP, lQ, fW, fX, a6, fY, lR, cN, a7, fZ, lS, f0, cO int32
	var f1, f2, a8, lT, lU, lV, lW, lX, cP, lY, f3, f4, lZ, l4, l5, l6 int32
	var a9, f5, ba, f6, cQ, f7, f8, f9, ga, cR, cS, cT, cU, gb, gc, l7 int32
	var p, gd, ge, gf, l8, bW, cV, l9, cW, ma, mb, cX, gg, mc, md, me int32
	var gh, gi, gj, cY, cZ, gk, gl, gm, mf, mg, mh, mi, mj, mk, ml, s int32
	var aC, c0, gn, gp, gq, mm, mn, mo, mp, gr, gs, mq, gt, gu, gv, gw int32
	var c1, c2, mr, gx, ms, gy, mt, ae, af, g, q, gz, c3, mu, mv, gA int32
	var gB, gC, mw, V, ag, mx, c4, ah, my, gD, c5, gE, c6, gF, mz, aD int32
	var J, K, gG, mA, c7, mB, bb, gH, gI, mC, mD, mE, c8, ai, mF, gJ int32
	var mG, gK, mH, mI, x, gL, gM, mJ, mK, bX, c9, gN, gO, gP, gQ, bc int32
	var y, gR, gS, mL, mM, W, gT, gU, gV, gW, gX, gY, gZ, g0, g1, l int32
	var g2, g3, g4, g5, g6, g7, mN, g8, mO, g9, mP, ha, hb, bY, hc, hd int32
	var he, hf, hg, bZ, hh, hi, X, da, hj, aE, hk, aF, hl, L, e, hm int32
	var mQ, db, mR, bd, hn, ho, mS, mT, mU, hp, N, mV, hq, mW, hr, mX int32
	var mY, h, hs, ht, mZ, m0, m1, m2, hu, m3, hv, dc, hw, hx, dd, hy int32
	var m4, hz, de, hA, m5, be, hB, df, dg, hC, m6, hD, dh, aG, m7, m8 int32
	var m9, b0, di, hE, dj, hF, na, hG, dk, hH, nb, hI, bf, dl, nc, b1 int32
	var hJ, hK, nd, ne, b2, hL, hM, hN, hO, hP, hQ, b3, hR, z, hS, hT int32
	var nf, dm, ng, bg, hU, hV, nh, ni, nj, hW, n, bh, hX, A, hY, aH int32
	var nk, nl, nm, nn, no, b4, hZ, np, h0, h1, nq, nr, dn, ns, t, h2 int32
	var h3, h4, h5, nt, nu, nv, h6, nw, nx, ny, nz, nA, nB, nC, h7, h8 int32
	var h9, ia, nD, ib, nE, ic, nF, nG, B, bi, aI, id, ie, bj, ig, ih int32
	var ii, do, dp, dq, aj, ij, u, ik, il, nH, nI, im, in, io, nJ, b5 int32
	var dr, ip, Y, iq, nK, nL, nM, ir, is, nN, nO, ds, dt, it, iu, iv int32
	var iw, ix, du, bk, iy, iz, nP, nQ, bl, iA, iB, iC, iD, b6, bm, iE int32
	var iF, bn, bo, dv, O, P, Q, aJ, R, bp, b7, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, S, dw, nR, iP, iQ, dx, iR, bq, iS, dy, iT, br int32
	var bs, iU, iV, iW, iX, b8, iY, iZ, i0, i1, i2, i3, aK, b9, ca, nS int32
	var nT, cb, i4, i5, i6, i7, i8, i9, cc, cd, ce, ja, cf, jb, jc, jd int32
	var je, jf, jg, dz, dA, dB, dC, dD, dE, dF, dG, bt, Z, ak, jh, ji int32
	var nU, nV, nW, nX, nY, cg, ch, jj, jk, jl, jm, aL, bu, jn, jo, jp int32
	var nZ, n0, aM, jq, jr, js, jt, ju, jv, jw, ci, jx, jy, jz, cj, jA int32
	var jB, aN, bv, jC, jD, aO, al, dH, dI, dJ, dK, dL, dM, dN, dO, jE int32
	var jF, dP, dQ, dR, bw, dS, bx, dT, dU, dV, dW, dX, dY, dZ, jG, jH int32
	var jI, i, j, jJ, C, D, E, F, jK, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, am, an, ao, ap, aq, ar, as, at, G, H, ck, jL, jM, cl, jN int32
	var jO, cm, jP, jQ, jR, jS, jT, jU, jV, cn, by, bz, aP, bA, bB, bC int32
	var bD, bE, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var co, ka, kb, kc, bF, bG int32
	var n1 int64
	_, _, _, _, _, _, _ = kj, kp, lW, l5, mk, ne, nT
	d8 = 0
	kd = m.G0
	b = kd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	ke = m.G1
	n1 = *(*int64)(unsafe.Add(a, uint32(ke)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n1
	if l3 == d8 {
		goto ap
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cp < 0 {
		goto e
	}
	if cp == 0 {
		goto ap
	}
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto bM
	default:
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ + 51132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ + 122704
	kn = m.G10
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, bJ+122245, b+48)
	a = m.M
e:
	kc = m.G1
	Fn8389(m, kc+51114, 1358, kc+1881)
	a = m.M
	bF = 0
	bG = b
n:
	m.G0 = bG + 176
	return bF
ar:
	if bz == 0 {
		goto s
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jW {
		goto s
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jX
	if jX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	if bA == 0 {
		goto t
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jY {
		goto t
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jZ
	if jZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if bB == 0 {
		goto u
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j0 {
		goto u
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = j1
	if j1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
u:
	if bE == 0 {
		goto v
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < j2 {
		goto v
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = j3
	if j3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < j4 {
		goto w
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = j5
	if j5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	j8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j8 {
		goto as
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j9
	if j9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
as:
	co = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	if co == 0 {
		bF = by
		bG = aP
		goto n
	}
	ka = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ka {
		bF = by
		bG = aP
		goto n
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kb
	if kb != 0 {
		bF = by
		bG = aP
		goto n
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bF = by
	bG = aP
	goto n
d:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ck == 0 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jL {
		goto y
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jM
	if jM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cl == 0 {
		goto z
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jN {
		goto z
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jO
	if jO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cm == 0 {
		goto A
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jP {
		goto A
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jQ
	if jQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	jR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jR {
		goto B
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jS
	if jS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	jT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jT {
		goto C
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jU
	if jU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	jV = m.G1
	Fn8389(m, jV+51114, ar, jV+1881)
	a = m.M
	cn = am
	by = 0
	bz = an
	aP = b
	bA = ao
	bB = ap
	bC = aq
	bD = as
	bE = at
	goto ar
D:
	d7 = 0
	am = d0
	an = d1
	ao = d2
	ap = d3
	aq = d7
	ar = d4
	as = d5
	at = d6
	G = d7
	H = d7
	goto d
b:
	jK = 0
	d0 = f
	d1 = C
	d2 = D
	d3 = E
	d4 = F
	d5 = jK
	d6 = jK
	goto D
a:
	jJ = 0
	C = i
	D = jJ
	E = jJ
	F = j
	goto b
at:
	i = 0
	j = 1375
	goto a
f:
	eC = m.Env.PyObject_Size(m, f)
	a = m.M
	if eC == -1 {
		goto au
	}
	k = m.Env.PyLong_FromSsize_t(m, eC)
	a = m.M
	if k == 0 {
		goto au
	}
	eD = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[101])))
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[102])))
	kE = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cw, kE)
	a = m.M
	if aU == 0 {
		goto bO
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eE {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	r = aU
bQ:
	kI = m.G5
	if k == kI {
		goto av
	}
	cy = 0
	if k == r {
		aY = cy
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kJ = m.G24
	if eH != kJ {
		goto bR
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aV != cz {
		goto bS
	}
	aW = int32(uint32(aV) >> 3)
bT:
	if aW == 0 {
		aY = cy
		goto o
	}
	if aW == 1 {
		goto bU
	}
	eN = aW<<2 + 8
	cB = aW
	cC = k + eN
	cD = r + eN
bV:
	kK = *(*int32)(unsafe.Add(a, uint32(cC)))
	kL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = kK - kL
	if uint32(cB) < 2 {
		aX = cE
		goto aw
	}
	eO = -4
	if cE == 0 {
		cB = cB + -1
		cC = cC + eO
		cD = cD + eO
		goto bV
	}
	aX = cE
aw:
	if aX == 0 {
		aY = cy
		goto o
	}
	if aV&2 != 0 {
		goto bW
	}
	eQ = aX
bX:
	bO = eQ
E:
	aY = base.B2i32(0 < bO)
o:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto ay
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	if aY == aw {
		goto bY
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[103])))
	U = Fn8378(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	aZ = 1379
	if U == 0 {
		i = aw
		j = aZ
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	if ab == 0 {
		goto az
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[102])))
	o = Fn8378(m, kV)
	a = m.M
	if o == 0 {
		goto az
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kW = m.G26
	if cG != kW {
		goto bZ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if eV <= 1073741823 {
		goto b0
	}
	v = o
F:
	eY = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	lb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ax = Fn8457(m, b+152, 3, lb+34, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
	a = m.M
	if ax != 0 {
		goto b1
	}
	ay = 0
	dH = aw
	dI = ay
	dJ = ay
	dK = ay
	dL = ay
	dM = ay
	dN = ay
	dO = v
aA:
	am = f
	an = dH
	ao = dI
	ap = dJ
	aq = dK
	ar = 1382
	as = dL
	at = dM
	G = dN
	H = dO
	goto d
G:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ej
	ek = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[101])))
	cu = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[106])))
	kx = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cu, kx)
	a = m.M
	if aS == ej {
		goto b2
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = el + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	T = aS
b4:
	kB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kC = m.G27
	if kB == kC {
		goto b5
	}
	aT = T
	av = 0
	es = b + 116
	et = -2147483648
b6:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	bM = Fn8382(m, aT, es, et)
	a = m.M
	if av == eu {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bM != 0 {
		goto b7
	}
	i = ex
	j = 1376
	goto a
aC:
	if 1073741823 < ct {
		goto aD
	}
	ei = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ku = m.G5
	if aR == ku {
		goto G
	}
	goto f
b8:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto b9
	}
	kq = m.G13
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eh, kr)
	a = m.M
	if ks == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	cs = Fn8392(m, cr)
	a = m.M
	if cs == 0 {
		goto at
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = kt
	aR = cs
	goto aC
ca:
	eg = ed + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	ct = eg
	aR = aQ
	goto aC
cb:
	if aa == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ef
	if ef != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eb + 1
cc:
	ec = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[101])))
	cr = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[107])))
	kl = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kk, cr, kl)
	a = m.M
	if aQ == 0 {
		goto b8
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ed < 1073741824 {
		goto ca
	}
	km = m.G5
	if aQ == km {
		goto G
	}
	goto f
ap:
	if l2 != 1 {
		goto bN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ea {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ea + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	f = bI
	goto I
aq:
	kf = m.G1
	kg = Fn8446(m, l3, l1+l2<<2, b+112, b+108, l2, cp, kf+51132)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if kg < 0 {
		goto cb
	}
	if l2 != 0 {
		f = aa
		goto I
	}
	if aa != 0 {
		f = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 51132
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH + 122704
	kh = m.G10
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bH+122245, b+80)
	a = m.M
	goto e
bM:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d9 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d9 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	goto aq
aD:
	kv = m.G5
	if aR != kv {
		goto f
	}
	goto G
b2:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto aE
	}
	ky = m.G13
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, em, kz)
	a = m.M
	if kA != 0 {
		goto cf
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	i = en
	j = 1376
	goto a
aE:
	cv = Fn8392(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	if cv != 0 {
		T = cv
		goto b4
	}
	i = 0
	j = 1376
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b5:
	bK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eo + 1
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ep + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	aT = bL
	av = bK
	es = b + 112
	et = 1
	goto b6
b7:
	eA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eA {
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eB
	if eB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto f
au:
	i = 0
	j = 1378
	goto a
J:
	jG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jG {
		goto aG
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jH
	if jH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aG:
	jI = 0
	am = dS
	an = dT
	ao = dU
	ap = dV
	aq = jI
	ar = dW
	as = dX
	at = dY
	G = dZ
	H = jI
	goto d
K:
	bw = 0
	dS = f
	bx = dP
	dT = dQ
	dU = bw
	dV = bw
	dW = dR
	dX = bw
	dY = bw
	dZ = bw
	goto J
aH:
	dP = jE
	dQ = 0
	dR = jF
	goto K
bO:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aI
	}
	kF = m.G13
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eF, kG)
	a = m.M
	if kH != 0 {
		goto ci
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	dP = k
	dQ = eG
	dR = 1378
	goto K
aI:
	cx = Fn8392(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	if cx != 0 {
		r = cx
		goto bQ
	}
	jE = k
	jF = 1378
	goto aH
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
az:
	al = 0
	dH = aw
	dI = al
	dJ = al
	dK = al
	dL = al
	dM = al
	dN = al
	dO = al
	goto aA
aJ:
	aO = 0
	dH = jC
	dI = aO
	dJ = aO
	dK = aO
	dL = aO
	dM = aO
	dN = jD
	dO = aO
	goto aA
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	i = aN
	j = bv
	goto a
cj:
	cj = 0
	Fn8458(m, aM, cj)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jA {
		aN = cj
		bv = ci
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jB
	if jB != 0 {
		aN = cj
		bv = ci
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	i = cj
	j = ci
	goto a
aK:
	jz = 0
	C = jz
	D = jx
	E = jz
	F = jy
	goto b
aL:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto ck
	}
	i = 0
	j = 1393
	goto a
aM:
	i = 0
	j = 1396
	goto a
aN:
	bt = 0
	if dA == bt {
		am = dz
		an = dB
		ao = dC
		ap = dD
		aq = bt
		ar = dE
		as = dF
		at = dG
		G = bt
		H = bt
		goto d
	}
	dS = dz
	bx = dA
	dT = dB
	dU = dC
	dV = dD
	dW = dE
	dX = dF
	dY = dG
	dZ = bt
	goto J
bU:
	kQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = kQ - kR
	goto aw
aO:
	eP = 0
	if eP <= cF {
		aY = cF
		goto o
	}
	bN = 0
	dz = f
	dA = k
	dB = bN
	dC = bN
	dD = bN
	dE = 1378
	dF = eP
	dG = bN
	goto aN
av:
	kO = m.Env.PyObject_RichCompare(m, k, r, int32(4))
	a = m.M
	kP = Fn8461(m, kO)
	a = m.M
	cF = kP
	goto aO
bR:
	kM = m.G25
	if eH != kM {
		goto av
	}
	kN = Fn8571(m, k, r)
	a = m.M
	cF = kN
	goto aO
bS:
	eI = 3
	cA = aV & eI
	eJ = cz & eI
	if !(uint32(cA) <= uint32(eJ)) {
		bO = -1
		goto E
	}
	if !(uint32(eJ) <= uint32(cA)) {
		bO = 1
		goto E
	}
	eK = 3
	eL = int32(uint32(aV) >> (uint(eK) % 32))
	eM = (eL - int32(uint32(cz)>>(uint(eK)%32))) * (1 - cA)
	if eM != 0 {
		bO = eM
		goto E
	}
	aW = eL
	goto bT
bW:
	eQ = 0 - aX
	goto bX
bY:
	fi = 0
	fj = 1389
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[108])))
	fk = m.Env.PySequence_Contains(m, f, ll)
	a = m.M
	if fk < fi {
		i = fi
		j = fj
		goto a
	}
	if fk == 1 {
		goto cl
	}
	fl = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[109])))
	fm = m.Env.PySequence_Contains(m, f, ln)
	a = m.M
	if fm < fl {
		i = fl
		j = fj
		goto a
	}
	if fm != 1 {
		goto cm
	}
cl:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fn
	fo = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[101])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[103])))
	lp = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cK, lp)
	a = m.M
	if a2 == fn {
		goto cn
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	Z = a2
	goto aL
aP:
	if 1073741823 < cH {
		v = bQ
		goto F
	}
	eX = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eX
	if eX != 0 {
		v = bQ
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = bQ
	goto F
bZ:
	kX = m.G24
	if cG != kX {
		goto cp
	}
	kY = m.G24
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+44))
	k0 = m.T0[kZ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bP = k0
aQ:
	if bP == 0 {
		jC = aw
		jD = o
		goto aJ
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(o)))
	cH = k8
	bQ = bP
	goto aP
b0:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eW
	cH = eW
	bQ = o
	goto aP
cp:
	k1 = m.G25
	if cG == k1 {
		k2 = m.G25
		k3 = *(*int32)(unsafe.Add(a, uint32(k2)+44))
		k4 = m.T0[k3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bP = k4
		goto aQ
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[110])))
	k7 = m.Env.PyObject_Format(m, o, k6)
	a = m.M
	bP = k7
	goto aQ
b1:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aR
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	e2 = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[111])))
	le = m.Env.PyDict_SetItem(m, ab, ld, ax)
	a = m.M
	if le < e2 {
		jC = e2
		jD = ax
		goto aJ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aS:
	lf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lg = m.G27
	if lf == lg {
		goto cq
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a1 = 0
	ac = lh
	bR = b + 112 | 4
	bS = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	e9 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	aA = Fn8382(m, ac, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn8367(m, a1)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ff
	if aA == ff {
		i = fc
		j = aZ
		goto a
	}
	bT = 0
	Fn8458(m, aA, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fg {
		aN = bT
		bv = aZ
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh
	if fh != 0 {
		aN = bT
		bv = aZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aN = bT
	bv = aZ
	goto i
cq:
	az = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5 + 1
cr:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e6 + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = az
	cI = 4
	cJ = b + 112
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e7 {
		a1 = a0
		ac = az
		bR = cJ
		bS = cI
		goto L
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e8
	if e8 != 0 {
		a1 = a0
		ac = az
		bR = cJ
		bS = cI
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a1 = a0
	ac = az
	bR = cJ
	bS = cI
	goto L
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	ft = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[101])))
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[114])))
	lu = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lt, cM, lu)
	a = m.M
	if a3 == fs {
		goto ct
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		I = a3
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fu + 1
	I = a3
aV:
	ly = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[115])))
	lz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fy == 0 {
		goto cu
	}
	lA = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	w = lA
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	if w != 0 {
		goto cw
	}
	jE = I
	jF = 1396
	goto aH
cn:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aW
	}
	lq = m.G13
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, fq, lr)
	a = m.M
	if ls != 0 {
		goto cx
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	i = fr
	j = 1390
	goto a
aW:
	cL = Fn8392(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	if cL != 0 {
		Z = cL
		goto aL
	}
	i = 0
	j = 1390
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ct:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cy
	}
	lv = m.G13
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_GivenExceptionMatches(m, fv, lw)
	a = m.M
	if lx == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fw = Fn8392(m, cM)
	a = m.M
	if fw == 0 {
		goto aM
	}
	I = fw
	goto aV
cu:
	lB = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	w = lB
	goto cv
cw:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aX
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	lC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lD = m.G27
	if lC == lD {
		goto cz
	}
	aB = 0
	fF = b + 116
	fG = -2147483647
	a4 = w
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	c = Fn8382(m, a4, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if aB == 0 {
		goto M
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fH {
		goto M
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fI
	if fI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
M:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fK {
		goto aY
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fL
	if fL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto cB
	}
	jx = fJ
	jy = 1396
	goto aK
cz:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fB + 1
cC:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	fD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fD {
		goto aZ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fE
	if fE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	aB = bU
	fF = b + 112
	fG = 2
	a4 = bV
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lE = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fM {
		goto cE
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = fM + 1
cE:
	lG = m.G22
	if c == lG {
		goto a0
	}
	lH = m.G21
	if c == lH {
		goto a0
	}
	lI = m.G5
	if c != lI {
		goto cF
	}
a0:
	lJ = m.G22
	fP = base.B2i32(c == lJ)
cG:
	lL = m.G5
	if fP != 0 {
		goto cH
	}
	fQ = 0
	ae = fQ
	af = fQ
	g = lL
	q = f
cI:
	gz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gz {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gz + 1
cJ:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	gA = m.Env.PyObject_VectorcallMethod(m, mv, b+112, int32(-2147483647), c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		V = gA
		goto cK
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cL:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = mw
cK:
	if V != 0 {
		goto cM
	}
	d0 = q
	d1 = c
	d2 = g
	d3 = ae
	d4 = 1402
	d5 = c3
	d6 = af
	goto D
cF:
	fN = 0
	fO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	lK = m.G5
	if fN <= fO {
		fP = fO
		goto cG
	}
	C = c
	D = lK
	E = fN
	F = 1398
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fR {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fR + 1
cN:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, lN, b+112, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	ad = 1399
	lO = m.G5
	if d == fU {
		C = c
		D = lO
		E = a5
		F = ad
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lP = m.G29
	if fV == lP {
		goto cO
	}
	lQ = m.G28
	if fV != lQ {
		goto cP
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fW != 3 {
		a8 = fW
		goto a2
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fY {
		cN = fX
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fY + 1
	lR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = lR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fZ {
		f0 = cN
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fZ + 1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = lS
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7
	cO = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if f1 <= 1073741823 {
		f8 = f1
		f9 = a6
		ga = a7
		cR = cO
		goto a3
	}
	cS = a6
	cT = a7
	cU = cO
a4:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto a5
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gc
	if gc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	s = cS
	aC = cT
	c0 = cU
cS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gp {
		goto a6
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gq
	if gq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	mm = m.G22
	if s == mm {
		goto a7
	}
	mn = m.G21
	if s == mn {
		goto a7
	}
	mo = m.G5
	if s != mo {
		goto cT
	}
a7:
	mp = m.G22
	gt = base.B2i32(s == mp)
cU:
	if gt == 0 {
		goto cV
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	if gu < 1073741824 {
		gw = gu
		c1 = s
		goto a8
	}
	c2 = s
a9:
	mr = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < gx {
		goto ba
	}
	ms = m.G5
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = gy
	if gy != 0 {
		goto ba
	}
	mt = m.G5
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ae = s
	af = aC
	g = c2
	q = c0
	goto cI
cP:
	l7 = m.G5
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		C = c
		D = l7
		E = a5
		F = ad
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gd {
		goto bb
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	if ge != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gf
	l8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	cV = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	l9 = m.G1
	if cV != 0 {
		goto cW
	}
	cY = gf
	cZ = l9 + 27185
bc:
	gk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gk {
		goto bd
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	if gl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	gm = 0
	mf = m.G5
	mg = Fn8459(m)
	a = m.M
	if mg != 0 {
		C = c
		D = mf
		E = gm
		F = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cZ
	mh = m.G1
	mi = m.G17
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, mh+52540, b+32)
	a = m.M
	ml = m.G5
	C = c
	D = ml
	E = gm
	F = ad
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = f8 + 1
	cS = f9
	cT = ga
	cU = cR
	goto a4
cX:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	f5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f5 + 1
cY:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6 + 1
cZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= f7 {
		cS = a9
		cT = ba
		cU = cQ
		goto a4
	}
	f8 = f7
	f9 = a9
	ga = ba
	cR = cQ
	goto a3
a2:
	if a8 < 4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	lT = m.G1
	lU = m.G17
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_Format(m, lV, lT+122329, b)
	a = m.M
	lX = m.G5
	C = c
	D = lX
	E = a5
	F = ad
	goto b
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 == 3 {
		goto cX
	}
	a8 = f2
	goto a2
c0:
	cP = 0
	lY = m.G5
	if a8 < cP {
		C = c
		D = lY
		E = cP
		F = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	f3 = m.G1
	if a8 == 1 {
		goto c1
	}
	f4 = 27185
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f3 + f4
	lZ = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, f3+52540, b+16)
	a = m.M
	l6 = m.G5
	C = c
	D = l6
	E = cP
	F = ad
	goto b
c1:
	f4 = 122704
	goto c2
cW:
	cW = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	ma = m.G1
	if cW == 0 {
		cY = 1
		cZ = ma + 122704
		goto bc
	}
	mb = m.G1
	cX = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if cX == 0 {
		cY = 2
		cZ = mb + 27185
		goto bc
	}
	gg = 0
	mc = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	md = Fn8460(m, mc, 3)
	a = m.M
	me = m.G5
	if !(gg <= md) {
		gh = 0
		dS = f
		bx = cX
		dT = c
		dU = me
		dV = gg
		dW = 1399
		dX = gh
		dY = gh
		dZ = p
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto be
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	s = cV
	aC = cW
	c0 = cX
	goto cS
cT:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	mq = m.G5
	if gr <= gs {
		gt = gs
		goto cU
	}
	d0 = c0
	d1 = c
	d2 = mq
	d3 = s
	d4 = 1400
	d5 = gr
	d6 = aC
	goto D
a8:
	*(*int32)(unsafe.Add(a, uint32(c1))) = gw + 1
	c2 = c1
	goto a9
cV:
	gv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gv {
		c2 = aC
		goto a9
	}
	gw = gv
	c1 = aC
	goto a8
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	c4 = mx
c3:
	ah = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ah == 0 {
		goto c4
	}
	my = m.G5
	if ah != my {
		goto c5
	}
c4:
	gD = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if gD != 0 {
		c4 = gD
		goto c3
	}
	c5 = 0
	aD = c5
	J = c5
	K = c5
c6:
	gG = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[101])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[107])))
	mB = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mA, c7, mB)
	a = m.M
	if bb == 0 {
		goto c7
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gH + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	ai = bb
c9:
	mF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[118])))
	mG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gK == 0 {
		goto da
	}
	mH = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	x = mH
db:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	if x == 0 {
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	mJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mK = m.G27
	if mJ == mK {
		goto dc
	}
	bc = x
	y = 0
	gR = b + 116
	gS = -2147483647
dd:
	mL = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	mM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	if W == 0 {
		goto de
	}
	gT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gT {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gT + 1
df:
	gU = m.Env.PyObject_Vectorcall(m, bc, gR, gS, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gU
	if y == 0 {
		goto N
	}
	gV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gV {
		goto N
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gW
	if gW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	gX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gX {
		goto bg
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gY
	if gY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gZ {
		goto bh
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g0
	if g0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bh:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g1
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gU == g1 {
		goto dg
	}
	if J == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g4 {
		goto P
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g5
	if g5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if K == 0 {
		goto Q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g6 {
		goto Q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g7
	if g7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	mN = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[120])))
	mO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if g9 == 0 {
		goto dh
	}
	mP = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, l, g8)
	a = m.M
	t = mP
di:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	if t != 0 {
		goto dj
	}
	h2 = 0
	am = q
	an = c
	ao = g
	ap = ae
	aq = l
	ar = 1411
	as = V
	at = af
	G = h2
	H = h2
	goto d
c5:
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gE + 1
dk:
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gF {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gF + 1
dl:
	mz = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	aD = ah
	J = c6
	K = mz
	goto c6
p:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = aD
	if cf == 0 {
		goto R
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jb {
		goto R
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jc
	if jc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
R:
	if J == 0 {
		goto S
	}
	jd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jd {
		goto S
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = je
	if je != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if K == 0 {
		goto T
	}
	jf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jf {
		goto T
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jg
	if jg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	dz = q
	dA = cd
	dB = c
	dC = g
	dD = ae
	dE = ce
	dF = V
	dG = af
	goto aN
bi:
	cd = 0
	ce = 1406
	goto p
g:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	if R == b7 {
		goto U
	}
	iG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iG {
		goto U
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iH
	if iH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if O == 0 {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iI {
		goto V
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iJ
	if iJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	if P == 0 {
		goto W
	}
	iK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iK {
		goto W
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iL
	if iL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if Q == 0 {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iM {
		goto X
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iN
	if iN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	iO = *(*int32)(unsafe.Add(a, uint32(bp)+92))
	S = *(*int32)(unsafe.Add(a, uint32(iO)))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(iO))) = dw
	if S == dw {
		goto dm
	}
	nR = m.G5
	if S != nR {
		goto dn
	}
dm:
	if S == 0 {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iP {
		goto Y
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iQ
	if iQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	iT = 0
	br = iT
	bs = iT
	iU = dw
do:
	Fn8541(m, bp, b+148, b+144, b+140)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		goto bj
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bj:
	iX = *(*int32)(unsafe.Add(a, uint32(bp)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iU
	if b8 == 0 {
		goto Z
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iY {
		goto Z
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iZ
	if iZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Z:
	if bs == 0 {
		goto aa
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i0 {
		goto aa
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i1
	if i1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	if br == 0 {
		goto ab
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i2 {
		goto ab
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i3
	if i3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ca == 0 {
		goto bk
	}
	nS = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if nS == aK {
		goto bk
	}
	nT = m.Env.PyException_SetTraceback(m, ca, aK)
	a = m.M
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = ca
	if cb == 0 {
		goto ac
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i4 {
		goto ac
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i5
	if i5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ac:
	if b9 == 0 {
		goto ad
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < i6 {
		goto ad
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = i7
	if i7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i8 {
		goto ae
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i9
	if i9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	cd = cc
	ce = aJ
	goto p
j:
	dv = 0
	O = dv
	P = bn
	Q = dv
	aJ = bo
	R = dv
	goto g
bl:
	bn = 0
	bo = 1407
	goto j
af:
	ij = 0
	u = Fn8542(m, aj, ij, ij)
	a = m.M
	if u != 0 {
		goto dp
	}
	O = aj
	P = 0
	Q = n
	aJ = bh
	R = A
	goto g
dh:
	ns = m.Env.PyObject_GetAttr(m, l, g8)
	a = m.M
	t = ns
	goto di
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bZ == 0 {
		goto ag
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ag:
	X = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	if X != 0 {
		goto dq
	}
	hj = 0
	L = hj
	e = hj
ah:
	hm = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[101])))
	db = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[107])))
	mR = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, db, mR)
	a = m.M
	if bd == 0 {
		goto dr
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hn {
		N = bd
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn + 1
	N = bd
bm:
	mV = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[121])))
	mW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hr == 0 {
		goto ds
	}
	mX = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, N, hq)
	a = m.M
	h = mX
dt:
	if h != 0 {
		goto du
	}
	cd = N
	ce = 1406
	goto p
bn:
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
	goto c
dg:
	if l == 0 {
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < he {
		goto c
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hf
	if hf != 0 {
		goto c
	}
	hg = l
	goto bn
h:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bY == 0 {
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hc {
		goto c
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hd
	if hd == 0 {
		hg = bY
		goto bn
	}
	goto c
c7:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bo
	}
	mC = m.G13
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, gI, mD)
	a = m.M
	if mE != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto h
bo:
	c8 = Fn8392(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	if c8 == 0 {
		goto h
	}
	ai = c8
	goto c9
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
da:
	mI = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	x = mI
	goto db
dc:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gN + 1
dw:
	gO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gO {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gO + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto bp
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bc = bX
	y = c9
	gR = b + 112
	gS = 2
	goto dd
de:
	if y == 0 {
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ha {
		goto h
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hb
	if hb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
dq:
	aE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	hk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hk {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hk + 1
dy:
	aF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aF
	if aF == 0 {
		L = 0
		e = aE
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hl {
		L = aF
		e = aE
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hl + 1
	L = aF
	e = aE
	goto ah
dr:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto dz
	}
	mS = m.G13
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, ho, mT)
	a = m.M
	if mU == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	hp = Fn8392(m, db)
	a = m.M
	if hp == 0 {
		goto bi
	}
	N = hp
	goto bm
ds:
	mY = m.Env.PyObject_GetAttr(m, N, hq)
	a = m.M
	h = mY
	goto dt
du:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto bq
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bq:
	if e == h {
		b1 = 1
		goto q
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+84))
	if -1 < m0 {
		goto ai
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if m1&64 == 0 {
		goto ai
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if -1 < hu {
		goto br
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if m3&64 == 0 {
		goto br
	}
	hv = 1
	if e == h {
		be = hv
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dc == 0 {
		goto dA
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if hx < 1 {
		be = hw
		goto k
	}
	dd = dc + 16
	hy = hx
dB:
	m4 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if m4 == h {
		goto dC
	}
	hz = hy + -1
	if hz == 0 {
		be = hw
		goto k
	}
	dd = dd + 4
	hy = hz
	goto dB
q:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hJ {
		goto bs
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hK
	if hK != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bs:
	if X == 0 {
		goto bt
	}
	nd = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if nd == L {
		goto bt
	}
	ne = m.Env.PyException_SetTraceback(m, X, L)
	a = m.M
bt:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = X
	if b2 == 0 {
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aj:
	if e == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	if b1 != 0 {
		goto dD
	}
	cd = b3
	ce = 1405
	goto p
ai:
	nc = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	b1 = nc
	goto q
br:
	if hu&67108864 == 0 {
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= df {
		goto dE
	}
	dl = 0
bu:
	b1 = dl
	goto q
bv:
	b1 = hB
	goto q
k:
	hB = be
	goto bv
dA:
	de = e
dF:
	if de == 0 {
		goto dG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(de)+128))
	if hA != h {
		de = hA
		goto dF
	}
	be = hv
	goto k
dC:
	hB = 1
	goto bv
dG:
	m5 = m.G15
	be = base.B2i32(h == m5)
	goto k
dE:
	dg = h + 16
	hC = df
dH:
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if e == m6 {
		goto dI
	}
	hD = hC + -1
	if hD != 0 {
		dg = dg + 4
		hC = hD
		goto dH
	}
	dh = 0
dJ:
	aG = *(*int32)(unsafe.Add(a, uint32(h+16+dh<<2)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < m8 {
		goto l
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if m9&64 == 0 {
		goto l
	}
	b0 = 1
	if e == aG {
		bf = b0
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if di == 0 {
		goto dK
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if hE < 1 {
		goto l
	}
	dj = di + 16
	hF = hE
dL:
	na = *(*int32)(unsafe.Add(a, uint32(dj)))
	if na == aG {
		bf = b0
		goto m
	}
	hG = hF + -1
	if hG == 0 {
		goto l
	}
	dj = dj + 4
	hF = hG
	goto dL
dI:
	dl = 1
	goto bu
m:
	dl = bf
	goto bu
dM:
	bf = 0
	goto m
l:
	hI = dh + 1
	if hI != df {
		dh = hI
		goto dJ
	}
	goto dM
dK:
	dk = e
dN:
	if dk == 0 {
		goto dO
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dk)+128))
	if hH != aG {
		dk = hH
		goto dN
	}
	bf = b0
	goto m
dO:
	nb = m.G15
	if aG == nb {
		bf = b0
		goto m
	}
	goto l
dD:
	hR = m.G1
	Fn8389(m, hR+51114, 1405, hR+1881)
	a = m.M
	Fn8541(m, ag, b+164, b+172, b+168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hS + 1
dP:
	hT = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[101])))
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[103])))
	ng = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, nf, dm, ng)
	a = m.M
	if bg == 0 {
		goto dQ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hU {
		n = bg
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hU + 1
	n = bg
bw:
	bh = 1408
	hX = 0
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto dR
	}
	hY = 0
	O = hY
	P = hX
	Q = n
	aJ = bh
	R = hY
	goto g
dQ:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto dS
	}
	nh = m.G13
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_GivenExceptionMatches(m, hV, ni)
	a = m.M
	if nj == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	hW = Fn8392(m, dm)
	a = m.M
	if hW == 0 {
		goto bl
	}
	n = hW
	goto bw
dR:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nk = m.G61
	if aH == nk {
		goto r
	}
	nl = m.G62
	if aH == nl {
		goto r
	}
	nm = m.G19
	if aH == nm {
		goto r
	}
	nn = m.G56
	if aH == nn {
		goto r
	}
	no = m.G13
	if aH != no {
		goto dT
	}
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hZ {
		aj = b4
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hZ + 1
	aj = b4
	goto af
dT:
	np = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[122])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if h1 == 0 {
		goto dU
	}
	nq = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, z, h0)
	a = m.M
	dn = nq
dV:
	if dn != 0 {
		aj = dn
		goto af
	}
	O = 0
	P = hX
	Q = n
	aJ = bh
	R = A
	goto g
dU:
	nr = m.Env.PyObject_GetAttr(m, z, h0)
	a = m.M
	dn = nr
	goto dV
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto bx
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h4
	if h4 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bx:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h5
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[123])))
	if nu == h5 {
		goto by
	}
	nv = m.G5
	if t != nv {
		goto by
	}
	h6 = 0
	nw = m.G55
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	Fn8458(m, nx, h6)
	a = m.M
	ny = m.G5
	do = 1412
	dp = ny
	dq = h6
bz:
	am = q
	an = c
	ao = g
	ap = ae
	aq = l
	ar = do
	as = dp
	at = af
	G = dq
	H = 0
	goto d
by:
	nz = m.G22
	if g == nz {
		goto bA
	}
	nA = m.G21
	if g == nA {
		goto bA
	}
	nB = m.G5
	if g != nB {
		goto dW
	}
bA:
	nC = m.G22
	h9 = base.B2i32(g == nC)
dX:
	if h9 == 0 {
		goto dY
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ia + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	aI = g
d0:
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < id {
		goto bB
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ie
	if ie != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bB:
	bj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	if bj != 0 {
		goto d1
	}
	ig = 0
	am = q
	an = c
	ao = aI
	ap = ae
	aq = l
	ar = 1414
	as = t
	at = af
	G = ig
	H = ig
	goto d
dW:
	h7 = 0
	h8 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h7 <= h8 {
		h9 = h8
		goto dX
	}
	do = 1413
	dp = t
	dq = h7
	goto bz
dY:
	nD = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[124])))
	nE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ic == 0 {
		goto d2
	}
	nF = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l, ib)
	a = m.M
	B = nF
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B != 0 {
		goto d4
	}
	do = 1413
	dp = t
	dq = 0
	goto bz
d2:
	nG = m.Env.PyObject_GetAttr(m, l, ib)
	a = m.M
	B = nG
	goto d3
d4:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if bi < 1073741824 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aI = B
	goto d0
d5:
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	if bi == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto am
d1:
	ih = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ih {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ih + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = aI
	ii = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ii {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ii + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cn = q
	by = bj
	bz = c
	aP = b
	bA = aI
	bB = ae
	bC = l
	bD = t
	bE = af
	goto ar
dp:
	ik = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ik {
		goto bC
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = il
	if il != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	nH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nI = m.G26
	if nH != nI {
		goto d8
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if im <= 1073741823 {
		goto d9
	}
	Y = u
an:
	iq = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[111])))
	nM = m.Env.PyDict_SetItem(m, A, nL, Y)
	a = m.M
	if nM < iq {
		O = Y
		P = iq
		Q = n
		aJ = bh
		R = A
		goto g
	}
	ir = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ir {
		goto bD
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = is
	if is != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bD:
	nN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nO = m.G27
	if nN == nO {
		goto ea
	}
	ix = -2147483645
	du = 0
	bk = n
	iy = b + 112 | 4
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = du
	iz = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	bl = Fn8382(m, bk, iy, ix)
	a = m.M
	Fn8367(m, du)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iA {
		goto bE
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iB
	if iB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bE:
	iC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iC {
		goto bF
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iD
	if iD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	b6 = 1407
	bm = 0
	if bl == bm {
		bn = bm
		bo = b6
		goto j
	}
	Fn8458(m, bl, z)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iE {
		bn = bm
		bo = b6
		goto j
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iF
	if iF != 0 {
		bn = bm
		bo = b6
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	bn = bm
	bo = b6
	goto j
bG:
	if 1073741823 < dr {
		Y = b5
		goto an
	}
	ip = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ip
	if ip != 0 {
		Y = b5
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Y = b5
	goto an
d8:
	io = m.Env.PyObject_Str(m, u)
	a = m.M
	if io != 0 {
		goto ec
	}
	O = 0
	P = u
	Q = n
	aJ = bh
	R = A
	goto g
d9:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	b5 = u
	dr = in
	goto bG
ec:
	nJ = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = io
	dr = nJ
	goto bG
ea:
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < it {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = it + 1
ed:
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = iu + 1
ee:
	iv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iv {
		goto bH
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iw
	if iw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bH:
	ix = 4
	du = dt
	bk = ds
	iy = b + 112
	goto eb
dn:
	dx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < iR {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = iR + 1
ef:
	bq = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bq != 0 {
		goto eg
	}
	dy = 0
bI:
	br = dy
	bs = dx
	iU = S
	goto do
eg:
	iS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iS {
		dy = bq
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iS + 1
	dy = bq
	goto bI
ck:
	jh = 0
	ji = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[111])))
	nV = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[125])))
	nW = m.Env.PyDict_SetItem(m, ak, nU, nV)
	a = m.M
	if !(jh <= nW) {
		dP = ak
		dQ = jh
		dR = 1393
		goto K
	}
	nX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nY = m.G27
	if nX == nY {
		goto eh
	}
	aL = 0
	bu = Z
	jn = b + 112 | 4
	jo = -2147483645
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	jp = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n0
	aM = Fn8382(m, bu, jn, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	if aL == 0 {
		goto ao
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jq {
		goto ao
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jr
	if jr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < js {
		goto bJ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jt
	if jt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto bK
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bK:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jw
	ci = 1390
	if aM != 0 {
		goto cj
	}
	jx = jw
	jy = ci
	goto aK
eh:
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jj {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jj + 1
ej:
	jk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jk {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jk + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	jl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jl {
		goto bL
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jm
	if jm != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bL:
	aL = cg
	bu = ch
	jn = b + 112
	jo = 4
	goto ei
}
func Fn11337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, jA, b, au, bo, dj, b5, dk, b6, dl, b7, dm, b8, dn, b9, do int32
	var ca, dp, cb, dq, cc, dr, cd, ds, ce, jB, jC, cf, dt, cg, du, ch int32
	var dv, ci, dw, cj, dx, ck, dy, cl, dz, cm, dA, cn, dB, bp, jD, jE int32
	var jF, co, jG, jH, dC, cp, dD, cq, jI, dE, dF, cr, ah, ai, jJ, jK int32
	var jL, jM, dG, cs, ct, cu, z, A, cv, cw, d, cx, dH, dI, bq, dJ int32
	var jN, dK, dL, B, jO, jP, dM, dN, dO, dP, dQ, dR, c, dS, dT, dU int32
	var dV, dW, dX, dY, jQ, cy, jR, av, dZ, d0, jS, jT, jU, d1, cz, aw int32
	var d2, d3, d4, d5, ax, jV, jW, jX, jY, d6, d7, jZ, j0, j1, j2, d8 int32
	var d9, ea, eb, ec, j3, cA, j4, ay, ed, ee, j5, j6, j7, ef, cB, eg int32
	var eh, ei, C, j8, j9, br, bs, ej, ek, el, em, en, az, aj, eo, ep int32
	var eq, er, es, et, eu, ev, ew, cC, ka, kb, kc, kd, ex, ey, ez, eA int32
	var eB, ke, cD, kf, aA, eC, eD, kg, kh, ki, eE, cE, eF, eG, eH, D int32
	var kj, kk, bt, bu, eI, eJ, eK, eL, eM, aB, ak, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, cF, kl, km, aC, eW, kn, eX, ko, kp, kq, eY, kr int32
	var ks, eZ, kt, e0, e1, e2, e3, P, e4, e5, ku, kv, cG, cH, e6, e7 int32
	var kw, bv, bw, aD, cI, cJ, cK, cL, e8, kx, cM, ky, aE, e9, fa, kz int32
	var kA, kB, fb, cN, E, kC, kD, bx, cO, fc, fd, fe, ff, al, aF, fg int32
	var fh, fi, n, fj, fk, fl, fm, F, fn, kE, kF, kG, kH, fo, fp, fq int32
	var fr, fs, ft, by, fu, kI, fv, fw, G, kJ, kK, fx, fy, fz, fA, bz int32
	var kL, kM, am, fB, fC, fD, kN, fE, cP, kO, fF, kP, kQ, Q, kR, kS int32
	var kT, o, fG, fH, kU, kV, kW, kX, fI, fJ, fK, fL, fM, fN, kY, fO int32
	var kZ, fP, k0, k1, cQ, fQ, fR, fS, fT, fU, fV, H, fW, fX, k2, aG int32
	var k3, k4, k5, k6, k7, h, fY, fZ, f0, k8, cR, k9, aH, f1, aI, bA int32
	var f2, f3, f4, f5, la, lb, lc, f6, p, ld, f7, le, f8, lf, lg, an int32
	var aJ, lh, li, cS, cT, f9, ga, gb, gc, ao, aK, gd, ge, gf, lj, gg int32
	var gh, gi, gj, gk, gl, t, gm, lk, ll, lm, ln, gn, gp, gq, gr, gs int32
	var gt, lo, gu, lp, gv, lq, lr, R, cU, ls, lt, gw, gx, S, gy, bB int32
	var gz, gA, gB, gC, gD, lu, lv, gE, gF, gG, gH, aL, cV, aM, aN, aO int32
	var bC, aP, ap, gI, gJ, aq, u, v, lw, w, gK, gL, gM, aQ, gN, gO int32
	var aR, lx, ly, lz, lA, gP, gQ, gR, gS, gT, T, gU, lB, lC, q, gV int32
	var gW, cW, gX, lD, lE, lF, lG, gY, gZ, g0, g1, g2, aS, lH, lI, lJ int32
	var lK, g3, g4, g5, U, g6, lL, lM, r, g7, g8, cX, g9, lN, lO, lP int32
	var lQ, ha, hb, hc, hd, he, hf, V, hg, W, lR, lS, lT, cY, hh, hi int32
	var hj, hk, cZ, c0, hl, c1, hm, hn, lU, ar, ho, hp, lV, lW, x, hq int32
	var hr, aT, k, X, lX, lY, lZ, c2, hs, ht, hu, c3, c4, hv, c5, hw int32
	var hx, l4, as, hy, hz, l5, l6, y, hA, hB, aU, s, l7, l8, l9, ma int32
	var mb, mc, Y, hC, md, me, at, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var mf, hM, hN, hO, hP, aV, aW, I, J, K, aX, aY, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, mg, mh, mi, mj, mk, Z, h2, ml int32
	var mm, i, h3, h4, h5, h6, h7, bD, h8, mn, c6, mo, aZ, h9, ia, mp int32
	var mq, mr, ib, c7, ic, ms, aa, id, mt, mu, ie, ig, ih, ii, ij, a0 int32
	var ik, il, im, in, io, mv, c8, mw, a1, ip, c9, iq, mx, my, mz, ir int32
	var da, is, it, ab, iu, iv, iw, ix, mA, mB, mC, mD, bE, iy, iz, iA int32
	var db, dc, a2, e, f, g, a3, a4, a5, a6, dd, a7, a8, a9, ba, bb int32
	var bc, bd, iB, be, bf, ac, ad, bg, ae, af, ag, bF, bG, iC, iD, iE int32
	var iF, iG, iH, bH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, de, iR, iS int32
	var df, iT, mE, bh, bi, dg, dh, bj, iU, bI, bJ, bK, L, N, O, iV int32
	var iW, l, j, iX, iY, bL, iZ, i0, bM, i1, i2, bN, i3, i4, bO, i5 int32
	var i6, bP, i7, i8, bQ, i9, ja, bR, jb, jc, bS, jd, je, bT, jf, jg int32
	var bk, bU, mF, mG, mH, bV, jh, ji, bW, jj, jk, bX, jl, jm, bY, jn int32
	var jo, bZ, jp, jq, b0, jr, js, b1, jt, ju, b2, jv, jw, b3, jx, jy int32
	var jz, bl int32
	var b4, mI, mJ, mK, mL, mM, bm, bn int64
	_, _, _, _, _ = jF, jO, kq, kJ, mH
	di = 0
	jA = m.G0
	b = jA - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	au = m.G1
	mI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mM
	if l3 == di {
		goto ad
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto ad
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bD
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 9:
		goto bE
	default:
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp + 58202
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 27185
	jD = m.G10
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_Format(m, jE, bp+122245, b+16)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ == 0 {
		goto u
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jp {
		goto u
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	if jq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b0 == 0 {
		goto v
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jr {
		goto v
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = js
	if js != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b3 == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	jz = m.G1
	Fn11121(m, jz+58175, 750, jz+2982)
	a = m.M
	bl = 0
m:
	m.G0 = b + 176
	return bl
k:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV == 0 {
		goto l
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jh {
		goto l
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ji
	if ji != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + 58202
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU + 27185
	mF = m.G10
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, bU+122245, b+48)
	a = m.M
	goto k
bG:
	bk = ai + 2
	goto f
bH:
	bk = ai + 3
	goto f
n:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[131])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[132])))
	if dJ < 1 {
		goto am
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if jN != 40 {
		goto am
	}
	dK = m.G1
	dL = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[132]))) = dL
	B = *(*int32)(unsafe.Add(a, uint32(dK+1007444+dL<<2)+2988))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(B))) = bm
	jO = m.Env.PyObject_Init(m, B, bq)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	dS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dS + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cw
	dT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	dU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dU {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dU + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu
	dV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dV {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dV + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dW + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cs
	dX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dX + 1
bO:
	dY = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[133])))
	cy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[134])))
	jR = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cy, jR)
	a = m.M
	if av == 0 {
		goto bP
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dZ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = av
bR:
	d2 = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if d2 == -1 {
		goto an
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	if d2 == d5 {
		goto bS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = m.G22
	if ax == jV {
		goto ap
	}
	jW = m.G21
	if ax == jW {
		goto ap
	}
	jX = m.G5
	if ax != jX {
		goto bT
	}
ap:
	jY = m.G22
	h0 = base.B2i32(ax == jY)
bU:
	if h0 == 0 {
		goto bV
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
bW:
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	mi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mg
	mj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mj
	mk = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[135])))
	if Z == 0 {
		h7 = d
		goto bX
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h2 + 1
bY:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[136])))
	i = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h3 {
		goto aq
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h4
	if h4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h5 {
		goto ar
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h6
	if h6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if i != 0 {
		goto bZ
	}
	h7 = 0
bX:
	bD = 0
	a7 = c
	a8 = h7
	a9 = bD
	ba = bD
	bb = bD
	bc = bD
	bd = 765
o:
	iB = 0
	be = a7
	bf = iB
	ac = a8
	ad = a9
	bg = iB
	ae = ba
	af = bb
	ag = bc
	bF = bd
z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bG == 0 {
		goto A
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iC {
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iD
	if iD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto B
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if ae == 0 {
		goto C
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iG {
		goto C
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iH
	if iH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bH == 0 {
		goto D
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iI {
		goto D
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iJ
	if iJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if ag == 0 {
		goto E
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iK {
		goto E
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iL
	if iL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if af == 0 {
		goto F
	}
	iM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iM {
		goto F
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iN
	if iN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	if ad == 0 {
		goto G
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iO {
		goto G
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iP
	if iP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	iQ = m.G1
	Fn11121(m, iQ+58175, bF, iQ+2982)
	a = m.M
	de = 0
	if bf == de {
		bI = be
		bJ = de
		bK = bg
		goto H
	}
	iR = be
	iS = de
	df = bf
	iT = bg
b0:
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	bh = iR
	bi = iS
	dg = df
	dh = mE
	bj = iT
b1:
	if 1073741823 < dh {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	iU = dh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iU
	if iU != 0 {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	if bj == 0 {
		l = bh
		j = bi
		goto b
	}
	L = bh
	N = bi
	O = bj
g:
	iV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iV {
		l = L
		j = N
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iW
	if iW != 0 {
		l = L
		j = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = L
	j = N
b:
	iX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iX {
		goto as
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iY
	if iY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == 0 {
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		goto I
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i0
	if i0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM == 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bN == 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i3 {
		goto K
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i4
	if i4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO == 0 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < i5 {
		goto L
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = i6
	if i6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP == 0 {
		goto M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i7 {
		goto M
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i8
	if i8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bQ == 0 {
		goto N
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < i9 {
		goto N
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ja
	if ja != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR == 0 {
		goto O
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jb {
		goto O
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jc
	if jc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto P
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jd {
		goto P
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = je
	if je != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		bl = j
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jf {
		bl = j
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jg
	if jg != 0 {
		bl = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bl = j
	goto m
at:
	dC = (1 - l2) & 3
	if dC == 0 {
		cr = l2
		goto b2
	}
	cp = b + 128 + l2<<2
	dD = dC
	cq = l2
b3:
	jI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if jI == 0 {
		bk = cq
		goto f
	}
	dE = cq + 1
	dF = dD + -1
	if dF != 0 {
		cp = cp + 4
		dD = dF
		cq = dE
		goto b3
	}
	cr = dE
b2:
	if uint32(l2+-6) < 3 {
		goto n
	}
	ah = b + 128 + cr<<2
	ai = cr
b4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if jJ == 0 {
		bk = ai
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if jK != 0 {
		goto b5
	}
	bk = ai + 1
	goto f
bD:
	co = 0
	jG = m.G1
	jH = Fn11252(m, l3, dj, b+80, co, b+128, l2, bo, jG+58202, co)
	a = m.M
	if jH < co {
		goto k
	}
	goto at
ad:
	if l2 != 9 {
		goto bF
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dt {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dt + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < du {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = du + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dv {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dv + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dw {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dw + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dx {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dx + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dy {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dy + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dz {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dz + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dA {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dB + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	goto n
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ds + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = 0
	jB = m.G1
	jC = Fn11252(m, l3, dj, b+80, ce, b+128, l2, bo, jB+58202, ce)
	a = m.M
	if jC < ce {
		goto k
	}
	if 8 < uint32(l2) {
		goto n
	}
	goto at
af:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dr + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	goto ae
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
	goto af
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dp {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dp + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	goto ag
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	do = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < do {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = do + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	goto ah
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dn + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ai
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	goto aj
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dl + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	goto ak
bE:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	goto al
b5:
	jL = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if jL == 0 {
		goto bG
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if jM == 0 {
		goto bH
	}
	dG = ai + 4
	if dG != 9 {
		ah = ah + 16
		ai = dG
		goto b4
	}
	goto n
H:
	if bK == 0 {
		l = bI
		j = bJ
		goto b
	}
	L = bI
	N = bJ
	O = bK
	goto g
h:
	dd = 0
	a7 = a3
	a8 = dd
	a9 = a4
	ba = dd
	bb = a5
	bc = dd
	bd = a6
	goto o
a:
	a3 = e
	a4 = f
	a5 = 0
	a6 = g
	goto h
am:
	jP = *(*int32)(unsafe.Add(a, uint32(bq)+152))
	dM = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, bq, 0)
	a = m.M
	if dM != 0 {
		c = dM
		goto bI
	}
	dN = 0
	dO = 750
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		e = dP
		f = dN
		g = dO
		goto a
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	e = dR
	f = dN
	g = dO
	goto a
bS:
	jZ = m.G22
	if z == jZ {
		goto au
	}
	j0 = m.G21
	if z == j0 {
		goto au
	}
	j1 = m.G5
	if z != j1 {
		goto co
	}
au:
	j2 = m.G22
	ea = base.B2i32(z == j2)
cp:
	if ea == 0 {
		goto cq
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[133])))
	cA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[137])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cA, j4)
	a = m.M
	if ay == eb {
		goto cr
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	C = ay
ct:
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j9 = m.G27
	if j8 == j9 {
		goto cu
	}
	en = b + 84
	az = C
	aj = 0
	eo = -2147483646
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ep = 0
	eq = Fn11107(m, az, en, eo, ep)
	a = m.M
	if aj == ep {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if eq == ew {
		hZ = et
		goto aw
	}
	cC = eq
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cC
	ka = m.G22
	if A == ka {
		goto ay
	}
	kb = m.G21
	if A == kb {
		goto ay
	}
	kc = m.G5
	if A != kc {
		goto cw
	}
ay:
	kd = m.G22
	ez = base.B2i32(A == kd)
cx:
	if ez == 0 {
		goto cy
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[133])))
	cD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[137])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ke, cD, kf)
	a = m.M
	if aA == eA {
		goto cz
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	D = aA
cB:
	kj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kk = m.G27
	if kj == kk {
		goto cC
	}
	eM = b + 84
	aB = D
	ak = 0
	eN = -2147483646
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	eO = 0
	eP = Fn11107(m, aB, eM, eN, eO)
	a = m.M
	if ak == eO {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eV
	if eP == eV {
		hY = eS
		goto aA
	}
	cF = eP
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&32 == 0 {
		goto cE
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		goto cF
	}
	e = c
	f = 0
	g = 783
	goto a
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if d6 <= d7 {
		h0 = d7
		goto bU
	}
	e = c
	f = d6
	g = 764
	goto a
an:
	e = c
	f = 0
	g = 763
	goto a
bP:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto aC
	}
	jS = m.G13
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, d0, jT)
	a = m.M
	if jU != 0 {
		goto cG
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	e = c
	f = d1
	g = 763
	goto a
aC:
	cz = Fn11124(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	if cz == 0 {
		goto an
	}
	aw = cz
	goto bR
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
aw:
	e = c
	f = hZ
	g = 779
	goto a
co:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d9 < d8 {
		hZ = d8
		goto aw
	}
	ea = d9
	goto cp
cq:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		cC = eg
		goto ax
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	cC = ei
	goto ax
cr:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aD
	}
	j5 = m.G13
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, ee, j6)
	a = m.M
	if j7 != 0 {
		goto cH
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ef
	e = c
	f = ef
	g = 779
	goto a
aD:
	cB = Fn11124(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if cB != 0 {
		C = cB
		goto ct
	}
	e = c
	f = 0
	g = 779
	goto a
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cu:
	br = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ej {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ej + 1
cI:
	ek = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ek {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ek + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	en = b + 80
	az = bs
	aj = br
	eo = 3
	goto cv
aA:
	e = c
	f = hY
	g = 780
	goto a
cw:
	ex = 0
	ey = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ey < ex {
		hY = ex
		goto aA
	}
	ez = ey
	goto cx
cy:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		cF = eF
		goto aB
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = eG + 1
	cF = eH
	goto aB
cz:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aF
	}
	kg = m.G13
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, eD, kh)
	a = m.M
	if ki != 0 {
		goto cK
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	e = c
	f = eE
	g = 780
	goto a
aF:
	cE = Fn11124(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if cE != 0 {
		D = cE
		goto cB
	}
	e = c
	f = 0
	g = 780
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eI + 1
cL:
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eM = b + 80
	aB = bu
	ak = bt
	eN = 3
	goto cD
aH:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	u = aq
	v = aq
S:
	lw = Fn11264(m, ap, gJ, b+164, b+172, b+168, gI)
	a = m.M
	switch lw + 1 {
	case 0:
		aX = u
		aY = v
		hQ = aq
		hR = 0
		hS = 794
		goto cN
	case 1:
		goto cO
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gM
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == gM {
		goto U
	}
	gN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gN {
		goto U
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gO
	if gO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lx = m.G22
	if aR == lx {
		goto aI
	}
	ly = m.G21
	if aR == ly {
		goto aI
	}
	lz = m.G5
	if aR != lz {
		goto cP
	}
aI:
	lA = m.G22
	gT = base.B2i32(aR == lA)
cQ:
	if gT == 0 {
		goto cR
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	gU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gU {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gU + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	q = m.Env.PyObject_VectorcallMethod(m, lC, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto aJ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	gX = 795
	if q == cW {
		aV = cW
		aW = gX
		goto i
	}
	lD = m.G22
	if q == lD {
		goto aK
	}
	lE = m.G21
	if q == lE {
		goto aK
	}
	lF = m.G5
	if q != lF {
		goto cT
	}
aK:
	lG = m.G22
	g0 = base.B2i32(q == lG)
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if g0 != 0 {
		u = aQ
		v = w
		goto S
	}
cR:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lH = m.G22
	if aS == lH {
		goto aM
	}
	lI = m.G21
	if aS == lI {
		goto aM
	}
	lJ = m.G5
	if aS != lJ {
		goto cV
	}
aM:
	lK = m.G22
	g5 = base.B2i32(aS == lK)
cW:
	if g5 == 0 {
		goto cX
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	g6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g6 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = g6 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	r = m.Env.PyObject_VectorcallMethod(m, lM, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	g7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g7 {
		goto aN
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g8
	if g8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	g9 = 796
	if r == cX {
		aV = cX
		aW = g9
		goto i
	}
	lN = m.G22
	if r == lN {
		goto aO
	}
	lO = m.G21
	if r == lO {
		goto aO
	}
	lP = m.G5
	if r != lP {
		goto cZ
	}
aO:
	lQ = m.G22
	hc = base.B2i32(r == lQ)
c0:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		goto aP
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hf
	if hc == hf {
		u = aQ
		v = w
		goto S
	}
cX:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	hg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hg + 1
c1:
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lR = m.G22
	if W == lR {
		goto aQ
	}
	lS = m.G21
	if W == lS {
		goto aQ
	}
	lT = m.G5
	if W != lT {
		goto c2
	}
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	hh = base.B2i32(cY < 1073741824)
	hi = m.G22
	if W != hi {
		c1 = W
		hm = hh
		hn = cY
		goto aR
	}
	ar = hi
	ho = hh
	hp = cY
c3:
	if ho == 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	x = m.Env.PyObject_VectorcallMethod(m, lW, b+80, int32(-2147483646), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hq {
		goto aS
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hr
	if hr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	if x != 0 {
		goto c5
	}
	hO = aq
	hP = 790
c6:
	I = hO
	J = 0
	K = hP
c:
	aX = aQ
	aY = w
	hQ = I
	hR = J
	hS = K
cN:
	if aY == 0 {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hT {
		goto V
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hU
	if hU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	hV = 0
	if aX == hV {
		goto W
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hW {
		goto W
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hX
	if hX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	a7 = c
	a8 = ap
	a9 = hV
	ba = aC
	bb = hQ
	bc = hR
	bd = hS
	goto o
aT:
	ap = P
	gI = e3
	gJ = 0
	goto aH
cE:
	e8 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[133])))
	cM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[141])))
	ky = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kx, cM, ky)
	a = m.M
	if aE == 0 {
		goto c7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	E = aE
c9:
	kC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kD = m.G27
	if kC == kD {
		goto da
	}
	al = 0
	aF = E
	fg = b + 84
	fh = -2147483647
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fi = 0
	n = Fn11107(m, aF, fg, fh, fi)
	a = m.M
	if al == fi {
		goto X
	}
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aU:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	fn = 799
	if n == F {
		aP = fn
		goto j
	}
	kE = m.G22
	if n == kE {
		goto aV
	}
	kF = m.G21
	if n == kF {
		goto aV
	}
	kG = m.G5
	if n != kG {
		goto dc
	}
aV:
	kH = m.G22
	fq = base.B2i32(n == kH)
dd:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aW
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	if fq == 0 {
		goto de
	}
	ft = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[142])))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[143])))
	if fu < 1 {
		goto aX
	}
	kI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if kI != 40 {
		goto aX
	}
	fv = m.G1
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[143]))) = fw
	G = *(*int32)(unsafe.Add(a, uint32(fv+1007444+fw<<2)+3024))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(G))) = bn
	kJ = m.Env.PyObject_Init(m, G, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
df:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
dh:
	k2 = m.G2
	aG = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[145])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[146])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[147])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[148])))
	h = Fn11288(m, k3, k2+6117, k4, H, k5, k6, k7)
	a = m.M
	if h == 0 {
		aI = H
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	f0 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[133])))
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[149])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cR, k9)
	a = m.M
	if aH == 0 {
		goto di
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f1 {
		p = aH
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1 + 1
	p = aH
aZ:
	ld = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[150])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if f8 == 0 {
		goto dj
	}
	lf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	an = lf
dk:
	aJ = 816
	if an == 0 {
		aM = p
		aN = F
		aO = aJ
		goto p
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	li = m.G27
	if lh == li {
		goto dl
	}
	ao = 0
	aK = p
	gd = b + 84
	ge = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	gf = 0
	lj = Fn11107(m, aK, gd, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lj
	if ao == gf {
		goto Z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto Z
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	gk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if t != 0 {
		goto dn
	}
	gm = 0
	aM = gm
	aN = gm
	aO = aJ
p:
	bC = 0
	be = c
	bf = bC
	ac = bC
	ad = aM
	bg = h
	ae = bC
	af = aN
	ag = bC
	bF = aO
	goto z
cF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	kn = m.G5
	if d != kn {
		goto do
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 19817
	ko = m.G4
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, eX+122409, b)
	a = m.M
	cK = eW
a2:
	cL = 0
	a7 = c
	a8 = cL
	a9 = cK
	ba = aC
	bb = cL
	bc = cL
	bd = 794
	goto o
do:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kr = m.G9
	ks = m.G1
	if eY == kr {
		goto dp
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[151])))
	kt = m.G33
	if eY != kt {
		goto dq
	}
dp:
	e0 = m.Env.PyDict_Size(m, d)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		aD = d
		cI = 1
		cJ = e0
		goto a3
	}
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1 + e2
	aD = d
	cI = e2
	cJ = e0
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		ap = aD
		gI = cI
		gJ = cJ
		goto aH
	}
	cK = 0
	goto a2
dq:
	if eZ == 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e3 = 0
	P = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483647), e3)
	a = m.M
	if P != 0 {
		goto ds
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e4
	cK = e4
	goto a2
q:
	aD = bv
	cI = 0
	cJ = bw
	goto a3
dr:
	kw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	bv = kw
	bw = 0
	goto q
ds:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ku = m.G29
	if e5 == ku {
		goto aT
	}
	kv = m.G28
	if e5 == kv {
		goto aT
	}
	cG = m.Env.PyObject_GetIter(m, P)
	a = m.M
	cH = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		bv = cG
		bw = cH
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		bv = cG
		bw = cH
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	bv = cG
	bw = cH
	goto q
c7:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto a4
	}
	kz = m.G13
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fa, kA)
	a = m.M
	if kB != 0 {
		goto dt
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fb
	e = c
	f = fb
	g = 799
	goto a
a4:
	cN = Fn11124(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	if cN != 0 {
		E = cN
		goto c9
	}
	e = c
	f = 0
	g = 799
	goto a
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
da:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fc {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fc + 1
du:
	fd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fd {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fd + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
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
	al = cO
	aF = bx
	fg = b + 80
	fh = 2
	goto db
j:
	a3 = c
	a4 = 0
	a5 = F
	a6 = aP
	goto h
a6:
	aM = 0
	aN = F
	aO = 816
	goto p
di:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dw
	}
	la = m.G13
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, f5, lb)
	a = m.M
	if lc == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	f6 = Fn11124(m, cR)
	a = m.M
	if f6 == 0 {
		goto a6
	}
	p = f6
	goto aZ
Y:
	bA = 801
	f2 = m.G1
	Fn11121(m, f2+33752, bA, f2+2982)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f3 {
		aP = bA
		goto j
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f4
	if f4 != 0 {
		aP = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	a3 = c
	a4 = 0
	a5 = F
	a6 = bA
	goto h
a7:
	fV = 0
	a7 = c
	a8 = fV
	a9 = fR
	ba = fS
	bb = fT
	bc = fV
	bd = fU
	goto o
dc:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fo <= fp {
		fq = fp
		goto dd
	}
	fR = fo
	fS = n
	fT = 0
	fU = fn
	goto a7
de:
	bz = 818
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[152])))
	am = Fn11106(m, kM)
	a = m.M
	if am == 0 {
		aP = bz
		goto j
	}
	fB = m.Env.PyObject_IsInstance(m, d, am)
	a = m.M
	if fB == -1 {
		fQ = am
		goto a8
	}
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	if fB == 0 {
		goto dx
	}
	kN = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[153])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if fF == 0 {
		goto dy
	}
	kP = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cP, fE)
	a = m.M
	Q = kP
dz:
	if Q == 0 {
		aP = bz
		goto j
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[154])))
	kT = m.G21
	o = Fn11278(m, Q, kS, kT)
	a = m.M
	if o == 0 {
		fQ = Q
		goto a8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fG {
		goto ba
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fH
	if fH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	kU = m.G22
	if o == kU {
		goto bb
	}
	kV = m.G21
	if o == kV {
		goto bb
	}
	kW = m.G5
	if o != kW {
		goto dA
	}
bb:
	kX = m.G22
	fK = base.B2i32(o == kX)
dB:
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto bc
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	if fK != 0 {
		goto dC
	}
dx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fN + 1
dD:
	l = c
	j = d
	goto b
aX:
	kK = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fx = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fx != 0 {
		H = fx
		goto df
	}
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < fz {
		aI = fy
		goto Y
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz + 1
	aI = fA
	goto Y
a8:
	fR = 0
	fS = fQ
	fT = F
	fU = bz
	goto a7
dC:
	kY = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[155])))
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fP == 0 {
		goto dE
	}
	k0 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	cQ = k0
dF:
	if cQ != 0 {
		l = c
		j = cQ
		goto b
	}
	a3 = c
	a4 = 0
	a5 = F
	a6 = 819
	goto h
dy:
	kQ = m.Env.PyObject_GetAttr(m, cP, fE)
	a = m.M
	Q = kQ
	goto dz
dA:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto dB
	}
	a3 = c
	a4 = fI
	a5 = o
	a6 = bz
	goto h
dE:
	k1 = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	cQ = k1
	goto dF
dj:
	lg = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	an = lg
	goto dk
dl:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f9 + 1
dG:
	ga = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ga {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ga + 1
dH:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto bd
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	ao = cT
	aK = cS
	gd = b + 80
	ge = 2
	goto dm
dn:
	lk = m.G22
	if t == lk {
		goto be
	}
	ll = m.G21
	if t == ll {
		goto be
	}
	lm = m.G5
	if t != lm {
		goto dI
	}
be:
	ln = m.G22
	gq = base.B2i32(t == ln)
dJ:
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		goto bf
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bf:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gt
	if gq == gt {
		goto dK
	}
	lo = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[150])))
	lp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if gv == 0 {
		goto dL
	}
	lq = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, d, gu)
	a = m.M
	R = lq
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	cU = 0
	if R == cU {
		cV = cU
		goto aa
	}
	ls = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lt = m.G29
	if ls != lt {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gw {
		S = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gw + 1
	S = h
bg:
	gy = 0
	bB = Fn11157(m, R, S, gy)
	a = m.M
	if bB != 0 {
		goto dO
	}
	aM = S
	aN = gy
	aO = aJ
	goto p
aa:
	aM = cV
	aN = 0
	aO = aJ
	goto p
dI:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gp < gn {
		cV = gn
		goto aa
	}
	gq = gp
	goto dJ
dK:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	gE = 0
	gF = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), gE)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gG {
		goto bh
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gH
	if gH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	aL = 0
	if gF != 0 {
		L = c
		N = gF
		O = h
		goto g
	}
	be = c
	bf = aL
	ac = aL
	ad = gE
	bg = h
	ae = aL
	af = aL
	ag = aL
	bF = aJ
	goto z
dL:
	lr = m.Env.PyObject_GetAttr(m, d, gu)
	a = m.M
	R = lr
	goto dM
dN:
	gx = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if gx == 0 {
		cV = cU
		goto aa
	}
	S = gx
	goto bg
dO:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto bi
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		L = c
		N = bB
		O = h
		goto g
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		L = c
		N = bB
		O = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	L = c
	N = bB
	O = h
	goto g
i:
	I = 0
	J = aV
	K = aW
	goto c
cO:
	gR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	Fn11087(m, v)
	a = m.M
	Fn11087(m, u)
	a = m.M
	l = c
	j = aC
	goto b
cP:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if gP <= gQ {
		gT = gQ
		goto cQ
	}
	aV = gP
	aW = 795
	goto i
cT:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gZ < gY {
		aV = gY
		aW = gX
		goto i
	}
	g0 = gZ
	goto cU
cV:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cW
	}
	I = 0
	J = g3
	K = 796
	goto c
cZ:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hb < ha {
		aV = ha
		aW = g9
		goto i
	}
	hc = hb
	goto c0
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lX = m.G22
	if X == lX {
		goto bk
	}
	lY = m.G21
	if X == lY {
		goto bk
	}
	lZ = m.G5
	if X != lZ {
		goto dQ
	}
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	hs = base.B2i32(c2 < 1073741824)
	ht = m.G22
	if X != ht {
		c5 = X
		hw = hs
		hx = c2
		goto bl
	}
	as = ht
	hy = hs
	hz = c2
dR:
	if hy == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	y = m.Env.PyObject_VectorcallMethod(m, l6, b+80, int32(-2147483646), int32(0))
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bm
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	if y != 0 {
		goto dT
	}
	I = aq
	J = k
	K = 791
	goto c
aR:
	if hm == 0 {
		k = c1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = lU
	goto d
c2:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if !(hj <= hk) {
		I = 0
		J = hj
		K = 790
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hl = base.B2i32(c0 < 1073741824)
	if hk != 0 {
		ar = cZ
		ho = hl
		hp = c0
		goto c3
	}
	c1 = cZ
	hm = hl
	hn = c0
	goto aR
c5:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	if aT == 1073741823 {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		k = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = x
	goto d
e:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l8
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb
	mc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[156])))
	if Y != 0 {
		goto dU
	}
	I = s
	J = k
	K = 784
	goto c
bl:
	if hw == 0 {
		s = c5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hx + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = l4
	goto e
dQ:
	hu = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if !(0 <= hu) {
		I = 0
		J = k
		K = 791
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	hv = base.B2i32(c4 < 1073741824)
	if hu != 0 {
		as = c3
		hy = hv
		hz = c4
		goto dR
	}
	c5 = c3
	hw = hv
	hx = c4
	goto bl
dT:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	if aU == 1073741823 {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		s = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = y
	goto e
dU:
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hC {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hC + 1
dV:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[157])))
	at = m.Env.PyObject_VectorcallMethod(m, me, b+80, int32(-2147483646), Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bn
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hF {
		goto bo
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hG
	if hG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		goto bp
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bp:
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto bq
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hK
	if hK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bq:
	if at == 0 {
		hL = 0
		I = hL
		J = hL
		K = 784
		goto c
	}
	mf = m.Env.PyDict_SetItem(m, aC, w, at)
	a = m.M
	if mf != 0 {
		hO = 0
		hP = 784
		goto c6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto br
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	u = aQ
	v = w
	goto S
ab:
	a2 = 0
	be = c
	bf = i
	ac = a2
	ad = db
	bg = a2
	ae = a2
	af = a2
	ag = a2
	bF = dc
	goto z
bs:
	db = 0
	dc = 774
	goto ab
bt:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+52))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+56))
	if iw == 0 {
		goto bu
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if ix == 0 {
		goto bu
	}
	mA = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	bE = mA
bv:
	if bE == 0 {
		goto bs
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bw:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iA
	iR = c
	iS = bE
	df = i
	iT = iA
	goto b0
dW:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if is <= 1073741823 {
		goto dX
	}
	l = c
	j = i
	goto b
dY:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bx
	}
	mx = m.G13
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, iq, my)
	a = m.M
	if mz != 0 {
		goto dZ
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	db = ir
	dc = 774
	goto ab
ac:
	db = c9
	dc = 773
	goto ab
by:
	ik = 0
	il = m.Env.PySequence_Contains(m, i, a0)
	a = m.M
	if il < ik {
		c9 = ik
		goto ac
	}
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto bz
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if il != 1 {
		goto dW
	}
	io = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[133])))
	c8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[158])))
	mw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c8, mw)
	a = m.M
	if a1 == 0 {
		goto dY
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ip {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ip + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	ab = a1
	goto bt
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ic {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ic + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ms = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[159])))
	if aa == 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = id + 1
d3:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[160])))
	ie = m.Env.PyObject_VectorcallMethod(m, mu, b+80, int32(-2147483647), aa)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ig {
		goto bA
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ih
	if ih != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	if ie != 0 {
		l = c
		j = ie
		goto b
	}
d2:
	e = c
	f = 0
	g = 777
	goto a
bZ:
	h8 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[133])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[158])))
	mo = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mn, c6, mo)
	a = m.M
	if aZ == 0 {
		goto d4
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h9 + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = aZ
	goto by
d4:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto bC
	}
	mp = m.G13
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, ia, mq)
	a = m.M
	if mr != 0 {
		goto d6
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ib
	c9 = ib
	goto ac
bC:
	c7 = Fn11124(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	if c7 != 0 {
		a0 = c7
		goto by
	}
	c9 = 0
	goto ac
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
bx:
	da = Fn11124(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = da
	if da != 0 {
		ab = da
		goto bt
	}
	goto bs
dZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
dX:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	bh = c
	bi = i
	dg = i
	dh = it
	bj = 0
	goto b1
bu:
	if iv == 0 {
		goto d7
	}
	mB = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	if mB != 0 {
		mC = Fn11310(m, i, ab)
		a = m.M
		bE = mC
		goto bv
	}
d7:
	mD = Fn11311(m, i, ab)
	a = m.M
	bE = mD
	goto bv
}
