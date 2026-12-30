//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p46"
	"unsafe"
)

func Fn1887(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1833(m, jG+16862, a7, jG+4294)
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
	jW = m.G22
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dV, jX)
	a = m.M
	if jY == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dW = Fn1835(m, cH)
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
	j9 = m.G12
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
	e = Fn1828(m, bf, ea, eb)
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
	ka = m.G18
	if e == ka {
		goto aw
	}
	kb = m.G17
	if e == kb {
		goto aw
	}
	kc = m.G5
	if e != kc {
		goto bL
	}
aw:
	kd = m.G18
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
	aN = Fn1825(m, kf, b+24, 1)
	a = m.M
	if aN == cL {
		bK = em
		bL = cL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[4])))
	h = Fn1826(m, aN, kh)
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
	aO = Fn1825(m, kj, b+24, 1)
	a = m.M
	if aO == eq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[6])))
	i = Fn1826(m, aO, kl)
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
	j5 = m.G22
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, d4, j6)
	a = m.M
	if j7 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	d5 = Fn1835(m, cJ)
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
	aQ = Fn1825(m, kD, b+24, 1)
	a = m.M
	if aQ == cY {
		bK = fc
		bL = cY
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[10])))
	d = Fn1826(m, aQ, kF)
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
	ko = m.G22
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, ew, kp)
	a = m.M
	if kq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ex = Fn1835(m, cN)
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
	kw = m.G12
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
	bV = Fn1828(m, aw, bT, bU)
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
	ky = m.G12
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
	cU = Fn1828(m, ax, bW, bX)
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
	kA = m.G12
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
	kB = Fn1828(m, bn, e2, e3)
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
	kI = m.G14
	if fk == kI {
		goto cd
	}
	kJ = m.G13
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
	kN = m.G14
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
	mW = m.G12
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
	mZ = Fn1828(m, aI, cw, cv)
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
	av = Fn1827(m, m1)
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
	m7 = m.G12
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
	bJ = Fn1828(m, bI, i6, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	Fn1818(m, dP)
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
	lF = m.G25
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
	lC = m.G15
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, lB+36289, b+16)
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
	kP = m.G25
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn1832(m, fv, kQ)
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
	kU = m.G22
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
	c9 = Fn1835(m, c8)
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
	k2 = m.G12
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
	fO = Fn1828(m, az, b8, b7)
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
	ld = m.G18
	if R == ld {
		goto a9
	}
	le = m.G17
	if R == le {
		goto a9
	}
	lf = m.G5
	if R != lf {
		goto cR
	}
a9:
	lg = m.G18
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
	la = m.G10
	if de == la {
		goto o
	}
	lb = m.G26
	if de != lb {
		goto cT
	}
	if y != bt {
		goto o
	}
	bu = 1
	goto p
cT:
	lc = m.G27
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
	ls = m.G12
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
	ll = m.G22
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
	dh = Fn1835(m, dg)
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
		Fn1888(m)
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
	lx = m.G12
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
	v = Fn1828(m, by, gS, gR)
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
	lH = Fn1889(m, aq, ar)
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
	Fn1833(m, hZ+16862, o, hZ+4294)
	a = m.M
	Fn1890(m, aU, b+44, b+36, b+40)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = m.G27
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
	mv = *(*int32)(unsafe.Add(a, uint32(dE+224800+dF<<2)))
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
	lR = m.G22
	at = *(*int32)(unsafe.Add(a, uint32(lR)))
	if as == at {
		goto s
	}
	lS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if ht&67108864 == 0 {
		goto dz
	}
	lT = Fn1889(m, as, at)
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
	lN = m.G24
	du = base.B2i32(ar == lN)
	goto bk
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	as = lQ
	goto bn
s:
	ci = m.G1
	Fn1833(m, ci+16862, o, ci+4294)
	a = m.M
	Fn1890(m, aU, b+40, b+36, b+44)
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
	lZ = m.G24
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
	l5 = m.G22
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, hz, l6)
	a = m.M
	if l7 == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hA = Fn1835(m, dA)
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
	md = m.G12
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
	cj = Fn1828(m, bA, hL, hK)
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
	mj = m.G26
	if dD != mj {
		goto dT
	}
	mk = m.G26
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
	mn = m.G10
	if dD == mn {
		mo = m.G10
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
	mG = m.G9
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	N = Fn1828(m, mH, b+28, -2147483647)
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
	m.Env.PyErr_SetString(m, mF, mD+55153)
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
	mL = m.G15
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+109661, b)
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
	mP = m.G15
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	m.Env.PyErr_SetString(m, mQ, mO+47551)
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
func Fn5351(m *base.Module, l0 int32) int32 {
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
	Fn5297(m, kL+63430, aP, kL+3007)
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
	k7 = m.G22
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eB, k8)
	a = m.M
	if k9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	eC = Fn5299(m, di)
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
	lf = m.G12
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
	eO = Fn5300(m, bE, eL, eM)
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
	lg = m.G18
	if d == lg {
		goto aE
	}
	lh = m.G17
	if d == lh {
		goto aE
	}
	li = m.G5
	if d != li {
		goto b0
	}
aE:
	lj = m.G18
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
	lm = m.G22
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
	eY = Fn5299(m, dl)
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
	lu = m.G12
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
	bl = Fn5300(m, bG, fb, fa)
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
	lx = m.G22
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fi, ly)
	a = m.M
	if lz == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fj = Fn5299(m, dp)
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
	lF = m.G12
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
	bJ = Fn5300(m, bI, fu, ft)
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
	lX = m.G12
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
	r = Fn5300(m, bL, fX, fW)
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
	lY = m.G13
	if f2 == lY {
		goto cG
	}
	lZ = m.G14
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
	ml = m.G26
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
	oI = m.G42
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
	lP = m.G22
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fM, lQ)
	a = m.M
	if lR == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fN = Fn5299(m, dw)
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
	oE = Fn5359(m)
	a = m.M
	if oE != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	jN = m.G1
	if af != 0 {
		goto cX
	}
	jO = 27538
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN + jO
	oF = m.G9
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, jN+52812, b+48)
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
	l3 = m.G9
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, l2+124482, b+16)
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
	ga = 27538
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9 + ga
	l6 = m.G9
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_Format(m, l7, f9+52812, b+32)
	a = m.M
	goto p
c7:
	ga = 124857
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
	mb = Fn5352(m, ma)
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
	me = m.G22
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gv, mf)
	a = m.M
	if mg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gw = Fn5299(m, dD)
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
	mt = m.G10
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
	mp = m.G26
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
	mA = m.G12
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
	J = Fn5300(m, bS, gU, gT)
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
	mH = m.G12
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
	aA = Fn5300(m, bU, hc, hb)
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
	mV = m.G12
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
	j = Fn5300(m, bW, hx, hy)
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
	n = Fn5353(m, a2)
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
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+65605, b)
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
	mD = m.G22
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
	g6 = Fn5299(m, dI)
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
	on = m.G64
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
	mN = m.G22
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, ho, mO)
	a = m.M
	if mP == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hp = Fn5299(m, dP)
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
	m2 = m.G22
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, hO, m3)
	a = m.M
	if m4 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	hP = Fn5299(m, dS)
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
	nj = m.G18
	if al == nj {
		goto bG
	}
	nk = m.G17
	if al == nk {
		goto bG
	}
	nl = m.G5
	if al != nl {
		goto d1
	}
bG:
	nm = m.G18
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
	ng = m.G10
	if dT == ng {
		goto u
	}
	nh = m.G26
	if dT != nh {
		goto d3
	}
	if B != bZ {
		goto u
	}
	b0 = 1
	goto v
d3:
	ni = m.G27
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
	cs = Fn5353(m, a4)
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
	nv = m.G22
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, ic, nw)
	a = m.M
	if nx == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	id = Fn5299(m, dV)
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
	nK = m.G10
	if b3 != nK {
		goto ec
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G10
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
	oi = m.G18
	if ap == oi {
		goto bL
	}
	oj = m.G17
	if ap == oj {
		goto bL
	}
	ok = m.G5
	if ap != ok {
		goto ee
	}
bL:
	ol = m.G18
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
	nT = m.G26
	if b3 != nT {
		goto eg
	}
	if g == c {
		p = 1
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nU = m.G26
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
	nM = m.G26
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
	nO = m.G18
	if an == nO {
		goto bM
	}
	nP = m.G17
	if an == nP {
		goto bM
	}
	nQ = m.G5
	if an != nQ {
		goto ep
	}
bM:
	nR = m.G18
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
	n4 = m.G27
	if b3 != n4 {
		goto er
	}
	if g != c {
		goto es
	}
	p = 1
	goto a
eh:
	nX = m.G10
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
	nZ = m.G18
	if ao == nZ {
		goto bN
	}
	n0 = m.G17
	if ao == n0 {
		goto bN
	}
	n1 = m.G5
	if ao != n1 {
		goto ew
	}
bN:
	n2 = m.G18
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
	n8 = m.G31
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
	n6 = m.G27
	if n5 != n6 {
		goto i
	}
	n7 = m.Env.PyUnicode_Equal(m, g, c)
	a = m.M
	p = base.B2i32(n7 != 0)
	goto a
ey:
	od = m.G32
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
	n9 = m.G31
	if iJ == n9 {
		oa = Fn5354(m, g, c)
		a = m.M
		p = oa
		goto a
	}
	ob = m.G32
	if iJ != ob {
		goto i
	}
	oc = Fn5355(m, g, c)
	a = m.M
	p = oc
	goto a
eA:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oe = m.G32
	if iK == oe {
		of = Fn5356(m, g, c)
		a = m.M
		p = of
		goto a
	}
	og = m.G31
	if iK != og {
		goto i
	}
	oh = Fn5357(m, g, c)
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
	op = Fn5358(m, a6, aE)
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
	ov = m.G24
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
	jO = 124857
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
	oK = Fn5358(m, a7, aF)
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
	oQ = m.G24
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
func Fn6096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, kp, b, kq, dH, kr, dI, ks, kt, J, ku, dJ, kv, dK, kw, kx int32
	var au, dL, dM, dN, ky, cn, kz, a6, dO, dP, kA, kB, kC, dQ, aL, dR int32
	var dS, dT, dU, kD, dV, kE, dW, kF, kG, K, co, kH, dX, kI, dY, kJ int32
	var kK, bF, dZ, d0, d1, bG, kL, cp, av, kM, d2, cq, d3, cr, d4, kN int32
	var aM, L, N, d5, kO, cs, kP, a7, d6, d7, kQ, kR, kS, d8, O, kT int32
	var d9, kU, ea, kV, kW, x, eb, ec, kX, ed, kY, ee, kZ, k0, u, k1 int32
	var ef, k2, eg, k3, k4, P, k5, eh, k6, ei, k7, k8, Q, ej, ek, k9 int32
	var la, bH, ct, el, em, en, eo, a8, ep, y, eq, lb, ac, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, ad, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, bI, eT, eU, eV, bJ int32
	var eW, eX, eY, eZ, lc, bK, aw, af, ld, e0, le, lf, lg, lh, li, cu int32
	var e1, e2, cv, lj, e3, cw, e4, lk, ll, cx, e5, ax, e6, e7, lm, cy int32
	var ln, a9, e8, e9, lo, lp, lq, fa, R, lr, fb, ls, fc, lt, lu, S int32
	var fd, fe, lv, lw, cz, cA, ff, fg, fh, fi, ba, aN, fj, fk, bb, fl int32
	var fm, fn, fo, bc, fp, fq, fr, z, bd, bL, fs, ft, fu, T, fv, lx int32
	var fw, fx, fy, cB, fz, be, fA, cC, fB, bf, fC, bg, fD, fE, fF, bM int32
	var fG, fH, fI, fJ, fK, fL, aO, bN, bO, ly, lz, bP, fM, fN, fO, fP int32
	var fQ, fR, cD, aP, fS, bQ, fT, fU, fV, fW, cE, fX, fY, fZ, f0, n int32
	var f1, lA, cF, lB, bh, cG, f2, f3, lC, lD, lE, cH, bR, lF, bi, bS int32
	var f4, f5, lG, lH, U, bT, lI, lJ, bU, bV, f6, f7, f8, f9, cI, ga int32
	var bj, gb, cJ, lK, lL, ay, gc, aQ, gd, ge, gf, gg, gh, cK, gi, gj int32
	var cL, gk, gl, lM, cM, lN, bk, gm, gn, lO, lP, lQ, gp, A, lR, gq int32
	var lS, gr, lT, lU, bW, gs, lV, lW, bX, cN, gt, gu, gv, gw, bl, gx int32
	var gy, gz, lX, bY, gA, gB, cO, gC, gD, gE, gF, c, gG, gH, gI, gJ int32
	var lY, cP, lZ, bm, gK, gL, l3, l4, l5, cQ, cR, gM, az, l6, gN, l7 int32
	var gO, l8, l9, B, gP, cS, gQ, gR, ma, gS, mb, gT, mc, md, aA, me int32
	var mf, bZ, cT, gU, gV, gW, gX, aB, bn, gY, gZ, mg, aC, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, mh, hg, bo int32
	var mi, hh, mj, mk, hi, hj, hk, hl, hm, ml, mm, hn, V, ho, hp, hq int32
	var hr, hs, mn, cU, mo, bp, ht, hu, mp, mq, mr, hv, v, hw, b0, ms int32
	var mt, aR, hx, hy, cV, mu, hz, mv, hA, mw, mx, aS, b1, my, mz, b2 int32
	var cW, hB, hC, hD, hE, hF, bq, hG, hH, br, b3, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, bs, mA, mB, hQ, e, hR, hS, hT, hU, hV, hW, b4, mC int32
	var mD, W, C, mE, hX, mF, hY, mG, mH, aT, mI, mJ, b5, cX, hZ, h0 int32
	var h1, h2, h3, bt, h4, cY, l, h5, h6, h7, h8, bu, h9, mK, mL, ia int32
	var ib, bv, ic, mM, id, cZ, ie, ig, bw, mN, mO, mP, mQ, c0, ih, ii int32
	var mR, mS, mT, bx, ij, c1, ik, il, im, c2, by, bz, in, io, p, ip int32
	var iq, c3, mU, c4, aU, bA, ir, is, it, c5, mV, iu, mW, mX, iv, iw int32
	var ix, iy, mY, mZ, m0, iz, iA, iB, iC, d, f, iD, k, iE, c6, m1 int32
	var m2, ag, c7, o, c8, m3, m4, m5, m6, c9, m7, m8, m9, na, iF, iG int32
	var iH, iI, iJ, X, nb, nc, nd, ne, nf, iK, ng, iL, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, iM, iN, nq, nr, da, bB, iO, iP, db, dc, iQ int32
	var iR, b6, aV, b7, ns, aD, iS, b8, bC, iT, iU, iV, iW, iX, iY, dd int32
	var de, df, dg, dh, di, dj, iZ, i0, i1, nt, i2, nu, i3, nv, nw, Y int32
	var i4, nx, i5, ny, i6, nz, nA, w, i7, i8, dk, nB, nC, ah, nD, i9 int32
	var nE, ja, nF, nG, q, jb, jc, nH, jd, nI, je, nJ, nK, Z, nL, jf int32
	var nM, jg, nN, nO, aa, jh, nP, ji, nQ, jj, nR, nS, aE, jk, jl, nT int32
	var nU, b9, dl, jm, jn, jo, jp, jq, aW, jr, js, nV, aF, jt, nW, nX int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, dm, jD, jE, jF, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, jG, dw, jH, jI, jJ, jK, jL, bD, dx, bE int32
	var jM, jN, jO, aX, jP, jQ, jR, jS, jT, jU, jV, jW, dy, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, jX, jY, dz, g, h, i, j, dA int32
	var dB, dC, dD, dE, dF, aY, aZ, a0, a1, a2, a3, a4, a5, jZ, r, s int32
	var t, D, ab, E, F, G, H, I, ca, j0, j1, j2, j3, cb, j4, j5 int32
	var cc, j6, j7, j8, j9, ka, kb, kc, dG, cd, ce, cf, cg, ch, ci, cj int32
	var ck, kd, ke, cl, cm, aG, aH, aI, aJ, aK, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko int32
	_, _, _, _, _ = lz, mQ, mT, m0, np
	at = 0
	kp = m.G0
	b = kp - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	kq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[46])))
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dI == at {
		goto bu
	}
	ks = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, l1, dH)
	a = m.M
	J = ks
bv:
	if J == 0 {
		goto m
	}
	ku = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[47])))
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if dK == 0 {
		goto bw
	}
	kw = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, J, dJ)
	a = m.M
	au = kw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	if au != 0 {
		goto by
	}
	jN = J
	jO = 2283
bz:
	aX = 0
	jP = jN
	jQ = aX
	jR = jO
	jS = aX
	jT = aX
	jU = aX
	jV = aX
	jW = aX
bA:
	dy = 0
	ai = dy
	aj = dy
	ak = dy
	al = jP
	am = jQ
	an = jR
	ao = jS
	ap = jT
	aq = jU
	ar = jV
	as = jW
f:
	jX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jX {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jY
	if jY != 0 {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	r = ai
	s = aj
	t = ak
	D = am
	ab = an
	E = ao
	F = ap
	G = aq
	H = ar
	I = as
b:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j0 {
		goto n
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j1
	if j1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cb == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cc == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	kc = m.G1
	Fn5680(m, kc+84701, ab, kc+3791)
	a = m.M
	dG = 0
	if E == dG {
		cl = b
		cm = dG
		aG = D
		aH = F
		aI = G
		aJ = H
		aK = I
		goto t
	}
	cd = b
	ce = dG
	cf = D
	cg = E
	ch = F
	ci = G
	cj = H
	ck = I
bB:
	kd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kd {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ke
	if ke != 0 {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	cl = cd
	cm = ce
	aG = cf
	aH = ch
	aI = ci
	aJ = cj
	aK = ck
t:
	if aH == 0 {
		goto u
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kf {
		goto u
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kg
	if kg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kh {
		goto v
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ki
	if ki != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aJ == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	if aI == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aK == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	m.G0 = cl + 112
	return cm
bu:
	kt = m.Env.PyObject_GetAttr(m, l1, dH)
	a = m.M
	J = kt
	goto bv
c:
	jZ = 0
	r = aY
	s = jZ
	t = jZ
	D = aZ
	ab = a0
	E = a1
	F = a2
	G = a3
	H = a4
	I = a5
	goto b
z:
	dF = 0
	aY = dF
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
	a3 = dF
	a4 = dE
	a5 = dF
	goto c
a:
	dA = g
	dB = h
	dC = i
	dD = j
	dE = 0
	goto z
m:
	dz = 0
	g = dz
	h = 2283
	i = dz
	j = dz
	goto a
bw:
	kx = m.Env.PyObject_GetAttr(m, J, dJ)
	a = m.M
	au = kx
	goto bx
by:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	dN = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[48])))
	cn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[49])))
	kz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ky, cn, kz)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dO {
		aL = a6
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO + 1
	aL = a6
af:
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto ag
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	if au == aL {
		goto bD
	}
	kD = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[46])))
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if dW == 0 {
		goto bE
	}
	kF = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, l1, dV)
	a = m.M
	K = kF
bF:
	if K != 0 {
		goto bG
	}
	co = 0
	g = co
	h = 2284
	i = co
	j = co
	goto a
bC:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bH
	}
	kA = m.G22
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, dP, kB)
	a = m.M
	if kC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dQ = Fn5683(m, cn)
	a = m.M
	if dQ == 0 {
		goto m
	}
	aL = dQ
	goto af
g:
	f1 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[48])))
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[49])))
	lB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cF, lB)
	a = m.M
	if bh == 0 {
		goto bI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cG {
		bi = bh
		bS = cG
		goto ai
	}
	f2 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	bi = bh
	bS = f2
ai:
	if 1073741823 < bS {
		goto aj
	}
	f4 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aj:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f5
	if n != bi {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[50])))
	U = Fn5661(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	bT = 2294
	if U != 0 {
		goto bK
	}
	g = 0
	h = bT
	i = n
	j = f5
	goto a
bD:
	d1 = b + 68
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cp = kL
bL:
	av = *(*int32)(unsafe.Add(a, uint32(cp)))
	if av == 0 {
		goto bM
	}
	kM = m.G5
	if av != kM {
		goto bN
	}
bM:
	d2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if d2 != 0 {
		cp = d2
		goto bL
	}
	cq = 0
	aM = cq
	L = cq
	N = cq
bO:
	d5 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[48])))
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[51])))
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cs, kP)
	a = m.M
	if a7 == 0 {
		goto bP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d6 {
		O = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d6 + 1
	O = a7
ak:
	kT = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[52])))
	kU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if ea == 0 {
		goto bQ
	}
	kV = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, O, d9)
	a = m.M
	x = kV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		ae = O
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto al
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	kX = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[53])))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ee == 0 {
		goto bS
	}
	kZ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, ed)
	a = m.M
	u = kZ
bT:
	if u == 0 {
		goto A
	}
	k1 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[54])))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if eg == 0 {
		goto bU
	}
	k3 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, l0, ef)
	a = m.M
	P = k3
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		ae = u
		goto d
	}
	k5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[55])))
	k6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if ei == 0 {
		goto bW
	}
	k7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, P, eh)
	a = m.M
	Q = k7
bX:
	if Q == 0 {
		ae = u
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ej {
		goto am
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ek
	if ek != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	k9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	la = m.G12
	if k9 == la {
		goto bY
	}
	a8 = x
	ep = d1
	y = 0
	eq = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	lb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		goto b0
	}
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = er + 1
b1:
	es = m.Env.PyObject_Vectorcall(m, a8, ep, eq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es
	if y == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	ex = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aq:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eD
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if es == eD {
		goto b2
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eE
	if L == eE {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if aM == 0 {
		goto D
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		goto D
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eI
	if eI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	if N == 0 {
		n = ad
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		n = ad
		goto g
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		n = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = ad
	goto g
bE:
	kG = m.Env.PyObject_GetAttr(m, l1, dV)
	a = m.M
	K = kG
	goto bF
bG:
	kH = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[47])))
	kI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if dY == 0 {
		goto b3
	}
	kJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, K, dX)
	a = m.M
	bF = kJ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF != 0 {
		goto b5
	}
	jN = K
	jO = 2284
	goto bz
b3:
	kK = m.Env.PyObject_GetAttr(m, K, dX)
	a = m.M
	bF = kK
	goto b4
b5:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n = bF
	goto g
bN:
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d3 + 1
b6:
	cr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d4 + 1
b7:
	kN = m.Env.PyException_GetTraceback(m, av)
	a = m.M
	aM = av
	L = cr
	N = kN
	goto bO
h:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eT {
		goto E
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eU
	if eU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eV
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bJ == eV {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	lc = m.G11
	bK = 2290
	if eZ == eY {
		aP = bK
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(lc)))
	if aw == af {
		goto G
	}
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ld)+84))
	if e0&67108864 == 0 {
		goto b8
	}
	le = Fn5989(m, aw, af)
	a = m.M
	cx = le
as:
	if cx == 0 {
		aP = bK
		goto j
	}
G:
	e5 = m.G1
	Fn5680(m, e5+84701, 2290, e5+3791)
	a = m.M
	Fn5990(m, bG, b+108, b+104, b+100)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e6 + 1
b9:
	e7 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[48])))
	cy = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[57])))
	ln = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, cy, ln)
	a = m.M
	if a9 == 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		R = a9
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8 + 1
	R = a9
at:
	lr = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[58])))
	ls = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fc == 0 {
		goto cb
	}
	lt = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, R, fb)
	a = m.M
	S = lt
cc:
	if S == 0 {
		z = R
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	lv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lw = m.G12
	if lv == lw {
		goto cd
	}
	ba = S
	aN = 0
	fj = -2147483647
	fk = d1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bb = Fn5667(m, ba, fk, fj)
	a = m.M
	if aN == 0 {
		goto H
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto H
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
av:
	bc = 0
	if bb == bc {
		z = bc
		goto e
	}
	fp = 0
	Fn5715(m, bb, fp, fp, ax)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		z = bc
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		z = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	z = bc
e:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	if z == bL {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fs {
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ft
	if ft != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	T = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if T == fv {
		goto cf
	}
	lx = m.G5
	if T != lx {
		goto cg
	}
cf:
	fw = 0
	if T == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fB = 0
	bf = fB
	fC = fw
	bg = fB
ch:
	Fn5990(m, bd, b+96, b+92, b+88)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fC
	if bM == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
K:
	if bg == 0 {
		goto L
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto L
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
L:
	if bf == 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fK {
		goto M
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fL
	if fL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bO == 0 {
		goto ax
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ly == aO {
		goto ax
	}
	lz = m.Env.PyException_SetTraceback(m, bO, aO)
	a = m.M
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = bO
	if bP == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
N:
	if bN == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
O:
	if aO == 0 {
		goto P
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		goto P
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR
	if fR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	aP = 2292
j:
	fS = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aM
	if bQ == 0 {
		goto Q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Q:
	if L == 0 {
		goto R
	}
	fV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fV {
		goto R
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fW
	if fW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	cE = 0
	if N == cE {
		goto S
	}
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fX {
		goto S
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fY
	if fY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	fZ = 0
	g = fZ
	h = aP
	i = cE
	j = fZ
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
bP:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto ci
	}
	kQ = m.G22
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, d7, kR)
	a = m.M
	if kS == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	d8 = Fn5683(m, cs)
	a = m.M
	if d8 == 0 {
		goto A
	}
	O = d8
	goto ak
bQ:
	kW = m.Env.PyObject_GetAttr(m, O, d9)
	a = m.M
	x = kW
	goto bR
b2:
	if ad == 0 {
		goto T
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
bS:
	k0 = m.Env.PyObject_GetAttr(m, l1, ed)
	a = m.M
	u = k0
	goto bT
bU:
	k4 = m.Env.PyObject_GetAttr(m, l0, ef)
	a = m.M
	P = k4
	goto bV
bW:
	k8 = m.Env.PyObject_GetAttr(m, P, eh)
	a = m.M
	Q = k8
	goto bX
bY:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = em + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	a8 = bH
	ep = b + 64
	y = ct
	eq = 2
	goto bZ
b0:
	if y == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eN {
		ae = u
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eO
	if eO != 0 {
		ae = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ae = u
	goto d
b8:
	lf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if -1 < lg {
		goto k
	}
	if -1 < e0 {
		goto k
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if lh&1073741824 == 0 {
		goto k
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if li&64 == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if cu == 0 {
		goto cl
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if e1 < 1 {
		aP = bK
		goto j
	}
	e2 = e1
	cv = cu + 16
cm:
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if lj == af {
		goto G
	}
	e3 = e2 + -1
	if e3 == 0 {
		aP = bK
		goto j
	}
	e2 = e3
	cv = cv + 4
	goto cm
k:
	ll = m.Env.PyErr_GivenExceptionMatches(m, aw, af)
	a = m.M
	cx = ll
	goto as
cl:
	cw = aw
cn:
	if cw == 0 {
		goto co
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if e4 != af {
		cw = e4
		goto cn
	}
	goto G
co:
	lk = m.G24
	cx = base.B2i32(af == lk)
	goto as
ca:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto az
	}
	lo = m.G22
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e9, lp)
	a = m.M
	if lq != 0 {
		goto cp
	}
	z = 0
	goto e
az:
	fa = Fn5683(m, cy)
	a = m.M
	if fa != 0 {
		R = fa
		goto at
	}
	z = 0
	goto e
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cb:
	lu = m.Env.PyObject_GetAttr(m, R, fb)
	a = m.M
	S = lu
	goto cc
cd:
	cz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ff {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ff + 1
cq:
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cr:
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ba = cz
	aN = cA
	fj = 2
	fk = b + 64
	goto ce
cg:
	cB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fz + 1
cs:
	be = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if be != 0 {
		goto ct
	}
	cC = 0
aB:
	bf = cC
	fC = T
	bg = cB
	goto ch
ct:
	fA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fA {
		cC = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fA + 1
	cC = be
	goto aB
S:
	f0 = 0
	g = f0
	h = aP
	i = cE
	j = f0
	goto a
i:
	jM = 0
	g = jM
	h = bE
	i = n
	j = jM
	goto a
bI:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aC
	}
	lC = m.G22
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, f3, lD)
	a = m.M
	if lE != 0 {
		goto cu
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	g = cH
	h = 2293
	i = n
	j = cH
	goto a
aC:
	bR = Fn5683(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	if bR != 0 {
		goto cv
	}
	bE = 2293
	goto i
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cv:
	lF = *(*int32)(unsafe.Add(a, uint32(bR)))
	bi = bR
	bS = lF
	goto ai
bJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gk
	gl = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[48])))
	cM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[59])))
	lN = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lM, cM, lN)
	a = m.M
	if bk == gk {
		goto cw
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gm {
		A = bk
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gm + 1
	A = bk
aD:
	lR = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[60])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gr == 0 {
		goto cx
	}
	lT = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	bW = lT
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	gs = 2300
	if bW != 0 {
		goto cz
	}
	hc = A
	hd = gs
	he = n
	hf = 0
cA:
	jH = hc
	jI = 0
	jJ = hd
	jK = he
	jL = hf
cB:
	bD = 0
	r = bD
	s = bD
	t = jH
	D = jI
	ab = jJ
	E = jK
	F = jL
	G = bD
	H = bD
	I = bD
	goto b
bK:
	lI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lJ = m.G12
	if lI == lJ {
		goto cC
	}
	cI = 0
	ga = b + 68
	bj = U
	gb = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lL
	ay = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[63])))
	if ay == 0 {
		bE = bT
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gc {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gc + 1
cE:
	aQ = m.Env.PyObject_Vectorcall(m, bj, ga, gb, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn5630(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gd {
		goto aE
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ge
	if ge != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	gf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gh
	if aQ == gh {
		bE = bT
		goto i
	}
	cK = 0
	Fn5715(m, aQ, cK, cK, cK)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aG:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	g = cL
	h = bT
	i = n
	j = cL
	goto a
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f6 + 1
cF:
	f7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f7 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aH
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	cI = bU
	ga = b + 64
	bj = bV
	gb = 2
	goto cD
aI:
	bE = 2300
	goto i
cw:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cH
	}
	lO = m.G22
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gn, lP)
	a = m.M
	if lQ == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gp = Fn5683(m, cM)
	a = m.M
	if gp == 0 {
		goto aI
	}
	A = gp
	goto aD
cx:
	lU = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	bW = lU
	goto cy
V:
	g = 0
	h = gP
	i = c
	j = dx
	goto a
cI:
	mh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[46])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mi)+76))
	if hh == 0 {
		goto cJ
	}
	mj = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l1, hg, bo)
	a = m.M
	hi = mj
cK:
	hj = 0
	if hi < hj {
		dx = hj
		goto V
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hk {
		goto aJ
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hl
	if hl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	hn = 0
	V = m.Env.PyObject_VectorcallMethod(m, mm, b+64, int32(-2147483646), hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if V != 0 {
		goto cM
	}
	g = 0
	h = 2304
	i = c
	j = hn
	goto a
cz:
	lV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lW = m.G12
	if lV == lW {
		goto cN
	}
	bl = A
	gx = b + 68
	gy = 0
	gz = -2147483646
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gy
	lX = Fn5667(m, bl, gx, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gE {
		goto aM
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gF
	if gF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c == 0 {
		bE = gs
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gG {
		goto aN
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gH
	if gH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gI
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[48])))
	cP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[65])))
	lZ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lY, cP, lZ)
	a = m.M
	if bm == gI {
		goto cP
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gK + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	az = bm
cR:
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[66])))
	l7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == 0 {
		goto cS
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, az, gN)
	a = m.M
	B = l8
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	gP = 2303
	cS = 0
	if B == cS {
		dx = cS
		goto V
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gQ {
		goto aO
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gR
	if gR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	ma = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[46])))
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gT == 0 {
		goto cU
	}
	mc = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l1, gS)
	a = m.M
	aA = mc
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		dx = cS
		goto V
	}
	me = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mf = m.G12
	if me == mf {
		goto cW
	}
	aB = 0
	bn = B
	gY = -2147483647
	gZ = b + 68
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	mg = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[67])))
	if aC == 0 {
		hb = aB
		goto cY
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g0 + 1
cZ:
	g1 = m.Env.PyObject_Vectorcall(m, bn, gZ, gY, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g1
	if aB == 0 {
		goto X
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto X
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g4 {
		goto aP
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g5
	if g5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g6 {
		goto aQ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g7
	if g7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ha
	if g1 != 0 {
		goto cI
	}
	hb = ha
cY:
	hc = hb
	hd = gP
	he = c
	hf = 0
	goto cA
cN:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	cN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gt {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gt + 1
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu + 1
c1:
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	bl = cN
	gx = b + 64
	gy = bX
	gz = 3
	goto cO
cP:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto aT
	}
	l3 = m.G22
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto c2
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	g = cQ
	h = 2303
	i = c
	j = cQ
	goto a
aT:
	cR = Fn5683(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if cR != 0 {
		az = cR
		goto cR
	}
	gM = 0
	g = gM
	h = 2303
	i = c
	j = gM
	goto a
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cS:
	l9 = m.Env.PyObject_GetAttr(m, az, gN)
	a = m.M
	B = l9
	goto cT
cU:
	md = m.Env.PyObject_GetAttr(m, l1, gS)
	a = m.M
	aA = md
	goto cV
cW:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gU + 1
c3:
	gV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	gW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	aB = cT
	bn = bZ
	gY = 2
	gZ = b + 64
	goto cX
cJ:
	mk = m.Env.PyObject_SetAttr(m, l1, hg, bo)
	a = m.M
	hi = mk
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hq + 1
c5:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	hs = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[48])))
	cU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[68])))
	mo = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mn, cU, mo)
	a = m.M
	if bp == hr {
		goto c6
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ht {
		v = bp
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ht + 1
	v = bp
aV:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hw {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hw + 1
c7:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	aR = m.Env.PyObject_VectorcallMethod(m, mt, b+64, int32(-2147483647), b0)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	cV = 2308
	if aR != 0 {
		goto c8
	}
	jH = v
	jI = b0
	jJ = cV
	jK = c
	jL = V
	goto cB
Y:
	g = 0
	h = dw
	i = c
	j = V
	goto a
aX:
	dw = 2308
	goto Y
c6:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto c9
	}
	mp = m.G22
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, hu, mq)
	a = m.M
	if mr == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	hv = Fn5683(m, cU)
	a = m.M
	if hv == 0 {
		goto aX
	}
	v = hv
	goto aV
c8:
	mu = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[70])))
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if hA == 0 {
		goto da
	}
	mw = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l1, hz)
	a = m.M
	aS = mw
db:
	if aS != 0 {
		goto dc
	}
	b1 = 0
	r = aR
	s = b1
	t = v
	D = b0
	ab = cV
	E = c
	F = V
	G = b1
	H = b1
	I = b1
	goto b
da:
	mx = m.Env.PyObject_GetAttr(m, l1, hz)
	a = m.M
	aS = mx
	goto db
dc:
	my = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mz = m.G12
	if my == mz {
		goto dd
	}
	hF = b + 68
	bq = v
	hG = 0
	hH = -2147483646
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG
	br = Fn5667(m, bq, hF, hH)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b3 == 0 {
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hI {
		goto Z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hJ
	if hJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aZ:
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a0:
	if br == 0 {
		dw = cV
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[71])))
	hQ = 0
	e = m.Env.PyObject_VectorcallMethod(m, mB, b+64, int32(-2147483645), hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if bs == hQ {
		goto aa
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto aa
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hT {
		goto a1
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hU
	if hU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	if e != 0 {
		goto df
	}
	dw = 2306
	goto Y
dd:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hB {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hB + 1
dg:
	hC = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hC {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hC + 1
dh:
	hD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hD {
		goto a2
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hE
	if hE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a2:
	hF = b + 64
	bq = cW
	hG = b2
	hH = 3
	goto de
df:
	hV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hV {
		goto a3
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hW
	if hW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[72])))
	W = Fn5661(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	C = 2311
	if W == b4 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mE = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[46])))
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if hY == 0 {
		goto di
	}
	mG = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l1, hX)
	a = m.M
	aT = mG
dj:
	if aT == 0 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mJ = m.G12
	if mI == mJ {
		goto dk
	}
	h3 = -2147483647
	bt = W
	h4 = b + 68
	cY = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	l = Fn5667(m, bt, h4, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	Fn5630(m, cY)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a4
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a5:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	if l == bu {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mK = m.G13
	if h9 == mK {
		goto dm
	}
	mL = m.G14
	if h9 != mL {
		goto dn
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ia != 2 {
		bw = ia
		goto a6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		id = ib
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ic + 1
	mM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	id = mM
do:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	cZ = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ie <= 1073741823 {
		il = ie
		im = bv
		c2 = cZ
		goto a7
	}
	by = bv
	bz = cZ
a8:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < in {
		d = by
		f = bz
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = io
	if io == 0 {
		iA = l
		iB = by
		iC = bz
		goto a9
	}
	d = by
	f = bz
l:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iD
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k != 0 {
		goto dp
	}
	iE = 0
	aY = iE
	aZ = d
	a0 = 2312
	a1 = c
	a2 = e
	a3 = iE
	a4 = f
	a5 = iD
	goto c
di:
	mH = m.Env.PyObject_GetAttr(m, l1, hX)
	a = m.M
	aT = mH
	goto dj
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hZ {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hZ + 1
dq:
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h0 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	h3 = 2
	bt = b5
	h4 = b + 64
	cY = cX
	goto dl
ab:
	jG = 0
	r = jG
	s = dt
	t = jG
	D = d
	ab = du
	E = c
	F = e
	G = k
	H = f
	I = dv
	goto b
bb:
	aY = i4
	aZ = d
	a0 = 2318
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = 0
	goto c
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cd = b
	ce = jC
	cf = d
	cg = c
	ch = e
	ci = k
	cj = f
	ck = w
	goto bB
bc:
	ds = 0
	if dp == ds {
		r = dn
		s = do
		t = ds
		D = d
		ab = dq
		E = c
		F = e
		G = k
		H = f
		I = dr
		goto b
	}
	ai = dn
	aj = do
	ak = ds
	al = dp
	am = d
	an = dq
	ao = c
	ap = e
	aq = k
	ar = f
	as = dr
	goto f
dt:
	i0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i0 {
		goto bd
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i1
	if i1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	nt = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[46])))
	nu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if i3 == 0 {
		goto du
	}
	nv = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l1, i2)
	a = m.M
	Y = nv
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	i4 = 0
	if Y == i4 {
		goto bb
	}
	nx = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[73])))
	ny = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if i6 == 0 {
		goto dw
	}
	nz = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Y, i5)
	a = m.M
	w = nz
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w == 0 {
		goto bb
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i7 {
		goto be
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i8
	if i8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dk
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[74])))
	ah = Fn5661(m, nC)
	a = m.M
	if ah != 0 {
		goto dy
	}
	aY = dk
	aZ = d
	a0 = 2320
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = w
	goto c
ac:
	iZ = 0
	r = iZ
	s = de
	t = df
	D = dg
	ab = dh
	E = c
	F = e
	G = di
	H = dj
	I = iZ
	goto b
a9:
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
	d = iB
	f = iC
	goto l
dn:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p == 0 {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ip {
		goto bf
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iq
	if iq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c3
	mU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	aU = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	if aU == c3 {
		ir = c3
		goto dz
	}
	bA = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bA != 0 {
		goto dA
	}
	ir = 1
dz:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bg:
	c5 = 0
	mV = Fn5898(m)
	a = m.M
	if mV == c5 {
		goto dB
	}
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
a7:
	*(*int32)(unsafe.Add(a, uint32(c2))) = il + 1
	by = im
	bz = c2
	goto a8
dC:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	ij = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ij {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ij + 1
dD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= ik {
		by = bx
		bz = c1
		goto a8
	}
	il = ik
	im = bx
	c2 = c1
	goto a7
a6:
	if bw < 3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mN = m.G1
	mO = m.G9
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, mN+124482, b+16)
	a = m.M
	g = bu
	h = C
	i = c
	j = e
	goto a
dm:
	ig = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ig == 2 {
		goto dC
	}
	bw = ig
	goto a6
dE:
	c0 = 0
	if bw < c0 {
		g = c0
		h = C
		i = c
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	ih = m.G1
	if bw == 1 {
		goto dF
	}
	ii = 27538
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ih + ii
	mR = m.G9
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, ih+52812, b+32)
	a = m.M
	g = c0
	h = C
	i = c
	j = e
	goto a
dF:
	ii = 124857
	goto dG
dH:
	iz = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iz
	if iz != 0 {
		d = aU
		f = bA
		goto l
	}
	iA = p
	iB = aU
	iC = bA
	goto a9
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	ix = m.G1
	if aU != 0 {
		goto dI
	}
	iy = 27538
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ix + iy
	mY = m.G9
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, ix+52812, b+48)
	a = m.M
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
dA:
	iu = 0
	mW = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	mX = Fn5901(m, mW, 2)
	a = m.M
	if !(iu <= mX) {
		iv = 0
		de = p
		df = bA
		dg = iv
		dh = C
		di = iv
		dj = iu
		goto ac
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if iw <= 1073741823 {
		goto dH
	}
	d = aU
	f = bA
	goto l
dI:
	iy = 124857
	goto dJ
dp:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[75])))
	ag = Fn5661(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	c7 = 2313
	if ag == 0 {
		aY = 0
		aZ = d
		a0 = c7
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		aY = 0
		aZ = d
		a0 = 2315
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	c8 = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[76])))
	m5 = m.G18
	m6 = m.Env.PyDict_SetItem(m, o, m4, m5)
	a = m.M
	if !(c8 <= m6) {
		c9 = 0
		ai = c8
		aj = c9
		ak = c9
		al = o
		am = d
		an = 2315
		ao = c
		ap = e
		aq = k
		ar = f
		as = c9
		goto f
	}
	m7 = m.G18
	if d == m7 {
		goto bh
	}
	m8 = m.G17
	if d == m8 {
		goto bh
	}
	m9 = m.G5
	if d != m9 {
		goto dK
	}
bh:
	na = m.G18
	iH = base.B2i32(d == na)
dL:
	if iH == 0 {
		goto dM
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		X = d
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iI + 1
	X = d
bi:
	nb = m.G5
	if X != nb {
		goto dN
	}
	nc = m.G1
	nd = m.G15
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+62359)
	a = m.M
	nf = m.G5
	iK = 0
	ai = c8
	aj = o
	ak = iK
	al = nf
	am = d
	an = 2315
	ao = c
	ap = e
	aq = k
	ar = f
	as = iK
	goto f
dK:
	iF = 0
	iG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iF <= iG {
		iH = iG
		goto dL
	}
	dt = o
	du = 2315
	dv = iF
	goto ab
dM:
	iJ = m.Env.PyDict_New(m)
	a = m.M
	if iJ != 0 {
		X = iJ
		goto bi
	}
	dt = o
	du = 2315
	dv = 0
	goto ab
dN:
	ng = m.Env.PyDict_Update(m, o, X)
	a = m.M
	if -1 < ng {
		goto dO
	}
	iL = 0
	nh = m.G4
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_ExceptionMatches(m, ni)
	a = m.M
	if nj == iL {
		goto dP
	}
	nk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nl
	nm = m.G1
	nn = m.G15
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, nm+55268, b)
	a = m.M
dP:
	dn = iL
	do = o
	dp = X
	dq = 2315
	dr = 0
	goto bc
dO:
	iM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iM {
		goto bj
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iN
	if iN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bj:
	nq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nr = m.G12
	if nq == nr {
		goto dQ
	}
	b6 = b + 64 | 4
	aV = 0
	b7 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	ns = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[77])))
	if aD == 0 {
		de = o
		df = aV
		dg = d
		dh = c7
		di = k
		dj = f
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS + 1
dR:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = m.Env.PyObject_Vectorcall(m, b8, b6, b7, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	Fn5630(m, aV)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iT {
		goto bk
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iU
	if iU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bl
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bl:
	iX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iX {
		goto bm
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iY
	if iY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bm:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if bC != 0 {
		goto dt
	}
	de = dd
	df = dd
	dg = d
	dh = c7
	di = k
	dj = f
	goto ac
dQ:
	da = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iO {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iO + 1
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	db = 2
	dc = b + 64
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iQ {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iR
	if iR != 0 {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b6 = dc
	aV = bB
	b7 = db
	goto ad
du:
	nw = m.Env.PyObject_GetAttr(m, l1, i2)
	a = m.M
	Y = nw
	goto dv
dw:
	nA = m.Env.PyObject_GetAttr(m, Y, i5)
	a = m.M
	w = nA
	goto dx
dy:
	nD = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[78])))
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ja == 0 {
		goto dU
	}
	nF = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, ah, i9)
	a = m.M
	q = nF
dV:
	if q != 0 {
		goto dW
	}
	jP = ah
	jQ = d
	jR = 2320
	jS = c
	jT = e
	jU = k
	jV = f
	jW = w
	goto bA
dU:
	nG = m.Env.PyObject_GetAttr(m, ah, i9)
	a = m.M
	q = nG
	goto dV
dW:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto bn
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	nH = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[70])))
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	je = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if je == 0 {
		goto dX
	}
	nJ = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l1, jd)
	a = m.M
	Z = nJ
dY:
	if Z != 0 {
		goto dZ
	}
	dt = q
	du = 2321
	dv = w
	goto ab
dX:
	nK = m.Env.PyObject_GetAttr(m, l1, jd)
	a = m.M
	Z = nK
	goto dY
dZ:
	nL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[46])))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if jg == 0 {
		goto d0
	}
	nN = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, l1, jf)
	a = m.M
	aa = nN
d1:
	jh = 2323
	if aa != 0 {
		goto d2
	}
	ai = 0
	aj = q
	ak = 0
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d0:
	nO = m.Env.PyObject_GetAttr(m, l1, jf)
	a = m.M
	aa = nO
	goto d1
d2:
	nP = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[79])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if jj == 0 {
		goto d3
	}
	nR = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aa, ji)
	a = m.M
	aE = nR
d4:
	if aE != 0 {
		goto d5
	}
	ai = 0
	aj = q
	ak = aa
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d3:
	nS = m.Env.PyObject_GetAttr(m, aa, ji)
	a = m.M
	aE = nS
	goto d4
d5:
	jk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jk {
		goto bo
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jl
	if jl != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	nT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nU = m.G12
	if nT == nU {
		goto d6
	}
	jq = b + 64 | 4
	aW = q
	jr = 0
	js = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jr
	nV = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[80])))
	if aF == 0 {
		jD = aE
		jE = aW
		jF = Z
		goto d8
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jt {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jt + 1
d9:
	nW = m.Env.PyObject_Vectorcall(m, aW, jq, js, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5630(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ju {
		goto bp
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jv
	if jv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	jw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bq:
	jy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jy {
		goto br
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jz
	if jz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	jA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jA {
		goto bs
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jB
	if jB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jC != 0 {
		goto ds
	}
	dm = 0
	jD = dm
	jE = dm
	jF = dm
d8:
	dn = jD
	do = jE
	dp = jF
	dq = 2320
	dr = w
	goto bc
d6:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jm {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm + 1
ea:
	jn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jn {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jn + 1
eb:
	jo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jo {
		goto bt
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jp
	if jp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	jq = b + 64
	aW = dl
	jr = b9
	js = 2
	goto d7
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n1 = *(*int64)(unsafe.Add(a, uint32(ke)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ + 51427
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ + 124857
	kn = m.G15
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, bJ+124398, b+48)
	a = m.M
e:
	kc = m.G1
	Fn9125(m, kc+51409, 1358, kc+2093)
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
	Fn9125(m, jV+51409, ar, jV+2093)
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
	kD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[82])))
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[83])))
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
	kJ = m.G26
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[84])))
	U = Fn9114(m, kT)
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
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[83])))
	o = Fn9114(m, kV)
	a = m.M
	if o == 0 {
		goto az
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kW = m.G27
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
	k9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	lb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ax = Fn9193(m, b+152, 3, lb+34, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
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
	kw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[82])))
	cu = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[87])))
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
	kC = m.G12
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
	bM = Fn9118(m, aT, es, et)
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
	kq = m.G22
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eh, kr)
	a = m.M
	if ks == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	cs = Fn9128(m, cr)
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
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[82])))
	cr = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[88])))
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
	kg = Fn9182(m, l3, l1+l2<<2, b+112, b+108, l2, cp, kf+51427)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 51427
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH + 124857
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bH+124398, b+80)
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
	ky = m.G22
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
	cv = Fn9128(m, cu)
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
	kF = m.G22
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
	cx = Fn9128(m, cw)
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
	Fn9194(m, aM, cj)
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
	kP = Fn9197(m, kO)
	a = m.M
	cF = kP
	goto aO
bR:
	kM = m.G10
	if eH != kM {
		goto av
	}
	kN = Fn9307(m, k, r)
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[89])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[90])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[82])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[84])))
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
	kX = m.G26
	if cG != kX {
		goto cp
	}
	kY = m.G26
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
	k1 = m.G10
	if cG == k1 {
		k2 = m.G10
		k3 = *(*int32)(unsafe.Add(a, uint32(k2)+44))
		k4 = m.T0[k3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bP = k4
		goto aQ
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[91])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[92])))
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
	lg = m.G12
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
	li = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	aA = Fn9118(m, ac, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9103(m, a1)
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
	Fn9194(m, aA, bT)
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
	lt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[82])))
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[95])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[96])))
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
	lq = m.G22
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
	cL = Fn9128(m, cK)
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
	lv = m.G22
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_GivenExceptionMatches(m, fv, lw)
	a = m.M
	if lx == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fw = Fn9128(m, cM)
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
	lD = m.G12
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
	c = Fn9118(m, a4, fF, fG)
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
	lG = m.G18
	if c == lG {
		goto a0
	}
	lH = m.G17
	if c == lH {
		goto a0
	}
	lI = m.G5
	if c != lI {
		goto cF
	}
a0:
	lJ = m.G18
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[97])))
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
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[98])))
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
	lP = m.G13
	if fV == lP {
		goto cO
	}
	lQ = m.G14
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
	mm = m.G18
	if s == mm {
		goto a7
	}
	mn = m.G17
	if s == mn {
		goto a7
	}
	mo = m.G5
	if s != mo {
		goto cT
	}
a7:
	mp = m.G18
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
	cZ = l9 + 27538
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
	mg = Fn9195(m)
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
	mi = m.G9
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, mh+52812, b+32)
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
	lU = m.G9
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_Format(m, lV, lT+124482, b)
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
	f4 = 27538
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f3 + f4
	lZ = m.G9
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, f3+52812, b+16)
	a = m.M
	l6 = m.G5
	C = c
	D = l6
	E = cP
	F = ad
	goto b
c1:
	f4 = 124857
	goto c2
cW:
	cW = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	ma = m.G1
	if cW == 0 {
		cY = 1
		cZ = ma + 124857
		goto bc
	}
	mb = m.G1
	cX = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if cX == 0 {
		cY = 2
		cZ = mb + 27538
		goto bc
	}
	gg = 0
	mc = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	md = Fn9196(m, mc, 3)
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
	mA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[82])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[88])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[99])))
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
	mK = m.G12
	if mJ == mK {
		goto dc
	}
	bc = x
	y = 0
	gR = b + 116
	gS = -2147483647
dd:
	mL = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	mM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[100])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[101])))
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
	Fn9277(m, bp, b+148, b+144, b+140)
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
	u = Fn9278(m, aj, ij, ij)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[82])))
	db = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[88])))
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
	hq = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[102])))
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
	mC = m.G22
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, gI, mD)
	a = m.M
	if mE != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto h
bo:
	c8 = Fn9128(m, c7)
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
	mS = m.G22
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, ho, mT)
	a = m.M
	if mU == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	hp = Fn9128(m, db)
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
	m5 = m.G24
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
	nb = m.G24
	if aG == nb {
		bf = b0
		goto m
	}
	goto l
dD:
	hR = m.G1
	Fn9125(m, hR+51409, 1405, hR+2093)
	a = m.M
	Fn9277(m, ag, b+164, b+172, b+168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hS + 1
dP:
	hT = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[82])))
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[84])))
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
	nh = m.G22
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_GivenExceptionMatches(m, hV, ni)
	a = m.M
	if nj == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	hW = Fn9128(m, dm)
	a = m.M
	if hW == 0 {
		goto bl
	}
	n = hW
	goto bw
dR:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nk = m.G62
	if aH == nk {
		goto r
	}
	nl = m.G63
	if aH == nl {
		goto r
	}
	nm = m.G28
	if aH == nm {
		goto r
	}
	nn = m.G58
	if aH == nn {
		goto r
	}
	no = m.G22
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
	h0 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[103])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[104])))
	if nu == h5 {
		goto by
	}
	nv = m.G5
	if t != nv {
		goto by
	}
	h6 = 0
	nw = m.G57
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	Fn9194(m, nx, h6)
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
	nz = m.G18
	if g == nz {
		goto bA
	}
	nA = m.G17
	if g == nA {
		goto bA
	}
	nB = m.G5
	if g != nB {
		goto dW
	}
bA:
	nC = m.G18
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
	ib = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[105])))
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
	nI = m.G27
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
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[92])))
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
	nO = m.G12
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
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	bl = Fn9118(m, bk, iy, ix)
	a = m.M
	Fn9103(m, du)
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
	Fn9194(m, bl, z)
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
	nU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[92])))
	nV = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[106])))
	nW = m.Env.PyDict_SetItem(m, ak, nU, nV)
	a = m.M
	if !(jh <= nW) {
		dP = ak
		dQ = jh
		dR = 1393
		goto K
	}
	nX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nY = m.G12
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
	nZ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n0
	aM = Fn9118(m, bu, jn, jo)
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
func Fn9806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cg, b, aB, I, aC, ae, aD, af, aE, ag, aF, ch, ci, ah, aG int32
	var ai, aH, aj, aI, J, cj, ck, cl, cm, cn, aJ, aK, ak, al, co, am int32
	var an, u, v, cp, cq, cr, cs, aL, aM, d, ct, ao, cu, y, aN, aO int32
	var cv, cw, cx, aP, g, cy, aQ, cz, aR, cA, cB, c, aS, aT, cC, aU int32
	var cD, aV, cE, cF, e, z, aW, cG, ap, cH, A, aX, aY, cI, cJ, cK int32
	var aZ, h, cL, a0, cM, a1, cN, cO, f, aq, a2, a3, cP, a4, cQ, a5 int32
	var cR, cS, i, a6, cT, a7, cU, a8, cV, cW, j, cX, a9, cY, ba, cZ int32
	var c0, k, ar, as, c1, c2, at, au, bb, bc, bd, be, w, l, bf, bg int32
	var c3, n, bh, B, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var c4, c5, av, aw, bu, bv, bw, bx, by, x, bz, C, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, ax, ay, bJ, bK, bL, bM, bN, az, D, K, L int32
	var N, O, P, Q, bO, bP, R, S, T, U, V, W, bQ, bR, o, p int32
	var q, r, s, t, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, E, b2 int32
	var F, X, b3, b4, Y, b5, b6, Z, b7, b8, G, aa, c6, c7, c8, ab int32
	var b9, ca, ac, cb, cc, ad, cd, ce, cf, H int32
	var c9, da int64
	_, _ = cl, c8
	aA = 0
	cg = m.G0
	b = cg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	if l3 == aA {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto s
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27538
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+124398, b)
	a = m.M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	cf = m.G1
	Fn9626(m, cf+108312, 1983, cf+2429)
	a = m.M
	H = 0
d:
	m.G0 = b + 96
	return H
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aa+124398, b+32)
	a = m.M
	goto b
S:
	G = v + 2
	goto a
T:
	G = v + 3
	goto a
U:
	G = l2 + al
	goto a
e:
	aM = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[109])))
	ao = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[110])))
	cu = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ao, cu)
	a = m.M
	if y == 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	g = y
v:
	cy = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[111])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aR == 0 {
		goto W
	}
	cA = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	c = cA
X:
	if c != 0 {
		goto Y
	}
	ax = g
	ay = 1985
w:
	bJ = 0
	bK = ax
	bL = bJ
	bM = bJ
	bN = ay
Z:
	az = 0
	D = bK
	K = bL
	L = az
	N = bM
	O = az
	P = bN
	Q = az
x:
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if c == 0 {
		o = K
		p = L
		q = N
		r = O
		s = P
		t = Q
		goto i
	}
	R = K
	S = L
	T = N
	U = O
	V = P
	W = Q
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		o = R
		p = S
		q = T
		r = U
		s = V
		t = W
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		o = R
		p = S
		q = T
		r = U
		s = V
		t = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = S
	q = T
	r = U
	s = V
	t = W
i:
	if q == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if t == 0 {
		E = s
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		E = s
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		E = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	E = s
f:
	b2 = m.G1
	Fn9626(m, b2+108312, E, b2+2429)
	a = m.M
	F = 0
ab:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		H = F
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		H = F
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		H = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = F
	goto d
z:
	aJ = 3
	aK = l2 & aJ
	if aK == aJ {
		an = l2
		goto ac
	}
	ak = b + 64 + l2<<2
	al = 0
ad:
	co = *(*int32)(unsafe.Add(a, uint32(ak)))
	if co == 0 {
		goto U
	}
	am = al + 1
	if aK^am != 3 {
		ak = ak + 4
		al = am
		goto ad
	}
	an = l2 + am
ac:
	if uint32(l2) < 3 {
		goto e
	}
	u = b + 64 + an<<2
	v = an
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if cp == 0 {
		G = v
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cq != 0 {
		goto af
	}
	G = v + 1
	goto a
P:
	cm = m.G1
	cn = Fn9730(m, l3, aC, b+80, b+64, l2, I, cm+109564)
	a = m.M
	if cn < 0 {
		goto b
	}
	goto z
s:
	if l2 != 3 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto e
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ch = m.G1
	ci = Fn9730(m, l3, aC, b+80, b+64, l2, I, ch+109564)
	a = m.M
	if ci < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto z
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto t
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto u
af:
	cr = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cr == 0 {
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cs == 0 {
		goto T
	}
	aL = v + 4
	if aL != 3 {
		u = u + 16
		v = aL
		goto ae
	}
	goto e
A:
	ax = e
	ay = 1987
	goto w
p:
	E = 1985
	goto f
V:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto am
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aO, cw)
	a = m.M
	if cx == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aP = Fn9629(m, ao)
	a = m.M
	if aP == 0 {
		goto p
	}
	g = aP
	goto v
W:
	cB = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	c = cB
	goto X
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cC = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[112])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aV == 0 {
		goto an
	}
	cE = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	e = cE
ao:
	if e != 0 {
		goto ap
	}
	z = 0
	R = z
	S = z
	T = z
	U = z
	V = 1986
	W = z
	goto aa
an:
	cF = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	e = cF
	goto ao
ap:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
	ap = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ap, cH)
	a = m.M
	if A == 0 {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		h = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	h = A
C:
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[113])))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a1 == 0 {
		goto ar
	}
	cN = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, h, a0)
	a = m.M
	f = cN
as:
	aq = 1987
	if f != 0 {
		goto at
	}
	bK = e
	bL = h
	bM = 0
	bN = aq
	goto Z
aq:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto au
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aY, cJ)
	a = m.M
	if cK == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aZ = Fn9629(m, ap)
	a = m.M
	if aZ == 0 {
		goto A
	}
	h = aZ
	goto C
ar:
	cO = m.Env.PyObject_GetAttr(m, h, a0)
	a = m.M
	f = cO
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[114])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a5 == 0 {
		goto av
	}
	cR = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	i = cR
aw:
	if i != 0 {
		goto ax
	}
	a6 = 0
	ar = a6
	as = a6
E:
	D = e
	K = ar
	L = f
	N = 0
	O = as
	P = 1988
	Q = 0
	goto x
av:
	cS = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	i = cS
	goto aw
ay:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c2 = m.G12
	if c1 == c2 {
		goto az
	}
	w = f
	l = 0
	bf = b + 80 | 4
	bg = -2147483648
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c3 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[115])))
	if n == 0 {
		D = e
		K = i
		L = w
		N = l
		O = j
		P = aq
		Q = k
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
aB:
	B = m.Env.PyObject_Vectorcall(m, w, bf, bg, n)
	a = m.M
	if l == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	if B == 0 {
		ax = e
		ay = aq
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G12
	if c4 == c5 {
		goto aC
	}
	by = b + 84
	x = 0
	bz = -2147483646
	C = c
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bA = Fn9612(m, C, by, bz)
	a = m.M
	if x == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if bA != 0 {
		F = bA
		goto ab
	}
	goto p
ax:
	cT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[116])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a8 == 0 {
		goto aE
	}
	cV = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	j = cV
aF:
	if j != 0 {
		goto aG
	}
	ar = i
	as = 0
	goto E
aE:
	cW = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	j = cW
	goto aF
aG:
	cX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[117])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if ba == 0 {
		goto aH
	}
	cZ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	k = cZ
aI:
	if k != 0 {
		goto ay
	}
	ar = i
	as = j
	goto E
aH:
	c0 = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	k = c0
	goto aI
az:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bb + 1
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bc + 1
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	w = at
	l = au
	bf = b + 80
	bg = 1
	goto aA
aC:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu + 1
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bv + 1
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	by = b + 80
	x = aw
	bz = 3
	C = av
	goto aD
}
func Fn11145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, jt, b, i, ju, ds, jv, dt, jw, jx, W, jy, du, jz, dv, jA int32
	var jB, A, dw, dx, jC, jD, jE, jF, dy, dz, dA, dB, dC, cE, dD, jG int32
	var cF, jH, bm, dE, dF, jI, jJ, jK, dG, cG, v, dH, dI, jL, cH, jM int32
	var bn, dJ, dK, jN, jO, jP, dL, cI, aI, jQ, dM, jR, dN, jS, jT, n int32
	var aJ, dO, dP, dQ, jU, dR, jV, jW, jX, dS, jY, jZ, dT, j0, j1, dU int32
	var dV, cJ, ad, dW, dX, dY, j2, j3, cK, cL, dZ, d0, j4, ae, a3, bQ int32
	var cM, d1, d2, bR, af, ag, j5, j6, ah, d3, d4, cN, d5, d6, d7, d8 int32
	var j7, j8, a4, d9, ea, eb, j9, ec, ed, cO, ee, ef, bS, bT, eg, eh int32
	var aK, bo, ei, ej, F, G, H, aL, aM, ka, ek, kb, el, kc, kd, bp int32
	var em, en, o, eo, ke, ep, kf, eq, kg, kh, X, er, es, ki, et, kj int32
	var eu, kk, kl, aN, ev, ew, ex, km, kn, e, ey, ez, eA, eB, eC, ko int32
	var kp, kq, kr, eD, eE, eF, ks, kt, ku, kv, kw, kx, ky, eG, eH, eI int32
	var eJ, eK, eL, kz, eM, bU, kA, kB, kC, kD, kE, kF, eN, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, eO, eP, j, eQ, kP, eR, kQ, eS, kR, kS int32
	var p, cP, cQ, kT, eT, kU, kV, kW, eU, kX, kY, eV, kZ, k0, eW, eX int32
	var cR, ai, cS, eY, eZ, k1, k2, cT, cU, e0, e1, k3, aj, a5, w, cV int32
	var e2, e3, ak, aO, aP, aQ, g, aR, aS, I, al, am, B, C, k4, k5 int32
	var c, e4, e5, k6, e6, k7, e7, e8, k8, e9, k9, fa, la, lb, Y, a6 int32
	var lc, ld, fb, le, fc, lf, lg, Z, lh, fd, fe, ff, li, lj, fg, lk int32
	var ll, lm, D, ln, fh, fi, fj, lo, lp, fk, fl, fm, fn, cW, lq, lr int32
	var fo, ls, lt, bV, cX, bW, fp, bX, bq, aa, aT, an, lu, lv, fq, lw int32
	var cY, fr, cZ, fs, c0, ft, bY, c1, fu, lx, ly, lz, lA, fv, lB, fw int32
	var fx, aU, fy, fz, fA, fB, lC, a7, lD, lE, fC, a8, fD, fE, lF, lG int32
	var fF, lH, fG, lI, lJ, c2, fH, fI, fJ, fK, fL, d, h, fM, lK, lL int32
	var l, fN, fO, fP, fQ, lM, lN, fR, fS, bZ, fT, lO, fU, c3, fV, fW int32
	var br, lP, lQ, lR, lS, fX, fY, lT, lU, lV, bs, fZ, c4, f0, bt, f1 int32
	var x, f2, f3, c5, lW, c6, a9, f4, f5, f6, f7, lX, f8, f9, lY, lZ int32
	var l2, l3, l4, ga, gb, gc, gd, ge, gf, gg, gh, bu, k, gi, gj, gk int32
	var gl, r, gm, gn, l5, l6, l7, l8, gp, gq, gr, gs, gt, gu, l9, gv int32
	var ma, mb, s, gw, gx, mc, gy, gz, md, me, mf, mg, gA, mh, bv, mi int32
	var c7, aV, mj, gB, c8, gC, c9, gD, mk, aW, t, y, ml, gE, mm, gF int32
	var mn, mo, q, gG, mp, gH, mq, gI, mr, ms, ba, mt, mu, bb, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, b0, gZ int32
	var g0, g1, g2, g3, b1, g4, g5, g6, b2, g7, g8, g9, ha, mv, b3, aX int32
	var ao, mw, hb, mx, my, mz, mA, mB, da, hc, db, hd, mC, he, dc, hf int32
	var mD, mE, dd, hg, z, hh, mF, mG, mH, mI, hi, hj, hk, mJ, hl, mK int32
	var hm, mL, mM, aY, hn, mN, ho, hp, hq, hr, bc, de, mO, mP, E, hs int32
	var mQ, mR, mS, ht, df, mT, hu, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, b4, ab, hv, m5, m6, m7, hw, bw, hx, hy, m8, m9, dg, dh int32
	var hz, hA, hB, hC, bx, hD, di, hE, bd, hF, hG, hH, hI, dj, hJ, hK int32
	var hL, b5, b6, b7, b8, b9, ca, cb, ap, na, hM, hN, nb, nc, nd, ne int32
	var nf, ng, be, aq, ar, hO, cc, hP, hQ, hR, hS, hT, hU, cd, hV, hW int32
	var hX, hY, hZ, ce, h0, h1, h2, cf, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, f, nh, ni, id, ie, nj, dk, nk, by, ig, ih, nl, nm, nn int32
	var dl, no, ii, np, ij, nq, nr, cg, ik, ns, dm, il, im, in, as, io int32
	var nt, nu, bf, ip, iq, ch, nv, nw, ci, cj, ir, is, it, iu, iv, bz int32
	var bg, iw, bh, ix, iy, iz, iA, iB, iC, iD, nx, iE, ny, iF, nz, nA int32
	var aZ, nB, iG, iH, iI, iJ, iK, at, au, a0, a1, iL, iM, iN, iO, nC int32
	var nD, iP, nE, iQ, nF, nG, a2, iR, nH, nI, nJ, iS, nK, iT, iU, iV int32
	var ck, cl, cm, cn, bA, bB, bC, dn, do, bi, bj, bk, iW, iX, iY, bD int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, iZ, i0, i1, i2 int32
	var bE, bF, dp, av, aw, ax, ay, az, co, ac, bG, bl, cp, bH, bI, bJ int32
	var bK, bL, bM, bN, cq, i3, i4, cr, i5, i6, cs, i7, i8, ct, i9, ja int32
	var jb, nL, cu, cv, dq, cw, cx, dr, cy, cz, cA, cB, cC, cD, jc, bO int32
	var aA, aB, aC, bP, aD, aE, aF, aG, aH, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js int32
	_, _, _, _, _, _, _ = jX, kO, kW, lS, lV, l2, mS
	u = 0
	jt = m.G0
	b = jt - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bw
	}
	bE = u
	bF = 170
p:
	dp = 0
	av = bE
	aw = bF
	ax = dp
	ay = dp
	az = dp
d:
	co = 0
	ac = b
	bG = av
	bl = i
	cp = aw
	bH = co
	bI = ax
	bJ = ay
	bK = az
	bL = co
	bM = co
	bN = co
A:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if cq == 0 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i3 {
		goto B
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i4
	if i4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	if cr == 0 {
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i6
	if i6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	if cs == 0 {
		goto D
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i7 {
		goto D
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i8
	if i8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	if ct == 0 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
E:
	jb = m.G1
	Fn11015(m, jb+103400, cp, jb+2158)
	a = m.M
	if bl != 0 {
		goto bx
	}
	bO = ac
	aA = bG
	aB = bH
	aC = bI
	bP = 0
	aD = bJ
	aE = bK
	aF = bL
	aG = bM
	aH = bN
q:
	if aA == 0 {
		goto F
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jd {
		goto F
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = je
	if je != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if aD == 0 {
		goto G
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jf {
		goto G
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jg
	if jg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	if aC == 0 {
		goto H
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jh {
		goto H
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ji
	if ji != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	if aE == 0 {
		goto I
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto I
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aF == 0 {
		goto K
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jn {
		goto K
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jo
	if jo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if aG == 0 {
		goto L
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jp {
		goto L
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jq
	if jq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jr {
		goto M
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = js
	if js != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	m.G0 = bO + 176
	return bP
ak:
	if 1073741823 < dr {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	jc = dr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = jc
	if jc != 0 {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	bO = cu
	aA = cv
	aB = cw
	aC = cx
	bP = cy
	aD = cz
	aE = cA
	aF = cB
	aG = cC
	aH = cD
	goto q
bw:
	ju = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[118])))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dt == 0 {
		goto by
	}
	jw = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, l1, ds)
	a = m.M
	W = jw
bz:
	if W == 0 {
		i2 = u
		goto al
	}
	jy = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[119])))
	jz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if dv == 0 {
		goto bA
	}
	jA = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, W, du)
	a = m.M
	A = jA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto bC
	}
	F = 0
	G = 172
	H = W
a:
	aL = 0
	J = b
	K = F
	L = i
	N = G
	O = aL
	P = aL
	Q = H
	R = aL
	S = aL
	T = aL
	U = aL
	V = aL
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iZ {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i0
	if i0 != 0 {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ac = J
	bG = K
	bl = L
	cp = N
	bH = O
	bI = P
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	goto A
by:
	jx = m.Env.PyObject_GetAttr(m, l1, ds)
	a = m.M
	W = jx
	goto bz
al:
	bE = i2
	bF = 172
	goto p
bA:
	jB = m.Env.PyObject_GetAttr(m, W, du)
	a = m.M
	A = jB
	goto bB
am:
	bE = 0
	bF = 173
	goto p
an:
	i1 = 0
	av = o
	aw = er
	ax = i1
	ay = es
	az = i1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eo {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eo + 1
bD:
	ke = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[118])))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eq == 0 {
		goto bE
	}
	kg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l1, ep)
	a = m.M
	X = kg
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	er = 177
	es = 0
	if X == es {
		goto an
	}
	ki = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[119])))
	kj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eu == 0 {
		goto bG
	}
	kk = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, X, et)
	a = m.M
	aN = kk
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	if aN == 0 {
		goto an
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	e = m.Env.PyObject_VectorcallMethod(m, kn, b+140, int32(-2147483646), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	if e != 0 {
		goto bI
	}
	eJ = er
	eK = 0
bJ:
	av = o
	aw = eJ
	ax = 0
	ay = eK
	az = eC
	goto d
ar:
	ka = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[121])))
	kb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if el == 0 {
		goto bK
	}
	kc = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aM, ek)
	a = m.M
	bp = kc
bL:
	if bp == 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < em {
		o = bp
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = en
	if en != 0 {
		o = bp
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	o = bp
	goto r
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	jC = m.G18
	if A == jC {
		goto at
	}
	jD = m.G17
	if A == jD {
		goto at
	}
	jE = m.G5
	if A != jE {
		goto bM
	}
at:
	jF = m.G18
	dA = base.B2i32(A == jF)
bN:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if dA == cE {
		goto bO
	}
	dD = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[122])))
	cF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[123])))
	jH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, jG, cF, jH)
	a = m.M
	if bm == 0 {
		goto bP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	aM = bm
	goto ar
bM:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dz < dy {
		i2 = dy
		goto al
	}
	dA = dz
	goto bN
bO:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bR
	}
	bE = cE
	bF = 175
	goto p
bP:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto av
	}
	jI = m.G22
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, dF, jJ)
	a = m.M
	if jK != 0 {
		goto bS
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	bE = dG
	bF = 173
	goto p
av:
	cG = Fn11018(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	if cG != 0 {
		aM = cG
		goto ar
	}
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bR:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[123])))
	jM = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, jL, cH, jM)
	a = m.M
	if bn == dH {
		goto bT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	aI = bn
bV:
	jQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[121])))
	jR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dN == 0 {
		goto bW
	}
	jS = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, aI, dM)
	a = m.M
	n = jS
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	aJ = 175
	if n == 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto ax
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	jU = m.G5
	if n != jU {
		goto bY
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR + 20011
	jV = m.G4
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_Format(m, jW, dR+124562, b)
	a = m.M
	F = dQ
	G = aJ
	H = v
	goto a
bT:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ay
	}
	jN = m.G22
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, dK, jO)
	a = m.M
	if jP != 0 {
		goto bZ
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	F = dL
	G = 175
	H = v
	goto a
ay:
	cI = Fn11018(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cI
	if cI != 0 {
		aI = cI
		goto bV
	}
	F = 0
	G = 175
	H = v
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bW:
	jT = m.Env.PyObject_GetAttr(m, aI, dM)
	a = m.M
	n = jT
	goto bX
aw:
	F = 0
	G = aJ
	H = v
	goto a
bY:
	dS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G16
	jZ = m.G1
	if dS == jY {
		goto b0
	}
	dT = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[124])))
	j0 = m.G35
	if dS != j0 {
		goto b1
	}
b0:
	j1 = m.Env.PyDict_Size(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j1
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		ae = n
		a3 = 1
		goto i
	}
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU + dV
	ae = n
	a3 = dV
i:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	if ae == 0 {
		goto aw
	}
	bQ = ae
	cM = a3
az:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto aA
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	af = bR
	ag = bR
b2:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	j6 = Fn11146(m, bQ, j5, b+168, b+160, b+156, cM)
	a = m.M
	switch j6 + 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ag == 0 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto O
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto O
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7 + 1
b5:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	a4 = m.Env.PyObject_VectorcallMethod(m, j8, b+140, int32(-2147483647), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aB
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	if a4 == eb {
		goto aC
	}
	j9 = m.Env.PyDict_SetItem(m, v, a4, cN)
	a = m.M
	if j9 != 0 {
		goto aC
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	af = cN
	ag = ah
	goto b2
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cJ
	if dT == cJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	ad = m.Env.PyObject_VectorcallMethod(m, dT, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ad != 0 {
		goto b7
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	F = dW
	G = aJ
	H = v
	goto a
b6:
	j4 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ae = j4
	a3 = cJ
	goto i
b7:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j2 = m.G13
	if dY == j2 {
		bQ = ad
		cM = dX
		goto az
	}
	j3 = m.G14
	if dY == j3 {
		bQ = ad
		cM = dX
		goto az
	}
	cK = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	cL = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		ae = cK
		a3 = cL
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		ae = cK
		a3 = cL
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = cK
	a3 = cL
	goto i
s:
	bo = 0
	if aK == bo {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ei {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ej
	if ej != 0 {
		F = bo
		G = aJ
		H = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = bo
	G = aJ
	H = v
	goto a
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eg {
		aK = bS
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eh
	if eh != 0 {
		aK = bS
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aK = bS
	goto s
aC:
	bS = cN
	bT = ah
	goto aE
b3:
	if ag == 0 {
		aK = af
		goto s
	}
	bS = af
	bT = ag
	goto aE
b4:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ee = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aF:
	Fn10989(m, ag)
	a = m.M
	Fn10989(m, af)
	a = m.M
	o = v
	goto r
bK:
	kd = m.Env.PyObject_GetAttr(m, aM, ek)
	a = m.M
	bp = kd
	goto bL
bE:
	kh = m.Env.PyObject_GetAttr(m, l1, ep)
	a = m.M
	X = kh
	goto bF
bG:
	kl = m.Env.PyObject_GetAttr(m, X, et)
	a = m.M
	aN = kl
	goto bH
aG:
	bD = 0
	J = b
	K = iW
	L = i
	N = iX
	O = bD
	P = iY
	Q = bU
	R = e
	S = bD
	T = bD
	U = bD
	V = bD
	goto e
aH:
	iW = o
	iX = 179
	iY = eN
	goto aG
aI:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	kP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[126])))
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if eS == eQ {
		goto b8
	}
	kR = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, l1, eR)
	a = m.M
	p = kR
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	cP = 181
	cQ = 0
	if p == cQ {
		goto aJ
	}
	kT = m.G5
	if p != kT {
		goto ca
	}
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eT + 22916
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eT+124562, b+16)
	a = m.M
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
aK:
	kA = m.G5
	if o != kA {
		goto cb
	}
	kB = m.G1
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+62359)
	a = m.M
	kE = m.G5
	iW = kE
	iX = 179
	iY = 0
	goto aG
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eL
	kz = m.G16
	eM = Fn11003(m, kz, b+144, -2147483647)
	a = m.M
	if eM != 0 {
		bU = eM
		goto aK
	}
	av = o
	aw = 179
	ax = eL
	ay = e
	az = 0
	goto d
bI:
	ko = m.G18
	if e == ko {
		goto aL
	}
	kp = m.G17
	if e == kp {
		goto aL
	}
	kq = m.G5
	if e != kq {
		goto cd
	}
aL:
	kr = m.G18
	eF = base.B2i32(e == kr)
ce:
	if eF != 0 {
		goto cf
	}
	j = o
	goto aI
cd:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eD <= eE {
		eF = eE
		goto ce
	}
	av = o
	aw = 178
	ax = eD
	ay = e
	az = 0
	goto d
cf:
	ks = m.G5
	if e != ks {
		goto cg
	}
	kt = m.G1
	ku = m.G15
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+62359)
	a = m.M
	kw = m.G5
	eH = 179
	eI = kw
ch:
	eJ = eH
	eK = eI
	goto bJ
cg:
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = m.G16
	if kx != ky {
		goto cc
	}
	eG = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eG != 0 {
		bU = eG
		goto aK
	}
	eH = 179
	eI = e
	goto ch
cb:
	kF = m.Env.PyDict_Update(m, bU, o)
	a = m.M
	if -1 < kF {
		goto ci
	}
	eN = 0
	kG = m.G4
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_ExceptionMatches(m, kH)
	a = m.M
	if kI == eN {
		goto aH
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kK
	kL = m.G1
	kM = m.G15
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+55268, b+96)
	a = m.M
	goto aH
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		goto aM
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	j = bU
	goto aI
b8:
	kS = m.Env.PyObject_GetAttr(m, l1, eR)
	a = m.M
	p = kS
	goto b9
aJ:
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
ca:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kX = m.G16
	kY = m.G1
	if eU == kX {
		goto cj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[127])))
	kZ = m.G35
	if eU != kZ {
		goto ck
	}
cj:
	k0 = m.Env.PyDict_Size(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eW {
		aj = p
		a5 = 1
		goto j
	}
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW + eX
	aj = p
	a5 = eX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	if aj == 0 {
		goto aJ
	}
	w = aj
	cV = a5
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e2 {
		goto aO
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	aO = ak
	aP = ak
	aQ = ak
	g = ak
	aR = ak
	aS = ak
h:
	I = aP
	al = aS
	am = aQ
	B = aO
	C = aR
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k5 = Fn11146(m, w, k4, b+164, 0, b+172, cV)
	a = m.M
	switch k5 + 1 {
	case 0:
		J = b
		K = j
		L = i
		N = 181
		O = I
		P = al
		Q = w
		R = e
		S = am
		T = B
		U = C
		V = g
		goto e
	case 1:
		goto cm
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == 0 {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	k6 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < e6 {
		goto cn
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = e6 + 1
cn:
	if am == 0 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	k8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[128])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fa == 0 {
		goto co
	}
	la = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	Y = la
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	a6 = 183
	lc = m.G5
	if Y == 0 {
		bi = a6
		bj = I
		bk = lc
		goto k
	}
	ld = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[129])))
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fc == 0 {
		goto cq
	}
	lf = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, Y, fb)
	a = m.M
	Z = lf
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	lh = m.G5
	if Z == 0 {
		bi = a6
		bj = I
		bk = lh
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fd {
		goto aP
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fe
	if fe != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aP:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	li = m.G16
	lj = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[130])))
	if ff == li {
		goto cs
	}
	lk = m.G35
	if ff != lk {
		goto ct
	}
cs:
	ll = Fn11147(m, Z, fg)
	a = m.M
	D = ll
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	ln = m.G5
	if D == 0 {
		bi = a6
		bj = I
		bk = ln
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto aQ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	fj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lo = m.G14
	if fj == lo {
		goto cv
	}
	lp = m.G13
	if fj != lp {
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	fk = 0
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fl {
		bX = fk
		bq = fk
		goto R
	}
	fm = fl + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fm
	fn = 0
	bV = fn
	cX = fm
	bW = fn
cx:
	if 1073741823 < cX {
		bX = bV
		bq = bW
		goto R
	}
	fp = cX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		bX = bV
		bq = bW
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bX = bV
	bq = bW
R:
	aa = I
	aT = bX
cy:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bq != 0 {
		goto cz
	}
	lu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lv = m.G14
	fq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if lu != lv {
		goto cA
	}
	if fq <= aT {
		goto t
	}
	lw = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(lw+aT<<2)))
	fr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if fr < 1073741824 {
		c0 = cY
		ft = fr
		goto aR
	}
	bY = cY
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	aU = bY
	fy = aT + 1
cB:
	if aa == 0 {
		goto S
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		a7 = j
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fB + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a7 = lC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[131])))
	fC = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, lE, b+140, int32(-2147483646), fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	if a7 == fC {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lF = m.G5
	if a8 != 0 {
		goto cD
	}
	bi = 184
	bj = aU
	bk = lF
k:
	J = b
	K = j
	L = i
	N = bi
	O = bj
	P = c
	Q = w
	R = e
	S = bk
	T = B
	U = C
	V = g
	goto e
ck:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	if eV == cR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, eV, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ai != 0 {
		goto cF
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	av = j
	aw = cP
	ax = cS
	ay = e
	az = cS
	goto d
cE:
	k3 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = k3
	a5 = cR
	goto j
cF:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k1 = m.G13
	if eZ == k1 {
		w = ai
		cV = eY
		goto aN
	}
	k2 = m.G14
	if eZ == k2 {
		w = ai
		cV = eY
		goto aN
	}
	cT = m.Env.PyObject_GetIter(m, ai)
	a = m.M
	cU = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		aj = cT
		a5 = cU
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		aj = cT
		a5 = cU
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aj = cT
	a5 = cU
	goto j
b:
	J = b
	K = j
	L = i
	N = 188
	O = d
	P = c
	Q = w
	R = e
	S = h
	T = B
	U = C
	V = g
	goto e
cG:
	J = b
	K = j
	L = i
	N = dn
	O = d
	P = c
	Q = w
	R = e
	S = do
	T = k
	U = r
	V = s
	goto e
U:
	goto cG
l:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	aO = k
	aP = d
	aQ = bB
	g = bC
	aR = r
	aS = c
	goto h
u:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bA = cl
	bB = cm
	bC = cn
	goto l
aT:
	nC = m.G5
	if iO == 0 {
		aO = k
		aP = d
		aQ = nC
		g = s
		aR = r
		aS = c
		goto h
	}
	nD = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[132])))
	nE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if iQ == 0 {
		goto cH
	}
	nF = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, c, iP)
	a = m.M
	a2 = nF
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	iR = 194
	nH = m.G5
	if a2 == 0 {
		dn = iR
		do = nH
		goto U
	}
	nI = m.Env.PyDict_SetItem(m, i, a2, s)
	a = m.M
	nJ = m.G5
	if nI < 0 {
		dn = iR
		do = nJ
		goto U
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a2)))
	nK = m.G5
	if iS <= 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = 0
	aO = k
	aP = d
	aQ = nK
	g = s
	aR = r
	aS = c
	goto h
aU:
	J = b
	K = j
	L = i
	N = iL
	O = iM
	P = c
	Q = w
	R = e
	S = iN
	T = k
	U = r
	V = g
	goto e
f:
	iL = a0
	iM = a1
	iN = h
	goto aU
c:
	iL = at
	iM = d
	iN = au
	goto aU
g:
	nh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+87)))
	if ni&32 == 0 {
		goto cK
	}
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = id
	ie = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[122])))
	dk = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[133])))
	nk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dk, nk)
	a = m.M
	if by == id {
		goto cL
	}
	ig = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ig {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ig + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	as = by
cN:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, nu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ip {
		goto aV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq
	if iq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aV:
	ch = 204
	if bf == 0 {
		at = ch
		au = f
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nw = m.G12
	if nv == nw {
		goto cP
	}
	iv = -2147483646
	bz = as
	bg = 0
	iw = b + 144
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = Fn11003(m, bz, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	if bg == 0 {
		goto V
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ix {
		goto V
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iy
	if iy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aX:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iD
	if bh == iD {
		at = ch
		au = f
		goto c
	}
	nx = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[132])))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if iF == 0 {
		goto cR
	}
	nz = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, c, iE)
	a = m.M
	aZ = nz
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	if aZ == 0 {
		at = ch
		au = f
		goto c
	}
	nB = m.Env.PyDict_SetItem(m, i, aZ, bh)
	a = m.M
	if nB < 0 {
		at = ch
		au = f
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iG {
		goto aY
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iH
	if iH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if iI <= 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
aZ:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = ic
	goto g
cU:
	ib = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ib
	if ib != 0 {
		f = h
		goto g
	}
	ic = h
	goto aZ
cV:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		a0 = aq
		a1 = ar
		goto f
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		a0 = aq
		a1 = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = aq
	a1 = ar
	goto f
cW:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		goto a0
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cd == 0 {
		goto W
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hV {
		goto W
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hW
	if hW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hX {
		goto a1
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hY
	if hY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hZ
	ce = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ce == hZ {
		goto X
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h0 {
		goto X
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = aW
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h3
	if cf == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h6 {
		goto Z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h7
	if h7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if y != 0 {
		goto cX
	}
	f = h
	goto g
m:
	hO = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = aW
	if cc == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aa:
	if t == 0 {
		goto ab
	}
	hR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hR {
		goto ab
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	if hS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if y != 0 {
		goto cV
	}
	a0 = aq
	a1 = ar
	goto f
v:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	Fn10989(m, b7)
	a = m.M
	Fn10989(m, ca)
	a = m.M
	Fn10989(m, ap)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10989(m, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	Fn11151(m, cb, b+124, b+120, b+116)
	a = m.M
	Fn11137(m, cb, b+136, b+132, b+128)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a2:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11152(m, cb, nb, nc, nd)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11040(m, cb, ne, nf, ng)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	aq = b8
	ar = b9
	goto m
w:
	b7 = 0
	b8 = b5
	b9 = d
	ca = b6
	goto v
a3:
	if hr != 0 {
		goto cW
	}
	bc = 201
	de = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[135])))
	E = Fn11004(m, mP)
	a = m.M
	if E == de {
		b5 = bc
		b6 = de
		goto w
	}
	if d != 0 {
		goto cY
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs + 63704
	mQ = m.G41
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hs+9011, b+32)
	a = m.M
	ht = 0
	b7 = E
	b8 = bc
	b9 = ht
	ca = ht
	goto v
cZ:
	mJ = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[132])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hm == 0 {
		goto c0
	}
	mL = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, c, hl)
	a = m.M
	aY = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	hn = 209
	if aY == 0 {
		a0 = hn
		a1 = d
		goto f
	}
	mN = m.Env.PyDict_SetItem(m, i, aY, h)
	a = m.M
	if mN < 0 {
		a0 = hn
		a1 = d
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ho <= 1073741823 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = h
	aR = r
	aS = c
	goto h
a4:
	if gu == 0 {
		goto c3
	}
	l9 = m.G5
	if h != l9 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gv + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	s = m.Env.PyObject_VectorcallMethod(m, mb, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gw {
		goto a5
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx
	if gx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mc = m.G5
	if s != 0 {
		goto c6
	}
	at = 192
	au = mc
	goto c
cm:
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a6:
	gs = *(*int32)(unsafe.Add(a, uint32(i)))
	if gs <= 1073741823 {
		goto c7
	}
	bO = b
	aA = j
	aB = I
	aC = al
	bP = i
	aD = e
	aE = am
	aF = B
	aG = C
	aH = g
	goto q
co:
	lb = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	Y = lb
	goto cp
cq:
	lg = m.Env.PyObject_GetAttr(m, Y, fb)
	a = m.M
	Z = lg
	goto cr
ct:
	lm = m.Env.PyObject_GetItem(m, Z, fg)
	a = m.M
	D = lm
	goto cu
cw:
	cW = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	lq = m.G5
	if cW == 0 {
		bi = a6
		bj = I
		bk = lq
		goto k
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lr)+112))
	ls = m.G5
	if fo == 0 {
		bi = a6
		bj = I
		bk = ls
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(D)))
	bV = -1
	cX = lt
	bW = fo
	goto cx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fM + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, lL, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fN {
		goto a7
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fO
	if fO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a7:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fP
	if l == fP {
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lM = m.G13
	if fQ == lM {
		goto c9
	}
	lN = m.G14
	if fQ != lN {
		goto da
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fR != 2 {
		br = fR
		goto a8
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		fU = fS
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
	lO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fU = lO
db:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	c3 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fV + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c3
	bt = bZ
a9:
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f1 <= 1073741823 {
		goto dd
	}
	bu = b + 160
	k = bt
x:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = gi
	if B == gi {
		goto ac
	}
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == gl {
		goto ad
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gm {
		goto ad
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gn
	if gn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l5 = m.G18
	if k == l5 {
		goto ba
	}
	l6 = m.G17
	if k == l6 {
		goto ba
	}
	l7 = m.G5
	if k != l7 {
		goto de
	}
ba:
	l8 = m.G18
	gu = base.B2i32(k == l8)
	goto a4
bb:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	h = fL
	goto n
df:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fH <= 1073741823 {
		goto dg
	}
	d = aU
	h = a8
	goto n
t:
	fv = *(*int32)(unsafe.Add(a, uint32(an)))
	lB = m.G5
	if 1073741823 < fv {
		d = aa
		h = lB
		goto n
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fw
	fx = m.G5
	if fw == 0 {
		fJ = an
		fK = aa
		fL = fx
		goto bb
	}
	d = aa
	h = fx
	goto n
cz:
	c1 = m.T0[bq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	if c1 != 0 {
		aU = c1
		fy = aT
		goto cB
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto t
	}
	lx = m.G25
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.G5
	lA = Fn11039(m, fu, ly)
	a = m.M
	if lA != 0 {
		goto dh
	}
	J = b
	K = j
	L = i
	N = a6
	O = aa
	P = c
	Q = w
	R = e
	S = lz
	T = B
	U = C
	V = g
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ft + 1
	bY = c0
	goto aS
cA:
	if fq <= aT {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an+aT<<2+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fs {
		bY = cZ
		goto aS
	}
	c0 = cZ
	ft = fs
	goto aR
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cD:
	lG = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < fF {
		goto bc
	}
	lH = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = fG
	if fG != 0 {
		goto bc
	}
	lI = m.G5
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lJ = m.G5
	if a8 == lJ {
		aa = aU
		aT = fy
		goto cy
	}
	goto df
dg:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fI
	if fI != 0 {
		d = aU
		h = a8
		goto n
	}
	fJ = c2
	fK = aU
	fL = a8
	goto bb
bd:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	bu = gg
	k = gh
	goto x
dd:
	gd = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	ge = b + 160
	if gd != 0 {
		bu = ge
		k = bt
		goto x
	}
	gf = l
	gg = ge
	gh = bt
	goto bd
da:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	if x == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f2 {
		goto be
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f3
	if f3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	lW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(lW)+112))
	a9 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 == c5 {
		f5 = c5
		goto di
	}
	f4 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f4
	if f4 != 0 {
		goto dj
	}
	f5 = 1
di:
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f6 {
		goto bf
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f7
	if f7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lX = Fn11148(m)
	a = m.M
	if lX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f5
	f8 = m.G1
	if a9 != 0 {
		goto dk
	}
	f9 = 27538
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f8 + f9
	lY = m.G9
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, f8+52812, b+80)
	a = m.M
	goto b
dm:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	fZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fZ + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f0 {
		bt = bs
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f0 + 1
	bt = bs
	goto a9
a8:
	if br < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lP = m.G1
	lQ = m.G9
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+124482, b+48)
	a = m.M
	goto b
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW == 2 {
		goto dm
	}
	br = fW
	goto a8
do:
	if br < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	fX = m.G1
	if br == 1 {
		goto dp
	}
	fY = 27538
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX + fY
	lT = m.G9
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, fX+52812, b+64)
	a = m.M
	goto b
dp:
	fY = 124857
	goto dq
dj:
	l3 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	l4 = Fn11149(m, l3)
	a = m.M
	if l4 < 0 {
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if ga <= 1073741823 {
		goto dr
	}
	bu = b + 152
	k = a9
	goto x
dk:
	f9 = 124857
	goto dl
dr:
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	gc = b + 152
	if gb == 0 {
		gf = x
		gg = gc
		gh = a9
		goto bd
	}
	bu = gc
	k = a9
	goto x
de:
	gp = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= gp {
		gu = gp
		goto a4
	}
	a0 = 189
	a1 = d
	goto f
c7:
	gt = gs + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gt
	cu = b
	cv = j
	dq = i
	cw = I
	cx = al
	dr = gt
	cy = i
	cz = e
	cA = am
	cB = B
	cC = C
	cD = g
	goto ak
c3:
	hk = m.G5
	if h == hk {
		I = d
		al = c
		am = hk
		B = k
		C = r
		goto cl
	}
	goto cZ
c4:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	c7 = mi
ds:
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aV == 0 {
		goto dt
	}
	mj = m.G5
	if aV != mj {
		goto du
	}
dt:
	gB = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gB != 0 {
		c7 = gB
		goto ds
	}
	c8 = 0
	aW = c8
	t = c8
	y = c8
dv:
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[118])))
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto dw
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l1, gE)
	a = m.M
	q = mn
dx:
	if q == 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	gG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gG {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gG + 1
dz:
	mp = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[137])))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gI == 0 {
		goto dA
	}
	mr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	ba = mr
dB:
	if ba == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	bb = m.Env.PyObject_VectorcallMethod(m, mu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	gJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gJ {
		goto bg
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gK
	if gK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gL {
		goto bh
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gM
	if gM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gP
	if bb == gP {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bj
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if t == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aW == 0 {
		goto af
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if y == 0 {
		f = bb
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		f = bb
		goto g
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY == 0 {
		ic = bb
		goto aZ
	}
	f = bb
	goto g
c6:
	if g == 0 {
		goto ag
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	md = m.G18
	if s == md {
		goto bk
	}
	me = m.G17
	if s == me {
		goto bk
	}
	mf = m.G5
	if s != mf {
		goto dD
	}
bk:
	mg = m.G18
	iO = base.B2i32(s == mg)
	goto aT
dD:
	gA = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	mh = m.G5
	if 0 <= gA {
		iO = gA
		goto aT
	}
	dn = 193
	do = mh
	goto U
du:
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gC + 1
dE:
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gD {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gD + 1
dF:
	mk = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	aW = aV
	t = c9
	y = mk
	goto dv
dw:
	mo = m.Env.PyObject_GetAttr(m, l1, gE)
	a = m.M
	q = mo
	goto dx
y:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == g3 {
		goto ah
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ah:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g6
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == g6 {
		goto ai
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	mv = m.G9
	b3 = 198
	if ha == g9 {
		aq = b3
		ar = d
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(mv)))
	if aX == ao {
		goto aj
	}
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mw)+84))
	if hb&67108864 == 0 {
		goto dG
	}
	mx = Fn11150(m, aX, ao)
	a = m.M
	dd = mx
bl:
	if dd == 0 {
		aq = b3
		ar = d
		goto m
	}
aj:
	hg = m.G1
	Fn11015(m, hg+103400, 198, hg+2158)
	a = m.M
	Fn11137(m, bv, b+160, b+172, b+152)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hh + 1
dH:
	mF = m.G18
	if r == mF {
		goto bm
	}
	mG = m.G17
	if r == mG {
		goto bm
	}
	mH = m.G5
	if r != mH {
		goto dI
	}
bm:
	mI = m.G18
	hr = base.B2i32(r == mI)
	goto a3
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto y
dy:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0 == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto o
dA:
	ms = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	ba = ms
	goto dB
dG:
	my = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+84))
	if -1 < mz {
		goto z
	}
	if -1 < hb {
		goto z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if mA&1073741824 == 0 {
		goto z
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if mB&64 == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if da == 0 {
		goto dJ
	}
	hc = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if hc < 1 {
		aq = b3
		ar = d
		goto m
	}
	db = da + 16
	hd = hc
dK:
	mC = *(*int32)(unsafe.Add(a, uint32(db)))
	if mC == ao {
		goto aj
	}
	he = hd + -1
	if he == 0 {
		aq = b3
		ar = d
		goto m
	}
	db = db + 4
	hd = he
	goto dK
z:
	mE = m.Env.PyErr_GivenExceptionMatches(m, aX, ao)
	a = m.M
	dd = mE
	goto bl
dJ:
	dc = aX
dL:
	if dc == 0 {
		goto dM
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dc)+128))
	if hf != ao {
		dc = hf
		goto dL
	}
	goto aj
dM:
	mD = m.G24
	dd = base.B2i32(ao == mD)
	goto bl
dI:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hi <= hj {
		hr = hj
		goto a3
	}
	b5 = 200
	b6 = hi
	goto w
c0:
	mM = m.Env.PyObject_GetAttr(m, c, hl)
	a = m.M
	aY = mM
	goto c1
c2:
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hp
	hq = b + 152
	if hp != 0 {
		bA = hq
		bB = h
		bC = g
		goto l
	}
	ck = aY
	cl = hq
	cm = h
	cn = g
	goto u
cY:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = m.G27
	if df != mT {
		goto dN
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ab = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ab = d
bn:
	hv = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	m7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bw = Fn11133(m, b+140, 3, m7+24, hw<<25>>31+int32(uint32(hw)>>2)&7)
	a = m.M
	if bw != 0 {
		goto dO
	}
	b7 = E
	b8 = bc
	b9 = d
	ca = ab
	goto v
dN:
	mU = m.G26
	if df != mU {
		goto dP
	}
	mV = m.G26
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+44))
	mX = m.T0[mW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b4 = mX
bo:
	if b4 == 0 {
		b7 = E
		b8 = bc
		b9 = d
		ca = de
		goto v
	}
	ab = b4
	goto bn
dP:
	mY = m.G10
	if df == mY {
		mZ = m.G10
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
		m1 = m.T0[m0].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		b4 = m1
		goto bo
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[141])))
	m4 = m.Env.PyObject_Format(m, d, m3)
	a = m.M
	b4 = m4
	goto bo
dO:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto bp
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	m8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m9 = m.G12
	if m8 == m9 {
		goto dQ
	}
	bx = E
	hD = -2147483647
	di = 0
	hE = b + 112
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bw
	bd = Fn11003(m, bx, hE, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn10989(m, di)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hF {
		goto bq
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hG
	if hG != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bq:
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto br
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hI
	if hI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
br:
	dj = 0
	if bd == dj {
		b5 = bc
		b6 = dj
		goto w
	}
	hJ = 0
	Fn11050(m, bd, hJ, hJ, z)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto bs
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b5 = bc
	b6 = dj
	goto w
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hz + 1
dS:
	hA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hA + 1
dT:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto bt
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	bx = dg
	hD = 2
	di = dh
	hE = b + 108
	goto dR
cX:
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if h8 <= 1073741823 {
		goto cU
	}
	f = h
	goto g
cK:
	no = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[132])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if ij == 0 {
		goto dU
	}
	nq = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, c, ii)
	a = m.M
	cg = nq
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ik = 206
	if cg == 0 {
		at = ik
		au = f
		goto c
	}
	ns = m.Env.PyDict_SetItem(m, i, cg, f)
	a = m.M
	if ns < 0 {
		at = ik
		au = f
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	il = *(*int32)(unsafe.Add(a, uint32(dm)))
	if il <= 1073741823 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
cL:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto bu
	}
	nl = m.G22
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, ih, nm)
	a = m.M
	if nn != 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
dY:
	at = 204
	au = f
	goto c
bu:
	dl = Fn11018(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if dl != 0 {
		as = dl
		goto cN
	}
	goto dY
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dU:
	nr = m.Env.PyObject_GetAttr(m, c, ii)
	a = m.M
	cg = nr
	goto dV
dW:
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = im
	in = b + 152
	if im == 0 {
		ck = dm
		cl = in
		cm = f
		cn = g
		goto u
	}
	bA = in
	bB = f
	bC = g
	goto l
cP:
	ci = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ir {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ir + 1
dZ:
	is = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < is {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = is + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto bv
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iu
	if iu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bv:
	iv = 3
	bz = cj
	bg = ci
	iw = b + 140
	goto cQ
cR:
	nA = m.Env.PyObject_GetAttr(m, c, iE)
	a = m.M
	aZ = nA
	goto cS
cT:
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	iK = b + 152
	if iJ == 0 {
		ck = bh
		cl = iK
		cm = f
		cn = g
		goto u
	}
	bA = iK
	bB = f
	bC = g
	goto l
cH:
	nG = m.Env.PyObject_GetAttr(m, c, iP)
	a = m.M
	a2 = nG
	goto cI
cJ:
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iT
	iU = b + 160
	iV = m.G5
	if iT != 0 {
		bA = iU
		bB = iV
		bC = s
		goto l
	}
	ck = a2
	cl = iU
	cm = iV
	cn = s
	goto u
bx:
	nL = *(*int32)(unsafe.Add(a, uint32(bl)))
	cu = ac
	cv = bG
	dq = bl
	cw = bH
	cx = bI
	dr = nL
	cy = 0
	cz = bJ
	cA = bK
	cB = bL
	cC = bM
	cD = bN
	goto ak
}
