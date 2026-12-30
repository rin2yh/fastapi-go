//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p58"
	"unsafe"
)

func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gi, b, gj, bs, bt, cd, bu, gk, gl, Z, aW, gm, gn, gp, aX int32
	var ce, f, cf, cg, gq, bv, gr, as, ch, aY, gs, gt, gu, ci, cj, ck int32
	var gv, gw, gx, cl, D, gy, gz, bw, bx, cm, cn, co, cp, ah, at, cq int32
	var cr, cs, d, ct, cu, cv, cw, gA, gB, gC, gD, cx, cy, cz, cA, by int32
	var g, cB, gE, cC, gF, gG, gH, gI, au, bz, cD, cE, gJ, cF, gK, gL int32
	var gM, gN, gO, cG, gP, cH, gQ, av, cI, gR, cJ, aZ, cK, cL, cM, gS int32
	var bA, gT, aw, cN, cO, gU, gV, gW, cP, E, gX, cQ, gY, cR, gZ, g0 int32
	var u, bB, cS, cT, g1, ai, cU, g2, g3, cV, Q, cW, cX, cY, g4, g5 int32
	var cZ, g6, g7, g8, g9, c0, ha, hb, bC, bD, c1, c2, c3, c4, aj, ax int32
	var c5, c6, ay, c7, c8, c9, da, db, dc, a0, az, dd, de, df, dg, hc int32
	var bE, hd, aA, dh, di, he, hf, hg, dj, o, hh, dk, hi, dl, bF, hj int32
	var hk, bG, dm, hl, hm, hn, ho, dn, do, v, dp, dq, hp, hq, dr, a1 int32
	var ds, hr, dt, hs, ht, hu, du, a2, dv, dw, dx, dy, dz, dA, dB, hv int32
	var hw, hx, hy, hz, bH, hA, hB, h, dC, dD, hC, hD, hE, hF, dE, dF int32
	var dG, bI, y, dH, dI, hG, hH, z, dJ, bJ, dK, dL, dM, hI, hJ, hK int32
	var hL, dN, dO, dP, dQ, hM, hN, R, hO, dR, hP, dS, hQ, hR, w, dT int32
	var dU, hS, ak, dV, hT, hU, dW, S, dX, dY, dZ, hV, hW, d0, hX, hY int32
	var hZ, h0, d1, h1, h2, bK, bL, d2, d3, d4, d5, d6, bM, d7, aB, aC int32
	var d8, d9, ea, eb, ec, bN, bO, ed, ee, h3, bP, ef, h4, h5, eg, eh int32
	var c, e, h6, h7, h8, h9, ei, ej, ek, el, A, em, en, ia, ib, B int32
	var eo, bQ, ep, eq, er, ic, id, ie, ig, es, et, eu, ev, ew, al, aD int32
	var ex, ey, ez, eA, eB, eC, eD, ih, ii, ij, ik, il, im, in, a3, eE int32
	var eF, eG, eH, i, io, eI, bR, ip, iq, ir, is, aE, bS, eJ, eK, it int32
	var eL, iu, iv, iw, ix, iy, eM, iz, eN, iA, aF, eO, iB, eP, aG, eQ int32
	var eR, iC, eS, iD, iE, iF, iG, aH, bT, eT, eU, iH, eV, iI, iJ, iK int32
	var iL, iM, eW, iN, eX, iO, aI, iP, eY, iQ, eZ, iR, e0, iS, iT, j int32
	var e1, iU, bU, iV, aJ, e2, e3, iW, iX, iY, e4, F, iZ, e5, i0, e6 int32
	var i1, i2, G, a4, e7, e8, i3, i4, bV, bW, e9, fa, fb, fc, aK, fd int32
	var am, fe, i5, i6, x, ff, fg, fh, fi, i7, i8, fj, a5, fk, i9, fl int32
	var ja, jb, jc, fm, a6, fn, fo, fp, fq, fr, fs, jd, je, ft, fu, T int32
	var jf, fv, jg, fw, jh, ji, fx, fy, fz, fA, jj, bX, jk, aL, fB, fC int32
	var jl, jm, jn, fD, H, jo, jp, bY, bZ, fE, fF, fG, fH, aM, fI, an int32
	var fJ, jq, jr, C, fK, fL, fM, fN, js, jt, fO, a7, fP, ju, jv, jw int32
	var jx, fQ, a8, fR, fS, fT, fU, a9, fV, fW, U, V, W, X, fX, ba int32
	var bb, bc, bd, be, bf, b0, b1, b2, b3, aN, b4, b5, fY, fZ, f0, b6 int32
	var b7, b8, b9, ca, cb, bg, bh, bi, bj, bk, bl, f1, f2, aO, aP, aQ int32
	var aR, aS, bm, bn, bo, bp, bq, f3, f4, aa, ab, ac, ad, ae, af, I int32
	var J, K, L, N, O, f5, f6, p, q, r, s, t, f7, k, l, n int32
	var f8, ao, ap, aq, ar, aT, f9, ga, gb, gc, Y, ag, P, gd, ge, br int32
	var gf, gg, gh, aU, aV int32
	var jy int64
	_, _, _, _, _, _ = gp, gu, g9, hz, h0, il
	cc = 0
	gi = m.G0
	b = gi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	gj = m.G1
	jy = *(*int64)(unsafe.Add(a, uint32(gj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jy
	if l3 == cc {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto e
	}
	if bs == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 43496
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 99017
	gs = m.G26
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aY+98397, b+64)
	a = m.M
e:
	gh = m.G1
	Fn1009(m, gh+43469, 2442, gh+2354)
	a = m.M
	aU = 0
	aV = b
i:
	m.G0 = aV + 144
	return aU
h:
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(P)+124))
	if br == 0 {
		aU = Y
		aV = P
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		aU = Y
		aV = P
		goto i
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		aU = Y
		aV = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = Y
	aV = P
	goto i
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f9 {
		goto L
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ga
	if ga != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	if ao == 0 {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gb {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gc
	if gc != 0 {
		Y = ap
		ag = aq
		P = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = ap
	ag = aq
	P = ar
	goto h
a:
	f8 = m.G1
	Fn1009(m, f8+43469, n, f8+2354)
	a = m.M
	ao = k
	ap = 0
	aq = l
	ar = b
	aT = d
	goto t
M:
	if cA == 0 {
		goto N
	}
	by = 0
	g = Fn1176(m, f, by, by)
	a = m.M
	if g != 0 {
		goto aV
	}
	k = by
	l = f
	n = 2452
	goto a
u:
	cz = m.G1
	Fn1009(m, cz+43469, 2451, cz+2354)
	a = m.M
	Y = 0
	ag = f
	P = b
	goto h
v:
	gy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gz = m.G32
	if gy == gz {
		goto aW
	}
	ah = 0
	at = D
	cq = b + 132
	cr = -2147483648
aX:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	d = Fn1001(m, at, cq, cr)
	a = m.M
	if ah == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	cv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	if d == 0 {
		goto u
	}
	gA = m.G33
	if f == gA {
		goto P
	}
	gB = m.G34
	if f == gB {
		goto P
	}
	gC = m.G5
	if f != gC {
		goto aY
	}
P:
	gD = m.G33
	cA = base.B2i32(f == gD)
	goto M
aZ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a0
	}
	gv = m.G8
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ck, gw)
	a = m.M
	if gx == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cl = Fn1012(m, bv)
	a = m.M
	if cl == 0 {
		goto u
	}
	D = cl
	goto v
a1:
	if Z == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
x:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a2:
	cg = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	bv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[2])))
	gr = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bv, gr)
	a = m.M
	if as == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ch {
		D = as
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ch + 1
	D = as
	goto v
I:
	if l2 != 1 {
		goto aU
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	f = aX
	goto x
J:
	bu = 0
	gk = m.G1
	gl = Fn1155(m, l3, l1+l2<<2, b+128, bu, b+124, l2, bs, gk+43496, bu)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gl < bu {
		goto a1
	}
	if l2 != 0 {
		f = Z
		goto x
	}
	if Z != 0 {
		f = Z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 43496
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 99017
	gm = m.G26
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aW+98397, b+96)
	a = m.M
	goto e
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	goto J
aW:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto Q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ah = bx
	at = bw
	cq = b + 128
	cr = 1
	goto aX
aY:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cx <= cy {
		cA = cy
		goto M
	}
	k = cx
	l = f
	n = 2452
	goto a
R:
	k = 0
	l = f
	n = 2453
	goto a
b:
	f7 = m.G1
	Fn1009(m, f7+43469, t, f7+2354)
	a = m.M
	ao = p
	ap = 0
	aq = q
	ar = r
	aT = s
	goto t
d:
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		p = I
		q = K
		r = L
		s = N
		t = O
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		p = I
		q = K
		r = L
		s = N
		t = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = I
	q = K
	r = L
	s = N
	t = O
	goto b
f:
	if ab == 0 {
		p = aa
		q = ac
		r = ad
		s = ae
		t = af
		goto b
	}
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
	O = af
	goto d
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f3 {
		aa = bm
		ab = bn
		ac = bo
		ad = b
		ae = d
		af = bp
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f4
	if f4 != 0 {
		aa = bm
		ab = bn
		ac = bo
		ad = b
		ae = d
		af = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aa = bm
	ab = bn
	ac = bo
	ad = b
	ae = d
	af = bp
	goto f
j:
	if aS == 0 {
		aa = aO
		ab = aP
		ac = aQ
		ad = b
		ae = d
		af = aR
		goto f
	}
	bm = aO
	bn = aP
	bo = aQ
	bp = aR
	bq = aS
	goto S
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f1 {
		aO = bg
		aP = bh
		aQ = bi
		aR = bk
		aS = bl
		goto j
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f2
	if f2 != 0 {
		aO = bg
		aP = bh
		aQ = bi
		aR = bk
		aS = bl
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aO = bg
	aP = bh
	aQ = bi
	aR = bk
	aS = bl
	goto j
U:
	if b9 == 0 {
		aO = b6
		aP = b7
		aQ = b8
		aR = ca
		aS = cb
		goto j
	}
	bg = b6
	bh = b7
	bi = b8
	bj = b9
	bk = ca
	bl = cb
	goto T
V:
	k = 0
	l = f
	n = 2455
	goto a
W:
	k = f0
	l = f
	n = 2456
	goto a
y:
	fY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fY {
		goto X
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fZ
	if fZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	b6 = b2
	b7 = b0
	b8 = b1
	b9 = b3
	ca = b4
	cb = b5
	goto U
k:
	b0 = 0
	b1 = ba
	b2 = bb
	b3 = bc
	aN = bd
	b4 = be
	b5 = bf
	goto y
Y:
	p = aD
	q = e
	r = b
	s = d
	t = 2463
	goto b
c:
	fX = 0
	ba = U
	bb = V
	bc = fX
	bd = W
	be = X
	bf = fX
	goto k
a7:
	dg = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	bE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[3])))
	hd = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bE, hd)
	a = m.M
	if aA == 0 {
		goto a8
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		o = aA
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh + 1
	o = aA
Z:
	hh = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[4])))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	if dl == 0 {
		goto a9
	}
	bF = 2455
	hj = m.G1
	hk = m.Env.Py_EnterRecursiveCall(m, hj+12836)
	a = m.M
	if hk == 0 {
		goto ba
	}
	U = f
	V = 0
	W = o
	X = bF
	goto c
N:
	cM = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	bA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[5])))
	gT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bA, gT)
	a = m.M
	if aw == 0 {
		goto bb
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cN {
		E = aw
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cN + 1
	E = aw
aa:
	gX = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[6])))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if cR == 0 {
		goto bc
	}
	gZ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, E, cQ)
	a = m.M
	u = gZ
bd:
	if u != 0 {
		goto be
	}
	bB = 0
	bg = bB
	bh = bB
	bi = f
	bj = E
	bk = 2453
	bl = bB
	goto T
aV:
	cB = 0
	gE = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[7])))
	if g == cC {
		aZ = cB
		goto z
	}
	gF = m.G5
	if g == gF {
		goto ab
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G15
	if gG != gH {
		goto bf
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gI != 1 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = au & 32
	cD = int32(uint32(au)>>2) & 7
	if cD == 1 {
		goto bg
	}
	if cD != 2 {
		goto bh
	}
	if bz == 0 {
		goto bi
	}
	if au&64 != 0 {
		goto bj
	}
	cE = 28
bk:
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+cE))))
	av = gJ
l:
	if av == 42 {
		aZ = cB
		goto z
	}
ab:
	aZ = 1
z:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if aZ == 0 {
		goto a7
	}
	goto N
bf:
	cI = 0
	gR = m.Env.PyObject_RichCompare(m, g, cC, int32(3))
	a = m.M
	cJ = Fn1191(m, gR)
	a = m.M
	if cI <= cJ {
		aZ = cJ
		goto z
	}
	U = f
	V = cI
	W = g
	X = 2452
	goto c
bh:
	if bz == 0 {
		goto bl
	}
	if au&64 != 0 {
		goto bm
	}
	cG = 28
bn:
	cH = g + cG
bo:
	gQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	av = gQ
	goto l
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
	av = gO
	goto l
bg:
	if bz == 0 {
		goto bp
	}
	if au&64 != 0 {
		goto bq
	}
	cF = 28
br:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(g+cF))))
	av = gK
	goto l
bj:
	cE = 20
	goto bk
bp:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	av = gM
	goto l
bq:
	cF = 20
	goto br
bl:
	gP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cH = gP
	goto bo
bm:
	cG = 20
	goto bn
bb:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bs
	}
	gU = m.G8
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, cO, gV)
	a = m.M
	if gW == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cP = Fn1012(m, bA)
	a = m.M
	if cP == 0 {
		goto R
	}
	E = cP
	goto aa
bc:
	g0 = m.Env.PyObject_GetAttr(m, E, cQ)
	a = m.M
	u = g0
	goto bd
be:
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	g1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[8])))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	cV = 0
	Q = m.Env.PyObject_VectorcallMethod(m, g3, b+128, int32(-2147483646), cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if Q == 0 {
		I = cV
		J = u
		K = f
		L = b
		N = d
		O = 2453
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = m.G15
	if cY == g4 {
		goto bu
	}
	g5 = m.G5
	if Q != g5 {
		cZ = m.G1
		g6 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g6
		g7 = m.G26
		g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
		g9 = m.Env.PyErr_Format(m, g8, cZ+26051, b)
		a = m.M
		c0 = 0
		b6 = c0
		b7 = u
		b8 = f
		b9 = Q
		ca = 2453
		cb = c0
		goto U
	}
bu:
	ha = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hb = m.G32
	if ha == hb {
		goto bv
	}
	aj = 0
	ax = u
	c5 = b + 132
	c6 = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	ay = Fn1001(m, ax, c5, c6)
	a = m.M
	if aj == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto A
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	db = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	a0 = 2453
	az = 0
	if ay == az {
		k = az
		l = f
		n = a0
		goto a
	}
	dd = 0
	Fn1044(m, ay, dd, dd)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		k = az
		l = f
		n = a0
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		k = az
		l = f
		n = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = az
	l = f
	n = a0
	goto a
bv:
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c1 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1 + 1
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c2 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2 + 1
by:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	aj = bD
	ax = bC
	c5 = b + 128
	c6 = 2
	goto bw
a8:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bz
	}
	he = m.G8
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, di, hf)
	a = m.M
	if hg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dj = Fn1012(m, bE)
	a = m.M
	if dj == 0 {
		goto V
	}
	o = dj
	goto Z
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	hp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hq = m.G22
	if hp != hq {
		goto bA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dr <= a1 {
		goto ak
	}
	if a1 <= dr>>1 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ds + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hr+a1<<2))) = v
m:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dA == 0 {
		goto bC
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB != 0 {
		goto bD
	}
bC:
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hv
	hw = m.G1
	hx = m.G26
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+62991, b+16)
	a = m.M
	f0 = 0
	goto W
a9:
	dn = 0
	do = m.Env.PyObject_Call(m, o, dk, dn)
	a = m.M
	if do != 0 {
		v = do
		goto ai
	}
	U = f
	V = dn
	W = o
	X = 2455
	goto c
ba:
	bG = 0
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, o, dk, bG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		v = dm
		goto ai
	}
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		U = f
		V = bG
		W = o
		X = bF
		goto c
	}
	hm = m.G1
	hn = m.G28
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+47128)
	a = m.M
	U = f
	V = bG
	W = o
	X = bF
	goto c
bA:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	du = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, hu, b+128, int32(-2147483646), du)
	a = m.M
	if a2 != 0 {
		goto bE
	}
	I = du
	J = v
	K = f
	L = b
	N = d
	O = 2455
	goto d
ak:
	dt = 0
	hs = m.Env.PyList_Append(m, d, v)
	a = m.M
	if dt <= hs {
		goto m
	}
	I = dt
	J = v
	K = f
	L = b
	N = d
	O = 2455
	goto d
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto m
bD:
	bH = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[11])))
	h = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, f, hB)
	a = m.M
	if h == bH {
		f0 = bH
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	hC = m.G33
	if h == hC {
		goto an
	}
	hD = m.G34
	if h == hD {
		goto an
	}
	hE = m.G5
	if h != hE {
		goto bF
	}
an:
	hF = m.G33
	dF = base.B2i32(h == hF)
bG:
	if dF == 0 {
		goto bH
	}
	dG = 2457
	bI = 0
	y = Fn1176(m, h, bI, bI)
	a = m.M
	if y == bI {
		bN = dG
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dH + 1
bI:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = m.Env.PyObject_VectorcallMethod(m, hH, b+128, int32(-2147483647), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto C
	}
	bJ = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		dL = bJ
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK
bJ:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if z == 0 {
		bN = dG
		goto B
	}
	hI = m.G33
	if z == hI {
		goto ao
	}
	hJ = m.G34
	if z == hJ {
		goto ao
	}
	hK = m.G5
	if z != hK {
		goto bK
	}
ao:
	hL = m.G33
	dO = base.B2i32(z == hL)
bL:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	if dO != 0 {
		goto bM
	}
bH:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[5])))
	R = Fn998(m, hN)
	a = m.M
	if R != 0 {
		goto bN
	}
	k = bH
	l = h
	n = 2458
	goto a
bF:
	dE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto bG
	}
	k = 0
	l = h
	n = 2457
	goto a
bM:
	h3 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[13])))
	ef = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ef {
		eg = bP
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ef + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	eg = h5
bO:
	eh = b + 132
	c = eg
	e = h
D:
	h6 = m.G33
	if e == h6 {
		goto aq
	}
	h7 = m.G34
	if e == h7 {
		goto aq
	}
	h8 = m.G5
	if e != h8 {
		goto bP
	}
aq:
	h9 = m.G33
	ej = base.B2i32(e == h9)
bQ:
	if ej == 0 {
		goto ar
	}
	ek = 2461
	el = 0
	A = Fn1176(m, e, el, el)
	a = m.M
	if A != 0 {
		goto bR
	}
	p = c
	q = e
	r = b
	s = d
	t = ek
	goto b
bS:
	bO = 0
	Fn1044(m, aC, bO, bO)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	k = bO
	l = h
	n = ec
	goto a
B:
	k = 0
	l = h
	n = bN
	goto a
bK:
	dN = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bL
	}
	aa = 0
	ab = z
	ac = h
	ad = b
	ae = d
	af = 2457
	goto f
bN:
	hO = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6])))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dS == 0 {
		goto bT
	}
	hQ = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, R, dR)
	a = m.M
	w = hQ
bU:
	if w != 0 {
		goto bV
	}
	U = h
	V = 0
	W = R
	X = 2458
	goto c
bT:
	hR = m.Env.PyObject_GetAttr(m, R, dR)
	a = m.M
	w = hR
	goto bU
bV:
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	hS = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[14])))
	dV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	dW = 0
	S = m.Env.PyObject_VectorcallMethod(m, hU, b+128, int32(-2147483646), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dX {
		goto au
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dY
	if dY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if S == 0 {
		bm = dW
		bn = 0
		bo = h
		bp = 2459
		bq = w
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hV = m.G15
	if dZ == hV {
		goto bX
	}
	hW = m.G5
	if S != hW {
		d0 = m.G1
		hX = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = hX
		hY = m.G26
		hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
		h0 = m.Env.PyErr_Format(m, hZ, d0+26051, b+32)
		a = m.M
		d1 = 0
		ba = h
		bb = d1
		bc = d1
		bd = S
		be = 2459
		bf = w
		goto k
	}
bX:
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h2 = m.G32
	if h1 == h2 {
		goto bY
	}
	d6 = -2147483647
	bM = 0
	d7 = b + 132
	aB = w
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	aC = Fn1001(m, aB, d7, d6)
	a = m.M
	Fn975(m, bM)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	ec = 2458
	if aC != 0 {
		goto bS
	}
	bN = ec
	goto B
bY:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = d2 + 1
b0:
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d3 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 + 1
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	d6 = 2
	bM = bL
	d7 = b + 128
	aB = bK
	goto bZ
b2:
	eG = 2464
	eH = 0
	i = Fn1176(m, c, eH, eH)
	a = m.M
	if i != 0 {
		goto b3
	}
	p = c
	q = e
	r = b
	s = d
	t = eG
	goto b
bP:
	ei = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ei {
		ej = ei
		goto bQ
	}
	p = c
	q = e
	r = b
	s = d
	t = 2461
	goto b
ar:
	goto b2
bR:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < em {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = em + 1
b4:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	B = m.Env.PyObject_VectorcallMethod(m, ib, b+128, int32(-2147483647), en)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto E
	}
	bQ = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		eq = bQ
		goto b5
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto E
	}
	eq = ep
b5:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if B == 0 {
		p = c
		q = e
		r = b
		s = d
		t = ek
		goto b
	}
	ic = m.G33
	if B == ic {
		goto ay
	}
	id = m.G34
	if B == id {
		goto ay
	}
	ie = m.G5
	if B != ie {
		goto b6
	}
ay:
	ig = m.G33
	et = base.B2i32(B == ig)
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	if et == 0 {
		goto ar
	}
	ew = 0
	al = Fn1176(m, e, ew, ew)
	a = m.M
	if al != 0 {
		goto b8
	}
	p = c
	q = e
	r = b
	s = d
	t = 2462
	goto b
b6:
	es = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= es {
		et = es
		goto b7
	}
	aa = c
	ab = B
	ac = e
	ad = b
	ae = d
	af = 2461
	goto f
b8:
	aD = Fn1228(m, c, al, 1)
	a = m.M
	if aD == 0 {
		I = c
		J = al
		K = e
		L = b
		N = d
		O = 2462
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto aA
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ey
	if ey != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aA:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+56))
	if eC == 0 {
		goto b9
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if eD != 0 {
		goto ca
	}
b9:
	ih = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = m.G1
	ij = m.G26
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, ii+62991, b+48)
	a = m.M
	goto Y
ca:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[11])))
	a3 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, e, in)
	a = m.M
	if a3 == 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		c = aD
		e = a3
		goto D
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		c = aD
		e = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = aD
	e = a3
	goto D
b3:
	io = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[15])))
	if i == eI {
		goto aC
	}
	bR = 0
	ip = m.G5
	if i == ip {
		aG = bR
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ir = m.G15
	if iq != ir {
		goto cb
	}
	is = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if is != 1 {
		aG = bR
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = aE & 32
	eJ = int32(uint32(aE)>>2) & 7
	if eJ == 1 {
		goto cc
	}
	if eJ != 2 {
		goto cd
	}
	if bS == 0 {
		goto ce
	}
	if aE&64 != 0 {
		goto cf
	}
	eK = 28
cg:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(i+eK))))
	aF = it
o:
	if aF == 48 {
		goto aC
	}
	aG = bR
n:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	if aG == 0 {
		goto g
	}
	iC = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[15])))
	if c == eS {
		goto g
	}
	iD = m.G5
	if c == iD {
		goto p
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = m.G15
	if iE != iF {
		goto ch
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iG != 1 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = aH & 32
	eT = int32(uint32(aH)>>2) & 7
	if eT == 1 {
		goto ci
	}
	if eT != 2 {
		goto cj
	}
	if bT == 0 {
		goto ck
	}
	if aH&64 != 0 {
		goto cl
	}
	eU = 28
cm:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(c+eU))))
	aI = iH
q:
	if aI != 48 {
		goto p
	}
g:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = m.G11
	if jd != je {
		goto cn
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		T = c
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
	T = c
aE:
	jf = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[16])))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if fw == 0 {
		goto co
	}
	jh = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, d, fv, T)
	a = m.M
	fx = jh
cp:
	if 0 <= fx {
		goto cq
	}
	I = c
	J = T
	K = e
	L = b
	N = d
	O = 2467
	goto d
aC:
	aG = 1
	goto n
cb:
	eO = 0
	iB = m.Env.PyObject_RichCompare(m, i, eI, int32(2))
	a = m.M
	eP = Fn1191(m, iB)
	a = m.M
	if eO <= eP {
		aG = eP
		goto n
	}
	ba = e
	bb = c
	bc = eO
	bd = i
	be = 2464
	bf = 0
	goto k
cd:
	if bS == 0 {
		goto cr
	}
	if aE&64 != 0 {
		goto cs
	}
	eM = 28
ct:
	eN = i + eM
cu:
	iA = *(*int32)(unsafe.Add(a, uint32(eN)))
	aF = iA
	goto o
ce:
	ix = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
	aF = iy
	goto o
cc:
	if bS == 0 {
		goto cv
	}
	if aE&64 != 0 {
		goto cw
	}
	eL = 28
cx:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(i+eL))))
	aF = iu
	goto o
cf:
	eK = 20
	goto cg
cv:
	iv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	aF = iw
	goto o
cw:
	eL = 20
	goto cx
cr:
	iz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eN = iz
	goto cu
cs:
	eM = 20
	goto ct
aF:
	U = e
	V = c
	W = j
	X = 2465
	goto c
p:
	iQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[17])))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if e0 == 0 {
		goto cy
	}
	iS = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, d, eZ)
	a = m.M
	j = iS
cz:
	if j != 0 {
		goto cA
	}
	k = c
	l = e
	n = 2465
	goto a
ch:
	iP = m.Env.PyObject_RichCompare(m, c, eS, int32(3))
	a = m.M
	eY = Fn1191(m, iP)
	a = m.M
	if 0 <= eY {
		goto cB
	}
	p = c
	q = e
	r = b
	s = d
	t = eG
	goto b
cj:
	if bT == 0 {
		goto cC
	}
	if aH&64 != 0 {
		goto cD
	}
	eW = 28
cE:
	eX = c + eW
cF:
	iO = *(*int32)(unsafe.Add(a, uint32(eX)))
	aI = iO
	goto q
ck:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(iL))))
	aI = iM
	goto q
ci:
	if bT == 0 {
		goto cG
	}
	if aH&64 != 0 {
		goto cH
	}
	eV = 28
cI:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c+eV))))
	aI = iI
	goto q
cl:
	eU = 20
	goto cm
cG:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	aI = iK
	goto q
cH:
	eV = 20
	goto cI
cC:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eX = iN
	goto cF
cD:
	eW = 20
	goto cE
cB:
	if eY == 0 {
		goto g
	}
	goto p
cy:
	iT = m.Env.PyObject_GetAttr(m, d, eZ)
	a = m.M
	j = iT
	goto cz
cA:
	e1 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[5])))
	iV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bU, iV)
	a = m.M
	if aJ == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e2 {
		F = aJ
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e2 + 1
	F = aJ
aG:
	iZ = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[18])))
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if e6 == 0 {
		goto cK
	}
	i1 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, F, e5)
	a = m.M
	G = i1
cL:
	a4 = 2465
	if G != 0 {
		goto cM
	}
	ba = e
	bb = c
	bc = F
	bd = j
	be = a4
	bf = 0
	goto k
cJ:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cN
	}
	iW = m.G8
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, e3, iX)
	a = m.M
	if iY == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	e4 = Fn1012(m, bU)
	a = m.M
	if e4 == 0 {
		goto aF
	}
	F = e4
	goto aG
cK:
	i2 = m.Env.PyObject_GetAttr(m, F, e5)
	a = m.M
	G = i2
	goto cL
cM:
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i4 = m.G32
	if i3 == i4 {
		goto cO
	}
	aK = G
	fd = -2147483647
	am = 0
	fe = eh
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i6
	x = Fn1001(m, aK, fe, fd)
	a = m.M
	if am == 0 {
		goto F
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto F
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	fh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fh {
		goto aI
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi
	if fi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	if x == 0 {
		U = e
		V = c
		W = j
		X = a4
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i8 = m.G22
	if i7 != i8 {
		goto cQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fj <= a5 {
		goto aJ
	}
	if a5 <= fj>>1 {
		goto aJ
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fk + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a5 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(i9+a5<<2))) = x
r:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	fr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fr {
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fs
	if fs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
cO:
	bV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e9 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e9 + 1
cS:
	fa = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fa {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fa + 1
cT:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aL:
	aK = bV
	fd = 2
	am = bW
	fe = b + 128
	goto cP
cQ:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	fm = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, jc, b+128, int32(-2147483646), fm)
	a = m.M
	if a6 != 0 {
		goto cU
	}
	b0 = x
	b1 = e
	b2 = c
	b3 = fm
	aN = j
	b4 = a4
	b5 = 0
	goto y
aJ:
	fl = 0
	ja = m.Env.PyList_Append(m, j, x)
	a = m.M
	if fl <= ja {
		goto r
	}
	b0 = x
	b1 = e
	b2 = c
	b3 = 0
	aN = j
	b4 = a4
	b5 = fl
	goto y
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fo
	if fo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto r
cn:
	fu = m.Env.PyNumber_Long(m, c)
	a = m.M
	if fu != 0 {
		T = fu
		goto aE
	}
	p = c
	q = e
	r = b
	s = d
	t = 2467
	goto b
co:
	ji = m.Env.PyObject_SetAttr(m, d, fv, T)
	a = m.M
	fx = ji
	goto cp
cq:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	fA = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	bX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[3])))
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jj, bX, jk)
	a = m.M
	if aL == 0 {
		goto cV
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		H = aL
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB + 1
	H = aL
aN:
	jo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jp = m.G32
	if jo == jp {
		goto cW
	}
	aM = H
	fI = -2147483646
	an = 0
	fJ = eh
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jr
	C = Fn1001(m, aM, fJ, fI)
	a = m.M
	if an == 0 {
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto G
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	fM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fM {
		goto aO
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fN
	if fN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aO:
	if C == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jt = m.G22
	if js != jt {
		goto cY
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fO <= a7 {
		goto aP
	}
	if a7 <= fO>>1 {
		goto aP
	}
	fP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fP + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7 + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+a7<<2))) = C
s:
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fT {
		goto aQ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fU
	if fU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 != 0 {
		goto c0
	}
	k = c
	l = e
	n = 2469
	goto a
H:
	k = c
	l = e
	n = 2468
	goto a
cV:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c1
	}
	jl = m.G8
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fC, jm)
	a = m.M
	if jn == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fD = Fn1012(m, bX)
	a = m.M
	if fD == 0 {
		goto H
	}
	H = fD
	goto aN
cW:
	bY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fE + 1
c2:
	fF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fF + 1
c3:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto aR
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	aM = bY
	fI = 3
	an = bZ
	fJ = b + 128
	goto cX
aS:
	I = c
	J = C
	K = e
	L = b
	N = d
	O = 2468
	goto d
cY:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	fQ = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, jx, b+128, int32(-2147483646), fQ)
	a = m.M
	if a8 == fQ {
		goto aS
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto s
aP:
	jv = m.Env.PyList_Append(m, d, C)
	a = m.M
	if 0 <= jv {
		goto s
	}
	goto aS
c0:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = d
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fW {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fW + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = e
	ao = c
	ap = a9
	aq = e
	ar = b
	aT = d
	goto t
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fE, b, bc, fF, bd, be, bS, bf, bT, bg, bU, bh, bV, fG, fH, bW int32
	var fI, bX, fJ, bY, az, bZ, fK, aA, b0, aB, fL, bi, fM, bj, aC, b1 int32
	var b2, aD, b3, bk, bl, bm, b4, bn, b5, fN, b6, fO, b7, bo, fP, aE int32
	var b8, Y, fQ, b9, ca, fR, fS, fT, g, S, T, d, cb, cc, cd, fU int32
	var fV, ce, fW, cf, fX, fY, U, fZ, f0, cg, f1, ch, ci, cj, ck, f2 int32
	var bp, f3, Z, cl, cm, f4, f5, f6, cn, f7, bq, f8, co, cp, cq, aa int32
	var f9, cr, cs, ct, cu, cv, cw, ga, br, gb, ab, cx, cy, gc, gd, ge int32
	var cz, gf, bs, gg, F, gh, gi, aF, aG, cA, cB, cC, cD, ac, cE, V int32
	var cF, ad, cG, cH, cI, cJ, cK, gj, cL, cM, cN, cO, ae, c, cP, gk int32
	var gl, gm, cQ, gn, cR, gp, gq, e, gr, cS, cT, gs, gt, gu, gv, gw int32
	var cU, cV, cW, H, cX, gx, bt, cY, gy, gz, q, cZ, gA, bu, gB, af int32
	var c0, c1, gC, gD, gE, c2, gF, bv, gG, I, gH, c3, gI, c4, gJ, gK int32
	var J, gL, c5, c6, c7, aH, gM, c8, c9, da, gN, db, gO, dc, gP, gQ int32
	var t, gR, gS, dd, gT, de, gU, gV, df, gW, gX, gY, gZ, dg, g0, dh int32
	var bw, g1, aI, di, dj, dk, dl, dm, g2, g3, dn, ag, do, dp, g4, dq int32
	var dr, ds, ah, ai, k, g5, dt, g6, du, g7, g8, f, g9, dv, ha, hb int32
	var hc, hd, he, dw, dx, dy, K, dz, hf, bx, dA, hg, hh, i, dB, hi int32
	var by, hj, aj, dC, dD, hk, hl, hm, hn, bz, ho, dE, L, hp, dF, hq int32
	var dG, hr, hs, N, ht, dH, dI, dJ, hu, dK, dL, dM, dN, dO, ak, hv int32
	var bA, O, hw, dP, bB, dQ, bC, dR, hx, P, j, l, dS, hy, W, hz int32
	var hA, dT, Q, dU, dV, dW, hB, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, aJ, d7, d8, d9, hC, ea, hD, eb, aK, aL, R, G, hE, ec, hF int32
	var hG, hH, hI, hJ, bD, hK, ed, bE, ee, hL, ef, bF, eg, hM, hN, bG int32
	var eh, al, hO, hP, bH, hQ, hR, hS, hT, hU, ei, u, hV, hW, hX, hY int32
	var hZ, bI, ej, ek, h0, el, h1, h2, h3, h4, bJ, h5, em, h6, bK, h7 int32
	var am, en, eo, h8, h9, ia, ib, ic, ep, n, o, eq, aM, er, es, et int32
	var eu, ev, ew, X, ex, ey, aN, ez, eA, eB, aO, eC, eD, eE, aP, eF int32
	var eG, eH, aQ, eI, eJ, eK, eL, eM, eN, eO, eP, h, id, eQ, ie, eR int32
	var ig, ih, bL, ii, bM, ij, eS, ik, bN, eT, il, r, s, im, in, eU int32
	var aR, eV, io, ip, iq, eW, ir, aS, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, v, w, x, bO, bP, bQ, bR, aT, aU, aV, aW, aX, aY, an int32
	var ao, ap, aq, ar, as, aZ, e7, e8, y, z, A, p, B, C, D, a0 int32
	var e9, fa, a1, fb, fc, is, at, au, a2, E, av, aw, fd, fe, ff, fg int32
	var fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, a5, fp, fq, a6, fr, fs int32
	var ft, a7, it, iu, iv, a8, fu, fv, a9, fw, fx, ba, fy, fz, bb, fA int32
	var fB, fC, ax, ay int32
	var fD, iw, ix int64
	_, _, _ = fQ, fT, iv
	fE = m.G0
	b = fE - 128
	m.G0 = b
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	bc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fF
	iw = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto q
	}
	if bd == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 66776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 26280
	fQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b9 = Y + 7019
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aQ
	}
	ca = 4
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fR = m.G26
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, Y+98397, b)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	fC = m.G1
	Fn2297(m, fC+66756, 270, fC+2516)
	a = m.M
	ax = b
	ay = 0
j:
	m.G0 = ax + 128
	return ay
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 66776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 26280
	it = m.G26
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, a7+98397, b+32)
	a = m.M
	goto q
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd + 1
aT:
	fU = m.G5
	if g != fU {
		goto aU
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[24])))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto aV
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, T, ce)
	a = m.M
	U = fX
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	fZ = m.G1
	f0 = m.G5
	if U != 0 {
		goto aX
	}
	cg = 0
	y = cg
	z = d
	A = f0
	p = b
	B = cg
	C = fZ + 2516
	D = 292
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if a0 == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if a1 == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	is = m.G1
	Fn2297(m, is+66756, D, C)
	a = m.M
	at = y
	au = z
	a2 = A
	E = p
	av = 0
	aw = B
aY:
	if aw == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if au == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+96))
	if a3 == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if a4 == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if a5 == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if a6 == 0 {
		ax = E
		ay = av
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		ax = E
		ay = av
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fs
	if fs != 0 {
		ax = E
		ay = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ax = E
	ay = av
	goto j
T:
	bj = 0
	switch l2 + -2 {
	case 0:
		bk = bj
		bl = bj
		goto aa
	case 1:
		b2 = bj
		goto ab
	case 2:
		goto aZ
	default:
		goto aN
	}
U:
	fG = m.G1
	fH = Fn2386(m, l3, l1+l2<<2, b+64, b+96, l2, bd, fG+66776)
	a = m.M
	if fH < 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bW != 0 {
		az = bW
		goto a0
	}
	fI = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < bX {
		goto a1
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bX + 1
a1:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	az = bY
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ != 0 {
		aB = bZ
		goto a2
	}
	fK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[25])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = aA
a2:
	if 1 < uint32(l2) {
		g = az
		S = aB
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fL == 0 {
		ft = l2
		goto Y
	}
	bi = l2 + 1
	if bi == 2 {
		g = az
		S = aB
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+96+bi<<2)))
	if fM == 0 {
		ft = bi
		goto Y
	}
	g = az
	S = aB
	goto e
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	goto U
W:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto V
X:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	goto W
aM:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	goto X
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	if bk != 0 {
		bo = bk
		goto ba
	}
	fN = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto bb
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
bb:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	bo = b7
ba:
	if bl != 0 {
		g = bo
		S = bl
		goto e
	}
	fP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[25])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	g = bo
	S = aE
	goto e
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b3 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	bk = aD
	bl = b2
	goto aa
aZ:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b2 = aC
	goto ab
aO:
	b9 = Y + 7679
	goto aP
aQ:
	ca = 2
	goto aR
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e7 {
		goto C
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e8
	if e8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	y = ar
	z = an
	A = ao
	p = b
	B = as
	C = ap
	D = aq
	goto a
k:
	an = d
	ao = g
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto f
ac:
	cP = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+87)))
	if gl&16 == cP {
		goto bf
	}
	ai = cP
	k = d
bg:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[26])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bh
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	f = g7
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	g9 = m.G1
	dv = 303
	if f != 0 {
		goto bj
	}
	bO = c
	bP = g9 + 2516
	bQ = dv
	bR = 0
ad:
	an = k
	ao = bO
	ap = bP
	aq = bQ
	ar = bR
	as = ai
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = ae
	goto ac
ae:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	ae = cN
	goto g
aU:
	ck = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[28])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bp, f3)
	a = m.M
	if Z == 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	aa = Z
bm:
	f9 = m.G1
	cr = m.Env.PyObject_IsInstance(m, g, aa)
	a = m.M
	if cr != -1 {
		goto bn
	}
	aW = f9 + 2516
	aX = 293
	aY = 0
	goto k
aV:
	fY = m.Env.PyObject_GetAttr(m, T, ce)
	a = m.M
	U = fY
	goto aW
aX:
	f1 = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ch {
		ae = U
		goto g
	}
	ci = m.G5
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj == 0 {
		cN = U
		cO = ci
		goto ae
	}
	ae = U
	goto g
bk:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto af
	}
	f4 = m.G8
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cm, f5)
	a = m.M
	if f6 != 0 {
		goto bo
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	f7 = m.G1
	co = cn
	cp = f7 + 2516
	cq = 293
bp:
	y = 0
	z = d
	A = g
	p = b
	B = co
	C = cp
	D = cq
	goto a
af:
	bq = Fn2300(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	f8 = m.G1
	if bq != 0 {
		aa = bq
		goto bm
	}
	co = 0
	cp = f8 + 2516
	cq = 293
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	if cr != cu {
		c = g
		goto ac
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[28])))
	gb = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ga, br, gb)
	a = m.M
	if ab == cv {
		goto bq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	F = ab
bs:
	gh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = m.G32
	if gh == gi {
		goto bt
	}
	ac = F
	cE = b + 68
	V = 0
	cF = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ad = Fn2289(m, ac, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if V == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gj = m.G1
	if ad != 0 {
		goto bv
	}
	aW = gj + 2516
	aX = 294
	aY = cI
	goto k
bq:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ai
	}
	gc = m.G8
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cy, gd)
	a = m.M
	if ge != 0 {
		goto bw
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	gf = m.G1
	aW = gf + 2516
	aX = 294
	aY = cz
	goto k
ai:
	bs = Fn2300(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	gg = m.G1
	if bs != 0 {
		F = bs
		goto bs
	}
	aW = gg + 2516
	aX = 294
	aY = 0
	goto k
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cA + 1
bx:
	cB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cB {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	ac = aG
	cE = b + 64
	V = aF
	cF = 2
	goto bu
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		ae = ad
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		ae = ad
		goto g
	}
	cN = ad
	cO = g
	goto ae
l:
	an = d
	ao = c
	ap = aT
	aq = aU
	ar = aV
	as = q
	goto f
bf:
	gm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[29])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cR == 0 {
		goto bz
	}
	gp = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	e = gp
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	gr = m.G1
	cS = 0
	cT = 296
	if e != 0 {
		goto bB
	}
	an = d
	ao = c
	ap = gr + 2516
	aq = cT
	ar = cS
	as = 0
	goto f
bz:
	gq = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	e = gq
	goto bA
bB:
	gs = m.G33
	if e == gs {
		goto ak
	}
	gt = m.G34
	if e == gt {
		goto ak
	}
	gu = m.G5
	if e != gu {
		goto bC
	}
ak:
	gv = m.G33
	cW = base.B2i32(e == gv)
bD:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW != 0 {
		goto bE
	}
	if 1073741823 < H {
		goto al
	}
	cX = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[30])))
	cY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cY {
		q = bt
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cY + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[30])))
	q = gz
am:
	cZ = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[27])))
	bu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[24])))
	gB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bu, gB)
	a = m.M
	if af == 0 {
		goto bF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	I = af
bH:
	gH = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[31])))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if c4 == 0 {
		goto bI
	}
	gJ = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, I, c3)
	a = m.M
	J = gJ
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	gL = m.G1
	c5 = 297
	if J != 0 {
		goto bK
	}
	aT = gL + 2516
	aU = c5
	aV = cS
	goto l
bC:
	gw = m.G1
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cU <= cV {
		cW = cV
		goto bD
	}
	an = d
	ao = c
	ap = gw + 2516
	aq = cT
	ar = 0
	as = cU
	goto f
bE:
	if H < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	q = e
	goto am
bL:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	if H == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto E
bF:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto an
	}
	gC = m.G8
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c1, gD)
	a = m.M
	if gE != 0 {
		goto bM
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gF = m.G1
	y = c2
	z = d
	A = c
	p = b
	B = q
	C = gF + 2516
	D = 297
	goto a
an:
	bv = Fn2300(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	gG = m.G1
	if bv != 0 {
		I = bv
		goto bH
	}
	y = 0
	z = d
	A = c
	p = b
	B = q
	C = gG + 2516
	D = 297
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, I, c3)
	a = m.M
	J = gK
	goto bJ
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	gM = m.G1
	c8 = Fn2423(m, q, J)
	a = m.M
	if !(aH <= c8) {
		aT = gM + 2516
		aU = c5
		aV = aH
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	if c8 == 0 {
		goto bN
	}
	gN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[32])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dc == 0 {
		goto bO
	}
	gP = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, d, db)
	a = m.M
	t = gP
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	gR = m.G1
	if t != 0 {
		goto bQ
	}
	aT = gR + 2516
	aU = 298
	aV = aH
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = q
	k = ah
	goto bg
aq:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ds
	goto h
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dn = 0
	ag = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483645), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g4 = m.G1
	if ag != 0 {
		goto bS
	}
	aT = g4 + 2516
	aU = 300
	aV = dn
	goto l
bO:
	gQ = m.Env.PyObject_GetAttr(m, d, db)
	a = m.M
	t = gQ
	goto bP
bQ:
	gS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[33])))
	gT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if de == 0 {
		goto bT
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+12836)
	a = m.M
	if gV != 0 {
		goto as
	}
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, t, dd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if df != 0 {
		aI = df
		goto at
	}
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto as
	}
	gX = m.G1
	gY = m.G28
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+47128)
	a = m.M
as:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	g0 = m.G1
	y = dg
	z = d
	A = c
	p = b
	B = q
	C = g0 + 2516
	D = 298
	goto a
at:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto au
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		ah = aI
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl == 0 {
		ds = aI
		goto aq
	}
	ah = aI
	goto h
bT:
	dh = 0
	bw = m.Env.PyObject_Call(m, t, dd, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	g1 = m.G1
	if bw != 0 {
		aI = bw
		goto at
	}
	y = dh
	z = d
	A = c
	p = b
	B = q
	C = g1 + 2516
	D = 298
	goto a
bS:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		ah = ag
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		ah = ag
		goto h
	}
	ds = ag
	goto aq
bh:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	f = g8
	goto bi
bj:
	ha = m.G33
	if f == ha {
		goto av
	}
	hb = m.G34
	if f == hb {
		goto av
	}
	hc = m.G5
	if f != hc {
		goto bU
	}
av:
	hd = m.G33
	dy = base.B2i32(f == hd)
bV:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if dy != 0 {
		goto bW
	}
	if 1073741823 < K {
		goto aw
	}
	dz = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hf = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[30])))
	dA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dA {
		i = bx
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dA + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[30])))
	i = hh
ax:
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[27])))
	by = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[24])))
	hj = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hi, by, hj)
	a = m.M
	if aj == 0 {
		goto bX
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dC {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	L = aj
bZ:
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[31])))
	hq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dG == 0 {
		goto b0
	}
	hr = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, L, dF)
	a = m.M
	N = hr
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	ht = m.G1
	dH = 304
	if N != 0 {
		goto b2
	}
	v = c
	w = ht + 2516
	x = dH
b:
	bO = v
	bP = w
	bQ = x
	bR = i
	goto ad
bU:
	he = m.G1
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bV
	}
	bO = c
	bP = he + 2516
	bQ = dv
	bR = dw
	goto ad
bW:
	if K < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	i = f
	goto ax
b3:
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	if K == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto F
bX:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto ay
	}
	hk = m.G8
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dD, hl)
	a = m.M
	if hm != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hn = m.G1
	dE = hn + 2516
b5:
	y = i
	z = k
	A = c
	p = b
	B = ai
	C = dE
	D = 304
	goto a
ay:
	bz = Fn2300(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	ho = m.G1
	if bz != 0 {
		L = bz
		goto bZ
	}
	dE = ho + 2516
	goto b5
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b0:
	hs = m.Env.PyObject_GetAttr(m, L, dF)
	a = m.M
	N = hs
	goto b1
b2:
	dI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dI {
		goto az
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	hu = m.G1
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	dL = Fn2406(m, i, N)
	a = m.M
	if !(dK <= dL) {
		v = c
		w = hu + 2516
		x = dH
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dO
	if dL == dO {
		h = c
		goto d
	}
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bA = hv
b6:
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	if O == 0 {
		goto b7
	}
	hw = m.G5
	if O != hw {
		goto b8
	}
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dP != 0 {
		bA = dP
		goto b6
	}
	bB = 0
	P = bB
	j = bB
	l = bB
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		W = k
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = hy
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[34])))
	dT = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hA, b+64, int32(-2147483645), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if W == dT {
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto G
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	hB = m.G1
	if Q == dW {
		goto cb
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dX {
		goto aB
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	if j == dZ {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if P == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if l == 0 {
		h = c
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		h = c
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 == 0 {
		eP = c
		goto aC
	}
	h = c
d:
	id = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[35])))
	ie = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eR == 0 {
		goto cc
	}
	ig = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, T, eQ)
	a = m.M
	bL = ig
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	ii = m.G1
	if bL != 0 {
		goto ce
	}
	v = h
	w = ii + 2516
	x = 311
	goto b
b8:
	dQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ + 1
cf:
	bC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
cg:
	hx = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	j = bC
	l = hx
	goto b9
aC:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = eP
	goto d
cb:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == d6 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	hC = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	hD = m.G54
	eb = 306
	if ea != 0 {
		goto ch
	}
	n = hC + 2516
	o = eb
c:
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = P
	if aM == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if l == 0 {
		v = c
		w = n
		x = o
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		v = c
		w = n
		x = o
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		v = c
		w = n
		x = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = c
	w = n
	x = o
	goto b
M:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == eB {
		goto O
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto O
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == eE {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = P
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	if j == 0 {
		goto R
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if l != 0 {
		goto ci
	}
	h = X
	goto d
ch:
	if Q != 0 {
		goto cj
	}
	aK = 306
ck:
	if Q != 0 {
		goto cl
	}
	aL = hB + 2516
cm:
	R = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	G = *(*int32)(unsafe.Add(a, uint32(hD)))
	if R == G {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hE)+84))
	if ec&67108864 == 0 {
		goto cn
	}
	hF = Fn2430(m, R, G)
	a = m.M
	bG = hF
aE:
	if bG != 0 {
		goto m
	}
	n = aL
	o = aK
	goto c
cj:
	aK = 0
	goto ck
cl:
	aL = 0
	goto cm
m:
	eh = m.G1
	Fn2297(m, eh+66756, aK, aL)
	a = m.M
	Fn2404(m, ak, b+116, b+124, b+120)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[30])))
	hO = m.G5
	if al != hO {
		goto co
	}
	hP = m.G5
	if i != hP {
		goto n
	}
S:
	em = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[27])))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[36])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bK, h7)
	a = m.M
	if am == 0 {
		goto cp
	}
	en = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < en {
		X = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = en + 1
	X = am
	goto M
cn:
	hG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < hH {
		goto o
	}
	if -1 < ec {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if hI&1073741824 == 0 {
		goto o
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if hJ&64 == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bD == 0 {
		goto cq
	}
	hK = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ed {
		goto cr
	}
	n = hK + 2516
	o = eb
	goto c
o:
	hN = m.Env.PyErr_GivenExceptionMatches(m, R, G)
	a = m.M
	bG = hN
	goto aE
cq:
	bF = R
cs:
	if bF == 0 {
		goto ct
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eg == G {
		goto m
	}
	bF = eg
	goto cs
cr:
	bE = bD + 16
	ee = ed
cu:
	hL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hL == G {
		goto m
	}
	ef = ee + -1
	if ef != 0 {
		bE = bE + 4
		ee = ef
		goto cu
	}
	n = aL
	o = aK
	goto c
ct:
	hM = m.G30
	bG = base.B2i32(G == hM)
	goto aE
aF:
	if el == 0 {
		goto S
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2320(m, h1, h2, h3, h4)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	h5 = m.G1
	n = h5 + 2516
	o = 309
	goto c
n:
	hU = m.G1
	ei = 308
	u = m.Env.PyObject_RichCompare(m, i, al, int32(3))
	a = m.M
	if u != 0 {
		goto cv
	}
	n = hU + 2516
	o = ei
	goto c
co:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hQ = m.G12
	if bH == hQ {
		goto n
	}
	hR = m.G11
	if bH != hR {
		goto cw
	}
	if i == al {
		goto S
	}
	goto n
cw:
	hS = m.G15
	if bH != hS {
		goto n
	}
	if i == al {
		goto S
	}
	hT = m.Env.PyUnicode_Equal(m, i, al)
	a = m.M
	el = base.B2i32(hT == 0)
	goto aF
cv:
	hV = m.G33
	if u == hV {
		goto aG
	}
	hW = m.G34
	if u == hW {
		goto aG
	}
	hX = m.G5
	if u != hX {
		goto cx
	}
aG:
	hY = m.G33
	bI = base.B2i32(u == hY)
cy:
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	h0 = m.G1
	if 0 <= bI {
		el = bI
		goto aF
	}
	n = h0 + 2516
	o = ei
	goto c
cx:
	hZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hZ
	goto cy
cp:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aI
	}
	h8 = m.G1
	h9 = m.G8
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, eo, ia)
	a = m.M
	if ib != 0 {
		goto cz
	}
	n = h8 + 2516
	o = 310
	goto c
aI:
	ic = m.G1
	ep = Fn2300(m, bK)
	a = m.M
	if ep != 0 {
		X = ep
		goto M
	}
	n = ic + 2516
	o = 310
	goto c
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ci:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(eN <= 1073741823) {
		h = X
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		h = X
		goto d
	}
	eP = X
	goto aC
cc:
	ih = m.Env.PyObject_GetAttr(m, T, eQ)
	a = m.M
	bL = ih
	goto cd
ce:
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	ij = m.G1
	if bM == 0 {
		y = i
		z = k
		A = h
		p = b
		B = ai
		C = ij + 2516
		D = 311
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		bN = bM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eS + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bN = ik
cA:
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = k
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		r = bN
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eT + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = il
cB:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G22
	if im != in {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eU <= aR {
		goto aJ
	}
	if aR <= eU>>1 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eV + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR + 1
	io = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(io+aR<<2))) = r
p:
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		e6 = e3
		goto cE
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e6 = e5
cE:
	at = i
	au = k
	a2 = h
	E = b
	av = e6
	aw = ai
	goto aY
cC:
	eW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483646), int32(0))
	a = m.M
	if aS != 0 {
		goto cF
	}
	v = h
	w = eW + 2516
	x = 311
	goto b
aJ:
	ip = m.G1
	iq = m.Env.PyList_Append(m, s, r)
	a = m.M
	if 0 <= iq {
		goto p
	}
	v = h
	w = ip + 2516
	x = 311
	goto b
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, gJ, b, cu, by, bz, cv, bA, cw, bB, cx, bC, gK, gL, cy, gM int32
	var cz, gN, cA, bD, cB, gO, cC, gP, cD, bE, gQ, a4, gR, gS, gT, a5 int32
	var cE, cF, a6, cG, cH, a7, cI, bF, bG, bH, cJ, gU, cK, gV, cL, bI int32
	var gW, cM, gX, cN, c, v, d, bJ, cO, cP, gY, gZ, cQ, cR, Q, g0 int32
	var cS, cT, cU, g1, g2, g3, a8, cV, cW, a9, cX, cY, cZ, g4, g5, c0 int32
	var g6, R, c1, c2, c3, c4, g7, bK, g8, ay, c5, c6, g9, ha, hb, hc int32
	var hd, c7, az, he, bL, A, hf, c8, bM, c9, bN, da, hg, B, e, f int32
	var db, dc, hh, hi, S, dd, de, df, hj, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, hk, hl, hm, hn, dp, T, ho, dq, hp, bO, bP, C, w, hq int32
	var dr, hr, hs, ht, hu, hv, bQ, hw, ds, bR, dt, hx, du, bS, dv, hy int32
	var hz, bT, bU, hA, x, dw, dx, dy, hB, bV, hC, aA, dz, dA, hD, hE int32
	var hF, hG, hH, dB, hI, dC, dD, dE, dF, dG, dH, n, hJ, dI, hK, dJ int32
	var hL, hM, o, hN, dK, dL, dM, hO, hP, bW, bX, dN, dO, dP, dQ, aB int32
	var dR, U, dS, dT, hQ, hR, p, dU, dV, dW, dX, hS, ba, dY, dZ, d0 int32
	var d1, bY, bb, hT, hU, hV, hW, d2, q, d3, bc, hX, hY, hZ, h0, d4 int32
	var y, d5, h1, d6, h2, h3, d7, d8, d9, ea, eb, aC, ec, ed, ee, ef int32
	var bZ, eg, eh, b0, ei, ej, b1, ek, el, em, bd, en, eo, ep, eq, er int32
	var es, et, h4, eu, ev, ew, V, W, X, Y, Z, aa, be, bf, ex, aD int32
	var aE, aF, aG, aH, aI, aJ, ey, bg, ez, eA, eB, eC, aK, eD, eE, eF int32
	var b2, eG, h5, z, bh, h6, eH, h7, eI, h8, h9, r, ia, eJ, eK, ib int32
	var ic, ab, aL, eL, eM, b3, b4, eN, eO, D, bi, bj, bk, id, ie, eP int32
	var eQ, ig, s, ih, ii, ij, ik, il, eR, eS, eT, eU, eV, aM, eW, aN int32
	var bl, im, aO, eX, in, io, ip, iq, b5, ir, is, it, iu, iv, eY, j int32
	var iw, aP, eZ, ix, iy, iz, iA, b6, iB, E, e0, iC, e1, iD, iE, e2 int32
	var e3, e4, e5, e6, b7, e7, e8, e9, fa, fb, F, fc, iF, b8, iG, aQ int32
	var fd, fe, iH, iI, iJ, iK, iL, ff, b9, fg, fh, t, iM, fi, iN, fj int32
	var iO, iP, G, iQ, aR, fk, fl, bm, iR, H, fm, fn, iS, aS, fo, iT int32
	var iU, iV, iW, ca, iX, ac, ad, ae, af, fp, I, fq, fr, cb, iY, iZ int32
	var fs, i0, i1, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, i2, g int32
	var h, i, cc, ag, ah, ai, aj, ak, al, am, an, fE, u, i3, fF, i4 int32
	var fG, i5, i6, k, i7, bn, fH, fI, i8, fJ, J, i9, cd, ao, fK, fL int32
	var fM, fN, ap, ja, jb, jc, bo, ce, fO, fP, fQ, fR, aT, fS, aq, fT int32
	var aU, fU, fV, fW, fX, fY, fZ, f0, f1, aV, f2, f3, jd, f4, f5, je int32
	var aW, f6, jf, jg, jh, ji, cf, jj, K, jk, aX, f7, jl, jm, jn, jo int32
	var cg, jp, L, f8, jq, f9, jr, js, ga, gb, gc, gd, ge, ch, gf, gg int32
	var gh, gi, gj, bp, bq, aY, jt, aZ, a0, ci, cj, ck, cl, gk, cm, cn int32
	var co, cp, cq, ar, cr, as, cs, ct, br, at, au, bs, gl, gm, gn, gp int32
	var gq, gr, bt, gs, gt, gu, gv, bu, gw, gx, gy, gz, ju, jv, av, N int32
	var O, aw, gA, l, ax, P, gB, gC, bv, gD, gE, bw, gF, gG, bx, gH int32
	var gI, a1, a2 int32
	var jw, jx int64
	_, _, _ = gT, g0, g3
	a3 = 0
	gJ = m.G0
	b = gJ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jx
	if l3 == a3 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by < 0 {
		goto n
	}
	if by == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 46308
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a0
	}
	cS = Q + 7019
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 1 {
		goto a2
	}
	cT = 3
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	if l2 < 1 {
		goto a4
	}
	cU = Q + 26280
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, Q+98397, b)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a8 == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cV {
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	if cW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	cZ = m.G1
	Fn2814(m, cZ+46294, 39, cZ+3024)
	a = m.M
	a1 = b
	a2 = 0
h:
	m.G0 = a1 + 112
	return a2
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto V
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	if gC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if bv == 0 {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if bw == 0 {
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gF {
		goto r
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gG
	if gG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bx == 0 {
		a1 = l
		a2 = P
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gH {
		a1 = l
		a2 = P
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gI
	if gI != 0 {
		a1 = l
		a2 = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	a1 = l
	a2 = P
	goto h
e:
	if 1073741823 < av {
		l = b
		ax = N
		P = O
		goto i
	}
	gA = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gA
	if gA != 0 {
		l = b
		ax = N
		P = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	l = b
	ax = N
	P = O
	goto i
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if au == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if ar == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gu {
		goto x
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gv
	if gv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bu == 0 {
		goto y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gw {
		goto y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gx
	if gx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	ju = m.G1
	Fn2814(m, ju+46294, ct, cs)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(br)))
	av = jv
	N = cr
	O = 0
	aw = br
	goto e
A:
	ar = cm
	cr = c
	as = cn
	cs = co
	ct = cp
	br = R
	at = cq
	au = 0
	goto s
B:
	gk = 0
	cm = gk
	cn = cj
	co = ck
	cp = cl
	cq = gk
	goto A
f:
	ci = 0
	ar = ci
	cr = aU
	as = aZ
	cs = a0
	ct = 56
	br = R
	at = ci
	au = ci
	goto s
j:
	jt = *(*int32)(unsafe.Add(a, uint32(aY)))
	av = jt
	N = bp
	O = bq
	aw = aY
	goto e
C:
	i3 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[40])))
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fG == 0 {
		goto a6
	}
	i5 = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, u, fF)
	a = m.M
	k = i5
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	i7 = m.G1
	bn = 55
	if k != 0 {
		goto a8
	}
	fK = u
	fL = 0
	fM = i7 + 3024
a9:
	cm = fK
	cn = fL
	co = fM
	cp = bn
	cq = 0
	goto A
W:
	cj = 0
	ck = fE
	cl = 55
	goto B
b:
	ar = ag
	cr = ah
	as = aj
	cs = ak
	ct = al
	br = ai
	at = am
	au = an
	goto s
a:
	cc = 0
	ag = cc
	ah = c
	ai = d
	aj = g
	ak = h
	al = i
	am = cc
	an = cc
	goto b
X:
	if eF != 0 {
		goto Y
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	eG = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[41])))
	z = Fn2805(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	bh = 66
	if z != 0 {
		goto ba
	}
	g = b2
	h = eG + 3024
	i = bh
	goto a
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = B
	if bg == 0 {
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aK = 0
	if f == aK {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = aK
	ah = aD
	ai = aE
	aj = aF
	ak = aG
	al = aH
	am = aI
	an = aJ
	goto b
k:
	ex = 0
	aD = c
	aE = d
	aF = T
	aG = be
	aH = bf
	aI = ex
	aJ = ex
	goto Z
aa:
	be = bP
	bf = bO
	goto k
c:
	aD = V
	aE = x
	aF = W
	aG = X
	aH = Y
	aI = Z
	aJ = aa
	goto Z
F:
	hJ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[40])))
	hK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dJ == 0 {
		goto bb
	}
	hL = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, n, dI)
	a = m.M
	o = hL
bc:
	hN = m.G1
	dK = 62
	if o != 0 {
		goto bd
	}
	V = c
	W = T
	X = hN + 3024
	Y = dK
	Z = 0
	aa = n
	goto c
ab:
	dH = 0
	V = c
	W = T
	X = dG
	Y = 62
	Z = dH
	aa = dH
	goto c
ac:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if dE <= 1073741823 {
		goto be
	}
	l = b
	ax = c
	P = d
	goto i
bf:
	if cR < 1 {
		goto ac
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+87)))
	if g5&4 == 0 {
		goto bg
	}
	c0 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[42])))
	R = m.Env.PyNumber_InPlaceAdd(m, d, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bh
	}
	g = cQ
	h = c0 + 3024
	i = 54
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bj:
	gY = m.G5
	if c == gY {
		goto ac
	}
	gZ = m.G1
	cQ = 0
	cR = m.Env.PyObject_Size(m, c)
	a = m.M
	if cR != -1 {
		goto bf
	}
	g = cQ
	h = gZ + 3024
	i = 48
	goto a
R:
	switch l2 + -1 {
	case 0:
		bF = 0
		bG = a3
		goto ad
	case 1:
		cH = a3
		goto ae
	case 2:
		goto bk
	default:
		goto aZ
	}
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a5 == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
S:
	bC = 0
	gK = m.G1
	gL = Fn2916(m, l3, l1+l2<<2, b+80, bC, b+64, l2, by, gK+46308, bC)
	a = m.M
	if gL < bC {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cy != 0 {
		bD = cy
		goto bl
	}
	gM = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cz {
		goto bm
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cz + 1
bm:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	bD = cA
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cB != 0 {
		bE = cB
		goto bn
	}
	gO = m.G33
	cC = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cC {
		goto bo
	}
	gP = m.G33
	*(*int32)(unsafe.Add(a, uint32(gP))) = cC + 1
bo:
	cD = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	bE = cD
bn:
	if l2 != 0 {
		c = bD
		v = bE
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gQ != 0 {
		c = bD
		v = bE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 46308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 99017
	gR = m.G26
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, a4+98397, b+32)
	a = m.M
	goto n
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cx + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	goto S
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto T
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cv + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto U
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	if bF != 0 {
		bI = bF
		goto bt
	}
	gU = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cK {
		goto bu
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = cK + 1
bu:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	bI = cL
bt:
	if bG != 0 {
		c = bI
		v = bG
		goto l
	}
	gW = m.G33
	cM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < cM {
		goto bv
	}
	gX = m.G33
	*(*int32)(unsafe.Add(a, uint32(gX))) = cM + 1
bv:
	cN = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	c = bI
	v = cN
	goto l
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cI {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cI + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	bF = a7
	bG = cH
	goto ad
bk:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cG + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	cH = a6
	goto ae
a0:
	cS = Q + 7679
	goto a1
a2:
	cT = 1
	goto a3
a4:
	cU = Q + 99017
	goto a5
bg:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bL = he
by:
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	if A == 0 {
		goto bz
	}
	hf = m.G5
	if A != hf {
		goto bA
	}
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if c8 != 0 {
		bL = c8
		goto by
	}
	bM = 0
	B = bM
	e = bM
	f = bM
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bC:
	dc = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hj = m.G1
	if S == df {
		goto bD
	}
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if e == di {
		goto G
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto I
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	hk = m.G33
	if v == hk {
		goto ah
	}
	hl = m.G34
	if v == hl {
		goto ah
	}
	hm = m.G5
	if v != hm {
		goto bE
	}
ah:
	hn = m.G33
	eF = base.B2i32(v == hn)
	goto X
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	c4 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[45])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[46])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bK, g8)
	a = m.M
	if ay == c3 {
		goto bF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c5 {
		u = ay
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5 + 1
	u = ay
	goto C
bF:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto aj
	}
	g9 = m.G1
	ha = m.G8
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc != 0 {
		goto bG
	}
	fE = g9 + 3024
	goto W
aj:
	hd = m.G1
	c7 = Fn2817(m, bK)
	a = m.M
	if c7 != 0 {
		u = c7
		goto C
	}
	fE = hd + 3024
	goto W
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c9 + 1
bH:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < da {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
bI:
	hg = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	e = bN
	f = hg
	goto bB
bE:
	hI = m.G1
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dC <= dD {
		eF = dD
		goto X
	}
	g = dC
	h = hI + 3024
	i = 66
	goto a
bD:
	dp = 59
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	ho = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(az)+88))
	hp = m.G54
	if dq == 0 {
		be = ho + 3024
		bf = dp
		goto k
	}
	if S != 0 {
		goto bJ
	}
	bO = 59
bK:
	if S != 0 {
		goto bL
	}
	bP = hj + 3024
bM:
	C = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hp)))
	if C == w {
		goto J
	}
	hq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if dr&67108864 == 0 {
		goto bN
	}
	hr = Fn2926(m, C, w)
	a = m.M
	bT = hr
ak:
	if bT == 0 {
		goto aa
	}
J:
	bU = m.G1
	Fn2814(m, bU+46294, bO, bP)
	a = m.M
	Fn2927(m, az, b+100, b+104, b+108)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[42])))
	x = m.Env.PyNumber_InPlaceAdd(m, d, hA)
	a = m.M
	if x != 0 {
		goto bO
	}
	be = bU + 3024
	bf = 61
	goto k
bJ:
	bO = 0
	goto bK
bL:
	bP = 0
	goto bM
bN:
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if -1 < ht {
		goto m
	}
	if -1 < dr {
		goto m
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if hu&1073741824 == 0 {
		goto m
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if hv&64 == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bQ == 0 {
		goto bP
	}
	hw = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ds {
		goto bQ
	}
	be = hw + 3024
	bf = dp
	goto k
m:
	hz = m.Env.PyErr_GivenExceptionMatches(m, C, w)
	a = m.M
	bT = hz
	goto ak
bP:
	bS = C
bR:
	if bS == 0 {
		goto bS
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if dv != w {
		bS = dv
		goto bR
	}
	goto J
bQ:
	bR = bQ + 16
	dt = ds
bT:
	hx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hx == w {
		goto J
	}
	du = dt + -1
	if du != 0 {
		bR = bR + 4
		dt = du
		goto bT
	}
	goto aa
bS:
	hy = m.G30
	bT = base.B2i32(w == hy)
	goto ak
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dy = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[45])))
	bV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[46])))
	hC = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bV, hC)
	a = m.M
	if aA == 0 {
		goto bU
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		n = aA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz + 1
	n = aA
	goto F
bU:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto am
	}
	hD = m.G1
	hE = m.G8
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dA, hF)
	a = m.M
	if hG != 0 {
		goto bV
	}
	dG = hD + 3024
	goto ab
am:
	hH = m.G1
	dB = Fn2817(m, bV)
	a = m.M
	if dB != 0 {
		n = dB
		goto F
	}
	dG = hH + 3024
	goto ab
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
be:
	dF = dE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	av = dF
	N = c
	O = d
	aw = d
	goto e
bb:
	hM = m.Env.PyObject_GetAttr(m, n, dI)
	a = m.M
	o = hM
	goto bc
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	hO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hP = m.G32
	if hO == hP {
		goto bW
	}
	aB = o
	dR = -2147483645
	U = 0
	dS = b + 80 | 4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	dT = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	p = Fn2806(m, aB, dS, dR)
	a = m.M
	if U == 0 {
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	hS = m.G1
	ba = 0
	if p != 0 {
		goto bY
	}
	dY = 0
	V = c
	W = dY
	X = hS + 3024
	Y = dK
	Z = dY
	aa = ba
	goto c
bW:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dN {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dN + 1
bZ:
	dO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dO {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dO + 1
b0:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	aB = bW
	dR = 4
	U = bX
	dS = b + 80
	goto bX
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto aq
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	d1 = m.G1
	bY = 63
	bb = m.Env.PyObject_Str(m, x)
	a = m.M
	if bb != 0 {
		goto b1
	}
	ev = d1 + 3024
b2:
	ew = 0
	V = p
	W = ew
	X = ev
	Y = bY
	Z = ew
	aa = ba
	goto c
b1:
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[49])))
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hV = m.G15
	if hU == hV {
		q = bb
		goto ar
	}
	hW = m.G1
	d2 = Fn2928(m, bb, hT)
	a = m.M
	if d2 != 0 {
		q = d2
		goto ar
	}
	ev = hW + 3024
	goto b2
ar:
	d3 = m.G1
	bc = m.Env.PyObject_Str(m, p)
	a = m.M
	if bc != 0 {
		goto b3
	}
	eu = d3 + 3024
b4:
	V = p
	W = 0
	X = eu
	Y = bY
	Z = q
	aa = ba
	goto c
b3:
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[49])))
	hY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hZ = m.G15
	if hY == hZ {
		y = bc
		goto as
	}
	h0 = m.G1
	d4 = Fn2928(m, bc, hX)
	a = m.M
	if d4 != 0 {
		y = d4
		goto as
	}
	eu = h0 + 3024
	goto b4
as:
	d5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	h2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d8 = 25
	d9 = 31
	ea = 2
	eb = 7
	aC = Fn2929(m, b+80, 3, h2+h3+1, d7<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d7)>>(uint(ea)%32))&eb|(d6<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d6)>>(uint(ea)%32))&eb))
	a = m.M
	if aC == 0 {
		V = p
		W = y
		X = d5 + 3024
		Y = bY
		Z = q
		aa = ba
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ek = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ax:
	em = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = B
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	if bd == en {
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eo {
		goto L
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ep
	if ep != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		goto M
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(x)))
	av = h4
	N = p
	O = aC
	aw = x
	goto e
ay:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	av = i2
	N = c
	O = fD
	aw = d
	goto e
az:
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fq {
		goto aA
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fr
	if fr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	cb = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	fs = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fu = 25
	fv = 31
	fw = 2
	fx = 7
	fy = Fn2929(m, b+80, 4, i0+i1+3, ft<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(ft)>>(uint(fw)%32))&fx|(fs<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(fs)>>(uint(fw)%32))&fx))
	a = m.M
	if fy != 0 {
		goto b5
	}
	g = bm
	h = cb + 3024
	i = aR
	goto a
d:
	fp = 0
	ag = ac
	ah = c
	ai = d
	aj = ad
	ak = ae
	al = af
	am = fp
	an = fp
	goto b
N:
	iM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[53])))
	iN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fj == 0 {
		goto b6
	}
	iO = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, t, fi)
	a = m.M
	G = iO
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	iQ = m.G1
	aR = 67
	if G != 0 {
		goto b8
	}
	ac = t
	ad = 0
	ae = iQ + 3024
	af = aR
	goto d
aB:
	g = fg
	h = fh
	i = 67
	goto a
O:
	fg = 0
	fh = b9
	goto aB
aC:
	fc = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[45])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[46])))
	iG = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iF, b8, iG)
	a = m.M
	if aQ == 0 {
		goto b9
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		t = aQ
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fd + 1
	t = aQ
	goto N
ca:
	is = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[49])))
	it = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iu = m.G15
	if it == iu {
		j = bl
		goto aD
	}
	iv = m.G1
	eY = Fn2928(m, bl, is)
	a = m.M
	if eY != 0 {
		j = eY
		goto aD
	}
	g = aM
	h = iv + 3024
	i = aN
	goto a
Y:
	im = m.G1
	aO = m.Env.PyObject_Str(m, d)
	a = m.M
	if aO != 0 {
		goto cb
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	in = m.G1
	fg = eX
	fh = in + 3024
	goto aB
ba:
	h6 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[54])))
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if eI == 0 {
		goto cc
	}
	h8 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, z, eH)
	a = m.M
	r = h8
cd:
	ia = m.G1
	if r != 0 {
		goto ce
	}
	g = b2
	h = ia + 3024
	i = bh
	goto a
cc:
	h9 = m.Env.PyObject_GetAttr(m, z, eH)
	a = m.M
	r = h9
	goto cd
ce:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ic = m.G32
	if ib == ic {
		goto cf
	}
	D = r
	bi = 0
	bj = -2147483647
	bk = b + 84
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	id = Fn2806(m, D, bk, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2790(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	ig = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s != 0 {
		goto cg
	}
	g = 0
	h = ig + 3024
	i = bh
	goto a
cf:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM + 1
ci:
	b3 = 2
	b4 = b + 80
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		D = aL
		bi = ab
		bj = b3
		bk = b4
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eO
	if eO != 0 {
		D = aL
		bi = ab
		bj = b3
		bk = b4
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = aL
	bi = ab
	bj = b3
	bk = b4
	goto P
cg:
	ih = m.G33
	if s == ih {
		goto aG
	}
	ii = m.G34
	if s == ii {
		goto aG
	}
	ij = m.G5
	if s != ij {
		goto cj
	}
aG:
	ik = m.G33
	eT = base.B2i32(s == ik)
ck:
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if eT != 0 {
		goto Y
	}
	eW = m.G1
	aN = 69
	bl = m.Env.PyObject_Str(m, d)
	a = m.M
	if bl != 0 {
		goto ca
	}
	g = aM
	h = eW + 3024
	i = aN
	goto a
cj:
	il = m.G1
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eR <= eS {
		eT = eS
		goto ck
	}
	g = eR
	h = il + 3024
	i = bh
	goto a
cb:
	io = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[49])))
	ip = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iq = m.G15
	if ip == iq {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
		F = aO
		goto aC
	}
	b5 = Fn2928(m, aO, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	ir = m.G1
	if b5 != 0 {
		F = b5
		goto aC
	}
	b9 = ir + 3024
	goto O
aD:
	iw = m.G1
	aP = m.Env.PyObject_Str(m, c)
	a = m.M
	if aP == 0 {
		eZ = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
		ix = m.G1
		ac = j
		ad = eZ
		ae = ix + 3024
		af = aN
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[49])))
	iz = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	iA = m.G15
	if iz != iA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	E = aP
cm:
	e0 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	iD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e3 = 25
	e4 = 31
	e5 = 2
	e6 = 7
	b7 = Fn2929(m, b+80, 3, iD+iE+1, e2<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e2)>>(uint(e5)%32))&e6|(e1<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e1)>>(uint(e5)%32))&e6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if b7 != 0 {
		goto cn
	}
	ac = j
	ad = aM
	ae = e0 + 3024
	af = aN
	goto d
cl:
	b6 = Fn2928(m, aP, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	iB = m.G1
	if b6 != 0 {
		E = b6
		goto cm
	}
	ac = j
	ad = aM
	ae = iB + 3024
	af = aN
	goto d
cn:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aI
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	fD = b7
	goto ay
b9:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto aK
	}
	iH = m.G1
	iI = m.G8
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fe, iJ)
	a = m.M
	if iK != 0 {
		goto co
	}
	b9 = iH + 3024
	goto O
aK:
	iL = m.G1
	ff = Fn2817(m, b8)
	a = m.M
	if ff != 0 {
		t = ff
		goto N
	}
	b9 = iL + 3024
	goto O
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b6:
	iP = m.Env.PyObject_GetAttr(m, t, fi)
	a = m.M
	G = iP
	goto b7
b8:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	iR = m.G1
	H = Fn2806(m, G, b+84, -2147483647)
	a = m.M
	if H == 0 {
		g = bm
		h = iR + 3024
		i = aR
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	iS = m.G1
	aS = m.Env.PyObject_Str(m, H)
	a = m.M
	if aS == 0 {
		fo = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = fo
		iT = m.G1
		ac = H
		ad = fo
		ae = iT + 3024
		af = aR
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[49])))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iW = m.G15
	if iV == iW {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
		I = aS
		goto az
	}
	ca = Fn2928(m, aS, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	iX = m.G1
	if ca != 0 {
		I = ca
		goto az
	}
	ac = H
	ad = bm
	ae = iX + 3024
	af = aR
	goto d
b5:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aN
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fD = fy
	goto ay
a6:
	i6 = m.Env.PyObject_GetAttr(m, u, fF)
	a = m.M
	k = i6
	goto a7
cp:
	fN = 0
	ap = Fn2930(m, c, 1, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	ja = m.G1
	if ap != 0 {
		goto cq
	}
	cm = J
	cn = fN
	co = ja + 3024
	cp = bn
	cq = ao
	goto A
a8:
	fH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fH {
		goto aP
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fI
	if fI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	i8 = m.G1
	fJ = 0
	J = Fn2930(m, c, 2, fJ)
	a = m.M
	if J == 0 {
		cj = fJ
		ck = i8 + 3024
		cl = bn
		goto B
	}
	i9 = m.G1
	cd = 0
	ao = Fn2930(m, c, cd, cd)
	a = m.M
	if ao != 0 {
		goto cp
	}
	fK = J
	fL = cd
	fM = i9 + 3024
	goto a9
cq:
	jb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jc = m.G32
	if jb == jc {
		goto cr
	}
	aT = k
	fS = b + 80 | 4
	aq = 0
	fT = -2147483645
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	aU = Fn2806(m, aT, fS, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	if aq == 0 {
		goto Q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fU {
		goto Q
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV
	if fV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	fW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aS:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f2 {
		goto aT
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	if f3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jd = m.G1
	if aU != 0 {
		goto ct
	}
	cj = aV
	ck = jd + 3024
	cl = bn
	goto B
cr:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fO + 1
cu:
	fP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fP + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	aT = bo
	fS = b + 80
	aq = ce
	fT = 4
	goto cs
ct:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aV
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	je = m.G1
	aW = m.Env.PyObject_Str(m, R)
	a = m.M
	if aW == 0 {
		f6 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
		jf = m.G1
		aZ = f6
		a0 = jf + 3024
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[49])))
	jh = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ji = m.G15
	if jh != ji {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	K = aW
cx:
	jk = m.G1
	aX = m.Env.PyObject_Str(m, aU)
	a = m.M
	if aX != 0 {
		goto cy
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f7
	jl = m.G1
	aZ = f7
	a0 = jl + 3024
	goto f
cw:
	cf = Fn2928(m, aW, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	jj = m.G1
	if cf != 0 {
		K = cf
		goto cx
	}
	aZ = aV
	a0 = jj + 3024
	goto f
cy:
	jm = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[49])))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jo = m.G15
	if jn != jo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	L = aX
cA:
	f8 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	jr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	js = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gb = 25
	gc = 31
	gd = 2
	ge = 7
	ch = Fn2929(m, b+80, 3, jr+js+1, ga<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(ga)>>(uint(gd)%32))&ge|(f9<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(f9)>>(uint(gd)%32))&ge))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	if ch != 0 {
		goto cB
	}
	aZ = aV
	a0 = f8 + 3024
	goto f
cz:
	cg = Fn2928(m, aX, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	jp = m.G1
	if cg != 0 {
		L = cg
		goto cA
	}
	aZ = aV
	a0 = jp + 3024
	goto f
cB:
	gf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gf {
		goto aW
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gg
	if gg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto aX
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gj
	bp = aU
	bq = ch
	aY = R
	goto j
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, hO, b, hP, b3, b4, c5, hQ, hR, I, a5, hS, hT, hU, a6, c6 int32
	var b5, c7, h, c8, a7, hV, hW, hX, c9, da, db, hY, b6, hZ, aw, dc int32
	var dd, h0, h1, h2, de, B, h3, h4, b7, b8, df, dg, dh, di, U, ax int32
	var dj, dk, dl, p, dm, dn, do, dp, dq, h5, h6, dr, ds, dt, a8, h7 int32
	var du, dv, a9, h8, ba, b9, bb, bc, dw, bd, d, ay, V, az, q, j int32
	var e, f, k, l, h9, ia, dx, ib, ca, dy, cb, dz, cc, dA, cd, dB int32
	var dC, ic, id, ie, dD, dE, dF, ig, ce, ih, aA, dG, dH, ii, ij, ik int32
	var dI, r, E, dJ, dK, dL, dM, il, im, in, io, be, aB, dN, dO, dP int32
	var dQ, dR, dS, W, c, dT, dU, ip, iq, dV, bf, dW, ir, is, dX, dY int32
	var dZ, it, cf, d0, iu, iv, n, d1, d2, d3, iw, cg, ix, aC, d4, d5 int32
	var iy, iz, iA, d6, C, iB, iC, ch, ci, d7, d8, d9, ea, eb, aD, X int32
	var ec, ed, Y, ee, ef, eg, eh, cj, ei, iD, ck, iE, aE, ej, ek, iF int32
	var iG, iH, el, Z, em, en, eo, ep, eq, iI, cl, iJ, aF, er, es, iK int32
	var iL, iM, et, D, iN, iO, cm, cn, eu, ev, ew, ex, aG, ey, aa, ez int32
	var eA, ab, eB, eC, eD, eE, co, cp, s, eF, eG, iP, iQ, aH, bg, eH int32
	var eI, cq, eJ, eK, iR, iS, iT, bh, eL, eM, eN, eO, eP, iU, iV, iW int32
	var eQ, eR, eS, eT, eU, eV, g, i, eW, iX, cr, iY, aI, eX, eY, iZ int32
	var i0, i1, eZ, w, e0, i2, cs, i3, aJ, e1, e2, i4, i5, i6, e3, x int32
	var e4, i7, ct, i8, aK, e5, e6, i9, ja, jb, e7, J, jc, jd, cu, cv int32
	var e8, e9, fa, fb, fc, fd, ac, K, je, L, fe, aL, ff, fg, fh, fi int32
	var fj, fk, fl, fm, cw, fn, fo, fp, jf, jg, cx, cy, fq, fr, fs, ft int32
	var ad, aM, fu, fv, fw, o, fx, fy, fz, fA, fB, fC, fD, fE, bi, jh int32
	var ji, F, fF, bj, fG, jj, fH, fI, N, jk, jl, fJ, fK, fL, fM, O int32
	var fN, jm, aN, jn, jo, jp, jq, jr, G, fO, fP, fQ, fR, fS, js, cz int32
	var jt, aO, fT, aP, fU, fV, fW, fX, fY, ju, jv, jw, fZ, y, jx, f0 int32
	var jy, f1, jz, jA, ae, f2, cA, jB, jC, cB, cC, f3, f4, f5, f6, af int32
	var f7, f8, aQ, f9, ag, ga, gb, gc, gd, ge, gf, cD, gg, gh, gi, gj int32
	var z, gk, gl, gm, gn, gp, gq, gr, jD, cE, jE, aR, gs, gt, jF, jG int32
	var jH, gu, A, t, cF, gv, gw, gx, gy, gz, gA, gB, jI, jJ, jK, jL int32
	var u, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bk, gL, jM, jN, aS, jO int32
	var jP, jQ, jR, jS, gM, gN, cG, gO, gP, cH, gQ, gR, gS, gT, gU, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, cQ, bl, cR, cS, cT, cU, cV, aT, g8, g9, v, bm int32
	var bn, ah, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ha, hb, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, hc, hd, he, cW, cX, cY int32
	var cZ, c0, c1, ai, aj, ak, al, am, an, ao, ap, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, c2, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, hf, hg, P, bW, Q, R, bX, bY, bZ, b0, b1, S, T, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, a3, hs, ht, hu, hv, hw, hx int32
	var hy, aq, ar, as, at, au, av, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, H, b2, hL, hM, hN, a4 int32
	var jT, c3 int64
	_, _, _, _, _ = hU, hX, iW, jk, jS
	c4 = 0
	hO = m.G0
	b = hO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	hP = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(hP)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jT
	if l3 == c4 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto a
	}
	if b3 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 16707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 99017
	hV = m.G26
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a7+98397, b+32)
	a = m.M
a:
	hN = m.G1
	Fn4607(m, hN+16680, 1123, hN+1913)
	a = m.M
	a4 = 0
g:
	m.G0 = b + 112
	return a4
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b2 == 0 {
		a4 = H
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		a4 = H
		goto g
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		a4 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a4 = H
	goto g
bg:
	db = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hY, b6, hZ)
	a = m.M
	if aw == 0 {
		goto bh
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		B = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc + 1
	B = aw
Q:
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bi
	}
	U = 0
	ax = B
	dj = b + 100
	dk = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	dl = 0
	p = Fn4603(m, ax, dj, dk, dl)
	a = m.M
	if U == dl {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if p == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h5 = m.G22
	if dq == h5 {
		goto bk
	}
	h6 = m.G16
	if dq != h6 {
		goto bl
	}
bk:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if dr <= 1073741823 {
		goto bm
	}
	bd = 0
	d = p
	ay = 0
m:
	V = b + 100
	az = 0
	q = bd
	j = az
	e = az
	f = az
	k = az
	l = az
d:
	if ay != 0 {
		goto bn
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h9 != ia {
		goto bo
	}
	if dx <= q {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ib+q<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dy < 1073741824 {
		cc = ca
		dA = dy
		goto S
	}
	cd = ca
T:
	W = q + 1
	c = cd
bp:
	if j == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ip = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if c != iq {
		goto bq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dV <= bf {
		goto U
	}
	if bf <= dV>>1 {
		goto U
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	ir = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+bf<<2))) = c
	q = W
	j = c
	goto d
bs:
	if I == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
o:
	c7 = 0
	h = m.Env.PyList_New(m, c7)
	a = m.M
	if h != 0 {
		goto bg
	}
	c8 = m.G1
	Fn4607(m, c8+16680, 1124, c8+1913)
	a = m.M
	H = c7
	goto c
O:
	if l2 != 1 {
		goto bf
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	b5 = a6
	goto o
P:
	hQ = m.G1
	hR = Fn4873(m, l3, l1+l2<<2, b+96, b+92, l2, b3, hQ+16707)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hR < 0 {
		goto bs
	}
	if l2 != 0 {
		b5 = I
		goto o
	}
	if I != 0 {
		b5 = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 16707
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5 + 99017
	hS = m.G26
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, a5+98397, b+64)
	a = m.M
	goto a
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c5 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	goto P
p:
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hz {
		goto V
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hA
	if hA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if ar == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	hD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hD {
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hE
	if hE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if au == 0 {
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hF {
		goto s
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hG
	if hG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	if at == 0 {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hH {
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hI
	if hI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if as == 0 {
		H = aq
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		H = aq
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		H = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	H = aq
	goto c
W:
	hy = m.G1
	Fn4607(m, hy+16680, hs, hy+1913)
	a = m.M
	aq = 0
	ar = ht
	as = hu
	at = hv
	au = hw
	av = hx
	goto p
l:
	a3 = 0
	hs = 1125
	ht = a3
	hu = a3
	hv = a3
	hw = a3
	hx = a3
	goto W
bh:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bv
	}
	h0 = m.G8
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, dd, h1)
	a = m.M
	if h2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	de = Fn4614(m, b6)
	a = m.M
	if de == 0 {
		goto l
	}
	B = de
	goto Q
bi:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dg {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dg + 1
bx:
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	U = b8
	ax = b7
	dj = b + 96
	dk = 2
	goto bj
i:
	if R == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		goto v
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hn {
		goto x
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ho
	if ho != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	hr = m.G1
	Fn4607(m, hr+16680, bX, hr+1913)
	a = m.M
	aq = 0
	ar = bW
	as = bY
	at = bZ
	au = b0
	av = b1
	goto p
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	P = bK
	bW = bL
	Q = bN
	R = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	S = bU
	T = bV
	goto i
e:
	c2 = 0
	bK = c2
	bL = aU
	bM = aV
	bN = c2
	bO = aW
	bP = aX
	bQ = aY
	bR = aZ
	bS = a0
	bT = a1
	bU = c2
	bV = a2
	goto Y
b:
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
	a1 = ap
	a2 = 0
	goto e
z:
	ai = cW
	aj = cX
	ak = cY
	al = cZ
	am = e
	an = f
	ao = c1
	ap = c0
	goto b
Z:
	cW = c
	cX = d
	cY = 0
	cZ = hc
	c0 = hd
	c1 = he
	goto z
aa:
	ai = c
	aj = d
	ak = 0
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
A:
	if bA == 0 {
		P = by
		bW = bz
		Q = bB
		R = bC
		bX = bD
		bY = bE
		bZ = bF
		b0 = bG
		b1 = bH
		S = bI
		T = bJ
		goto i
	}
	bK = by
	bL = bz
	bM = bA
	bN = bB
	bO = bC
	bP = bD
	bQ = bE
	bR = bF
	bS = bG
	bT = bH
	bU = bI
	bV = bJ
	goto Y
j:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ha {
		goto ab
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hb
	if hb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	by = bv
	bz = bm
	bA = bn
	bB = bu
	bC = bx
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bw
	goto A
ac:
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g8 {
		goto ad
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g9
	if g9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ad:
	v = 0
	if cR == v {
		by = v
		bz = aT
		bA = cQ
		bB = v
		bC = v
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = aT
		bI = v
		bJ = v
		goto A
	}
	bm = aT
	bn = cQ
	ah = cR
	bo = cS
	bp = cT
	bq = cU
	br = cV
	bs = aT
	bt = v
	bu = v
	bv = v
	bw = v
	bx = v
	goto j
ae:
	if 1073741823 < b9 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	dw = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bd = ba
	d = bb
	ay = bc
	goto m
bl:
	a8 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if a8 != 0 {
		goto by
	}
	dv = 0
bz:
	a9 = 0
	cQ = dv
	bl = p
	cR = 0
	cS = 1125
	cT = a9
	cU = a9
	cV = a9
	aT = a9
	goto ac
bm:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	dt = 0
	ba = dt
	b9 = ds
	bb = p
	bc = dt
	goto ae
bA:
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = -1
	b9 = h8
	bb = a8
	bc = du
	goto ae
by:
	h7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h7)+112))
	if du != 0 {
		goto bA
	}
	dv = a8
	goto bz
af:
	cQ = d
	bl = g5
	cR = g6
	cS = g7
	cT = e
	cU = f
	cV = n
	aT = c
	goto ac
ag:
	g5 = Y
	g6 = 0
	g7 = 1131
	goto af
ah:
	ai = c
	aj = d
	ak = cj
	al = 1132
	am = e
	an = f
	ao = n
	ap = c
	goto b
ai:
	aU = c
	aV = d
	aW = 0
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
aj:
	cW = c
	cX = d
	cY = cj
	cZ = 1133
	c0 = g
	c1 = i
	goto z
ak:
	bm = c
	bn = d
	ah = w
	bo = g0
	bp = e
	bq = f
	br = i
	bs = g
	bt = g1
	bu = g2
	bv = g3
	bw = g4
	bx = 0
	goto j
al:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	g3 = gZ
	g4 = gZ
	goto ak
am:
	gV = 0
	gW = 1133
	gX = gV
	gY = gV
	goto al
an:
	gW = 1133
	gX = 0
	gY = x
	goto al
B:
	aU = c
	aV = d
	aW = F
	aX = fU
	aY = e
	aZ = o
	a0 = i
	a1 = g
	a2 = bi
	goto e
C:
	bm = c
	bn = d
	ah = cI
	bo = cJ
	bp = cK
	bq = o
	br = i
	bs = g
	bt = cL
	bu = cM
	bv = cN
	bw = cO
	bx = cP
	goto j
ao:
	cI = G
	cJ = gQ
	cK = e
	cL = gR
	cM = gS
	cN = gT
	cO = gU
	cP = 0
	goto C
ap:
	cH = 0
	gQ = gO
	gR = gP
	gS = cH
	gT = cH
	gU = cH
	goto ao
aq:
	gO = 1137
	gP = 0
	goto ap
ar:
	cG = 0
	cI = G
	cJ = 1135
	cK = e
	cL = cD
	cM = cG
	cN = cG
	cO = cG
	cP = ag
	goto C
bB:
	ai = c
	aj = d
	ak = 0
	al = 1139
	am = z
	an = o
	ao = i
	ap = g
	goto b
as:
	cW = j
	cX = dR
	cY = 0
	cZ = dS
	c0 = k
	c1 = l
	goto z
h:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	dF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[56])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	ih = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ce, ih)
	a = m.M
	if aA == 0 {
		goto bC
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		r = aA
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
	r = aA
au:
	E = m.Env.PyList_AsTuple(m, h)
	a = m.M
	if E != 0 {
		goto bD
	}
	dR = r
	dS = 1140
	goto as
bn:
	dB = m.T0[ay].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dB != 0 {
		W = q
		c = dB
		goto bp
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto h
	}
	ic = m.G37
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = Fn4642(m, dC, id)
	a = m.M
	if ie != 0 {
		goto bE
	}
	dR = d
	dS = 1125
	goto as
S:
	*(*int32)(unsafe.Add(a, uint32(cc))) = dA + 1
	cd = cc
	goto T
bo:
	if dx <= q {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dz {
		cd = cb
		goto T
	}
	cc = cb
	dA = dz
	goto S
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
av:
	hs = 1140
	ht = j
	hu = e
	hv = f
	hw = l
	hx = k
	goto W
bC:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bF
	}
	ii = m.G8
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dH, ij)
	a = m.M
	if ik == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dI = Fn4614(m, ce)
	a = m.M
	if dI == 0 {
		goto av
	}
	r = dI
	goto au
bD:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	if dL == 0 {
		goto aw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto aw
	}
	il = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	be = il
ax:
	if be != 0 {
		goto bG
	}
	aB = 0
	bm = j
	bn = r
	ah = E
	bo = 1140
	bp = e
	bq = f
	br = l
	bs = k
	bt = aB
	bu = aB
	bv = aB
	bw = aB
	bx = aB
	goto j
aw:
	if dK == 0 {
		goto bH
	}
	im = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if im != 0 {
		in = Fn4920(m, r, E)
		a = m.M
		be = in
		goto ax
	}
bH:
	io = Fn4921(m, r, E)
	a = m.M
	be = io
	goto ax
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	aq = be
	ar = j
	as = e
	at = f
	au = l
	av = k
	goto p
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bI:
	if k == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	it = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		n = cf
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[59])))
	n = iv
bJ:
	if l == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	d3 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[60])))
	ix = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cg, ix)
	a = m.M
	if aC == 0 {
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		C = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d4 + 1
	C = aC
aA:
	iB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iC = m.G32
	if iB == iC {
		goto bL
	}
	eb = -2147483647
	aD = C
	X = 0
	ec = V
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	ed = 0
	Y = Fn4603(m, aD, ec, eb, ed)
	a = m.M
	if X == ed {
		goto F
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	cj = 0
	if Y != 0 {
		goto bN
	}
	ai = c
	aj = d
	ak = cj
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
U:
	is = m.Env.PyList_Append(m, h, c)
	a = m.M
	if is != -1 {
		q = W
		j = c
		goto d
	}
	hc = 1127
	hd = k
	he = l
	goto Z
bK:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bO
	}
	iy = m.G8
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d5, iz)
	a = m.M
	if iA == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	d6 = Fn4614(m, cg)
	a = m.M
	if d6 == 0 {
		goto aa
	}
	C = d6
	goto aA
bL:
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d7 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d7 + 1
bP:
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	eb = 2
	aD = ch
	X = ci
	ec = b + 96
	goto bM
bN:
	ei = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[56])))
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	iE = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ck, iE)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		Z = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej + 1
	Z = aE
aD:
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	if Y == Z {
		goto bS
	}
	g = c
	i = n
G:
	eW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[56])))
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[62])))
	iY = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cr, iY)
	a = m.M
	if aI == 0 {
		goto bT
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		w = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX + 1
	w = aI
aG:
	e0 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[56])))
	cs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[63])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cs, i3)
	a = m.M
	if aJ == 0 {
		goto bU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		x = aJ
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e1 + 1
	x = aJ
aH:
	e4 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[56])))
	ct = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[64])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ct, i8)
	a = m.M
	if aK == 0 {
		goto bV
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		J = aK
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e5 + 1
	J = aK
aI:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jd = m.G32
	if jc == jd {
		goto bW
	}
	fc = -2147483647
	fd = V
	ac = x
	K = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	je = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[65])))
	if L == 0 {
		fn = J
		fo = ac
		fp = K
		goto bY
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fe + 1
bZ:
	aL = m.Env.PyObject_Vectorcall(m, ac, fd, fc, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	if aL != 0 {
		goto b0
	}
	cw = 0
	fn = cw
	fo = cw
	fp = cw
bY:
	g0 = 1133
	g1 = fn
	g2 = fo
	g3 = fp
	g4 = 0
	goto ak
bR:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn4614(m, ck)
	a = m.M
	if el == 0 {
		goto ag
	}
	Z = el
	goto aD
bS:
	eq = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[56])))
	cl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iI, cl, iJ)
	a = m.M
	if aF == 0 {
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		D = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = er + 1
	D = aF
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iO = m.G32
	if iN == iO {
		goto b3
	}
	aG = D
	ey = -2147483647
	aa = 0
	ez = V
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	eA = 0
	ab = Fn4603(m, aG, ez, ey, eA)
	a = m.M
	if aa == eA {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aN:
	co = 1132
	cp = 0
	if ab == cp {
		goto ai
	}
	s = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if s != 0 {
		goto b5
	}
	aU = c
	aV = d
	aW = ab
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
b2:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b6
	}
	iK = m.G8
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, es, iL)
	a = m.M
	if iM == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	et = Fn4614(m, cl)
	a = m.M
	if et == 0 {
		goto ah
	}
	D = et
	goto aM
b3:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eu + 1
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ev + 1
b8:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto aO
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	aG = cm
	ey = 2
	aa = cn
	ez = b + 96
	goto b4
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	iP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	aH = m.T0[iQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aH == 0 {
		goto b9
	}
	bg = m.Env.PySequence_List(m, s)
	a = m.M
	if bg == 0 {
		g5 = s
		g6 = aH
		g7 = 1132
		goto af
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eU {
		g = aH
		i = bg
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	if eV != 0 {
		g = aH
		i = bg
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aH
	i = bg
	goto G
b9:
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aS:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	if eJ == 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto f
	}
	iR = m.G37
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn4642(m, eK, iS)
	a = m.M
	if iT == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+88)) = eL
	if bh == eL {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
f:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP + 26280
	iU = m.G39
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eP+49410, b)
	a = m.M
	ai = c
	aj = d
	ak = eO
	al = co
	am = e
	an = f
	ao = n
	ap = c
	goto b
bT:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto ca
	}
	iZ = m.G8
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, eY, i0)
	a = m.M
	if i1 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eZ = Fn4614(m, cr)
	a = m.M
	if eZ == 0 {
		goto aj
	}
	w = eZ
	goto aG
bU:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cb
	}
	i4 = m.G8
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, e2, i5)
	a = m.M
	if i6 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e3 = Fn4614(m, cs)
	a = m.M
	if e3 == 0 {
		goto am
	}
	x = e3
	goto aH
bV:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cc
	}
	i9 = m.G8
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, e6, ja)
	a = m.M
	if jb == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e7 = Fn4614(m, ct)
	a = m.M
	if e7 == 0 {
		goto an
	}
	J = e7
	goto aI
bW:
	cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e8 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e8 + 1
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e9 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = e9 + 1
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	fc = 2
	fd = b + 96
	ac = cu
	K = cv
	goto bX
b0:
	jf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jg = m.G32
	if jf == jg {
		goto cf
	}
	ad = 0
	aM = w
	fu = -2147483647
	fv = V
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	fw = 0
	o = Fn4603(m, aM, fv, fu, fw)
	a = m.M
	if ad == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	if o != 0 {
		goto ch
	}
	hc = 1133
	hd = g
	he = i
	goto Z
cf:
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	ad = cy
	aM = cx
	fu = 2
	fv = b + 96
	goto cg
ch:
	if f == 0 {
		goto K
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto K
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[66])))
	F = Fn4603(m, ji, V, -2147483647, bi)
	a = m.M
	if F == 0 {
		aU = c
		aV = d
		aW = 0
		aX = 1136
		aY = e
		aZ = o
		a0 = i
		a1 = g
		a2 = bi
		goto e
	}
	fF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[67])))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[68])))
	if fG < 1 {
		goto aX
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if jj != 28 {
		goto aX
	}
	fH = m.G1
	fI = fG + -1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[68]))) = fI
	N = *(*int32)(unsafe.Add(a, uint32(fH+914436+fI<<2)+3932))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(N))) = c3
	jk = m.Env.PyObject_Init(m, N, bj)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	O = N
ck:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = F
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fN + 1
cl:
	jm = m.G2
	aN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	jp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	jq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[72])))
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	G = Fn4890(m, jn, jm+2462, jo, O, jp, jq, jr)
	a = m.M
	if G == 0 {
		aP = O
		goto L
	}
	fO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fO {
		goto aY
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fP
	if fP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aY:
	fQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aZ:
	fS = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[74])))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, js, cz, jt)
	a = m.M
	if aO == 0 {
		goto cm
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fT {
		y = aO
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fT + 1
	y = aO
a0:
	jx = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[75])))
	jy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if f1 == 0 {
		goto cn
	}
	jz = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, g, f0)
	a = m.M
	ae = jz
co:
	f2 = 1137
	if ae != 0 {
		goto cp
	}
	cA = 0
	gQ = f2
	gR = cA
	gS = cA
	gT = cA
	gU = y
	goto ao
cm:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cq
	}
	ju = m.G8
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, fY, jv)
	a = m.M
	if jw == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	fZ = Fn4614(m, cz)
	a = m.M
	if fZ == 0 {
		goto aq
	}
	y = fZ
	goto a0
L:
	fU = 1136
	fV = m.G1
	Fn4607(m, fV+31449, fU, fV+1913)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fW {
		goto B
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fX
	if fX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto B
aX:
	jl = *(*int32)(unsafe.Add(a, uint32(bj)+152))
	fJ = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, bj, 0)
	a = m.M
	if fJ != 0 {
		O = fJ
		goto ck
	}
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		aP = fK
		goto L
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	aP = fM
	goto L
cn:
	jA = m.Env.PyObject_GetAttr(m, g, f0)
	a = m.M
	ae = jA
	goto co
cp:
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jC = m.G32
	if jB == jC {
		goto cr
	}
	af = 0
	f7 = -2147483647
	f8 = V
	aQ = y
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	f9 = 0
	ag = Fn4603(m, aQ, f8, f7, f9)
	a = m.M
	if af == f9 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cD = 0
	if ag == cD {
		gO = f2
		gP = cD
		goto ap
	}
	gg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+112))
	if gh == 0 {
		goto ct
	}
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if gi != 0 {
		z = gi
		goto cu
	}
	gj = Fn4891(m, ag)
	a = m.M
	if gj == 0 {
		goto ar
	}
	z = gj
cu:
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gk {
		goto a3
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gl
	if gl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gm {
		goto a4
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gn
	if gn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	if e == 0 {
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	gr = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[56])))
	cE = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
	jE = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cE, jE)
	a = m.M
	if aR == 0 {
		goto cv
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		A = aR
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gs + 1
	A = aR
a5:
	t = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if t != 0 {
		goto cw
	}
	cF = 0
	gD = cF
	gE = cF
	gF = cF
cx:
	by = gD
	bz = c
	bA = d
	bB = gE
	bC = gF
	bD = 1139
	bE = z
	bF = o
	bG = i
	bH = g
	bI = 0
	bJ = A
	goto A
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
cz:
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	af = cC
	f7 = 2
	f8 = b + 96
	aQ = cB
	goto cs
a7:
	goto bB
a8:
	gM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gM {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gN
	if gN != 0 {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = W
	j = c
	e = z
	f = o
	k = g
	l = i
	goto d
ct:
	jO = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = m.G1
	jQ = m.G26
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, jP+35421, b+16)
	a = m.M
	goto ar
cv:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cA
	}
	jF = m.G8
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, gt, jG)
	a = m.M
	if jH == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gu = Fn4614(m, cE)
	a = m.M
	if gu == 0 {
		goto a7
	}
	A = gu
	goto a5
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gG {
		goto a9
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a9:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto ba
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK <= bk {
		goto bb
	}
	if bk <= gK>>1 {
		goto bb
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gL + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bk + 1
	jM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jM+bk<<2))) = u
	goto a8
cw:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gw + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gx + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = z
	gy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+56))
	if gA == 0 {
		goto bc
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if gB == 0 {
		goto bc
	}
	jI = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, A, t)
	a = m.M
	u = jI
bd:
	if u != 0 {
		goto cB
	}
	gC = 0
	gD = gC
	gE = gC
	gF = t
	goto cx
bc:
	if gz == 0 {
		goto cG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	if jJ != 0 {
		jK = Fn4920(m, A, t)
		a = m.M
		u = jK
		goto bd
	}
cG:
	jL = Fn4921(m, A, t)
	a = m.M
	u = jL
	goto bd
bb:
	jN = m.Env.PyList_Append(m, h, u)
	a = m.M
	if jN != -1 {
		goto a8
	}
	aS = 0
	cI = u
	cJ = 1139
	cK = z
	cL = aS
	cM = aS
	cN = aS
	cO = aS
	cP = aS
	goto C
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cF, hw, c, b, cG, hx, hy, cH, hz, hA, hB, cI, hC, bF, hD, aA int32
	var cJ, cK, hE, hF, hG, cL, bG, cM, cN, cO, cP, cQ, a3, cR, hH, hI int32
	var hJ, hK, cS, cT, bH, hL, hM, z, hN, hO, bI, bJ, cU, cV, cW, cX int32
	var aB, cY, Y, cZ, hP, hQ, c0, r, c1, c2, c3, c4, c5, hR, hS, c6 int32
	var c7, c8, c9, da, a4, db, hT, dc, hU, bK, a5, a6, a7, dd, A, aC int32
	var Z, I, aa, hV, hW, de, hX, bL, df, bM, dg, dh, bN, bO, di, dj int32
	var hY, hZ, h0, ab, dk, dl, dm, dn, h1, j, d, J, K, do, h2, h3 int32
	var dp, dq, a8, dr, h4, bP, a9, ds, h5, dt, bQ, du, dv, aD, h6, h7 int32
	var h8, h9, bR, dw, dx, dy, ia, ib, ic, ba, dz, bb, dA, bS, dB, dC int32
	var dD, dE, bT, aE, aF, aG, dF, dG, q, dH, dI, id, dJ, ie, bc, ac int32
	var ig, ad, ih, aH, ii, ij, dK, dL, dM, dN, dO, dP, aI, aJ, S, bd int32
	var dQ, dR, be, dS, dT, bf, dU, dV, ik, ae, il, im, dW, in, dX, io int32
	var ip, B, dY, iq, bU, ir, aK, dZ, d0, is, it, iu, d1, C, iv, d2 int32
	var iw, d3, ix, iy, T, d4, d5, d6, d7, d8, d9, ea, eb, ec, iz, bV int32
	var iA, aL, ed, ee, iB, iC, iD, ef, s, iE, eg, bW, iF, eh, iG, iH int32
	var t, ei, iI, ej, iJ, ek, iK, iL, af, el, em, en, iM, iN, bX, bY int32
	var eo, ep, eq, er, es, ag, et, aM, eu, u, ev, ew, ex, ey, ez, eA int32
	var U, eB, iO, iP, iQ, iR, eC, eD, eE, eF, eG, eH, iS, iT, ah, iU int32
	var eI, eJ, eK, bZ, iV, iW, L, iX, iY, b0, b1, eL, eM, eN, eO, aN int32
	var eP, b2, eQ, iZ, aO, eR, eS, b3, eT, eU, eV, i0, b4, aP, aQ, aR int32
	var b5, eW, eX, b6, i1, i2, v, i3, eY, b7, i4, eZ, i5, i6, D, i7 int32
	var e0, i8, e1, i9, ja, ai, e2, e3, jb, jc, b8, b9, e4, e5, e6, e7 int32
	var ca, e8, e9, aS, w, fa, fb, fc, fd, cb, jd, je, jf, jg, fe, ff int32
	var fg, fh, fi, cc, jh, ji, N, jj, jk, cd, ce, fj, fk, fl, fm, aT int32
	var fn, fo, cf, jl, x, fp, fq, bg, jm, jn, jo, jp, fr, fs, ft, fu int32
	var fv, jq, jr, cg, js, jt, aj, ju, fw, fx, fy, bh, jv, jw, bi, fz int32
	var jx, ak, fA, jy, jz, fB, fC, fD, bj, fE, jA, fF, ch, ci, cj, fG int32
	var fH, p, aU, aV, o, bk, fI, al, fJ, ck, O, jB, jC, fK, jD, cl int32
	var fL, cm, fM, fN, cn, co, fO, fP, jE, jF, jG, fQ, fR, fS, jH, jI int32
	var P, jJ, jK, cp, cq, fT, fU, fV, fW, bl, fX, am, fY, jL, jM, jN int32
	var V, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cr, f8, f9, aW, ga, bm int32
	var gb, gc, gd, jO, cs, jP, aX, ge, gf, jQ, jR, jS, gg, W, jT, gh int32
	var gi, gj, gk, gl, jU, ct, jV, aY, gm, gn, jW, jX, jY, gp, E, jZ int32
	var j0, aZ, a0, gq, gr, cu, cv, gs, gt, bn, X, Q, bo, j1, gu, a1 int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, bp, gE, gF, j2, bq, a2, gG int32
	var br, gH, j3, j4, gI, j5, j6, gJ, gK, gL, gM, gN, gO, y, F, G int32
	var R, gP, gQ, cw, gR, j7, gS, cx, gT, j8, gU, cy, gV, j9, gW, bs int32
	var gX, gY, ka, gZ, g0, g1, g2, kb, kc, g3, cz, g4, g5, bt, g6, g7 int32
	var g8, g9, k, l, n, ha, hb, hc, hd, cA, cB, cC, he, hf, kd, ke int32
	var kf, kg, kh, bu, bv, bw, bx, by, cD, an, ao, ap, aq, ar, as, hg int32
	var hh, hi, hj, hk, bz, bA, bB, bC, at, au, av, aw, ax, cE, hl, hm int32
	var e, f, g, h, i, hn, ho, hp, hq, hr, hs, ht, hu, H, ki, hv int32
	var bD, bE, kj, ay, az int32
	_, _, _ = h9, ic, kh
	cF = 0
	hw = m.G0
	c = hw - 64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	cG = c + 52
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hx {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	default:
		ay = c
		az = cF
	}
e:
	m.G0 = ay + 64
	return az
n:
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+60))
	ay = bE
	az = kj
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	bE = bD
	goto n
c:
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ki == 0 {
		bD = c
		goto f
	}
	Fn4896(m, 1)
	a = m.M
	hv = m.G1
	Fn4607(m, hv+4457, H, hv+1913)
	a = m.M
	bD = c
	goto f
a:
	if f == 0 {
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hn {
		goto o
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ho
	if ho != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hp {
		goto p
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if hq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto q
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if g == 0 {
		H = e
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ht {
		H = e
		goto c
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hu
	if hu != 0 {
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = e
	goto c
g:
	cE = 0
	hl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hl {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hm
	if hm != 0 {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	f = av
	g = cE
	h = aw
	i = ax
	goto a
h:
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = 0
	goto g
E:
	hk = 0
	at = hi
	au = hj
	av = d
	aw = hk
	ax = hk
	goto g
i:
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = ao
	f = ap
	g = aq
	h = ar
	i = as
	goto a
r:
	cD = 0
	if bu == cD {
		e = bv
		f = bw
		g = bx
		h = by
		i = cD
		goto a
	}
	an = bu
	ao = bv
	ap = bw
	aq = bx
	ar = by
	as = cD
	goto i
s:
	he = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < he {
		goto F
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	kd = Fn4878(m)
	a = m.M
	if kd != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	ke = m.G1
	kf = m.G39
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+49410, c+32)
	a = m.M
a2:
	bu = ac
	bv = 1247
	bw = d
	bx = 0
	by = cC
	goto r
G:
	hi = B
	hj = 1248
	goto E
H:
	at = hb
	au = hc
	av = d
	aw = 0
	ax = hd
	goto g
b:
	ha = 0
	e = k
	f = l
	g = n
	h = ha
	i = ha
	goto a
I:
	k = 1249
	l = d
	n = 0
	goto b
J:
	g9 = 0
	e = 1259
	f = p
	g = g9
	h = o
	i = g9
	goto a
K:
	e = 1260
	f = g6
	g = g7
	h = g8
	i = 0
	goto a
L:
	g6 = p
	g7 = 0
	g8 = o
	goto K
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gR {
		gS = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gR + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gS = j7
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gS
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gT {
		gU = cx
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gT + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gU = j8
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = gU
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gV {
		gW = cy
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gV + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gW = j9
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ka = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[76])))
	if gZ == 0 {
		goto a7
	}
	g0 = m.G1
	g1 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[76]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+914436+g1<<2)+uint32(_consts[77])))
	m.Env.X_Py_NewReference(m, g2)
	a = m.M
	bt = g2
a8:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = R
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	ay = c
	az = bt
	goto e
M:
	k = 1264
	l = gP
	n = gQ
	goto b
d:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R != 0 {
		goto a3
	}
	gP = y
	gQ = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gM
	F = gN
	G = gO
	goto d
O:
	al = fG
	fJ = fH
	ck = fI
P:
	switch ck {
	case 0:
		goto a9
	default:
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j6 = Fn4899(m, j5, al)
	a = m.M
	if j6 != -1 {
		goto ba
	}
	bu = al
	bv = 1260
	bw = p
	bx = 0
	by = o
	goto r
Q:
	b6 = 1253
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[78])))
	v = Fn4602(m, i2)
	a = m.M
	if v == 0 {
		k = b6
		l = d
		n = U
		goto b
	}
	i3 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[79])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eZ == 0 {
		goto bb
	}
	i5 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, b7, eY)
	a = m.M
	D = i5
bc:
	if D != 0 {
		goto bd
	}
	e = 1254
	f = d
	g = U
	h = 0
	i = v
	goto a
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eW {
		y = aP
		F = aQ
		G = aR
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eX
	if eX == 0 {
		gL = b5
		gM = aP
		gN = aQ
		gO = aR
		goto N
	}
	y = aP
	F = aQ
	G = aR
	goto d
R:
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = m.G16
	if do == h2 {
		goto be
	}
	h3 = m.G22
	if do != h3 {
		goto bf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dp != 3 {
		aD = dp
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dr {
		bP = dq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dr + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = h4
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		dt = bP
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = h5
bh:
	bQ = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if du <= 1073741823 {
		dC = a8
		dD = du
		dE = a9
		bT = bQ
		goto T
	}
	aE = a8
	aF = a9
	aG = bQ
U:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		aI = aE
		aJ = aF
		S = aG
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dM = aE
		dN = j
		dO = aF
		dP = aG
		goto V
	}
	aI = aE
	aJ = aF
	S = aG
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	if bd == 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dQ {
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dR
	if dR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if be == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if bf == 0 {
		ae = S
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		ae = S
		goto W
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dV
	if dV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = ik
W:
	il = m.G5
	if ae == il {
		y = d
		F = J
		G = K
		goto d
	}
	im = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[79])))
	in = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dX == 0 {
		goto bj
	}
	io = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ae, dW)
	a = m.M
	B = io
bk:
	if B != 0 {
		goto bl
	}
	k = 1248
	l = d
	n = 0
	goto b
k:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto X
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		bD = c
		goto f
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = dn + 1
	bD = c
	goto f
bm:
	di = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if di != 0 {
		j = di
		d = A
		J = aC
		K = Z
		goto R
	}
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		ab = A
		goto k
	}
	hY = m.G37
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn4642(m, dj, hZ)
	a = m.M
	if h0 != 0 {
		goto bn
	}
	k = 1247
	l = A
	n = 0
	goto b
Y:
	hV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hW = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hV != hW {
		goto bo
	}
	if de <= aa {
		ab = I
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(hX+aa<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if df < 1073741824 {
		dh = df
		bN = bL
		goto Z
	}
	bO = bL
aa:
	j = bO
	d = I
	J = aa + 1
	K = 0
	goto R
l:
	if Z != 0 {
		goto bm
	}
	I = A
	aa = aC
	goto Y
x:
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hO = m.G32
	if hN == hO {
		goto bp
	}
	aB = z
	cY = c + 52
	Y = 0
	cZ = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hQ
	c0 = 0
	r = Fn4603(m, aB, cY, cZ, c0)
	a = m.M
	if Y == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if r != 0 {
		goto br
	}
	H = 1247
	goto c
ac:
	fG = l2
	fH = hJ
	p = cQ
	aU = hI
	aV = hH
	o = cR
	bk = hK
	fI = 1
	goto O
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	if l2 == bH {
		gP = cT
		gQ = bH
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = cT
	aC = hM
	Z = hL
	goto l
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if l2 == a3 {
		g6 = cQ
		g7 = a3
		g8 = cR
		goto K
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS + 1
	goto ac
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	if l2 != 0 {
		goto bs
	}
	k = 1252
	l = bG
	n = cM
	goto b
aY:
	hy = m.G5
	if l2 == hy {
		goto bt
	}
	cH = 1243
	if l2 == 0 {
		H = cH
		goto c
	}
	hz = m.G1
	hA = m.G26
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+35803)
	a = m.M
	H = cH
	goto c
bt:
	cI = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[56])))
	bF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[80])))
	hD = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bF, hD)
	a = m.M
	if aA == 0 {
		goto bu
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		z = aA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
	z = aA
	goto x
bu:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	hE = m.G8
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, cK, hF)
	a = m.M
	if hG != 0 {
		goto bv
	}
	H = 1247
	goto c
ad:
	cL = Fn4614(m, bF)
	a = m.M
	if cL != 0 {
		z = cL
		goto x
	}
	H = 1247
	goto c
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b4 = l2
		aP = bG
		aQ = cN
		aR = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b4 = l2
	aP = bG
	aQ = cN
	aR = cO
	goto u
bp:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cV + 1
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	aB = bI
	cY = c + 48
	Y = bJ
	cZ = 3
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hR = m.G22
	if c5 == hR {
		goto by
	}
	hS = m.G16
	if c5 != hS {
		goto bz
	}
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c6 <= 1073741823 {
		goto bA
	}
	I = r
	aa = 0
	goto Y
af:
	if 1073741823 < bK {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	dd = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = a5
	aC = a6
	Z = a7
	goto l
bz:
	c9 = 1247
	da = 0
	a4 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a4 != 0 {
		goto bB
	}
	db = 0
	at = r
	au = c9
	av = db
	aw = da
	ax = db
	goto g
bA:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	c8 = 0
	bK = c7
	a5 = r
	a6 = c8
	a7 = c8
	goto af
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dc == 0 {
		bz = r
		bA = c9
		bB = a4
		bC = da
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = hU
	a5 = a4
	a6 = -1
	a7 = dc
	goto af
Z:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dh + 1
	bO = bN
	goto aa
bo:
	if de <= aa {
		ab = I
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+aa<<2+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		bO = bM
		goto aa
	}
	dh = dg
	bN = bM
	goto Z
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	ab = A
	goto k
V:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	aI = dM
	aJ = dO
	S = dP
	goto j
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	id = m.G1
	dJ = 0
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ie)+112))
	ac = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ac != 0 {
		goto bD
	}
	cA = id + 26280
	cB = 0
	cC = dJ
	goto s
ah:
	hi = j
	hj = 1247
	goto E
bf:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto bC
	}
	goto ah
T:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
	aE = dC
	aF = dE
	aG = bT
	goto U
bE:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz + 1
bF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dA {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dA + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dB {
		aE = ba
		aF = bb
		aG = bS
		goto U
	}
	dC = ba
	dD = dB
	dE = bb
	bT = bS
	goto T
S:
	if aD < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	h6 = m.G1
	h7 = m.G39
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+98481, c)
	a = m.M
	goto ah
be:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 3 {
		goto bE
	}
	aD = dv
	goto S
bH:
	bR = 0
	dw = 1247
	if aD < bR {
		bz = j
		bA = dw
		bB = d
		bC = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	dx = m.G1
	if aD == 1 {
		goto bI
	}
	dy = 26280
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dy
	ia = m.G39
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, dx+49410, c+16)
	a = m.M
	bz = j
	bA = dw
	bB = d
	bC = bR
	goto h
bI:
	dy = 99017
	goto bJ
bD:
	ig = m.G1
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ad == 0 {
		cA = ig + 99017
		cB = 1
		cC = dJ
		goto s
	}
	ih = m.G1
	aH = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH == 0 {
		cA = ih + 26280
		cB = 2
		cC = ad
		goto s
	}
	ii = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ij = Fn4881(m, ii, 3)
	a = m.M
	if !(0 <= ij) {
		an = ac
		ao = 1247
		ap = d
		aq = q
		ar = ad
		as = aH
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dM = ac
	dN = q
	dO = ad
	dP = aH
	goto V
bj:
	ip = m.Env.PyObject_GetAttr(m, ae, dW)
	a = m.M
	B = ip
	goto bk
bl:
	dY = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[56])))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[81])))
	ir = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bU, ir)
	a = m.M
	if aK == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		C = aK
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ + 1
	C = aK
ai:
	iv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d3 == 0 {
		goto bL
	}
	ix = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, C, d2)
	a = m.M
	T = ix
bM:
	d4 = 1248
	if T == 0 {
		hb = B
		hc = d4
		hd = C
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	d7 = m.Env.PyObject_IsInstance(m, B, T)
	a = m.M
	if d7 == -1 {
		bz = B
		bA = d4
		bB = d
		bC = T
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto ak
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if d7 == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	ec = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[56])))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[83])))
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bV, iA)
	a = m.M
	if aL == 0 {
		goto bN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		s = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed + 1
	s = aL
am:
	iE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[79])))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eh == 0 {
		goto bO
	}
	iG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bW, eg)
	a = m.M
	t = iG
bP:
	if t != 0 {
		goto bQ
	}
	ei = 0
	e = 1250
	f = d
	g = ei
	h = ei
	i = s
	goto a
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bR
	}
	is = m.G8
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d0, it)
	a = m.M
	if iu == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	d1 = Fn4614(m, bU)
	a = m.M
	if d1 == 0 {
		goto G
	}
	C = d1
	goto ai
bL:
	iy = m.Env.PyObject_GetAttr(m, C, d2)
	a = m.M
	T = iy
	goto bM
bN:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bS
	}
	iB = m.G8
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ee, iC)
	a = m.M
	if iD == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	ef = Fn4614(m, bV)
	a = m.M
	if ef == 0 {
		goto I
	}
	s = ef
	goto am
bO:
	iH = m.Env.PyObject_GetAttr(m, bW, eg)
	a = m.M
	t = iH
	goto bP
bQ:
	iI = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[84])))
	iJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ek == 0 {
		goto bT
	}
	iK = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, t, ej)
	a = m.M
	af = iK
bU:
	if af != 0 {
		goto bV
	}
	el = 0
	an = t
	ao = 1250
	ap = d
	aq = el
	ar = el
	as = s
	goto i
bT:
	iL = m.Env.PyObject_GetAttr(m, t, ej)
	a = m.M
	af = iL
	goto bU
bV:
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	iM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iN = m.G32
	if iM == iN {
		goto bW
	}
	es = -2147483647
	ag = 0
	et = c + 52
	aM = s
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	eu = 0
	u = Fn4603(m, aM, et, es, eu)
	a = m.M
	if ag == eu {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	U = 0
	eB = 1249
	if u == U {
		k = eB
		l = d
		n = U
		goto b
	}
	iO = m.G33
	if u == iO {
		goto aq
	}
	iP = m.G34
	if u == iP {
		goto aq
	}
	iQ = m.G5
	if u != iQ {
		goto bY
	}
aq:
	iR = m.G33
	eE = base.B2i32(u == iR)
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto ar
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if eE == 0 {
		goto Q
	}
	eH = 1251
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[85])))
	ah = Fn4602(m, iT)
	a = m.M
	if ah == 0 {
		k = eH
		l = d
		n = U
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eI = m.Env.PyObject_IsInstance(m, iU, ah)
	a = m.M
	if eI != -1 {
		goto b0
	}
	e = eH
	f = d
	g = U
	h = ah
	i = 0
	goto a
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	es = 2
	ag = bY
	et = c + 48
	aM = bX
	goto bX
bY:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bZ
	}
	e = eB
	f = d
	g = 0
	h = u
	i = eC
	goto a
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	if eI == 0 {
		goto Q
	}
	bZ = 1252
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[86])))
	L = Fn4602(m, iW)
	a = m.M
	if L == 0 {
		k = bZ
		l = d
		n = U
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iY = m.G32
	if iX == iY {
		goto b3
	}
	aN = L
	eP = c + 52
	b2 = 0
	eQ = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iZ
	aO = Fn4603(m, aN, eP, eQ, 0)
	a = m.M
	Fn4564(m, b2)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto au
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	b3 = 0
	if aO == b3 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	eT = Fn4941(m, l0, aO, c+60)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	if eT == 1 {
		goto b5
	}
	if eT != 0 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b4 = i0
	aP = d
	aQ = J
	aR = K
	goto u
b3:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
b6:
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eM + 1
b7:
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	aN = b0
	eP = c + 48
	b2 = b1
	eQ = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn4629(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bE = c
	goto n
bb:
	i6 = m.Env.PyObject_GetAttr(m, b7, eY)
	a = m.M
	D = i6
	goto bc
bd:
	i7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[84])))
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if e1 == 0 {
		goto b8
	}
	i9 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, D, e0)
	a = m.M
	ai = i9
b9:
	if ai != 0 {
		goto ca
	}
	hb = D
	hc = 1254
	hd = v
	goto H
b8:
	ja = m.Env.PyObject_GetAttr(m, D, e0)
	a = m.M
	ai = ja
	goto b9
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e2 {
		goto ax
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e3
	if e3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	jb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jc = m.G32
	if jb == jc {
		goto cb
	}
	ca = 0
	e8 = c + 52
	e9 = -2147483647
	aS = v
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	w = Fn4603(m, aS, e8, e9, 0)
	a = m.M
	Fn4564(m, ca)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto ay
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto az
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
az:
	cb = 0
	if w == cb {
		k = b6
		l = d
		n = cb
		goto b
	}
	jd = m.G33
	if w == jd {
		goto aA
	}
	je = m.G34
	if w == je {
		goto aA
	}
	jf = m.G5
	if w != jf {
		goto cd
	}
aA:
	jg = m.G33
	fg = base.B2i32(w == jg)
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto aB
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fi
	if fi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if fg == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	cc = 1255
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[87])))
	N = Fn4602(m, ji)
	a = m.M
	if N == 0 {
		k = cc
		l = d
		n = cb
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jk = m.G32
	if jj == jk {
		goto cf
	}
	aT = N
	fn = -2147483647
	fo = c + 52
	cf = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	jl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jl
	x = Fn4603(m, aT, fo, fn, 0)
	a = m.M
	Fn4564(m, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aC:
	bg = 0
	if x == bg {
		k = cc
		l = d
		n = bg
		goto b
	}
	jm = m.G33
	if x == jm {
		goto aD
	}
	jn = m.G34
	if x == jn {
		goto aD
	}
	jo = m.G5
	if x != jo {
		goto ch
	}
aD:
	jp = m.G33
	ft = base.B2i32(x == jp)
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if ft == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[88])))
	if jr == 0 {
		goto aF
	}
	cg = 1256
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[89])))
	aj = Fn4602(m, jt)
	a = m.M
	if aj == 0 {
		k = cg
		l = d
		n = bg
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = m.Env.PyObject_IsInstance(m, ju, aj)
	a = m.M
	if fw != -1 {
		goto cj
	}
	e = cg
	f = d
	g = bg
	h = aj
	i = 0
	goto a
cb:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e4 + 1
ck:
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ca = b9
	e8 = c + 48
	e9 = 2
	aS = b8
	goto cc
cd:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ce
	}
	e = b6
	f = d
	g = 0
	h = w
	i = fe
	goto a
cf:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fj + 1
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	aT = cd
	fn = 2
	fo = c + 48
	cf = ce
	goto cg
ch:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fr <= fs {
		ft = fs
		goto ci
	}
	e = cc
	f = d
	g = 0
	h = x
	i = fr
	goto a
aF:
	bi = 0
	fz = m.Env.PyList_New(m, bi)
	a = m.M
	if fz != 0 {
		goto co
	}
	k = 1257
	l = d
	n = bi
	goto b
cj:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	if fw != 0 {
		goto aF
	}
	bh = 0
	jv = m.G42
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn4641(m, jw, bh, bh, bh)
	a = m.M
	k = cg
	l = d
	n = bh
	goto b
co:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn4564(m, jx)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jy = m.G22
	if fA == jy {
		goto cp
	}
	jz = m.G16
	if fA != jz {
		goto cq
	}
cp:
	fB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fB <= 1073741823 {
		goto cr
	}
	ch = 0
	ci = ak
	cj = 0
aJ:
	fG = t
	fH = ch
	p = d
	aU = J
	aV = K
	o = ci
	bk = cj
	fI = 0
	goto O
cq:
	fD = 1258
	bj = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if bj == 0 {
		k = fD
		l = d
		n = bi
		goto b
	}
	fE = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jA)+112))
	if fF == fE {
		e = fD
		f = d
		g = bi
		h = bj
		i = fE
		goto a
	}
	ch = -1
	ci = bj
	cj = fF
	goto aJ
cr:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB + 1
	fC = 0
	ch = fC
	ci = ak
	cj = fC
	goto aJ
a9:
	O = fJ
aK:
	if bk != 0 {
		goto cs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jC = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jB != jC {
		goto ct
	}
	if fK <= O {
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jD+O<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fL < 1073741824 {
		fN = fL
		cn = cl
		goto aL
	}
	co = cl
aM:
	aW = O + 1
	ga = co
cu:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	if bm == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	gd = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[56])))
	cs = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[85])))
	jP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cs, jP)
	a = m.M
	if aX == 0 {
		goto cv
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ge {
		W = aX
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge + 1
	W = aX
aN:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gh = m.Env.PyObject_IsInstance(m, jT, W)
	a = m.M
	if gh != -1 {
		goto cw
	}
	gi = 0
	an = W
	ao = 1259
	ap = p
	aq = gi
	ar = o
	as = gi
	goto i
cx:
	gI = 0
	e = 1262
	f = p
	g = gI
	h = o
	i = gI
	goto a
m:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[90])))
	P = Fn4602(m, jI)
	a = m.M
	if P != 0 {
		goto cy
	}
	k = 1263
	l = p
	n = 0
	goto b
cs:
	fO = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		aW = O
		ga = fO
		goto cu
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	jE = m.G37
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn4642(m, fP, jF)
	a = m.M
	if jG != 0 {
		goto cz
	}
	fQ = 0
	e = 1258
	f = p
	g = fQ
	h = o
	i = fQ
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
	co = cn
	goto aM
ct:
	if fK <= O {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o+16+O<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fM {
		co = cm
		goto aM
	}
	fN = fM
	cn = cm
	goto aL
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cy:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jK = m.G32
	if jJ == jK {
		goto cA
	}
	bl = 0
	fX = cG
	am = P
	fY = -2147483648
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	jL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jM
	jN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[91])))
	if V == 0 {
		f6 = bl
		f7 = am
		goto cC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fZ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fZ + 1
cD:
	f0 = m.Env.PyObject_Vectorcall(m, am, fX, fY, V)
	a = m.M
	Fn4564(m, bl)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aP
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	if f0 != 0 {
		goto cE
	}
	f5 = 0
	f6 = f5
	f7 = f5
cC:
	bu = f6
	bv = 1263
	bw = p
	bx = f7
	by = 0
	goto r
cA:
	cp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
cF:
	fU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fU + 1
cG:
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	bl = cq
	fX = c + 48
	am = cp
	fY = 1
	goto cB
cE:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f8 {
		y = p
		F = aU
		G = aV
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f9
	if f9 != 0 {
		y = p
		F = aU
		G = aV
		goto d
	}
	gL = cr
	gM = p
	gN = aU
	gO = aV
	goto N
cv:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cH
	}
	jQ = m.G8
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, gf, jR)
	a = m.M
	if jS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gg = Fn4614(m, cs)
	a = m.M
	if gg == 0 {
		goto J
	}
	W = gg
	goto aN
cw:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	if gh == 0 {
		goto cI
	}
	gl = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[56])))
	ct = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[86])))
	jV = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jU, ct, jV)
	a = m.M
	if aY == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gm {
		E = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm + 1
	E = aY
aT:
	jZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j0 = m.G32
	if jZ == j0 {
		goto cK
	}
	bn = -2147483647
	X = E
	Q = 0
	bo = cG
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j1
	gu = 0
	a1 = Fn4603(m, X, bo, bn, gu)
	a = m.M
	if Q == gu {
		goto C
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto C
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	gx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gx {
		goto aU
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gy
	if gy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gz = 0
	gA = 1260
	if a1 != 0 {
		goto cL
	}
	e = gA
	f = p
	g = gz
	h = o
	i = 0
	goto a
cI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if gG <= br {
		goto aV
	}
	if br <= gG>>1 {
		goto aV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gH + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = br + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(j3+br<<2))) = bq
	O = aW
	goto aK
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cN
	}
	jW = m.G8
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, gn, jX)
	a = m.M
	if jY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gp = Fn4614(m, ct)
	a = m.M
	if gp == 0 {
		goto L
	}
	E = gp
	goto aT
cK:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq + 1
cO:
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr + 1
cP:
	cu = 2
	cv = c + 48
	gs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gs {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gt
	if gt != 0 {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bn = cu
	X = aZ
	Q = a0
	bo = cv
	goto B
cL:
	gB = Fn4941(m, l0, a1, c+60)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aW
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	if gB == 1 {
		goto cQ
	}
	if gB != 0 {
		e = gA
		f = p
		g = gz
		h = o
		i = 0
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	al = j2
	fJ = aW
	ck = 1
	goto P
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bE = c
	goto n
aV:
	j4 = m.Env.PyList_Append(m, a2, bq)
	a = m.M
	if j4 != -1 {
		O = aW
		goto aK
	}
	goto cx
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	ck = 0
	goto P
a7:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[92])))
	g3 = m.Env.X_PyObject_GC_New(m, kc)
	a = m.M
	if g3 != 0 {
		bt = g3
		goto a8
	}
	cz = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		ay = c
		az = cz
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		ay = c
		az = cz
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ay = c
	az = cz
	goto e
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, a0, hS, cQ, bL, bM, cR, bN, cS, bO, cT, bP, cU, bQ, cV int32
	var bR, cW, hT, hU, cX, a1, cY, a2, cZ, hV, c0, hW, c1, a3, c2, hX int32
	var c3, hY, c4, a4, c5, hZ, a5, c6, a6, h0, bS, h1, r, a7, c7, c8 int32
	var a8, c9, da, db, a9, dc, dd, de, df, ba, dg, bT, bU, bV, bW, bX int32
	var dh, bY, di, bb, dj, bZ, h2, dk, h3, dl, b0, h4, dm, h5, dn, b1 int32
	var h6, bc, do, aj, h7, dp, dq, h8, h9, ia, ak, c, al, am, bd, ib int32
	var dr, ds, ic, b2, id, an, dt, du, ie, ig, ih, dv, y, ii, ij, b3 int32
	var b4, dw, dx, dy, dz, ac, ao, dA, dB, s, dC, dD, dE, dF, ik, il int32
	var im, in, dG, dH, ad, dI, dJ, dK, io, ip, n, iq, dL, be, ir, is int32
	var it, dM, dN, I, dO, iu, iv, iw, dP, ap, aq, ar, dQ, as, dR, dS int32
	var ix, iy, b5, b6, dT, dU, dV, dW, dX, dY, b7, at, au, dZ, d0, d1 int32
	var d2, d3, d4, d5, iz, iA, iB, iC, d6, d7, j, d8, d9, ea, eb, iD int32
	var b8, iE, av, ec, ed, iF, iG, iH, ee, z, iI, iJ, b9, ca, ef, eg int32
	var eh, ei, ej, L, ek, ae, iK, N, el, af, em, en, eo, ep, eq, er int32
	var es, et, eu, ag, aw, iL, bf, cb, ev, A, o, iM, cc, O, iN, ew int32
	var cd, ex, ce, ey, iO, cf, B, C, ez, iP, cg, iQ, ax, eA, eB, iR int32
	var iS, iT, eC, t, iU, eD, iV, eE, iW, iX, D, bg, eF, iY, iZ, ay int32
	var az, eG, eH, ch, ci, eI, eJ, u, k, bh, bi, i0, P, eK, aA, eL int32
	var eM, eN, eO, eP, eQ, eR, bj, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, J, e4, aB, e5, aC, e6, d, v, e7, i1, cj, i2, aD int32
	var e8, e9, i3, i4, i5, fa, e, i6, i7, i8, i9, fb, ja, fc, ck, fd int32
	var fe, cl, ff, jb, fg, cm, fh, jc, aE, fi, cn, co, fj, jd, fk, cp int32
	var ah, je, jf, jg, bk, cq, fl, cr, fm, jh, fn, cs, fo, ji, fp, aF int32
	var ct, jj, bl, fq, fr, jk, jl, bm, fs, ft, fu, fv, fw, fx, bn, fy int32
	var p, fz, fA, jm, fB, l, fC, q, fD, fE, fF, fG, aG, fH, fI, fJ int32
	var fK, w, E, x, fL, fM, fN, jn, cu, jo, aH, fO, fP, jp, jq, jr int32
	var fQ, F, js, fR, jt, fS, ju, jv, f, bo, fT, fU, fV, fW, jw, cv int32
	var jx, aI, fX, fY, jy, jz, jA, fZ, G, jB, f0, jC, f1, jD, jE, H int32
	var f2, f3, f4, f5, jF, jG, cw, cx, f6, f7, f8, f9, ga, ai, Q, gb int32
	var jH, R, gc, aJ, gd, ge, gf, gg, gh, gi, gj, gk, gl, jI, jJ, aK int32
	var gm, gn, gp, gq, gr, gs, aL, jK, gt, gu, cy, aM, cz, cA, cB, cC int32
	var cD, cE, bp, bq, br, bs, bt, bu, bv, bw, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, bx, gF, gG, gH, gI, gJ, gK, aN, gL, gM, gN, cF int32
	var gO, gP, gQ, gR, gS, gT, gU, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, S, T, U, V, W, X, Y, Z, aa, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var g, h, ho, K, i, ab, hp, hq, by, hr, hs, bz, ht, hu, bA, hv int32
	var hw, bB, hx, hy, bC, hz, hA, bD, hB, hC, hD, bE, jL, jM, jN, bF int32
	var hE, hF, bG, hG, hH, bH, hI, hJ, bI, hK, hL, bJ, hM, hN, bK, hO int32
	var hP, hQ, aY, aZ int32
	var cP, jO, jP, jQ int64
	_, _, _, _ = h7, ia, jl, jN
	hR = m.G0
	b = hR - 128
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	a0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hS
	jO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jQ
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto o
	}
	if bL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 67562
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 26280
	h7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto be
	}
	dp = aj + 7019
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 2 {
		goto bg
	}
	dq = 6
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	h8 = m.G26
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aj+98397, b)
	a = m.M
i:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG == 0 {
		goto p
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hG {
		goto p
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hH
	if hH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH == 0 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hI {
		goto q
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hJ
	if hJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bI == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hK {
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hL
	if hL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bJ == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hM {
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hN
	if hN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bK == 0 {
		goto t
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hO {
		goto t
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hP
	if hP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	hQ = m.G1
	Fn7156(m, hQ+67548, 58, hQ+1972)
	a = m.M
	aY = 0
	aZ = b
j:
	m.G0 = aZ + 128
	return aY
o:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF == 0 {
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE + 67562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE + 26280
	jL = m.G26
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bE+98397, b+32)
	a = m.M
	goto o
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bi:
	ds = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[97])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[98])))
	id = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b2, id)
	a = m.M
	if an == 0 {
		goto bj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		y = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	y = an
aj:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ij = m.G32
	if ii == ij {
		goto bk
	}
	ac = 0
	ao = y
	dA = b + 68
	dB = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	s = Fn7183(m, ao, dA, dB)
	a = m.M
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	if s != 0 {
		goto bm
	}
	g = 66
	h = c
a:
	ho = m.G1
	Fn7156(m, ho+67548, g, ho+1972)
	a = m.M
	K = 0
	i = b
	ab = h
k:
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	by = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if by == 0 {
		goto v
	}
	hr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hr {
		goto v
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hs
	if hs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if bz == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto w
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if bA == 0 {
		goto x
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hv {
		goto x
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hw
	if hw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if bB == 0 {
		goto y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hx {
		goto y
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hy
	if hy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bC == 0 {
		goto z
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hz {
		goto z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hA
	if hA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if bD == 0 {
		aY = K
		aZ = i
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hB {
		aY = K
		aZ = i
		goto j
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hC
	if hC != 0 {
		aY = K
		aZ = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aY = K
	aZ = i
	goto j
ab:
	r = 0
	switch l2 + -2 {
	case 0:
		bT = r
		bU = r
		bV = r
		bW = r
		goto am
	case 1:
		dd = r
		de = r
		df = r
		goto an
	case 2:
		da = r
		db = r
		goto ao
	case 3:
		c8 = r
		goto ap
	case 4:
		goto bn
	default:
		goto bd
	}
ac:
	hT = m.G1
	hU = Fn7203(m, l3, l1+l2<<2, b+64, b+96, l2, bL, hT+67562)
	a = m.M
	if hU < 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		a2 = cX
		goto bo
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = a1
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cZ != 0 {
		a3 = cZ
		goto bq
	}
	hV = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < c0 {
		goto br
	}
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(hW))) = c0 + 1
br:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	a3 = c1
bq:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c2 != 0 {
		a4 = c2
		goto bs
	}
	hX = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < c3 {
		goto bt
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = c3 + 1
bt:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	a4 = c4
bs:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != 0 {
		a6 = c5
		goto bu
	}
	hZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[99])))
	c6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c6 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = a5
bu:
	if 1 < uint32(l2) {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if h0 == 0 {
		hD = l2
		goto ai
	}
	bS = l2 + 1
	if bS == 2 {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+96+bS<<2)))
	if h1 == 0 {
		hD = bS
		goto ai
	}
	ak = a2
	c = a3
	al = a6
	am = a4
	goto c
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cW {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cW + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	goto ac
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	goto ad
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	goto ae
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	goto af
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	goto ag
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cR + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	goto ah
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dh + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < di {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = di + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	if bT != 0 {
		bZ = bT
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bZ = bb
bE:
	if bU != 0 {
		b0 = bU
		goto bG
	}
	h2 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < dk {
		goto bH
	}
	h3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h3))) = dk + 1
bH:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	b0 = dl
bG:
	if bW != 0 {
		b1 = bW
		goto bI
	}
	h4 = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < dm {
		goto bJ
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = dm + 1
bJ:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	b1 = dn
bI:
	if bV != 0 {
		ak = bZ
		c = b0
		al = bV
		am = b1
		goto c
	}
	h6 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[99])))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = do + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	ak = bZ
	c = b0
	al = bc
	am = b1
	goto c
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bT = ba
	bU = dd
	bV = de
	bW = df
	goto am
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dc {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dc + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	dd = a9
	de = da
	df = db
	goto an
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	da = c8
	db = a8
	goto ao
bn:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	c8 = a7
	goto ap
be:
	dp = aj + 7679
	goto bf
bg:
	dq = 2
	goto bh
bj:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	ie = m.G8
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, du, ig)
	a = m.M
	if ih != 0 {
		goto bP
	}
	g = 66
	h = c
	goto a
aq:
	dv = Fn7158(m, b2)
	a = m.M
	if dv != 0 {
		y = dv
		goto aj
	}
	g = 66
	h = c
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dw + 1
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dx + 1
bR:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	ac = b4
	ao = b3
	dA = b + 64
	dB = 2
	goto bl
bm:
	ik = m.G33
	if s == ik {
		goto as
	}
	il = m.G34
	if s == il {
		goto as
	}
	im = m.G5
	if s != im {
		goto bS
	}
as:
	in = m.G33
	dI = base.B2i32(s == in)
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if dI == 0 {
		goto bU
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[100])))
	n = Fn7153(m, ip)
	a = m.M
	if n != 0 {
		goto bV
	}
	g = 67
	h = c
	goto a
au:
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
	g = hm
	h = hn
	goto a
l:
	if Y == 0 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto A
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g8
	if g8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hb {
		goto C
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hc
	if hc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	if Z == 0 {
		goto D
	}
	hd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hd {
		goto D
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = he
	if he != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if aa == 0 {
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hf {
		goto E
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hg
	if hg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto F
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if T == 0 {
		g = V
		h = W
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		g = V
		h = W
		goto a
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		g = V
		h = W
		goto a
	}
	hl = T
	hm = V
	hn = W
	goto au
G:
	S = cL
	T = cM
	U = cG
	V = cH
	W = cI
	X = cN
	Y = cJ
	Z = cK
	aa = cO
	goto l
av:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	cG = gX
	cH = gY
	cI = gZ
	cJ = g0
	cK = g1
	cL = g2
	cM = g4
	cN = g5
	cO = g6
	goto G
aw:
	if aU == 0 {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gV {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gW
	if gW != 0 {
		S = aT
		T = aV
		U = aO
		V = aP
		W = aQ
		X = aW
		Y = aR
		Z = aS
		aa = aX
		goto l
	}
	gX = aO
	gY = aP
	gZ = aQ
	g0 = aR
	g1 = aS
	g2 = aT
	g3 = aU
	g4 = aV
	g5 = aW
	g6 = aX
	goto av
ax:
	if aN == 0 {
		goto H
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gT {
		goto H
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	aO = cF
	aP = gL
	aQ = gM
	aR = gN
	aS = cF
	aT = gO
	aU = gP
	aV = gQ
	aW = gR
	aX = gS
	goto aw
bS:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bT
	}
	ad = 0
	aN = s
	gL = 66
	gM = c
	gN = ad
	cF = ad
	gO = ad
	gP = dG
	gQ = ad
	gR = ad
	gS = ad
	goto ax
ay:
	if d8 == 0 {
		goto bW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d9 <= 1073741823 {
		goto bX
	}
	A = c
I:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(o)+92))
	cc = iM
bY:
	O = *(*int32)(unsafe.Add(a, uint32(cc)))
	if O == 0 {
		goto bZ
	}
	iN = m.G5
	if O != iN {
		goto b0
	}
bZ:
	ew = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ew != 0 {
		cc = ew
		goto bY
	}
	cd = 0
	cf = cd
	B = cd
	C = cd
b1:
	ez = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[97])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[101])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cg, iQ)
	a = m.M
	if ax == 0 {
		goto b2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eA {
		t = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eA + 1
	t = ax
az:
	iU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[102])))
	iV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eE == 0 {
		goto b3
	}
	iW = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, t, eD)
	a = m.M
	D = iW
b4:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if D == 0 {
		goto b5
	}
	if 1073741823 < bg {
		goto aA
	}
	eF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	iY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iZ = m.G32
	if iY == iZ {
		goto b6
	}
	u = D
	k = 0
	bh = b + 64 | 4
	bi = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	i0 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[103])))
	if P == 0 {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eK + 1
b8:
	aA = m.Env.PyObject_Vectorcall(m, u, bh, bi, P)
	a = m.M
	if k == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto aB
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	if aA == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = cf
	if bj == 0 {
		goto L
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	if C == 0 {
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto M
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eV
	if eV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if B != 0 {
		goto b9
	}
	K = aA
	i = b
	ab = A
	goto k
ca:
	d7 = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	j = 0
	if d7 == j {
		gX = j
		gY = aq
		gZ = c
		g0 = ar
		g1 = j
		g2 = j
		g3 = n
		g4 = j
		g5 = j
		g6 = j
		goto av
	}
	S = j
	T = j
	U = j
	V = aq
	W = c
	X = j
	Y = ar
	Z = j
	aa = j
	goto l
bU:
	iz = m.G33
	if c == iz {
		goto aD
	}
	iA = m.G34
	if c == iA {
		goto aD
	}
	iB = m.G5
	if c != iB {
		goto cb
	}
aD:
	iC = m.G33
	d8 = base.B2i32(c == iC)
	goto ay
bV:
	iq = m.G1
	dL = 69
	be = m.Env.PyObject_Repr(m, bd)
	a = m.M
	if be != 0 {
		goto cc
	}
	aq = dL
	ar = 0
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dQ <= 1073741823 {
		goto ca
	}
	as = 0
	S = as
	T = as
	U = 0
	V = aq
	W = c
	X = as
	Y = ar
	Z = as
	aa = as
	goto l
cd:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	ix = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iy = m.G32
	if ix == iy {
		goto ce
	}
	dX = -2147483647
	dY = b + 124
	b7 = 0
	at = n
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	au = Fn7183(m, at, dY, dX)
	a = m.M
	Fn7144(m, b7)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dZ {
		goto aG
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0
	if d0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto aH
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aH:
	if au != 0 {
		goto cg
	}
	g = 67
	h = c
	goto a
cc:
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[104])))
	is = *(*int32)(unsafe.Add(a, uint32(be)+4))
	it = m.G15
	if is == it {
		I = be
		goto ch
	}
	dM = 0
	dN = Fn7214(m, be, ir)
	a = m.M
	if dN == dM {
		aq = dL
		ar = dM
		goto aE
	}
	I = dN
ch:
	dO = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	iw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = Fn7215(m, b+64, iw+89, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ap != 0 {
		goto cd
	}
	aq = 68
	ar = I
	goto aE
ce:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dT + 1
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dU + 1
cj:
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dV {
		goto aI
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dW
	if dW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	dX = 2
	dY = b + 120
	b7 = b6
	at = b5
	goto cf
cg:
	Fn7216(m, au, 0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(d3 <= 1073741823) {
		g = 67
		h = c
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	d5 = 67
	if d4 == 0 {
		hl = au
		hm = d5
		hn = c
		goto au
	}
	g = d5
	h = c
	goto a
cb:
	d6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= d6 {
		d8 = d6
		goto ay
	}
	g = 71
	h = c
	goto a
aJ:
	if 1073741823 < cb {
		A = bf
		goto I
	}
	ev = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		A = bf
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = bf
	goto I
bW:
	eb = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[97])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[107])))
	iE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b8, iE)
	a = m.M
	if av == 0 {
		goto ck
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ec {
		z = av
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ec + 1
	z = av
aK:
	iI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iJ = m.G32
	if iI == iJ {
		goto cl
	}
	ej = b + 64 | 4
	L = 0
	ek = -2147483648
	ae = z
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	iK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[108])))
	if N == 0 {
		et = L
		eu = ae
		goto cn
	}
	el = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < el {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = el + 1
co:
	af = m.Env.PyObject_Vectorcall(m, ae, ej, ek, N)
	a = m.M
	if L == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	if af != 0 {
		goto cp
	}
	es = 0
	et = es
	eu = es
cn:
	ag = 0
	aO = et
	aP = 71
	aQ = c
	aR = ag
	aS = ag
	aT = ag
	aU = eu
	aV = ag
	aW = ag
	aX = ag
	goto aw
bX:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	bf = c
	cb = ea
	goto aJ
ck:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aN
	}
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ed, iG)
	a = m.M
	if iH != 0 {
		goto cq
	}
	g = 71
	h = c
	goto a
aN:
	ee = Fn7158(m, b8)
	a = m.M
	if ee != 0 {
		z = ee
		goto aK
	}
	g = 71
	h = c
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cl:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ef {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ef + 1
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eg + 1
cs:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	ej = b + 64
	L = ca
	ek = 1
	ae = b9
	goto cm
cp:
	aw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw + 1
	if aw == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw
	if aw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = af
	cb = iL
	goto aJ
b0:
	ex = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ex {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ex + 1
ct:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ey {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ey + 1
cu:
	iO = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	cf = O
	B = iO
	C = ce
	goto b1
b:
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if J != 0 {
		goto cv
	}
	e4 = 0
	d = e4
	v = e4
P:
	e7 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[97])))
	cj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[109])))
	i2 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, cj, i2)
	a = m.M
	if aD == 0 {
		goto cw
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e8 {
		e = aD
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8 + 1
	e = aD
aP:
	if d == e {
		bl = 1
		goto m
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto Q
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i8&64 == 0 {
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if -1 < fb {
		goto aQ
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ja&64 == 0 {
		goto aQ
	}
	fc = 1
	if d == e {
		aE = fc
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ck == 0 {
		goto cx
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if fe < 1 {
		aE = fd
		goto d
	}
	cl = ck + 16
	ff = fe
cy:
	jb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if jb == e {
		goto cz
	}
	fg = ff + -1
	if fg == 0 {
		aE = fd
		goto d
	}
	cl = cl + 4
	ff = fg
	goto cy
b2:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto cA
	}
	iR = m.G8
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eB, iS)
	a = m.M
	if iT == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eC = Fn7158(m, cg)
	a = m.M
	if eC == 0 {
		goto b
	}
	t = eC
	goto az
b3:
	iX = m.Env.PyObject_GetAttr(m, t, eD)
	a = m.M
	D = iX
	goto b4
aR:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto b
b5:
	if 1073741823 < bg {
		goto b
	}
	e2 = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto b
	}
	e3 = t
	goto aR
b6:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eG + 1
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH + 1
cC:
	ch = 1
	ci = b + 64
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = ay
	k = az
	bh = ci
	bi = ch
	goto J
b7:
	if k == 0 {
		goto R
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto R
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		goto b
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 == 0 {
		e3 = u
		goto aR
	}
	goto b
b9:
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(eW <= 1073741823) {
		K = aA
		i = b
		ab = A
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		K = aA
		i = b
		ab = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	K = aA
	i = b
	ab = A
	goto k
cv:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5 + 1
cD:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aC == 0 {
		d = aB
		v = 0
		goto P
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		d = aB
		v = aC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e6 + 1
	d = aB
	v = aC
	goto P
aS:
	gE = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = cf
	if bx == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gJ {
		goto U
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gK
	if gK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	aN = gv
	gL = gw
	gM = A
	gN = gx
	cF = gy
	gO = gz
	gP = gA
	gQ = gB
	gR = gC
	gS = gD
	goto ax
n:
	gv = bp
	gw = bq
	gx = br
	gy = bs
	gz = 0
	gA = bt
	gB = bu
	gC = bv
	gD = bw
	goto aS
V:
	cE = 0
	bp = cz
	bq = cA
	br = cB
	bs = cE
	bt = cC
	bu = cD
	bv = cE
	bw = cE
	goto n
aT:
	cz = d
	cA = 74
	cB = J
	cC = v
	cD = 0
	goto V
cw:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cE
	}
	i3 = m.G8
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, e9, i4)
	a = m.M
	if i5 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fa = Fn7158(m, cj)
	a = m.M
	if fa == 0 {
		goto aT
	}
	e = fa
	goto aP
m:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	if J == 0 {
		goto aV
	}
	jk = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if jk == v {
		goto aV
	}
	jl = m.Env.PyException_SetTraceback(m, J, v)
	a = m.M
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = J
	if bm == 0 {
		goto W
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto W
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto X
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if v == 0 {
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fw {
		goto Y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fx
	if fx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if bl != 0 {
		goto cF
	}
	bn = 0
	cz = bn
	cA = 73
	cB = bn
	cC = bn
	cD = bn
	goto V
Q:
	jj = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bl = jj
	goto m
aQ:
	if fb&67108864 == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cn {
		goto cG
	}
	ct = 0
aW:
	bl = ct
	goto m
aX:
	bl = fi
	goto m
d:
	fi = aE
	goto aX
cx:
	cm = d
cH:
	if cm == 0 {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fh != e {
		cm = fh
		goto cH
	}
	aE = fc
	goto d
cz:
	fi = 1
	goto aX
cI:
	jc = m.G30
	aE = base.B2i32(e == jc)
	goto d
cG:
	co = e + 16
	fj = cn
cJ:
	jd = *(*int32)(unsafe.Add(a, uint32(co)))
	if d == jd {
		goto cK
	}
	fk = fj + -1
	if fk != 0 {
		co = co + 4
		fj = fk
		goto cJ
	}
	cp = 0
cL:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16+cp<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+84))
	if -1 < jf {
		goto e
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if jg&64 == 0 {
		goto e
	}
	bk = 1
	if d == ah {
		aF = bk
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cq == 0 {
		goto cM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if fl < 1 {
		goto e
	}
	cr = cq + 16
	fm = fl
cN:
	jh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if jh == ah {
		aF = bk
		goto f
	}
	fn = fm + -1
	if fn == 0 {
		goto e
	}
	cr = cr + 4
	fm = fn
	goto cN
cK:
	ct = 1
	goto aW
f:
	ct = aF
	goto aW
cO:
	aF = 0
	goto f
e:
	fp = cp + 1
	if fp != cn {
		cp = fp
		goto cL
	}
	goto cO
cM:
	cs = d
cP:
	if cs == 0 {
		goto cQ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if fo != ah {
		cs = fo
		goto cP
	}
	aF = bk
	goto f
cQ:
	ji = m.G30
	if ah == ji {
		aF = bk
		goto f
	}
	goto e
cF:
	fy = m.G1
	Fn7156(m, fy+67548, 73, fy+1972)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)+88))
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = fz
	if p != 0 {
		goto cR
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)+92))
	jm = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	w = fz
	E = jm
	x = fB
g:
	if E == 0 {
		goto Z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fL {
		goto Z
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fM
	if fM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	fN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[97])))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[110])))
	jo = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cu, jo)
	a = m.M
	if aH == 0 {
		goto cS
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		F = aH
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fO + 1
	F = aH
aY:
	js = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[111])))
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fS == 0 {
		goto cT
	}
	ju = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, F, fR)
	a = m.M
	f = ju
cU:
	if f != 0 {
		goto cV
	}
	bo = 0
	gv = w
	gw = 75
	gx = p
	gy = bo
	gz = F
	gA = x
	gB = bo
	gC = bo
	gD = bo
	goto aS
cR:
	l = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fC + 1
cW:
	q = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if q == 0 {
		goto aZ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fD + 1
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fE + 1
cX:
	fF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fF + 1
cY:
	fG = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
	fH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fH {
		goto a0
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fI
	if fI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if q == 0 {
		w = 0
		E = aG
		x = l
		goto g
	}
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		w = q
		E = aG
		x = l
		goto g
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		w = q
		E = aG
		x = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = q
	E = aG
	x = l
	goto g
a0:
	if q != 0 {
		goto cZ
	}
	w = 0
	E = aG
	x = l
	goto g
h:
	cz = w
	cA = 75
	cB = p
	cC = x
	cD = aM
	goto V
a1:
	aM = 0
	goto h
cS:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto c0
	}
	jp = m.G8
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fP, jq)
	a = m.M
	if jr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fQ = Fn7158(m, cu)
	a = m.M
	if fQ == 0 {
		goto a1
	}
	F = fQ
	goto aY
cT:
	jv = m.Env.PyObject_GetAttr(m, F, fR)
	a = m.M
	f = jv
	goto cU
cV:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a2:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fV + 1
c1:
	fW = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[97])))
	cv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[112])))
	jx = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cv, jx)
	a = m.M
	if aI == 0 {
		goto c2
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fX {
		G = aI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fX + 1
	G = aI
a3:
	jB = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[113])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if f1 == 0 {
		goto c3
	}
	jD = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, G, f0)
	a = m.M
	H = jD
c4:
	f2 = 76
	if H != 0 {
		goto c5
	}
	f3 = 0
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = f3
	bv = G
	bw = f3
	goto n
a4:
	cy = 0
	bp = w
	bq = 76
	br = p
	bs = f
	bt = x
	bu = cy
	bv = cy
	bw = cy
	goto n
c2:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto c6
	}
	jy = m.G8
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fY, jz)
	a = m.M
	if jA == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fZ = Fn7158(m, cv)
	a = m.M
	if fZ == 0 {
		goto a4
	}
	G = fZ
	goto a3
c3:
	jE = m.Env.PyObject_GetAttr(m, G, f0)
	a = m.M
	H = jE
	goto c4
c5:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jG = m.G32
	if jF == jG {
		goto c7
	}
	ga = -2147483648
	ai = H
	Q = 0
	gb = b + 68
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	jH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[114])))
	if R == 0 {
		gk = ai
		gl = Q
		goto c9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gc + 1
da:
	aJ = m.Env.PyObject_Vectorcall(m, ai, gb, ga, R)
	a = m.M
	if Q == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto a7
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	if aJ != 0 {
		goto db
	}
	gj = 0
	gk = gj
	gl = gj
c9:
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = gk
	bv = 0
	bw = gl
	goto n
c7:
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
dc:
	f7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f7 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f7 + 1
dd:
	f8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a8:
	ga = 1
	ai = cw
	Q = cx
	gb = b + 64
	goto c8
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = m.Env.PyObject_VectorcallMethod(m, jJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto a9
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gp {
		goto ba
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gq
	if gq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto bb
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bb:
	aL = 0
	if aK == aL {
		aM = aL
		goto h
	}
	jK = m.G5
	Fn7216(m, aK, jK)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gt {
		aM = aL
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gu
	if gu != 0 {
		aM = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aM = aL
	goto h
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dS, b, bk, aX, aY, bl, aZ, bm, a0, bn, a1, dT, dU, bo, dV int32
	var bp, dW, bq, aB, dX, a2, dY, aC, br, a3, a4, bs, a5, bt, dZ, bu int32
	var d0, bv, ao, d1, bw, bx, d2, d3, d4, Z, d5, by, bz, f, d6, bA int32
	var d7, d8, E, bB, d9, ea, eb, ec, bC, ed, ee, bD, aa, c, bE, bF int32
	var ef, bG, eg, eh, bH, ei, ej, ap, aq, bI, bJ, a6, a7, bK, bL, F int32
	var A, aD, aE, d, bM, bN, bO, bP, ek, el, bQ, em, bR, en, eo, ab int32
	var ep, bS, bT, bU, eq, a8, er, ar, bV, bW, es, et, eu, ev, ew, bX int32
	var e, ex, a9, bY, x, bZ, ey, b0, ez, b1, eA, eB, k, eC, eD, eE int32
	var b2, b3, eF, b4, eG, ba, aF, b5, B, eH, i, b6, b7, b8, b9, eI int32
	var ca, eJ, cb, eK, eL, g, eM, G, cc, eN, cd, eO, eP, eQ, eR, eS int32
	var aG, ce, cf, eT, aH, eU, cg, ch, ci, h, eV, cj, eW, eX, eY, ck int32
	var eZ, e0, cl, e1, e2, e3, cm, H, cn, co, cp, cq, cr, cs, e4, ct int32
	var e5, cu, e6, I, e7, bb, J, e8, cv, bc, cw, bd, cx, e9, K, l int32
	var j, fa, cy, fb, cz, fc, fd, y, fe, cA, ff, cB, fg, fh, cC, aI int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, as, fi, L, C, fj, cL, fk, fl int32
	var fm, fn, fo, be, cM, bf, cN, fp, cO, bg, cP, fq, fr, bh, fs, aJ int32
	var cQ, aK, cR, cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, aM, c1, c2 int32
	var c3, c4, c5, c6, ft, N, c7, c8, fu, fv, p, c9, da, fw, db, dc int32
	var fx, fy, aN, dd, bi, de, df, dg, fz, fA, dh, fB, di, fC, at, au int32
	var z, av, dj, O, P, Q, R, S, dk, dl, dm, dn, do, fD, fE, q int32
	var n, r, s, t, u, v, w, dp, dq, ac, ad, ae, af, ag, ah, ai int32
	var dr, ds, aw, ax, ay, aO, T, U, dt, du, dv, dw, dx, bj, aj, ak int32
	var al, am, an, dy, dz, V, W, X, Y, dA, dB, dC, dD, o, D, aP int32
	var dE, dF, aQ, dG, dH, aR, dI, dJ, dK, aS, fF, fG, fH, aT, dL, dM int32
	var aU, dN, dO, aV, dP, dQ, dR, az, aA int32
	var fI, fJ int64
	_, _, _ = d1, d4, fH
	aW = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bk = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	if l3 == aW {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto n
	}
	if aX == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 26280
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bw = ao + 7019
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 2 {
		goto ap
	}
	bx = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	d2 = m.G26
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ao+98397, b)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	dR = m.G1
	Fn7935(m, dR+78182, 472, dR+1860)
	a = m.M
	az = b
	aA = 0
g:
	m.G0 = az + 96
	return aA
n:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 26280
	fF = m.G26
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aS+98397, b+32)
	a = m.M
	goto n
d:
	d5 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto ar
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	E = d7
as:
	if E != 0 {
		goto at
	}
	bB = m.G1
	Fn7935(m, bB+78182, 473, bB+1860)
	a = m.M
	o = b
	D = 0
h:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if aP == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aQ == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aR == 0 {
		az = o
		aA = D
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		az = o
		aA = D
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		az = o
		aA = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = o
	aA = D
	goto g
K:
	switch l2 + -2 {
	case 0:
		a3 = aW
		goto P
	case 1:
		goto au
	default:
		goto am
	}
L:
	a1 = 0
	dT = m.G1
	dU = Fn8095(m, l3, l1+l2<<2, b+64, a1, b+80, l2, aX, dT+78281, a1)
	a = m.M
	if dU < a1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo != 0 {
		aB = bo
		goto av
	}
	dV = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bp {
		goto aw
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp + 1
aw:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	aB = bq
av:
	if 1 < uint32(l2) {
		Z = aB
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dX == 0 {
		dK = l2
		goto O
	}
	a2 = l2 + 1
	if a2 == 2 {
		Z = aB
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+80+a2<<2)))
	if dY == 0 {
		dK = a2
		goto O
	}
	Z = aB
	goto d
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto M
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto N
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	if a3 != 0 {
		Z = a3
		goto d
	}
	dZ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bu {
		goto aC
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	Z = bv
	goto d
au:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	a3 = aC
	goto P
an:
	bw = ao + 7679
	goto ao
ap:
	bx = 2
	goto aq
ar:
	d8 = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	E = d8
	goto as
at:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[119])))
	eb = m.Env.PyObject_GetOptionalAttr(m, E, ea, b+64)
	a = m.M
	if eb != 0 {
		goto aE
	}
	ec = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bC {
		goto aF
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bC + 1
aF:
	ee = m.G5
	c = ee
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	ef = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bG {
		goto aH
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bG + 1
aH:
	eh = m.G5
	if c != eh {
		goto aI
	}
	N = 0
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + 1
aJ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fw = m.G5
	db = 488
	if p == 0 {
		O = fw
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto s
	}
	bi = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		df = bi
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto s
	}
	df = de
aL:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	fz = m.G5
	if aN == 0 {
		O = fz
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	fA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < dh {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fB = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = di
	if di != 0 {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fC = m.G5
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	at = b
	au = c
	z = aN
	av = N
t:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if dj <= 1073741823 {
		goto aM
	}
	aj = z
	ak = at
	al = au
	am = z
	an = av
u:
	dy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dy {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dz
	if dz != 0 {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = aj
	W = ak
	X = am
	Y = an
v:
	if V == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if Y == 0 {
		o = W
		D = X
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		o = W
		D = X
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dD
	if dD != 0 {
		o = W
		D = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = W
	D = X
	goto h
i:
	if T == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	dx = m.G1
	Fn7935(m, dx+78182, aO, dx+1860)
	a = m.M
	bj = 0
	if ax == bj {
		V = aw
		W = b
		X = bj
		Y = ay
		goto v
	}
	aj = aw
	ak = b
	al = ax
	am = bj
	an = ay
	goto u
j:
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aw = ac
	ax = ad
	ay = ae
	aO = af
	T = ag
	U = ah
	goto i
a:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if w == 0 {
		aw = q
		ax = r
		ay = s
		aO = t
		T = u
		U = v
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	ai = w
	goto j
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 0 {
		c = bD
		goto aG
	}
	aa = 0
	q = aa
	n = E
	r = aa
	s = aa
	t = 473
	u = aa
	v = aa
	w = aa
	goto a
U:
	fD = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, fD, dl)
	a = m.M
	fE = m.G5
	q = fE
	n = i
	r = c
	s = d
	t = G
	u = dm
	v = dn
	w = e
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
	aj = z
	ak = at
	al = au
	am = z
	an = av
	goto u
b:
	dk = m.G1
	Fn7935(m, dk+78182, P, dk+1860)
	a = m.M
	aj = O
	ak = Q
	al = R
	am = 0
	an = S
	goto u
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G32
	if ei == ej {
		goto aO
	}
	F = c
	A = 0
	aD = b + 68
	aE = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	d = Fn7923(m, F, aD, aE)
	a = m.M
	if A == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ek = m.G5
	if d != 0 {
		goto aP
	}
	O = ek
	P = 476
	Q = b
	R = c
	S = 0
	goto b
aO:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aR:
	a6 = 3
	a7 = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = ap
	A = aq
	aD = a7
	aE = a6
	goto z
aP:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aS
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	ab = en
aT:
	ep = m.G5
	if ab != 0 {
		goto aU
	}
	O = ep
	P = 477
	Q = b
	R = c
	S = d
	goto b
aS:
	eo = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	ab = eo
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	if d == ab {
		N = d
		goto R
	}
	bU = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	er = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a8, er)
	a = m.M
	if ar == 0 {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bV {
		e = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV + 1
	e = ar
X:
	ex = m.G5
	a9 = 480
	bY = 0
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto aW
	}
	ac = ex
	ad = c
	ae = d
	af = a9
	ag = 0
	ah = bY
	ai = e
	goto j
aV:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Y
	}
	es = m.G8
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.G5
	ev = m.Env.PyErr_GivenExceptionMatches(m, bW, et)
	a = m.M
	if ev != 0 {
		goto aX
	}
	O = eu
	P = 480
	Q = b
	R = c
	S = d
	goto b
Y:
	ew = m.G5
	bX = Fn7933(m, a8)
	a = m.M
	if bX != 0 {
		e = bX
		goto X
	}
	O = ew
	P = 480
	Q = b
	R = c
	S = d
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[123])))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b1 == 0 {
		goto aZ
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	k = eA
a0:
	eC = m.G5
	if k == 0 {
		ac = eC
		ad = c
		ae = d
		af = a9
		ag = x
		ah = bY
		ai = e
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G16
	if eD != eE {
		goto a1
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b2 <= 1073741823 {
		goto a2
	}
	B = k
B:
	eH = m.G5
	i = m.Env.PyNumber_Add(m, x, B)
	a = m.M
	if i == 0 {
		ac = eH
		ad = c
		ae = d
		af = a9
		ag = x
		ah = B
		ai = e
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	eI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[124])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cb == 0 {
		goto a3
	}
	eK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	g = eK
a4:
	eM = m.G5
	G = 480
	if g != 0 {
		goto a5
	}
	cc = 0
	q = eM
	n = i
	r = c
	s = d
	t = G
	u = cc
	v = cc
	w = e
	goto a
aZ:
	eB = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	k = eB
	goto a0
ab:
	if 1073741823 < ba {
		B = aF
		goto B
	}
	b5 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		B = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aF
	goto B
a1:
	eF = m.G5
	b4 = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if b4 != 0 {
		goto a6
	}
	q = eF
	n = k
	r = c
	s = d
	t = 480
	u = x
	v = 0
	w = e
	goto a
a2:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	ba = b3
	aF = k
	goto ab
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = eG
	aF = b4
	goto ab
a3:
	eL = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	g = eL
	goto a4
a5:
	eN = m.G1
	cd = m.G5
	eO = m.G26
	if g == cd {
		dl = eN + 59359
		dm = cd
		dn = 0
		do = eO
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = m.G23
	if eP != eQ {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto a8
	}
	h = g
e:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cj == 0 {
		goto a9
	}
	eW = m.G1
	eX = m.G5
	eY = m.Env.Py_EnterRecursiveCall(m, eW+12836)
	a = m.M
	if eY == 0 {
		goto ba
	}
	q = eX
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ci
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eT = m.G23
	aH = Fn7923(m, eT, b+68, -2147483647)
	a = m.M
	eU = m.G5
	if aH != 0 {
		goto bb
	}
	q = eU
	n = i
	r = c
	s = d
	t = G
	u = g
	v = 0
	w = e
	goto a
a8:
	eS = m.G5
	aG = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aG == 0 {
		q = eS
		n = i
		r = c
		s = d
		t = G
		u = g
		v = 0
		w = e
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		h = aG
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == 0 {
		ci = aG
		goto ac
	}
	h = aG
	goto e
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		h = aH
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		h = aH
		goto e
	}
	ci = aH
	goto ac
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	e4 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ct {
		goto ah
	}
	e5 = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cu
	if cu != 0 {
		goto ah
	}
	e6 = m.G5
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ah:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bb = e7
bc:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bd
	}
	e8 = m.G5
	if J != e8 {
		goto be
	}
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cv != 0 {
		bb = cv
		goto bc
	}
	bc = 0
	K = bc
	l = bc
	j = bc
bf:
	fa = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[125])))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cz == 0 {
		goto bg
	}
	fc = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	y = fc
bh:
	if y == 0 {
		goto k
	}
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[125])))
	ff = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cB == 0 {
		goto bi
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, H, cA, y)
	a = m.M
	cC = fg
bj:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC < 0 {
		goto bk
	}
	if 1073741823 < aI {
		goto ai
	}
	cD = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if j == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if l == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto c
	}
bl:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	ft = m.G5
	if H != ft {
		at = b
		au = c
		z = H
		av = d
		goto t
	}
	N = d
	goto R
a9:
	e3 = m.G5
	cm = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if cm != 0 {
		H = cm
		goto ad
	}
	q = e3
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ba:
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		H = ck
		goto ad
	}
	eZ = m.G1
	e0 = m.G5
	cl = 0
	e1 = m.G28
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		q = e0
		n = i
		r = c
		s = d
		t = G
		u = cl
		v = h
		w = e
		goto a
	}
	dl = eZ + 47128
	dm = cl
	dn = h
	do = e1
	goto U
be:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx + 1
bn:
	e9 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	l = e9
	j = bd
	goto bf
bg:
	fd = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	y = fd
	goto bh
k:
	as = *(*int32)(unsafe.Add(a, uint32(I)+88))
	fi = m.G4
	if as == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fi)))
	if L != C {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	aK = as
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	if aL == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if l == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ == 0 {
		goto bl
	}
	goto c
bi:
	fh = m.Env.PyObject_SetAttr(m, H, cA, y)
	a = m.M
	cC = fh
	goto bj
bk:
	if 1073741823 < aI {
		goto k
	}
	cK = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto k
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = K
	if aM == 0 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	O = H
	P = 482
	Q = b
	R = c
	S = d
	goto b
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if cL&67108864 == 0 {
		goto bq
	}
	fk = Fn7942(m, L, C)
	a = m.M
	bh = fk
aj:
	if bh == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aJ = fs
ak:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cQ
	if aJ == cQ {
		goto E
	}
	aK = aJ
	goto bp
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto m
	}
	if -1 < cL {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fn&1073741824 == 0 {
		goto m
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fo&64 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if be == 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cM < 1 {
		goto l
	}
	bf = be + 16
	cN = cM
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fp == C {
		aJ = as
		goto ak
	}
	cO = cN + -1
	if cO == 0 {
		goto l
	}
	bf = bf + 4
	cN = cO
	goto bs
m:
	fr = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bh = fr
	goto aj
br:
	bg = L
bt:
	if bg == 0 {
		goto bu
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cP != C {
		bg = cP
		goto bt
	}
	aJ = as
	goto ak
bu:
	fq = m.G30
	bh = base.B2i32(C == fq)
	goto aj
}
func Fn11800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, gV, b, gW, bi, bj, ce, gX, gY, J, bk, cf, bl, cg, K, gZ int32
	var ch, ci, g0, g1, g2, cj, ck, bm, cl, bn, aK, af, L, aL, cm, g3 int32
	var bo, g4, ag, cn, co, g5, g6, g7, cp, v, g8, cq, g9, cr, ha, hb int32
	var w, cs, ct, hc, cu, hd, cv, he, hf, l, cw, cx, hg, hh, hi, hj int32
	var cy, cz, cA, cB, cC, bp, hk, hl, j, cD, cE, hm, bq, hn, ah, cF int32
	var cG, ho, hp, hq, cH, N, br, hr, hs, ht, aM, cI, cJ, cK, cL, cM int32
	var cN, c, cO, hu, bs, hv, ai, cP, cQ, hw, hx, hy, cR, x, hz, cS int32
	var hA, cT, hB, hC, y, cU, cV, hD, cW, hE, cX, hF, hG, n, bt, cY int32
	var cZ, hH, hI, hJ, hK, c0, c1, c2, c3, c4, hL, bu, c5, hM, hN, hO int32
	var hP, hQ, hR, c6, c7, c8, hS, c9, hT, bv, hU, aj, da, db, hV, hW int32
	var hX, dc, z, hY, hZ, bw, bx, dd, de, df, dg, ak, dh, O, di, dj int32
	var dk, dl, dm, dn, do, dp, h0, by, h1, al, dq, dr, h2, h3, h4, ds int32
	var o, dt, h5, bz, h6, am, du, dv, h7, h8, h9, dw, P, ia, ib, bA int32
	var bB, dx, dy, dz, dA, an, dB, Q, dC, i, dD, dE, dF, dG, dH, dI int32
	var aN, A, ic, bC, H, id, dJ, bD, dK, bE, dL, ie, dM, dN, ig, bF int32
	var ih, ao, dO, dP, ii, ij, ik, dQ, k, dR, il, bG, im, ap, dS, dT int32
	var in, io, ip, dU, R, iq, ir, bH, bI, dV, dW, dX, dY, aq, S, dZ int32
	var d0, is, it, aO, d1, d2, d3, d4, d5, d6, d7, d8, aP, d9, ea, eb int32
	var aQ, ec, ed, ee, aR, ef, eg, eh, ei, F, ej, ar, ek, as, el, q int32
	var g, em, iu, bJ, iv, at, en, eo, iw, ix, iy, ep, h, iz, iA, iB int32
	var iC, eq, iD, er, bK, es, bL, bM, et, eu, bN, ev, iE, au, ew, bO int32
	var bP, ex, iF, ey, bQ, T, iG, iH, iI, aS, bR, ez, bS, eA, iJ, eB int32
	var bT, eC, iK, eD, av, bU, iL, aT, eE, eF, iM, iN, aU, eG, eH, eI int32
	var eJ, eK, eL, bV, aV, eM, eN, eO, eP, aW, iO, aX, aY, eQ, eR, eS int32
	var eT, eU, eV, eW, iP, bW, iQ, aw, eX, eY, iR, iS, iT, eZ, B, iU int32
	var iV, ax, ay, e0, e1, bX, bY, e2, e3, G, I, aZ, a0, e4, a1, e5 int32
	var e6, e7, e8, e9, iW, bZ, iX, az, fa, fb, iY, iZ, i0, fc, r, fd int32
	var i1, b0, i2, aA, fe, ff, i3, i4, i5, fg, U, i6, i7, b1, b2, fh int32
	var fi, fj, fk, aB, V, fl, fm, a2, fn, fo, fp, fq, fr, fs, ft, fu int32
	var b3, fv, fw, fx, fy, i8, i9, ja, aC, aD, fz, aE, W, a3, fA, fB int32
	var fC, fD, fE, fF, fG, C, b4, jb, fH, fI, b5, fJ, aF, fK, b6, fL int32
	var D, E, b7, fM, jc, b8, jd, aG, fN, fO, je, jf, jg, fP, p, fQ int32
	var jh, b9, ji, aH, fR, fS, jj, jk, jl, fT, X, jm, jn, ca, cb, fU int32
	var fV, fW, fX, aI, Y, fY, fZ, a4, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, a5, f9, ga, gb, gc, gd, ge, Z, a6, a7, jo, jp, a8, gf, gg int32
	var gh, gi, gj, gk, cc, aa, gl, a9, gm, gn, gp, gq, gr, gs, ba, gt int32
	var gu, gv, bb, gw, gx, gy, bc, gz, gA, gB, bd, gC, gD, ab, be, bf int32
	var gE, gF, gG, bg, gH, gI, gJ, ac, ad, ae, gK, gL, gM, d, e, f int32
	var gN, s, t, u, gO, gP, gQ, gR, bh, gS, gT, gU, aJ int32
	var jq int64
	_, _, _ = g2, iN, jp
	cd = 0
	gV = m.G0
	b = gV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	gW = m.G1
	jq = *(*int64)(unsafe.Add(a, uint32(gW)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jq
	if l3 == cd {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi <= -1 {
		goto d
	}
	if bi == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 52172
	gZ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gZ
	if -1 < l2 {
		goto bg
	}
	ch = K + 7679
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if -1 < l2 {
		goto bi
	}
	ci = K + 26280
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
	g0 = m.G26
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, K+98397, b)
	a = m.M
d:
	gU = m.G1
	Fn11639(m, gU+52165, 651, gU+3007)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 64
	return aJ
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	cm = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[127])))
	bo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[128])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bo, g4)
	a = m.M
	if ag == aL {
		goto bk
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		v = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cn + 1
	v = ag
ag:
	g8 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[129])))
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if cr == 0 {
		goto bl
	}
	ha = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, v, cq)
	a = m.M
	w = ha
bm:
	if w != 0 {
		goto bn
	}
	ac = v
	ad = 0
	ae = 655
k:
	gK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gK <= 1073741823 {
		goto bo
	}
	d = ad
	e = 0
	f = ae
a:
	gN = m.G1
	Fn11639(m, gN+52165, f, gN+3007)
	a = m.M
	s = 0
	t = d
	u = e
b:
	if t == 0 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto l
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gP
	if gP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gQ {
		goto m
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gR
	if gR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh == 0 {
		aJ = s
		goto h
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		aJ = s
		goto h
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		aJ = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aJ = s
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	L = af
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
	af = aK
	goto i
bp:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cl {
		af = bm
		goto i
	}
	bn = cl
	aK = bm
	goto n
bq:
	if J == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
ad:
	switch l2 {
	case 0:
		goto br
	case 1:
		goto bp
	default:
		goto bf
	}
ae:
	gX = m.G1
	gY = Fn11735(m, l3, l1+l2<<2, b+32, b+28, l2, bi, gX+52172)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gY < 0 {
		goto bq
	}
	if J != 0 {
		L = J
		goto af
	}
	bk = m.G33
	cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cf < 1073741824 {
		bn = cf
		aK = bk
		goto n
	}
	af = bk
	goto i
be:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	goto ae
br:
	bl = m.G33
	cg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cg < 1073741824 {
		bn = cg
		aK = bl
		goto n
	}
	af = bl
	goto i
bg:
	ch = K + 7019
	goto bh
bi:
	ci = K + 99017
	goto bj
ah:
	gM = 0
	d = gM
	e = gM
	f = 655
	goto a
bk:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bt
	}
	g5 = m.G8
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, co, g6)
	a = m.M
	if g7 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cp = Fn11659(m, bo)
	a = m.M
	if cp == 0 {
		goto ah
	}
	v = cp
	goto ag
bl:
	hb = m.Env.PyObject_GetAttr(m, v, cq)
	a = m.M
	w = hb
	goto bm
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	hc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[130])))
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if cv == 0 {
		goto bu
	}
	he = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, w, cu)
	a = m.M
	l = he
bv:
	if l != 0 {
		goto bw
	}
	gG = 0
	bg = w
	gH = 655
bx:
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aj
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	d = gG
	e = 0
	f = gH
	goto a
bu:
	hf = m.Env.PyObject_GetAttr(m, w, cu)
	a = m.M
	l = hf
	goto bv
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	hg = m.G33
	if l == hg {
		goto al
	}
	hh = m.G34
	if l == hh {
		goto al
	}
	hi = m.G5
	if l != hi {
		goto by
	}
al:
	hj = m.G33
	cA = base.B2i32(l == hj)
bz:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if cA != 0 {
		goto bA
	}
	c = 0
o:
	cO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[127])))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[128])))
	hv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bs, hv)
	a = m.M
	if ai == 0 {
		goto bB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		x = ai
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP + 1
	x = ai
an:
	hz = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[129])))
	hA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cT == 0 {
		goto bC
	}
	hB = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, x, cS)
	a = m.M
	y = hB
bD:
	if y != 0 {
		goto bE
	}
	ac = x
	ad = c
	ae = 661
	goto k
by:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cy <= cz {
		cA = cz
		goto bz
	}
	ac = l
	ad = cy
	ae = 655
	goto k
ao:
	gG = j
	bg = j
	gH = 660
	goto bx
bA:
	bp = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[131])))
	j = Fn11632(m, hl, bp, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j == 0 {
		d = 0
		e = bp
		f = 656
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cD + 1
bF:
	cE = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[132])))
	hn = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bq, hn)
	a = m.M
	if ah == 0 {
		goto bG
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		N = ah
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF + 1
	N = ah
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	br = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	aM = m.Env.PyObject_VectorcallMethod(m, ht, b+32, int32(-2147483644), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	if aM != 0 {
		goto bH
	}
	d = j
	e = 0
	f = 657
	goto a
bG:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bI
	}
	ho = m.G8
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cG, hp)
	a = m.M
	if hq == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cH = Fn11659(m, bq)
	a = m.M
	if cH == 0 {
		goto ao
	}
	N = cH
	goto ap
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cM {
		c = j
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN
	if cN != 0 {
		c = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	c = j
	goto o
as:
	d = c
	e = 0
	f = 661
	goto a
bB:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bJ
	}
	hw = m.G8
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, cQ, hx)
	a = m.M
	if hy == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cR = Fn11659(m, bs)
	a = m.M
	if cR == 0 {
		goto as
	}
	x = cR
	goto an
bC:
	hC = m.Env.PyObject_GetAttr(m, x, cS)
	a = m.M
	y = hC
	goto bD
bE:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	hD = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[136])))
	hE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cX == 0 {
		goto bK
	}
	hF = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, y, cW)
	a = m.M
	n = hF
bL:
	bt = 0
	if n != 0 {
		goto bM
	}
	ab = y
	be = 661
	bf = bt
p:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	d = c
	e = bf
	f = be
	goto a
bK:
	hG = m.Env.PyObject_GetAttr(m, y, cW)
	a = m.M
	n = hG
	goto bL
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hH = m.G33
	if n == hH {
		goto aw
	}
	hI = m.G34
	if n == hI {
		goto aw
	}
	hJ = m.G5
	if n != hJ {
		goto bN
	}
aw:
	hK = m.G33
	c1 = base.B2i32(n == hK)
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ax
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if c1 == 0 {
		goto bP
	}
	c4 = 0
	hL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[137])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c5 {
		s = bu
		t = c
		u = c4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c5 + 1
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[137])))
	s = hN
	t = c
	u = c4
	goto b
bN:
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bO
	}
	ac = n
	ad = c
	ae = 661
	goto k
bP:
	hO = m.G33
	if L == hO {
		goto ay
	}
	hP = m.G34
	if L == hP {
		goto ay
	}
	hQ = m.G5
	if L != hQ {
		goto bQ
	}
ay:
	hR = m.G33
	c8 = base.B2i32(L == hR)
bR:
	hS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[127])))
	if c8 != 0 {
		goto bS
	}
	hT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[138])))
	hU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, c9, bv, hU)
	a = m.M
	if aj == 0 {
		goto bT
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		z = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	z = aj
az:
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hZ = m.G32
	if hY == hZ {
		goto bU
	}
	ak = z
	dh = b + 36
	O = 0
	di = -2147483648
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	dk = Fn11643(m, ak, dh, di)
	a = m.M
	if O == dj {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	dp = 0
	if dk != 0 {
		s = dk
		t = c
		u = dp
		goto b
	}
	d = c
	e = dp
	f = 665
	goto a
bQ:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto bR
	}
	d = c
	e = c6
	f = 664
	goto a
aB:
	d = c
	e = 0
	f = 665
	goto a
bS:
	h0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[139])))
	h1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, c9, by, h1)
	a = m.M
	if al == 0 {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dq {
		o = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + 1
	o = al
aC:
	dt = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[127])))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[140])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bz, h6)
	a = m.M
	if am == 0 {
		goto bX
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		P = am
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = du + 1
	P = am
aD:
	ia = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ib = m.G32
	if ia == ib {
		goto bY
	}
	an = o
	dB = b + 36
	Q = 0
	dC = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	i = Fn11643(m, an, dB, dC)
	a = m.M
	if Q == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto aF
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	if i == 0 {
		goto s
	}
	aN = b + 36
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bC = ic
b0:
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	if H == 0 {
		goto b1
	}
	id = m.G5
	if H != id {
		goto b2
	}
b1:
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dJ != 0 {
		bC = dJ
		goto b0
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	dM = bD
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[127])))
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[139])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bF, ih)
	a = m.M
	if ao == 0 {
		goto b4
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		k = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
	k = ao
aG:
	dR = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[127])))
	bG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[140])))
	im = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, il, bG, im)
	a = m.M
	if ap == 0 {
		goto b5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dS {
		R = ap
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS + 1
	R = ap
aH:
	iq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G32
	if iq == ir {
		goto b6
	}
	aq = k
	S = 0
	dZ = aN
	d0 = -2147483646
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = it
	aO = Fn11643(m, aq, dZ, d0)
	a = m.M
	if S == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	if aO == 0 {
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == eb {
		goto v
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto v
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == ee {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
j:
	eW = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[127])))
	bW = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[138])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bW, iQ)
	a = m.M
	if aw == 0 {
		goto b8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		B = aw
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eX + 1
	B = aw
aL:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G32
	if iU == iV {
		goto b9
	}
	G = 0
	I = B
	aZ = -2147483648
	a0 = aN
x:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a1 = Fn11643(m, I, a0, aZ)
	a = m.M
	if G == e4 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	if a1 == 0 {
		goto z
	}
	e9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[127])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[139])))
	iX = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bZ, iX)
	a = m.M
	if az == 0 {
		goto ca
	}
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		r = az
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
	r = az
aN:
	fd = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[127])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[140])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b0, i2)
	a = m.M
	if aA == 0 {
		goto cb
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		U = aA
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe + 1
	U = aA
aO:
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i7 = m.G32
	if i6 == i7 {
		goto cc
	}
	aB = r
	V = 0
	fl = -2147483646
	fm = aN
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	a2 = Fn11643(m, aB, fm, fl)
	a = m.M
	if V == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	fp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fp {
		goto aP
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fq
	if fq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto aQ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	if a2 != 0 {
		goto ce
	}
	d = c
	e = i
	f = 675
	goto a
bT:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cf
	}
	hV = m.G8
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, db, hW)
	a = m.M
	if hX == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	dc = Fn11659(m, bv)
	a = m.M
	if dc == 0 {
		goto aB
	}
	z = dc
	goto az
bU:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dd {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dd + 1
cg:
	de = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < de {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = de + 1
ch:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aR
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	ak = bw
	dh = b + 32
	O = bx
	di = 1
	goto bV
s:
	d = c
	e = 0
	f = 667
	goto a
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ci
	}
	h2 = m.G8
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dr, h3)
	a = m.M
	if h4 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ds = Fn11659(m, by)
	a = m.M
	if ds == 0 {
		goto s
	}
	o = ds
	goto aC
bX:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aS
	}
	h7 = m.G8
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dv, h8)
	a = m.M
	if h9 != 0 {
		goto cj
	}
	ab = o
	be = 667
	bf = bt
	goto p
aS:
	dw = Fn11659(m, bz)
	a = m.M
	if dw != 0 {
		P = dw
		goto aD
	}
	ab = o
	be = 667
	bf = bt
	goto p
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bY:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dx {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dx + 1
ck:
	dy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dy {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dy + 1
cl:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto aT
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	an = bA
	dB = b + 32
	Q = bB
	dC = 2
	goto bZ
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dK + 1
cm:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dL + 1
cn:
	ie = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	dM = ie
	goto b3
aU:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	if aE == a3 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	fG = *(*int32)(unsafe.Add(a, uint32(W)+92))
	C = *(*int32)(unsafe.Add(a, uint32(fG)))
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(fG))) = b4
	if C == b4 {
		goto co
	}
	jb = m.G5
	if C != jb {
		goto cp
	}
co:
	if C == 0 {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	fL = 0
	D = fL
	E = fL
	b7 = b4
cq:
	Fn11640(m, W, b+52, b+56, b+60)
	a = m.M
	fM = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[127])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[139])))
	jd = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jc, b8, jd)
	a = m.M
	if aG == 0 {
		goto cr
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		p = aG
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN + 1
	p = aG
aV:
	fQ = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[127])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[140])))
	ji = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jh, b9, ji)
	a = m.M
	if aH == 0 {
		goto cs
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fR {
		X = aH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fR + 1
	X = aH
aW:
	jm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jn = m.G32
	if jm == jn {
		goto ct
	}
	aI = p
	Y = 0
	fY = aN
	fZ = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	a4 = Fn11643(m, aI, fY, fZ)
	a = m.M
	if Y == 0 {
		goto F
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f0 {
		goto F
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f1
	if f1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	if a4 == 0 {
		goto G
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto aZ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = b7
	if a5 == 0 {
		goto H
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f9 {
		goto H
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto I
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == 0 {
		goto a0
	}
	jo = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if jo == Z {
		goto a0
	}
	jp = m.Env.PyException_SetTraceback(m, a7, Z)
	a = m.M
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = a7
	if a8 == 0 {
		goto K
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto K
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
K:
	if a6 == 0 {
		goto L
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto L
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
L:
	if Z == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	d = c
	e = i
	f = fz
	goto a
a1:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11641(m, A, i8, i9, ja)
	a = m.M
	aC = fv
	aD = fw
	fz = fx
	aE = fy
	goto aU
c:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if F != 0 {
		goto cv
	}
	ej = 0
	q = ej
	g = ej
N:
	em = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[127])))
	bJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[142])))
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iu, bJ, iv)
	a = m.M
	if at == 0 {
		goto cw
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		h = at
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
	h = at
a2:
	if g == h {
		aT = 1
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+84))
	if -1 < iA {
		goto P
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iB&64 == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iC)+84))
	if -1 < eq {
		goto a3
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iD&64 == 0 {
		goto a3
	}
	er = 1
	if g == h {
		au = er
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bK == 0 {
		goto cx
	}
	es = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= es {
		goto cy
	}
	ew = 0
cz:
	aT = ew
O:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto a4
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	iM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if iM == q {
		goto a5
	}
	iN = m.Env.PyException_SetTraceback(m, F, q)
	a = m.M
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if aU == 0 {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if aT != 0 {
		goto cA
	}
	bV = 0
	fv = bV
	fw = bV
	fx = 670
	fy = bV
	goto a1
b4:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cB
	}
	ii = m.G8
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dP, ij)
	a = m.M
	if ik == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	dQ = Fn11659(m, bF)
	a = m.M
	if dQ == 0 {
		goto c
	}
	k = dQ
	goto aG
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto c
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
b5:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto cC
	}
	in = m.G8
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, dT, io)
	a = m.M
	if ip == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dU = Fn11659(m, bG)
	a = m.M
	if dU == 0 {
		goto a6
	}
	R = dU
	goto aH
b6:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV + 1
cD:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cE:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto a7
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	aq = bH
	S = bI
	dZ = b + 32
	d0 = 3
	goto b7
cv:
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ek {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ek + 1
cF:
	as = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if as == 0 {
		q = 0
		g = ar
		goto N
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		q = as
		g = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = el + 1
	q = as
	g = ar
	goto N
cw:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cG
	}
	iw = m.G8
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eo, ix)
	a = m.M
	if iy == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	ep = Fn11659(m, bJ)
	a = m.M
	if ep != 0 {
		h = ep
		goto a2
	}
cH:
	fv = q
	fw = F
	fx = 671
	fy = g
	goto a1
P:
	iL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aT = iL
	goto O
a3:
	if eq&67108864 == 0 {
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bO {
		goto cI
	}
	bU = 0
a8:
	aT = bU
	goto O
e:
	ew = au
	goto cz
cx:
	bN = g
cJ:
	if bN == 0 {
		goto cK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ev != h {
		bN = ev
		goto cJ
	}
	au = er
	goto e
cy:
	bL = bK + 16
	bM = es + -1
cL:
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	eu = base.B2i32(et == h)
	if et == h {
		au = eu
		goto e
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cL
	}
	au = eu
	goto e
cK:
	iE = m.G30
	au = base.B2i32(h == iE)
	goto e
cI:
	bP = h + 16
	ex = bO
cM:
	iF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if g == iF {
		goto cN
	}
	ey = ex + -1
	if ey != 0 {
		bP = bP + 4
		ex = ey
		goto cM
	}
	bQ = 0
cO:
	T = *(*int32)(unsafe.Add(a, uint32(h+16+bQ<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if -1 < iH {
		goto f
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if iI&64 == 0 {
		goto f
	}
	aS = 1
	if g == T {
		av = aS
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bR == 0 {
		goto cP
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if ez < 1 {
		goto f
	}
	bS = bR + 16
	eA = ez
cQ:
	iJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if iJ == T {
		av = aS
		goto g
	}
	eB = eA + -1
	if eB == 0 {
		goto f
	}
	bS = bS + 4
	eA = eB
	goto cQ
cN:
	bU = 1
	goto a8
g:
	bU = av
	goto a8
cR:
	av = 0
	goto g
f:
	eD = bQ + 1
	if eD != bO {
		bQ = eD
		goto cO
	}
	goto cR
cP:
	bT = g
cS:
	if bT == 0 {
		goto cT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eC != T {
		bT = eC
		goto cS
	}
	av = aS
	goto g
cT:
	iK = m.G30
	if T == iK {
		av = aS
		goto g
	}
	goto f
cA:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eM
	if aV == eM {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eP)))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(eP))) = iO
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	if aY == 0 {
		goto V
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	if aX == 0 {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eU {
		goto j
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV
	if eV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto j
z:
	b3 = 0
	aC = b3
	aD = b3
	fz = 673
	aE = b3
	goto aU
b8:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cU
	}
	iR = m.G8
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eY, iS)
	a = m.M
	if iT == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eZ = Fn11659(m, bW)
	a = m.M
	if eZ == 0 {
		goto z
	}
	B = eZ
	goto aL
b9:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e0 + 1
cV:
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1 + 1
cW:
	bX = 1
	bY = b + 32
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e3
	if e3 != 0 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = ay
	I = ax
	aZ = bX
	a0 = bY
	goto x
ca:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a9
	}
	iY = m.G8
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fb, iZ)
	a = m.M
	if i0 != 0 {
		goto cX
	}
	d = c
	e = i
	f = 675
	goto a
a9:
	fc = Fn11659(m, bZ)
	a = m.M
	if fc != 0 {
		r = fc
		goto aN
	}
	d = c
	e = i
	f = 675
	goto a
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
ba:
	ab = r
	be = 675
	bf = i
	goto p
cb:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cY
	}
	i3 = m.G8
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ff, i4)
	a = m.M
	if i5 == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	fg = Fn11659(m, b0)
	a = m.M
	if fg == 0 {
		goto ba
	}
	U = fg
	goto aO
cc:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fh {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fh + 1
cZ:
	fi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fi + 1
c0:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto bb
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	aB = b1
	V = b2
	fl = 3
	fm = b + 32
	goto cd
ce:
	ft = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ft {
		s = a1
		t = c
		u = i
		goto b
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fu
	if fu != 0 {
		s = a1
		t = c
		u = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	s = a1
	t = c
	u = i
	goto b
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fJ {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fJ + 1
c1:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aF != 0 {
		goto c2
	}
	b6 = 0
bc:
	D = b6
	E = b5
	b7 = C
	goto cq
c2:
	fK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fK {
		b6 = aF
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fK + 1
	b6 = aF
	goto bc
W:
	gl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = b7
	if a9 == 0 {
		goto X
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gm {
		goto X
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gn
	if gn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	if E == 0 {
		goto Y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto Y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if D == 0 {
		goto Z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		goto aa
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == gv {
		goto ab
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == gy {
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gA
	if gA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ac:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gB
	bd = 675
	if aa == gB {
		d = c
		e = i
		f = bd
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gC {
		d = c
		e = i
		f = bd
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gD
	if gD != 0 {
		d = c
		e = i
		f = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = c
	e = i
	f = bd
	goto a
G:
	aa = 0
	goto W
cr:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto c3
	}
	je = m.G8
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, fO, jf)
	a = m.M
	if jg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fP = Fn11659(m, b8)
	a = m.M
	if fP == 0 {
		goto G
	}
	p = fP
	goto aV
cs:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c4
	}
	jj = m.G8
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, fS, jk)
	a = m.M
	if jl == 0 {
		aa = p
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fT = Fn11659(m, b9)
	a = m.M
	if fT == 0 {
		aa = p
		goto W
	}
	X = fT
	goto aW
ct:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fU {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fU + 1
c5:
	fV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fV + 1
c6:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	aI = ca
	Y = cb
	fY = b + 32
	fZ = 3
	goto cu
bo:
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gL
	if gL != 0 {
		d = ad
		e = 0
		f = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
	e = 0
	f = ae
	goto a
}
