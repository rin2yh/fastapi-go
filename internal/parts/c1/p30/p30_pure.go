//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p29"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+5, l0, l1, l2)
	return b
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, gb, b, gc, bj, bk, bY, gd, ge, J, aR, gf, gg, gh, aS, bZ int32
	var c, K, b0, gi, bl, gj, al, b1, aT, gk, gl, gm, b2, b3, b4, gn int32
	var gp, gq, b5, l, gr, gs, aU, bm, b6, b7, b8, b9, ca, cb, am, cc int32
	var gt, aV, cd, ce, cf, cg, ch, i, ci, gu, gv, gw, cj, bn, gx, ck int32
	var d, cl, aW, cm, gy, gz, gA, cn, gB, L, an, gC, bo, N, gD, co int32
	var bp, cp, bq, cq, gE, br, n, o, gF, cr, gG, aX, gH, j, cs, ct int32
	var gI, gJ, gK, cu, bs, cv, cw, gL, gM, gN, cx, bt, O, gO, cy, gP int32
	var cz, gQ, gR, e, X, cA, cB, C, gS, P, cC, bu, p, cD, gT, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, q, cQ, cR, cS int32
	var cT, cU, gU, bv, gV, ao, cV, cW, gW, gX, gY, cX, r, gZ, cY, g0 int32
	var cZ, g1, g2, h, bw, c0, c1, c2, g3, bx, g4, ap, c3, c4, g5, g6 int32
	var g7, c5, s, g8, c6, g9, c7, ha, hb, t, c8, c9, da, hc, hd, by int32
	var bz, db, dc, dd, de, df, Q, dg, Y, he, R, dh, aq, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, hf, hg, bA, bB, ds, dt, du, dv, Z int32
	var dw, dx, ar, hh, dy, dz, dA, dB, dC, dD, as, hi, bC, aa, hj, hk int32
	var dE, dF, at, hl, dG, hm, hn, bD, ho, hp, hq, hr, dH, bE, dI, dJ int32
	var dK, dL, dM, dN, dO, bF, au, aY, av, aw, ax, ay, az, S, hs, dP int32
	var ht, dQ, hu, hv, u, D, dR, dS, dT, E, hw, T, dU, bG, v, dV int32
	var dW, hx, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, g, bH int32
	var k, d9, ea, hy, eb, hz, hA, ec, hB, hC, hD, hE, aZ, a0, ed, ee int32
	var bI, ef, a1, eg, eh, bJ, ei, ej, aA, aB, aC, ek, el, em, en, eo int32
	var ep, eq, a2, a3, er, es, a4, et, eu, ev, ew, ex, ey, F, G, aD int32
	var ab, ac, ad, U, ae, af, ag, a5, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, a6, eM, eN, eO, eP, eQ, a7, eR, eS, eT, eU int32
	var hF, V, H, hG, eV, hH, hI, hJ, hK, hL, bK, eW, bL, eX, hM, eY int32
	var bM, eZ, hN, hO, bN, e0, ah, e1, hP, hQ, e2, e3, e4, W, hR, hS int32
	var aE, e5, e6, e7, hT, hU, aF, e8, e9, aG, fa, fb, w, aH, a8, fc int32
	var fd, fe, x, ff, hV, fg, fh, fi, bO, fj, aI, fk, bP, fl, aJ, aK int32
	var fm, fn, fo, fp, a9, fq, fr, fs, ft, fu, fv, ai, ba, bb, hW, hX int32
	var bc, fw, fx, fy, fz, fA, fB, bQ, I, fC, bd, fD, fE, fF, fG, fH int32
	var fI, aL, hY, hZ, aj, h0, fJ, fK, fL, fM, bR, h1, h2, ak, fN, fO int32
	var bS, h3, be, fP, fQ, h4, bT, bU, bV, bW, y, z, A, B, bf, fR int32
	var fS, fT, fU, fV, fW, bg, fX, fY, bh, fZ, f0, f1, aM, aN, aO, aP int32
	var f2, f3, f4, f5, f6, f7, bi, f8, f9, ga, aQ int32
	var h5 int64
	_, _, _, _ = gh, gm, gA, hX
	bX = 0
	gb = m.G0
	b = gb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	gc = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == bX {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 68653
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 107070
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aT+106450, b+16)
	a = m.M
e:
	ga = m.G1
	Fn3061(m, ga+68641, 315, ga+1860)
	a = m.M
	aQ = 0
i:
	m.G0 = b + 112
	return aQ
Z:
	if aM == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f2 {
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3
	if f3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	if aN == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if aO == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aQ = aP
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f8 {
		aQ = aP
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	if f9 != 0 {
		aQ = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = aP
	goto i
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bh == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
s:
	f1 = m.G1
	Fn3061(m, f1+68641, fW, f1+1860)
	a = m.M
	aM = fT
	aN = fU
	aO = fV
	aP = 0
	goto Z
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
t:
	fT = A
	fU = y
	fV = z
	fW = B
	goto aa
ab:
	bW = 0
	y = bW
	z = bW
	A = bW
	B = 316
	goto a
u:
	gr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gs = m.G32
	if gr == gs {
		goto aQ
	}
	ca = b + 84
	cb = 0
	am = l
	cc = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	gt = Fn3059(m, am, ca, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gt
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != 0 {
		goto aS
	}
	bT = cf
	bU = 0
	bV = 316
ad:
	fT = bT
	fU = bU
	fV = 0
	fW = bV
	goto aa
aT:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aU
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, b4, gp)
	a = m.M
	if gq == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b5 = Fn3064(m, bl)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	l = b5
	goto u
aV:
	if J == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	b0 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	bl = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	gj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bl, gj)
	a = m.M
	if al == K {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		l = al
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b1 + 1
	l = al
	goto u
X:
	if l2 != 1 {
		goto aP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	c = aS
	goto w
Y:
	gd = m.G1
	ge = Fn3150(m, l3, l1+l2<<2, b+80, b+76, l2, bj, gd+68653)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ge < 0 {
		goto aV
	}
	if l2 != 0 {
		c = J
		goto w
	}
	if J != 0 {
		c = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 68653
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 107070
	gf = m.G16
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aR+106450, b+48)
	a = m.M
	goto e
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto Y
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = b + 80
	cb = aU
	am = bm
	cc = 2
	goto aR
aS:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	gu = m.G5
	if i != gu {
		goto a0
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G33
	if gv != gw {
		goto a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aL = c
a3:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[3])))
	aj = m.Env.PyUnicode_Format(m, hZ, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	h0 = m.G5
	fJ = 318
	if aj != 0 {
		goto a4
	}
	fK = 0
	y = fK
	z = fK
	A = h0
	B = fJ
	goto a
a0:
	d = m.Env.PySequence_List(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto a5
	}
	bT = i
	bU = ci
	bV = 319
	goto ad
a1:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	gx = m.G5
	if bn != 0 {
		aL = bn
		goto a3
	}
	ck = 0
	y = ck
	z = ck
	A = gx
	B = 318
	goto a
a5:
	cl = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(cl < aW) {
		*(*int32)(unsafe.Add(a, uint32(b))) = aW
		cm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 29262
		gy = m.G34
		gz = *(*int32)(unsafe.Add(a, uint32(gy)))
		gA = m.Env.PyErr_Format(m, gz, cm+55352, b)
		a = m.M
		y = 0
		z = cl
		A = i
		B = 319
		goto a
	}
	cn = b + 84
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(gB+aW<<2+-4)))
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bo = gC
a6:
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	if N == 0 {
		goto a7
	}
	gD = m.G5
	if N != gD {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if co != 0 {
		bo = co
		goto a6
	}
	bp = 0
	br = bp
	n = bp
	o = bp
a9:
	gF = m.G5
	cr = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	gH = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gG, aX, gH)
	a = m.M
	if L != gF {
		goto ba
	}
	if j == 0 {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = j
bd:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[4])))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto be
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, S, dP)
	a = m.M
	u = hu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = 322
	if u != 0 {
		goto bg
	}
	dR = D
bh:
	F = 0
	G = dR
b:
	aD = 0
	ab = aD
	ac = aD
	ad = F
	U = G
	ae = aD
	af = aD
	ag = aD
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if ab == eB {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto B
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eK {
		goto C
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eL
	if eL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ae == eO {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a7 == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
F:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(an)+88))
	hF = m.G40
	if eU == eT {
		I = U
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	H = *(*int32)(unsafe.Add(a, uint32(hF)))
	if V == H {
		goto G
	}
	hG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if eV&67108864 == 0 {
		goto bi
	}
	hH = Fn3151(m, V, H)
	a = m.M
	bN = hH
ag:
	if bN == 0 {
		I = U
		goto j
	}
G:
	e0 = m.G1
	Fn3061(m, e0+68641, U, e0+1860)
	a = m.M
	Fn3160(m, an, b+104, b+100, b+108)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e1 + 1
bj:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = m.G33
	if hP != hQ {
		goto bk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		W = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
	W = c
ah:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3])))
	aE = m.Env.PyUnicode_Format(m, hS, W)
	a = m.M
	if aE != 0 {
		goto bl
	}
	w = W
f:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	if w == a8 {
		goto H
	}
	fc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fc {
		goto H
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fd
	if fd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if x == ff {
		goto bm
	}
	hV = m.G5
	if x != hV {
		goto bn
	}
bm:
	fg = 0
	if x == fg {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto I
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	fl = 0
	aJ = fl
	aK = fl
	fm = fg
bo:
	Fn3160(m, aH, b+96, b+92, b+88)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if a9 == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if hW == ai {
		goto aj
	}
	hX = m.Env.PyException_SetTraceback(m, bb, ai)
	a = m.M
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bb
	if bc == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if ba == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	if ai == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	I = 326
j:
	fC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = br
	if bd == 0 {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if o == 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fI
	if fI != 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	y = d
	z = L
	A = i
	B = I
	goto a
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cp + 1
bp:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cq + 1
bq:
	gE = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	br = N
	n = bq
	o = gE
	goto a9
k:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = er
	es = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = br
	if a4 == er {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	if n == 0 {
		goto S
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		goto S
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	aM = i
	aN = d
	aO = L
	aP = a3
	goto Z
ak:
	eq = 0
	ab = eq
	ac = el
	ad = em
	U = en
	ae = eo
	af = ep
	ag = eq
	goto af
g:
	ek = 0
	el = ek
	em = aA
	en = aB
	eo = aC
	ep = ek
	goto ak
al:
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = b + 100
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		a2 = bJ
		a3 = a1
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		a2 = bJ
		a3 = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a2 = bJ
	a3 = a1
	goto k
br:
	ee = 0
	bI = m.Env.PyObject_Call(m, u, k, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI != 0 {
		a1 = bI
		goto al
	}
	ef = 0
	el = ef
	em = ef
	en = D
	eo = k
	ep = ee
	goto ak
l:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	aA = ed
	aB = aZ
	aC = a0
	goto g
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < E {
		goto bs
	}
	hw = m.Env.PyList_New(m, int32(0))
	a = m.M
	g = hw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bH = 0
	if g == bH {
		F = bH
		G = D
		goto b
	}
	k = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if k == 0 {
		F = bH
		G = D
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hy)+64))
	if eb == 0 {
		goto br
	}
	hz = m.G1
	hA = m.Env.Py_EnterRecursiveCall(m, hz+14230)
	a = m.M
	if hA != 0 {
		aZ = D
		a0 = k
		goto l
	}
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, u, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		a1 = ec
		goto al
	}
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		aZ = D
		a0 = k
		goto l
	}
	hC = m.G1
	hD = m.G24
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetString(m, hE, hC+53042)
	a = m.M
	aZ = D
	a0 = k
	goto l
ba:
	if j == 0 {
		goto bt
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	O = j
bv:
	gO = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[4])))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cz == 0 {
		goto bw
	}
	gQ = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, O, cy)
	a = m.M
	e = gQ
bx:
	X = 323
	if e == 0 {
		dR = X
		goto bh
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < C {
		goto by
	}
	gS = m.Env.PyList_New(m, int32(0))
	a = m.M
	f = gS
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	q = 0
	if f == q {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cQ = m.Env.PySequence_Tuple(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cQ == 0 {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if cT == 0 {
		au = q
		goto h
	}
	cU = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[4])))
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bv, gV)
	a = m.M
	if ao == 0 {
		goto bz
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		r = ao
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV + 1
	r = ao
ar:
	gZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[5])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cZ == 0 {
		goto bA
	}
	g1 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	h = g1
bB:
	if h != 0 {
		goto bC
	}
	bw = 0
	av = r
	aw = bw
	ax = q
	ay = bw
	az = bw
m:
	ab = av
	ac = aw
	ad = ax
	U = 324
	ae = e
	af = ay
	ag = az
	goto af
bb:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gI = m.G20
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, ct, gJ)
	a = m.M
	if gK != 0 {
		goto bD
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	F = cu
	G = 322
	goto b
as:
	bs = Fn3064(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if bs != 0 {
		S = bs
		goto bd
	}
	F = 0
	G = 322
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto at
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cw, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	F = cx
	G = 323
	goto b
at:
	bt = Fn3064(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	if bt != 0 {
		O = bt
		goto bv
	}
	F = 0
	G = 323
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bw:
	gR = m.Env.PyObject_GetAttr(m, O, cy)
	a = m.M
	e = gR
	goto bx
by:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = 6
	if C < cC {
		goto bF
	}
	bu = cC
bG:
	p = m.Env.PyList_New(m, bu)
	a = m.M
	if p == 0 {
		aZ = X
		a0 = e
		goto l
	}
	cD = bu << 2
	if cD == 0 {
		goto bH
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, gT, P, cD)
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + 1
bI:
	if C == 1 {
		f = p
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + 1
bJ:
	if C == 2 {
		f = p
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + 1
bK:
	if C == 3 {
		f = p
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL + 1
bL:
	if C == 4 {
		f = p
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN + 1
bM:
	if C == 5 {
		f = p
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP + 1
	f = p
	goto d
bF:
	bu = C
	goto bG
h:
	aY = 0
	av = aY
	aw = aY
	ax = au
	ay = aY
	az = aY
	goto m
bz:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gX)
	a = m.M
	if gY == 0 {
		au = q
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cX = Fn3064(m, bv)
	a = m.M
	if cX == 0 {
		au = q
		goto h
	}
	r = cX
	goto ar
bA:
	g2 = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	h = g2
	goto bB
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	c2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[4])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ap == 0 {
		goto bO
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		s = ap
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 + 1
	s = ap
av:
	g8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[6])))
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c7 == 0 {
		goto bP
	}
	ha = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, s, c6)
	a = m.M
	t = ha
bQ:
	if t != 0 {
		goto bR
	}
	c8 = 0
	av = c8
	aw = s
	ax = q
	ay = c8
	az = h
	goto m
aw:
	bF = 0
	av = bF
	aw = bF
	ax = q
	ay = bF
	az = h
	goto m
bO:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bS
	}
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c4, g6)
	a = m.M
	if g7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c5 = Fn3064(m, bx)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	s = c5
	goto av
bP:
	hb = m.Env.PyObject_GetAttr(m, s, c6)
	a = m.M
	t = hb
	goto bQ
bR:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ax
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hd = m.G32
	if hc == hd {
		goto bT
	}
	df = -2147483648
	Q = 0
	dg = cn
	Y = t
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	he = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[7])))
	if R == 0 {
		dp = Q
		dq = Y
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dh + 1
bW:
	aq = m.Env.PyObject_Vectorcall(m, Y, dg, df, R)
	a = m.M
	if Q == 0 {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if aq != 0 {
		goto bX
	}
	do = 0
	dp = do
	dq = do
bV:
	dr = 0
	av = dr
	aw = dr
	ax = dp
	ay = dq
	az = h
	goto m
bT:
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < db {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = db + 1
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aA
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	df = 1
	Q = bz
	dg = b + 80
	Y = by
	goto bU
bX:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hg = m.G32
	if hf == hg {
		goto b0
	}
	Z = 0
	dw = -2147483647
	dx = cn
	ar = h
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	hh = Fn3059(m, ar, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hh
	if Z == 0 {
		goto V
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto aC
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		goto b2
	}
	au = 0
	goto h
b0:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ds {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ds + 1
b3:
	dt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dt {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dt + 1
b4:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	Z = bB
	dw = 2
	dx = b + 80
	ar = bA
	goto b1
b2:
	hi = m.G1
	bC = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[8])))
	hk = m.Env.PyDict_SetItem(m, aa, hj, as)
	a = m.M
	if hk < bC {
		au = bC
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto aE
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if dG == 0 {
		goto b5
	}
	hm = m.G1
	hn = m.Env.Py_EnterRecursiveCall(m, hm+14230)
	a = m.M
	if hn != 0 {
		goto W
	}
	bD = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, e, at, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	dI = bD
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto aG
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aH
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a2 = b + 104
	a3 = dI
	goto k
b5:
	bE = m.Env.PyObject_Call(m, e, at, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	if bE == 0 {
		aA = bC
		aB = X
		aC = e
		goto g
	}
	dI = bE
	goto b7
W:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	aA = dH
	aB = X
	aC = e
	goto g
b6:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto W
	}
	hp = m.G1
	hq = m.G24
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, hp+53042)
	a = m.M
	goto W
be:
	hv = m.Env.PyObject_GetAttr(m, S, dP)
	a = m.M
	u = hv
	goto bf
bs:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = 6
	if E < dU {
		goto b8
	}
	bG = dU
b9:
	v = m.Env.PyList_New(m, bG)
	a = m.M
	if v == 0 {
		dV = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
		F = dV
		G = D
		goto b
	}
	dW = bG << 2
	if dW == 0 {
		goto ca
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, hx, T, dW)
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY + 1
cb:
	if E == 1 {
		g = v
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
cc:
	if E == 2 {
		g = v
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 + 1
cd:
	if E == 3 {
		g = v
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 + 1
ce:
	if E == 4 {
		g = v
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
cf:
	if E == 5 {
		g = v
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < d8 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 + 1
	g = v
	goto c
b8:
	bG = E
	goto b9
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto n
	}
	if -1 < eV {
		goto n
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hK&1073741824 == 0 {
		goto n
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if hL&64 == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if bK == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if eW < 1 {
		I = U
		goto j
	}
	bL = bK + 16
	eX = eW
ch:
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hM == H {
		goto G
	}
	eY = eX + -1
	if eY == 0 {
		I = U
		goto j
	}
	bL = bL + 4
	eX = eY
	goto ch
n:
	hO = m.Env.PyErr_GivenExceptionMatches(m, V, H)
	a = m.M
	bN = hO
	goto ag
cg:
	bM = V
ci:
	if bM == 0 {
		goto cj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if eZ != H {
		bM = eZ
		goto ci
	}
	goto G
cj:
	hN = m.G23
	bN = base.B2i32(H == hN)
	goto ag
bk:
	e3 = 0
	e4 = m.Env.PyObject_Str(m, c)
	a = m.M
	if e4 == e3 {
		w = e3
		goto f
	}
	W = e4
	goto ah
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	hT = m.G34
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	aF = Fn3059(m, hU, b+84, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	if aF == 0 {
		w = e7
		goto f
	}
	aG = 0
	Fn3094(m, aF, aG, aG, ah)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		w = aG
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		w = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aG
	goto f
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fj {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fj + 1
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto cl
	}
	bP = 0
aK:
	aJ = bP
	aK = bO
	fm = x
	goto bo
cl:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		bP = aI
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk + 1
	bP = aI
	goto aK
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	h1 = m.G34
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = Fn3059(m, h2, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	fN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	h3 = m.G5
	if ak == bS {
		y = bS
		z = bR
		A = h3
		B = fJ
		goto a
	}
	be = 0
	Fn3094(m, ak, be, be, be)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h4 = m.G5
	bT = h4
	bU = be
	bV = 318
	goto ad
}
func Fn5061(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, nk, b, nl, fF, nm, nn, no, fG, fH, aG, t, fI, fJ, fK, fL int32
	var fM, fN, bA, np, nq, nr, ns, bB, fO, bC, fP, nt, bD, nu, fQ, bE int32
	var nv, fR, bF, fS, fT, bG, fU, fV, bH, l, aa, fW, fX, bI, nw, nx int32
	var O, aH, A, ny, nz, fY, fZ, nA, f0, f1, bJ, ab, nB, nC, bK, aI int32
	var bL, bM, aJ, aK, bN, aL, bO, bP, nD, nE, f2, f3, aM, nF, aN, f4 int32
	var f5, nG, f6, f7, nH, u, f8, nI, f9, nJ, ga, nK, gb, nL, gc, nM int32
	var gd, nN, ge, nO, gf, gg, gh, bQ, gi, nP, nQ, nR, gj, bR, nS, gk int32
	var ac, nT, gl, nU, ad, ae, gm, gn, gp, gq, gr, nV, gs, nW, nX, nY int32
	var gt, af, gu, gv, gw, gx, nZ, n0, gy, n1, n2, n3, n4, gz, bS, n5 int32
	var n6, n7, n8, gA, bT, n9, oa, gB, gC, ob, oc, gD, od, gE, oe, gF int32
	var of, gG, og, P, oh, oi, aO, gH, v, gI, oj, ok, ol, bU, gJ, gK int32
	var Q, om, on, aP, gL, gM, gN, oo, op, oq, bV, gO, gP, ag, gQ, or int32
	var aQ, ah, gR, gS, gT, bW, gU, os, ot, ou, bX, gV, gW, gX, ov, bY int32
	var bZ, ow, ox, oy, b0, gY, gZ, b1, b2, g0, g1, b3, g2, oz, aR, oA int32
	var aS, b4, oB, g3, b5, b6, oC, oD, oE, b7, g4, g5, b8, b9, g6, g7 int32
	var ca, g8, oF, aT, oG, aU, cb, oH, g9, cc, cd, oI, oJ, oK, ce, ha int32
	var hb, cf, cg, hc, hd, ch, he, oL, o, oM, aV, ci, oN, hf, cj, hg int32
	var oO, oP, oQ, ck, hh, hi, hj, cl, hk, hl, cm, aW, oR, cn, co, cp int32
	var cq, oS, hm, cr, oT, oU, oV, cs, hn, ho, hp, ct, hq, hr, ai, cu int32
	var oW, oX, oY, aX, aj, hs, ht, hu, cv, hv, oZ, o0, o1, cw, hw, hx int32
	var hy, o2, cx, cy, o3, o4, o5, cz, hz, hA, cA, cB, hB, hC, cC, hD int32
	var o6, aY, o7, aZ, cD, o8, hE, cE, cF, o9, pa, pb, cG, hF, hG, cH int32
	var cI, hH, hI, cJ, hJ, pc, s, pd, a0, cK, pe, hK, cL, hL, pf, pg int32
	var ph, cM, hM, hN, cN, cO, hO, hP, cP, hQ, pi, a1, ak, hR, hS, hT int32
	var cQ, hU, pj, pk, pl, cR, hV, hW, hX, pm, cS, cT, pn, po, pp, cU int32
	var hY, hZ, cV, cW, h0, h1, cX, h2, pq, a2, pr, a3, cY, ps, h3, cZ int32
	var c0, pt, pu, pv, c1, h4, h5, c2, c3, h6, h7, c4, h8, pw, a4, px int32
	var a5, c5, py, h9, c6, c7, pz, pA, pB, c8, ia, ib, c9, da, ic, id int32
	var db, ie, pC, a6, pD, a7, dc, pE, ig, dd, de, pF, pG, pH, df, ih int32
	var ii, dg, dh, ij, ik, di, il, pI, a8, pJ, a9, dj, pK, im, dk, dl int32
	var pL, pM, pN, dm, in, io, dn, do, ip, iq, dp, ir, pO, k, pP, ba int32
	var dq, pQ, is, dr, it, pR, pS, pT, ds, iu, iv, dt, du, iw, ix, dv int32
	var dw, pU, pV, pW, bb, al, iy, iz, iA, dx, iB, pX, pY, pZ, dy, iC int32
	var iD, iE, p0, dz, iF, p1, p2, p3, dA, iG, iH, dB, dC, iI, iJ, dD int32
	var iK, p4, bc, am, iL, iM, iN, dE, iO, p5, p6, p7, dF, iP, iQ, iR int32
	var p8, dG, dH, p9, qa, qb, dI, iS, iT, dJ, dK, iU, iV, dL, iW, qc int32
	var bd, qd, be, dM, qe, iX, dN, dO, qf, qg, qh, dP, iY, iZ, dQ, dR int32
	var i0, i1, bf, qi, qj, R, qk, ql, bg, an, i2, i3, i4, dS, i5, qm int32
	var qn, qo, dT, i6, i7, i8, qp, dU, dV, qq, qr, qs, dW, i9, ja, dX int32
	var jb, jc, bh, ao, jd, qt, qu, dY, qv, je, dZ, qw, qx, qy, d0, jf int32
	var jg, d1, jh, ji, bi, qz, qA, qB, qC, bj, qD, qE, qF, qG, bk, d2 int32
	var qH, qI, B, jj, qJ, qK, C, qL, jk, qM, qN, qO, jl, jm, jn, jo int32
	var qP, d3, qQ, qR, qS, qT, qU, ap, jp, qV, qW, jq, D, qX, qY, qZ int32
	var d4, jr, q0, q1, q2, d5, js, jt, ju, jv, bl, q3, q4, q5, d6, E int32
	var q6, q7, q8, q9, ra, bm, d7, rb, rc, F, jw, rd, re, G, rf, jx int32
	var rg, rh, ri, jy, jz, jA, jB, rj, d8, rk, rl, rm, rn, ro, d9, jC int32
	var H, bn, jD, rp, rq, rr, jE, ea, rs, rt, ru, rv, aq, rw, rx, ry int32
	var rz, eb, rA, rB, ec, jF, ed, jG, jH, ee, jI, rC, rD, rE, rF, ef int32
	var jJ, jK, jL, eg, eh, jM, jN, rG, rH, rI, jO, ei, rJ, rK, rL, rM int32
	var ar, rN, rO, rP, rQ, ej, rR, rS, ek, jP, el, jQ, jR, em, jS, rT int32
	var rU, rV, rW, en, jT, jU, jV, jW, as, rX, rY, rZ, r0, eo, g, h int32
	var ep, eq, jX, r1, jY, r2, r3, r4, r5, er, jZ, j0, j1, r6, r7, es int32
	var j2, r8, r9, sa, et, j3, j4, j5, sb, sc, eu, j6, sd, se, sf, ev int32
	var j7, j8, ew, sg, sh, at, si, j9, sj, ka, sk, sl, I, ex, kb, kc int32
	var kd, sm, sn, ey, ke, so, sp, kf, kg, kh, ez, ki, kj, kk, sq, sr int32
	var au, ss, kl, st, km, su, sv, J, eA, kn, ko, kp, sw, sx, eB, kq int32
	var sy, sz, kr, ks, kt, eC, ku, kv, kw, sA, sB, av, sC, kx, sD, ky int32
	var sE, sF, K, eD, kz, kA, kB, sG, sH, eE, kC, sI, sJ, kD, kE, kF int32
	var eF, kG, kH, kI, sK, sL, aw, sM, kJ, sN, kK, sO, sP, L, eG, kL int32
	var kM, kN, ax, sQ, sR, sS, sT, eH, sU, kO, sV, sW, sX, kP, kQ, eI int32
	var eJ, kR, kS, sY, sZ, kT, s0, s1, S, kU, s2, s3, s4, eK, kV, kW int32
	var eL, kX, kY, s5, s6, T, ay, s7, s8, s9, ta, eM, tb, kZ, tc, td int32
	var te, k0, k1, eN, eO, k2, k3, k4, tf, tg, th, ti, tj, tk, eP, k5 int32
	var tl, tm, tn, eQ, k6, k7, k8, to, tp, eR, k9, tq, tr, ts, eS, la int32
	var lb, lc, tt, tu, eT, ld, tv, tw, tx, eU, le, lf, lg, ty, tz, eV int32
	var lh, tA, tB, tC, eW, li, lj, lk, tD, tE, eX, ll, tF, tG, tH, eY int32
	var lm, ln, lo, tI, tJ, eZ, lp, tK, tL, tM, e0, lq, lr, ls, tN, tO int32
	var e1, lt, tP, tQ, tR, e2, lu, lv, lw, tS, tT, e3, lx, tU, tV, tW int32
	var e4, ly, lz, lA, tX, tY, e5, lB, tZ, t0, t1, e6, lC, lD, lE, t2 int32
	var t3, e7, lF, t4, t5, t6, e8, lG, lH, e9, t7, t8, lI, az, t9, ua int32
	var ub, uc, N, ud, lJ, ue, uf, ug, fa, lK, lL, lM, lN, lO, uh, ui int32
	var U, fb, uj, uk, ul, lP, lQ, um, un, V, lR, uo, up, uq, lS, lT int32
	var bo, ur, us, ut, uu, uv, uw, W, fc, ux, uy, uz, lU, lV, uA, uB int32
	var X, fd, uC, uD, uE, lW, lX, uF, uG, Y, lY, uH, uI, uJ, lZ, l1 int32
	var fe, l2, uK, uL, uM, uN, ff, l3, l4, l5, fg, l6, i, bp, l7, uO int32
	var uP, uQ, l8, fh, uR, uS, uT, uU, aA, uV, uW, uX, uY, w, uZ, fi int32
	var l9, fj, ma, mb, fk, mc, u0, u1, u2, md, me, bq, u3, u4, mf, br int32
	var u5, u6, aB, u7, u8, Z, u9, mg, mh, fl, mi, mj, mk, fm, ml, va int32
	var vb, vc, mm, mn, j, n, mo, mp, vd, ve, vf, mq, mr, vg, vh, vi int32
	var ms, mt, vj, vk, vl, mu, mv, vm, vn, vo, mw, mx, vp, vq, vr, my int32
	var mz, vs, vt, vu, mA, mB, vv, vw, vx, mC, mD, vy, vz, vA, mE, mF int32
	var vB, vC, vD, fn, mG, vE, vF, vG, aC, vH, vI, vJ, vK, fo, vL, vM int32
	var mH, fp, mI, vN, mJ, aD, bs, mK, vO, vP, vQ, vR, fq, mL, mM, fr int32
	var fs, mN, mO, vS, vT, vU, mP, mQ, vV, vW, vX, vY, ft, mR, mS, bt int32
	var bu, mT, fu, fv, fw, vZ, v0, v1, mU, fx, fy, fz, v2, v3, v4, p int32
	var fA, fB, mV, mW, mX, mY, mZ, m0, v5, v6, v7, fC, m1, m2, m3, bv int32
	var q, r, m4, c, d, e, f, bw, m5, m6, x, aE, y, aF, bx, m7 int32
	var m8, by, m9, na, nb, nc, nd, ne, v8, nf, v9, wa, fD, ng, bz, wb int32
	var nh, ni, wc, wd, we, wf, wg, wh, nj, fE int32
	var wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	_, _, _, _, _, _, _, _, _, _, _ = nt, qL, rf, rA, rR, r1, sU, tb, ud, uZ, vL
	z = 0
	nk = m.G0
	b = nk - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	nl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[9])))
	if fF == z {
		goto bw
	}
	if fF == l0 {
		fE = z
		goto w
	}
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+101358)
	a = m.M
	fE = -1
w:
	m.G0 = b + 272
	return fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
bx:
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[9]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[10]))) = aG
	t = 1
	if aG == 0 {
		bv = t
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI + 1
by:
	fJ = m.G1
	fK = m.Env.PyImport_AddModuleRef(m, fJ+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[11]))) = fK
	if fK == 0 {
		bv = t
		goto f
	}
	fL = m.G1
	fM = m.Env.PyImport_AddModuleRef(m, fL+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[12]))) = fM
	if fM == 0 {
		bv = t
		goto f
	}
	fN = 0
	bA = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[9])))
	nq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[11])))
	nr = m.Env.PyObject_SetAttrString(m, np, bA+88218, nq)
	a = m.M
	if nr < fN {
		q = fN
		r = t
		goto c
	}
	ns = m.G7
	bB = *(*int32)(unsafe.Add(a, uint32(ns)))
	if bB&-65536 == 51314688 {
		goto x
	}
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bB)>>(uint(fO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC + 19508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC + 57751
	fP = b + 64
	nt = m.Env.PyOS_snprintf(m, fP, int32(200), bC+79204, b+fO)
	a = m.M
	bD = 0
	nu = m.Env.PyErr_WarnEx(m, bD, fP, int32(1))
	a = m.M
	if bD <= nu {
		goto x
	}
	fQ = 0
	c = bD
	d = 1
	e = fQ
	f = fQ
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m5 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m6
	if m6 != 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	x = c
	aE = d
	y = e
	aF = f
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx == 0 {
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < m7 {
		goto j
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = m8
	if m8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if by == 0 {
		goto k
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m9 {
		goto k
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = na
	if na != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nb {
		goto l
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nc
	if nc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nd {
		goto m
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ne
	if ne != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	v8 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[9])))
	if nf == 0 {
		goto bz
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[10])))
	if aF^1|base.B2i32(wa == 0) != 0 {
		bz = nf
		goto bA
	}
	fD = m.G1
	Fn5071(m, fD+19503, aE, fD+1482)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[9])))
	if ng == 0 {
		goto d
	}
	bz = ng
bA:
	wb = m.G1
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[9]))) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nh {
		goto d
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ni
	if ni != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d:
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[9])))
	if wh != 0 {
		goto bB
	}
	nj = -1
bC:
	fE = nj
	goto w
c:
	m4 = 0
	c = q
	d = r
	e = m4
	f = m4
	goto a
f:
	q = 0
	r = bv
	goto c
x:
	bE = 0
	nv = m.G1
	fR = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[13]))) = fR
	if fR == bE {
		q = bE
		r = t
		goto c
	}
	bF = 0
	fS = m.G1
	fT = m.Env.PyBytes_FromStringAndSize(m, fS+107070, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[14]))) = fT
	if fT == bF {
		q = bF
		r = t
		goto c
	}
	bG = 0
	fU = m.G1
	fV = m.Env.PyUnicode_FromStringAndSize(m, fU+107070, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[15]))) = fV
	if fV == bG {
		q = bG
		r = t
		goto c
	}
	bH = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5271))
	a = m.M
	if l == bH {
		q = bH
		r = t
		goto c
	}
	aa = l + 16
	fW = 0
	fX = fW
	bI = fW
bD:
	nw = m.G1
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+337168+bI))))
	O = fX
	aH = nx | 65280
	A = bI + 1
bE:
	if aH&1 == 0 {
		goto bF
	}
	ny = m.G1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+337168+A))))
	*(*uint8)(unsafe.Add(a, uint32(aa+O))) = uint8(nz)
	fY = 1
	aJ = O + fY
	aK = A + fY
bG:
	if 5271 <= uint32(aJ) {
		goto bH
	}
	if aH&512 == 0 {
		fX = aJ
		bI = aK
		goto bD
	}
	O = aJ
	aH = int32(uint32(aH) >> 1)
	A = aK
	goto bE
bH:
	if aK != 3068 {
		goto bI
	}
	bN = 0
	aL = bN
	bO = bN
	bP = bN
bJ:
	nD = m.G1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD+336560+aL))))
	f2 = nE & 511
	f3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, aa+bO, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM == f3 {
		aN = aM
		goto y
	}
	if uint32(bP) < 20 {
		aN = aM
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = nF
y:
	if aN != 0 {
		goto bK
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f4 {
		goto z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f5
	if f5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	q = 0
	r = 1
	goto c
bF:
	fZ = A + 2
	nA = m.G1
	f0 = nA + 337168 + A
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	bJ = f1 & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f0+1))))
	if f1 <= -1 {
		goto bL
	}
	bK = fZ
	aI = ab
	bL = bJ
A:
	bM = aI + 3
	if bM == 0 {
		goto bM
	}
	base.MemoryCopy(m, aa+O, aa+(O-(bL+aI))+-3, bM)
bM:
	aJ = bM + O
	aK = bK
	goto bG
bL:
	if !(base.I32_extend8_s(ab) < 0) {
		bK = fZ
		aI = ab & 31
		bL = ab<<2&384 + bJ
		goto A
	}
	nB = m.G1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+337168+A+2))))
	bK = A + 3
	aI = nC
	bL = ab<<7&16256 + bJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = 0
	r = m3
	goto c
bI:
	v5 = m.G1
	v6 = m.G6
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	m.Env.PyErr_SetString(m, v7, v5+77708)
	a = m.M
	fC = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		q = 0
		r = fC
		goto c
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		q = 0
		r = fC
		goto c
	}
	m3 = fC
	goto B
bN:
	nH = m.G1
	u = aa + f6
	f8 = m.Env.PyBytes_FromStringAndSize(m, u, int32(1002))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[16]))) = f8
	if f8 == 0 {
		goto e
	}
	nI = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, u+1002, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[17]))) = f9
	if f9 == 0 {
		goto e
	}
	nJ = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, u+1049, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[18]))) = ga
	if ga == 0 {
		goto e
	}
	nK = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, u+1055, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[19]))) = gb
	if gb == 0 {
		goto e
	}
	nL = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, u+1063, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[20]))) = gc
	if gc == 0 {
		goto e
	}
	nM = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, u+1069, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[21]))) = gd
	if gd == 0 {
		goto e
	}
	nN = m.G1
	ge = m.Env.PyBytes_FromStringAndSize(m, u+1077, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[22]))) = ge
	if ge == 0 {
		goto e
	}
	nO = m.G1
	gf = m.Env.PyBytes_FromStringAndSize(m, u+1094, int32(57))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[23]))) = gf
	if gf == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bQ = 136
bO:
	gi = 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+948596+bQ)))
	nR = m.Env.PyObject_Hash(m, nQ)
	a = m.M
	if nR == -1 {
		bv = gi
		goto f
	}
	gj = bQ + 4
	if gj != 764 {
		bQ = gj
		goto bO
	}
	bR = 0
	nS = m.G1
	gk = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[24]))) = gk
	if gk == bR {
		q = bR
		r = gi
		goto c
	}
	ac = 0
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT != 0 {
		p = ac
		goto b
	}
	gl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gl == 0 {
		goto h
	}
	nU = m.G1
	ad = m.Env.PyUnicode_FromStringAndSize(m, nU+95019, int32(9))
	a = m.M
	if ad == 0 {
		goto h
	}
	ae = m.Env.PyObject_GetItem(m, gl, ad)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto h
	}
	gp = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto E
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gr
	if gr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if gp == -1 {
		goto h
	}
	nV = m.G1
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[25]))) = gp
bP:
	nY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nY
	gt = 1
	af = m.Env.PyTuple_Pack(m, gt, b)
	a = m.M
	if af == 0 {
		goto bQ
	}
	gu = m.G1
	gv = Fn5062(m, 0, gu+782480, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[26]))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		gy = gv
		goto bR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[26])))
	gy = n0
bR:
	if gy != 0 {
		goto bT
	}
bQ:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 != 0 {
		fA = ac
		fB = gt
		goto n
	}
bT:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		p = ac
		goto b
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[27])))
	if n4 == 0 {
		goto F
	}
	gz = 0
	bS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[9])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[28])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[29])))
	n8 = m.Env.PyObject_SetAttr(m, n5, n6, n7)
	a = m.M
	if gz <= n8 {
		goto F
	}
	gA = 1
	c = 0
	d = gA
	e = gz
	f = gA
	goto a
bK:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG+948596+aL+136))) = aN
	f6 = bO + f2
	f7 = bP + 1
	if f7 != 149 {
		aL = aL + 4
		bO = f6
		bP = f7
		goto bJ
	}
	goto bN
e:
	mV = 1
	mW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mW {
		mZ = 0
		goto bU
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mX
	mY = 0
	if mX == mY {
		m3 = mV
		goto B
	}
	mZ = mY
bU:
	m0 = 0
	c = m0
	d = mV
	e = mZ
	f = m0
	goto a
n:
	c = fA
	d = fB
	e = 0
	f = 1
	goto a
b:
	fA = p
	fB = 1
	goto n
h:
	gs = 1
	nW = m.G1
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[25]))) = gs
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		fA = ac
		fB = gs
		goto n
	}
	goto bP
F:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		p = ac
		goto b
	}
	n9 = m.G1
	oa = m.Env.PyDict_GetItemString(m, bT, n9+19508)
	a = m.M
	if oa != 0 {
		goto bV
	}
	gB = 0
	gC = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[9])))
	oc = m.Env.PyDict_SetItemString(m, bT, gC+19508, ob)
	a = m.M
	if oc < gB {
		p = gB
		goto b
	}
bV:
	gD = 0
	od = Fn5063(m)
	a = m.M
	if od < gD {
		p = gD
		goto b
	}
	gE = 0
	oe = Fn5064(m)
	a = m.M
	if oe < gE {
		p = gE
		goto b
	}
	gF = 0
	of = Fn5065(m)
	a = m.M
	if of < gF {
		p = gF
		goto b
	}
	gG = 0
	og = Fn5066(m)
	a = m.M
	if og < gG {
		p = gG
		goto b
	}
	P = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[30])))
	aO = Fn5067(m, oi, P, P, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	if aO == P {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	gH = 0
	v = 1
	gI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[10])))
	ok = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[30])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aO)
	a = m.M
	if !(gH <= ol) {
		c = gH
		d = 1
		e = 0
		f = v
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[31])))
	aP = Fn5067(m, on, Q, Q, Q, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	gL = 2
	if aP == 0 {
		c = Q
		d = gL
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	gM = 0
	gN = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[10])))
	op = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[31])))
	oq = m.Env.PyDict_SetItem(m, oo, op, aP)
	a = m.M
	if !(gM <= oq) {
		c = 0
		d = gL
		e = gM
		f = v
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto H
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gQ = m.G1
	wi = *(*int64)(unsafe.Add(a, uint32(gQ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wi
	or = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[33])))
	aQ = Fn5067(m, or, b+64, 2, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ah = 3
	if aQ == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[34])))
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[32])))
	bW = Fn5068(m, aQ, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	if bW == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	gU = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[10])))
	ou = m.Env.PyDict_SetItem(m, ot, gT, bW)
	a = m.M
	if !(gU <= ou) {
		c = gU
		d = ah
		e = 0
		f = v
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gV {
		goto I
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gW
	if gW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn5068(m, ov, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if bY == 0 {
		c = gX
		d = ah
		e = 0
		f = v
		goto a
	}
	bZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[10])))
	oy = m.Env.PyDict_SetItem(m, ox, gS, bY)
	a = m.M
	if oy < bZ {
		c = bZ
		d = ah
		e = bZ
		f = v
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gY {
		goto J
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gZ
	if gZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g0 {
		goto K
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g1
	if g1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	g2 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oz
	aR = 1
	oA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[36])))
	aS = Fn5067(m, oA, b+64, aR, b3, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b4 = 4
	if aS == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	oB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[35])))
	b5 = Fn5068(m, aS, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if b5 == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	b6 = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[10])))
	oE = m.Env.PyDict_SetItem(m, oD, g3, b5)
	a = m.M
	if oE < b6 {
		c = b6
		d = b4
		e = b6
		f = aR
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto L
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
L:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g6 {
		goto M
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g7
	if g7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
M:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	g8 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	aT = 1
	oG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[38])))
	aU = Fn5067(m, oG, b+64, aT, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cb = 5
	if aU == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	oH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[37])))
	cc = Fn5068(m, aU, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	if cc == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	cd = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[10])))
	oK = m.Env.PyDict_SetItem(m, oJ, g9, cc)
	a = m.M
	if oK < cd {
		c = cd
		d = cb
		e = cd
		f = aT
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	he = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oL
	o = 1
	oM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[40])))
	aV = Fn5067(m, oM, b+64, o, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ci = 6
	if aV == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	oN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[39])))
	cj = Fn5068(m, aV, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if cj == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	hg = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[10])))
	oQ = m.Env.PyDict_SetItem(m, oP, hf, cj)
	a = m.M
	if !(hg <= oQ) {
		c = 0
		d = ci
		e = hg
		f = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto P
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	aW = m.G1
	wj = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wl
	oR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[44])))
	cn = Fn5067(m, oR, b+64, 6, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = 7
	if cn == 0 {
		c = hj
		d = co
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	cp = m.G1
	wm = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wo
	cq = 0
bW:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hm = *(*int32)(unsafe.Add(a, uint32(b+64+cq)))
	cr = Fn5068(m, oS, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	if cr == 0 {
		ep = co
		eq = o
		goto o
	}
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[10])))
	oV = m.Env.PyDict_SetItem(m, oU, hm, cr)
	a = m.M
	if oV < 0 {
		ep = co
		eq = o
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto R
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hp = cq + 4
	if hp != 24 {
		cq = hp
		goto bW
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hq {
		goto S
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hr
	if hr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cu = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47])))
	aX = Fn5067(m, oY, b+64, 2, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	aj = 15
	if aX != 0 {
		goto bX
	}
	c = ai
	d = aj
	e = 0
	f = o
	goto a
p:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5075(m, ao, v2, v3, v4)
	a = m.M
	c = fx
	d = fy
	e = fz
	f = 1
	goto a
T:
	fx = bj
	fy = mU
	fz = 0
	goto p
q:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5075(m, ap, vZ, v0, v1)
	a = m.M
	c = fu
	d = fv
	e = fw
	f = 1
	goto a
U:
	fu = E
	fv = mT
	fw = 0
	goto q
i:
	x = 0
	aE = bt
	y = bu
	aF = 1
	goto g
bY:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	jY = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r4 = m.G42
	r5 = m.Env.PyDict_SetItem(m, r3, r4, r2)
	a = m.M
	if jY <= r5 {
		goto bZ
	}
	c = 0
	d = h
	e = jY
	f = g
	goto a
o:
	jX = 0
	c = jX
	d = ep
	e = jX
	f = eq
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[46])))
	hu = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[45])))
	cv = Fn5068(m, aX, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv == 0 {
		c = ai
		d = aj
		e = 0
		f = o
		goto a
	}
	hv = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[10])))
	o1 = m.Env.PyDict_SetItem(m, o0, hu, cv)
	a = m.M
	if !(hv <= o1) {
		c = hv
		d = aj
		e = 0
		f = o
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
V:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hy
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cx = Fn5068(m, o2, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	if cx == 0 {
		c = hy
		d = aj
		e = 0
		f = o
		goto a
	}
	cy = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[10])))
	o5 = m.Env.PyDict_SetItem(m, o4, ht, cx)
	a = m.M
	if o5 < cy {
		c = cy
		d = aj
		e = cy
		f = o
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hz {
		goto W
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hA
	if hA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hB {
		goto X
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hC
	if hC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hD = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o6
	aY = 1
	o7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[49])))
	aZ = Fn5067(m, o7, b+64, aY, cC, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cD = 16
	if aZ == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	o8 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[48])))
	cE = Fn5068(m, aZ, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if cE == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	cF = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[10])))
	pb = m.Env.PyDict_SetItem(m, pa, hE, cE)
	a = m.M
	if pb < cF {
		c = cF
		d = cD
		e = cF
		f = aY
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hF {
		goto Y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = hG
	if hG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Z:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	hJ = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pc
	s = 1
	pd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[51])))
	a0 = Fn5067(m, pd, b+64, s, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = 17
	if a0 == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	pe = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[50])))
	cL = Fn5068(m, a0, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	if cL == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	hL = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[10])))
	ph = m.Env.PyDict_SetItem(m, pg, hK, cL)
	a = m.M
	if !(hL <= ph) {
		c = 0
		d = cK
		e = hL
		f = s
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hM {
		goto aa
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hN
	if hN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aa:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hO {
		goto ab
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hP
	if hP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ab:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	hQ = m.G1
	wp = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wp
	pi = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[53])))
	a1 = Fn5067(m, pi, b+64, 2, cP, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ak = 18
	if a1 == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[54])))
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	cQ = Fn5068(m, a1, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	if cQ == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	hU = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[10])))
	pl = m.Env.PyDict_SetItem(m, pk, hT, cQ)
	a = m.M
	if !(hU <= pl) {
		c = hU
		d = ak
		e = 0
		f = s
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hV {
		goto ac
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hW
	if hW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ac:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hX
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = Fn5068(m, pm, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	if cS == 0 {
		c = hX
		d = ak
		e = 0
		f = s
		goto a
	}
	cT = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[10])))
	pp = m.Env.PyDict_SetItem(m, po, hS, cS)
	a = m.M
	if pp < cT {
		c = cT
		d = ak
		e = cT
		f = s
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hY {
		goto ad
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hZ
	if hZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < h0 {
		goto ae
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = h1
	if h1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ae:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	h2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pq
	a2 = 1
	pr = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[56])))
	a3 = Fn5067(m, pr, b+64, a2, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	cY = 19
	if a3 == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	ps = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[55])))
	cZ = Fn5068(m, a3, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	c0 = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[10])))
	pv = m.Env.PyDict_SetItem(m, pu, h3, cZ)
	a = m.M
	if pv < c0 {
		c = c0
		d = cY
		e = c0
		f = a2
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h4 {
		goto af
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = h5
	if h5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h6 {
		goto ag
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h7
	if h7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ag:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	a4 = 1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[58])))
	a5 = Fn5067(m, px, b+64, a4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	c5 = 21
	if a5 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	py = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[57])))
	c6 = Fn5068(m, a5, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	if c6 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	c7 = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[10])))
	pB = m.Env.PyDict_SetItem(m, pA, h9, c6)
	a = m.M
	if pB < c7 {
		c = c7
		d = c5
		e = c7
		f = a4
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ah:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ic = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ic {
		goto ai
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = id
	if id != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ie = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pC
	a6 = 1
	pD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[60])))
	a7 = Fn5067(m, pD, b+64, a6, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dc = 22
	if a7 == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	pE = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[59])))
	dd = Fn5068(m, a7, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	de = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[10])))
	pH = m.Env.PyDict_SetItem(m, pG, ig, dd)
	a = m.M
	if pH < de {
		c = de
		d = dc
		e = de
		f = a6
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ih {
		goto aj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ii
	if ii != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ij {
		goto ak
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik
	if ik != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ak:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	il = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	a8 = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[62])))
	a9 = Fn5067(m, pJ, b+64, a8, di, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dj = 23
	if a9 == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	pK = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[61])))
	dk = Fn5068(m, a9, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	if dk == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	dl = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[10])))
	pN = m.Env.PyDict_SetItem(m, pM, im, dk)
	a = m.M
	if pN < dl {
		c = dl
		d = dj
		e = dl
		f = a8
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	in = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < in {
		goto al
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = io
	if io != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
al:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ip {
		goto am
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iq
	if iq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dp
	ir = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pO
	k = 1
	pP = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[64])))
	ba = Fn5067(m, pP, b+64, k, dp, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	dq = 24
	if ba == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	pQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[63])))
	dr = Fn5068(m, ba, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	if dr == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	it = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[10])))
	pT = m.Env.PyDict_SetItem(m, pS, is, dr)
	a = m.M
	if !(it <= pT) {
		c = 0
		d = dq
		e = it
		f = k
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto an
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = iv
	if iv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iw {
		goto ao
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ix
	if ix != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ao:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[67])))
	bb = Fn5067(m, pW, b+64, 2, dv, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	al = 25
	if bb == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[66])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[65])))
	dx = Fn5068(m, bb, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	if dx == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	iB = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[10])))
	pZ = m.Env.PyDict_SetItem(m, pY, iA, dx)
	a = m.M
	if !(iB <= pZ) {
		c = iB
		d = al
		e = 0
		f = k
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dz = Fn5068(m, p0, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz == 0 {
		c = iE
		d = al
		e = 0
		f = k
		goto a
	}
	iF = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[10])))
	p3 = m.Env.PyDict_SetItem(m, p2, iz, dz)
	a = m.M
	if !(iF <= p3) {
		c = 0
		d = al
		e = iF
		f = k
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ar:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	iK = m.G1
	wq = *(*int64)(unsafe.Add(a, uint32(iK)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wq
	p4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[69])))
	bc = Fn5067(m, p4, b+64, 2, dD, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	am = 26
	if bc == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[70])))
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[68])))
	dE = Fn5068(m, bc, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	if dE == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	iO = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[10])))
	p7 = m.Env.PyDict_SetItem(m, p6, iN, dE)
	a = m.M
	if !(iO <= p7) {
		c = 0
		d = am
		e = iO
		f = k
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iP {
		goto as
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iQ
	if iQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
as:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iR
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = Fn5068(m, p8, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	if dG == 0 {
		c = 0
		d = am
		e = iR
		f = k
		goto a
	}
	dH = 0
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[10])))
	qb = m.Env.PyDict_SetItem(m, qa, iM, dG)
	a = m.M
	if qb < dH {
		c = dH
		d = am
		e = dH
		f = k
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto at
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iU {
		goto au
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = iV
	if iV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
au:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	iW = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qc
	bd = 1
	qd = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[72])))
	be = Fn5067(m, qd, b+64, bd, dL, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	dM = 27
	if be == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	qe = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[71])))
	dN = Fn5068(m, be, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	dO = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[10])))
	qh = m.Env.PyDict_SetItem(m, qg, iX, dN)
	a = m.M
	if qh < dO {
		c = dO
		d = dM
		e = dO
		f = bd
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
av:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i0 {
		goto aw
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i1
	if i1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	R = 1
	qk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[75])))
	ql = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
	bg = Fn5067(m, qk, b+64, 2, ql, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	an = 29
	if bg == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[74])))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[73])))
	dS = Fn5068(m, bg, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	if dS == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	i5 = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[10])))
	qo = m.Env.PyDict_SetItem(m, qn, i4, dS)
	a = m.M
	if !(i5 <= qo) {
		c = 0
		d = an
		e = i5
		f = R
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < i6 {
		goto ax
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = i7
	if i7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ax:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = Fn5068(m, qp, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	if dU == 0 {
		c = 0
		d = an
		e = i8
		f = R
		goto a
	}
	dV = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[10])))
	qs = m.Env.PyDict_SetItem(m, qr, i3, dU)
	a = m.M
	if qs < dV {
		c = dV
		d = an
		e = dV
		f = R
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
az:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5069(m, ao, b+60, b+48, b+44)
	a = m.M
	jd = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[78])))
	dY = Fn5067(m, qu, b+64, 1, bh, bh)
	a = m.M
	if dY == bh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[77])))
	dZ = Fn5068(m, dY, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ == 0 {
		goto r
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[10])))
	qy = m.Env.PyDict_SetItem(m, qx, je, dZ)
	a = m.M
	if qy < 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jh {
		goto aB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ji
	if ji != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	qz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5060(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5060(m, qA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	qB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5060(m, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
b0:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5069(m, ap, b+44, b+48, b+60)
	a = m.M
	jp = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[79])))
	jq = 0
	D = Fn5067(m, qW, b+64, 1, jq, jq)
	a = m.M
	if D != 0 {
		goto b1
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = qX
aC:
	E = 0
	Fn5060(m, E)
	a = m.M
	Fn5060(m, E)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5060(m, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5060(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn5060(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = Fn5070(m, ap, q9)
	a = m.M
	if ra != 0 {
		goto b2
	}
	mT = 45
	goto U
r:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5060(m, qC)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	qD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5060(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	qE = m.G3
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = Fn5070(m, ao, qF)
	a = m.M
	if qG == 0 {
		mU = 36
		goto T
	}
	bk = m.G1
	Fn5071(m, bk+19508, 36, bk+1482)
	a = m.M
	Fn5072(m, ao, b+56, b+52, b+40)
	a = m.M
	d2 = 39
	qH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[77])))
	qI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	B = Fn5073(m, qH, qI)
	a = m.M
	if B == 0 {
		mU = d2
		goto T
	}
	jj = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[77])))
	qK = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[13])))
	C = Fn5074(m, qJ, qK, B)
	a = m.M
	if C == 0 {
		fx = bj
		fy = d2
		fz = B
		goto p
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[10])))
	qN = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[77])))
	qO = m.Env.PyDict_SetItem(m, qM, qN, C)
	a = m.M
	if !(0 <= qO) {
		fx = C
		fy = d2
		fz = B
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto aD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	jn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jn {
		goto aE
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jo
	if jo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5060(m, qP)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5060(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d3
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5060(m, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	qS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5075(m, ao, qS, qT, qU)
	a = m.M
	goto b0
aF:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	if d9 != 0 {
		goto b3
	}
	bt = 53
	bu = 0
	goto i
b1:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[77])))
	d4 = Fn5068(m, D, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	if d4 == 0 {
		d6 = D
		goto aC
	}
	jr = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[10])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[81])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, d4)
	a = m.M
	if q2 < 0 {
		d6 = D
		goto aC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	js = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < js {
		goto aG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jt
	if jt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		goto aH
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5060(m, q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5060(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5060(m, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto aF
b2:
	bm = m.G1
	Fn5071(m, bm+19508, 45, bm+1482)
	a = m.M
	Fn5072(m, ap, b+40, b+52, b+56)
	a = m.M
	d7 = 48
	rb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	rc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	F = Fn5073(m, rb, rc)
	a = m.M
	if F == 0 {
		mT = d7
		goto U
	}
	jw = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[81])))
	re = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[13])))
	G = Fn5074(m, rd, re, F)
	a = m.M
	if G == 0 {
		fu = E
		fv = d7
		fw = F
		goto q
	}
	rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jx = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[10])))
	rh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[81])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, G)
	a = m.M
	if !(0 <= ri) {
		fu = G
		fv = d7
		fw = F
		goto q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto aI
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	jA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jA {
		goto aJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jB
	if jB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5060(m, rj)
	a = m.M
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5060(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5060(m, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	rm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5075(m, ap, rm, rn, ro)
	a = m.M
	goto aF
b3:
	jC = 0
	H = 1
	bn = 53
	jD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[82])))
	rq = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[83])))
	rr = m.Env.PyDict_SetItem(m, d9, rp, rq)
	a = m.M
	if !(jC <= rr) {
		c = 0
		d = bn
		e = jC
		f = H
		goto a
	}
	jE = m.G1
	ea = 0
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[84])))
	ru = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[85])))
	rv = m.Env.PyDict_SetItem(m, rs, rt, ru)
	a = m.M
	if !(ea <= rv) {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	aq = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
	rx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
	ry = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	rz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[87])))
	eb = Fn5076(m, aq+782352, rw, rx, ry, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if eb == 0 {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(rB)+76)) = ec
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jF + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jH
	if jH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
s:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	jI = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[10])))
	rD = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[86])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rF = m.Env.PyDict_SetItem(m, rC, rD, rE)
	a = m.M
	if !(ee <= rF) {
		c = 0
		d = bn
		e = ee
		f = H
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jJ {
		goto aK
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jK
	if jK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aK:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jL
	eg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = 59
	if eg == 0 {
		c = 0
		d = eh
		e = jL
		f = H
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[88])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[37])))
	rI = m.Env.PyDict_SetItem(m, eg, rG, rH)
	a = m.M
	if !(jM <= rI) {
		c = 0
		d = eh
		e = jM
		f = H
		goto a
	}
	jO = m.G1
	ei = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[84])))
	rL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[89])))
	rM = m.Env.PyDict_SetItem(m, rJ, rK, rL)
	a = m.M
	if rM < ei {
		c = ei
		d = eh
		e = ei
		f = H
		goto a
	}
	ar = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	rO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[80])))
	rP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[91])))
	ej = Fn5076(m, ar+782368, rN, rO, rP, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if ej == 0 {
		bt = 59
		bu = 0
		goto i
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(rS)+76)) = ek
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jP + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
t:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	jS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[10])))
	rU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[90])))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rW = m.Env.PyDict_SetItem(m, rT, rU, rV)
	a = m.M
	if !(em <= rW) {
		c = em
		d = 59
		e = 0
		f = 1
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jT {
		goto aL
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jU
	if jU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aL:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	jW = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW == 0 {
		bt = 85
		bu = jV
		goto i
	}
	as = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	rY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[80])))
	rZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	r0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	eo = Fn5076(m, as+782384, rX, rY, rZ, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	g = 1
	h = 85
	if eo != 0 {
		goto bY
	}
	ep = h
	eq = g
	goto o
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jZ {
		goto aM
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = j0
	if j0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aM:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[77])))
	es = Fn5077(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	if es == 0 {
		c = j1
		d = 86
		e = 0
		f = g
		goto a
	}
	j2 = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r9 = m.G33
	sa = m.Env.PyDict_SetItem(m, r8, es, r9)
	a = m.M
	if !(j2 <= sa) {
		c = 0
		d = h
		e = j2
		f = g
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[81])))
	eu = Fn5077(m, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	if eu == 0 {
		c = j5
		d = 87
		e = 0
		f = g
		goto a
	}
	j6 = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = m.G33
	sf = m.Env.PyDict_SetItem(m, sd, eu, se)
	a = m.M
	if !(j6 <= sf) {
		c = 0
		d = h
		e = j6
		f = g
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j7 {
		goto aO
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8
	if j8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aO:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[31])))
	at = Fn5077(m, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	if at == ew {
		goto aP
	}
	si = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[94])))
	sj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ka == 0 {
		goto b4
	}
	sk = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, at, j9)
	a = m.M
	I = sk
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I == 0 {
		goto aP
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kb = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kb {
		goto aQ
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kc
	if kc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[86])))
	ey = Fn5077(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	if ey != 0 {
		goto b6
	}
	c = 0
	d = 88
	e = kd
	f = g
	goto a
aP:
	c = ew
	d = 88
	e = 0
	f = g
	goto a
b4:
	sl = m.Env.PyObject_GetAttr(m, at, j9)
	a = m.M
	I = sl
	goto b5
b6:
	ke = 0
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sp = m.Env.PyDict_SetItem(m, so, I, ey)
	a = m.M
	if !(ke <= sp) {
		c = 0
		d = h
		e = ke
		f = g
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kf {
		goto aR
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kg
	if kg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ki {
		goto aS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kj
	if kj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aS:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[31])))
	au = Fn5077(m, sr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	if au == kk {
		goto aT
	}
	ss = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[31])))
	st = *(*int32)(unsafe.Add(a, uint32(au)+4))
	km = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if km == 0 {
		goto b7
	}
	su = m.T0[km].(func(*base.Module, int32, int32) int32)(m, au, kl)
	a = m.M
	J = su
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		goto aT
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kn {
		goto aU
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ko
	if ko != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[86])))
	eB = Fn5077(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	if eB != 0 {
		goto b9
	}
	c = 0
	d = 89
	e = kp
	f = g
	goto a
aT:
	c = kh
	d = 89
	e = 0
	f = g
	goto a
b7:
	sv = m.Env.PyObject_GetAttr(m, au, kl)
	a = m.M
	J = sv
	goto b8
b9:
	kq = 0
	sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = m.Env.PyDict_SetItem(m, sy, J, eB)
	a = m.M
	if !(kq <= sz) {
		c = 0
		d = h
		e = kq
		f = g
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ks
	if ks != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kt
	eC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ku {
		goto aW
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kv
	if kv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aW:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[31])))
	av = Fn5077(m, sB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	if av == kw {
		goto aX
	}
	sC = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[95])))
	sD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if ky == 0 {
		goto ca
	}
	sE = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	K = sE
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto aX
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aY:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[86])))
	eE = Fn5077(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	if eE != 0 {
		goto cc
	}
	c = 0
	d = 90
	e = kB
	f = g
	goto a
aX:
	c = kt
	d = 90
	e = 0
	f = g
	goto a
ca:
	sF = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	K = sF
	goto cb
cc:
	kC = 0
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = m.Env.PyDict_SetItem(m, sI, K, eE)
	a = m.M
	if !(kC <= sJ) {
		c = 0
		d = h
		e = kC
		f = g
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kF
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kG {
		goto a0
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kH
	if kH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
a0:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[31])))
	aw = Fn5077(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	if aw == kI {
		goto a1
	}
	sM = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[96])))
	sN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	if kK == 0 {
		goto cd
	}
	sO = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aw, kJ)
	a = m.M
	L = sO
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kL {
		goto a2
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kM
	if kM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a2:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	ax = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92])))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[80])))
	sS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	sT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
	eH = Fn5076(m, ax+782400, sQ, sR, sS, sT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	if eH != 0 {
		goto cf
	}
	c = 0
	d = 91
	e = kN
	f = g
	goto a
a1:
	c = kF
	d = 91
	e = 0
	f = g
	goto a
cd:
	sP = m.Env.PyObject_GetAttr(m, aw, kJ)
	a = m.M
	L = sP
	goto ce
cf:
	sU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	kO = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sX = m.Env.PyDict_SetItem(m, sV, L, sW)
	a = m.M
	if !(kO <= sX) {
		c = 0
		d = h
		e = kO
		f = g
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kP {
		goto a3
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kQ
	if kQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kR {
		goto a4
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kS
	if kS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[37])))
	kT = Fn5077(m, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	if kT == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[90])))
	S = Fn5077(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	if S == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	kU = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s4 = m.Env.PyDict_SetItem(m, s2, s3, S)
	a = m.M
	if !(kU <= s4) {
		c = 0
		d = h
		e = kU
		f = g
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kV {
		goto a5
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kW
	if kW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a5:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	kX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kX {
		goto a6
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kY
	if kY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[39])))
	T = Fn5077(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	ay = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	ta = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	eM = Fn5076(m, ay+782416, s7, s8, s9, ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	if eM == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	kZ = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	td = *(*int32)(unsafe.Add(a, uint32(b)+52))
	te = m.Env.PyDict_SetItem(m, tc, T, td)
	a = m.M
	if !(kZ <= te) {
		c = 0
		d = h
		e = kZ
		f = g
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k0 {
		goto a7
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k1
	if k1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k2 {
		goto a8
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k3
	if k3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a8:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tg = m.G11
	th = m.G45
	ti = m.Env.PyDict_SetItem(m, tf, th, tg)
	a = m.M
	if !(k4 <= ti) {
		c = eN
		d = h
		e = 0
		f = g
		goto a
	}
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[34])))
	eP = Fn5077(m, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	if eP == 0 {
		c = eN
		d = 95
		e = 0
		f = g
		goto a
	}
	k5 = 0
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tm = m.G11
	tn = m.Env.PyDict_SetItem(m, tl, eP, tm)
	a = m.M
	if !(k5 <= tn) {
		c = 0
		d = h
		e = k5
		f = g
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k6 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a9:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k8
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[50])))
	eR = Fn5077(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	if eR == 0 {
		c = k8
		d = 96
		e = 0
		f = g
		goto a
	}
	k9 = 0
	tq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tr = m.G11
	ts = m.Env.PyDict_SetItem(m, tq, eR, tr)
	a = m.M
	if !(k9 <= ts) {
		c = 0
		d = h
		e = k9
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	la = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < la {
		goto ba
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb
	if lb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ba:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lc
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[41])))
	eT = Fn5077(m, tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	if eT == 0 {
		c = lc
		d = 97
		e = 0
		f = g
		goto a
	}
	ld = 0
	tv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tw = m.G33
	tx = m.Env.PyDict_SetItem(m, tv, eT, tw)
	a = m.M
	if !(ld <= tx) {
		c = 0
		d = h
		e = ld
		f = g
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < le {
		goto bb
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lf
	if lf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bb:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[99])))
	eV = Fn5077(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	if eV == 0 {
		c = lg
		d = 98
		e = 0
		f = g
		goto a
	}
	lh = 0
	tA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tB = m.G33
	tC = m.Env.PyDict_SetItem(m, tA, eV, tB)
	a = m.M
	if !(lh <= tC) {
		c = 0
		d = h
		e = lh
		f = g
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	li = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < li {
		goto bc
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lj
	if lj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bc:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[42])))
	eX = Fn5077(m, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if eX == 0 {
		c = lk
		d = 99
		e = 0
		f = g
		goto a
	}
	ll = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = m.G33
	tH = m.Env.PyDict_SetItem(m, tF, eX, tG)
	a = m.M
	if !(ll <= tH) {
		c = 0
		d = h
		e = ll
		f = g
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lm = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lm {
		goto bd
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ln
	if ln != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bd:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[100])))
	eZ = Fn5077(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	if eZ == 0 {
		c = lo
		d = 100
		e = 0
		f = g
		goto a
	}
	lp = 0
	tK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = m.G33
	tM = m.Env.PyDict_SetItem(m, tK, eZ, tL)
	a = m.M
	if !(lp <= tM) {
		c = 0
		d = h
		e = lp
		f = g
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lq {
		goto be
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lr
	if lr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
be:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ls
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[43])))
	e1 = Fn5077(m, tO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		c = ls
		d = 101
		e = 0
		f = g
		goto a
	}
	lt = 0
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tQ = m.G33
	tR = m.Env.PyDict_SetItem(m, tP, e1, tQ)
	a = m.M
	if !(lt <= tR) {
		c = 0
		d = h
		e = lt
		f = g
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lu {
		goto bf
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lv
	if lv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bf:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[101])))
	e3 = Fn5077(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	if e3 == 0 {
		c = lw
		d = 102
		e = 0
		f = g
		goto a
	}
	lx = 0
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tV = m.G33
	tW = m.Env.PyDict_SetItem(m, tU, e3, tV)
	a = m.M
	if !(lx <= tW) {
		c = 0
		d = h
		e = lx
		f = g
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ly {
		goto bg
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lz
	if lz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bg:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[66])))
	e5 = Fn5077(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	if e5 == 0 {
		c = lA
		d = 103
		e = 0
		f = g
		goto a
	}
	lB = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = m.G33
	t1 = m.Env.PyDict_SetItem(m, tZ, e5, t0)
	a = m.M
	if !(lB <= t1) {
		c = 0
		d = h
		e = lB
		f = g
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bh:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[45])))
	e7 = Fn5077(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	if e7 == 0 {
		c = lE
		d = 104
		e = 0
		f = g
		goto a
	}
	lF = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t5 = m.G33
	t6 = m.Env.PyDict_SetItem(m, t4, e7, t5)
	a = m.M
	if !(lF <= t6) {
		c = 0
		d = h
		e = lF
		f = g
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bi:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[48])))
	lI = Fn5077(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	if lI == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	az = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	ua = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[80])))
	ub = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	uc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[102])))
	N = Fn5076(m, az+782432, t9, ua, ub, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lJ = 0
	ue = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ug = m.Env.PyDict_SetItem(m, ue, uf, N)
	a = m.M
	if !(lJ <= ug) {
		c = 0
		d = h
		e = lJ
		f = g
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bj:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lN {
		goto bk
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[68])))
	U = Fn5077(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	if U == 0 {
		c = lM
		d = 106
		e = 0
		f = g
		goto a
	}
	fb = 0
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uk = m.G33
	ul = m.Env.PyDict_SetItem(m, uj, U, uk)
	a = m.M
	if !(fb <= ul) {
		c = fb
		d = h
		e = 0
		f = g
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lP {
		goto bl
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lQ
	if lQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[70])))
	V = Fn5077(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	if V == 0 {
		c = fb
		d = 107
		e = 0
		f = g
		goto a
	}
	lR = 0
	uo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	up = m.G33
	uq = m.Env.PyDict_SetItem(m, uo, V, up)
	a = m.M
	if !(lR <= uq) {
		c = 0
		d = h
		e = lR
		f = g
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lS {
		goto bm
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lT
	if lT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	us = m.G11
	ut = m.G44
	uu = m.Env.PyDict_SetItem(m, ur, ut, us)
	a = m.M
	if !(bo <= uu) {
		c = bo
		d = h
		e = 0
		f = g
		goto a
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[55])))
	W = Fn5077(m, uw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W == 0 {
		c = bo
		d = 109
		e = 0
		f = g
		goto a
	}
	fc = 0
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = m.G33
	uz = m.Env.PyDict_SetItem(m, ux, W, uy)
	a = m.M
	if !(fc <= uz) {
		c = fc
		d = h
		e = 0
		f = g
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lU {
		goto bn
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lV
	if lV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[73])))
	X = Fn5077(m, uB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		c = fc
		d = 110
		e = 0
		f = g
		goto a
	}
	fd = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uD = m.G33
	uE = m.Env.PyDict_SetItem(m, uC, X, uD)
	a = m.M
	if !(fd <= uE) {
		c = fd
		d = h
		e = 0
		f = g
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lW {
		goto bo
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lX
	if lX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[65])))
	Y = Fn5077(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if Y == 0 {
		c = fd
		d = 111
		e = 0
		f = g
		goto a
	}
	lY = 0
	uH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uI = m.G33
	uJ = m.Env.PyDict_SetItem(m, uH, Y, uI)
	a = m.M
	if !(lY <= uJ) {
		c = 0
		d = h
		e = lY
		f = g
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		goto bp
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l1
	if l1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fe
	l2 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[10])))
	uL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[103])))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uN = m.Env.PyDict_SetItem(m, uK, uL, uM)
	a = m.M
	if !(fe <= uN) {
		c = fe
		d = 84
		e = 0
		f = g
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l3 {
		goto bq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = l4
	if l4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bq:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	fg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg == 0 {
		bt = 115
		bu = l5
		goto i
	}
	l6 = 0
	i = 1
	bp = 115
	l7 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[104])))
	uP = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[105])))
	uQ = m.Env.PyDict_SetItem(m, fg, uO, uP)
	a = m.M
	if !(l6 <= uQ) {
		c = 0
		d = bp
		e = l6
		f = i
		goto a
	}
	l8 = m.G1
	fh = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[84])))
	uT = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[106])))
	uU = m.Env.PyDict_SetItem(m, uR, uS, uT)
	a = m.M
	if !(fh <= uU) {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	aA = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	uW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80])))
	uX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	uY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	w = Fn5076(m, aA+782448, uV, uW, uX, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w == 0 {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	uZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = fi
	l9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < l9 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = l9 + 1
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
u:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	mc = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[10])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[107])))
	u2 = m.Env.PyDict_SetItem(m, u0, u1, w)
	a = m.M
	if !(fk <= u2) {
		c = 0
		d = bp
		e = fk
		f = i
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[107])))
	mf = Fn5077(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	br = 126
	if mf == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[103])))
	aB = Fn5077(m, u6)
	a = m.M
	if aB == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = Fn5078(m, u8, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5060(m, u9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mg {
		goto bs
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mh
	if mh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bt:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mk
	if Z == 0 {
		c = 0
		d = br
		e = mk
		f = i
		goto a
	}
	fm = 0
	ml = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[10])))
	vb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[109])))
	vc = m.Env.PyDict_SetItem(m, va, vb, Z)
	a = m.M
	if !(fm <= vc) {
		c = fm
		d = br
		e = 0
		f = i
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mm {
		goto bu
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mn
	if mn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	j = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	n = 129
	if j == 0 {
		c = fm
		d = n
		e = 0
		f = i
		goto a
	}
	mo = 0
	mp = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[110])))
	ve = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[111])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(mo <= vf) {
		c = 0
		d = n
		e = mo
		f = i
		goto a
	}
	mq = 0
	mr = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[112])))
	vh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[113])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(mq <= vi) {
		c = 0
		d = n
		e = mq
		f = i
		goto a
	}
	ms = 0
	mt = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[114])))
	vk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[115])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(ms <= vl) {
		c = 0
		d = n
		e = ms
		f = i
		goto a
	}
	mu = 0
	mv = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[116])))
	vn = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[117])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(mu <= vo) {
		c = 0
		d = n
		e = mu
		f = i
		goto a
	}
	mw = 0
	mx = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[118])))
	vq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[119])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(mw <= vr) {
		c = 0
		d = n
		e = mw
		f = i
		goto a
	}
	my = 0
	mz = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[120])))
	vt = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[121])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(my <= vu) {
		c = 0
		d = n
		e = my
		f = i
		goto a
	}
	mA = 0
	mB = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[122])))
	vw = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[123])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(mA <= vx) {
		c = 0
		d = n
		e = mA
		f = i
		goto a
	}
	mC = 0
	mD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[124])))
	vz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[125])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(mC <= vA) {
		c = 0
		d = n
		e = mC
		f = i
		goto a
	}
	mE = 0
	mF = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[126])))
	vC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[127])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(mE <= vD) {
		c = 0
		d = n
		e = mE
		f = i
		goto a
	}
	fn = 0
	mG = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[84])))
	vF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[54])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(fn <= vG) {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	aC = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[128])))
	vI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	vJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	vK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[129])))
	fo = Fn5076(m, aC+782464, vH, vI, vJ, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	if fo == 0 {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	vM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(mH)+64)) = fp
	mI = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mI {
		mJ = mH
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mI + 1
	vN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mJ = vN
cg:
	*(*int32)(unsafe.Add(a, uint32(mJ)+76)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	if aD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	mK = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[10])))
	vP = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[128])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vR = m.Env.PyDict_SetItem(m, vO, vP, vQ)
	a = m.M
	if vR < bs {
		c = bs
		d = n
		e = bs
		f = i
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mL {
		goto bv
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mM
	if mM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	if fs == fr {
		p = fr
		goto b
	}
	mN = 0
	mO = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[131])))
	vT = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[132])))
	vU = m.Env.PyDict_SetItem(m, fs, vS, vT)
	a = m.M
	if vU < mN {
		p = mN
		goto b
	}
	mP = 0
	mQ = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[10])))
	vW = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[133])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if vY < mP {
		p = mP
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mR = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mR {
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mS
	if mS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	goto d
bz:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc != 0 {
		goto d
	}
	wd = m.G1
	we = m.G3
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	m.Env.PyErr_SetString(m, wf, wd+19503)
	a = m.M
	goto d
bB:
	nj = 0
	goto bC
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, p7, b, g6, g7, g8, p8, p9, qa, qb, g9, ha, hb, dw, hc, bv int32
	var hd, qc, bw, he, hf, qd, qe, c, b0, hg, qf, qg, qh, qi, hh, hi int32
	var hj, hk, hl, qj, hm, hn, dx, ho, hp, hq, hr, qk, ql, qm, qn, R int32
	var hs, qo, qp, dy, dz, ht, hu, dA, dB, hv, hw, b1, b2, qq, b3, qr int32
	var b4, hx, hy, hz, hA, hB, hC, hD, hE, qs, hF, qt, qu, qv, qw, dC int32
	var qx, qy, hG, hH, qz, dD, aq, hI, qA, hJ, hK, hL, qB, qC, dE, dF int32
	var hM, hN, qD, ar, bc, hO, b5, hP, hQ, qE, dG, as, at, G, qF, qG int32
	var qH, au, hR, hS, hT, J, hU, hV, k, qI, hW, qJ, qK, dH, dI, hX int32
	var hY, dJ, dK, dL, hZ, h0, b6, b7, qL, qM, qN, b8, h1, h2, h3, dM int32
	var h4, h5, b9, ca, dN, h6, h7, dO, h8, h9, f, g, ia, ib, qO, qP int32
	var qQ, qR, qS, dP, ic, id, d, ie, ig, qT, qU, qV, qW, qX, dQ, ih int32
	var ii, ij, e, ik, qY, dR, qZ, bx, il, im, q0, q1, q2, in, dS, io int32
	var ip, dT, iq, ir, is, it, iu, q3, by, iv, q4, iw, q5, q6, q7, cb int32
	var ix, iy, dU, iz, iA, bz, iB, dV, iC, q8, dW, q9, bA, iD, iE, ra int32
	var rb, rc, iF, dX, iG, iH, iI, rd, dY, re, bB, iJ, iK, rf, rg, rh int32
	var iL, dZ, iM, cc, ri, iN, rj, iO, rk, rl, d0, d1, d2, iP, iQ, d3 int32
	var rm, rn, d4, d5, iR, iS, d6, d7, d8, iT, iU, cd, ce, ro, rp, rq int32
	var cf, iV, iW, iX, d9, iY, iZ, i0, av, rr, rs, rt, ru, i1, i2, rv int32
	var cg, i3, i4, i5, rw, rx, ry, rz, ea, rA, rB, i6, i7, rC, eb, rD int32
	var bC, i8, i9, rE, rF, rG, ja, ec, jb, jc, rH, ed, rI, bD, jd, je int32
	var rJ, rK, rL, jf, ee, jg, jh, ji, ef, jj, jk, ch, rM, jl, rN, jm int32
	var rO, rP, ci, jn, rQ, rR, eg, jo, jp, eh, jq, jr, js, rS, rT, jt int32
	var ei, rU, ej, ju, rV, rW, bE, ek, jv, rX, rY, rZ, jw, r0, el, jx int32
	var jy, em, r1, r2, en, jz, jA, eo, jB, jC, cj, jD, jE, jF, bd, jG int32
	var jH, jI, jJ, r3, r4, H, jK, jL, ck, r5, r6, r7, r8, jM, jN, ep int32
	var jO, jP, bF, aw, r9, eq, jQ, jR, er, jS, jT, sa, jU, jV, ax, sb int32
	var es, jW, et, jX, jY, sc, jZ, j0, ab, eu, sd, j1, se, sf, sg, sh int32
	var si, j2, j3, j4, sj, j5, be, j6, j7, j8, j9, ka, kb, S, Z, cl int32
	var cm, bf, sk, sl, sm, T, kc, cn, kd, ke, kf, sn, so, kg, sp, kh int32
	var ki, sq, co, sr, ss, st, ay, su, sv, sw, sx, kj, kk, sy, cp, kl int32
	var km, kn, ko, sz, kp, kq, sA, bg, kr, ks, kt, ev, sB, sC, bG, sD int32
	var sE, ew, ex, ku, kv, ey, ez, eA, kw, kx, cq, cr, sF, sG, ac, ky int32
	var sH, sI, sJ, kz, kA, eB, kB, kC, cs, kD, ct, sK, sL, aa, sM, sN int32
	var eC, bh, kE, kF, eD, eE, kG, kH, az, cu, cv, sO, sP, bH, kI, sQ int32
	var kJ, sR, sS, eF, kK, kL, kM, kN, cw, bI, eG, sT, cx, cy, sU, eH int32
	var kO, kP, kQ, kR, sV, sW, kS, eI, kT, sX, sY, kU, eJ, sZ, s0, s1 int32
	var s2, kV, s3, s4, s5, s6, s7, s8, s9, ta, tb, eK, kW, kX, eL, kY int32
	var kZ, tc, td, eM, k0, eN, k1, k2, eO, k3, k4, k5, U, k6, te, tf int32
	var k7, k8, eP, k9, tg, la, eQ, th, cz, cA, bJ, ti, tj, lb, cB, tk int32
	var eR, lc, eS, ld, le, eT, cC, tl, eU, eV, lf, tm, tn, to, eW, eX int32
	var lg, lh, li, lj, eY, cD, tp, tq, bK, tr, ts, eZ, bL, lk, ll, e0 int32
	var e1, e2, lm, ln, bi, cE, cF, tt, aA, lo, tu, tv, lp, lq, e3, lr int32
	var ls, lt, lu, lv, lw, tw, e4, lx, ly, lz, bM, lA, tx, lB, e5, lC int32
	var lD, cG, cH, ty, tz, e6, e7, tA, lE, e8, lF, lG, e9, tB, tC, fa int32
	var fb, lH, lI, fc, fd, fe, lJ, lK, cI, cJ, tD, tE, tF, tG, ff, lL int32
	var lM, fg, lN, lO, lP, tH, tI, cK, fh, tJ, lQ, tK, tL, tM, tN, tO int32
	var lR, fi, lS, lT, lU, cL, tP, tQ, tR, ad, ae, N, tS, tT, tU, V int32
	var I, bN, tV, lV, tW, tX, fj, fk, lW, lX, fl, fm, fn, lY, lZ, cM int32
	var cN, tY, tZ, t0, t1, l9, fo, ma, mb, mc, fp, md, fq, me, mf, mg int32
	var fr, mh, mi, cO, t2, t3, bO, fs, t4, t5, ft, fu, mj, mk, fv, fw int32
	var fx, ml, mm, cP, cQ, t6, t7, t8, t9, mn, fy, mo, mp, mq, aB, ua int32
	var ub, uc, ud, mr, ms, ue, cR, mt, mu, mv, cS, mw, uf, ug, mx, fz int32
	var uh, bP, my, ui, uj, uk, fA, bQ, cT, ul, um, un, mz, bR, uo, up int32
	var uq, ur, bj, us, ut, uu, uv, uw, ux, mA, mB, fB, mC, uy, O, aC int32
	var uz, cU, fC, uA, uB, uC, uD, mD, fD, uE, uF, uG, mE, mF, fE, mG int32
	var uH, bk, mH, mI, uI, mJ, cV, uJ, uK, bS, mK, mL, bl, fF, cW, mM int32
	var mN, uL, uM, uN, uO, uP, uQ, bm, mO, mP, uR, uS, uT, fG, fH, cX int32
	var K, uU, uV, uW, uX, uY, uZ, u0, u1, u2, mQ, mR, u3, u4, u5, cY int32
	var u6, u7, u8, mS, mT, u9, fI, va, vb, vc, vd, ve, fJ, cZ, fK, vf int32
	var vg, bT, vh, vi, fL, fM, mU, mV, fN, fO, fP, mW, mX, c0, c1, vj int32
	var vk, af, mY, vl, fQ, vm, mZ, m0, fR, m1, m2, m3, m4, c2, m5, vn int32
	var vo, vp, m6, m7, m8, bn, fS, m9, na, fT, vq, vr, fU, fV, nb, nc int32
	var fW, fX, fY, nd, ne, c3, c4, vs, vt, vu, vv, nf, ng, nh, fZ, ni int32
	var nj, nk, nl, nm, f0, nn, no, np, ag, ah, f1, nq, nr, ns, nt, nu int32
	var f2, c5, bo, nv, nw, nx, ny, nz, nA, nB, nC, nD, f3, f4, nE, nF int32
	var nG, nH, nI, f5, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, W, c6, c7 int32
	var c8, X, P, bp, bq, nS, f6, c9, vw, nT, vx, nU, vy, vz, f7, nV int32
	var f8, nW, nX, f9, vA, vB, ga, gb, nY, nZ, gc, gd, ge, n0, n1, da int32
	var db, vC, vD, vE, dc, n2, n3, n4, gf, n5, n6, n7, br, gg, n8, vF int32
	var gh, vG, bU, n9, oa, vH, vI, vJ, ob, gi, dd, vK, vL, gj, gk, oc int32
	var od, gl, gm, gn, oe, of, de, df, vM, vN, bV, og, vO, oh, vP, vQ int32
	var dg, oi, oj, gp, ok, ol, gq, om, on, oo, op, oq, h, i, or, os int32
	var ot, gr, gs, gt, dh, vR, vS, gu, gv, ou, ov, gw, gx, gy, ow, ox int32
	var di, dj, vT, vU, bW, oy, vV, oz, vW, vX, dk, oA, oB, gz, oC, oD int32
	var gA, oE, oF, oG, oH, oI, oJ, gB, oK, Q, gC, gD, gE, gF, Y, dl int32
	var dm, dn, bX, do, dp, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aD, gR, gS, gT, gU, gV, gW, ai, aj, ak, al, am, an int32
	var ao, o4, o5, o6, o7, o8, o9, pa, pb, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, pc, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bs int32
	var bt, bu, pd, pe, pf, pg, ph, pi, L, pj, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, dq, pk int32
	var pl, dr, pm, pn, ds, po, pp, dt, pq, pr, du, ps, pt, dv, pu, pv int32
	var pw, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, bY, ba, bb, bZ, ap, p1, p2, p3, p4, p5, p6 int32
	_, _, _ = qv, sg, tM
	j = 0
	p7 = m.G0
	b = p7 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g7 + 1
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < g8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = g8 + 1
ck:
	p8 = m.G26
	if l7 == p8 {
		goto ar
	}
	p9 = m.G14
	if l7 == p9 {
		goto ar
	}
	qa = m.G5
	if l7 != qa {
		goto cl
	}
ar:
	qb = m.G26
	hb = base.B2i32(l7 == qb)
cm:
	if hb == 0 {
		goto cn
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dw <= 1073741823 {
		goto co
	}
	c = l7
	b0 = dw
as:
	if 1073741823 < b0 {
		goto at
	}
	hg = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qf = m.G26
	if c == qf {
		goto au
	}
	qg = m.G14
	if c == qg {
		goto au
	}
	qh = m.G5
	if c != qh {
		goto cp
	}
au:
	qi = m.G26
	hj = base.B2i32(c == qi)
cq:
	if hj != 0 {
		goto cr
	}
	hk = 0
	f = hk
	g = hk
cs:
	ia = m.G5
	if l1 == ia {
		d = ia
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qO = m.G44
	if ib != qO {
		goto ct
	}
	d = l1
j:
	ie = m.G5
	if l2 == ie {
		e = ie
		goto k
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qT = m.G44
	if ig != qT {
		goto cu
	}
	e = l2
k:
	ik = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[10])))
	dR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[63])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, qY, dR, qZ)
	a = m.M
	if bx == 0 {
		goto cv
	}
	il = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < il {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = il + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	io = bx
cx:
	ip = m.Env.PyObject_IsInstance(m, l0, io)
	a = m.M
	if ip == -1 {
		goto av
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	if ip == is {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	iu = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q3
	by = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if by == 0 {
		goto cA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iv {
		iw = by
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = iv + 1
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iw = q4
cB:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[136])))
	q7 = m.Env.PyObject_VectorcallMethod(m, q6, b+48, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q7
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cb == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iz {
		goto ax
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iA
	if iA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bz != 0 {
		goto cC
	}
cA:
	gR = d
	gS = e
	gT = 0
	gU = 244
	gV = f
	gW = g
ay:
	ai = gR
	aj = gS
	ak = gT
	al = gU
	am = gV
	an = 0
	ao = gW
c:
	o4 = ai
	o5 = aj
	o6 = ak
	o7 = al
	o8 = am
	o9 = 0
	pa = an
	pb = ao
cD:
	gX = o4
	gY = o5
	gZ = o6
	g0 = o7
	g1 = o8
	g2 = o9
	g3 = pa
	g4 = pb
	g5 = 0
az:
	pc = 0
	aE = gX
	aF = gY
	aG = gZ
	aH = g0
	aI = g1
	aJ = g2
	aK = g3
	aL = g4
	aM = g5
	aN = pc
	aO = pc
f:
	aP = 0
	n = aE
	o = aF
	p = c
	q = aG
	r = aH
	s = aI
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = aO
	z = aP
	A = aP
	B = aP
	C = aP
	D = aP
	E = aP
	F = aP
b:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dq == 0 {
		goto s
	}
	pk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pk {
		goto s
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pl
	if pl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dr == 0 {
		goto t
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pm {
		goto t
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pn
	if pn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
t:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < po {
		goto u
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = pp
	if pp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
u:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dt == 0 {
		goto v
	}
	pq = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pq {
		goto v
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = pr
	if pr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if du == 0 {
		goto w
	}
	ps = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ps {
		goto w
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pt
	if pt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
w:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dv == 0 {
		goto x
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto x
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	pw = m.G1
	Fn5071(m, pw+43516, r, pw+1482)
	a = m.M
	aQ = 0
	aR = n
	aS = o
	aT = b
	aU = p
	aV = q
	aW = s
	aX = t
	aY = u
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	a7 = D
	a8 = E
	a9 = F
y:
	if aZ == 0 {
		goto z
	}
	px = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < px {
		goto z
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = py
	if py != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pz {
		goto A
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pA
	if pA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if a9 == 0 {
		goto B
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pB {
		goto B
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pC
	if pC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	if a8 == 0 {
		goto C
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pD {
		goto C
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pE
	if pE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	if a7 == 0 {
		goto D
	}
	pF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pF {
		goto D
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pG
	if pG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	if a6 == 0 {
		goto E
	}
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto E
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pI
	if pI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if a5 == 0 {
		goto F
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto F
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pL {
		goto G
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pM
	if pM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a3 == 0 {
		goto H
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pN {
		goto H
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pO
	if pO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pP {
		goto I
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pQ
	if pQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pR {
		goto J
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pS
	if pS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a0 == 0 {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pV {
		goto L
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pW
	if pW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pX {
		goto M
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pY
	if pY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if aV == 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < pZ {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = p0
	if p0 != 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bY = aQ
	ba = aR
	bb = aS
	bZ = aT
	ap = aU
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < p1 {
		goto aA
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = p2
	if p2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aA:
	p3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < p3 {
		goto aB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = p4
	if p4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	if ap == 0 {
		goto N
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < p5 {
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = p6
	if p6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	m.G0 = bZ + 176
	return bY
aC:
	l = 0
	n = l1
	o = l2
	p = l7
	q = pj
	r = 231
	s = l
	t = l
	u = l
	v = l
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
	E = l
	F = l
	goto b
cl:
	g9 = 0
	ha = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if ha < g9 {
		pj = g9
		goto aC
	}
	hb = ha
	goto cm
cn:
	bv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	if bv != 0 {
		goto cE
	}
	pj = 0
	goto aC
co:
	hc = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc
	c = l7
	b0 = hc
	goto as
cE:
	hd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hd {
		bw = bv
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd + 1
	qc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bw = qc
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l7)))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = qe
	b0 = qd
	goto as
aE:
	L = 0
	n = l1
	o = l2
	p = pe
	q = pf
	r = pg
	s = L
	t = ph
	u = pi
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	goto b
g:
	pd = 0
	pe = bs
	pf = bt
	pg = bu
	ph = pd
	pi = pd
	goto aE
cp:
	hh = 0
	hi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hh <= hi {
		hj = hi
		goto cq
	}
	bs = c
	bt = hh
	bu = 232
	goto g
O:
	aD = 0
	aQ = gG
	aR = gH
	aS = gI
	aT = b
	aU = c
	aV = gJ
	aW = gK
	aX = gL
	aY = gM
	aZ = gN
	a0 = gO
	a1 = gP
	a2 = gQ
	a3 = aD
	a4 = aD
	a5 = aD
	a6 = aD
	a7 = aD
	a8 = aD
	a9 = aD
	goto y
aF:
	o3 = 0
	gG = oU
	gH = oV
	gI = oW
	gJ = oX
	gK = oY
	gL = oZ
	gM = o0
	gN = o1
	gO = o2
	gP = o3
	gQ = o3
	goto O
aG:
	oU = oM
	oV = oN
	oW = oO
	oX = oP
	oY = oQ
	oZ = oR
	o0 = oS
	o1 = oT
	o2 = 0
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	oL = 0
	oM = dl
	oN = dm
	oO = dn
	oP = bX
	oQ = do
	oR = oL
	oS = oL
	oT = dp
	goto aG
cr:
	hl = 0
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = m.Env.PySequence_Contains(m, c, qj)
	a = m.M
	if !(hl <= hm) {
		bs = c
		bt = hl
		bu = 233
		goto g
	}
	if hm != 1 {
		goto cG
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+52))
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+56))
	if hq == hn {
		goto aH
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if hr == 0 {
		goto aH
	}
	qk = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	R = qk
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	hs = 234
	if R != 0 {
		goto cH
	}
	bs = c
	bt = 0
	bu = hs
	goto g
cG:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	qs = m.G5
	if c != qs {
		goto cI
	}
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF + 21344
	qt = m.G4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, hF+106710, b+32)
	a = m.M
	qw = m.G5
	bs = qw
	bt = hE
	bu = 236
	goto g
aH:
	if hp == 0 {
		goto cJ
	}
	ql = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if ql != 0 {
		qm = Fn5141(m, c, dx)
		a = m.M
		R = qm
		goto aI
	}
cJ:
	qn = Fn5142(m, c, dx)
	a = m.M
	R = qn
	goto aI
cH:
	qo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qp = m.G32
	if qo == qp {
		goto cK
	}
	b1 = b + 52
	b2 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qr = Fn5078(m, b3, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qr
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 == 0 {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if hC != 0 {
		goto cL
	}
	hD = 0
	pe = c
	pf = hD
	pg = hs
	ph = hz
	pi = hD
	goto aE
cK:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ht {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ht + 1
cM:
	hu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hu {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hu + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	dA = 2
	dB = b + 48
	hv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hv {
		b1 = dB
		b2 = dA
		goto P
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hw
	if hw != 0 {
		b1 = dB
		b2 = dA
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b1 = dB
	b2 = dA
	goto P
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bY = hC
	ba = l1
	bb = l2
	bZ = b
	ap = c
	goto l
cI:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qx = m.G9
	qy = m.G1
	if dC == qx {
		goto cO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[137])))
	hH = m.G10
	qz = base.B2i32(dC == hH)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qz
	if dC == hH {
		goto aK
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	if hG == dD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hG, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aq != 0 {
		goto cQ
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hI
	bs = c
	bt = hI
	bu = 236
	goto g
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b5 == 0 {
		goto R
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hP {
		goto R
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hQ
	if hQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qE
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	as = dG
	at = dG
cR:
	G = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qH = Fn5140(m, qF, qG, b+160, b+164, b+168, hO)
	a = m.M
	switch qH + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = G
		r = 236
		s = as
		t = G
		u = G
		v = at
		w = G
		x = G
		y = G
		z = G
		A = G
		B = G
		C = G
		D = G
		E = G
		F = G
		goto b
	case 1:
		goto cS
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if at == 0 {
		goto S
	}
	hR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hR {
		goto S
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hS
	if hS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hT
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if as == hT {
		goto T
	}
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto T
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	qI = m.Env.PyObject_IsInstance(m, l0, au)
	a = m.M
	switch qI + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = k
		r = 237
		s = J
		t = k
		u = k
		v = au
		w = k
		x = k
		y = k
		z = k
		A = k
		B = k
		C = k
		D = k
		E = k
		F = k
		goto b
	case 1:
		as = J
		at = au
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hW + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	qJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qK = m.G32
	if qJ != qK {
		b6 = -2147483647
		b7 = b + 52
		goto U
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hX + 1
cU:
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
cV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dK = 2
	dL = b + 48
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hZ {
		b6 = dK
		b7 = dL
		goto U
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = h0
	if h0 != 0 {
		b6 = dK
		b7 = dL
		goto U
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	b6 = dK
	b7 = dL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qN = Fn5078(m, qM, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qN
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b8 == 0 {
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h1 {
		goto V
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h2
	if h2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h3
	dM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h4 {
		goto aM
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = h5
	if h5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b9 != 0 {
		goto cW
	}
	gR = l1
	gS = l2
	gT = h3
	gU = 238
	gV = J
	gW = au
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	if ar != 0 {
		hO = bc
		goto aL
	}
	bs = c
	bt = 0
	bu = 236
	goto g
cP:
	qD = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ar = qD
	bc = dD
	goto h
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	qB = m.G13
	if hL == qB {
		goto cX
	}
	qC = m.G11
	if hL != qC {
		goto cY
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	hO = 0
	goto aL
aK:
	qA = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qA
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		ar = c
		bc = 1
		goto h
	}
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + hK
	ar = c
	bc = hK
	goto h
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	goto aK
cY:
	dE = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	dF = 0
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		ar = dE
		bc = dF
		goto h
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		ar = dE
		bc = dF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = dE
	bc = dF
	goto h
cS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f = as
	g = at
	goto cs
cW:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < h6 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = h7
	if h7 != 0 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dl = b9
	dm = l1
	dn = l2
	bX = ca
	do = J
	dp = au
	goto m
ct:
	qP = m.G44
	qQ = m.Env.PyType_IsSubtype(m, ib, qP)
	a = m.M
	if qQ != 0 {
		d = l1
		goto j
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+87)))
	if qS&32 != 0 {
		d = l1
		goto j
	}
	dP = m.Env.PySet_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if dP == 0 {
		gR = l1
		gS = l2
		gT = 0
		gU = 240
		gV = f
		gW = g
		goto ay
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto aO
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = id
	if id != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = dP
	goto j
cu:
	qU = m.G44
	qV = m.Env.PyType_IsSubtype(m, ig, qU)
	a = m.M
	if qV != 0 {
		e = l2
		goto k
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+87)))
	if qX&32 != 0 {
		e = l2
		goto k
	}
	dQ = m.Env.PySet_New(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	if dQ == 0 {
		ih = 0
		ai = d
		aj = l2
		ak = ih
		al = 242
		am = f
		an = ih
		ao = g
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e = dQ
	goto k
W:
	Y = 0
	n = d
	o = e
	p = c
	q = gC
	r = gD
	s = f
	t = Y
	u = gE
	v = g
	w = Y
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = gF
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gB
	Q = 0
	aQ = oJ
	aR = d
	aS = e
	aT = b
	aU = c
	aV = Q
	aW = f
	aX = Q
	aY = gB
	aZ = g
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = oK
	goto y
aR:
	vR = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	vS = m.G32
	if vR == vS {
		goto cZ
	}
	di = b + 48 | 4
	dj = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	vT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vT
	vU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	if bW == 0 {
		goto c0
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oy {
		oz = bW
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oy + 1
	vV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oz = vV
c1:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vX = m.Env.PyObject_Vectorcall(m, vW, di, dj, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vX
	dk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dk == 0 {
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oA {
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oB
	if oB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < oC {
		goto aS
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oD
	if oD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oE {
		goto aT
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oF
	if oF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aT:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if oH != 0 {
		oJ = oH
		gB = oG
		oK = bz
		goto aQ
	}
c0:
	oI = 0
	gC = oI
	gD = 253
	gE = oI
	gF = bz
	goto W
Z:
	gC = 0
	gD = gr
	gE = gs
	gF = gt
	goto W
cy:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iH
	iI = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[10])))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[30])))
	re = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, rd, dY, re)
	a = m.M
	if bB == iH {
		goto c2
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	cc = bB
c4:
	ri = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[139])))
	rj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if iO == 0 {
		goto c5
	}
	rk = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, cc, iN)
	a = m.M
	d0 = rk
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	d1 = 259
	if d0 == 0 {
		os = d1
		goto aU
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iP = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < iP {
		goto aV
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = iQ
	if iQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G32
	if rm == rn {
		goto c7
	}
	cd = b + 52
	ce = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rq = Fn5078(m, rp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rq
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iX
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aW:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i0
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if av == i0 {
		h = d1
		i = iX
		goto a
	}
	rr = m.G26
	if av == rr {
		goto aX
	}
	rs = m.G14
	if av == rs {
		goto aX
	}
	rt = m.G5
	if av != rt {
		goto c8
	}
aX:
	ru = m.G26
	cg = av
	i3 = base.B2i32(av != ru)
c9:
	i4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i3 != 0 {
		goto da
	}
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[25])))
	if rx == 0 {
		goto aZ
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto aZ
	}
	ea = 0
	rA = m.G12
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	Fn5153(m, rB, ea)
	a = m.M
	ai = d
	aj = e
	ak = ea
	al = 260
	am = f
	an = ea
	ao = g
	goto c
cC:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	iC = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[10])))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[128])))
	q9 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, q8, dW, q9)
	a = m.M
	if bA == dV {
		goto db
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	dh = bA
	goto aR
a0:
	ai = d
	aj = e
	ak = 0
	al = 243
	am = f
	an = iB
	ao = g
	goto c
av:
	iB = 0
	goto a0
cv:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto a1
	}
	q0 = m.G20
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, im, q1)
	a = m.M
	if q2 != 0 {
		goto dd
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	iB = in
	goto a0
a1:
	dS = Fn5086(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	if dS == 0 {
		goto av
	}
	io = dS
	goto cx
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
db:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto a2
	}
	ra = m.G20
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, iE, rb)
	a = m.M
	if rc != 0 {
		goto de
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = iF
df:
	gr = 253
	gs = iG
	gt = bz
	goto Z
a2:
	dX = Fn5086(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	if dX != 0 {
		dh = dX
		goto aR
	}
	iG = 0
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
c2:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto a3
	}
	rf = m.G20
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, iK, rg)
	a = m.M
	if rh != 0 {
		goto dg
	}
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iL
	iM = iL
dh:
	ai = d
	aj = e
	ak = 0
	al = 259
	am = f
	an = iM
	ao = g
	goto c
a3:
	dZ = Fn5086(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	if dZ != 0 {
		cc = dZ
		goto c4
	}
	iM = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
c5:
	rl = m.Env.PyObject_GetAttr(m, cc, iN)
	a = m.M
	d0 = rl
	goto c6
aU:
	ot = 0
	ai = d
	aj = e
	ak = ot
	al = os
	am = f
	an = ot
	ao = g
	goto c
c7:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iR {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iR + 1
di:
	iS = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iS + 1
dj:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	d7 = 2
	d8 = b + 48
	iT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iT {
		cd = d8
		ce = d7
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iU
	if iU != 0 {
		cd = d8
		ce = d7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cd = d8
	ce = d7
	goto aa
a:
	or = 0
	o4 = d
	o5 = e
	o6 = or
	o7 = h
	o8 = f
	o9 = i
	pa = or
	pb = g
	goto cD
c8:
	i1 = 0
	i2 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i2 < i1 {
		h = d1
		i = i1
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cg = rv
	i3 = base.B2i32(i2 == 0)
	goto c9
a4:
	vw = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[140])))
	vx = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(vx)+72))
	if nU == 0 {
		goto dk
	}
	vy = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c9, nT)
	a = m.M
	f7 = vy
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	nV = 261
	if f7 == 0 {
		os = nV
		goto aU
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < nW {
		goto a5
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = nX
	if nX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vA = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	vB = m.G32
	if vA == vB {
		goto dm
	}
	da = b + 52
	db = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	vC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vE = Fn5078(m, vD, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vE
	dc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dc == 0 {
		goto ad
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < n2 {
		goto ad
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = n3
	if n3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ad:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n5 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < n5 {
		goto a6
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = n6
	if n6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
a6:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n7
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if br == n7 {
		h = nV
		i = n4
		goto a
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gg
	n8 = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[10])))
	gh = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[128])))
	vG = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, vF, gh, vG)
	a = m.M
	if bU == gg {
		goto dn
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	dd = bU
dp:
	vK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	vL = m.G32
	if vK == vL {
		goto dq
	}
	de = b + 48 | 4
	df = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	vM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vM
	vN = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bV
	if bV == 0 {
		goto dr
	}
	og = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < og {
		oh = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = og + 1
	vO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oh = vO
ds:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vQ = m.Env.PyObject_Vectorcall(m, vP, de, df, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dg == 0 {
		goto af
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oi {
		goto af
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oj
	if oj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ok = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ok {
		goto a7
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = ol
	if ol != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	om = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < om {
		goto a8
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = on
	if on != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a8:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if op != 0 {
		oJ = op
		gB = oo
		oK = br
		goto aQ
	}
dr:
	oq = 0
	gC = oq
	gD = 262
	gE = oq
	gF = br
	goto W
da:
	jc = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[10])))
	ed = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[39])))
	rI = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, rH, ed, rI)
	a = m.M
	if bD == 0 {
		goto dt
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jd {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jd + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	jh = bD
dv:
	ji = m.Env.PyObject_IsInstance(m, l0, jh)
	a = m.M
	if ji != -1 {
		goto dw
	}
	h = 273
	i = 0
	goto a
aZ:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i6
	i7 = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[10])))
	eb = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[30])))
	rD = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, rC, eb, rD)
	a = m.M
	if bC == i6 {
		goto dx
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = i8 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	c9 = bC
	goto a4
dx:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto a9
	}
	rE = m.G20
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_GivenExceptionMatches(m, i9, rF)
	a = m.M
	if rG != 0 {
		goto dz
	}
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = ja
dA:
	ai = d
	aj = e
	ak = 0
	al = 261
	am = f
	an = jb
	ao = g
	goto c
a9:
	ec = Fn5086(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	if ec != 0 {
		c9 = ec
		goto a4
	}
	jb = 0
	goto dA
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dt:
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je == 0 {
		goto ba
	}
	rJ = m.G20
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_GivenExceptionMatches(m, je, rK)
	a = m.M
	if rL != 0 {
		goto dB
	}
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jf
	jg = jf
dC:
	ai = d
	aj = e
	ak = 0
	al = 273
	am = f
	an = jg
	ao = g
	goto c
ba:
	ee = Fn5086(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	if ee != 0 {
		jh = ee
		goto dv
	}
	jg = 0
	goto dC
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dw:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jj {
		goto bb
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jk
	if jk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bb:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	if ji == ch {
		goto dD
	}
	rM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[142])))
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if jm == 0 {
		goto dE
	}
	rO = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l0, jl)
	a = m.M
	ci = rO
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	jn = 0
	if ci != 0 {
		goto dG
	}
	h = 274
	i = jn
	goto a
ag:
	dl = f6
	dm = d
	dn = e
	bX = 0
	do = f
	dp = g
	goto m
i:
	nS = 0
	oM = bp
	oN = d
	oO = e
	oP = nS
	oQ = f
	oR = bq
	oS = nS
	oT = g
	goto aG
dD:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[46])))
	eg = Fn5077(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eg
	jo = 275
	if eg == 0 {
		h = jo
		i = ch
		goto a
	}
	jp = m.Env.PyObject_IsInstance(m, l0, eg)
	a = m.M
	if jp == -1 {
		h = jo
		i = ch
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jq = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jq {
		goto bc
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jr
	if jr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bc:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	if jp == js {
		goto dH
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G33
	if rS != rT {
		goto dI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jt {
		f6 = l0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jt + 1
	f6 = l0
	goto ag
dE:
	rP = m.Env.PyObject_GetAttr(m, l0, jl)
	a = m.M
	ci = rP
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bp = ci
	bq = jn
	goto i
dH:
	rU = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ju {
		bE = ej
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ju + 1
	rV = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	bE = rW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bE
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if jv&268435456 != 0 {
		bd = bE
		goto n
	}
	rX = m.G25
	if ek == rX {
		bd = bE
		goto n
	}
	if jv&16777216 != 0 {
		bd = bE
		goto n
	}
	rY = m.G25
	rZ = m.Env.PyType_IsSubtype(m, ek, rY)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if rZ != 0 {
		bd = jw
		goto n
	}
	r0 = m.Env.PyObject_IsInstance(m, l0, jw)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jx {
		goto bd
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jy
	if jy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	if r0 != 0 {
		goto be
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[71])))
	en = Fn5077(m, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	jz = 279
	if en == 0 {
		h = jz
		i = em
		goto a
	}
	jA = m.Env.PyObject_IsInstance(m, l0, en)
	a = m.M
	if jA == -1 {
		h = jz
		i = em
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jB {
		goto bf
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jC
	if jC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bf:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	if jA == cj {
		goto dK
	}
	jD = m.G5
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < jE {
		bp = jD
		bq = cj
		goto i
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = jE + 1
	bp = jF
	bq = cj
	goto i
dI:
	ei = m.Env.PyObject_Str(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	if ei != 0 {
		f6 = ei
		goto ag
	}
	h = 276
	i = 0
	goto a
dK:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+87)))
	if r4&32 == 0 {
		goto dL
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	jK = 0
	if H != 0 {
		goto dM
	}
	h = 282
	i = jK
	goto a
be:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jJ {
		bp = l0
		bq = jI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ + 1
	bp = l0
	bq = jI
	goto i
n:
	jG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jG {
		goto bg
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jH
	if jH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto be
bh:
	P = 0
	n = d
	o = e
	p = c
	q = P
	r = 283
	s = f
	t = jK
	u = P
	v = g
	w = P
	x = P
	y = P
	z = P
	A = P
	B = P
	C = P
	D = P
	E = H
	F = P
	goto b
o:
	X = 0
	n = d
	o = e
	p = c
	q = X
	r = c6
	s = f
	t = c7
	u = X
	v = g
	w = X
	x = X
	y = X
	z = X
	A = X
	B = X
	C = X
	D = c8
	E = H
	F = X
	goto b
bi:
	W = 0
	n = d
	o = e
	p = c
	q = W
	r = 287
	s = f
	t = bF
	u = W
	v = g
	w = W
	x = W
	y = W
	z = W
	A = W
	B = W
	C = W
	D = ax
	E = H
	F = W
	goto b
bj:
	n = d
	o = e
	p = c
	q = nJ
	r = nK
	s = f
	t = nL
	u = nM
	v = g
	w = nN
	x = nO
	y = nP
	z = nQ
	A = nR
	B = cn
	C = T
	D = ab
	E = H
	F = 0
	goto b
bk:
	f5 = 0
	nJ = nF
	nK = nG
	nL = nH
	nM = nI
	nN = f5
	nO = f5
	nP = f5
	nQ = S
	nR = Z
	goto bj
ah:
	nE = 0
	nF = nE
	nG = f3
	nH = f4
	nI = nE
	goto bk
bl:
	f3 = 293
	f4 = nD
	goto ah
bm:
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	nO = nA
	nP = nB
	nQ = nC
	nR = cs
	goto bj
bn:
	bo = 0
	aQ = H
	aR = d
	aS = e
	aT = b
	aU = c
	aV = bo
	aW = f
	aX = kQ
	aY = bo
	aZ = g
	a0 = bo
	a1 = bo
	a2 = bo
	a3 = S
	a4 = Z
	a5 = cl
	a6 = cm
	a7 = ab
	a8 = H
	a9 = bo
	goto y
bo:
	c5 = 0
	aE = d
	aF = e
	aG = c5
	aH = 320
	aI = f
	aJ = k9
	aK = c5
	aL = g
	aM = c5
	aN = c5
	aO = U
	goto f
bp:
	f2 = 0
	aE = d
	aF = e
	aG = nt
	aH = nu
	aI = f
	aJ = f2
	aK = f2
	aL = g
	aM = f2
	aN = cD
	aO = U
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = ns
	nu = nq
	goto bp
dN:
	lA = 0
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lB = m.Env.PySequence_Contains(m, eM, tx)
	a = m.M
	if lB < lA {
		h = k0
		i = lA
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lC {
		goto br
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lD
	if lD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
br:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	if lB != 1 {
		goto dO
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[103])))
	e6 = Fn5077(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e6
	e7 = 337
	if e6 == cH {
		h = e7
		i = cH
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = Fn5147(m, e6, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lE
	if lE == 0 {
		h = e7
		i = cH
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lF = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lF {
		goto bs
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lG
	if lG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tB = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	tC = m.G32
	if tB == tC {
		goto dP
	}
	cI = b + 52
	cJ = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tF = Fn5078(m, tE, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lL = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lL {
		goto bt
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lM
	if lM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bt:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fg
	lN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if lN == fg {
		h = e7
		i = fg
		goto a
	}
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lO
	bp = lN
	bq = lO
	goto i
dQ:
	bM = 0
	nv = bM
	nw = 316
	nx = eG
	ny = bM
	nz = bM
	nA = bM
	nB = bM
	nC = cw
	goto bm
dL:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[50])))
	kS = Fn5077(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kS
	eI = 0
	kT = 318
	if kS == eI {
		h = kT
		i = eI
		goto a
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[34])))
	kU = Fn5077(m, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU == 0 {
		h = kT
		i = eI
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	s0 = m.G44
	if eJ == s0 {
		goto d
	}
	if sZ&33554432 != 0 {
		goto d
	}
	s1 = m.G44
	s2 = m.Env.PyType_IsSubtype(m, eJ, s1)
	a = m.M
	if s2 != 0 {
		goto d
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s3 = m.G45
	if kV == s3 {
		goto d
	}
	s4 = m.G45
	s5 = m.Env.PyType_IsSubtype(m, kV, s4)
	a = m.M
	if s5 != 0 {
		goto d
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s7 = m.Env.PyObject_IsInstance(m, l0, s6)
	a = m.M
	if s7 != 0 {
		goto d
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8)+87)))
	if s9&4 != 0 {
		goto d
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tb = m.Env.PyObject_IsInstance(m, l0, ta)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kY = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kY {
		goto bv
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kZ
	if kZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if tb != 0 {
		goto bw
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[103])))
	eM = Fn5077(m, td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eM
	k0 = 336
	if eM != 0 {
		goto dN
	}
	h = k0
	i = 0
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL + 1
dR:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[143])))
	r7 = m.Env.PyObject_VectorcallMethod(m, r6, b+48, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5060(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jM == ck {
		goto bh
	}
	jN = m.Env.PySet_New(m, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	if jN == 0 {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bx:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	r9 = m.G5
	if d != r9 {
		goto dS
	}
	ax = aw
dT:
	sb = m.G5
	if e != sb {
		goto dU
	}
	ab = ax
dV:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	sd = m.G5
	if l0 != sd {
		goto dW
	}
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j1 + 21344
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, j1+106710, b+16)
	a = m.M
	c6 = 288
	c7 = eu
	c8 = ab
	goto o
dS:
	eq = m.Env.PySet_New(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	jQ = 285
	if eq == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	jR = m.Env.PyNumber_InPlaceAnd(m, aw, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jR
	if jR == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jS = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jS {
		goto by
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = jT
	if jT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ax = sa
	goto dT
dU:
	es = m.Env.PySet_New(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	if es == 0 {
		goto bi
	}
	jW = m.Env.PyNumber_InPlaceSubtract(m, ax, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jW
	if jW == 0 {
		goto bi
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jX {
		goto bA
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = jY
	if jY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	sc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jZ {
		goto bB
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0
	if j0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ab = sc
	goto dV
dW:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[137])))
	j2 = Fn5143(m, l0, si, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j2
	j3 = 288
	if j2 == 0 {
		c6 = j3
		c7 = eu
		c8 = ab
		goto o
	}
	j4 = b + 48 | 4
	sj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5060(m, sj)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	j6 = m.G5
	j7 = m.G14
	j8 = m.G26
	j9 = base.B2i32(l6 == j8)
	ka = base.B2i32(l8 == j8)
	kb = j5
	S = be
	Z = be
	cl = be
	cm = be
dX:
	bf = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	sm = Fn5140(m, kb, sk, b+156, b+172, b+168, sl)
	a = m.M
	switch sm + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = be
		r = j3
		s = f
		t = bf
		u = bf
		v = g
		w = bf
		x = bf
		y = bf
		z = S
		A = Z
		B = cl
		C = cm
		D = ab
		E = H
		F = bf
		goto b
	case 1:
		goto dY
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, cm)
	a = m.M
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kc
	cn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if ka|(base.B2i32(l8 == j7)|base.B2i32(l8 == j6)) != 0 {
		kf = ka
		goto bC
	}
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if kd <= ke {
		kf = ke
		goto bC
	}
	f3 = 291
	f4 = kd
	goto ah
dY:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kO {
		goto bD
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kP
	if kP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bD:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kR + 1
	goto bn
bC:
	if kf == 0 {
		goto bE
	}
	sn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn)+87)))
	if so&16 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	kg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kg {
		kh = T
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kg + 1
	sp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kh = sp
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	ki = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	co = 0
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[145])))
	ss = m.Env.PyObject_VectorcallMethod(m, sr, b+48, int32(-2147483646), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, st)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ay == co {
		nD = co
		goto bl
	}
	su = m.G26
	if ay == su {
		goto bF
	}
	sv = m.G14
	if ay == sv {
		goto bF
	}
	sw = m.G5
	if ay != sw {
		goto d0
	}
bF:
	sx = m.G26
	cp = ay
	kl = base.B2i32(ay != sx)
d1:
	km = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < km {
		goto bG
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kn
	if kn != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bG:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	if kl == ko {
		cx = S
		cy = Z
		goto p
	}
bE:
	sz = m.G5
	if cn != sz {
		goto bH
	}
	if j9|(base.B2i32(l6 == j7)|base.B2i32(l6 == j6)) != 0 {
		kr = j9
		goto bI
	}
	kp = 0
	kq = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	sA = m.G5
	if kp <= kq {
		kr = kq
		goto bI
	}
	bg = 0
	n = d
	o = e
	p = c
	q = bg
	r = 295
	s = f
	t = kp
	u = bg
	v = g
	w = bg
	x = bg
	y = bg
	z = S
	A = Z
	B = sA
	C = T
	D = ab
	E = H
	F = bg
	goto b
p:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = sU
	S = cx
	Z = cy
	cl = cn
	cm = T
	goto dX
d0:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kk < kj {
		nD = kj
		goto bl
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cp = sy
	kl = base.B2i32(kk == 0)
	goto d1
bH:
	ks = 0
	kt = m.Env.PySequence_Contains(m, ab, T)
	a = m.M
	if ks <= kt {
		goto d2
	}
	f3 = 296
	f4 = ks
	goto ah
bI:
	if kr != 0 {
		cx = S
		cy = Z
		goto p
	}
	goto bH
d2:
	if kt != 1 {
		cx = S
		cy = Z
		goto p
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[128])))
	bG = Fn5077(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	if bG == ev {
		goto bJ
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	sE = m.G32
	if sD != sE {
		cq = -2147483647
		cr = j4
		goto aj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ku {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ku + 1
d3:
	kv = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kv {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kv + 1
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ez = 2
	eA = b + 48
	kw = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kw {
		cq = ez
		cr = eA
		goto aj
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx
	if kx != 0 {
		cq = ez
		cr = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	cq = ez
	cr = eA
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	sF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	sG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	if ac == 0 {
		goto bJ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ky {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ky + 1
d5:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sI = m.Env.PyObject_Vectorcall(m, sH, cr, cq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kz {
		goto bK
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kA
	if kA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kB {
		goto bL
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kC
	if kC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cs != 0 {
		goto d6
	}
bJ:
	kD = 0
	nF = kD
	nG = 298
	nH = kD
	nI = ev
	goto bk
d6:
	Fn5060(m, Z)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[128])))
	aa = Fn5077(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	if aa == ct {
		goto bM
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	sN = m.G32
	if sM == sN {
		goto d7
	}
	az = aa
	cu = -2147483647
	cv = j4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	sO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sO
	sP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bH
	if bH == 0 {
		goto bM
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		kJ = bH
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kJ = sQ
d8:
	sR = m.Env.PyObject_Vectorcall(m, az, cv, cu, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, sS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kM {
		goto bO
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kN
	if kN != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto d9
	}
bM:
	bI = 0
	nv = bI
	nw = 307
	nx = bI
	ny = ct
	nz = bI
	nA = bI
	nB = bI
	nC = S
	goto bm
d9:
	Fn5060(m, S)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	sT = m.Env.PyDict_SetItem(m, H, cs, cw)
	a = m.M
	if sT < eG {
		goto dQ
	}
	cx = cw
	cy = cs
	goto p
d7:
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kE {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kE + 1
ea:
	kF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kF {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = kF + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	eD = 2
	eE = b + 48
	kG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kG {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kH
	if kH != 0 {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	az = bh
	cu = eD
	cv = eE
	goto ak
bw:
	k5 = 0
	U = m.Env.PyList_New(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U != 0 {
		goto ec
	}
	h = 319
	i = k5
	goto a
d:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < k1 {
		goto bP
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = k2
	if k2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	k3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k3 {
		goto bQ
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k4
	if k4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bw
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	te = m.G11
	if k6 == te {
		goto ed
	}
	tf = m.G13
	if k6 != tf {
		goto ee
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7 + 1
ef:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k8
	eQ = k8
eg:
	th = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cz = th
	cA = 0
eh:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eQ != 0 {
		goto ei
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tj = m.G11
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ti != tj {
		goto ej
	}
	if lb <= cB {
		goto bR
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(tk+cB<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if lc < 1073741824 {
		le = lc
		eT = eR
		goto bS
	}
	cC = eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	tl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tl + 1
	cD = cC
ek:
	Fn5060(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[128])))
	bK = Fn5077(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	if bK != 0 {
		goto el
	}
	nq = 322
	nr = cz
	goto bq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	eP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	k9 = 0
	if eP == k9 {
		goto bo
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	la = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	if la == 0 {
		goto bo
	}
	eQ = la
	goto eg
al:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lg = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lg {
		goto bU
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lh
	if lh != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bU:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lj {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lj + 1
em:
	eY = 0
	gG = U
	gH = d
	gI = e
	gJ = eY
	gK = f
	gL = li
	gM = eY
	gN = g
	gO = eY
	gP = cA
	gQ = U
	goto O
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto al
ei:
	eU = m.T0[eQ].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if eU != 0 {
		cD = eU
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == eV {
		goto al
	}
	tm = m.G15
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = Fn5120(m, lf, tn)
	a = m.M
	if to != 0 {
		goto en
	}
	eW = 0
	aE = d
	aF = e
	aG = eW
	aH = 320
	aI = f
	aJ = eV
	aK = eW
	aL = g
	aM = eW
	aN = cA
	aO = U
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(eT))) = le + 1
	cC = eT
	goto bT
ej:
	if lb <= cB {
		goto bR
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bJ+cB<<2+16)))
	ld = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ld {
		cC = eS
		goto bT
	}
	le = ld
	eT = eS
	goto bS
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
el:
	tr = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ts = m.G32
	if tr == ts {
		goto eo
	}
	bi = 0
	cE = -2147483647
	cF = b + 48 | 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	tt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[141])))
	if aA == 0 {
		lv = bi
		goto ep
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lo {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = lo + 1
eq:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	tv = m.Env.PyObject_Vectorcall(m, tu, cF, cE, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tv
	Fn5060(m, bi)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lp {
		goto bV
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lq
	if lq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lr {
		goto bW
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ls
	if ls != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bW:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if lu != 0 {
		goto er
	}
	lv = lt
ep:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lv
	nt = lw
	nu = 322
	goto bp
eo:
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = lk + 1
es:
	ll = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ll {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ll + 1
et:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e1 = 2
	e2 = b + 48
	lm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lm {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ln
	if ln != 0 {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	bi = bL
	cE = e1
	cF = e2
	goto am
er:
	tw = Fn5154(m, U, lu)
	a = m.M
	if tw == -1 {
		nq = 321
		nr = 0
		goto bq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lx {
		goto bX
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ly
	if ly != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bX:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lz
	cz = lz
	cA = cD
	goto eh
dO:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[109])))
	cK = Fn5077(m, tI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	fh = 338
	if cK == lP {
		h = fh
		i = cG
		goto a
	}
	tJ = m.G5
	if cK != tJ {
		goto eu
	}
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lQ + 21344
	tK = m.G4
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_Format(m, tL, lQ+106710, b)
	a = m.M
	h = fh
	i = cG
	goto a
dP:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = lH + 1
ev:
	lI = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lI {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = lI + 1
ew:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	fd = 2
	fe = b + 48
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lJ {
		cI = fe
		cJ = fd
		goto ai
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lK
	if lK != 0 {
		cI = fe
		cJ = fd
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	cI = fe
	cJ = fd
	goto ai
eu:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[137])))
	lR = Fn5143(m, cK, tO, b+156, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lR
	if lR == 0 {
		h = fh
		i = cG
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lS = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lS {
		goto bY
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lT
	if lT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bY:
	lU = b + 52
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	tP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5060(m, tP)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	tR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = cL
	ae = cL
ex:
	N = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tU = Fn5140(m, tS, tT, b+160, b+168, b+164, tR)
	a = m.M
	switch tU + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = N
		r = 338
		s = f
		t = ad
		u = N
		v = g
		w = ae
		x = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		goto b
	case 1:
		goto ey
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, ae)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	bN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	tV = m.Env.PyObject_IsInstance(m, l0, bN)
	a = m.M
	switch tV + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = I
		r = 339
		s = f
		t = bN
		u = I
		v = g
		w = V
		x = I
		y = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		goto b
	case 1:
		ad = bN
		ae = V
		goto ex
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lV + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	tW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tX = m.G32
	if tW != tX {
		cM = -2147483647
		cN = lU
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lW {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lW + 1
eA:
	lX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lX {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lX + 1
eB:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fm = 2
	fn = b + 48
	lY = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lY {
		cM = fm
		cN = fn
		goto an
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lZ
	if lZ != 0 {
		cM = fm
		cN = fn
		goto an
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	cM = fm
	cN = fn
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t0 = Fn5078(m, tZ, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, t1)
	a = m.M
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l9
	fo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ma = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ma {
		goto bZ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mb
	if mb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if mc != 0 {
		goto eC
	}
	fp = 0
	aE = d
	aF = e
	aG = fp
	aH = 340
	aI = f
	aJ = bN
	aK = fp
	aL = g
	aM = V
	aN = l9
	aO = fp
	goto f
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mh = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mh {
		goto b0
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mi
	if mi != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b0:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[74])))
	bO = Fn5077(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	fs = 341
	if bO == cO {
		ag = fs
		ah = cO
		goto e
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t5 = m.G32
	if t4 != t5 {
		cP = -2147483647
		cQ = lU
		goto ao
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mj + 1
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mk + 1
eE:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fw = 2
	fx = b + 48
	ml = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ml {
		cP = fw
		cQ = fx
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mm
	if mm != 0 {
		cP = fw
		cQ = fx
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cP = fw
	cQ = fx
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t8 = Fn5078(m, t7, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, t9)
	a = m.M
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mn
	fy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mo = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mo {
		goto b1
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mp
	if mp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == mq {
		ag = fs
		ah = mn
		goto e
	}
	ua = m.G26
	if aB == ua {
		goto b2
	}
	ub = m.G14
	if aB == ub {
		goto b2
	}
	uc = m.G5
	if aB != uc {
		goto eF
	}
b2:
	ud = m.G26
	cR = aB
	mt = base.B2i32(aB != ud)
eG:
	mu = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	if mt != 0 {
		goto eH
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mw
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[59])))
	mx = Fn5077(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mx
	fz = 342
	if mx == mw {
		ag = fz
		ah = cS
		goto e
	}
	uh = m.G1
	bP = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if bP != 0 {
		goto eI
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = my
	ag = 344
	ah = my
e:
	f1 = 0
	aE = d
	aF = e
	aG = f1
	aH = ag
	aI = f
	aJ = ad
	aK = f1
	aL = g
	aM = ae
	aN = ah
	aO = f1
	goto f
eC:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < me {
		goto b4
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mf
	if mf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
b4:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mg
	oU = mc
	oV = d
	oW = e
	oX = md
	oY = f
	oZ = bN
	o0 = mg
	o1 = g
	o2 = V
	goto aF
eF:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if ms < mr {
		ag = fs
		ah = mr
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cR = ue
	mt = base.B2i32(ms == 0)
	goto eG
b5:
	m5 = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	vp = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	m6 = vp + 80
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	m8 = m7<<25>>31 + int32(uint32(m7)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m8
	bn = Fn5157(m, b+48, m6, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	if bn != 0 {
		goto eJ
	}
	ag = 343
	ah = cS
	goto e
eH:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5069(m, bQ, b+140, b+136, b+132)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	ul = m.G9
	um = Fn5078(m, ul, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = um
	un = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	mz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mz == cT {
		goto eK
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	uo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5060(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	up = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5060(m, up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	uq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5060(m, uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	fJ = bR
	cZ = mz
eL:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[128])))
	bT = Fn5077(m, vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	if bT == fK {
		goto b6
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	vi = m.G32
	if vh != vi {
		c0 = -2147483647
		c1 = b + 48 | 4
		goto ap
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mU + 1
eM:
	mV = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = mV + 1
eN:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fM
	fO = 2
	fP = b + 48
	mW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mW {
		c0 = fO
		c1 = fP
		goto ap
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = mX
	if mX != 0 {
		c0 = fO
		c1 = fP
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c0 = fO
	c1 = fP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	vj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	vk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af == 0 {
		goto b6
	}
	mY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mY {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = mY + 1
eO:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fQ = m.Env.PyObject_Vectorcall(m, vl, c1, c0, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fQ
	vm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mZ {
		goto b7
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = m0
	if m0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m1 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < m1 {
		goto b8
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = m2
	if m2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
b8:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m3
	if fQ != 0 {
		goto eP
	}
b6:
	aE = d
	aF = e
	aG = fJ
	aH = 356
	aI = f
	aJ = ad
	aK = cZ
	aL = g
	aM = ae
	aN = fK
	aO = 0
	goto f
eI:
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[15])))
	uj = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	uk = m.G33
	if uj == uk {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
		c2 = bP
		goto b5
	}
	fA = Fn5155(m, bP, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA != 0 {
		c2 = fA
		goto b5
	}
	ag = 344
	ah = cS
	goto e
eK:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, ur)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	us = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5060(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ut = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5060(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	uu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, uv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	uw = m.G20
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	mA = Fn5070(m, bQ, ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mA
	if mA != 0 {
		goto eQ
	}
	mQ = 0
	mR = 347
eR:
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5075(m, bQ, u3, u4, u5)
	a = m.M
	gX = d
	gY = e
	gZ = mQ
	g0 = mR
	g1 = f
	g2 = ad
	g3 = bj
	g4 = g
	g5 = ae
	goto az
eS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cY
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5060(m, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5060(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5060(m, u8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	mS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mS {
		goto b9
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mT
	if mT != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5060(m, u9)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	va = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5060(m, va)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fI
	vb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5060(m, vb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
	vc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5075(m, bQ, vc, vd, ve)
	a = m.M
	fJ = aC
	cZ = mD
	goto eL
eQ:
	mB = m.G1
	Fn5071(m, mB+43516, 347, mB+1482)
	a = m.M
	Fn5072(m, bQ, b+148, b+164, b+144)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mC {
		O = fB
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	O = uy
eT:
	aC = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	if aC != 0 {
		goto eU
	}
	fG = 349
	fH = O
ca:
	cX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	uU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, uU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	uV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5060(m, uV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn5060(m, K)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, uW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	Fn5156(m, cX, b+92, b+96, b+100)
	a = m.M
	Fn5072(m, cX, b+120, b+124, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	Fn5060(m, fH)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5075(m, cX, uX, uY, uZ)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5121(m, cX, u0, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	mQ = aC
	mR = fG
	goto eR
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uz = Fn5154(m, aC, O)
	a = m.M
	if uz == -1 {
		fG = 350
		fH = O
		goto ca
	}
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5069(m, cU, b+128, b+124, b+120)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[149])))
	uC = Fn5078(m, uB, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if mD != 0 {
		goto eS
	}
	fD = 0
	Fn5060(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5060(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	uF = m.G20
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	mE = Fn5070(m, cU, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mE
	if mE != 0 {
		goto eV
	}
	mO = 352
	mP = O
eW:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5075(m, cU, uR, uS, uT)
	a = m.M
	fG = mO
	fH = mP
	goto ca
eV:
	mF = m.G1
	Fn5071(m, mF+43516, 352, mF+1482)
	a = m.M
	Fn5072(m, cU, b+172, b+168, b+116)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mG {
		bk = fE
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mG + 1
	uH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = uH
eX:
	mH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mH {
		goto cb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mI
	if mI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cb:
	uI = Fn5154(m, aC, bk)
	a = m.M
	if uI != -1 {
		goto eY
	}
	bl = 354
q:
	fF = 0
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fF
	Fn5060(m, fF)
	a = m.M
	Fn5156(m, cW, b+100, b+96, b+92)
	a = m.M
	Fn5072(m, cW, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		goto cc
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cc:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5075(m, cW, uL, uM, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5121(m, cW, uO, uP, uQ)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	mO = bl
	mP = fF
	goto eW
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	cV = 355
	uJ = m.G34
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	bS = Fn5078(m, uK, b+52, -2147483647)
	a = m.M
	if bS == mJ {
		bl = cV
		goto q
	}
	Fn5153(m, bS, bk)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mK {
		bl = cV
		goto q
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mL
	if mL != 0 {
		bl = cV
		goto q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bl = cV
	goto q
eP:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = m4
	gG = fQ
	gH = d
	gI = e
	gJ = fJ
	gK = f
	gL = ad
	gM = cZ
	gN = g
	gO = ae
	gP = m4
	gQ = m3
	goto O
eJ:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vq = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	vr = m.G32
	if vq != vr {
		c3 = -2147483647
		c4 = b + 44
		goto aq
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb + 1
eZ:
	nc = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nc + 1
e0:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	fX = 2
	fY = b + 40
	nd = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nd {
		c3 = fX
		c4 = fY
		goto aq
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ne
	if ne != 0 {
		c3 = fX
		c4 = fY
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	c3 = fX
	c4 = fY
aq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	vt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vu = Fn5078(m, vt, c4, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5060(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ce:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nh
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cf:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if nl == nk {
		ag = fz
		ah = nh
		goto e
	}
	nm = 0
	Fn5153(m, nl, nm)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nn = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nn {
		goto cg
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = no
	if no != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cg:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = np
	gX = d
	gY = e
	gZ = nm
	g0 = fz
	g1 = f
	g2 = ad
	g3 = np
	g4 = g
	g5 = ae
	goto az
dk:
	vz = m.Env.PyObject_GetAttr(m, c9, nT)
	a = m.M
	f7 = vz
	goto dl
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nY {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = nY + 1
e1:
	nZ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nZ {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ + 1
e2:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	gd = 2
	ge = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < n0 {
		da = ge
		db = gd
		goto ac
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = n1
	if n1 != 0 {
		da = ge
		db = gd
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	da = ge
	db = gd
	goto ac
dn:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto ch
	}
	vH = m.G20
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oa, vI)
	a = m.M
	if vJ != 0 {
		goto e3
	}
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ob
	gr = 262
	gs = ob
	gt = br
	goto Z
ch:
	gi = Fn5086(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if gi != 0 {
		dd = gi
		goto dp
	}
	gr = 262
	gs = 0
	gt = br
	goto Z
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
dq:
	gj = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oc {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oc + 1
e4:
	od = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < od {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = od + 1
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk
	gm = 2
	gn = b + 48
	oe = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oe {
		de = gn
		df = gm
		goto ae
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = of
	if of != 0 {
		de = gn
		df = gm
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	de = gn
	df = gm
	goto ae
cZ:
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ou {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ou + 1
e6:
	ov = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ov {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ov + 1
e7:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gv
	gx = 2
	gy = b + 48
	ow = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < ow {
		di = gy
		dj = gx
		goto X
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ox
	if ox != 0 {
		di = gy
		dj = gx
		goto X
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	di = gy
	dj = gx
	goto X
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var mG, b, mH, d9, mI, mJ, mK, ea, eb, cs, cO, ec, ed, ee, ef, eg int32
	var eh, cP, mL, mM, mN, mO, cQ, ei, cR, ej, mP, ek, cS, mQ, el, mR int32
	var em, en, eo, ep, eq, er, es, cT, P, bS, et, eu, cU, mS, mT, bc int32
	var ct, aL, mU, mV, ev, ew, mW, ex, ey, cV, bT, mX, mY, cW, cu, cX int32
	var cY, cv, cw, cZ, c0, cx, c1, mZ, m0, ez, eA, cy, m1, cz, eB, eC int32
	var m2, eD, eE, c2, cA, eF, m3, eG, eH, c3, c4, eI, eJ, eK, eL, eM int32
	var c5, Y, Z, m4, m5, m6, eN, m7, eO, m8, eP, m9, eQ, na, eR, nb int32
	var eS, nc, eT, nd, eU, ne, eV, nf, eW, bU, eX, eY, eZ, e0, ng, nh int32
	var c6, ni, nj, nk, e1, e2, e3, e4, e5, e6, e7, nl, nm, nn, no, np int32
	var nq, c7, nr, ns, nt, nu, c8, nv, nw, e8, nx, ny, nz, nA, nB, nC int32
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int32
	var c9, nT, nU, bd, e9, nV, nW, nX, fa, fb, da, nY, nZ, be, fc, n0 int32
	var n1, n2, fd, fe, db, n3, n4, bf, ff, n5, n6, n7, fg, fh, dc, n8 int32
	var n9, bg, fi, oa, ob, oc, fj, fk, dd, od, oe, bh, fl, of, og, oh int32
	var fm, fn, de, oi, oj, bi, fo, ok, ol, om, fp, fq, df, on, oo, bj int32
	var fr, op, oq, or, fs, ft, dg, os, ot, bk, fu, ou, ov, ow, fv, fw int32
	var dh, ox, oy, bl, fx, oz, oA, oB, fy, fz, di, oC, oD, bm, fA, oE int32
	var oF, oG, fB, fC, cB, oH, oI, oJ, bn, dj, oK, oL, dk, fD, bo, oM int32
	var oN, oO, fE, fF, fG, fH, fI, dl, oP, oQ, bp, fJ, oR, oS, oT, fK int32
	var fL, dm, oU, oV, bq, fM, oW, oX, oY, fN, fO, dn, oZ, o0, br, fP int32
	var o1, o2, o3, fQ, fR, do, o4, o5, bs, fS, o6, o7, o8, fT, fU, dp int32
	var o9, pa, bt, fV, pb, pc, pd, fW, fX, dq, pe, pf, bu, fY, pg, ph int32
	var pi, fZ, f0, dr, pj, pk, bv, f1, pl, pm, pn, f2, f3, ds, po, pp int32
	var bw, f4, pq, pr, ps, f5, f6, dt, pt, pu, bx, f7, pv, pw, px, f8 int32
	var f9, du, py, pz, by, ga, pA, pB, pC, gb, gc, pD, pE, af, pF, gd int32
	var pG, ge, pH, pI, bz, gf, gg, gh, gi, pJ, pK, bA, gj, gk, gl, gm int32
	var pL, pM, pN, gn, gp, bV, gq, pO, pP, pQ, pR, ag, pS, pT, dv, gr int32
	var gs, gt, pU, pV, pW, gu, gv, dw, dx, pX, gw, pY, B, gx, bW, dy int32
	var pZ, p0, p1, p2, ah, p3, p4, p5, p6, gy, p7, p8, gz, gA, gB, gC int32
	var cC, gD, bX, p9, qa, qb, qc, aa, qd, qe, dz, gE, qf, qg, qh, gF int32
	var qi, qj, gG, gH, gI, gJ, cD, gK, bY, qk, ql, qm, qn, ai, qo, qp int32
	var qq, qr, gL, qs, qt, gM, gN, gO, gP, gQ, qu, qv, gR, qw, aM, gS int32
	var qx, gT, gU, qy, qz, qA, gV, gW, gX, gY, qB, qC, aj, qD, gZ, qE int32
	var g0, qF, qG, aN, g1, g2, g3, D, g4, g5, g6, cE, u, g7, g8, C int32
	var dA, g9, ha, qH, l, hb, qI, qJ, hc, hd, he, H, cF, hf, bZ, qK int32
	var qL, qM, qN, ab, qO, qP, qQ, qR, qS, hg, qT, qU, hh, hi, hj, cG int32
	var hk, b0, qV, qW, qX, qY, ak, qZ, q0, q1, q2, hl, q3, q4, hm, hn int32
	var ho, cH, hp, b1, q5, q6, q7, q8, al, q9, ra, rb, rc, hq, rd, re int32
	var hr, hs, ht, cI, hu, b2, rf, rg, rh, ri, am, rj, rk, rl, rm, hv int32
	var rn, ro, hw, hx, hy, rp, rq, an, rr, hz, hA, hB, rs, rt, ru, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, V, dB, b3, rv, rw, rx, ry, aO, rz int32
	var hK, rA, rB, rC, hL, hM, dC, dD, rD, hN, rE, W, hO, b4, dE, rF int32
	var rG, rH, rI, ao, rJ, rK, rL, rM, hP, rN, rO, hQ, hR, hS, hT, hU int32
	var rP, rQ, hV, rR, aP, rS, hW, hX, rT, rU, rV, hY, hZ, h0, h1, dF int32
	var dG, rW, h2, rX, j, h3, b5, dH, rY, rZ, r0, r1, ap, r2, r3, r4 int32
	var r5, h4, r6, r7, h5, h6, h7, h8, h9, cJ, b6, r8, r9, sa, sb, aq int32
	var sc, sd, se, sf, ia, sg, sh, ib, ic, id, ie, ig, dI, b7, si, sj int32
	var sk, sl, ar, sm, sn, so, sp, ih, sq, sr, ii, ij, ik, il, im, dJ int32
	var b8, ss, st, su, sv, as, sw, sx, sy, sz, in, sA, sB, io, ip, iq int32
	var ir, is, dK, b9, sC, sD, sE, sF, at, sG, sH, sI, sJ, it, sK, sL int32
	var iu, iv, iw, ix, iy, sM, sN, iz, sO, aQ, sP, iA, iB, sQ, sR, sS int32
	var iC, iD, iE, iF, sT, sU, au, sV, iG, sW, iH, sX, sY, bB, iI, iJ int32
	var iK, iL, sZ, s0, bC, iM, iN, iO, iP, s1, s2, s3, iQ, iR, s4, s5 int32
	var av, s6, iS, s7, iT, s8, s9, aR, iU, iV, dL, dM, ta, tb, aS, iW int32
	var bD, iX, iY, iZ, i0, i1, i2, i3, tc, td, te, i4, i5, tf, tg, aw int32
	var th, i6, ti, i7, tj, tk, bE, i8, i9, ja, tl, tm, bF, jb, jc, jd int32
	var je, tn, to, tp, jf, jg, bG, jh, ji, tq, tr, ts, jj, jk, bH, jl int32
	var jm, tt, tu, tv, jn, jo, dN, ca, tw, tx, ty, tz, aT, tA, jp, tB int32
	var tC, tD, jq, jr, bI, cb, tE, tF, tG, tH, aU, tI, js, tJ, tK, tL int32
	var jt, ju, jv, tM, tN, Q, E, jw, cK, F, jx, jy, U, dO, jz, tO int32
	var tP, I, tQ, tR, jA, jB, ac, cc, jC, tS, tT, tU, tV, ad, tW, tX int32
	var tY, tZ, t0, jD, t1, t2, jE, jF, jG, t3, t4, ax, t5, jH, jI, jJ int32
	var jK, t6, t7, t8, jL, jM, jN, jO, jP, jQ, jR, jS, jT, cd, t9, ua int32
	var ub, uc, aV, ud, jU, ue, uf, ug, jV, jW, ce, uh, ui, uj, uk, ay int32
	var ul, um, dP, jX, jY, jZ, un, uo, up, j0, j1, dQ, cf, uq, ur, us int32
	var ut, aW, uu, j2, uv, uw, ux, j3, j4, dR, cg, uy, uz, uA, uB, aX int32
	var uC, j5, uD, uE, uF, j6, j7, v, j8, aY, uG, uH, uI, uJ, j9, uK int32
	var uL, uM, uN, ka, uO, uP, uQ, uR, dS, uS, uT, uU, uV, uW, uX, bJ int32
	var kb, uY, uZ, u0, kc, kd, ke, u1, u2, az, u3, kf, u4, kg, u5, u6 int32
	var aZ, kh, ki, kj, u7, u8, u9, kk, kl, cL, km, va, vb, vc, kn, ko int32
	var r, X, vd, ve, aA, vf, kp, vg, kq, vh, vi, a0, kr, ks, kt, vj int32
	var vk, vl, ku, kv, kw, vm, vn, aB, vo, kx, vp, ky, vq, vr, a1, kz int32
	var kA, kB, vs, vt, vu, kC, kD, kE, vv, vw, aC, vx, kF, vy, kG, vz int32
	var vA, a2, kH, kI, kJ, vB, vC, vD, kK, kL, dT, vE, vF, aD, vG, kM int32
	var vH, kN, vI, vJ, a3, kO, kP, kQ, vK, vL, vM, kR, kS, kT, vN, vO int32
	var aE, vP, kU, vQ, kV, vR, vS, a4, kW, kX, kY, vT, vU, vV, kZ, k0 int32
	var dU, vW, vX, aF, vY, k1, vZ, k2, v0, v1, a5, k3, k4, k5, v2, v3 int32
	var v4, k6, k7, k8, k9, v5, v6, v7, la, lb, dV, dW, v8, lc, v9, k int32
	var ld, ch, le, wa, wb, wc, wd, aG, we, wf, wg, wh, lf, wi, wj, lg int32
	var lh, li, lj, dX, lk, ci, wk, wl, wm, wn, aH, wo, wp, wq, wr, ll int32
	var ws, wt, lm, ln, lo, lp, dY, lq, cj, wu, wv, ww, wx, aI, wy, wz int32
	var wA, wB, lr, wC, wD, ls, lt, lu, lv, dZ, lw, ck, wE, wF, wG, wH int32
	var aJ, wI, wJ, wK, wL, lx, wM, wN, ly, lz, lA, lB, d0, lC, cl, wO int32
	var wP, wQ, wR, aK, wS, wT, wU, wV, lD, wW, wX, lE, lF, lG, lH, lI int32
	var wY, wZ, lJ, w0, a6, lK, w1, lL, lM, w2, w3, w4, lN, lO, lP, lQ int32
	var lR, w5, w6, w7, w8, cm, lS, w9, xa, xb, xc, a7, xd, lT, lU, xe int32
	var xf, xg, lV, lW, d1, cn, xh, xi, xj, xk, a8, xl, lX, xm, xn, xo int32
	var lY, lZ, l1, xp, xq, co, cM, l2, l3, l4, l5, bK, l6, l7, xr, xs int32
	var xt, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, R int32
	var S, T, mm, d2, d3, n, o, p, q, mn, G, J, K, L, N, O int32
	var mo, mp, w, x, y, z, A, mq, mr, bL, bM, bN, bO, d, e, f int32
	var g, ms, mt, cp, cq, cr, bP, bQ, bR, mu, mv, a9, ba, bb, mw, mx int32
	var s, t, my, xu, xv, xw, d4, d5, mz, mA, c, h, i, xx, mB, xy int32
	var xz, d6, mC, cN, xA, mD, mE, xB, xC, xD, xE, ae, xF, xG, mF, d7 int32
	var d8 int32
	var xH, xI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mP, pS, p3, qd, qo, qx, qO, qP, qZ, q9, rj, rr, rz, rJ, rS, r2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sc, sm, sw, sG, sP, tA, tI, tW, tX, t5, ud, ul, uu, uC, we, wo
	_, _, _, _, _, _ = wy, wI, wS, w1, xd, xl
	mG = m.G0
	b = mG - 256
	m.G0 = b
	mH = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[150])))
	if d9 == 0 {
		goto bw
	}
	if d9 != l0 {
		goto bx
	}
	d7 = 0
	d8 = b
o:
	m.G0 = d8 + 256
	return d7
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ea + 1
by:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[150]))) = l0
	cs = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[151]))) = cs
	cO = 0
	if cs != 0 {
		goto bz
	}
	c = b
	h = cO
	i = 1
a:
	xx = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[150])))
	if mB == 0 {
		goto bA
	}
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[151])))
	if h^1|base.B2i32(xz == 0) != 0 {
		cN = mB
		goto bB
	}
	d6 = m.G1
	Fn8160(m, d6+8422, i, d6+1010)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[150])))
	if mC == 0 {
		ae = c
		goto i
	}
	cN = mC
bB:
	xA = m.G1
	*(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[150]))) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mD {
		ae = c
		goto i
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mE
	if mE != 0 {
		ae = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	ae = c
i:
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[150])))
	if xG != 0 {
		goto bC
	}
	mF = -1
bD:
	d7 = mF
	d8 = ae
	goto o
bx:
	mI = m.G1
	mJ = m.G6
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	m.Env.PyErr_SetString(m, mK, mI+100037)
	a = m.M
	d7 = -1
	d8 = b
	goto o
bz:
	ec = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ec {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ec + 1
bE:
	ed = m.G1
	ee = m.Env.PyImport_AddModuleRef(m, ed+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[152]))) = ee
	if ee == 0 {
		c = b
		h = cO
		i = 1
		goto a
	}
	ef = m.G1
	eg = m.Env.PyImport_AddModuleRef(m, ef+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[153]))) = eg
	if eg == 0 {
		c = b
		h = cO
		i = 1
		goto a
	}
	eh = 0
	cP = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[150])))
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[152])))
	mN = m.Env.PyObject_SetAttrString(m, mL, cP+88218, mM)
	a = m.M
	if !(eh <= mN) {
		c = b
		h = eh
		i = 1
		goto a
	}
	mO = m.G7
	cQ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if cQ&-65536 == 51314688 {
		goto bF
	}
	ei = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cQ)>>(uint(ei)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cR + 8427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR + 57751
	ej = b + 48
	mP = m.Env.PyOS_snprintf(m, ej, int32(200), cR+79204, b+ei)
	a = m.M
	ek = 1
	cS = 0
	mQ = m.Env.PyErr_WarnEx(m, cS, ej, ek)
	a = m.M
	if mQ < cS {
		c = b
		h = cS
		i = ek
		goto a
	}
bF:
	el = 0
	mR = m.G1
	em = m.Env.PyTuple_New(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[154]))) = em
	if em == 0 {
		c = b
		h = el
		i = 1
		goto a
	}
	en = 0
	eo = m.G1
	ep = m.Env.PyBytes_FromStringAndSize(m, eo+107070, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[155]))) = ep
	if ep == 0 {
		c = b
		h = en
		i = 1
		goto a
	}
	eq = 0
	er = m.G1
	es = m.Env.PyUnicode_FromStringAndSize(m, er+107070, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[156]))) = es
	if es == 0 {
		c = b
		h = eq
		i = 1
		goto a
	}
	cT = 0
	P = m.Env.PyBytes_FromStringAndSize(m, cT, int32(5579))
	a = m.M
	if P == cT {
		c = b
		h = cT
		i = 1
		goto a
	}
	bS = P + 16
	et = 0
	eu = et
	cU = et
bG:
	mS = m.G1
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS+451968+cU))))
	bc = eu
	ct = mT | 65280
	aL = cU + 1
bH:
	if ct&1 == 0 {
		goto bI
	}
	mU = m.G1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+451968+aL))))
	*(*uint8)(unsafe.Add(a, uint32(bS+bc))) = uint8(mV)
	ev = 1
	cv = bc + ev
	cw = aL + ev
bJ:
	if 5579 <= uint32(cv) {
		goto bK
	}
	if ct&512 == 0 {
		eu = cv
		cU = cw
		goto bG
	}
	bc = cv
	ct = int32(uint32(ct) >> 1)
	aL = cw
	goto bH
bK:
	if cw != 4117 {
		goto bL
	}
	cZ = 0
	c0 = cZ
	cx = cZ
	c1 = cZ
bM:
	mZ = m.G1
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+450336+cx))))
	ez = m0 & 63
	eA = 0
	cy = m.Env.PyUnicode_DecodeUTF8(m, bS+c0, ez, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	if cy == eA {
		cz = cy
		goto p
	}
	if uint32(c1) < 21 {
		cz = cy
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = m1
p:
	if cz != 0 {
		goto bN
	}
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eB {
		goto q
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eC
	if eC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	c = b
	h = 0
	i = 1
	goto a
bI:
	ew = aL + 2
	mW = m.G1
	ex = mW + 451968 + aL
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ex))))
	cV = ey & 255
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ex+1))))
	if ey <= -1 {
		goto bO
	}
	cW = ew
	cu = bT
	cX = cV
r:
	cY = cu + 3
	if cY == 0 {
		goto bP
	}
	base.MemoryCopy(m, bS+bc, bS+(bc-(cX+cu))+-3, cY)
bP:
	cv = cY + bc
	cw = cW
	goto bJ
bO:
	if !(base.I32_extend8_s(bT) < 0) {
		cW = ew
		cu = bT & 31
		cX = bT<<2&384 + cV
		goto r
	}
	mX = m.G1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX+451968+aL+2))))
	cW = aL + 3
	cu = mY
	cX = bT<<7&16256 + cV
	goto r
bL:
	xu = m.G1
	xv = m.G6
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	m.Env.PyErr_SetString(m, xw, xu+77708)
	a = m.M
	d4 = 1
	d5 = 0
	mz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mz {
		c = b
		h = d5
		i = d4
		goto a
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mA
	if mA != 0 {
		c = b
		h = d5
		i = d4
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	h = d5
	i = d4
	goto a
bQ:
	c2 = eD
	cA = -160
bR:
	eF = m.G1
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(eF+451808+cA+160))))
	eG = m3 & 511
	eH = m.Env.PyBytes_FromStringAndSize(m, bS+c2, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF+977188+cA+2056))) = eH
	if eH != 0 {
		goto bS
	}
	c3 = 1
	c4 = 0
	eI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eI {
		c = b
		h = c4
		i = c3
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	if eJ != 0 {
		c = b
		h = c4
		i = c3
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	h = c4
	i = c3
	goto a
bN:
	m2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m2+977188+cx+424))) = cz
	eD = c0 + ez
	eE = c1 + 1
	if eE != 368 {
		c0 = eD
		cx = cx + 4
		c1 = eE
		goto bM
	}
	goto bQ
bT:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto s
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	c5 = 424
bU:
	Y = 1
	Z = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4+977188+c5)))
	m6 = m.Env.PyObject_Hash(m, m5)
	a = m.M
	if m6 == -1 {
		c = b
		h = Z
		i = Y
		goto a
	}
	eN = c5 + 4
	if eN != 2056 {
		c5 = eN
		goto bU
	}
	m7 = m.G1
	eO = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[157]))) = eO
	if eO == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	m8 = m.G1
	eP = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[158]))) = eP
	if eP == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	m9 = m.G1
	eQ = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[159]))) = eQ
	if eQ == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	na = m.G1
	eR = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[160]))) = eR
	if eR == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	nb = m.G1
	eS = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[161]))) = eS
	if eS == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	nc = m.G1
	eT = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[162]))) = eT
	if eT == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	nd = m.G1
	eU = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[163]))) = eU
	if eU == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	ne = m.G1
	eV = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[164]))) = eV
	if eV == 0 {
		c = b
		h = Z
		i = Y
		goto a
	}
	nf = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nf
	eW = 1
	bU = m.Env.PyTuple_Pack(m, eW, b)
	a = m.M
	if bU == 0 {
		goto bV
	}
	eX = m.G1
	eY = Fn8129(m, 0, eX+837344, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[165]))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eZ {
		c6 = eY
		goto bW
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = e0
	if e0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bX:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[165])))
	c6 = nh
bW:
	if c6 != 0 {
		e1 = c6
		goto t
	}
bV:
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni == 0 {
		goto bY
	}
	c = b
	h = eW
	i = 1
	goto a
bS:
	eK = cA + 4
	if eK != 0 {
		c2 = c2 + eG
		cA = eK
		goto bR
	}
	goto bT
t:
	e2 = m.G1
	e3 = 0
	e4 = Fn8129(m, e1, e2+837432, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[166]))) = e4
	if e4 == e3 {
		goto bZ
	}
	e5 = m.G1
	e6 = 0
	e7 = Fn8129(m, e6, e5+837452, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[167]))) = e7
	if e7 != 0 {
		goto b0
	}
bZ:
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl != 0 {
		goto d
	}
b0:
	nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if nm != 0 {
		goto d
	}
	nn = m.Env.PyErr_Occurred(m)
	a = m.M
	if nn != 0 {
		goto d
	}
	no = m.Env.PyErr_Occurred(m)
	a = m.M
	if no != 0 {
		goto d
	}
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[168])))
	if nq == 0 {
		goto b1
	}
	c7 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[150])))
	ns = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[169])))
	nt = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[170])))
	nu = m.Env.PyObject_SetAttr(m, nr, ns, nt)
	a = m.M
	if nu < 0 {
		goto d
	}
b1:
	c8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c8 == 0 {
		goto d
	}
	nv = m.G1
	nw = m.Env.PyDict_GetItemString(m, c8, nv+8427)
	a = m.M
	if nw != 0 {
		goto b2
	}
	e8 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[150])))
	ny = m.Env.PyDict_SetItemString(m, c8, e8+8427, nx)
	a = m.M
	if ny < 0 {
		goto d
	}
b2:
	nz = Fn8130(m)
	a = m.M
	if nz < 0 {
		goto d
	}
	nA = Fn8131(m)
	a = m.M
	if nA < 0 {
		goto d
	}
	nB = Fn8132(m)
	a = m.M
	if nB < 0 {
		goto d
	}
	nC = Fn8133(m)
	a = m.M
	if nC < 0 {
		goto d
	}
	nD = Fn8134(m)
	a = m.M
	if nD < 0 {
		goto d
	}
	nE = Fn8135(m)
	a = m.M
	if nE < 0 {
		goto d
	}
	nF = Fn8136(m)
	a = m.M
	if nF < 0 {
		goto d
	}
	nG = Fn8137(m)
	a = m.M
	if nG < 0 {
		goto d
	}
	nH = Fn8138(m)
	a = m.M
	if nH < 0 {
		goto d
	}
	nI = Fn8139(m)
	a = m.M
	if nI < 0 {
		goto d
	}
	nJ = Fn8140(m)
	a = m.M
	if nJ < 0 {
		goto d
	}
	nK = Fn8141(m)
	a = m.M
	if nK < 0 {
		goto d
	}
	nL = Fn8142(m)
	a = m.M
	if nL < 0 {
		goto d
	}
	nM = Fn8143(m)
	a = m.M
	if nM < 0 {
		goto d
	}
	nN = Fn8144(m)
	a = m.M
	if nN < 0 {
		goto d
	}
	nO = Fn8145(m)
	a = m.M
	if nO < 0 {
		goto d
	}
	nP = Fn8146(m)
	a = m.M
	if nP < 0 {
		goto d
	}
	nQ = Fn8147(m)
	a = m.M
	if nQ < 0 {
		goto d
	}
	nR = Fn8148(m)
	a = m.M
	if nR < 0 {
		goto d
	}
	nS = Fn8149(m)
	a = m.M
	if nS < 0 {
		goto d
	}
	c9 = 0
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[171])))
	bd = Fn8150(m, nU, c9, c9)
	a = m.M
	if bd != 0 {
		goto b3
	}
	s = b
	t = 11
e:
	c = s
	h = 1
	i = t
	goto a
bY:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[165])))
	e1 = nk
	goto t
d:
	my = 1
	c = b
	h = my
	i = my
	goto a
b3:
	e9 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[151])))
	nW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[171])))
	nX = m.Env.PyDict_SetItem(m, nV, nW, bd)
	a = m.M
	if 0 <= nX {
		goto b4
	}
	n = bd
	o = 11
	p = c9
	q = 0
c:
	mn = 0
	G = n
	J = o
	K = p
	L = mn
	N = mn
	O = q
h:
	mo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mo {
		goto u
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mp
	if mp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if L == 0 {
		bL = J
		bM = K
		bN = N
		bO = O
		goto j
	}
	w = J
	x = K
	y = L
	z = N
	A = O
f:
	mq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mq {
		bL = w
		bM = x
		bN = z
		bO = A
		goto j
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mr
	if mr != 0 {
		bL = w
		bM = x
		bN = z
		bO = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bL = w
	bM = x
	bN = z
	bO = A
j:
	if bN == 0 {
		cp = bL
		cq = bM
		cr = bO
		goto k
	}
	d = bL
	e = bM
	f = bN
	g = bO
b:
	ms = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ms {
		cp = d
		cq = e
		cr = g
		goto k
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mt
	if mt != 0 {
		cp = d
		cq = e
		cr = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cp = d
	cq = e
	cr = g
k:
	if cr == 0 {
		a9 = b
		ba = cp
		bb = cq
		goto l
	}
	bP = cp
	bQ = cq
	bR = cr
m:
	mu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < mu {
		a9 = b
		ba = bP
		bb = bQ
		goto l
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mv
	if mv != 0 {
		a9 = b
		ba = bP
		bb = bQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a9 = b
	ba = bP
	bb = bQ
l:
	if bb == 0 {
		s = a9
		t = ba
		goto e
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mw {
		s = a9
		t = ba
		goto e
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mx
	if mx != 0 {
		s = a9
		t = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	s = a9
	t = ba
	goto e
v:
	s = b
	t = 35
	goto e
b4:
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	da = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[172])))
	be = Fn8150(m, nZ, da, da)
	a = m.M
	if be == 0 {
		s = b
		t = 12
		goto e
	}
	fc = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[151])))
	n1 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[172])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, be)
	a = m.M
	if !(0 <= n2) {
		n = be
		o = 12
		p = da
		q = 0
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto x
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fe
	if fe != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	db = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[173])))
	bf = Fn8150(m, n4, db, db)
	a = m.M
	if bf == 0 {
		s = b
		t = 13
		goto e
	}
	ff = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[151])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[173])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, bf)
	a = m.M
	if !(0 <= n7) {
		n = bf
		o = 13
		p = db
		q = 0
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fg {
		goto y
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fh
	if fh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	dc = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[174])))
	bg = Fn8150(m, n9, dc, dc)
	a = m.M
	if bg == 0 {
		s = b
		t = 14
		goto e
	}
	fi = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[151])))
	ob = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[174])))
	oc = m.Env.PyDict_SetItem(m, oa, ob, bg)
	a = m.M
	if !(0 <= oc) {
		n = bg
		o = 14
		p = dc
		q = 0
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	dd = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[175])))
	bh = Fn8150(m, oe, dd, dd)
	a = m.M
	if bh == 0 {
		s = b
		t = 15
		goto e
	}
	fl = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[151])))
	og = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[175])))
	oh = m.Env.PyDict_SetItem(m, of, og, bh)
	a = m.M
	if !(0 <= oh) {
		n = bh
		o = 15
		p = dd
		q = 0
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fm {
		goto A
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fn
	if fn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	de = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[176])))
	bi = Fn8150(m, oj, de, de)
	a = m.M
	if bi == 0 {
		s = b
		t = 16
		goto e
	}
	fo = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[151])))
	ol = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[176])))
	om = m.Env.PyDict_SetItem(m, ok, ol, bi)
	a = m.M
	if !(0 <= om) {
		n = bi
		o = 16
		p = de
		q = 0
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	df = 0
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[177])))
	bj = Fn8150(m, oo, df, df)
	a = m.M
	if bj == 0 {
		s = b
		t = 17
		goto e
	}
	fr = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[151])))
	oq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[177])))
	or = m.Env.PyDict_SetItem(m, op, oq, bj)
	a = m.M
	if !(0 <= or) {
		n = bj
		o = 17
		p = df
		q = 0
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	dg = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[178])))
	bk = Fn8150(m, ot, dg, dg)
	a = m.M
	if bk == 0 {
		s = b
		t = 18
		goto e
	}
	fu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[151])))
	ov = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[178])))
	ow = m.Env.PyDict_SetItem(m, ou, ov, bk)
	a = m.M
	if !(0 <= ow) {
		n = bk
		o = 18
		p = dg
		q = 0
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fv {
		goto D
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fw
	if fw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	dh = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[179])))
	bl = Fn8150(m, oy, dh, dh)
	a = m.M
	if bl == 0 {
		s = b
		t = 19
		goto e
	}
	fx = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[151])))
	oA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[179])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, bl)
	a = m.M
	if !(0 <= oB) {
		n = bl
		o = 19
		p = dh
		q = 0
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
E:
	di = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[180])))
	bm = Fn8150(m, oD, di, di)
	a = m.M
	if bm == 0 {
		s = b
		t = 20
		goto e
	}
	fA = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[151])))
	oF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[180])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, bm)
	a = m.M
	if !(0 <= oG) {
		n = bm
		o = 20
		p = di
		q = 0
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
F:
	cB = m.G1
	xH = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xH
	oH = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[184])))
	bn = Fn8150(m, oJ, b+48, 4)
	a = m.M
	if bn == 0 {
		s = b
		t = 22
		goto e
	}
	dj = m.G1
	xI = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xI
	oK = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oL
	dk = 0
b5:
	fD = *(*int32)(unsafe.Add(a, uint32(b+48+dk)))
	bo = Fn8151(m, bn, fD)
	a = m.M
	if bo == 0 {
		goto G
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[151])))
	oO = m.Env.PyDict_SetItem(m, oN, fD, bo)
	a = m.M
	if oO < 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fE {
		goto H
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fF
	if fF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
H:
	fG = dk + 4
	if fG != 16 {
		dk = fG
		goto b5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	dl = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[185])))
	bp = Fn8150(m, oQ, dl, dl)
	a = m.M
	if bp != 0 {
		goto b6
	}
	s = b
	t = 24
	goto e
n:
	n = B
	o = d2
	p = d3
	q = 0
	goto c
g:
	mm = 0
	w = R
	x = mm
	y = S
	z = T
	A = mm
	goto f
J:
	R = mk
	S = ml
	T = 0
	goto g
K:
	d = 347
	e = 0
	f = r
	g = mj
	goto b
L:
	G = me
	J = mf
	K = mg
	L = mh
	N = 0
	O = mi
	goto h
M:
	me = ma
	mf = mb
	mg = mc
	mh = md
	mi = 0
	goto L
G:
	ma = bn
	mb = 22
	mc = 0
	md = bo
	goto M
b6:
	fJ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[151])))
	oS = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[185])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, bp)
	a = m.M
	if !(0 <= oT) {
		n = bp
		o = 24
		p = dl
		q = 0
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
N:
	dm = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[186])))
	bq = Fn8150(m, oV, dm, dm)
	a = m.M
	if bq == 0 {
		s = b
		t = 25
		goto e
	}
	fM = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[151])))
	oX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[186])))
	oY = m.Env.PyDict_SetItem(m, oW, oX, bq)
	a = m.M
	if !(0 <= oY) {
		n = bq
		o = 25
		p = dm
		q = 0
		goto c
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fN {
		goto O
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fO
	if fO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
O:
	dn = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[187])))
	br = Fn8150(m, o0, dn, dn)
	a = m.M
	if br == 0 {
		s = b
		t = 26
		goto e
	}
	fP = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[151])))
	o2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[186])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, br)
	a = m.M
	if !(0 <= o3) {
		n = br
		o = 26
		p = dn
		q = 0
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fQ {
		goto P
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fR
	if fR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
P:
	do = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[188])))
	bs = Fn8150(m, o5, do, do)
	a = m.M
	if bs == 0 {
		s = b
		t = 27
		goto e
	}
	fS = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[151])))
	o7 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[186])))
	o8 = m.Env.PyDict_SetItem(m, o6, o7, bs)
	a = m.M
	if !(0 <= o8) {
		n = bs
		o = 27
		p = do
		q = 0
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	dp = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[189])))
	bt = Fn8150(m, pa, dp, dp)
	a = m.M
	if bt == 0 {
		s = b
		t = 28
		goto e
	}
	fV = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[151])))
	pc = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[186])))
	pd = m.Env.PyDict_SetItem(m, pb, pc, bt)
	a = m.M
	if !(0 <= pd) {
		n = bt
		o = 28
		p = dp
		q = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fW {
		goto R
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fX
	if fX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
R:
	dq = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[190])))
	bu = Fn8150(m, pf, dq, dq)
	a = m.M
	if bu == 0 {
		s = b
		t = 29
		goto e
	}
	fY = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[151])))
	ph = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[186])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, bu)
	a = m.M
	if !(0 <= pi) {
		n = bu
		o = 29
		p = dq
		q = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fZ {
		goto S
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f0
	if f0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	dr = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[191])))
	bv = Fn8150(m, pk, dr, dr)
	a = m.M
	if bv == 0 {
		s = b
		t = 30
		goto e
	}
	f1 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[151])))
	pm = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[186])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, bv)
	a = m.M
	if !(0 <= pn) {
		n = bv
		o = 30
		p = dr
		q = 0
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
T:
	ds = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[192])))
	bw = Fn8150(m, pp, ds, ds)
	a = m.M
	if bw == 0 {
		s = b
		t = 31
		goto e
	}
	f4 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[151])))
	pr = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[192])))
	ps = m.Env.PyDict_SetItem(m, pq, pr, bw)
	a = m.M
	if !(0 <= ps) {
		n = bw
		o = 31
		p = ds
		q = 0
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
U:
	dt = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[193])))
	bx = Fn8150(m, pu, dt, dt)
	a = m.M
	if bx == 0 {
		s = b
		t = 32
		goto e
	}
	f7 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[151])))
	pw = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[193])))
	px = m.Env.PyDict_SetItem(m, pv, pw, bx)
	a = m.M
	if !(0 <= px) {
		n = bx
		o = 32
		p = dt
		q = 0
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f9
	if f9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	du = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[194])))
	by = Fn8150(m, pz, du, du)
	a = m.M
	if by == 0 {
		s = b
		t = 33
		goto e
	}
	ga = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[151])))
	pB = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[195])))
	pC = m.Env.PyDict_SetItem(m, pA, pB, by)
	a = m.M
	if !(0 <= pC) {
		n = by
		o = 33
		p = du
		q = 0
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gb {
		goto W
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gc
	if gc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[177])))
	af = Fn8152(m, pE)
	a = m.M
	if af == 0 {
		goto v
	}
	pF = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[196])))
	pG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if ge == 0 {
		goto b7
	}
	pH = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, af, gd)
	a = m.M
	bz = pH
b8:
	if bz != 0 {
		goto b9
	}
	gf = 0
	d = 35
	e = gf
	f = af
	g = gf
	goto b
b7:
	pI = m.Env.PyObject_GetAttr(m, af, gd)
	a = m.M
	bz = pI
	goto b8
b9:
	gg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gg {
		goto X
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gh
	if gh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
X:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gi
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pK
	bA = Fn8153(m, bz, b+52, -2147483647, gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gj {
		goto Y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gk
	if gk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Y:
	if bA == 0 {
		goto v
	}
	gl = 0
	gm = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[151])))
	pM = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[198])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bA)
	a = m.M
	if !(gl <= pN) {
		n = bA
		o = 35
		p = gl
		q = 0
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gn {
		goto Z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gp
	if gp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Z:
	bV = m.G1
	gq = 0
	pO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[199])))
	pP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[200])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	pR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[201])))
	ag = Fn8154(m, bV+836880, gq, pO, gq, pP, pQ, pR)
	a = m.M
	if ag == 0 {
		s = b
		t = 38
		goto e
	}
	pS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	pT = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = dv
	gr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gr + 1
ca:
	gs = 0
	gt = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[151])))
	pV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[199])))
	pW = m.Env.PyDict_SetItem(m, pU, pV, ag)
	a = m.M
	if !(gs <= pW) {
		n = ag
		o = 38
		p = gs
		q = 0
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gu {
		goto aa
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gv
	if gv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	dw = 0
	dx = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[154])))
	gw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[203])))
	pY = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[200])))
	B = Fn8155(m, dw, pX, gw, gw, pY, dw)
	a = m.M
	if B == 0 {
		s = b
		t = 43
		goto e
	}
	gx = 44
	bW = m.G1
	dy = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[204])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[151])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[205])))
	ah = Fn8154(m, bW+836896, dy, pZ, dy, p0, p1, p2)
	a = m.M
	if ah == dy {
		d2 = gx
		d3 = dw
		goto n
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p5 = m.G9
	p6 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[206])))
	if p4 != p5 {
		goto cb
	}
	p7 = m.Env.PyDict_SetItem(m, B, gy, ah)
	a = m.M
	gz = p7
cc:
	gA = 0
	if gz < gA {
		n = B
		o = gx
		p = gA
		q = ah
		goto c
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	cC = 0
	gD = 47
	bX = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[207])))
	qa = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[200])))
	qb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[151])))
	qc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[208])))
	aa = Fn8154(m, bX+836912, cC, p9, cC, qa, qb, qc)
	a = m.M
	if aa == cC {
		d2 = gD
		d3 = cC
		goto n
	}
	qd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	qe = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = dz
	gE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gE {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = gE + 1
cd:
	qf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qg = m.G9
	qh = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[210])))
	if qf != qg {
		goto ce
	}
	qi = m.Env.PyDict_SetItem(m, B, gF, aa)
	a = m.M
	gG = qi
cf:
	gH = 0
	if gG < gH {
		n = B
		o = gD
		p = gH
		q = aa
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gI {
		goto ac
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gJ
	if gJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cD = 0
	gK = 63
	bY = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[211])))
	ql = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[200])))
	qm = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[151])))
	qn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[212])))
	ai = Fn8154(m, bY+836928, cD, qk, cD, ql, qm, qn)
	a = m.M
	if ai == cD {
		d2 = gK
		d3 = cD
		goto n
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qq = m.G9
	qr = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[213])))
	if qp != qq {
		goto cg
	}
	qs = m.Env.PyDict_SetItem(m, B, gL, ai)
	a = m.M
	gM = qs
ch:
	gN = 0
	if gM < gN {
		n = B
		o = gK
		p = gN
		q = ai
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gO {
		goto ad
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gP
	if gP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ad:
	gQ = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[154])))
	qv = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[203])))
	gR = 43
	qw = m.G8
	aM = Fn8156(m, qw, qv, qu, B)
	a = m.M
	if aM != 0 {
		goto ci
	}
	gS = 0
	n = B
	o = gR
	p = gS
	q = gS
	goto c
cb:
	p8 = m.Env.PyObject_SetItem(m, B, gy, ah)
	a = m.M
	gz = p8
	goto cc
ce:
	qj = m.Env.PyObject_SetItem(m, B, gF, aa)
	a = m.M
	gG = qj
	goto cf
cg:
	qt = m.Env.PyObject_SetItem(m, B, gL, ai)
	a = m.M
	gM = qt
	goto ch
ci:
	qx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gT = 0
	gU = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[151])))
	qz = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[203])))
	qA = m.Env.PyDict_SetItem(m, qy, qz, aM)
	a = m.M
	if qA < gT {
		n = B
		o = gR
		p = gT
		q = aM
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gV {
		goto ae
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gW
	if gW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	gX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gX {
		goto af
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gY
	if gY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[171])))
	aj = Fn8152(m, qC)
	a = m.M
	if aj == 0 {
		s = b
		t = 67
		goto e
	}
	qD = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[214])))
	qE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if g0 == 0 {
		goto cj
	}
	qF = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, aj, gZ)
	a = m.M
	aN = qF
ck:
	if aN != 0 {
		goto cl
	}
	g1 = 0
	n = aj
	o = 67
	p = g1
	q = g1
	goto c
cj:
	qG = m.Env.PyObject_GetAttr(m, aj, gZ)
	a = m.M
	aN = qG
	goto ck
cl:
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g2 {
		goto ag
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g3
	if g3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		bP = 67
		bQ = 0
		bR = aN
		goto m
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = g6 + 1
cm:
	cE = 67
	u = Fn8157(m, D)
	a = m.M
	if u == 0 {
		n = D
		o = cE
		p = 0
		q = D
		goto c
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	C = Fn8158(m, u)
	a = m.M
	if C == 0 {
		ma = D
		mb = cE
		mc = 0
		md = u
		goto M
	}
	dA = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[215])))
	qH = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[200])))
	l = Fn8155(m, C, u, ha, ha, qH, dA)
	a = m.M
	if l == dA {
		me = D
		mf = cE
		mg = dA
		mh = u
		mi = C
		goto L
	}
	if u == D {
		goto cn
	}
	hb = 0
	qI = m.G1
	qJ = m.Env.PyDict_SetItemString(m, l, qI+88550, D)
	a = m.M
	if qJ < hb {
		G = D
		J = cE
		K = hb
		L = u
		N = l
		O = C
		goto h
	}
cn:
	hc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hc {
		goto aj
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hd
	if hd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	he = 0
	H = m.Env.PyList_New(m, he)
	a = m.M
	if H == 0 {
		w = 67
		x = he
		y = u
		z = l
		A = C
		goto f
	}
	cF = 0
	hf = 68
	bZ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[216])))
	qL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[200])))
	qM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[151])))
	qN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[217])))
	ab = Fn8154(m, bZ+836944, cF, qK, cF, qL, qM, qN)
	a = m.M
	if ab == cF {
		G = H
		J = hf
		K = cF
		L = u
		N = l
		O = C
		goto h
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	qP = m.Env.PyList_Append(m, H, ab)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qR = m.G9
	qS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[206])))
	if qQ != qR {
		goto co
	}
	qT = m.Env.PyDict_SetItem(m, l, hg, ab)
	a = m.M
	hh = qT
cp:
	if 0 <= hh {
		goto cq
	}
	G = H
	J = hf
	K = ab
	L = u
	N = l
	O = C
	goto h
co:
	qU = m.Env.PyObject_SetItem(m, l, hg, ab)
	a = m.M
	hh = qU
	goto cp
cq:
	hi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hi {
		goto ak
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hj
	if hj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	cG = 0
	hk = 73
	b0 = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[218])))
	qW = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[200])))
	qX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[151])))
	qY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[219])))
	ak = Fn8154(m, b0+836960, cG, qV, cG, qW, qX, qY)
	a = m.M
	if ak == cG {
		G = H
		J = hk
		K = cG
		L = u
		N = l
		O = C
		goto h
	}
	qZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q1 = m.G9
	q2 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[220])))
	if q0 != q1 {
		goto cr
	}
	q3 = m.Env.PyDict_SetItem(m, l, hl, ak)
	a = m.M
	hm = q3
cs:
	if 0 <= hm {
		goto ct
	}
	G = H
	J = hk
	K = ak
	L = u
	N = l
	O = C
	goto h
cr:
	q4 = m.Env.PyObject_SetItem(m, l, hl, ak)
	a = m.M
	hm = q4
	goto cs
ct:
	hn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hn {
		goto al
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ho
	if ho != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	cH = 0
	hp = 77
	b1 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[221])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[200])))
	q7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[151])))
	q8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[222])))
	al = Fn8154(m, b1+836976, cH, q5, cH, q6, q7, q8)
	a = m.M
	if al == cH {
		G = H
		J = hp
		K = cH
		L = u
		N = l
		O = C
		goto h
	}
	q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rb = m.G9
	rc = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[223])))
	if ra != rb {
		goto cu
	}
	rd = m.Env.PyDict_SetItem(m, l, hq, al)
	a = m.M
	hr = rd
cv:
	if 0 <= hr {
		goto cw
	}
	G = H
	J = hp
	K = al
	L = u
	N = l
	O = C
	goto h
cu:
	re = m.Env.PyObject_SetItem(m, l, hq, al)
	a = m.M
	hr = re
	goto cv
cw:
	hs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hs {
		goto am
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ht
	if ht != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	cI = 0
	hu = 80
	b2 = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[224])))
	rg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[200])))
	rh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[151])))
	ri = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[225])))
	am = Fn8154(m, b2+836992, cI, rf, cI, rg, rh, ri)
	a = m.M
	if am == cI {
		G = H
		J = hu
		K = cI
		L = u
		N = l
		O = C
		goto h
	}
	rj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rl = m.G9
	rm = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[226])))
	if rk != rl {
		goto cx
	}
	rn = m.Env.PyDict_SetItem(m, l, hv, am)
	a = m.M
	hw = rn
cy:
	if 0 <= hw {
		goto cz
	}
	G = H
	J = hu
	K = am
	L = u
	N = l
	O = C
	goto h
cx:
	ro = m.Env.PyObject_SetItem(m, l, hv, am)
	a = m.M
	hw = ro
	goto cy
cz:
	hx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hx {
		goto an
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hy
	if hy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[215])))
	an = Fn8156(m, C, rq, u, l)
	a = m.M
	if an == 0 {
		G = H
		J = 67
		K = 0
		L = u
		N = l
		O = C
		goto h
	}
	rr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	Fn8159(m, H, an)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hz {
		goto ao
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hA
	if hA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	hB = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[151])))
	rt = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[215])))
	ru = m.Env.PyDict_SetItem(m, rs, rt, an)
	a = m.M
	if !(0 <= ru) {
		w = 67
		x = an
		y = u
		z = l
		A = C
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto ap
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hE {
		goto aq
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hF
	if hF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	hG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hG {
		goto ar
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hH
	if hH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	hI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hI {
		goto as
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hJ
	if hJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	V = 1
	dB = 0
	b3 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[227])))
	rw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[200])))
	rx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[151])))
	ry = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[228])))
	aO = Fn8154(m, b3+837008, dB, rv, dB, rw, rx, ry)
	a = m.M
	if aO == 0 {
		c = b
		h = V
		i = 90
		goto a
	}
	rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hK = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[151])))
	rB = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[227])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, aO)
	a = m.M
	if !(0 <= rC) {
		R = 90
		S = aO
		T = dB
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hL {
		goto at
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hM
	if hM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
at:
	dC = 0
	dD = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[154])))
	hN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[229])))
	rE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[200])))
	W = Fn8155(m, dC, rD, hN, hN, rE, dC)
	a = m.M
	if W == 0 {
		c = b
		h = V
		i = 100
		goto a
	}
	hO = 101
	b4 = m.G1
	dE = 0
	rF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[230])))
	rG = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[200])))
	rH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[151])))
	rI = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[231])))
	ao = Fn8154(m, b4+837024, dE, rF, dE, rG, rH, rI)
	a = m.M
	if ao == dE {
		R = hO
		S = W
		T = dC
		goto g
	}
	rJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rL = m.G9
	rM = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[206])))
	if rK != rL {
		goto cA
	}
	rN = m.Env.PyDict_SetItem(m, W, hP, ao)
	a = m.M
	hQ = rN
cB:
	hR = 0
	if hR <= hQ {
		goto cC
	}
	w = hO
	x = 0
	y = W
	z = hR
	A = ao
	goto f
cA:
	rO = m.Env.PyObject_SetItem(m, W, hP, ao)
	a = m.M
	hQ = rO
	goto cB
cC:
	hS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hS {
		goto au
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hT
	if hT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	hU = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[154])))
	rQ = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[229])))
	hV = 100
	rR = m.G8
	aP = Fn8156(m, rR, rQ, rP, W)
	a = m.M
	if aP == 0 {
		mk = hV
		ml = W
		goto J
	}
	rS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hW = 0
	hX = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[151])))
	rU = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[229])))
	rV = m.Env.PyDict_SetItem(m, rT, rU, aP)
	a = m.M
	if !(hW <= rV) {
		w = hV
		x = 0
		y = W
		z = hW
		A = aP
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hY {
		goto av
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hZ
	if hZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
av:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h0 {
		goto aw
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h1
	if h1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	dF = 0
	dG = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[154])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[232])))
	rX = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[200])))
	j = Fn8155(m, dF, rW, h2, h2, rX, dF)
	a = m.M
	if j == 0 {
		c = b
		h = V
		i = 106
		goto a
	}
	h3 = 107
	b5 = m.G1
	dH = 0
	rY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[233])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[200])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[151])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[234])))
	ap = Fn8154(m, b5+837040, dH, rY, dH, rZ, r0, r1)
	a = m.M
	if ap == dH {
		R = h3
		S = j
		T = dF
		goto g
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r4 = m.G9
	r5 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[206])))
	if r3 != r4 {
		goto cD
	}
	r6 = m.Env.PyDict_SetItem(m, j, h4, ap)
	a = m.M
	h5 = r6
cE:
	h6 = 0
	if h6 <= h5 {
		goto cF
	}
	w = h3
	x = 0
	y = j
	z = h6
	A = ap
	goto f
cD:
	r7 = m.Env.PyObject_SetItem(m, j, h4, ap)
	a = m.M
	h5 = r7
	goto cE
cF:
	h7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	h9 = 114
	cJ = 0
	b6 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[235])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[200])))
	sa = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[151])))
	sb = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[236])))
	aq = Fn8154(m, b6+837056, cJ, r8, cJ, r9, sa, sb)
	a = m.M
	if aq == cJ {
		R = h9
		S = j
		T = cJ
		goto g
	}
	sc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	se = m.G9
	sf = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[237])))
	if sd != se {
		goto cG
	}
	sg = m.Env.PyDict_SetItem(m, j, ia, aq)
	a = m.M
	ib = sg
cH:
	ic = 0
	if ic <= ib {
		goto cI
	}
	w = h9
	x = 0
	y = j
	z = ic
	A = aq
	goto f
cG:
	sh = m.Env.PyObject_SetItem(m, j, ia, aq)
	a = m.M
	ib = sh
	goto cH
cI:
	id = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < id {
		goto ay
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ie
	if ie != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	ig = 141
	dI = 0
	b7 = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[238])))
	sj = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[200])))
	sk = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[151])))
	sl = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[239])))
	ar = Fn8154(m, b7+837072, 8, si, dI, sj, sk, sl)
	a = m.M
	if ar == dI {
		R = ig
		S = j
		T = dI
		goto g
	}
	sm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	so = m.G9
	sp = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[240])))
	if sn != so {
		goto cJ
	}
	sq = m.Env.PyDict_SetItem(m, j, ih, ar)
	a = m.M
	ii = sq
cK:
	ij = 0
	if ij <= ii {
		goto cL
	}
	w = ig
	x = 0
	y = j
	z = ij
	A = ar
	goto f
cJ:
	sr = m.Env.PyObject_SetItem(m, j, ih, ar)
	a = m.M
	ii = sr
	goto cK
cL:
	ik = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ik {
		goto az
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = il
	if il != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	im = 196
	dJ = 0
	b8 = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[241])))
	st = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[200])))
	su = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[151])))
	sv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	as = Fn8154(m, b8+837088, 8, ss, dJ, st, su, sv)
	a = m.M
	if as == dJ {
		R = im
		S = j
		T = dJ
		goto g
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sy = m.G9
	sz = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[243])))
	if sx != sy {
		goto cM
	}
	sA = m.Env.PyDict_SetItem(m, j, in, as)
	a = m.M
	io = sA
cN:
	ip = 0
	if ip <= io {
		goto cO
	}
	w = im
	x = 0
	y = j
	z = ip
	A = as
	goto f
cM:
	sB = m.Env.PyObject_SetItem(m, j, in, as)
	a = m.M
	io = sB
	goto cN
cO:
	iq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iq {
		goto aA
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ir
	if ir != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	is = 231
	dK = 0
	b9 = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[244])))
	sD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[200])))
	sE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[151])))
	sF = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[245])))
	at = Fn8154(m, b9+837104, 8, sC, dK, sD, sE, sF)
	a = m.M
	if at == dK {
		R = is
		S = j
		T = dK
		goto g
	}
	sG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sI = m.G9
	sJ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[246])))
	if sH != sI {
		goto cP
	}
	sK = m.Env.PyDict_SetItem(m, j, it, at)
	a = m.M
	iu = sK
cQ:
	iv = 0
	if iv <= iu {
		goto cR
	}
	w = is
	x = 0
	y = j
	z = iv
	A = at
	goto f
cP:
	sL = m.Env.PyObject_SetItem(m, j, it, at)
	a = m.M
	iu = sL
	goto cQ
cR:
	iw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iw {
		goto aB
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ix
	if ix != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	iy = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[154])))
	sN = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[232])))
	iz = 106
	sO = m.G8
	aQ = Fn8156(m, sO, sN, sM, j)
	a = m.M
	if aQ == 0 {
		mk = iz
		ml = j
		goto J
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iA = 0
	iB = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[151])))
	sR = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[232])))
	sS = m.Env.PyDict_SetItem(m, sQ, sR, aQ)
	a = m.M
	if !(iA <= sS) {
		w = iz
		x = 0
		y = j
		z = iA
		A = aQ
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iC {
		goto aC
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iD
	if iD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aC:
	iE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iE {
		goto aD
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iF
	if iF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[172])))
	au = Fn8152(m, sU)
	a = m.M
	if au == 0 {
		c = b
		h = V
		i = 245
		goto a
	}
	sV = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[247])))
	sW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if iH == 0 {
		goto cS
	}
	sX = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, au, iG)
	a = m.M
	bB = sX
cT:
	if bB != 0 {
		goto cU
	}
	iI = 0
	d = 245
	e = iI
	f = au
	g = iI
	goto b
cS:
	sY = m.Env.PyObject_GetAttr(m, au, iG)
	a = m.M
	bB = sY
	goto cT
cU:
	iJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iJ {
		goto aE
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iK
	if iK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iL
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s0
	bC = Fn8153(m, bB, b+52, -2147483647, iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		goto aF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iN
	if iN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aF:
	if bC == 0 {
		c = b
		h = V
		i = 245
		goto a
	}
	iO = 0
	iP = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[151])))
	s2 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[249])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bC)
	a = m.M
	if !(iO <= s3) {
		R = 245
		S = bC
		T = iO
		goto g
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iQ {
		goto aG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iR
	if iR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aG:
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[172])))
	av = Fn8152(m, s5)
	a = m.M
	if av == 0 {
		c = b
		h = V
		i = 246
		goto a
	}
	s6 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[247])))
	s7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if iT == 0 {
		goto cV
	}
	s8 = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, av, iS)
	a = m.M
	aR = s8
cW:
	if aR != 0 {
		goto cX
	}
	bP = 246
	bQ = 0
	bR = av
	goto m
cV:
	s9 = m.Env.PyObject_GetAttr(m, av, iS)
	a = m.M
	aR = s9
	goto cW
cX:
	iU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iU {
		goto aH
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iV
	if iV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ta
	tb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tb
	aS = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[251])))
	if aS == dL {
		i1 = aR
		goto cY
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = iW + 1
cZ:
	bD = m.Env.PyObject_Vectorcall(m, aR, b+52, int32(-2147483647), aS)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iX {
		goto aI
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iY
	if iY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aI:
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iZ {
		goto aJ
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = i0
	if i0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aJ:
	if bD != 0 {
		goto c0
	}
	i1 = 0
cY:
	bL = 246
	bM = 0
	bN = i1
	bO = dL
	goto j
c0:
	i2 = 0
	i3 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[151])))
	td = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[252])))
	te = m.Env.PyDict_SetItem(m, tc, td, bD)
	a = m.M
	if !(i2 <= te) {
		R = 246
		S = bD
		T = i2
		goto g
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i4 {
		goto aK
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i5
	if i5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aK:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[174])))
	aw = Fn8152(m, tg)
	a = m.M
	if aw == 0 {
		c = b
		h = V
		i = 247
		goto a
	}
	th = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[253])))
	ti = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if i7 == 0 {
		goto c1
	}
	tj = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, aw, i6)
	a = m.M
	bE = tj
c2:
	if bE != 0 {
		goto c3
	}
	bP = 247
	bQ = 0
	bR = aw
	goto m
c1:
	tk = m.Env.PyObject_GetAttr(m, aw, i6)
	a = m.M
	bE = tk
	goto c2
c3:
	i8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i8 {
		goto aL
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i9
	if i9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tm
	bF = Fn8153(m, bE, b+52, -2147483647, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jb {
		goto aM
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jc
	if jc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	if bF == 0 {
		c = b
		h = V
		i = 247
		goto a
	}
	jd = 0
	je = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[151])))
	to = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[254])))
	tp = m.Env.PyDict_SetItem(m, tn, to, bF)
	a = m.M
	if !(jd <= tp) {
		R = 247
		S = bF
		T = jd
		goto g
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aN:
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		c = b
		h = V
		i = 248
		goto a
	}
	jh = 0
	ji = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[151])))
	tr = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[255])))
	ts = m.Env.PyDict_SetItem(m, tq, tr, bG)
	a = m.M
	if !(jh <= ts) {
		R = 248
		S = bG
		T = jh
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jj {
		goto aO
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jk
	if jk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aO:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		c = b
		h = V
		i = 249
		goto a
	}
	jl = 0
	jm = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[151])))
	tu = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[256])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, bH)
	a = m.M
	if !(jl <= tv) {
		R = 249
		S = bH
		T = jl
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jn {
		goto aP
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jo
	if jo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aP:
	dN = 0
	ca = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[257])))
	tx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[200])))
	ty = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[151])))
	tz = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[258])))
	aT = Fn8154(m, ca+837120, dN, tw, dN, tx, ty, tz)
	a = m.M
	if aT == 0 {
		c = b
		h = V
		i = 252
		goto a
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	jp = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[151])))
	tC = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[257])))
	tD = m.Env.PyDict_SetItem(m, tB, tC, aT)
	a = m.M
	if !(0 <= tD) {
		R = 252
		S = aT
		T = dN
		goto g
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	bI = 0
	cb = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[259])))
	tF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[200])))
	tG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[151])))
	tH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[260])))
	aU = Fn8154(m, cb+837136, bI, tE, bI, tF, tG, tH)
	a = m.M
	if aU == 0 {
		c = b
		h = V
		i = 256
		goto a
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	js = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[151])))
	tK = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[259])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, aU)
	a = m.M
	if !(0 <= tL) {
		jt = 0
		w = 256
		x = jt
		y = aU
		z = jt
		A = bI
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	tM = m.G20
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tN
	Q = 1
	E = m.Env.PyTuple_FromArray(m, b+48, Q)
	a = m.M
	if E == 0 {
		c = b
		h = Q
		i = 260
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jw {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jw + 1
c4:
	cK = 260
	F = Fn8157(m, E)
	a = m.M
	if F == 0 {
		w = cK
		x = E
		y = E
		z = 0
		A = bI
		goto f
	}
	jx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jx {
		goto aS
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jy
	if jy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	U = Fn8158(m, F)
	a = m.M
	if U == 0 {
		w = cK
		x = 0
		y = E
		z = F
		A = bI
		goto f
	}
	dO = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[261])))
	tO = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[200])))
	tP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[262])))
	I = Fn8155(m, U, F, jz, jz, tO, tP)
	a = m.M
	if I == 0 {
		w = cK
		x = U
		y = E
		z = F
		A = bI
		goto f
	}
	if F == E {
		goto c5
	}
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, I, tQ+88550, E)
	a = m.M
	if !(0 <= tR) {
		w = cK
		x = U
		y = E
		z = F
		A = I
		goto f
	}
c5:
	jA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jA {
		goto aT
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jB
	if jB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	ac = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ac == 0 {
		d = 260
		e = U
		f = F
		g = I
		goto b
	}
	cc = m.G1
	jC = 0
	tS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[263])))
	tT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[200])))
	tU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[151])))
	tV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[264])))
	ad = Fn8154(m, cc+837152, jC, tS, jC, tT, tU, tV)
	a = m.M
	if ad == 0 {
		w = 263
		x = U
		y = ac
		z = F
		A = I
		goto f
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	tX = m.Env.PyList_Append(m, ac, ad)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	tZ = m.G9
	t0 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[206])))
	if tY != tZ {
		goto c6
	}
	t1 = m.Env.PyDict_SetItem(m, I, jD, ad)
	a = m.M
	jE = t1
c7:
	if 0 <= jE {
		goto c8
	}
	G = ad
	J = 263
	K = U
	L = ac
	N = F
	O = I
	goto h
c6:
	t2 = m.Env.PyObject_SetItem(m, I, jD, ad)
	a = m.M
	jE = t2
	goto c7
c8:
	jF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jF {
		goto aU
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jG
	if jG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[261])))
	ax = Fn8156(m, U, t4, F, I)
	a = m.M
	if ax == 0 {
		w = 260
		x = U
		y = ac
		z = F
		A = I
		goto f
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	Fn8159(m, ac, ax)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jH {
		goto aV
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jI
	if jI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	jJ = 0
	jK = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[151])))
	t7 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[261])))
	t8 = m.Env.PyDict_SetItem(m, t6, t7, ax)
	a = m.M
	if !(jJ <= t8) {
		G = ax
		J = 260
		K = U
		L = jJ
		N = F
		O = I
		goto h
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jL {
		goto aW
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jM
	if jM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	jN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jN {
		goto aX
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jO
	if jO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jP {
		goto aY
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jQ
	if jQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aY:
	jR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jR {
		goto aZ
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jS
	if jS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aZ:
	jT = 0
	cd = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[265])))
	ua = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[200])))
	ub = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[151])))
	uc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[266])))
	aV = Fn8154(m, cd+837168, 8, t9, jT, ua, ub, uc)
	a = m.M
	if aV == 0 {
		c = b
		h = Q
		i = 268
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	jU = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[151])))
	uf = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[265])))
	ug = m.Env.PyDict_SetItem(m, ue, uf, aV)
	a = m.M
	if !(0 <= ug) {
		d = 268
		e = jT
		f = aV
		g = 0
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jV {
		goto a0
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jW
	if jW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a0:
	ce = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[267])))
	ui = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[200])))
	uj = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[151])))
	uk = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[268])))
	ay = Fn8154(m, ce+837184, 8, uh, 0, ui, uj, uk)
	a = m.M
	if ay == 0 {
		c = b
		h = Q
		i = 278
		goto a
	}
	ul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	um = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dP
	jX = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jX {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jX + 1
c9:
	jY = 0
	jZ = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[151])))
	uo = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[267])))
	up = m.Env.PyDict_SetItem(m, un, uo, ay)
	a = m.M
	if !(jY <= up) {
		d = 278
		e = jY
		f = ay
		g = 0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j0 {
		goto a1
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j1
	if j1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a1:
	dQ = 0
	cf = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[270])))
	ur = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[200])))
	us = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[151])))
	ut = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[271])))
	aW = Fn8154(m, cf+837200, dQ, uq, dQ, ur, us, ut)
	a = m.M
	if aW == 0 {
		c = b
		h = Q
		i = 287
		goto a
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	j2 = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[151])))
	uw = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[270])))
	ux = m.Env.PyDict_SetItem(m, uv, uw, aW)
	a = m.M
	if !(0 <= ux) {
		d = 287
		e = dQ
		f = aW
		g = 0
		goto b
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < j3 {
		goto a2
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = j4
	if j4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	dR = 0
	cg = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[272])))
	uz = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[200])))
	uA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[151])))
	uB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[273])))
	aX = Fn8154(m, cg+837216, dR, uy, dR, uz, uA, uB)
	a = m.M
	if aX == 0 {
		c = b
		h = Q
		i = 297
		goto a
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	j5 = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[151])))
	uE = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[272])))
	uF = m.Env.PyDict_SetItem(m, uD, uE, aX)
	a = m.M
	if !(0 <= uF) {
		d = 297
		e = dR
		f = aX
		g = 0
		goto b
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < j6 {
		goto a3
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = j7
	if j7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a3:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = b
		h = Q
		i = 342
		goto a
	}
	j8 = 0
	aY = 342
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[274])))
	uI = m.G33
	uJ = m.Env.PyDict_SetItem(m, v, uH, uI)
	a = m.M
	if !(j8 <= uJ) {
		d = aY
		e = j8
		f = v
		g = 0
		goto b
	}
	j9 = 0
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[275])))
	uM = m.G27
	uN = m.Env.PyDict_SetItem(m, v, uL, uM)
	a = m.M
	if !(j9 <= uN) {
		d = aY
		e = j9
		f = v
		g = 0
		goto b
	}
	ka = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[276])))
	uQ = m.G25
	uR = m.Env.PyDict_SetItem(m, v, uP, uQ)
	a = m.M
	if !(ka <= uR) {
		d = aY
		e = ka
		f = v
		g = 0
		goto b
	}
	dS = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[277])))
	uU = m.G58
	uV = m.Env.PyDict_SetItem(m, v, uT, uU)
	a = m.M
	if !(dS <= uV) {
		d = aY
		e = dS
		f = v
		g = 0
		goto b
	}
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[278])))
	bJ = Fn8152(m, uX)
	a = m.M
	if bJ == 0 {
		d = aY
		e = dS
		f = v
		g = 0
		goto b
	}
	kb = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[279])))
	u0 = m.Env.PyDict_SetItem(m, v, uZ, bJ)
	a = m.M
	if !(kb <= u0) {
		d = aY
		e = bJ
		f = v
		g = kb
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kc {
		goto a4
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kd
	if kd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
a4:
	ke = 0
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[192])))
	az = Fn8152(m, u2)
	a = m.M
	if az == 0 {
		d = 343
		e = 0
		f = v
		g = ke
		goto b
	}
	u3 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[280])))
	u4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if kg == 0 {
		goto da
	}
	u5 = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, az, kf)
	a = m.M
	aZ = u5
db:
	if aZ != 0 {
		goto dc
	}
	d = 343
	e = az
	f = v
	g = ke
	goto b
da:
	u6 = m.Env.PyObject_GetAttr(m, az, kf)
	a = m.M
	aZ = u6
	goto db
dc:
	kh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kh {
		goto a5
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ki
	if ki != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	kj = 0
	u7 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[281])))
	u9 = m.Env.PyDict_SetItem(m, v, u8, aZ)
	a = m.M
	if !(kj <= u9) {
		d = aY
		e = kj
		f = v
		g = aZ
		goto b
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kk {
		goto a6
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kl
	if kl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a6:
	cL = 0
	km = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[151])))
	vb = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[282])))
	vc = m.Env.PyDict_SetItem(m, va, vb, v)
	a = m.M
	if !(cL <= vc) {
		d = 341
		e = cL
		f = v
		g = 0
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kn {
		goto a7
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ko
	if ko != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = b
		h = Q
		i = 346
		goto a
	}
	X = 346
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[186])))
	aA = Fn8152(m, ve)
	a = m.M
	if aA == 0 {
		d = X
		e = cL
		f = r
		g = 0
		goto b
	}
	vf = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[283])))
	vg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(vg)+72))
	if kq == 0 {
		goto dd
	}
	vh = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, aA, kp)
	a = m.M
	a0 = vh
de:
	if a0 == 0 {
		d = X
		e = cL
		f = r
		g = aA
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kr {
		goto a8
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ks
	if ks != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a8:
	kt = 0
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[284])))
	vl = m.Env.PyDict_SetItem(m, r, vk, a0)
	a = m.M
	if kt <= vl {
		goto df
	}
	d = X
	e = a0
	f = r
	g = kt
	goto b
dd:
	vi = m.Env.PyObject_GetAttr(m, aA, kp)
	a = m.M
	a0 = vi
	goto de
df:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto a9
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a9:
	kw = 0
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[186])))
	aB = Fn8152(m, vn)
	a = m.M
	if aB == 0 {
		d = X
		e = 0
		f = r
		g = kw
		goto b
	}
	vo = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[285])))
	vp = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if ky == 0 {
		goto dg
	}
	vq = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, aB, kx)
	a = m.M
	a1 = vq
dh:
	if a1 == 0 {
		d = X
		e = aB
		f = r
		g = kw
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kz {
		goto ba
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kA
	if kA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	kB = 0
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[286])))
	vu = m.Env.PyDict_SetItem(m, r, vt, a1)
	a = m.M
	if kB <= vu {
		goto di
	}
	d = X
	e = kB
	f = r
	g = a1
	goto b
dg:
	vr = m.Env.PyObject_GetAttr(m, aB, kx)
	a = m.M
	a1 = vr
	goto dh
di:
	kC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kC {
		goto bb
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kD
	if kD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bb:
	kE = 0
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[186])))
	aC = Fn8152(m, vw)
	a = m.M
	if aC == 0 {
		d = X
		e = kE
		f = r
		g = 0
		goto b
	}
	vx = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[287])))
	vy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(vy)+72))
	if kG == 0 {
		goto dj
	}
	vz = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, aC, kF)
	a = m.M
	a2 = vz
dk:
	if a2 == 0 {
		d = X
		e = kE
		f = r
		g = aC
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kH {
		goto bc
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kI
	if kI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bc:
	kJ = 0
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[288])))
	vD = m.Env.PyDict_SetItem(m, r, vC, a2)
	a = m.M
	if kJ <= vD {
		goto dl
	}
	d = X
	e = a2
	f = r
	g = kJ
	goto b
dj:
	vA = m.Env.PyObject_GetAttr(m, aC, kF)
	a = m.M
	a2 = vA
	goto dk
dl:
	kK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kK {
		goto bd
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kL
	if kL != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bd:
	dT = 0
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[186])))
	aD = Fn8152(m, vF)
	a = m.M
	if aD == dT {
		mj = dT
		goto K
	}
	vG = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[289])))
	vH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(vH)+72))
	if kN == 0 {
		goto dm
	}
	vI = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, aD, kM)
	a = m.M
	a3 = vI
dn:
	if a3 != 0 {
		goto do
	}
	d = 347
	e = aD
	f = r
	g = dT
	goto b
dm:
	vJ = m.Env.PyObject_GetAttr(m, aD, kM)
	a = m.M
	a3 = vJ
	goto dn
do:
	kO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kO {
		goto be
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kP
	if kP != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
be:
	kQ = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[290])))
	vM = m.Env.PyDict_SetItem(m, r, vL, a3)
	a = m.M
	if !(kQ <= vM) {
		d = X
		e = kQ
		f = r
		g = a3
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto bf
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bf:
	kT = 0
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[186])))
	aE = Fn8152(m, vO)
	a = m.M
	if aE == 0 {
		d = 347
		e = kT
		f = r
		g = 0
		goto b
	}
	vP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[291])))
	vQ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if kV == 0 {
		goto dp
	}
	vR = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, aE, kU)
	a = m.M
	a4 = vR
dq:
	if a4 != 0 {
		goto dr
	}
	d = 347
	e = kT
	f = r
	g = aE
	goto b
dp:
	vS = m.Env.PyObject_GetAttr(m, aE, kU)
	a = m.M
	a4 = vS
	goto dq
dr:
	kW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kW {
		goto bg
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kX
	if kX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bg:
	kY = 0
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[292])))
	vV = m.Env.PyDict_SetItem(m, r, vU, a4)
	a = m.M
	if !(kY <= vV) {
		d = X
		e = a4
		f = r
		g = kY
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kZ {
		goto bh
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = k0
	if k0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bh:
	dU = 0
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[186])))
	aF = Fn8152(m, vX)
	a = m.M
	if aF == dU {
		mj = dU
		goto K
	}
	vY = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[293])))
	vZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if k2 == 0 {
		goto ds
	}
	v0 = m.T0[k2].(func(*base.Module, int32, int32) int32)(m, aF, k1)
	a = m.M
	a5 = v0
dt:
	if a5 != 0 {
		goto du
	}
	d = 347
	e = aF
	f = r
	g = dU
	goto b
ds:
	v1 = m.Env.PyObject_GetAttr(m, aF, k1)
	a = m.M
	a5 = v1
	goto dt
du:
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k3 {
		goto bi
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k4
	if k4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bi:
	k5 = 0
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[294])))
	v4 = m.Env.PyDict_SetItem(m, r, v3, a5)
	a = m.M
	if !(k5 <= v4) {
		d = X
		e = k5
		f = r
		g = a5
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < k6 {
		goto bj
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = k7
	if k7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bj:
	k8 = 0
	k9 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[151])))
	v6 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[295])))
	v7 = m.Env.PyDict_SetItem(m, v5, v6, r)
	a = m.M
	if !(k8 <= v7) {
		d = 345
		e = k8
		f = r
		g = 0
		goto b
	}
	la = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < la {
		goto bk
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lb
	if lb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bk:
	dV = 0
	dW = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[154])))
	lc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[296])))
	v9 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[200])))
	k = Fn8155(m, dV, v8, lc, lc, v9, dV)
	a = m.M
	if k == 0 {
		c = b
		h = Q
		i = 351
		goto a
	}
	ld = 352
	ch = m.G1
	le = 0
	wa = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[297])))
	wb = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[200])))
	wc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[151])))
	wd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[298])))
	aG = Fn8154(m, ch+837232, le, wa, le, wb, wc, wd)
	a = m.M
	if aG == 0 {
		d = ld
		e = dV
		f = k
		g = 0
		goto b
	}
	we = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	wf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wg = m.G9
	wh = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[206])))
	if wf != wg {
		goto dv
	}
	wi = m.Env.PyDict_SetItem(m, k, lf, aG)
	a = m.M
	lg = wi
dw:
	lh = 0
	if lg < lh {
		d = ld
		e = lh
		f = k
		g = aG
		goto b
	}
	li = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < li {
		goto bl
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lj
	if lj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bl:
	dX = 0
	lk = 357
	ci = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[299])))
	wl = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[200])))
	wm = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[151])))
	wn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[300])))
	aH = Fn8154(m, ci+837248, dX, wk, dX, wl, wm, wn)
	a = m.M
	if aH != 0 {
		goto dx
	}
	d = lk
	e = dX
	f = k
	g = 0
	goto b
dv:
	wj = m.Env.PyObject_SetItem(m, k, lf, aG)
	a = m.M
	lg = wj
	goto dw
dx:
	wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	wp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wq = m.G9
	wr = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[301])))
	if wp != wq {
		goto dy
	}
	ws = m.Env.PyDict_SetItem(m, k, ll, aH)
	a = m.M
	lm = ws
dz:
	ln = 0
	if lm < ln {
		d = lk
		e = ln
		f = k
		g = aH
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lo {
		goto bm
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lp
	if lp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bm:
	dY = 0
	lq = 371
	cj = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[302])))
	wv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[200])))
	ww = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[151])))
	wx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[303])))
	aI = Fn8154(m, cj+837264, dY, wu, dY, wv, ww, wx)
	a = m.M
	if aI != 0 {
		goto dA
	}
	d = lq
	e = dY
	f = k
	g = 0
	goto b
dy:
	wt = m.Env.PyObject_SetItem(m, k, ll, aH)
	a = m.M
	lm = wt
	goto dz
dA:
	wy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wA = m.G9
	wB = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[304])))
	if wz != wA {
		goto dB
	}
	wC = m.Env.PyDict_SetItem(m, k, lr, aI)
	a = m.M
	ls = wC
dC:
	lt = 0
	if ls < lt {
		d = lq
		e = lt
		f = k
		g = aI
		goto b
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lu {
		goto bn
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lv
	if lv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bn:
	dZ = 0
	lw = 385
	ck = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[305])))
	wF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[200])))
	wG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[151])))
	wH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[306])))
	aJ = Fn8154(m, ck+837280, dZ, wE, dZ, wF, wG, wH)
	a = m.M
	if aJ != 0 {
		goto dD
	}
	d = lw
	e = dZ
	f = k
	g = 0
	goto b
dB:
	wD = m.Env.PyObject_SetItem(m, k, lr, aI)
	a = m.M
	ls = wD
	goto dC
dD:
	wI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wK = m.G9
	wL = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[307])))
	if wJ != wK {
		goto dE
	}
	wM = m.Env.PyDict_SetItem(m, k, lx, aJ)
	a = m.M
	ly = wM
dF:
	lz = 0
	if ly < lz {
		d = lw
		e = lz
		f = k
		g = aJ
		goto b
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lA {
		goto bo
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lB
	if lB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bo:
	d0 = 0
	lC = 417
	cl = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[308])))
	wP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[200])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[151])))
	wR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[309])))
	aK = Fn8154(m, cl+837296, d0, wO, d0, wP, wQ, wR)
	a = m.M
	if aK != 0 {
		goto dG
	}
	d = lC
	e = d0
	f = k
	g = 0
	goto b
dE:
	wN = m.Env.PyObject_SetItem(m, k, lx, aJ)
	a = m.M
	ly = wN
	goto dF
dG:
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wU = m.G9
	wV = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[310])))
	if wT != wU {
		goto dH
	}
	wW = m.Env.PyDict_SetItem(m, k, lD, aK)
	a = m.M
	lE = wW
dI:
	lF = 0
	if lE < lF {
		d = lC
		e = lF
		f = k
		g = aK
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lG {
		goto bp
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lH
	if lH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bp:
	lI = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[154])))
	wZ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[296])))
	lJ = 351
	w0 = m.G8
	a6 = Fn8156(m, w0, wZ, wY, k)
	a = m.M
	if a6 != 0 {
		goto dJ
	}
	lK = 0
	d = lJ
	e = lK
	f = k
	g = lK
	goto b
dH:
	wX = m.Env.PyObject_SetItem(m, k, lD, aK)
	a = m.M
	lE = wX
	goto dI
dJ:
	w1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	lL = 0
	lM = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[151])))
	w3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[296])))
	w4 = m.Env.PyDict_SetItem(m, w2, w3, a6)
	a = m.M
	if w4 < lL {
		d = lJ
		e = lL
		f = k
		g = a6
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lN {
		goto bq
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lO
	if lO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bq:
	lP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lP {
		goto br
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lQ
	if lQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
br:
	lR = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[151])))
	w6 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[311])))
	w7 = m.G5
	w8 = m.Env.PyDict_SetItem(m, w5, w6, w7)
	a = m.M
	if !(0 <= w8) {
		c = b
		h = Q
		i = 445
		goto a
	}
	cm = m.G1
	lS = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[310])))
	xa = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[200])))
	xb = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[151])))
	xc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[312])))
	a7 = Fn8154(m, cm+837312, lS, w9, lS, xa, xb, xc)
	a = m.M
	if a7 == 0 {
		c = b
		h = Q
		i = 448
		goto a
	}
	xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lT = 0
	lU = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[151])))
	xf = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[310])))
	xg = m.Env.PyDict_SetItem(m, xe, xf, a7)
	a = m.M
	if !(lT <= xg) {
		d = 448
		e = lT
		f = a7
		g = 0
		goto b
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lV {
		goto bs
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lW
	if lW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bs:
	d1 = 0
	cn = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[313])))
	xi = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[200])))
	xj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[151])))
	xk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[314])))
	a8 = Fn8154(m, cn+837328, d1, xh, d1, xi, xj, xk)
	a = m.M
	if a8 == 0 {
		c = b
		h = Q
		i = 459
		goto a
	}
	xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lX = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[151])))
	xn = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[313])))
	xo = m.Env.PyDict_SetItem(m, xm, xn, a8)
	a = m.M
	if !(0 <= xo) {
		d = 459
		e = d1
		f = a8
		g = 0
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lY {
		goto bt
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lZ
	if lZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bt:
	l1 = 472
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[227])))
	co = Fn8152(m, xq)
	a = m.M
	if co == 0 {
		c = b
		h = Q
		i = l1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cM = Fn8153(m, co, b+52, -2147483648, 0)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < l2 {
		goto bu
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = l3
	if l3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bu:
	if cM == 0 {
		c = b
		h = Q
		i = l1
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < l4 {
		goto bv
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = l5
	if l5 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bv:
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		goto d
	}
	l6 = 0
	l7 = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[151])))
	xs = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[315])))
	xt = m.Env.PyDict_SetItem(m, xr, xs, bK)
	a = m.M
	if !(l6 <= xt) {
		d = 1
		e = l6
		f = bK
		g = 0
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < l8 {
		ae = b
		goto i
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = l9
	if l9 != 0 {
		ae = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	ae = b
	goto i
bA:
	xB = m.Env.PyErr_Occurred(m)
	a = m.M
	if xB != 0 {
		ae = c
		goto i
	}
	xC = m.G1
	xD = m.G3
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	m.Env.PyErr_SetString(m, xE, xC+8422)
	a = m.M
	ae = c
	goto i
bC:
	mF = 0
	goto bD
}
