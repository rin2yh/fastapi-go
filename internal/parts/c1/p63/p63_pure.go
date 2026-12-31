//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p62"
	"unsafe"
)

func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 48714
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 106951
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aY+106331, b+64)
	a = m.M
e:
	gh = m.G1
	Fn780(m, gh+48687, 2442, gh+2244)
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
	Fn780(m, f8+48687, n, f8+2244)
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
	g = Fn948(m, f, by, by)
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
	Fn780(m, cz+48687, 2451, cz+2244)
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
	d = Fn772(m, at, cq, cr)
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
	gA = m.G26
	if f == gA {
		goto P
	}
	gB = m.G14
	if f == gB {
		goto P
	}
	gC = m.G5
	if f != gC {
		goto aY
	}
P:
	gD = m.G26
	cA = base.B2i32(f == gD)
	goto M
aZ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a0
	}
	gv = m.G20
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ck, gw)
	a = m.M
	if gx == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cl = Fn783(m, bv)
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
	gl = Fn927(m, l3, l1+l2<<2, b+128, bu, b+124, l2, bs, gk+48714, bu)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 48714
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 106951
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aW+106331, b+96)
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
	Fn780(m, f7+48687, t, f7+2244)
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
	hk = m.Env.Py_EnterRecursiveCall(m, hj+14034)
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
	gH = m.G33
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
	cJ = Fn963(m, gR)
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
	gU = m.G20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, cO, gV)
	a = m.M
	if gW == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cP = Fn783(m, bA)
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
	g4 = m.G33
	if cY == g4 {
		goto bu
	}
	g5 = m.G5
	if Q != g5 {
		cZ = m.G1
		g6 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g6
		g7 = m.G16
		g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
		g9 = m.Env.PyErr_Format(m, g8, cZ+28805, b)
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
	ay = Fn772(m, ax, c5, c6)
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
	Fn815(m, ay, dd, dd)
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
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, di, hf)
	a = m.M
	if hg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dj = Fn783(m, bE)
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
	hq = m.G11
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
	hx = m.G16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+71358, b+16)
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
	hn = m.G24
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+53150)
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
	hC = m.G26
	if h == hC {
		goto an
	}
	hD = m.G14
	if h == hD {
		goto an
	}
	hE = m.G5
	if h != hE {
		goto bF
	}
an:
	hF = m.G26
	dF = base.B2i32(h == hF)
bG:
	if dF == 0 {
		goto bH
	}
	dG = 2457
	bI = 0
	y = Fn948(m, h, bI, bI)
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
	hI = m.G26
	if z == hI {
		goto ao
	}
	hJ = m.G14
	if z == hJ {
		goto ao
	}
	hK = m.G5
	if z != hK {
		goto bK
	}
ao:
	hL = m.G26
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
	R = Fn769(m, hN)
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
	h6 = m.G26
	if e == h6 {
		goto aq
	}
	h7 = m.G14
	if e == h7 {
		goto aq
	}
	h8 = m.G5
	if e != h8 {
		goto bP
	}
aq:
	h9 = m.G26
	ej = base.B2i32(e == h9)
bQ:
	if ej == 0 {
		goto ar
	}
	ek = 2461
	el = 0
	A = Fn948(m, e, el, el)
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
	Fn815(m, aC, bO, bO)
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
	hV = m.G33
	if dZ == hV {
		goto bX
	}
	hW = m.G5
	if S != hW {
		d0 = m.G1
		hX = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = hX
		hY = m.G16
		hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
		h0 = m.Env.PyErr_Format(m, hZ, d0+28805, b+32)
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
	aC = Fn772(m, aB, d7, d6)
	a = m.M
	Fn746(m, bM)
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
	i = Fn948(m, c, eH, eH)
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
	ic = m.G26
	if B == ic {
		goto ay
	}
	id = m.G14
	if B == id {
		goto ay
	}
	ie = m.G5
	if B != ie {
		goto b6
	}
ay:
	ig = m.G26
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
	al = Fn948(m, e, ew, ew)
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
	aD = Fn1000(m, c, al, 1)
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
	ij = m.G16
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, ii+71358, b+48)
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
	ir = m.G33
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
	iF = m.G33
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
	je = m.G27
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
	eP = Fn963(m, iB)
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
	eY = Fn963(m, iP)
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
	iW = m.G20
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, e3, iX)
	a = m.M
	if iY == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	e4 = Fn783(m, bU)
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
	x = Fn772(m, aK, fe, fd)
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
	i8 = m.G11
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
	C = Fn772(m, aM, fJ, fI)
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
	jt = m.G11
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
	jl = m.G20
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fC, jm)
	a = m.M
	if jn == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fD = Fn783(m, bX)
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
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jw = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51878
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a0
	}
	cS = Q + 7696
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
	cU = Q + 29040
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, Q+106331, b)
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
	Fn2591(m, cZ+51864, 39, cZ+2886)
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
	Fn2591(m, ju+51864, ct, cs)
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
	fF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[23])))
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
	fM = i7 + 2886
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
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[24])))
	z = Fn2582(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	bh = 66
	if z != 0 {
		goto ba
	}
	g = b2
	h = eG + 2886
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
	dI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[23])))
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
	X = hN + 2886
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
	g6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[25])))
	R = m.Env.PyNumber_InPlaceAdd(m, d, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bh
	}
	g = cQ
	h = c0 + 2886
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
	h = gZ + 2886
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
	gL = Fn2694(m, l3, l1+l2<<2, b+80, bC, b+64, l2, by, gK+51878, bC)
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
	gO = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cC {
		goto bo
	}
	gP = m.G26
	*(*int32)(unsafe.Add(a, uint32(gP))) = cC + 1
bo:
	cD = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 51878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 106951
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, a4+106331, b+32)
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
	gW = m.G26
	cM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < cM {
		goto bv
	}
	gX = m.G26
	*(*int32)(unsafe.Add(a, uint32(gX))) = cM + 1
bv:
	cN = m.G26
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
	cS = Q + 8377
	goto a1
a2:
	cT = 1
	goto a3
a4:
	cU = Q + 106951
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
	hh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[27])))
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
	hk = m.G26
	if v == hk {
		goto ah
	}
	hl = m.G14
	if v == hl {
		goto ah
	}
	hm = m.G5
	if v != hm {
		goto bE
	}
ah:
	hn = m.G26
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
	g7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[29])))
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
	ha = m.G20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc != 0 {
		goto bG
	}
	fE = g9 + 2886
	goto W
aj:
	hd = m.G1
	c7 = Fn2594(m, bK)
	a = m.M
	if c7 != 0 {
		u = c7
		goto C
	}
	fE = hd + 2886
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
	h = hI + 2886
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
	hp = m.G51
	if dq == 0 {
		be = ho + 2886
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
	bP = hj + 2886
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
	hr = Fn2704(m, C, w)
	a = m.M
	bT = hr
ak:
	if bT == 0 {
		goto aa
	}
J:
	bU = m.G1
	Fn2591(m, bU+51864, bO, bP)
	a = m.M
	Fn2705(m, az, b+100, b+104, b+108)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25])))
	x = m.Env.PyNumber_InPlaceAdd(m, d, hA)
	a = m.M
	if x != 0 {
		goto bO
	}
	be = bU + 2886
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
	be = hw + 2886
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
	hy = m.G23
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
	hB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[28])))
	bV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[29])))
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
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dA, hF)
	a = m.M
	if hG != 0 {
		goto bV
	}
	dG = hD + 2886
	goto ab
am:
	hH = m.G1
	dB = Fn2594(m, bV)
	a = m.M
	if dB != 0 {
		n = dB
		goto F
	}
	dG = hH + 2886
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
	hQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	p = Fn2583(m, aB, dS, dR)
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
	X = hS + 2886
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
	ev = d1 + 2886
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
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[32])))
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hV = m.G33
	if hU == hV {
		q = bb
		goto ar
	}
	hW = m.G1
	d2 = Fn2706(m, bb, hT)
	a = m.M
	if d2 != 0 {
		q = d2
		goto ar
	}
	ev = hW + 2886
	goto b2
ar:
	d3 = m.G1
	bc = m.Env.PyObject_Str(m, p)
	a = m.M
	if bc != 0 {
		goto b3
	}
	eu = d3 + 2886
b4:
	V = p
	W = 0
	X = eu
	Y = bY
	Z = q
	aa = ba
	goto c
b3:
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[32])))
	hY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hZ = m.G33
	if hY == hZ {
		y = bc
		goto as
	}
	h0 = m.G1
	d4 = Fn2706(m, bc, hX)
	a = m.M
	if d4 != 0 {
		y = d4
		goto as
	}
	eu = h0 + 2886
	goto b4
as:
	d5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[33])))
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
	aC = Fn2707(m, b+80, 3, h2+h3+1, d7<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d7)>>(uint(ea)%32))&eb|(d6<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d6)>>(uint(ea)%32))&eb))
	a = m.M
	if aC == 0 {
		V = p
		W = y
		X = d5 + 2886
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
	iY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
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
	fy = Fn2707(m, b+80, 4, i0+i1+3, ft<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(ft)>>(uint(fw)%32))&fx|(fs<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(fs)>>(uint(fw)%32))&fx))
	a = m.M
	if fy != 0 {
		goto b5
	}
	g = bm
	h = cb + 2886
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
	fi = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[36])))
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
	ae = iQ + 2886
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
	iF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[28])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[29])))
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
	is = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[32])))
	it = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iu = m.G33
	if it == iu {
		j = bl
		goto aD
	}
	iv = m.G1
	eY = Fn2706(m, bl, is)
	a = m.M
	if eY != 0 {
		j = eY
		goto aD
	}
	g = aM
	h = iv + 2886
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
	fh = in + 2886
	goto aB
ba:
	h6 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[37])))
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
	h = ia + 2886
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
	id = Fn2583(m, D, bk, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2567(m, ie)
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
	h = ig + 2886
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
	ih = m.G26
	if s == ih {
		goto aG
	}
	ii = m.G14
	if s == ii {
		goto aG
	}
	ij = m.G5
	if s != ij {
		goto cj
	}
aG:
	ik = m.G26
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
	h = eW + 2886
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
	h = il + 2886
	i = bh
	goto a
cb:
	io = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[32])))
	ip = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iq = m.G33
	if ip == iq {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
		F = aO
		goto aC
	}
	b5 = Fn2706(m, aO, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	ir = m.G1
	if b5 != 0 {
		F = b5
		goto aC
	}
	b9 = ir + 2886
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
		ae = ix + 2886
		af = aN
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[32])))
	iz = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	iA = m.G33
	if iz != iA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	E = aP
cm:
	e0 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[33])))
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
	b7 = Fn2707(m, b+80, 3, iD+iE+1, e2<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e2)>>(uint(e5)%32))&e6|(e1<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e1)>>(uint(e5)%32))&e6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if b7 != 0 {
		goto cn
	}
	ac = j
	ad = aM
	ae = e0 + 2886
	af = aN
	goto d
cl:
	b6 = Fn2706(m, aP, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	iB = m.G1
	if b6 != 0 {
		E = b6
		goto cm
	}
	ac = j
	ad = aM
	ae = iB + 2886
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
	iI = m.G20
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fe, iJ)
	a = m.M
	if iK != 0 {
		goto co
	}
	b9 = iH + 2886
	goto O
aK:
	iL = m.G1
	ff = Fn2594(m, b8)
	a = m.M
	if ff != 0 {
		t = ff
		goto N
	}
	b9 = iL + 2886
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
	H = Fn2583(m, G, b+84, -2147483647)
	a = m.M
	if H == 0 {
		g = bm
		h = iR + 2886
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
		ae = iT + 2886
		af = aR
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[32])))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iW = m.G33
	if iV == iW {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
		I = aS
		goto az
	}
	ca = Fn2706(m, aS, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	iX = m.G1
	if ca != 0 {
		I = ca
		goto az
	}
	ac = H
	ad = bm
	ae = iX + 2886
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
	ap = Fn2708(m, c, 1, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	ja = m.G1
	if ap != 0 {
		goto cq
	}
	cm = J
	cn = fN
	co = ja + 2886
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
	J = Fn2708(m, c, 2, fJ)
	a = m.M
	if J == 0 {
		cj = fJ
		ck = i8 + 2886
		cl = bn
		goto B
	}
	i9 = m.G1
	cd = 0
	ao = Fn2708(m, c, cd, cd)
	a = m.M
	if ao != 0 {
		goto cp
	}
	fK = J
	fL = cd
	fM = i9 + 2886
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
	aU = Fn2583(m, aT, fS, fT)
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
	ck = jd + 2886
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
		a0 = jf + 2886
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[32])))
	jh = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ji = m.G33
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
	a0 = jl + 2886
	goto f
cw:
	cf = Fn2706(m, aW, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	jj = m.G1
	if cf != 0 {
		K = cf
		goto cx
	}
	aZ = aV
	a0 = jj + 2886
	goto f
cy:
	jm = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[32])))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jo = m.G33
	if jn != jo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	L = aX
cA:
	f8 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[33])))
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
	ch = Fn2707(m, b+80, 3, jr+js+1, ga<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(ga)>>(uint(gd)%32))&ge|(f9<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(f9)>>(uint(gd)%32))&ge))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	if ch != 0 {
		goto cB
	}
	aZ = aV
	a0 = f8 + 2886
	goto f
cz:
	cg = Fn2706(m, aX, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	jp = m.G1
	if cg != 0 {
		L = cg
		goto cA
	}
	aZ = aV
	a0 = jp + 2886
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
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4670(m, l0)
	a = m.M
	bE = bD
	goto n
c:
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ki == 0 {
		bD = c
		goto f
	}
	Fn4949(m, 1)
	a = m.M
	hv = m.G1
	Fn4659(m, hv+4224, H, hv+1823)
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
	kd = Fn4931(m)
	a = m.M
	if kd != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	ke = m.G1
	kf = m.G34
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+55460, c+32)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[38])))
	if gZ == 0 {
		goto a7
	}
	g0 = m.G1
	g1 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[38]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+943348+g1<<2)+uint32(_consts[39])))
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
	j6 = Fn4952(m, j5, al)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[40])))
	v = Fn4654(m, i2)
	a = m.M
	if v == 0 {
		k = b6
		l = d
		n = U
		goto b
	}
	i3 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[41])))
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
	h2 = m.G13
	if do == h2 {
		goto be
	}
	h3 = m.G11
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
	dW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[41])))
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
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn4694(m, dj, hZ)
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
	hW = m.G11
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
	r = Fn4655(m, aB, cY, cZ, c0)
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
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+38789)
	a = m.M
	H = cH
	goto c
bt:
	cI = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	bF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[43])))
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
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, cK, hF)
	a = m.M
	if hG != 0 {
		goto bv
	}
	H = 1247
	goto c
ad:
	cL = Fn4666(m, bF)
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
	hR = m.G11
	if c5 == hR {
		goto by
	}
	hS = m.G13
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
	cA = id + 29040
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
	h7 = m.G34
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+106415, c)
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
	dy = 29040
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dy
	ia = m.G34
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, dx+55460, c+16)
	a = m.M
	bz = j
	bA = dw
	bB = d
	bC = bR
	goto h
bI:
	dy = 106951
	goto bJ
bD:
	ig = m.G1
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ad == 0 {
		cA = ig + 106951
		cB = 1
		cC = dJ
		goto s
	}
	ih = m.G1
	aH = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH == 0 {
		cA = ih + 29040
		cB = 2
		cC = ad
		goto s
	}
	ii = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ij = Fn4934(m, ii, 3)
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
	iq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[42])))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[44])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[45])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[42])))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[46])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[41])))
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
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d0, it)
	a = m.M
	if iu == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	d1 = Fn4666(m, bU)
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
	iB = m.G20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ee, iC)
	a = m.M
	if iD == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	ef = Fn4666(m, bV)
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
	ej = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[47])))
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
	u = Fn4655(m, aM, et, es, eu)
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
	iO = m.G26
	if u == iO {
		goto aq
	}
	iP = m.G14
	if u == iP {
		goto aq
	}
	iQ = m.G5
	if u != iQ {
		goto bY
	}
aq:
	iR = m.G26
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
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[48])))
	ah = Fn4654(m, iT)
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[49])))
	L = Fn4654(m, iW)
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
	aO = Fn4655(m, aN, eP, eQ, 0)
	a = m.M
	Fn4616(m, b2)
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
	eT = Fn4994(m, l0, aO, c+60)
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
	Fn4681(m, l0+16)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[47])))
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
	w = Fn4655(m, aS, e8, e9, 0)
	a = m.M
	Fn4616(m, ca)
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
	jd = m.G26
	if w == jd {
		goto aA
	}
	je = m.G14
	if w == je {
		goto aA
	}
	jf = m.G5
	if w != jf {
		goto cd
	}
aA:
	jg = m.G26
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[50])))
	N = Fn4654(m, ji)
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
	x = Fn4655(m, aT, fo, fn, 0)
	a = m.M
	Fn4616(m, cf)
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
	jm = m.G26
	if x == jm {
		goto aD
	}
	jn = m.G14
	if x == jn {
		goto aD
	}
	jo = m.G5
	if x != jo {
		goto ch
	}
aD:
	jp = m.G26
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[51])))
	if jr == 0 {
		goto aF
	}
	cg = 1256
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[52])))
	aj = Fn4654(m, jt)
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
	jv = m.G12
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn4693(m, jw, bh, bh, bh)
	a = m.M
	k = cg
	l = d
	n = bh
	goto b
co:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn4616(m, jx)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jy = m.G11
	if fA == jy {
		goto cp
	}
	jz = m.G13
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
	jC = m.G11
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
	jO = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[42])))
	cs = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[48])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[53])))
	P = Fn4654(m, jI)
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
	jE = m.G15
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn4694(m, fP, jF)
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
	V = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[54])))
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
	Fn4616(m, bl)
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
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, gf, jR)
	a = m.M
	if jS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gg = Fn4666(m, cs)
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
	jU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[42])))
	ct = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[49])))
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
	a1 = Fn4655(m, X, bo, bn, gu)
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
	jW = m.G20
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, gn, jX)
	a = m.M
	if jY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gp = Fn4666(m, ct)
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
	gB = Fn4994(m, l0, a1, c+60)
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
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[55])))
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
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, fY, b, c, fZ, f0, bd, bX, f1, f2, f3, bY, bZ, f4, be, f5 int32
	var af, b0, b1, f6, f7, f8, b2, bf, bg, bh, b3, J, K, L, N, f9 int32
	var b4, bi, ga, b5, gb, gc, l, b6, b7, b8, gd, ge, ag, b9, bj, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, gf, gg, cn, gh int32
	var bk, bl, bm, co, cp, cq, O, gi, cr, gj, cs, gk, gl, o, u, ct int32
	var cu, cv, cw, cx, cy, gm, gn, gp, gq, gr, gs, gt, n, cz, cA, gu int32
	var gv, aI, aJ, cB, cC, cD, cE, V, ah, cF, cG, cH, gw, P, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, g, cQ, gx, gy, cR, cS, ai, cT, gz, cU int32
	var bn, cV, cW, aj, gA, gB, gC, gD, bo, cX, cY, gE, gF, gG, ak, cZ int32
	var bp, c0, c1, bq, c2, al, am, c3, c4, j, c5, c6, br, gH, bs, aK int32
	var bt, c7, c8, c9, bu, gI, da, db, gJ, gK, gL, gM, gN, dc, dd, aL int32
	var aM, de, D, bv, df, dg, gO, gP, gQ, an, gR, gS, gT, gU, bw, ao int32
	var dh, gV, gW, E, gX, di, gY, dj, gZ, g0, Q, bx, by, dk, dl, g1 int32
	var v, dm, dn, g2, g3, aN, aO, do, dp, dq, dr, bz, ap, ds, dt, du int32
	var g4, F, dv, f, dw, dx, dy, dz, dA, g5, g6, dB, dC, aq, dD, g7 int32
	var dE, bA, dF, dG, ar, g8, g9, ha, hb, dH, dI, dJ, hc, hd, he, as int32
	var dK, bB, dL, bC, dM, dN, at, au, dO, dP, k, dQ, dR, dS, hf, bD int32
	var aP, bE, dT, hg, hh, dU, dV, aQ, aR, aS, bF, w, dW, hi, hj, hk int32
	var av, hl, hm, hn, ho, aT, aw, dX, hp, hq, G, hr, dY, hs, dZ, ht int32
	var hu, p, d0, d1, d2, hv, hw, aU, bG, d3, d4, d5, d6, bH, ax, d7 int32
	var d8, d9, ay, ea, eb, bI, hx, hy, W, hz, hA, x, hB, hC, aV, bJ int32
	var ec, ed, ee, ef, az, eg, bK, eh, ei, X, ej, ek, el, em, en, eo int32
	var hD, hE, q, aA, aB, ep, eq, hF, bL, R, hG, er, bM, es, bN, et int32
	var hH, aW, aX, aY, eu, hI, hJ, hK, aZ, ev, ew, ex, ey, S, ez, hL int32
	var hM, hN, aC, eA, eB, eC, eD, bO, eE, hO, aD, a0, eF, eG, hP, eH int32
	var eI, eJ, eK, hQ, hR, eL, bP, eM, eN, Y, bQ, bR, eO, eP, a1, y int32
	var z, r, A, aE, eQ, hS, hT, hU, Z, hV, eR, hW, hX, hY, eS, hZ int32
	var h0, h1, h2, T, eT, eU, eV, eW, eX, eY, eZ, h3, e0, h4, h5, e1 int32
	var h6, s, H, aF, aa, I, h7, h8, h9, ia, ib, bS, e2, e3, ic, id int32
	var ie, ig, bT, B, ab, C, e4, a2, e5, e6, e7, e8, aG, a3, e9, fa int32
	var a4, fb, fc, fd, a5, fe, ff, fg, a6, fh, fi, fj, a7, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, h, ih, ft, ii, fu, ij, ik, il, fv, im int32
	var in, io, ip, U, fw, fx, bU, fy, fz, fA, fB, fC, iq, a8, fD, fE int32
	var bV, bW, fF, fG, fH, ir, fI, fJ, fK, fL, is, fM, fN, it, iu, iv int32
	var d, e, a9, fO, fP, i, t, ba, fQ, fR, bb, fS, fT, fU, fV, iw int32
	var fW, aH, ix, ac, ad int32
	var fX, bc int64
	_, _, _, _, _, _ = gD, gG, gL, hb, he, iv
	ae = 0
	fY = m.G0
	b = fY - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fZ {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	default:
		ac = b
		ad = ae
	}
e:
	m.G0 = ac + 128
	return ad
h:
	ix = *(*int32)(unsafe.Add(a, uint32(aH)+124))
	ac = aH
	ad = ix
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	aH = b
	goto h
b:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ba == 0 {
		goto k
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fQ {
		goto k
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fR
	if fR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto l
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fS {
		goto l
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fT
	if fT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto m
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iw == 0 {
		goto i
	}
	Fn6696(m, 1)
	a = m.M
	fW = m.G1
	Fn6255(m, fW+51821, t, fW+2714)
	a = m.M
	goto i
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		i = d
		t = e
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fO {
		i = d
		t = e
		goto b
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fP
	if fP != 0 {
		i = d
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	i = d
	t = e
	goto b
G:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fL
	is = Fn6738(m)
	a = m.M
	if is != 0 {
		i = fL
		t = dQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fM = m.G1
	if aP != 0 {
		goto aN
	}
	fN = 29040
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fM + fN
	it = m.G34
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, fM+55460, b+32)
	a = m.M
	d = 0
	e = 670
	goto a
f:
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < fH {
		goto i
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = fH + 1
	goto i
I:
	if 1073741823 < bW {
		goto f
	}
	fF = bW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF
	if fF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto f
c:
	if h == 0 {
		goto f
	}
	ih = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[56])))
	ii = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ii)+64))
	if fu != 0 {
		goto aP
	}
	ij = m.Env.PyObject_Call(m, h, ft, int32(0))
	a = m.M
	U = ij
J:
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fw {
		goto K
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fx
	if fx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bU = 0
	fy = 689
	if U == bU {
		d = bU
		e = fy
		goto a
	}
	fz = Fn6701(m, l0, U, b+124)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto L
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if fz == 1 {
		goto aQ
	}
	if fz != 0 {
		d = bU
		e = fy
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(fC)))
	bV = fC
	bW = iq
	goto I
M:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	h = fr
	goto c
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fb {
		goto n
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fc
	if fc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fd
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == fd {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == fg {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fh {
		goto p
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi
	if fi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aF
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fk
	if a7 == fk {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fl {
		goto q
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm
	if fm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if H == 0 {
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fn {
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fo
	if fo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if I == 0 {
		h = aa
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		h = aa
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		h = aa
		goto c
	}
	fr = aa
	fs = I
	goto M
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = ab
	if a2 == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	aG = 0
	a3 = 689
	if C == aG {
		d = aG
		e = a3
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		d = aG
		e = a3
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		d = aG
		e = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = aG
	e = a3
	goto a
u:
	h7 = m.G26
	if s == h7 {
		goto N
	}
	h8 = m.G14
	if s == h8 {
		goto N
	}
	h9 = m.G5
	if s != h9 {
		goto aS
	}
N:
	ia = m.G26
	bS = base.B2i32(s == ia)
aT:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto O
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if bS < 0 {
		B = H
		ab = aF
		C = I
		goto d
	}
	if bS != 0 {
		goto aR
	}
	ic = m.Env.PyThreadState_Get(m)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6286(m, ic, id, ie, ig)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	B = H
	ab = aF
	C = I
	goto d
g:
	eQ = m.G1
	Fn6255(m, eQ+51781, aE, eQ+2714)
	a = m.M
	Fn6697(m, l1, b+112, b+120, b+116)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hU
	Z = m.Env.PyTuple_FromArray(m, b+100, int32(3))
	a = m.M
	if Z == 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if eR != 0 {
		goto aU
	}
	hW = m.Env.PyObject_Call(m, r, Z, int32(0))
	a = m.M
	T = hW
P:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto Q
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eV {
		goto R
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	if T == 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	eX = Fn6701(m, l0, T, b+124)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if eX == 1 {
		goto aV
	}
	if eX != 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e0
	s = h3
	H = y
	aF = z
	aa = e0
	I = A
	goto u
T:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aD
	m.Env.PyObject_GC_Track(m, a1)
	a = m.M
	ac = b
	ad = a1
	goto e
j:
	bQ = 0
	bR = 689
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eO {
		d = bQ
		e = bR
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eP
	if eP != 0 {
		d = bQ
		e = bR
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = bQ
	e = bR
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ep {
		goto U
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eq
	if eq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = hF
aW:
	R = *(*int32)(unsafe.Add(a, uint32(bL)))
	if R == 0 {
		goto aX
	}
	hG = m.G5
	if R != hG {
		goto aY
	}
aX:
	er = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if er != 0 {
		bL = er
		goto aW
	}
	bM = 0
	aW = bM
	aX = bM
	aY = bM
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eu + 1
a0:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hI
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aZ = m.Env.PyObject_VectorcallMethod(m, hK, b+100, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto V
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ew
	if ew != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if aZ != 0 {
		goto a1
	}
	y = aW
	z = aX
	r = aB
	A = aY
	aE = 690
	goto g
a2:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[58])))
	x = Fn6705(m, ay, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	if x == 0 {
		Y = W
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G32
	if hB == hC {
		goto a3
	}
	az = x
	eg = b + 104
	bK = 0
	eh = -2147483648
a4:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	X = Fn6235(m, az, eg, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Fn6160(m, bK)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = el
	if X == el {
		Y = W
		goto j
	}
	em = Fn6701(m, l0, X, b+124)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if em == 1 {
		goto a5
	}
	if em != 0 {
		Y = W
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = hD
	aA = hE
	aB = W
	goto v
Y:
	d = 0
	e = 689
	goto a
Z:
	gi = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[59])))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cs == 0 {
		goto a6
	}
	gk = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, O, cr)
	a = m.M
	o = gk
a7:
	u = 661
	if o != 0 {
		goto a8
	}
	d = 0
	e = u
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 == 0 {
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cq
	bV = l2
	bW = cq
	goto I
aL:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bc
	bk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bc
	bm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gh
	if l2 == 0 {
		B = bl
		ab = bk
		C = bm
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < co {
		s = l2
		H = bl
		aF = bk
		aa = cn
		I = bm
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = co + 1
	s = l2
	H = bl
	aF = bk
	aa = cn
	I = bm
	goto u
aK:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fX
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fX
	if l2 != 0 {
		goto a9
	}
	y = J
	z = N
	r = K
	A = L
	aE = 692
	goto g
aJ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	if l2 == 0 {
		Y = bg
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b3 {
		q = l2
		aA = bh
		aB = bg
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + 1
	q = l2
	aA = bh
	aB = bg
	goto v
aI:
	f0 = m.G5
	if l2 == f0 {
		goto ba
	}
	bd = 0
	bX = 643
	if l2 == bd {
		d = bd
		e = bX
		goto a
	}
	f1 = m.G1
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.Env.PyErr_SetString(m, f3, f1+38789)
	a = m.M
	d = bd
	e = bX
	goto a
ba:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[60])))
	be = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[61])))
	f5 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f4, be, f5)
	a = m.M
	if af == bY {
		goto bb
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	O = af
	goto Z
bb:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aa
	}
	f6 = m.G20
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b1, f7)
	a = m.M
	if f8 != 0 {
		goto bd
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	d = b2
	e = 661
	goto a
aa:
	bf = Fn6258(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	if bf != 0 {
		O = bf
		goto Z
	}
	d = 0
	e = 661
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a9:
	f9 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[62])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if b5 == 0 {
		goto be
	}
	gb = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, bi, b4)
	a = m.M
	l = gb
bf:
	b6 = 693
	if l == 0 {
		y = J
		z = N
		r = K
		A = L
		aE = b6
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b7 + 1
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	ag = m.Env.PyObject_VectorcallMethod(m, ge, b+100, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b9 < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
w:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	if ag == cd {
		y = J
		z = N
		r = K
		A = L
		aE = b6
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	if J == cg {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if L == 0 {
		h = K
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		h = K
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm == 0 {
		fr = K
		fs = L
		goto M
	}
	h = K
	goto c
be:
	gc = m.Env.PyObject_GetAttr(m, bi, b4)
	a = m.M
	l = gc
	goto bf
bh:
	bj = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cb = bj
bj:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto w
bi:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca
	goto bj
a6:
	gl = m.Env.PyObject_GetAttr(m, O, cr)
	a = m.M
	o = gl
	goto a7
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+52))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cx == 0 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		goto ad
	}
	gm = m.G42
	gn = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, gm)
	a = m.M
	n = gn
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	if n == 0 {
		d = o
		e = u
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	gu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gv = m.G32
	if gu == gv {
		goto bk
	}
	V = 0
	ah = n
	cF = b + 104
	cG = -2147483648
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	cH = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gw
	P = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[65])))
	if P == 0 {
		goto bm
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cI + 1
bn:
	cJ = m.Env.PyObject_Vectorcall(m, ah, cF, cG, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	if V == 0 {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cJ != 0 {
		goto bo
	}
bm:
	d = 0
	e = 663
	goto a
ad:
	if cw == 0 {
		goto bp
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if gp != 0 {
		gq = m.G42
		gr = Fn6259(m, o, gq)
		a = m.M
		n = gr
		goto ae
	}
bp:
	gs = m.G42
	gt = Fn6260(m, o, gs)
	a = m.M
	n = gt
	goto ae
bk:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cB {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB + 1
bq:
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto ai
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	V = aI
	ah = aJ
	cF = b + 100
	cG = 1
	goto bl
bo:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gx = m.G13
	if cQ == gx {
		goto bs
	}
	gy = m.G11
	if cQ != gy {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cR != 2 {
		aj = cR
		goto aj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		cU = cS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cT + 1
	gz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cU = gz
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	bn = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cV <= 1073741823 {
		c1 = ai
		bq = bn
		c2 = cV
		goto ak
	}
	al = ai
	am = bn
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		aL = al
		aM = am
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		aL = al
		aM = am
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aL = al
	aM = am
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	D = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D != 0 {
		goto bv
	}
	i = de
	t = 665
	goto b
bt:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	if j != 0 {
		goto bw
	}
	d = 0
	e = u
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
	al = c1
	am = bq
	goto al
bx:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ + 1
by:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c0 {
		al = ak
		am = bp
		goto al
	}
	c1 = ak
	bq = bp
	c2 = c0
	goto ak
aj:
	if aj < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gA = m.G1
	gB = m.G34
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+106415, b+48)
	a = m.M
	d = 0
	e = u
	goto a
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cW == 2 {
		goto bx
	}
	aj = cW
	goto aj
bz:
	bo = 0
	if aj < bo {
		d = bo
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cX = m.G1
	if aj == 1 {
		goto bA
	}
	cY = 29040
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	gE = m.G34
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, cX+55460, b+64)
	a = m.M
	d = bo
	e = u
	goto a
bA:
	cY = 106951
	goto bB
bw:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	gH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	aK = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	if aK == br {
		c7 = br
		goto bC
	}
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bt != 0 {
		goto bD
	}
	c7 = 1
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto an
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	gI = Fn6738(m)
	a = m.M
	if gI != 0 {
		d = bu
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	da = m.G1
	if aK != 0 {
		goto bE
	}
	db = 29040
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da + db
	gJ = m.G34
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, da+55460, b+80)
	a = m.M
	d = bu
	e = u
	goto a
bD:
	gM = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gN = Fn6741(m, gM, 2)
	a = m.M
	if gN < 0 {
		d = bt
		e = u
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aL = aK
	aM = bt
	goto A
bE:
	db = 106951
	goto bF
bv:
	bv = 0
	df = 665
	dg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[66])))
	gP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[67])))
	gQ = m.Env.PyDict_SetItem(m, D, gO, gP)
	a = m.M
	if gQ < bv {
		d = bv
		e = df
		goto a
	}
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[68])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[69])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70])))
	bw = Fn6233(m, an+816648, 8, gR, c, gS, gT, gU)
	a = m.M
	if bw == 0 {
		d = bv
		e = df
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	if ao == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dh
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[61])))
	E = Fn6228(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		i = dh
		t = 671
		goto b
	}
	gX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[59])))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dj == 0 {
		goto bG
	}
	gZ = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, E, di)
	a = m.M
	Q = gZ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	bx = 0
	by = 671
	if Q == bx {
		d = bx
		e = by
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	g1 = m.G42
	v = Fn6229(m, Q, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	if v == 0 {
		d = bx
		e = by
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	g2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bI
	}
	bz = 0
	ap = v
	ds = b + 104
	dt = -2147483648
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	du = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	F = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if F == 0 {
		goto bK
	}
	dv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dv {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dv + 1
bL:
	f = m.Env.PyObject_Vectorcall(m, ap, ds, dt, F)
	a = m.M
	Fn6160(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto ar
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if f != 0 {
		goto bM
	}
bK:
	d = 0
	e = by
	goto a
bG:
	g0 = m.Env.PyObject_GetAttr(m, E, di)
	a = m.M
	Q = g0
	goto bH
bI:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto at
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bz = aN
	ap = aO
	ds = b + 100
	dt = 1
	goto bJ
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g5 = m.G13
	if dA == g5 {
		goto bP
	}
	g6 = m.G11
	if dA != g6 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 2 {
		ar = dB
		goto au
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dD {
		dE = dC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dE = g7
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dF <= 1073741823 {
		bC = bA
		dM = aq
		dN = dF
		goto av
	}
	at = bA
	au = aq
aw:
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dO {
		aQ = at
		aR = au
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		aQ = at
		aR = au
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aQ = at
	aR = au
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	bF = 674
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == aS {
		d = aS
		e = bF
		goto a
	}
	dW = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[66])))
	hj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[67])))
	hk = m.Env.PyDict_SetItem(m, w, hi, hj)
	a = m.M
	if 0 <= hk {
		goto bS
	}
	d = w
	e = bF
	goto a
bQ:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	dQ = 670
	if k == 0 {
		i = f
		t = dQ
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(hf)+112))
	aP = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	if aP != 0 {
		goto bT
	}
	fI = 0
	goto G
av:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dN + 1
	at = bC
	au = dM
	goto aw
bU:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dK + 1
bV:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dL {
		at = bB
		au = as
		goto aw
	}
	bC = bB
	dM = as
	dN = dL
	goto av
au:
	if ar < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g8 = m.G1
	g9 = m.G34
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, g8+106415, b)
	a = m.M
	d = f
	e = 670
	goto a
bP:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dG == 2 {
		goto bU
	}
	ar = dG
	goto au
bW:
	dH = 670
	if ar < 0 {
		d = f
		e = dH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	dI = m.G1
	if ar == 1 {
		goto bX
	}
	dJ = 29040
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI + dJ
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dI+55460, b+16)
	a = m.M
	d = f
	e = dH
	goto a
bX:
	dJ = 106951
	goto bY
bT:
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE == 0 {
		fI = 1
		goto G
	}
	dT = 0
	hg = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hh = Fn6741(m, hg, 2)
	a = m.M
	if !(dT <= hh) {
		d = dT
		e = 670
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto ay
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aQ = bE
	aR = aP
	goto C
bS:
	av = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	hm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	hn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[60])))
	ho = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[72])))
	aT = Fn6233(m, av+816664, 8, hl, c, hm, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	if aT == 0 {
		d = w
		e = bF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = w
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	if aw == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[61])))
	G = Fn6228(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	if G == 0 {
		d = dX
		e = 689
		goto a
	}
	hr = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[73])))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dZ == 0 {
		goto bZ
	}
	ht = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, G, dY)
	a = m.M
	p = ht
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	d0 = 689
	if p != 0 {
		goto b1
	}
	i = 0
	t = d0
	goto b
bZ:
	hu = m.Env.PyObject_GetAttr(m, G, dY)
	a = m.M
	p = hu
	goto b0
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hw = m.G32
	if hv == hw {
		goto b2
	}
	bH = 0
	ax = p
	d7 = b + 104
	d8 = -2147483648
b3:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ay = Fn6235(m, ax, d7, d8, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	Fn6160(m, bH)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	if ay == bI {
		i = bI
		t = d0
		goto b
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[74])))
	W = Fn6705(m, ay, hy)
	a = m.M
	if W != 0 {
		goto a2
	}
	goto Y
b2:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	bH = bG
	ax = aU
	d7 = b + 100
	d8 = 1
	goto b3
a3:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
b6:
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aC
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	az = aV
	eg = b + 100
	bK = bJ
	eh = 1
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aH = b
	goto h
aY:
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = es + 1
b8:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = et + 1
b9:
	hH = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	aW = bN
	aX = R
	aY = hH
	goto aZ
a1:
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aD:
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
ca:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hL
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	aC = m.Env.PyObject_VectorcallMethod(m, hN, b+100, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	if aC == 0 {
		y = aW
		z = aX
		r = aB
		A = aY
		aE = 691
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eE {
		aD = bO
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eE + 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = hO
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eF {
		goto E
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG
	if eG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	hP = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[75])))
	if eH != 0 {
		eI = m.G1
		eJ = eH + -1
		*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[75]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(eI+958820+eJ<<2)+uint32(_consts[76])))
		m.Env.X_Py_NewReference(m, eK)
		a = m.M
		a1 = eK
		goto T
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[77])))
	eL = m.Env.X_PyObject_GC_New(m, hR)
	a = m.M
	if eL != 0 {
		a1 = eL
		goto T
	}
	bP = 0
	eM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eM {
		ac = b
		ad = bP
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eN
	if eN != 0 {
		ac = b
		ad = bP
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = b
	ad = bP
	goto e
aU:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+14034)
	a = m.M
	if hY != 0 {
		goto aG
	}
	eS = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, r, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eS != 0 {
		T = eS
		goto P
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aG
	}
	h0 = m.G1
	h1 = m.G24
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+53150)
	a = m.M
aG:
	T = 0
	goto P
aV:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h5
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e1
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aH = b
	goto h
aS:
	ib = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bS = ib
	goto aT
aP:
	ik = m.G1
	il = m.Env.Py_EnterRecursiveCall(m, ik+14034)
	a = m.M
	if il != 0 {
		goto aH
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, h, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		U = fv
		goto J
	}
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im != 0 {
		goto aH
	}
	in = m.G1
	io = m.G24
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+53150)
	a = m.M
aH:
	U = 0
	goto J
aQ:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aH = b
	goto h
aN:
	fN = 106951
	goto aO
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, h6, b, dF, bS, dG, cG, dH, cH, dI, cI, h7, h8, cJ, h9, ia int32
	var ib, ic, bT, id, ie, ig, cK, ih, ii, dJ, cL, cM, dK, ij, dL, dM int32
	var cN, aQ, aR, ik, il, im, in, dN, dO, dP, io, ip, iq, ir, is, it int32
	var iu, cO, bU, iv, iw, ix, dQ, iy, dR, iz, iA, s, bj, dS, aS, dT int32
	var iB, iC, dU, dV, dW, dX, dY, dZ, bV, aT, iD, d0, d1, bk, iE, cP int32
	var bW, bX, bY, d2, bZ, n, bl, d3, bm, d4, c, g, h, e, d, r int32
	var f, j, iF, iG, d5, iH, cQ, d6, cR, d7, d8, cS, cT, d9, ea, iI int32
	var iJ, iK, b0, eb, ec, iL, bn, iM, iN, iO, iP, cU, ed, ee, ef, iQ int32
	var iR, iS, u, eg, v, eh, an, ei, ej, ek, el, em, en, iT, cV, iU int32
	var bo, eo, ep, iV, iW, iX, eq, iY, bp, iZ, i0, i1, i2, i3, cW, er int32
	var i4, es, et, i5, i6, i7, i8, H, eu, I, ev, ay, ew, i9, ja, jb int32
	var ao, jc, ex, jd, ey, je, jf, b1, jg, cX, ez, eA, jh, bq, eB, eC int32
	var eD, ji, cY, jj, br, eE, eF, jk, jl, jm, jn, jo, eG, K, jp, eH int32
	var jq, eI, jr, js, bs, eJ, b2, eK, eL, eM, eN, eO, cZ, eP, bt, eQ int32
	var c0, eR, eS, c1, eT, eU, eV, eW, b3, c2, c3, c4, c5, jt, c6, L int32
	var ju, eX, jv, eY, jw, jx, b4, eZ, e0, aU, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, i, N, fa, fb, fc, jy, c7, jz, bu, fd, fe, jA, jB int32
	var jC, ff, J, jD, fg, jE, fh, jF, jG, aV, fi, jH, jI, c8, c9, fj int32
	var fk, fl, fm, bv, fn, aW, fo, fp, o, fq, fr, fs, ft, fu, fv, b5 int32
	var fw, fx, fy, jJ, jK, p, fz, fA, fB, jL, jM, fC, fD, b6, fE, jN int32
	var fF, da, fG, fH, bw, jO, jP, jQ, jR, db, fI, fJ, fK, jS, jT, jU int32
	var b7, fL, dc, fM, fN, dd, fO, bx, by, fP, fQ, t, fR, fS, jV, de int32
	var az, bz, fT, jW, jX, fU, fV, fW, fX, fY, k, q, fZ, f0, f1, f2 int32
	var f3, jY, df, jZ, bA, f4, f5, j0, j1, j2, f6, O, j3, j4, dg, dh int32
	var f7, f8, f9, ga, aX, bB, gb, gc, gd, l, ge, gf, gg, gh, di, gi int32
	var gj, gk, j5, dj, j6, bC, gl, gm, j7, j8, j9, gn, P, ka, gp, kb int32
	var gq, kc, kd, aA, gr, gs, gt, gu, gv, gw, ke, kf, b8, gx, gy, gz int32
	var kg, dk, kh, bD, gA, gB, ki, kj, kk, gC, Q, kl, gD, km, gE, kn int32
	var ko, aB, gF, gG, gH, gI, gJ, gK, kp, kq, b9, gL, gM, aC, gN, gO int32
	var gP, gQ, aD, gR, gS, gT, gU, gV, gW, gX, dl, dm, dn, aE, gY, gZ int32
	var g0, g1, aF, g2, g3, g4, g5, g6, g7, g8, g9, R, w, S, T, U int32
	var V, W, X, Y, Z, aa, ha, hb, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, do, dp, dq, hc, dr, ds, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, kr, hm, hn, ks, kt, ku, ho, hp, hq, hr, dt int32
	var du, dv, dw, dx, dy, dz, dA, hs, dB, dC, dD, ht, ab, ac, ad, ae int32
	var af, ag, ah, ai, ap, aj, ak, al, am, hu, hv, hw, hx, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, hy, hz, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, hA int32
	var hB, x, y, z, A, B, C, D, E, F, a9, ba, bb, bc, bd, bE int32
	var be, bf, bg, bh, bi, hC, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var hD, hE, G, aq, ar, as, at, au, av, aw, ax, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, cz, hT, hU, cA, hV, hW, cB int32
	var hX, hY, bP, cC, kv, kw, kx, cD, hZ, h0, cE, h1, h2, cF, h3, h4 int32
	var h5, bQ, bR int32
	var ky, kz int64
	_, _, _, _, _, _, _, _, _, _, _ = ic, ig, is, iP, iS, i2, i7, jR, jU, ku, kx
	dE = 0
	h6 = m.G0
	b = h6 - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	dF = m.G1
	ky = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kz
	if l3 == dE {
		goto S
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto d
	}
	if bS == 0 {
		goto S
	}
	dG = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto T
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 57696
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bT + 29040
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_Format(m, ie, bT+106331, b+16)
	a = m.M
g:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cE == 0 {
		goto o
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < h1 {
		goto o
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = h2
	if h2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
o:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cF == 0 {
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < h3 {
		goto p
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = h4
	if h4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
p:
	h5 = m.G1
	Fn6255(m, h5+57660, 2524, h5+2714)
	a = m.M
	bQ = b
	bR = 0
h:
	m.G0 = bQ + 240
	return bR
d:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cD == 0 {
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hZ {
		goto g
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = h0
	if h0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC + 57696
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC + 29040
	kv = m.G16
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, cC+106331, b+176)
	a = m.M
	goto d
aY:
	bP = aQ + 2
	goto e
aZ:
	bP = aQ + 3
	goto e
q:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dO != 0 {
		goto a0
	}
	dP = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP + 57696
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = m.G16
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, dP+96443, b+48)
	a = m.M
	goto d
U:
	dJ = (2 - l2) & 3
	if dJ == 0 {
		cN = l2
		goto a1
	}
	cL = l2
	cM = b + 224 + l2<<2
	dK = dJ
a2:
	ij = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ij == 0 {
		bP = cL
		goto e
	}
	dL = cL + 1
	dM = dK + -1
	if dM != 0 {
		cL = dL
		cM = cM + 4
		dK = dM
		goto a2
	}
	cN = dL
a1:
	if uint32(l2+1) < 3 {
		goto q
	}
	aQ = cN
	aR = b + 224 + cN<<2
a3:
	ik = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ik == 0 {
		bP = aQ
		goto e
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if il != 0 {
		goto a4
	}
	bP = aQ + 1
	goto e
aV:
	cK = 0
	ih = m.G1
	ii = Fn6687(m, l3, dG, b+208, cK, b+224, l2, bS, ih+57696, cK)
	a = m.M
	if ii < cK {
		goto d
	}
	goto U
S:
	if l2 != 2 {
		goto aX
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ + 57696
	h9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h9
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, cJ+96443, b)
	a = m.M
	goto d
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = 0
	h7 = m.G1
	h8 = Fn6687(m, l3, dG, b+208, cI, b+224, l2, bS, h7+57696, cI)
	a = m.M
	if h8 < cI {
		goto d
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto U
aW:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dH {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dH + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cG
	goto T
a4:
	im = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if im == 0 {
		goto aY
	}
	in = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if in == 0 {
		goto aZ
	}
	dN = aQ + 4
	if dN != 2 {
		aQ = dN
		aR = aR + 16
		goto a3
	}
	goto q
a0:
	it = m.G5
	iu = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bU = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < bU {
		goto V
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = bU + 1
	if bU == 1073741823 {
		goto V
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = bU + 2
V:
	ix = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[81])))
	iy = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dR == 0 {
		goto a7
	}
	iz = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, cO, dQ)
	a = m.M
	s = iz
a8:
	bj = 0
	dS = m.G5
	if s != 0 {
		goto a9
	}
	aS = 0
	a9 = b
	ba = aS
	bb = aS
	bc = dS
	bd = bj
	bE = 2529
	be = dS
	bf = aS
	bg = aS
	bh = aS
	bi = aS
i:
	hC = m.G1
	Fn6255(m, hC+57660, bE, hC+2714)
	a = m.M
	if bc == 0 {
		G = a9
		aq = ba
		ar = bb
		as = bd
		at = be
		au = bf
		av = bg
		aw = bh
		ax = bi
		goto j
	}
	bF = a9
	bG = ba
	bH = bb
	bI = bc
	bJ = bd
	bK = be
	bL = bf
	bM = bg
	bN = bh
	bO = bi
W:
	hD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hD {
		G = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		av = bM
		aw = bN
		ax = bO
		goto j
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hE
	if hE != 0 {
		G = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		av = bM
		aw = bN
		ax = bO
		goto j
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	G = bF
	aq = bG
	ar = bH
	as = bJ
	at = bK
	au = bL
	av = bM
	aw = bN
	ax = bO
j:
	if at == 0 {
		goto r
	}
	hF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hF {
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hG
	if hG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	if aq == 0 {
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hH {
		goto s
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hI
	if hI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if au == 0 {
		goto t
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hJ {
		goto t
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hK
	if hK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hL {
		goto u
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hM
	if hM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if ar == 0 {
		goto v
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hN {
		goto v
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hO
	if hO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	if aw == 0 {
		goto w
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hP {
		goto w
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hQ
	if hQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if ax == 0 {
		goto x
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hR {
		goto x
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hS
	if hS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	cz = *(*int32)(unsafe.Add(a, uint32(G)+224))
	if cz == 0 {
		goto y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hT {
		goto y
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hU
	if hU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(G)+228))
	if cA == 0 {
		goto z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hV {
		goto z
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hW
	if hW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
z:
	cB = *(*int32)(unsafe.Add(a, uint32(G)+232))
	if cB == 0 {
		bQ = G
		bR = as
		goto h
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hX {
		bQ = G
		bR = as
		goto h
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hY
	if hY != 0 {
		bQ = G
		bR = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	bQ = G
	bR = as
	goto h
a7:
	iA = m.Env.PyObject_GetAttr(m, cO, dQ)
	a = m.M
	s = iA
	goto a8
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iB = m.G11
	if dT == iB {
		goto ba
	}
	iC = m.G13
	if dT != iC {
		goto bb
	}
ba:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if dU <= 1073741823 {
		goto bc
	}
	bZ = 0
	n = s
	bl = 0
A:
	d3 = b + 212
	bm = 0
	d4 = m.G5
	c = d4
	g = d4
	h = bm
	e = bm
	d = bm
	r = bZ
	f = bm
	j = bm
c:
	if bl != 0 {
		goto bd
	}
	iF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iG = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iF != iG {
		goto be
	}
	if d5 <= r {
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(iH+r<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if d6 < 1073741824 {
		d8 = d6
		cS = cQ
		goto X
	}
	cT = cQ
Y:
	i = cT
	N = r + 1
bf:
	if j == 0 {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fa {
		goto B
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	if fb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	fc = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[60])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[82])))
	jz = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, jy, c7, jz)
	a = m.M
	if bu == 0 {
		goto bg
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fd {
		J = bu
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fd + 1
	J = bu
Z:
	jD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[83])))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fh == 0 {
		goto bh
	}
	jF = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, i, fg)
	a = m.M
	aV = jF
bi:
	fi = 2530
	if aV != 0 {
		goto bj
	}
	dB = J
	dC = fi
	dD = 0
aa:
	ht = 0
	ab = dB
	ac = g
	ad = dC
	ae = c
	af = h
	ag = e
	ah = d
	ai = ht
	ap = n
	aj = f
	ak = i
	al = dD
	am = ht
f:
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto ab
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if am == 0 {
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		a4 = ah
		a5 = ai
		a6 = aj
		a7 = ak
		a8 = al
		goto l
	}
	hw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hw {
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		a4 = ah
		a5 = ai
		a6 = aj
		a7 = ak
		a8 = al
		goto l
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hx
	if hx != 0 {
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		a4 = ah
		a5 = ai
		a6 = aj
		a7 = ak
		a8 = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
	a2 = af
	a3 = ag
	a4 = ah
	a5 = ai
	a6 = aj
	a7 = ak
	a8 = al
l:
	if aY == 0 {
		aG = aZ
		aH = a0
		aI = a1
		aJ = a2
		aK = a3
		aL = a4
		aM = a5
		aN = a6
		aO = a7
		aP = a8
		goto C
	}
	co = aY
	cp = aZ
	cq = a0
	cr = a1
	cs = a2
	ct = a3
	cu = a4
	cv = a5
	cw = a6
	cx = a7
	cy = a8
bk:
	hy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hy {
		aG = cp
		aH = cq
		aI = cr
		aJ = cs
		aK = ct
		aL = cu
		aM = cv
		aN = cw
		aO = cx
		aP = cy
		goto C
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hz
	if hz != 0 {
		aG = cp
		aH = cq
		aI = cr
		aJ = cs
		aK = ct
		aL = cu
		aM = cv
		aN = cw
		aO = cx
		aP = cy
		goto C
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	aG = cp
	aH = cq
	aI = cr
	aJ = cs
	aK = ct
	aL = cu
	aM = cv
	aN = cw
	aO = cx
	aP = cy
C:
	if aP == 0 {
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		C = aL
		D = aM
		E = aN
		F = aO
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hA {
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		C = aL
		D = aM
		E = aN
		F = aO
		goto a
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hB
	if hB != 0 {
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		C = aL
		D = aM
		E = aN
		F = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	x = aG
	y = aH
	z = aI
	A = aJ
	B = aK
	C = aL
	D = aM
	E = aN
	F = aO
a:
	a9 = b
	ba = F
	bb = E
	bc = x
	bd = bj
	bE = y
	be = z
	bf = A
	bg = B
	bh = C
	bi = D
	goto i
ac:
	hs = 0
	dB = hs
	dC = 2530
	dD = hs
	goto aa
D:
	ab = dt
	ac = g
	ad = du
	ae = c
	af = o
	ag = dv
	ah = dw
	ai = dx
	ap = n
	aj = dy
	ak = i
	al = dz
	am = dA
	goto f
ad:
	hr = 0
	dt = ho
	du = hp
	dv = e
	dw = d
	dx = hr
	dy = f
	dz = hq
	dA = hr
	goto D
ae:
	hk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hk {
		goto af
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hl
	if hl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	kr = Fn6738(m)
	a = m.M
	if kr != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hj
	hm = m.G1
	if az != 0 {
		goto bm
	}
	hn = 29040
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hm + hn
	ks = m.G34
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, hm+55460, b+96)
	a = m.M
bl:
	ho = az
	hp = 2531
	hq = 0
	goto ad
ag:
	dt = hd
	du = he
	dv = q
	dw = hf
	dx = hg
	dy = k
	dz = hh
	dA = hi
	goto D
E:
	ds = 0
	hd = ds
	he = 2532
	hf = d
	hg = ds
	hh = dr
	hi = ds
	goto ag
F:
	hc = 0
	hd = do
	he = dp
	hf = l
	hg = hc
	hh = dq
	hi = hc
	goto ag
m:
	do = 0
	dp = cm
	dq = cn
	goto F
ah:
	cm = 2533
	cn = di
	goto m
G:
	cl = 0
	if ci == cl {
		aY = ca
		aZ = cb
		a0 = cc
		a1 = cd
		a2 = ce
		a3 = cf
		a4 = cg
		a5 = ch
		a6 = cj
		a7 = ck
		a8 = cl
		goto l
	}
	ab = ca
	ac = cb
	ad = cc
	ae = cd
	af = ce
	ag = cf
	ah = cg
	ai = ch
	ap = ci
	aj = cj
	ak = ck
	al = cl
	am = cl
	goto f
b:
	ha = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ca = 0
	cb = T
	cc = U
	cd = V
	ce = R
	cf = W
	cg = X
	ch = Y
	ci = Z
	cj = aa
	ck = S
	goto G
aj:
	if 1073741823 < cP {
		bZ = bW
		n = bX
		bl = bY
		goto A
	}
	d2 = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d2
	if d2 != 0 {
		bZ = bW
		n = bX
		bl = bY
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bZ = bW
	n = bX
	bl = bY
	goto A
bb:
	dX = 2529
	dY = 0
	dZ = m.G5
	bV = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bV != 0 {
		goto bo
	}
	aT = 0
	R = aT
	w = s
	S = dY
	T = dZ
	U = dX
	V = dZ
	W = aT
	X = aT
	Y = aT
	Z = aT
	aa = aT
	goto b
bc:
	dV = dU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	dW = 0
	cP = dV
	bW = dW
	bX = s
	bY = dW
	goto aj
bo:
	iD = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iD)+112))
	d1 = m.G5
	if d0 == 0 {
		bk = 0
		R = bk
		w = s
		S = dY
		T = d1
		U = dX
		V = d1
		W = bk
		X = bk
		Y = bk
		Z = bV
		aa = bk
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(s)))
	cP = iE
	bW = -1
	bX = bV
	bY = d0
	goto aj
k:
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		goto ak
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	iL = m.G5
	if g == iL {
		goto bp
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bn == 3 {
		goto bq
	}
	if bn < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	iM = m.G1
	iN = m.G34
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, iM+106415, b+144)
	a = m.M
	x = g
	y = 2540
	z = c
	A = h
	B = e
	C = d
	D = 0
	E = f
	F = j
	goto a
bd:
	d9 = m.T0[bl].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if d9 != 0 {
		i = d9
		N = r
		goto bf
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto k
	}
	iI = m.G15
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = Fn6292(m, ea, iJ)
	a = m.M
	if iK != 0 {
		goto bs
	}
	b0 = 0
	ab = b0
	ac = g
	ad = 2529
	ae = c
	af = h
	ag = e
	ah = d
	ai = b0
	ap = n
	aj = f
	ak = j
	al = b0
	am = b0
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(cS))) = d8 + 1
	cT = cS
	goto Y
be:
	if d5 <= r {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n+16+r<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < d7 {
		cT = cR
		goto Y
	}
	d8 = d7
	cS = cR
	goto X
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = b4
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = u
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = v
	if g != 0 {
		bF = b
		bG = v
		bH = u
		bI = g
		bJ = aU
		bK = c
		bL = h
		bM = e
		bN = d
		bO = an
		goto W
	}
	G = b
	aq = v
	ar = u
	as = aU
	at = c
	au = h
	av = e
	aw = d
	ax = an
	goto j
al:
	R = h
	w = e1
	S = e2
	T = e4
	U = e5
	V = c
	W = e
	X = d
	Y = e6
	Z = e7
	aa = e3
	goto b
H:
	ju = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[84])))
	jv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eY == 0 {
		goto bw
	}
	jw = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, L, eX)
	a = m.M
	b4 = jw
bx:
	if b4 != 0 {
		goto by
	}
	co = L
	cp = g
	cq = 2541
	cr = c
	cs = h
	ct = e
	cu = d
	cv = an
	cw = u
	cx = v
	cy = 0
	goto bk
bp:
	iY = m.G5
	if c == iY {
		goto bz
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 3 {
		goto bA
	}
	if bp < 4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	iZ = m.G1
	i0 = m.G34
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, iZ+106415, b+112)
	a = m.M
	i3 = m.G5
	x = i3
	y = 2543
	z = c
	A = h
	B = e
	C = d
	D = 0
	E = f
	F = j
	goto a
bq:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eg + 1
bC:
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eh + 1
bD:
	an = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ei + 1
bE:
	if f == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	en = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[60])))
	cV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[85])))
	iU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, iT, cV, iU)
	a = m.M
	if bo == 0 {
		goto bF
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eo {
		L = bo
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eo + 1
	L = bo
	goto H
br:
	cU = 0
	ed = 2540
	if bn < cU {
		x = g
		y = ed
		z = c
		A = h
		B = e
		C = d
		D = cU
		E = f
		F = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	ee = m.G1
	if bn == 1 {
		goto bG
	}
	ef = 29040
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee + ef
	iQ = m.G34
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, ee+55460, b+160)
	a = m.M
	x = g
	y = ed
	z = c
	A = h
	B = e
	C = d
	D = cU
	E = f
	F = j
	goto a
bG:
	ef = 106951
	goto bH
bF:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto am
	}
	iV = m.G20
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, ep, iW)
	a = m.M
	if iX != 0 {
		goto bI
	}
	a9 = b
	ba = v
	bb = u
	bc = g
	bd = bj
	bE = 2541
	be = c
	bf = h
	bg = e
	bh = d
	bi = an
	goto i
am:
	eq = Fn6258(m, cV)
	a = m.M
	if eq != 0 {
		L = eq
		goto H
	}
	a9 = b
	ba = v
	bb = u
	bc = g
	bd = bj
	bE = 2541
	be = c
	bf = h
	bg = e
	bh = d
	bi = an
	goto i
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
an:
	x = c6
	y = 2545
	z = c6
	A = h
	B = e
	C = d
	D = 0
	E = f
	F = j
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b3)+24)) = c2
	jt = m.G5
	bF = b
	bG = c3
	bH = c4
	bI = jt
	bJ = b3
	bK = c
	bL = h
	bM = e
	bN = d
	bO = c5
	goto W
ao:
	*(*int32)(unsafe.Add(a, uint32(c1))) = eT + 1
	b3 = eS
	c2 = c1
	c3 = eW
	c4 = eU
	c5 = eV
	goto K
bz:
	eD = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[60])))
	cY = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[85])))
	jj = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cY, jj)
	a = m.M
	if br == 0 {
		goto bJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eE {
		K = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eE + 1
	K = br
ap:
	jp = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[86])))
	jq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eI == 0 {
		goto bK
	}
	jr = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, K, eH)
	a = m.M
	bs = jr
bL:
	eJ = m.G5
	if bs != 0 {
		goto bM
	}
	b2 = 0
	ab = b2
	ac = eJ
	ad = 2545
	ae = eJ
	af = h
	ag = e
	ah = d
	ai = b2
	ap = K
	aj = f
	ak = j
	al = b2
	am = b2
	goto f
bA:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eu + 1
bN:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ev + 1
bO:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
bP:
	Fn6160(m, f)
	a = m.M
	Fn6160(m, j)
	a = m.M
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[85])))
	jb = m.G5
	ao = Fn6228(m, ja)
	a = m.M
	if ao != 0 {
		goto bQ
	}
	a9 = b
	ba = I
	bb = H
	bc = jb
	bd = bj
	bE = 2544
	be = c
	bf = h
	bg = e
	bh = d
	bi = ay
	goto i
bB:
	cW = 0
	er = 2543
	i4 = m.G5
	if bp < cW {
		x = i4
		y = er
		z = c
		A = h
		B = e
		C = d
		D = cW
		E = f
		F = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	es = m.G1
	if bp == 1 {
		goto bR
	}
	et = 29040
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = es + et
	i5 = m.G34
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, es+55460, b+128)
	a = m.M
	i8 = m.G5
	x = i8
	y = er
	z = c
	A = h
	B = e
	C = d
	D = cW
	E = f
	F = j
	goto a
bR:
	et = 106951
	goto bS
bQ:
	jc = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[87])))
	jd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ey == 0 {
		goto bT
	}
	je = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, ao, ex)
	a = m.M
	b1 = je
bU:
	jg = m.G5
	if b1 != 0 {
		goto bV
	}
	cX = 0
	ab = cX
	ac = jg
	ad = 2544
	ae = c
	af = h
	ag = e
	ah = d
	ai = ay
	ap = ao
	aj = H
	ak = I
	al = cX
	am = cX
	goto f
bT:
	jf = m.Env.PyObject_GetAttr(m, ao, ex)
	a = m.M
	b1 = jf
	goto bU
bV:
	ez = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ez {
		goto aq
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eA
	if eA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	jh = m.G5
	bq = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bq == 0 {
		e1 = b1
		e2 = I
		e3 = H
		e4 = jh
		e5 = 2544
		e6 = ay
		e7 = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = b1
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = H
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if eC < 1073741824 {
		eS = bq
		c1 = I
		eT = eC
		eU = H
		eV = ay
		eW = I
		goto ao
	}
	b3 = bq
	c2 = I
	c3 = I
	c4 = H
	c5 = ay
	goto K
bJ:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto bX
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.G5
	jn = m.Env.PyErr_GivenExceptionMatches(m, eF, jl)
	a = m.M
	if jn == 0 {
		c6 = jm
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	jo = m.G5
	eG = Fn6258(m, cY)
	a = m.M
	if eG == 0 {
		c6 = jo
		goto an
	}
	K = eG
	goto ap
bK:
	js = m.Env.PyObject_GetAttr(m, K, eH)
	a = m.M
	bs = js
	goto bL
bM:
	eK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eK {
		goto ar
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eL
	if eL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	eM = 2545
	eN = 0
	eO = m.G5
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		R = h
		w = bs
		S = j
		T = eO
		U = eM
		V = eO
		W = e
		X = d
		Y = eN
		Z = 0
		aa = f
		goto b
	}
	eP = m.G5
	bt = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bt == 0 {
		R = h
		w = bs
		S = j
		T = eP
		U = eM
		V = eP
		W = e
		X = d
		Y = eN
		Z = cZ
		aa = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = bs
	eQ = 0
	c0 = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741824 <= eR {
		b3 = bt
		c2 = c0
		c3 = j
		c4 = f
		c5 = eQ
		goto K
	}
	eS = bt
	c1 = c0
	eT = eR
	eU = f
	eV = eQ
	eW = j
	goto ao
bw:
	jx = m.Env.PyObject_GetAttr(m, L, eX)
	a = m.M
	b4 = jx
	goto bx
by:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto as
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	aU = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aU != 0 {
		goto bt
	}
	e1 = b4
	e2 = v
	e3 = u
	e4 = g
	e5 = 2541
	e6 = an
	e7 = 0
	goto al
bg:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto bY
	}
	jA = m.G20
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, fe, jB)
	a = m.M
	if jC == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	ff = Fn6258(m, c7)
	a = m.M
	if ff == 0 {
		goto ac
	}
	J = ff
	goto Z
bh:
	jG = m.Env.PyObject_GetAttr(m, i, fg)
	a = m.M
	aV = jG
	goto bi
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jI = m.G32
	if jH == jI {
		goto bZ
	}
	bv = J
	fn = -2147483646
	aW = 0
	fo = d3
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	fp = 0
	o = Fn6235(m, bv, fo, fn, fp)
	a = m.M
	if aW == fp {
		goto L
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fs {
		goto at
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ft
	if ft != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
at:
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fu {
		goto au
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fv
	if fv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
au:
	b5 = 0
	if o != 0 {
		goto b1
	}
	dB = 0
	dC = fi
	dD = b5
	goto aa
bZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fj {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fj + 1
b2:
	fk = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fk {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fk + 1
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	bv = c8
	fn = 3
	aW = c9
	fo = b + 208
	goto b0
b1:
	if h == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fy + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iu
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	p = m.Env.PyObject_VectorcallMethod(m, jK, b+208, int32(-2147483645), int32(0))
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fz {
		goto aw
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	if fA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if p == 0 {
		ho = 0
		hp = 2531
		hq = b5
		goto ad
	}
	fB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G13
	if fB == jL {
		goto b5
	}
	jM = m.G11
	if fB != jM {
		goto b6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fC != 2 {
		bw = fC
		goto ax
	}
	fD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fE {
		fF = fD
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fE + 1
	jN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fF = jN
b7:
	da = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(da)))
	if fG <= 1073741823 {
		fN = fG
		dd = da
		fO = b6
		goto ay
	}
	bx = da
	by = b6
az:
	fP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fP {
		k = bx
		q = by
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fQ
	if fQ == 0 {
		fW = p
		fX = bx
		fY = by
		goto aA
	}
	k = bx
	q = by
n:
	if e == 0 {
		goto N
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fZ {
		goto N
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f0
	if f0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if f == 0 {
		goto O
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f1 {
		goto O
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	if f2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	f3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[60])))
	df = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[89])))
	jZ = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, jY, df, jZ)
	a = m.M
	if bA == 0 {
		goto b8
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f4 {
		O = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = f4 + 1
	O = bA
aB:
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j4 = m.G32
	if j3 == j4 {
		goto b9
	}
	aX = 0
	bB = O
	gb = -2147483647
	gc = d3
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	gd = 0
	l = Fn6235(m, bB, gc, gb, gd)
	a = m.M
	if aX == gd {
		goto P
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ge {
		goto P
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gf
	if gf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aC:
	di = 0
	if l == di {
		dr = di
		goto E
	}
	if d == 0 {
		goto Q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto Q
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	gk = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[60])))
	dj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[85])))
	j6 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, j5, dj, j6)
	a = m.M
	if bC == 0 {
		goto cb
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gl {
		P = bC
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gl + 1
	P = bC
aD:
	ka = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[84])))
	kb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gq == 0 {
		goto cc
	}
	kc = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, P, gp)
	a = m.M
	aA = kc
cd:
	if aA != 0 {
		goto ce
	}
	dl = P
	dm = 2533
	dn = 0
aE:
	R = o
	w = dl
	S = i
	T = g
	U = dm
	V = c
	W = q
	X = l
	Y = dn
	Z = n
	aa = k
	goto b
aA:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	k = fX
	q = fY
	goto n
cf:
	fR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fR {
		goto aF
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fS
	if fS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	jV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	de = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	az = m.T0[de].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if az != 0 {
		goto cg
	}
	hj = 0
	goto ae
aG:
	R = o
	w = p
	S = i
	T = g
	U = 2531
	V = c
	W = e
	X = d
	Y = 0
	Z = n
	aa = f
	goto b
b6:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cf
	}
	goto aG
ay:
	*(*int32)(unsafe.Add(a, uint32(dd))) = fN + 1
	bx = dd
	by = fO
	goto az
ch:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fL + 1
ci:
	dc = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= fM {
		bx = dc
		by = b7
		goto az
	}
	fN = fM
	dd = dc
	fO = b7
	goto ay
ax:
	if bw < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jO = m.G1
	jP = m.G34
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+106415, b+64)
	a = m.M
	goto aG
b5:
	fH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fH == 2 {
		goto ch
	}
	bw = fH
	goto ax
cj:
	db = 0
	fI = 2531
	if bw < db {
		R = o
		w = p
		S = i
		T = g
		U = fI
		V = c
		W = e
		X = d
		Y = db
		Z = n
		aa = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	fJ = m.G1
	if bw == 1 {
		goto ck
	}
	fK = 29040
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fJ + fK
	jS = m.G34
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, fJ+55460, b+80)
	a = m.M
	R = o
	w = p
	S = i
	T = g
	U = fI
	V = c
	W = e
	X = d
	Y = db
	Z = n
	aa = f
	goto b
ck:
	fK = 106951
	goto cl
cg:
	bz = m.T0[de].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bz == 0 {
		hj = 1
		goto ae
	}
	fT = 0
	jW = m.T0[de].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jX = Fn6741(m, jW, 2)
	a = m.M
	if !(fT <= jX) {
		dt = az
		du = 2531
		dv = e
		dw = d
		dx = fT
		dy = f
		dz = bz
		dA = t
		goto D
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fU {
		k = bz
		q = az
		goto n
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fV
	if fV != 0 {
		k = bz
		q = az
		goto n
	}
	fW = t
	fX = bz
	fY = az
	goto aA
b8:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cm
	}
	j0 = m.G20
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, f5, j1)
	a = m.M
	if j2 == 0 {
		dr = b5
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	f6 = Fn6258(m, df)
	a = m.M
	if f6 == 0 {
		dr = b5
		goto E
	}
	O = f6
	goto aB
b9:
	dg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < f7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = f7 + 1
cn:
	f8 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < f8 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = f8 + 1
co:
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f9 {
		goto aH
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ga
	if ga != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	aX = dh
	bB = dg
	gb = 2
	gc = b + 208
	goto ca
cb:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto cp
	}
	j7 = m.G20
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gm, j8)
	a = m.M
	if j9 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	gn = Fn6258(m, dj)
	a = m.M
	if gn == 0 {
		goto ah
	}
	P = gn
	goto aD
cc:
	kd = m.Env.PyObject_GetAttr(m, P, gp)
	a = m.M
	aA = kd
	goto cd
aI:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	c = g9
	g = g7
	h = o
	e = q
	d = l
	r = N
	f = k
	j = i
	goto c
aJ:
	aF = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aF != 0 {
		goto cq
	}
	cm = 2535
	cn = 0
	goto m
R:
	gY = 0
	gZ = Fn6871(m, l, aE)
	a = m.M
	if gY <= gZ {
		goto cr
	}
	do = aE
	dp = 2534
	dq = gY
	goto F
aK:
	cm = 2536
	cn = 0
	goto m
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aL
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	gt = 0
	gu = Fn6847(m, q, aA)
	a = m.M
	if !(gt <= gu) {
		do = aA
		dp = 2533
		dq = gt
		goto F
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gv {
		goto aM
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gw
	if gw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if gu == 0 {
		goto cs
	}
	ke = m.G5
	if g == ke {
		goto aJ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(kf) < 3 {
		goto ct
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gx {
		aE = b8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gx + 1
	aE = b8
	goto R
cs:
	gz = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[60])))
	dk = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[85])))
	kh = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, kg, dk, kh)
	a = m.M
	if bD == 0 {
		goto cu
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gA {
		Q = bD
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gA + 1
	Q = bD
aN:
	kl = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[87])))
	km = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if gE == 0 {
		goto cv
	}
	kn = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, Q, gD)
	a = m.M
	aB = kn
cw:
	if aB != 0 {
		goto cx
	}
	ca = Q
	cb = g
	cc = 2536
	cd = c
	ce = o
	cf = q
	cg = l
	ch = 0
	ci = n
	cj = k
	ck = i
	goto G
ct:
	gy = Fn6685(m, g, 2)
	a = m.M
	if gy != 0 {
		aE = gy
		goto R
	}
	cm = 2534
	cn = 0
	goto m
cu:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto cy
	}
	ki = m.G20
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, gB, kj)
	a = m.M
	if kk == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	gC = Fn6258(m, dk)
	a = m.M
	if gC == 0 {
		goto aK
	}
	Q = gC
	goto aN
cv:
	ko = m.Env.PyObject_GetAttr(m, Q, gD)
	a = m.M
	aB = ko
	goto cw
cx:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto aO
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	gH = 0
	gI = Fn6847(m, q, aB)
	a = m.M
	if !(gH <= gI) {
		dl = aB
		dm = 2536
		dn = gH
		goto aE
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gJ {
		goto aP
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gK
	if gK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	if gI == 0 {
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	kp = m.G5
	if c == kp {
		goto aQ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(kq) < 3 {
		goto cz
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gL {
		aC = b9
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gL + 1
	aC = b9
aR:
	gN = 0
	gO = Fn6871(m, l, aC)
	a = m.M
	if gN <= gO {
		goto cA
	}
	dl = aC
	dm = 2537
	dn = gN
	goto aE
aS:
	gX = 0
	ca = gX
	cb = g
	cc = gW
	cd = c
	ce = o
	cf = q
	cg = l
	ch = gX
	ci = n
	cj = k
	ck = i
	goto G
aQ:
	aD = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aD != 0 {
		goto cB
	}
	gW = 2538
	goto aS
cz:
	gM = Fn6685(m, c, 2)
	a = m.M
	if gM != 0 {
		aC = gM
		goto aR
	}
	gW = 2537
	goto aS
cA:
	gP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gP {
		goto aT
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gQ
	if gQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aT:
	if gO == 0 {
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	goto aQ
cB:
	gR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gR + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = k
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gS + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = i
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gT {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gT + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = l
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		c = aD
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gV
	if gV != 0 {
		c = aD
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	g7 = g
	g8 = c
	g9 = aD
	goto aI
cr:
	g0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g0 {
		goto aU
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g1
	if g1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aU:
	if gZ == 0 {
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	goto aJ
cq:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g2 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = k
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = i
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = l
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		g = aF
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		g = aF
		h = o
		e = q
		d = l
		r = N
		f = k
		j = i
		goto c
	}
	g7 = aF
	g8 = g
	g9 = c
	goto aI
bm:
	hn = 106951
	goto bn
}
func Fn8099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hS
	jO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 76042
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 29040
	h7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto be
	}
	dp = aj + 7696
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 2 {
		goto bg
	}
	dq = 6
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aj+106331, b)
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
	Fn8042(m, hQ+76028, 58, hQ+1882)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE + 76042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE + 29040
	jL = m.G16
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bE+106331, b+32)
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
	ic = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[94])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95])))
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
	s = Fn8069(m, ao, dA, dB)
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
	Fn8042(m, ho+76028, g, ho+1882)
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
	hU = Fn8089(m, l3, l1+l2<<2, b+64, b+96, l2, bL, hT+76042)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[96])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[96])))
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
	dp = aj + 8377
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
	ie = m.G20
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
	dv = Fn8044(m, b2)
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
	ik = m.G26
	if s == ik {
		goto as
	}
	il = m.G14
	if s == il {
		goto as
	}
	im = m.G5
	if s != im {
		goto bS
	}
as:
	in = m.G26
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[97])))
	n = Fn8039(m, ip)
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
	iP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[94])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[98])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[99])))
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
	P = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[100])))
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
	iz = m.G26
	if c == iz {
		goto aD
	}
	iA = m.G14
	if c == iA {
		goto aD
	}
	iB = m.G5
	if c != iB {
		goto cb
	}
aD:
	iC = m.G26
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
	au = Fn8069(m, at, dY, dX)
	a = m.M
	Fn8030(m, b7)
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[101])))
	is = *(*int32)(unsafe.Add(a, uint32(be)+4))
	it = m.G33
	if is == it {
		I = be
		goto ch
	}
	dM = 0
	dN = Fn8100(m, be, ir)
	a = m.M
	if dN == dM {
		aq = dL
		ar = dM
		goto aE
	}
	I = dN
ch:
	dO = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	iw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = Fn8101(m, b+64, iw+89, dP<<25>>31+int32(uint32(dP)>>2)&7)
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
	Fn8102(m, au, 0)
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
	iD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[94])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[104])))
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
	N = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[105])))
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
	iF = m.G20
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
	ee = Fn8044(m, b8)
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
	i1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[94])))
	cj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[106])))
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
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eB, iS)
	a = m.M
	if iT == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eC = Fn8044(m, cg)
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
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, e9, i4)
	a = m.M
	if i5 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fa = Fn8044(m, cj)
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
	jc = m.G23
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
	ji = m.G23
	if ah == ji {
		aF = bk
		goto f
	}
	goto e
cF:
	fy = m.G1
	Fn8042(m, fy+76028, 73, fy+1882)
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
	jn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[94])))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[107])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[108])))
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
	jp = m.G20
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fP, jq)
	a = m.M
	if jr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fQ = Fn8044(m, cu)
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
	jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[94])))
	cv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[109])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[110])))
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
	jy = m.G20
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fY, jz)
	a = m.M
	if jA == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fZ = Fn8044(m, cv)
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
	R = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[111])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[112])))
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
	Fn8102(m, aK, jK)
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
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ek, b, c, el, em, aS, bw, en, eo, ep, bx, eq, aT, B, er int32
	var by, aU, bz, aV, bA, es, i, j, k, bB, et, aW, eu, X, bC, bD int32
	var ev, ew, ex, aX, C, bE, ey, bF, ez, eA, eB, am, bG, eC, eD, eE int32
	var bH, eF, eG, w, eH, eI, Y, Z, bI, bJ, aY, aZ, bK, bL, x, an int32
	var ao, D, eJ, bM, K, bN, bO, bP, bQ, eK, eL, eM, L, aa, bR, bS int32
	var a0, a1, bT, bU, y, ap, aq, E, eN, eO, bV, N, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, eP, ar, b6, b7, a2, a3, a4, b8, b9, a5 int32
	var a6, O, P, ca, as, cb, cc, cd, ce, cf, cg, ch, at, ci, cj, l int32
	var n, o, au, ck, cl, f, g, h, av, cm, cn, z, a7, co, Q, cp int32
	var R, cq, q, d, cr, eQ, a8, eR, ab, cs, ct, eS, eT, eU, cu, r int32
	var eV, cv, eW, cw, eX, eY, e, cx, cy, eZ, e0, e1, e2, cz, e3, cA int32
	var a9, cB, ba, bb, cC, cD, bc, cE, e4, ac, cF, bd, be, cG, e5, cH int32
	var bf, S, e6, e7, e8, aw, bg, cI, bh, cJ, e9, cK, bi, cL, fa, cM int32
	var ad, bj, fb, ax, cN, cO, fc, fd, ay, cP, cQ, cR, cS, cT, cU, az int32
	var cV, ae, cW, cX, fe, bk, ff, af, cY, cZ, fg, fh, fi, c0, s, fj int32
	var c1, fk, c2, fl, fm, p, c3, c4, c5, fn, fo, fp, fq, bl, ag, c6 int32
	var bm, c7, c8, c9, da, db, dc, fr, fs, ft, fu, dd, de, df, dg, fv int32
	var dh, di, dj, dk, aA, aB, ah, ai, dl, dm, dn, do, bn, dp, dq, bo int32
	var dr, ds, dt, du, aC, dv, dw, dx, dy, dz, dA, bp, bq, br, F, aD int32
	var aE, aF, T, aG, dB, dC, dD, t, dE, fw, dF, dG, dH, bs, dI, aj int32
	var dJ, bt, dK, ak, al, dL, bu, dM, dN, dO, dP, aH, dQ, dR, dS, dT int32
	var dU, dV, U, aI, aJ, fx, fy, aK, dW, dX, dY, dZ, d0, d1, aL, A int32
	var aM, G, H, I, J, d2, aN, d3, d4, d5, d6, d7, d8, V, u, W int32
	var aO, d9, ea, eb, ec, aP, ed, ee, aQ, ef, eg, fz, eh, aR, fA, ei int32
	var ej int32
	var bv int64
	_, _, _, _ = eB, eE, fd, fy
	v = 0
	ek = m.G0
	b = ek - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	el = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch el {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		ei = b
		ej = v
	}
ar:
	m.G0 = ei + 64
	return ej
j:
	fA = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	ei = aR
	ej = fA
	goto ar
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8170(m, l0)
	a = m.M
	aR = b
	goto j
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	fz = *(*int32)(unsafe.Add(a, uint32(V)+88))
	if fz == 0 {
		goto a
	}
	eh = m.G1
	Fn8350(m)
	a = m.M
	Fn8159(m, eh+43137, W, eh+1010)
	a = m.M
	goto a
h:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aM
	if aN == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if J == 0 {
		V = A
		u = G
		W = H
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		V = A
		u = G
		W = H
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		V = A
		u = G
		W = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	V = A
	u = G
	W = H
	goto d
R:
	A = l1
	aM = f
	G = 0
	H = 314
	I = g
	J = h
	goto h
i:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if F == aG {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	dD = *(*int32)(unsafe.Add(a, uint32(T)+92))
	t = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	if t == dE {
		goto as
	}
	fw = m.G5
	if t != fw {
		goto at
	}
as:
	dF = 0
	if t == dF {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	dK = 0
	ak = dK
	al = dK
	dL = dF
au:
	Fn8335(m, T, b+44, b+40, b+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dM {
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dN
	if dN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dL
	if aH == dO {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ak == 0 {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 0 {
		goto T
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if fx == U {
		goto T
	}
	fy = m.Env.PyException_SetTraceback(m, aJ, U)
	a = m.M
T:
	aK = *(*int32)(unsafe.Add(a, uint32(T)+88))
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = aJ
	if aK == 0 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aI == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	A = T
	aM = aD
	G = aL
	H = 315
	I = aE
	J = aF
	goto h
y:
	F = 0
	aD = bp
	aE = bq
	aF = br
	goto i
U:
	dl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dn {
		goto W
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = do
	if do != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Y:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	if aC == dt {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	if dA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	fv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	if l2 == 0 {
		bp = dd
		bq = de
		br = df
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < di {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	dj = l2
	dk = dd
	aA = dh
	aB = dg
	ah = de
	ai = df
	goto U
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if z != 0 {
		goto aw
	}
	co = 0
	q = co
	d = co
C:
	cr = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[113])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[114])))
	eR = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a8, eR)
	a = m.M
	if ab == 0 {
		goto ax
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		r = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	r = ab
Z:
	eV = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[115])))
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cw == 0 {
		goto ay
	}
	eX = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, r, cv)
	a = m.M
	e = eX
az:
	if e != 0 {
		goto aA
	}
	A = l1
	aM = f
	G = r
	H = 314
	I = g
	J = h
	goto h
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == 0 {
		f = l
		g = n
		h = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ck {
		f = l
		g = n
		h = o
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cl
	if cl != 0 {
		f = l
		g = n
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	f = l
	g = n
	h = o
	goto c
aB:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		l = i
		n = j
		o = k
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ci {
		l = i
		n = j
		o = k
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cj
	if cj != 0 {
		l = i
		n = j
		o = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	l = i
	n = j
	o = k
	goto b
D:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = a6
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	if as == cb {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if P == 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b8
	if l2 == b8 {
		l = a2
		n = a3
		o = a4
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b9 {
		a5 = l2
		a6 = a2
		O = a3
		P = a4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b9 + 1
	a5 = l2
	a6 = a2
	O = a3
	P = a4
	goto D
ao:
	em = m.G5
	if l2 == em {
		goto aC
	}
	aS = 0
	bw = 311
	if l2 == aS {
		V = l1
		u = aS
		W = bw
		goto d
	}
	en = m.G1
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+67988)
	a = m.M
	V = l1
	u = aS
	W = bw
	goto d
aC:
	bx = b + 28
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = eq
aD:
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	if B == 0 {
		goto aE
	}
	er = m.G5
	if B != er {
		goto aF
	}
aE:
	by = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if by != 0 {
		aT = by
		goto aD
	}
	aU = 0
	i = aU
	j = aU
	k = aU
aG:
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[116])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if X == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bC + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	C = X
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if ey != 0 {
		goto aK
	}
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 50509
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, bF+67398, b)
	a = m.M
	l = i
	n = j
	o = k
	goto b
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aM:
	es = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	i = B
	j = aV
	k = es
	goto aG
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aa
	}
	ev = m.G20
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bD, ew)
	a = m.M
	if ex != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	f = i
	g = j
	h = k
	goto c
aa:
	aX = Fn8162(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	if aX == 0 {
		f = i
		g = j
		h = k
		goto c
	}
	C = aX
	goto aJ
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aK:
	am = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if am == 0 {
		bG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG + 74196
		eC = m.G17
		eD = *(*int32)(unsafe.Add(a, uint32(eC)))
		eE = m.Env.PyErr_Format(m, eD, bG+67398, b+16)
		a = m.M
		l = i
		n = j
		o = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		w = am
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	w = eG
aO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eI = m.G32
	if eH == eI {
		goto aP
	}
	x = 0
	an = bx
	ao = -2147483647
	D = w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	bM = 0
	K = Fn8152(m, D, an, ao, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	if x == bM {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	if K == 0 {
		goto aB
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eL = m.G32
	if eK == eL {
		goto aQ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 0
	ap = -2147483646
	aq = bx
	E = eM
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO
	bV = 0
	N = Fn8152(m, E, aq, ap, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if y == bV {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto ac
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto ad
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	if N == b2 {
		f = i
		g = j
		h = k
		goto c
	}
	b3 = Fn8349(m, l0, N, b+60)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto ae
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if b3 == 1 {
		goto aR
	}
	if b3 != 0 {
		l = i
		n = j
		o = k
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a5 = eP
	a6 = i
	O = j
	P = k
	goto D
aP:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
aT:
	aY = 2
	aZ = b + 24
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		x = Z
		an = aZ
		ao = aY
		D = Y
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		x = Z
		an = aZ
		ao = aY
		D = Y
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = Z
	an = aZ
	ao = aY
	D = Y
	goto G
aQ:
	L = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	a0 = 3
	a1 = b + 24
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		y = aa
		ap = a0
		aq = a1
		E = L
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		y = aa
		ap = a0
		aq = a1
		E = L
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = aa
	ap = a0
	aq = a1
	E = L
	goto I
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aR = b
	goto j
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aW:
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if R == 0 {
		q = 0
		d = Q
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		q = R
		d = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cq + 1
	q = R
	d = Q
	goto C
ax:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aX
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, ct, eT)
	a = m.M
	if eU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cu = Fn8162(m, a8)
	a = m.M
	if cu == 0 {
		goto R
	}
	r = cu
	goto Z
ay:
	eY = m.Env.PyObject_GetAttr(m, r, cv)
	a = m.M
	e = eY
	goto az
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	if d == e {
		ax = 1
		goto L
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+84))
	if -1 < e0 {
		goto M
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e1&64 == 0 {
		goto M
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < cz {
		goto ag
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if e3&64 == 0 {
		goto ag
	}
	cA = 1
	if d == e {
		ac = cA
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a9 == 0 {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if 1 <= cB {
		goto aZ
	}
	cF = 0
a0:
	ax = cF
L:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if z == 0 {
		goto ai
	}
	fc = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if fc == q {
		goto ai
	}
	fd = m.Env.PyException_SetTraceback(m, z, q)
	a = m.M
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = z
	if ay == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if q == 0 {
		goto P
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	if ax != 0 {
		goto a1
	}
	A = l1
	aM = f
	G = az
	H = 313
	I = g
	J = h
	goto h
M:
	fb = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ax = fb
	goto L
ag:
	if cz&67108864 == 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bd {
		goto a2
	}
	bj = 0
aj:
	ax = bj
	goto L
e:
	cF = ac
	goto a0
aY:
	bc = d
a3:
	if bc == 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cE != e {
		bc = cE
		goto a3
	}
	ac = cA
	goto e
aZ:
	ba = a9 + 16
	bb = cB + -1
a5:
	cC = *(*int32)(unsafe.Add(a, uint32(ba)))
	cD = base.B2i32(cC == e)
	if cC == e {
		ac = cD
		goto e
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb + -1
		goto a5
	}
	ac = cD
	goto e
a4:
	e4 = m.G23
	ac = base.B2i32(e == e4)
	goto e
a2:
	be = e + 16
	cG = bd
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if d == e5 {
		goto a7
	}
	cH = cG + -1
	if cH != 0 {
		be = be + 4
		cG = cH
		goto a6
	}
	bf = 0
a8:
	S = *(*int32)(unsafe.Add(a, uint32(e+16+bf<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+84))
	if -1 < e7 {
		goto f
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if e8&64 == 0 {
		goto f
	}
	aw = 1
	if d == S {
		ad = aw
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bg == 0 {
		goto a9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if cI < 1 {
		goto f
	}
	bh = bg + 16
	cJ = cI
ba:
	e9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if e9 == S {
		ad = aw
		goto g
	}
	cK = cJ + -1
	if cK == 0 {
		goto f
	}
	bh = bh + 4
	cJ = cK
	goto ba
a7:
	bj = 1
	goto aj
g:
	bj = ad
	goto aj
bb:
	ad = 0
	goto g
f:
	cM = bf + 1
	if cM != bd {
		bf = cM
		goto a8
	}
	goto bb
a9:
	bi = d
bc:
	if bi == 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cL != S {
		bi = cL
		goto bc
	}
	ad = aw
	goto g
bd:
	fa = m.G23
	if S == fa {
		ad = aw
		goto g
	}
	goto f
a1:
	cV = m.G1
	Fn8159(m, cV+43060, 313, cV+1010)
	a = m.M
	Fn8335(m, l1, b+48, b+52, b+56)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW + 1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	cX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[113])))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[114])))
	ff = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bk, ff)
	a = m.M
	if af == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		s = af
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cY + 1
	s = af
ak:
	fj = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[117])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if c2 == 0 {
		goto bg
	}
	fl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	p = fl
bh:
	if p == 0 {
		F = s
		aD = f
		aE = g
		aF = h
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
bi:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fo
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	bl = 0
	ag = m.Env.PyObject_VectorcallMethod(m, fq, b+24, int32(-2147483645), bl)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto Q
	}
	bm = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		c8 = bm
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7
bj:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if ag == 0 {
		F = bl
		aD = f
		aE = g
		aF = h
		goto i
	}
	da = Fn8349(m, l0, ag, b+60)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	if da == 1 {
		goto bk
	}
	if da != 0 {
		F = bl
		aD = f
		aE = g
		aF = h
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dj = fs
	dk = f
	aA = ae
	aB = fr
	ah = g
	ai = h
	goto U
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bl
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cZ, fh)
	a = m.M
	if fi == 0 {
		bp = f
		bq = g
		br = h
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	c0 = Fn8162(m, bk)
	a = m.M
	if c0 == 0 {
		bp = f
		bq = g
		br = h
		goto y
	}
	s = c0
	goto ak
bg:
	fm = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	p = fm
	goto bh
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aR = b
	goto j
at:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dI + 1
bm:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aj != 0 {
		goto bn
	}
	bt = 0
an:
	ak = bt
	al = bs
	dL = t
	goto au
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		bt = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ + 1
	bt = aj
	goto an
}
func Fn9813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, he, b, cJ, aN, cK, bz, cL, bA, cM, bB, cN, hf, hg, bC, cO int32
	var bD, cP, bE, cQ, aO, hh, hi, hj, hk, hl, cR, cS, bF, bG, hm, bH int32
	var bI, V, W, hn, ho, hp, hq, cT, J, aP, aQ, bJ, cU, hr, bK, hs int32
	var am, cV, cW, ht, hu, hv, bL, u, hw, hx, hy, hz, cX, cY, cZ, c0 int32
	var c1, c2, hA, bM, hB, an, c3, c4, hC, hD, hE, bN, v, hF, hG, hH int32
	var c5, c6, c7, c8, c9, k, hI, bO, K, hJ, da, bP, db, bQ, dc, hK int32
	var ao, f, g, dd, de, hL, bR, hM, ap, df, dg, hN, hO, hP, dh, w int32
	var hQ, di, hR, dj, hS, hT, s, dk, dl, hU, hV, aR, aS, dm, dn, do int32
	var dp, dq, aq, X, dr, Y, ds, dt, du, dv, dw, aT, dx, dy, dz, dA int32
	var dB, dC, Z, aU, dD, dE, dF, D, dG, aV, dH, dI, dJ, dK, dL, ar int32
	var hW, aW, L, E, hX, dM, hY, hZ, h0, h1, h2, bS, dN, bT, dO, h3 int32
	var dP, bU, dQ, h4, h5, bV, h6, aX, aY, dR, dS, aa, ab, dT, ac, bW int32
	var dU, x, e, ad, aZ, dV, h7, bX, h8, as, dW, dX, h9, ia, ib, dY int32
	var y, ic, dZ, id, d0, ie, ig, h, d1, d2, ih, ii, ij, ik, d3, il int32
	var d4, bY, d5, bZ, b0, d6, d7, b1, d8, im, at, d9, b2, b3, ea, in int32
	var eb, b4, ae, io, ip, iq, a0, b5, ec, b6, ed, ir, ee, b7, ef, is int32
	var eg, au, b8, it, a1, eh, ei, iu, iv, a2, ej, ek, el, em, en, eo int32
	var a3, a4, ep, eq, er, es, a5, et, eu, ev, ew, ex, ey, ez, iw, b9 int32
	var ix, av, eA, eB, iy, iz, iA, eC, ca, z, iB, iC, iD, iE, eD, eE int32
	var eF, eG, eH, eI, iF, iG, t, iH, cb, N, iI, eJ, cc, eK, cd, eL int32
	var iJ, a6, l, n, eM, eN, iK, ce, iL, aw, eO, eP, iM, iN, iO, cf int32
	var O, iP, eQ, iQ, eR, iR, iS, A, eS, eT, eU, iT, iU, af, ax, eV int32
	var eW, cg, ch, eX, eY, P, a7, a8, a9, iV, ba, eZ, e0, e1, e2, ay int32
	var e3, bb, e4, e5, e6, e7, e8, e9, bc, fa, fb, bd, fc, fd, F, ci int32
	var fe, ag, ff, ah, fg, B, c, fh, iW, cj, iX, az, fi, fj, iY, iZ int32
	var i0, ck, Q, i1, fk, i2, fl, i3, i4, j, fm, fn, be, i5, R, i6 int32
	var i7, i8, aA, cl, cm, fo, fp, cn, co, fq, cp, i9, cq, fr, ja, fs int32
	var cr, ft, cs, ct, fu, fv, cu, fw, jb, o, bf, jc, jd, aB, fx, fy int32
	var je, jf, bg, fz, fA, fB, fC, fD, fE, bh, bi, fF, fG, fH, fI, bj int32
	var fJ, fK, fL, fM, fN, fO, fP, jg, cv, jh, aC, fQ, fR, ji, jj, jk int32
	var fS, cw, G, jl, jm, bk, cx, fT, fU, fV, fW, fX, aD, ai, fY, cy int32
	var fZ, f0, f1, f2, f3, f4, aE, aF, f5, bl, f6, f7, f8, f9, cz, ga int32
	var gb, cA, bm, jn, cB, jo, aG, gc, gd, jp, jq, jr, ge, C, js, jt int32
	var cC, cD, gf, gg, gh, gi, gj, aH, aj, gk, aI, gl, gm, gn, gp, cE int32
	var gq, gr, cF, gs, gt, cG, gu, gv, gw, bn, gx, gy, gz, gA, gB, gC int32
	var S, T, gD, bo, gE, gF, gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO int32
	var p, q, r, bp, gP, gQ, gR, ak, al, aJ, U, H, I, bq, gS, gT int32
	var gU, gV, br, gW, gX, gY, gZ, g0, i, d, bs, g1, g2, bt, g3, g4 int32
	var bu, g5, g6, aK, bv, ju, jv, jw, bw, g7, g8, bx, g9, ha, by, hb int32
	var hc, hd, aL, aM int32
	var jx, jy int64
	_, _, _, _ = hj, iv, jf, jw
	cI = 0
	he = m.G0
	b = he - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cJ = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jy
	if l3 == cI {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto ao
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 8370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 29040
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+106331, b)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto x
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	hd = m.G1
	Fn9685(m, hd+8348, 240, hd+3039)
	a = m.M
	aL = 0
	aM = b
q:
	m.G0 = aM + 112
	return aL
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 8370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29040
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+106331, b+32)
	a = m.M
	goto o
bd:
	aK = W + 2
	goto g
be:
	aK = W + 3
	goto g
bf:
	aK = l2 + bG
	goto g
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[121])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[122])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if am == bJ {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	u = am
bi:
	hw = m.G26
	if u == hw {
		goto ar
	}
	hx = m.G14
	if u == hx {
		goto ar
	}
	hy = m.G5
	if u != hy {
		goto bj
	}
ar:
	hz = m.G26
	cZ = base.B2i32(u == hz)
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto as
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cZ == 0 {
		goto h
	}
	c2 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[121])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[123])))
	hB = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bM, hB)
	a = m.M
	if an == 0 {
		goto bl
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		v = an
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	v = an
at:
	hF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bm
	}
	hH = m.Env.PyObject_IsInstance(m, J, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto au
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if hH != 0 {
		goto av
	}
h:
	ez = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[121])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[124])))
	ix = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iw, b9, ix)
	a = m.M
	if av == 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eA + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	z = av
bp:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto bq
	}
aw:
	iE = m.G26
	eF = base.B2i32(z == iE)
br:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if eF == eI {
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+87)))
	if iG&16 == 0 {
		goto d
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iH
bs:
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	if N == 0 {
		goto bt
	}
	iI = m.G5
	if N != iI {
		goto bu
	}
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if eJ != 0 {
		cb = eJ
		goto bs
	}
	cc = 0
	a6 = cc
	l = cc
	n = cc
bv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	eN = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[121])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[124])))
	iL = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iK, ce, iL)
	a = m.M
	if aw == eM {
		goto bw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	O = aw
by:
	iP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[125])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if eR == 0 {
		goto bz
	}
	iR = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	A = iR
bA:
	if A == 0 {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iU = m.G32
	if iT == iU {
		goto bB
	}
	P = A
	a7 = eU
	a8 = -2147483645
	a9 = b + 80 | 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	iV = Fn9690(m, P, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto bC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a6
	if bb == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if l == 0 {
		i = ay
		d = b
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		i = ay
		d = b
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		i = ay
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = ay
	d = b
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bs == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bt == 0 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto D
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		aL = i
		aM = d
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		aL = i
		aM = d
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		aL = i
		aM = d
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aL = i
	aM = d
	goto q
aA:
	cR = 3
	cS = l2 & cR
	if cS == cR {
		bI = l2
		goto bD
	}
	bF = b + 64 + l2<<2
	bG = 0
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hm == 0 {
		goto bf
	}
	bH = bG + 1
	if cS^bH != 3 {
		bF = bF + 4
		bG = bH
		goto bE
	}
	bI = l2 + bH
bD:
	if uint32(l2) < 3 {
		goto r
	}
	V = b + 64 + bI<<2
	W = bI
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(V)))
	if hn == 0 {
		aK = W
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ho != 0 {
		goto bG
	}
	aK = W + 1
	goto g
ba:
	hk = m.G1
	hl = Fn9787(m, l3, cK, b+80, b+64, l2, aN, hk+8370)
	a = m.M
	if hl < 0 {
		goto o
	}
	goto aA
ao:
	if l2 != 3 {
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cN + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	hf = m.G1
	hg = Fn9787(m, l3, cK, b+80, b+64, l2, aN, hf+8370)
	a = m.M
	if hg < 0 {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aA
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cM {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto ap
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto aq
bG:
	hp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if hp == 0 {
		goto bd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if hq == 0 {
		goto be
	}
	cT = W + 4
	if cT != 3 {
		V = V + 16
		W = cT
		goto bF
	}
	goto r
j:
	bq = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if bq == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto F
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if br == 0 {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	g0 = m.G1
	Fn9685(m, g0+8348, aJ, g0+3039)
	a = m.M
	i = 0
	d = U
	goto a
e:
	aJ = ak
	U = b
	H = 0
	I = al
	goto j
aB:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	ak = 249
	al = gR
	goto e
aC:
	ak = 249
	al = 0
	goto e
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	bL = Fn9697(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if bL == 0 {
		goto aC
	}
	u = bL
	goto bi
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gP {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gQ
	if gQ != 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aJ = p
	U = b
	H = q
	I = r
	goto j
bj:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bk
	}
	p = 249
	q = cX
	r = 0
	goto c
aD:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	p = gL
	q = gM
	r = gO
	goto c
s:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	if bo == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gE {
		goto I
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gF
	if gF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto J
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cH = 0
	if f == cH {
		p = S
		q = cH
		r = T
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		p = S
		q = cH
		r = T
		goto c
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	gK = 0
	if gJ != 0 {
		p = S
		q = gK
		r = T
		goto c
	}
	gL = S
	gM = gK
	gN = f
	gO = T
	goto aD
t:
	bm = m.G1
	Fn9685(m, bm+8348, 251, bm+3039)
	a = m.M
	Fn9686(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[126])))
	jo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cB, jo)
	a = m.M
	if aG == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gc {
		C = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc + 1
	C = aG
aE:
	js = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jt = m.G32
	if js == jt {
		goto bP
	}
	gj = -2147483645
	aH = C
	aj = 0
	gk = c9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aI = Fn9690(m, aH, gk, gj)
	a = m.M
	if aj == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gn {
		goto aF
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp
	if gp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if aI == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto aG
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr
	if gr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ao
	if bn == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if f == 0 {
		i = aI
		d = b
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		i = aI
		d = b
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		i = aI
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = aI
	d = b
	goto a
aJ:
	S = 260
	T = 0
	goto s
bl:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bR
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, c4, hD)
	a = m.M
	if hE == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bN = Fn9697(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if bN == 0 {
		goto aC
	}
	v = bN
	goto at
av:
	c9 = b + 80 | 4
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bO = hI
bS:
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	if K == 0 {
		goto bT
	}
	hJ = m.G5
	if K != hJ {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if da != 0 {
		bO = da
		goto bS
	}
	bP = 0
	ao = bP
	f = bP
	g = bP
bV:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[121])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[122])))
	hM = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bR, hM)
	a = m.M
	if ap == dd {
		goto bW
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		w = ap
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = df + 1
	w = ap
aK:
	hQ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[127])))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dj == 0 {
		goto bX
	}
	hS = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, w, di)
	a = m.M
	s = hS
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		dF = w
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hV = m.G32
	if hU == hV {
		goto bZ
	}
	dq = -2147483645
	aq = s
	X = 0
	dr = c9
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = Fn9690(m, aq, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if X == 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto aN
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	if Y == 0 {
		goto b1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ao
	if aT == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if f == 0 {
		i = Y
		d = b
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		i = Y
		d = b
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		i = Y
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Y
	d = b
	goto a
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aO
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto av
bU:
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dc + 1
b3:
	hK = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	ao = K
	f = hK
	g = bQ
	goto bV
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == dG {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if D == dJ {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	hW = m.G40
	if ar != 0 {
		goto b4
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dR = aW
b5:
	dS = 0
	x = dR
	e = dS
	ad = dS
	aZ = 1
T:
	dV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[122])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bX, h8)
	a = m.M
	if as == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		y = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
	y = as
aP:
	ic = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[128])))
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d0 == 0 {
		goto b7
	}
	ie = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, y, dZ)
	a = m.M
	h = ie
b8:
	if h != 0 {
		goto b9
	}
	S = 260
	T = y
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	D = dF
	goto k
aQ:
	dF = 0
	goto aL
bW:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ca
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dg, hO)
	a = m.M
	if hP == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dh = Fn9697(m, bR)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	w = dh
	goto aK
bX:
	hT = m.Env.PyObject_GetAttr(m, w, di)
	a = m.M
	s = hT
	goto bY
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto aR
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	dq = 4
	aq = aS
	X = aR
	dr = b + 80
	goto b0
b1:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == Z {
		D = Z
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		D = Z
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE
	if dE != 0 {
		D = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	D = Z
	goto k
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT + 1
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bW = 0
	if ac != 0 {
		goto ce
	}
	x = 0
	e = ab
	ad = aa
	aZ = bW
	goto T
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aa = ar
	goto aS
b4:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	if L == E {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if dM&67108864 == 0 {
		goto cg
	}
	hY = Fn9698(m, L, E)
	a = m.M
	bV = hY
aT:
	if bV != 0 {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	aX = h6
ch:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aX != 0 {
		aa = aX
		goto aS
	}
	dR = aY
	goto b5
cg:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto u
	}
	if -1 < dM {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if h1&1073741824 == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if h2&64 == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bS == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dN < 1 {
		goto cf
	}
	bT = bS + 16
	dO = dN
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h3 == E {
		goto t
	}
	dP = dO + -1
	if dP == 0 {
		aX = ar
		goto ch
	}
	bT = bT + 4
	dO = dP
	goto cj
u:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, L, E)
	a = m.M
	bV = h5
	goto aT
ci:
	bU = L
ck:
	if bU == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dQ == E {
		goto t
	}
	bU = dQ
	goto ck
cl:
	h4 = m.G23
	bV = base.B2i32(E == h4)
	goto aT
ce:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		x = ac
		e = ab
		ad = aa
		aZ = bW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	x = ac
	e = ab
	ad = aa
	aZ = bW
	goto T
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cm
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dX, ia)
	a = m.M
	if ib == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	dY = Fn9697(m, bX)
	a = m.M
	if dY == 0 {
		goto aJ
	}
	y = dY
	goto aP
b7:
	ig = m.Env.PyObject_GetAttr(m, y, dZ)
	a = m.M
	h = ig
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aU
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if e == h {
		a1 = 1
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto V
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ij&64 == 0 {
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < d3 {
		goto aV
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if il&64 == 0 {
		goto aV
	}
	d4 = 1
	if e == h {
		at = d4
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bY == 0 {
		goto cn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= d5 {
		goto co
	}
	d9 = 0
cp:
	a1 = d9
U:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto aW
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	if aZ != 0 {
		goto aX
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if iu == x {
		goto aX
	}
	iv = m.Env.PyException_SetTraceback(m, ad, x)
	a = m.M
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ad
	if a2 == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto X
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a1 != 0 {
		goto cq
	}
	S = 251
	T = a3
	goto s
V:
	it = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	a1 = it
	goto U
aV:
	if d3&67108864 == 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= b2 {
		goto cr
	}
	b8 = 0
aY:
	a1 = b8
	goto U
l:
	d9 = at
	goto cp
cn:
	b1 = e
cs:
	if b1 == 0 {
		goto ct
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if d8 != h {
		b1 = d8
		goto cs
	}
	at = d4
	goto l
co:
	bZ = bY + 16
	b0 = d5 + -1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d7 = base.B2i32(d6 == h)
	if d6 == h {
		at = d7
		goto l
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cu
	}
	at = d7
	goto l
ct:
	im = m.G23
	at = base.B2i32(h == im)
	goto l
cr:
	b3 = h + 16
	ea = b2
cv:
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if e == in {
		goto cw
	}
	eb = ea + -1
	if eb != 0 {
		b3 = b3 + 4
		ea = eb
		goto cv
	}
	b4 = 0
cx:
	ae = *(*int32)(unsafe.Add(a, uint32(h+16+b4<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+84))
	if -1 < ip {
		goto m
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if iq&64 == 0 {
		goto m
	}
	a0 = 1
	if e == ae {
		au = a0
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if b5 == 0 {
		goto cy
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if ec < 1 {
		goto m
	}
	b6 = b5 + 16
	ed = ec
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ir == ae {
		au = a0
		goto n
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	b6 = b6 + 4
	ed = ee
	goto cz
cw:
	b8 = 1
	goto aY
n:
	b8 = au
	goto aY
cA:
	au = 0
	goto n
m:
	eg = b4 + 1
	if eg != b2 {
		b4 = eg
		goto cx
	}
	goto cA
cy:
	b7 = e
cB:
	if b7 == 0 {
		goto cC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ef != ae {
		b7 = ef
		goto cB
	}
	au = a0
	goto n
cC:
	is = m.G23
	if ae == is {
		au = a0
		goto n
	}
	goto m
cq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ep
	if a4 == ep {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ao
	if a5 == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if g == 0 {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if f == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto h
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bn:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aZ
	}
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eB, iz)
	a = m.M
	if iA != 0 {
		goto cD
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC
	ak = 263
	al = eC
	goto e
aZ:
	ca = Fn9697(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if ca != 0 {
		z = ca
		goto bp
	}
	ak = 263
	al = 0
	goto e
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bq:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eD <= eE {
		eF = eE
		goto br
	}
	p = 263
	q = eD
	r = 0
	goto c
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a6
	if bl == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cz = 0
	if l == cz {
		p = aE
		q = aF
		r = cz
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		p = aE
		q = aF
		r = cz
		goto c
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	cA = 0
	if gb == cA {
		gL = aE
		gM = aF
		gN = l
		gO = cA
		goto aD
	}
	p = aE
	q = aF
	r = cA
	goto c
ae:
	aE = 266
	aF = F
	goto a0
d:
	fP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[121])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[126])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aC == 0 {
		goto cE
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fQ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	G = aC
cG:
	jl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jm = m.G32
	if jl == jm {
		goto cH
	}
	fX = b + 80 | 4
	aD = G
	ai = 0
	fY = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cy = Fn9690(m, aD, fX, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	if ai == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto af
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f3
	if cy != 0 {
		i = cy
		d = b
		goto a
	}
	f4 = f3
cJ:
	ak = 273
	al = f4
	goto e
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eK + 1
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eL {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eL + 1
cL:
	iJ = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	a6 = N
	l = iJ
	n = cd
	goto bv
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	if F != 0 {
		goto cM
	}
	fe = 0
	B = fe
	c = fe
ag:
	fh = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[121])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[124])))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cj, iX)
	a = m.M
	if az == 0 {
		goto cN
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fi + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Q = az
cP:
	i1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[129])))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fl == 0 {
		goto cQ
	}
	i3 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Q, fk)
	a = m.M
	j = i3
cR:
	if j == 0 {
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto a2
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	i5 = m.G40
	if c == j {
		aB = be
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i5)))
	if c == R {
		aB = be
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto a3
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i8&64 == 0 {
		goto a3
	}
	if R == 0 {
		goto cS
	}
	aA = 1
	if c == R {
		o = aA
		goto b
	}
	if c == j {
		o = aA
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cl != 0 {
		goto cT
	}
	cm = c
cU:
	if cm == 0 {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fo != R {
		cm = fo
		goto cU
	}
	o = aA
b:
	bf = o
ah:
	aB = base.B2i32(bf == 0)
v:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	je = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if je == B {
		goto a5
	}
	jf = m.Env.PyException_SetTraceback(m, F, B)
	a = m.M
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	if bg == 0 {
		goto ai
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if B == 0 {
		goto ak
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if aB == bh {
		goto cW
	}
	aE = 265
	aF = bh
	goto a0
bw:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cX
	}
	iM = m.G20
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eP, iN)
	a = m.M
	if iO == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	cf = Fn9697(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if cf == 0 {
		goto f
	}
	O = cf
	goto by
bz:
	iS = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	A = iS
	goto bA
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bB:
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cY:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
cZ:
	cg = 4
	ch = b + 80
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = ax
	a7 = af
	a8 = cg
	a9 = ch
	goto y
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto i
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ff {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ff + 1
c0:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		B = 0
		c = ag
		goto ag
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fg {
		B = ah
		c = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg + 1
	B = ah
	c = ag
	goto ag
cN:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto a6
	}
	iY = m.G20
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fj, iZ)
	a = m.M
	if i0 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ae
a6:
	ck = Fn9697(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		goto ae
	}
	Q = ck
	goto cP
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
cQ:
	i4 = m.Env.PyObject_GetAttr(m, Q, fk)
	a = m.M
	j = i4
	goto cR
a3:
	jc = m.Env.PyErr_GivenExceptionMatches(m, c, R)
	a = m.M
	if jc != 0 {
		aB = be
		goto v
	}
	jd = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	aB = base.B2i32(jd == 0)
	goto v
cS:
	fs = 1
	if c == j {
		o = fs
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cr == 0 {
		goto c2
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= ft {
		goto c3
	}
	bf = 0
	goto ah
cV:
	i9 = m.G23
	if R == i9 {
		o = aA
		goto b
	}
	cq = c
c4:
	if cq == 0 {
		goto c5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fr != j {
		cq = fr
		goto c4
	}
	o = aA
	goto b
cT:
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if !(1 <= fp) {
		bf = 0
		goto ah
	}
	cn = cl + 16
	co = fp + -1
c6:
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = base.B2i32(fq == R) | base.B2i32(fq == j)
	if cp != 0 {
		o = cp
		goto b
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto c6
	}
	o = cp
	goto b
c5:
	ja = m.G23
	bf = base.B2i32(j == ja)
	goto ah
c2:
	cu = c
c7:
	if cu == 0 {
		goto c8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fw != j {
		cu = fw
		goto c7
	}
	o = fs
	goto b
c3:
	cs = cr + 16
	ct = ft + -1
c9:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)))
	fv = base.B2i32(fu == j)
	if fu == j {
		o = fv
		goto b
	}
	if ct != 0 {
		cs = cs + 4
		ct = ct + -1
		goto c9
	}
	o = fv
	goto b
c8:
	jb = m.G23
	o = base.B2i32(j == jb)
	goto b
cW:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = fF
	if bi == fF {
		goto al
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = a6
	if bj == 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	if n == 0 {
		goto an
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if l == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
cE:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a7
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fR, jj)
	a = m.M
	if jk != 0 {
		goto da
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	f4 = fS
	goto cJ
a7:
	cw = Fn9697(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	if cw != 0 {
		G = cw
		goto cG
	}
	ak = 273
	al = 0
	goto e
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cH:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fT {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fT + 1
db:
	fU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	fX = b + 80
	aD = bk
	ai = cx
	fY = 4
	goto cI
L:
	S = 259
	T = 0
	goto s
bO:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto dd
	}
	jp = m.G20
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, gd, jq)
	a = m.M
	if jr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ge = Fn9697(m, cB)
	a = m.M
	if ge == 0 {
		goto L
	}
	C = ge
	goto aE
bP:
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gg + 1
df:
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gh {
		goto a9
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	if gi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	gj = 4
	aH = cC
	aj = cD
	gk = b + 80
	goto bQ
}
