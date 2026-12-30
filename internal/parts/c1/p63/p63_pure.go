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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 48491
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 106664
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aY+106044, b+64)
	a = m.M
e:
	gh = m.G1
	Fn780(m, gh+48464, 2442, gh+2244)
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
	Fn780(m, f8+48464, n, f8+2244)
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
	Fn780(m, cz+48464, 2451, cz+2244)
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
	gl = Fn927(m, l3, l1+l2<<2, b+128, bu, b+124, l2, bs, gk+48491, bu)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 48491
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 106664
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aW+106044, b+96)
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
	Fn780(m, f7+48464, t, f7+2244)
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
	hz = m.Env.PyErr_Format(m, hy, hw+71107, b+16)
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
	m.Env.PyErr_SetString(m, ho, hm+52899)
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
	il = m.Env.PyErr_Format(m, ik, ii+71107, b+48)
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
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, fn, b, G, aR, aS, bK, aT, bL, aU, bM, aV, bN, aW, bO, aX int32
	var bP, aY, bQ, aZ, bR, a0, bS, a1, fo, fp, bT, fq, af, bU, ag, bV int32
	var fr, bW, fs, bX, ah, bY, ft, bZ, fu, b0, ai, b1, fv, b2, fw, b3 int32
	var aj, b4, fx, b5, fy, b6, ak, b7, fz, b8, fA, b9, al, ca, fB, cb int32
	var fC, cc, am, fD, a2, fE, a3, cd, a4, ce, a5, cf, a6, cg, a7, ch int32
	var a8, ci, a9, cj, ba, ck, bb, cl, cm, fF, an, cn, bc, co, fG, cp int32
	var fH, cq, bd, cr, fI, cs, fJ, ct, be, cu, fK, cv, fL, cw, bf, cx int32
	var fM, cy, fN, cz, bg, cA, fO, cB, fP, cC, bh, cD, fQ, cE, fR, cF int32
	var H, fS, cG, cH, fT, fU, fV, c, f, I, J, K, L, N, bi, i int32
	var cI, fW, O, fX, fY, bj, fZ, f0, f1, f2, cJ, k, f3, f4, f5, f6 int32
	var f7, bk, cK, cL, cM, cN, f8, f9, cO, ga, gb, P, cP, cQ, cR, gc int32
	var Q, gd, ge, bl, gf, gg, gh, gi, cS, l, gj, gk, gl, gm, gn, bm int32
	var cT, cU, cV, cW, v, cX, gp, R, gq, gr, bn, gs, gt, gu, gv, gw int32
	var S, gx, gy, bo, gz, gA, gB, gC, cY, n, gD, gE, gF, gG, gH, bp int32
	var cZ, c0, c1, c2, bq, c3, gI, T, gJ, gK, br, gL, gM, gN, gO, o int32
	var gP, gQ, gR, gS, gT, bs, c4, c5, U, c6, c7, gU, w, c8, gV, gW int32
	var j, c9, da, db, dc, gX, gY, gZ, g0, V, dd, de, df, dg, dh, di int32
	var dj, dk, g1, bt, dl, g2, g3, ao, dm, dn, g4, g5, bu, do, g6, g7 int32
	var ap, g8, dp, g9, dq, dr, ha, hb, hc, hd, ds, dt, du, p, he, hf int32
	var hg, hh, hi, bv, dv, dw, dx, hj, W, hk, hl, bw, hm, hn, ho, hp int32
	var q, hq, hr, hs, ht, hu, bx, dy, dz, dA, hv, X, hw, hx, by, hy int32
	var hz, hA, hB, r, hC, hD, hE, hF, hG, bz, dB, dC, Y, dD, dE, hH int32
	var x, dF, hI, hJ, u, dG, dH, dI, hK, hL, hM, hN, Z, dJ, dK, dL int32
	var dM, dN, dO, h, dP, dQ, dR, hO, hP, hQ, hR, dS, dT, hS, hT, bA int32
	var dU, hU, hV, dV, hW, hX, dW, dX, bB, aq, dY, bC, g, dZ, hY, bD int32
	var hZ, aa, d0, d1, h0, h1, h2, d2, s, h3, h4, bE, bF, d3, d4, d5 int32
	var d6, ab, y, d7, d8, h5, h6, ar, d9, ea, eb, ec, ed, ee, ef, z int32
	var eg, h7, h8, h9, as, eh, ei, ej, ek, el, em, ia, ib, ic, en, id int32
	var bG, ie, ac, eo, ep, ig, ih, ii, eq, t, ij, ik, bH, bI, er, es int32
	var et, eu, ad, ev, A, ew, at, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var au, av, aw, eG, eH, B, C, D, d, e, eI, E, F, eJ, eK, ax int32
	var eL, eM, ay, eN, eO, az, eP, eQ, aA, eR, eS, aB, eT, eU, aC, eV int32
	var eW, aD, eX, eY, aE, eZ, e0, aF, e1, e2, e3, aG, il, im, in, aH int32
	var e4, e5, aI, e6, e7, aJ, e8, e9, aK, fa, fb, aL, fc, fd, aM, fe int32
	var ff, aN, fg, fh, aO, fi, fj, aP, fk, fl, fm, ae int32
	var aQ, io, ip, iq, ir, is int64
	_, _, _, _, _ = fS, fV, hd, hR, in
	bJ = 0
	fn = m.G0
	b = fn - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	G = m.G1
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	if l3 == bJ {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto r
	}
	if aR == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 10060
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	fS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cG = H + 7696
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	if l2 < 2 {
		goto aZ
	}
	cH = 9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, H+106044, b)
	a = m.M
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aK == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aP == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	fm = m.G1
	Fn1659(m, fm+10039, 187, fm+2352)
	a = m.M
	ae = 0
h:
	m.G0 = b + 192
	return ae
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH == 0 {
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 10060
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 29040
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, aG+106044, b+64)
	a = m.M
	goto r
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a1:
	fW = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[27])))
	fX = m.G5
	if O != fX {
		goto a2
	}
	fY = m.G5
	if f != fY {
		goto i
	}
A:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	cO = 191
	ga = m.G34
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	P = Fn1658(m, gb, b+100, -2147483647)
	a = m.M
	if P == cN {
		d = c
		e = cO
		goto a
	}
	Fn1715(m, P, 0)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		d = c
		e = cO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	cR = 191
	if cQ == 0 {
		B = c
		C = P
		D = cR
		goto e
	}
	d = c
	e = cR
a:
	eI = m.G1
	Fn1659(m, eI+10039, e, eI+2352)
	a = m.M
	E = d
	F = 0
ad:
	if E == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto H
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		ae = F
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e1 {
		ae = F
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2
	if e2 != 0 {
		ae = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ae = F
	goto h
S:
	switch l2 + -2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto a3
	default:
		goto aW
	}
T:
	a1 = 0
	fo = m.G1
	fp = Fn1705(m, l3, l1+l2<<2, b+96, a1, b+144, l2, aR, fo+10060, a1)
	a = m.M
	if fp < a1 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bT != 0 {
		ag = bT
		goto a4
	}
	fq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[26])))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ag = af
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV != 0 {
		ah = bV
		goto a6
	}
	fr = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < bW {
		goto a7
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = bW + 1
a7:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	ah = bX
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		ai = bY
		goto a8
	}
	ft = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < bZ {
		goto a9
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = bZ + 1
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	ai = b0
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b1 != 0 {
		aj = b1
		goto ba
	}
	fv = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b2 {
		goto bb
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = b2 + 1
bb:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	aj = b3
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 != 0 {
		ak = b4
		goto bc
	}
	fx = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b5 {
		goto bd
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = b5 + 1
bd:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	ak = b6
bc:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b7 != 0 {
		al = b7
		goto be
	}
	fz = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b8 {
		goto bf
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b8 + 1
bf:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	al = b9
be:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ca != 0 {
		am = ca
		goto bg
	}
	fB = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cb {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cb + 1
bh:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cc
	am = cc
bg:
	if 1 < uint32(l2) {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fD == 0 {
		e3 = l2
		goto ac
	}
	a2 = l2 + 1
	if a2 == 2 {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+144+a2<<2)))
	if fE == 0 {
		e3 = a2
		goto ac
	}
	c = ah
	f = ag
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto f
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	goto T
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	goto U
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	goto V
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	goto W
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	goto X
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	goto Y
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	goto Z
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	goto aa
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS
	goto ab
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		bc = cm
		goto bt
	}
	fF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bc = an
bt:
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if co != 0 {
		bd = co
		goto bv
	}
	fG = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cp {
		goto bw
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cp + 1
bw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	bd = cq
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		be = cr
		goto bx
	}
	fI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < cs {
		goto by
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cs + 1
by:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	be = ct
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cu != 0 {
		bf = cu
		goto bz
	}
	fK = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cv {
		goto bA
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cv + 1
bA:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	bf = cw
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cx != 0 {
		bg = cx
		goto bB
	}
	fM = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cy {
		goto bC
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cy + 1
bC:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	bg = cz
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cA != 0 {
		bh = cA
		goto bD
	}
	fO = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cB {
		goto bE
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cB + 1
bE:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	bh = cC
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cD != 0 {
		c = bd
		f = bc
		I = be
		J = bf
		K = bg
		L = bh
		N = cD
		goto f
	}
	fQ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cE {
		goto bF
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cE + 1
bF:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	c = bd
	f = bc
	I = be
	J = bf
	K = bg
	L = bh
	N = cF
	goto f
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	goto ae
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ci {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	goto af
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto ag
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cg + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto ah
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto ai
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ce {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ce + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto aj
a3:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto ak
aX:
	cG = H + 8377
	goto aY
aZ:
	cH = 2
	goto a0
K:
	d = g
	e = 213
	goto a
L:
	d = g
	e = 216
	goto a
e:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = D
	goto a
bN:
	gc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[26])))
	gd = m.G5
	if Q != gd {
		goto bO
	}
	ge = m.G5
	if f != ge {
		goto j
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	v = 193
	cX = Fn1755(m, c)
	a = m.M
	if cX < 0 {
		h = v
		goto b
	}
	if cX == 0 {
		goto c
	}
	gp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[29])))
	gq = m.G5
	if R != gq {
		goto bQ
	}
	gr = m.G5
	if c != gr {
		goto k
	}
c:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto N
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	hS = m.G5
	if c != hS {
		goto bR
	}
	hT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[30])))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		dV = bA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[30])))
	dV = hV
bS:
	hW = m.G5
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bB = hX
	aq = dV
bT:
	if 1073741823 < bB {
		g = aq
		goto d
	}
	dY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		g = aq
		goto d
	}
	bC = aq
al:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = bC
d:
	dZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[31])))
	bD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[32])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bD, hZ)
	a = m.M
	if aa == 0 {
		goto bU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		s = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
	s = aa
am:
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bV
	}
	ab = s
	y = 0
	d7 = b + 96 | 4
	d8 = -2147483644
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	ar = Fn1658(m, ab, d7, d8)
	a = m.M
	if y == 0 {
		goto O
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ar == 0 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ef + 1
bX:
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z != 0 {
		goto bY
	}
	au = g
	av = i
	aw = 214
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		d = au
		e = aw
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		d = au
		e = aw
		goto a
	}
	B = au
	C = av
	D = aw
	goto e
ap:
	if cM == 0 {
		goto bN
	}
	goto A
i:
	cJ = 190
	k = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if k == 0 {
		d = c
		e = cJ
		goto a
	}
	f3 = m.G26
	if k == f3 {
		goto aq
	}
	f4 = m.G14
	if k == f4 {
		goto aq
	}
	f5 = m.G5
	if k != f5 {
		goto b0
	}
aq:
	f6 = m.G26
	bk = base.B2i32(k == f6)
b1:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if bk < 0 {
		d = c
		e = cJ
		goto a
	}
	cM = bk
	goto ap
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G25
	if bj == fZ {
		goto i
	}
	f0 = m.G27
	if bj != f0 {
		goto b2
	}
	if f == O {
		goto A
	}
	goto i
b2:
	f1 = m.G33
	if bj != f1 {
		goto i
	}
	if f == O {
		goto A
	}
	f2 = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	cM = base.B2i32(f2 != 0)
	goto ap
b0:
	f7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	bk = f7
	goto b1
b3:
	dR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = m.G16
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, dR+28805, b+32)
	a = m.M
	au = c
	av = u
	aw = 196
	goto bZ
b:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		d = c
		e = h
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ == 0 {
		B = c
		C = c
		D = h
		goto e
	}
	d = c
	e = h
	goto a
as:
	if dx == 0 {
		goto c
	}
	hj = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[30])))
	hk = m.G5
	if W != hk {
		goto b4
	}
	hl = m.G5
	if c == hl {
		goto c
	}
P:
	q = m.Env.PyObject_RichCompare(m, c, W, int32(3))
	a = m.M
	if q == 0 {
		h = v
		goto b
	}
	hq = m.G26
	if q == hq {
		goto at
	}
	hr = m.G14
	if q == hr {
		goto at
	}
	hs = m.G5
	if q != hs {
		goto b5
	}
at:
	ht = m.G26
	bx = base.B2i32(q == ht)
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto au
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if bx < 0 {
		h = v
		goto b
	}
	dA = bx
b7:
	if dA == 0 {
		goto c
	}
	hv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[34])))
	hw = m.G5
	if X != hw {
		goto b8
	}
	hx = m.G5
	if c != hx {
		goto l
	}
	Y = 0
m:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if Y == 0 {
		goto N
	}
	hH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[35])))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dF + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	u = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto aw
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	if u != 0 {
		goto ca
	}
	d = c
	e = 196
	goto a
k:
	p = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if p == 0 {
		h = v
		goto b
	}
	he = m.G26
	if p == he {
		goto ax
	}
	hf = m.G14
	if p == hf {
		goto ax
	}
	hg = m.G5
	if p != hg {
		goto cb
	}
ax:
	hh = m.G26
	bv = base.B2i32(p == hh)
cc:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto ay
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	if bv < 0 {
		h = v
		goto b
	}
	dx = bv
	goto as
cd:
	gw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[37])))
	gx = m.G5
	if S != gx {
		goto ce
	}
	gy = m.G5
	if f != gy {
		goto n
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
cf:
	bq = 204
	c3 = Fn1755(m, c)
	a = m.M
	if c3 < 0 {
		h = bq
		goto b
	}
	if c3 == 0 {
		goto cg
	}
	gI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[29])))
	gJ = m.G5
	if T != gJ {
		goto ch
	}
	gK = m.G5
	if c != gK {
		goto o
	}
	U = 0
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto az
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if U == 0 {
		goto q
	}
	gU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[38])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c8 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c8 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	j = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto aA
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	db = 207
	if j == 0 {
		d = c
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gX = m.G33
	if dc == gX {
		goto cj
	}
	gY = m.G5
	if j != gY {
		goto ck
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	gZ = m.G34
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	V = Fn1658(m, g0, b+100, -2147483647)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	df = 206
	if V == 0 {
		d = c
		e = df
		goto a
	}
	Fn1715(m, V, 0)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		d = c
		e = df
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	di = 206
	if dh == 0 {
		B = c
		C = V
		D = di
		goto e
	}
	d = c
	e = di
	goto a
aC:
	if cV == 0 {
		goto cd
	}
	goto M
j:
	cS = 192
	l = m.Env.PyObject_RichCompare(m, f, Q, int32(2))
	a = m.M
	if l == 0 {
		d = c
		e = cS
		goto a
	}
	gj = m.G26
	if l == gj {
		goto aD
	}
	gk = m.G14
	if l == gk {
		goto aD
	}
	gl = m.G5
	if l != gl {
		goto cl
	}
aD:
	gm = m.G26
	bm = base.B2i32(l == gm)
cm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aE
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if bm < 0 {
		d = c
		e = cS
		goto a
	}
	cV = bm
	goto aC
bO:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G25
	if bl == gf {
		goto j
	}
	gg = m.G27
	if bl != gg {
		goto cn
	}
	if f == Q {
		goto M
	}
	goto j
cn:
	gh = m.G33
	if bl != gh {
		goto j
	}
	if f == Q {
		goto M
	}
	gi = m.Env.PyUnicode_Equal(m, f, Q)
	a = m.M
	cV = base.B2i32(gi != 0)
	goto aC
cl:
	gn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = gn
	goto cm
bQ:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G25
	if bn == gs {
		goto k
	}
	gt = m.G27
	if bn != gt {
		goto co
	}
	if c == R {
		goto c
	}
	goto k
co:
	gu = m.G33
	if bn != gu {
		goto k
	}
	if c == R {
		goto c
	}
	gv = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	dx = base.B2i32(gv == 0)
	goto as
ck:
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	hb = m.G16
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dr+28805, b+48)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		d = c
		e = db
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dt
	du = 207
	if dt == 0 {
		B = c
		C = j
		D = du
		goto e
	}
	d = c
	e = du
	goto a
cp:
	g4 = m.G5
	if c == g4 {
		goto cq
	}
	g = c
	goto d
aF:
	if c1 == 0 {
		goto cp
	}
	goto Q
n:
	cY = 203
	n = m.Env.PyObject_RichCompare(m, f, S, int32(2))
	a = m.M
	if n == 0 {
		d = c
		e = cY
		goto a
	}
	gD = m.G26
	if n == gD {
		goto aG
	}
	gE = m.G14
	if n == gE {
		goto aG
	}
	gF = m.G5
	if n != gF {
		goto cr
	}
aG:
	gG = m.G26
	bp = base.B2i32(n == gG)
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aH
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	if bp < 0 {
		d = c
		e = cY
		goto a
	}
	c1 = bp
	goto aF
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = m.G25
	if bo == gz {
		goto n
	}
	gA = m.G27
	if bo != gA {
		goto ct
	}
	if f == S {
		goto Q
	}
	goto n
ct:
	gB = m.G33
	if bo != gB {
		goto n
	}
	if f == S {
		goto Q
	}
	gC = m.Env.PyUnicode_Equal(m, f, S)
	a = m.M
	c1 = base.B2i32(gC != 0)
	goto aF
cr:
	gH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bp = gH
	goto cs
q:
	g1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[29])))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		ao = bt
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[29])))
	ao = g3
cu:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		g = ao
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn == 0 {
		bC = ao
		goto al
	}
	g = ao
	goto d
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto q
o:
	o = m.Env.PyObject_RichCompare(m, c, T, int32(3))
	a = m.M
	if o == 0 {
		h = bq
		goto b
	}
	gP = m.G26
	if o == gP {
		goto aI
	}
	gQ = m.G14
	if o == gQ {
		goto aI
	}
	gR = m.G5
	if o != gR {
		goto cv
	}
aI:
	gS = m.G26
	bs = base.B2i32(o == gS)
cw:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto aJ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if bs < 0 {
		h = bq
		goto b
	}
	U = bs
	goto p
ch:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G25
	if br == gL {
		goto o
	}
	gM = m.G27
	if br != gM {
		goto cx
	}
	if c != T {
		goto o
	}
	U = 0
	goto p
cx:
	gN = m.G33
	if br != gN {
		goto o
	}
	if c == T {
		U = 0
		goto p
	}
	gO = m.Env.PyUnicode_Equal(m, c, T)
	a = m.M
	U = base.B2i32(gO == 0)
	goto p
cv:
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bs = gT
	goto cw
cq:
	g5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[29])))
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < do {
		ap = bu
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[29])))
	ap = g7
cy:
	g8 = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dp {
		g = ap
		goto d
	}
	g9 = m.G5
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = dq
	if dq != 0 {
		g = ap
		goto d
	}
	bC = ap
	goto al
cb:
	hi = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = hi
	goto cc
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G25
	if bw == hm {
		goto P
	}
	hn = m.G27
	if bw != hn {
		goto cz
	}
	if c == W {
		goto c
	}
	goto P
cz:
	ho = m.G33
	if bw != ho {
		goto P
	}
	if c == W {
		goto c
	}
	hp = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	dA = base.B2i32(hp == 0)
	goto b7
b5:
	hu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bx = hu
	goto b6
l:
	r = m.Env.PyObject_RichCompare(m, c, X, int32(3))
	a = m.M
	if r == 0 {
		h = v
		goto b
	}
	hC = m.G26
	if r == hC {
		goto aK
	}
	hD = m.G14
	if r == hD {
		goto aK
	}
	hE = m.G5
	if r != hE {
		goto cA
	}
aK:
	hF = m.G26
	bz = base.B2i32(r == hF)
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	if bz < 0 {
		h = v
		goto b
	}
	Y = bz
	goto m
b8:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G25
	if by == hy {
		goto l
	}
	hz = m.G27
	if by != hz {
		goto cC
	}
	if c != X {
		goto l
	}
	Y = 0
	goto m
cC:
	hA = m.G33
	if by != hA {
		goto l
	}
	if c == X {
		Y = 0
		goto m
	}
	hB = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(hB == 0)
	goto m
cA:
	hG = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bz = hG
	goto cB
ca:
	dI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hK = m.G33
	if dI == hK {
		goto cD
	}
	hL = m.G5
	if u != hL {
		goto b3
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	Z = Fn1658(m, hN, b+100, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	dL = 195
	if Z == 0 {
		d = c
		e = dL
		goto a
	}
	Fn1715(m, Z, 0)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dM {
		d = c
		e = dL
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	dO = 195
	if dN == 0 {
		B = c
		C = Z
		D = dO
		goto e
	}
	d = c
	e = dO
	goto a
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dW <= 1073741823) {
		g = c
		goto d
	}
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	bB = dX
	aq = c
	goto bT
bU:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto cE
	}
	h0 = m.G20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, d1, h1)
	a = m.M
	if h2 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	d2 = Fn1665(m, bD)
	a = m.M
	if d2 == 0 {
		goto K
	}
	s = d2
	goto am
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
cG:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto aN
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	ab = bE
	y = bF
	d7 = b + 96
	d8 = 5
	goto bW
bY:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eg + 1
cH:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	as = m.Env.PyObject_VectorcallMethod(m, h9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	if as == 0 {
		d = g
		e = 214
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto aQ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[40])))
	ic = m.Env.PyObject_SetItem(m, i, ib, g)
	a = m.M
	if !(0 <= ic) {
		d = g
		e = 215
		goto a
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[31])))
	bG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[41])))
	ie = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, id, bG, ie)
	a = m.M
	if ac == 0 {
		goto cI
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		t = ac
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eo + 1
	t = ac
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ik = m.G32
	if ij == ik {
		goto cJ
	}
	ad = t
	ev = b + 96 | 4
	A = 0
	ew = -2147483643
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	at = Fn1658(m, ad, ev, ew)
	a = m.M
	if A == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto aS
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if at == 0 {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aT:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE <= 1073741823 {
		goto cL
	}
	E = g
	F = eD
	goto ad
cI:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cM
	}
	ig = m.G20
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, ep, ih)
	a = m.M
	if ii == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	eq = Fn1665(m, bG)
	a = m.M
	if eq == 0 {
		goto L
	}
	t = eq
	goto aR
cJ:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < er {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = er + 1
cN:
	es = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < es {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = es + 1
cO:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	ad = bH
	ev = b + 96
	A = bI
	ew = 6
	goto cK
cL:
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	E = g
	F = eF
	goto ad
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
	jw = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51627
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
	g3 = m.Env.PyErr_Format(m, g2, Q+106044, b)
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
	Fn2591(m, cZ+51613, 39, cZ+2886)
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
	Fn2591(m, ju+51613, ct, cs)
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
	fF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[44])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[45])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[44])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[46])))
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
	gL = Fn2694(m, l3, l1+l2<<2, b+80, bC, b+64, l2, by, gK+51627, bC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 51627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 106664
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, a4+106044, b+32)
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
	cU = Q + 106664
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
	hh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[49])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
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
	Fn2591(m, bU+51613, bO, bP)
	a = m.M
	Fn2705(m, az, b+100, b+104, b+108)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[49])))
	bV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[50])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[52])))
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
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[53])))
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
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[53])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[56])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[57])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[49])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[50])))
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
	is = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[53])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[58])))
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
	io = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[53])))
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
	iy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[53])))
	iz = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	iA = m.G33
	if iz != iA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	E = aP
cm:
	e0 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[54])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[53])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[53])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[53])))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jo = m.G33
	if jn != jo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	L = aX
cA:
	f8 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[54])))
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
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cj, b, ck, j, D, E, at, F, au, G, cl, cm, cn, H, av int32
	var co, cp, aw, cq, cr, cs, ct, ax, cu, cv, cw, cx, ay, cy, cz, cA int32
	var cB, az, cC, cD, cE, cF, aA, cG, cH, cI, cJ, I, aB, cK, cL, aC int32
	var cM, cN, cO, cP, aD, cQ, cR, cS, cT, aE, cU, cV, cW, cX, aF, cY int32
	var cZ, c0, c1, aG, c2, c3, c4, c5, aH, c6, c7, c8, c9, aI, da, db int32
	var dc, dd, aJ, de, df, dg, dh, aK, di, dj, dk, dl, aL, dm, dn, do int32
	var dp, aM, dq, dr, ds, J, aN, dt, du, aO, dv, dw, dx, dy, aP, dz int32
	var dA, aQ, r, aR, s, aS, dB, aT, dC, aU, t, aV, dD, aW, dE, aX int32
	var u, dF, K, dG, L, aY, N, aZ, dH, O, a0, dI, dJ, a1, dK, dL int32
	var dM, dN, a2, dO, dP, dQ, dR, a3, dS, dT, dU, dV, a4, dW, dX, dY int32
	var dZ, a5, d0, d1, d2, d3, P, a6, d4, d5, a7, d6, d7, d8, d9, a8 int32
	var ea, eb, ec, ed, a9, ee, ef, eg, eh, ba, ei, ej, ek, el, bb, em int32
	var en, eo, ep, bc, eq, er, es, et, bd, eu, ev, ew, ex, be, ey, ez int32
	var eA, eB, bf, eC, eD, eE, eF, bg, eG, eH, eI, eJ, bh, eK, eL, eM int32
	var Q, bi, eN, eO, bj, eP, eQ, eR, eS, bk, eT, eU, bl, v, bm, R int32
	var bn, eV, bo, eW, bp, S, bq, eX, br, eY, bs, w, eZ, e0, e1, f int32
	var g, h, bt, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, x, bu, e2, bv, bw, y int32
	var e3, e4, bx, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, z, d, b2, e5, e6, e7, b3, e8, e9, fa, n, b4, fb, fc int32
	var fd, fe, e, o, p, b5, b6, k, l, b7, q, i, b8, b9, aq, A int32
	var ca, cb, cc, cd, B, ff, fg, fh, ar, C, ce, cf, cg, ch, ci int32
	_, _, _ = e1, e3, fh
	as = 0
	cj = m.G0
	b = cj - 288
	m.G0 = b
	base.MemoryFill(m, b+176, as, int32(104))
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+761616, int32(108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29040
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, w+106044, b)
	a = m.M
d:
	ar = 0
q:
	C = *(*int32)(unsafe.Add(a, uint32(b+176+ar)))
	if C == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	cg = ar + 4
	if cg != 104 {
		ar = cg
		goto q
	}
	ch = m.G1
	Fn3811(m, ch+61825, 1427, ch+1634)
	a = m.M
	ci = 0
r:
	m.G0 = b + 288
	return ci
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29040
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, B+106044, b+32)
	a = m.M
	goto d
b:
	bt = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+264))
	U = *(*int32)(unsafe.Add(a, uint32(b)+260))
	V = *(*int32)(unsafe.Add(a, uint32(b)+256))
	W = *(*int32)(unsafe.Add(a, uint32(b)+252))
	X = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	al = *(*int32)(unsafe.Add(a, uint32(b)+192))
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	an = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[60])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	if bu < 1 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if e2 != 112 {
		goto m
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[61]))) = bw
	y = *(*int32)(unsafe.Add(a, uint32(bv+935220+bw<<2)+2528))
	base.MemoryFill(m, y, int32(0), int32(112))
	e3 = m.Env.PyObject_Init(m, y, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	c = y
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ap
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = am
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bF + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bK {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bK + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ag
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Z
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bV + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bY + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
S:
	z = 1480
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = z
		goto a
	}
	b2 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[62])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[63])))
	e7 = m.Env.PyDict_SetItem(m, d, e5, e6)
	a = m.M
	if e7 < 0 {
		goto f
	}
	b3 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[63])))
	fa = m.Env.PyDict_SetItem(m, d, e8, e9)
	a = m.M
	if fa < 0 {
		goto f
	}
	n = m.G1
	b4 = 0
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	e = Fn3795(m, n+761724, b4, fb, c, fc, fd, fe)
	a = m.M
	if e == b4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		q = e
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = e
	i = c
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+176+aq)))
	if A == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	cc = aq + 4
	if cc != 104 {
		aq = cc
		goto T
	}
	ci = q
	goto r
i:
	if l2 != 2 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aY + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	dH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dH != 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
W:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dI != 0 {
		goto Y
	}
	dJ = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a1 {
		goto Z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a1 + 1
Z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dL
Y:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dM != 0 {
		goto aa
	}
	dN = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a2 {
		goto ab
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a2 + 1
ab:
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dQ != 0 {
		goto ac
	}
	dR = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < a3 {
		goto ad
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = a3 + 1
ad:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
ac:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dU != 0 {
		goto ae
	}
	dV = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a4 {
		goto af
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = a4 + 1
af:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dX
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dY != 0 {
		goto ag
	}
	dZ = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < a5 {
		goto ah
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = a5 + 1
ah:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
ag:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d2 != 0 {
		goto ai
	}
	d3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[59])))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = P
ai:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d4 != 0 {
		goto ak
	}
	d5 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < a7 {
		goto al
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = a7 + 1
al:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d8 != 0 {
		goto am
	}
	d9 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < a8 {
		goto an
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = a8 + 1
an:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
am:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ec != 0 {
		goto ao
	}
	ed = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a9 {
		goto ap
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a9 + 1
ap:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
ao:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eg != 0 {
		goto aq
	}
	eh = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ba {
		goto ar
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = ba + 1
ar:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
aq:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ek != 0 {
		goto as
	}
	el = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bb {
		goto at
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bb + 1
at:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = en
as:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo != 0 {
		goto au
	}
	ep = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bc {
		goto av
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bc + 1
av:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
au:
	es = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if es != 0 {
		goto aw
	}
	et = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bd {
		goto ax
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bd + 1
ax:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ev
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ew != 0 {
		goto ay
	}
	ex = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < be {
		goto az
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = be + 1
az:
	ez = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ez
ay:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eA != 0 {
		goto aA
	}
	eB = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bf {
		goto aB
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = bf + 1
aB:
	eD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eD
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eE != 0 {
		goto aC
	}
	eF = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bg {
		goto aD
	}
	eG = m.G14
	*(*int32)(unsafe.Add(a, uint32(eG))) = bg + 1
aD:
	eH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eH
aC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eI != 0 {
		goto aE
	}
	eJ = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bh {
		goto aF
	}
	eK = m.G26
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh + 1
aF:
	eL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
aE:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eM != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eN != 0 {
		goto aI
	}
	eO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < bj {
		goto aJ
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = bj + 1
aJ:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eQ
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eR != 0 {
		goto aK
	}
	eS = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bk {
		goto aL
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = bk + 1
aL:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eU
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bl != 0 {
		R = bl
		goto aM
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = v
	R = v
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bn != 0 {
		S = bn
		goto aO
	}
	eV = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bo {
		goto aP
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bo + 1
aP:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bp
	S = bp
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bq != 0 {
		f = bq
		g = S
		h = R
		goto b
	}
	eX = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < br {
		goto aQ
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = br + 1
aQ:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	f = bs
	g = S
	h = R
	goto b
j:
	G = 0
	cl = m.G1
	cm = Fn3972(m, l3, l1+l2<<2, b+64, G, b+176, l2, D, cl+61854, G)
	a = m.M
	if cm < G {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		goto aR
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if co != 0 {
		goto aT
	}
	cp = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aw {
		goto aU
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aw + 1
aU:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cr
aT:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs != 0 {
		goto aV
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto aW
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
aW:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cv
aV:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cw != 0 {
		goto aX
	}
	cx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ay {
		goto aY
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = ay + 1
aY:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cz
aX:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cA != 0 {
		goto aZ
	}
	cB = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < az {
		goto a0
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = az + 1
a0:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE != 0 {
		goto a1
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto a2
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
a2:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
a1:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cI != 0 {
		goto a3
	}
	cJ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[59])))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cK != 0 {
		goto a5
	}
	cL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aC {
		goto a6
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aC + 1
a6:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
a5:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cO != 0 {
		goto a7
	}
	cP = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aD {
		goto a8
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aD + 1
a8:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
a7:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cS != 0 {
		goto a9
	}
	cT = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aE {
		goto ba
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aE + 1
ba:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cW != 0 {
		goto bb
	}
	cX = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aF {
		goto bc
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF + 1
bc:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cZ
bb:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c0 != 0 {
		goto bd
	}
	c1 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aG {
		goto be
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aG + 1
be:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c4 != 0 {
		goto bf
	}
	c5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aH {
		goto bg
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aH + 1
bg:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c7
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c8 != 0 {
		goto bh
	}
	c9 = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aI {
		goto bi
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = aI + 1
bi:
	db = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = db
bh:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dc != 0 {
		goto bj
	}
	dd = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aJ {
		goto bk
	}
	de = m.G14
	*(*int32)(unsafe.Add(a, uint32(de))) = aJ + 1
bk:
	df = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = df
bj:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg != 0 {
		goto bl
	}
	dh = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aK {
		goto bm
	}
	di = m.G14
	*(*int32)(unsafe.Add(a, uint32(di))) = aK + 1
bm:
	dj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto bn
	}
	dl = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto bo
	}
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
bo:
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dn
bn:
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if do != 0 {
		goto bp
	}
	dp = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto bq
	}
	dq = m.G26
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
bq:
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dr
bp:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ds != 0 {
		goto br
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
br:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dt != 0 {
		goto bt
	}
	du = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aO {
		goto bu
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = aO + 1
bu:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
bt:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dx != 0 {
		goto bv
	}
	dy = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aP {
		goto bw
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aP + 1
bw:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dA
bv:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aQ != 0 {
		s = aQ
		goto bx
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = r
	s = r
bx:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aS != 0 {
		t = aS
		goto bz
	}
	dB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aT {
		goto bA
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aT + 1
bA:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	t = aU
bz:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aV != 0 {
		u = aV
		goto bB
	}
	dD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aW {
		goto bC
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aW + 1
bC:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aX
	u = aX
bB:
	if 1 < uint32(l2) {
		f = u
		g = t
		h = s
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if dF == 0 {
		cd = l2
		goto l
	}
	K = l2 + 1
	if K == 2 {
		f = u
		g = t
		h = s
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b+176+K<<2)))
	if dG == 0 {
		cd = K
		goto l
	}
	f = u
	g = t
	h = s
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	goto j
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	goto k
a:
	b7 = m.G1
	Fn3811(m, b7+61825, l, b7+1634)
	a = m.M
	q = 0
	i = k
	goto c
m:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	bx = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if bx != 0 {
		c = bx
		goto s
	}
	by = 1427
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		k = bz
		l = by
		goto a
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	k = bB
	l = by
	goto a
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		k = c
		l = z
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		k = c
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = z
	goto a
}
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, fc, b, fd, X, ak, al, bA, am, bB, an, bC, ao, bD, ap, bE int32
	var aq, bF, ar, bG, as, bH, at, bI, au, bJ, av, bK, aw, bL, ax, bM int32
	var ay, bN, az, bO, aA, bP, aB, bQ, aC, fe, ff, fg, fh, bR, fi, fj int32
	var fk, fl, bS, fm, fn, fo, aD, bT, fp, fq, bU, fr, fs, ft, fu, bV int32
	var fv, fw, fx, fy, bW, fz, fA, fB, fC, bX, fD, fE, fF, fG, bY, fH int32
	var fI, fJ, fK, bZ, fL, fM, fN, fO, b0, fP, fQ, fR, fS, b1, fT, fU int32
	var fV, fW, b2, fX, fY, b3, Y, b4, aE, b5, fZ, b6, f0, b7, aF, b8 int32
	var f1, b9, f2, ca, aG, cb, f3, cc, f4, cd, aH, f5, Z, f6, f7, f8 int32
	var aI, ce, aJ, cf, aK, cg, aL, ch, aM, ci, aN, cj, aO, ck, aP, cl int32
	var aQ, cm, aR, cn, aS, co, aT, cp, aU, cq, aV, cr, aW, cs, aa, ct int32
	var cu, aX, cv, f9, cw, ga, cx, gb, gc, gd, ge, cy, gf, gg, gh, aY int32
	var cz, gi, gj, cA, gk, gl, gm, gn, cB, gp, gq, gr, gs, cC, gt, gu int32
	var gv, gw, cD, gx, gy, gz, gA, cE, gB, gC, gD, gE, cF, gF, gG, gH int32
	var gI, cG, gJ, gK, gL, gM, cH, gN, gO, gP, gQ, cI, gR, gS, cJ, ab int32
	var cK, aZ, cL, gT, cM, gU, cN, a0, cO, gV, cP, gW, cQ, a1, cR, gX int32
	var cS, gY, cT, y, z, A, f, cU, ac, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, cV, gZ, cW, cX, ad, g0, B, g1, cY, cZ int32
	var c0, g2, g3, g4, bf, ae, c1, c2, c3, c4, g5, c5, c6, c7, c8, c9 int32
	var c, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, g6, g7, g8, dq, bg, g9, dr, ha, hb, C, ds, dt, du, hc, hd int32
	var he, hf, hg, dv, dw, hh, bh, hi, J, dx, dy, hj, hk, hl, dz, h int32
	var hm, dA, bi, hn, dB, ho, hp, D, hq, hr, bj, bk, dC, dD, dE, dF int32
	var E, dG, K, dH, dI, dJ, dK, dL, dM, dN, dO, dP, F, hs, ht, hu int32
	var dQ, dR, dS, af, dT, hv, ag, hw, dU, hx, dV, hy, hz, k, dW, hA int32
	var bl, hB, L, dX, dY, hC, hD, hE, dZ, l, hF, d0, hG, d1, hH, hI int32
	var r, d2, d3, d4, d5, d6, d7, d8, hJ, hK, N, d9, ah, n, ea, eb int32
	var hL, bm, hM, O, ec, ed, hN, hO, hP, ee, s, ef, eg, eh, ei, ej int32
	var G, hQ, ek, hR, el, hS, bn, em, en, eo, hT, bo, ep, hU, bp, eq int32
	var hV, bq, hW, P, er, es, hX, hY, hZ, et, i, eu, h0, br, h1, Q int32
	var ev, ew, h2, h3, h4, ex, H, h5, h6, bs, bt, ey, ez, eA, eB, I int32
	var eC, R, eD, h7, eE, eF, eG, eH, eI, eJ, eK, eL, eM, h8, bu, h9 int32
	var S, eN, eO, ia, ib, ic, eP, t, eQ, eR, eS, id, eT, ie, eU, ig int32
	var ih, bv, eV, bw, g, eW, bx, eX, ii, ij, ik, by, eY, il, im, in int32
	var T, io, ip, iq, ir, j, U, V, u, o, v, eZ, e0, p, q, w int32
	var e1, e2, e3, e4, d, e, e5, W, x, e6, e7, bz, ai, e8, e9, fa int32
	var fb int32
	_, _, _, _ = f8, g0, g1, g4
	aj = 0
	fc = m.G0
	b = fc - 224
	m.G0 = b
	base.MemoryFill(m, b+144, aj, int32(68))
	fd = m.G1
	base.MemoryCopy(m, b+64, fd+815456, int32(72))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aj {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto g
	}
	if ak == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	case 16:
		goto F
	case 17:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 42065
	g1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	cY = B + 7696
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	if l2 < 1 {
		goto aI
	}
	cZ = 17
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	if l2 < 1 {
		goto aK
	}
	c0 = B + 29040
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, B+106044, b)
	a = m.M
g:
	bf = 0
aM:
	ae = *(*int32)(unsafe.Add(a, uint32(b+144+bf)))
	if ae == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	c3 = bf + 4
	if c3 != 68 {
		bf = c3
		goto aM
	}
	c4 = m.G1
	Fn6255(m, c4+42049, 435, c4+2714)
	a = m.M
	fb = 0
aN:
	m.G0 = b + 224
	return fb
c:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	bz = 0
aO:
	ai = *(*int32)(unsafe.Add(a, uint32(b+144+bz)))
	if ai == 0 {
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	fa = bz + 4
	if fa != 68 {
		bz = fa
		goto aO
	}
	fb = W
	goto aN
a:
	e5 = m.G1
	Fn6255(m, e5+42049, e, e5+2714)
	a = m.M
	W = 0
	x = d
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < da {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = da + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	db = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < db {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = db + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bc
	dc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bb
	dd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	de = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < df {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = df + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a8
	dg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = di + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a5
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	dl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = do + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dp + 1
a4:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[71])))
	if g7 == 0 {
		goto I
	}
	g8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[74])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dr == 0 {
		goto a5
	}
	ha = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, bg, dq)
	a = m.M
	C = ha
a6:
	ds = 454
	if C == 0 {
		d = c
		e = ds
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	hc = m.G5
	if C != hc {
		goto I
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[78])))
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dv = 0
	Fn6291(m, hg, he, dv, dv)
	a = m.M
	d = c
	e = ds
	goto a
K:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	c5 = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ac, 0)
	a = m.M
	if c5 != 0 {
		c = c5
		goto H
	}
	c6 = 435
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		d = c7
		e = c6
		goto a
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	d = c9
	e = c6
	goto a
d:
	cU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[69])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	if cV < 1 {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if gZ != 92 {
		goto K
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[70]))) = cX
	ad = *(*int32)(unsafe.Add(a, uint32(cW+957284+cX<<2)+uint32(_consts[79])))
	base.MemoryFill(m, ad, int32(0), int32(92))
	g0 = m.Env.PyObject_Init(m, ad, ac)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	c = ad
	goto H
o:
	switch l2 + -1 {
	case 0:
		cu = aj
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 9:
		goto U
	case 10:
		goto V
	case 11:
		goto W
	case 12:
		goto X
	case 13:
		goto Y
	case 14:
		goto Z
	case 15:
		goto aa
	case 16:
		goto a7
	default:
		goto aF
	}
p:
	aC = 0
	fe = m.G1
	ff = Fn6687(m, l3, l1+l2<<2, b+64, aC, b+144, l2, ak, fe+42065, aC)
	a = m.M
	if ff < aC {
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fg != 0 {
		goto a8
	}
	fh = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < bR {
		goto a9
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = bR + 1
a9:
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fj
a8:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fk != 0 {
		goto ba
	}
	fl = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < bS {
		goto bb
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = bS + 1
bb:
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fn
ba:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fo != 0 {
		goto bc
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
bc:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fp != 0 {
		goto be
	}
	fq = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < bU {
		goto bf
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = bU + 1
bf:
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fs
be:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ft != 0 {
		goto bg
	}
	fu = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bV {
		goto bh
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = bV + 1
bh:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fw
bg:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fx != 0 {
		goto bi
	}
	fy = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bW {
		goto bj
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bW + 1
bj:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
bi:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB != 0 {
		goto bk
	}
	fC = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < bX {
		goto bl
	}
	fD = m.G26
	*(*int32)(unsafe.Add(a, uint32(fD))) = bX + 1
bl:
	fE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
bk:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if fF != 0 {
		goto bm
	}
	fG = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < bY {
		goto bn
	}
	fH = m.G14
	*(*int32)(unsafe.Add(a, uint32(fH))) = bY + 1
bn:
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
bm:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fJ != 0 {
		goto bo
	}
	fK = m.G14
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < bZ {
		goto bp
	}
	fL = m.G14
	*(*int32)(unsafe.Add(a, uint32(fL))) = bZ + 1
bp:
	fM = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fM
bo:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fN != 0 {
		goto bq
	}
	fO = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < b0 {
		goto br
	}
	fP = m.G14
	*(*int32)(unsafe.Add(a, uint32(fP))) = b0 + 1
br:
	fQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fQ
bq:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fR != 0 {
		goto bs
	}
	fS = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b1 {
		goto bt
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b1 + 1
bt:
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fU
bs:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fV != 0 {
		goto bu
	}
	fW = m.G14
	b2 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < b2 {
		goto bv
	}
	fX = m.G14
	*(*int32)(unsafe.Add(a, uint32(fX))) = b2 + 1
bv:
	fY = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fY
bu:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b3 != 0 {
		aE = b3
		goto bw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Y
	aE = Y
bw:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b5 != 0 {
		aF = b5
		goto by
	}
	fZ = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < b6 {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = b6 + 1
bz:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b7
	aF = b7
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b8 != 0 {
		aG = b8
		goto bA
	}
	f1 = m.G14
	b9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < b9 {
		goto bB
	}
	f2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(f2))) = b9 + 1
bB:
	ca = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ca
	aG = ca
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cb != 0 {
		aH = cb
		goto bC
	}
	f3 = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cc {
		goto bD
	}
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f4))) = cc + 1
bD:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	aH = cd
bC:
	if l2 != 0 {
		y = aH
		z = aG
		A = aF
		f = aE
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if f5 != 0 {
		y = aH
		z = aG
		A = aF
		f = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 42065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 106664
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, Z+106044, b+32)
	a = m.M
	goto g
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	goto p
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	goto q
s:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bO + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	goto r
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	goto s
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	goto t
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	goto u
w:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	goto v
x:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	goto w
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bI + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	goto x
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	goto y
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aq
	goto A
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ao
	goto C
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bC {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bC + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	goto D
F:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = am
	goto E
aE:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al
	goto F
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cv {
		cw = cu
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cv + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cw = f9
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if cw != 0 {
		goto bW
	}
	ga = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < cx {
		goto bX
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cx + 1
bX:
	gc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gc
bW:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gd != 0 {
		goto bY
	}
	ge = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < cy {
		goto bZ
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = cy + 1
bZ:
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gg
bY:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gh != 0 {
		goto b0
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cz {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cz + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aY
b0:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gi != 0 {
		goto b2
	}
	gj = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < cA {
		goto b3
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = cA + 1
b3:
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gl
b2:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gm != 0 {
		goto b4
	}
	gn = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < cB {
		goto b5
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = cB + 1
b5:
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
b4:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gr != 0 {
		goto b6
	}
	gs = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < cC {
		goto b7
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = cC + 1
b7:
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
b6:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gv != 0 {
		goto b8
	}
	gw = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cD {
		goto b9
	}
	gx = m.G26
	*(*int32)(unsafe.Add(a, uint32(gx))) = cD + 1
b9:
	gy = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gy
b8:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gz != 0 {
		goto ca
	}
	gA = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cE {
		goto cb
	}
	gB = m.G14
	*(*int32)(unsafe.Add(a, uint32(gB))) = cE + 1
cb:
	gC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gC
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gD != 0 {
		goto cc
	}
	gE = m.G14
	cF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cF {
		goto cd
	}
	gF = m.G14
	*(*int32)(unsafe.Add(a, uint32(gF))) = cF + 1
cd:
	gG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG
cc:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gH != 0 {
		goto ce
	}
	gI = m.G14
	cG = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < cG {
		goto cf
	}
	gJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cG + 1
cf:
	gK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gK
ce:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if gL != 0 {
		goto cg
	}
	gM = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cH {
		goto ch
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cH + 1
ch:
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
cg:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gP != 0 {
		goto ci
	}
	gQ = m.G14
	cI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cI {
		goto cj
	}
	gR = m.G14
	*(*int32)(unsafe.Add(a, uint32(gR))) = cI + 1
cj:
	gS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gS
ci:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cJ != 0 {
		aZ = cJ
		goto ck
	}
	ab = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ab
	aZ = ab
ck:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cL != 0 {
		a0 = cL
		goto cm
	}
	gT = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < cM {
		goto cn
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = cM + 1
cn:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	a0 = cN
cm:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cO != 0 {
		a1 = cO
		goto co
	}
	gV = m.G14
	cP = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < cP {
		goto cp
	}
	gW = m.G14
	*(*int32)(unsafe.Add(a, uint32(gW))) = cP + 1
cp:
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cQ
	a1 = cQ
co:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cR != 0 {
		y = cR
		z = a1
		A = a0
		f = aZ
		goto d
	}
	gX = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < cS {
		goto cq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = cS + 1
cq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cT
	y = cT
	z = a1
	A = a0
	f = aZ
	goto d
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	cu = aa
	goto L
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto M
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cr {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cr + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	goto N
P:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cq + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	goto O
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cp + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	goto P
R:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < co {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = co + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	goto Q
S:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cn + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	goto R
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cm {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	goto S
U:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cl {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	goto T
V:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ck {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ck + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	goto U
W:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cj + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	goto V
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aM
	goto W
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ch {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ch + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	goto X
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	goto Y
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	goto Z
a7:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aI
	goto aa
aG:
	cY = B + 8377
	goto aH
aI:
	cZ = 1
	goto aJ
aK:
	c0 = B + 106664
	goto aL
I:
	dw = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[72])))
	bh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[73])))
	hi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bh, hi)
	a = m.M
	if J == 0 {
		goto cH
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		h = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dx + 1
	h = J
ab:
	hm = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[74])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dB == 0 {
		goto cI
	}
	ho = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bi, dA)
	a = m.M
	D = ho
cJ:
	if D != 0 {
		goto cK
	}
	p = 0
	q = 455
	w = h
e:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto ac
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if p == 0 {
		d = c
		e = q
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		d = c
		e = q
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		d = c
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c
	e = q
	goto a
a5:
	hb = m.Env.PyObject_GetAttr(m, bg, dq)
	a = m.M
	C = hb
	goto a6
cH:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto ad
	}
	hj = m.G20
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, dy, hk)
	a = m.M
	if hl != 0 {
		goto cL
	}
	d = c
	e = 455
	goto a
ad:
	dz = Fn6258(m, bh)
	a = m.M
	if dz != 0 {
		h = dz
		goto ab
	}
	d = c
	e = 455
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
cI:
	hp = m.Env.PyObject_GetAttr(m, bi, dA)
	a = m.M
	D = hp
	goto cJ
cK:
	hq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hr = m.G32
	if hq == hr {
		goto cM
	}
	E = 0
	dG = b + 68
	K = h
	dH = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	dI = 0
	dJ = Fn6235(m, K, dG, dH, dI)
	a = m.M
	if E == dI {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto ae
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	if dJ != 0 {
		goto cO
	}
	d = c
	e = 455
	goto a
cM:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dC + 1
cP:
	dD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dD + 1
cQ:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	E = bk
	dG = b + 64
	K = bj
	dH = 2
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dJ
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hs = m.G26
	if F == hs {
		goto ah
	}
	ht = m.G14
	if F == ht {
		goto ah
	}
	hu = m.G5
	if F != hu {
		goto cR
	}
ah:
	dQ = m.G26
	if F != dQ {
		af = F
		goto ai
	}
	ag = dQ
cS:
	hw = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[80])))
	hx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dV == 0 {
		goto cT
	}
	hy = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ag, dU)
	a = m.M
	k = hy
cU:
	if k != 0 {
		goto cV
	}
	d = c
	e = 456
	goto a
aj:
	p = 0
	q = 456
	w = k
	goto e
b:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto ak
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	p = 0
	q = u
	w = v
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ea + 1
cW:
	eb = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[72])))
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[75])))
	hM = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bm, hM)
	a = m.M
	if O == 0 {
		goto cX
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ec {
		s = O
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ec + 1
	s = O
al:
	ef = m.Env.PyObject_IsInstance(m, n, s)
	a = m.M
	if ef == -1 {
		bn = s
		goto am
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		goto ao
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	if ej != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ef == 0 {
		goto cY
	}
	hQ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[81])))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if el == 0 {
		goto cZ
	}
	hS = m.T0[el].(func(*base.Module, int32, int32) int32)(m, G, ek)
	a = m.M
	bo = hS
c0:
	if bo != 0 {
		bp = bo
		goto k
	}
	d = c
	e = 458
	goto a
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		ah = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dT + 1
	hv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = hv
	goto f
cR:
	dR = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if !(0 <= dR) {
		d = c
		e = 456
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dR != 0 {
		ag = dS
		goto cS
	}
	af = dS
	goto ai
cT:
	hz = m.Env.PyObject_GetAttr(m, ag, dU)
	a = m.M
	k = hz
	goto cU
cV:
	dW = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[72])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[82])))
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bl, hB)
	a = m.M
	if L == 0 {
		goto c1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		l = L
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dX + 1
	l = L
ap:
	hF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[83])))
	hG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if d1 == 0 {
		goto c2
	}
	hH = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, l, d0)
	a = m.M
	r = hH
c3:
	if r != 0 {
		goto c4
	}
	p = l
	q = 456
	w = k
	goto e
c1:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto c5
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dY, hD)
	a = m.M
	if hE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	dZ = Fn6258(m, bl)
	a = m.M
	if dZ == 0 {
		goto aj
	}
	l = dZ
	goto ap
c2:
	hI = m.Env.PyObject_GetAttr(m, l, d0)
	a = m.M
	r = hI
	goto c3
c4:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	d4 = m.Env.PyObject_IsInstance(m, k, r)
	a = m.M
	if d4 == -1 {
		u = 456
		o = r
		v = k
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto ar
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	hJ = m.G14
	hK = m.G26
	if d4 != 0 {
		goto c6
	}
	N = hJ
c7:
	d9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d9 {
		ah = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = d9 + 1
	ah = N
	goto f
c6:
	N = hK
	goto c7
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	eq = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[72])))
	bq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bq, hW)
	a = m.M
	if P == 0 {
		goto c8
	}
	er = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < er {
		i = P
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = er + 1
	i = P
at:
	eu = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[77])))
	h1 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, h0, br, h1)
	a = m.M
	if Q == 0 {
		goto c9
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ev {
		H = Q
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev + 1
	H = Q
au:
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h6 = m.G32
	if h5 == h6 {
		goto da
	}
	I = 0
	eC = b + 68
	R = i
	eD = -2147483646
db:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h7
	eE = 0
	eF = Fn6235(m, R, eC, eD, eE)
	a = m.M
	if I == eE {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eG {
		goto l
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eH
	if eH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eK {
		goto aw
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eL
	if eL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if eF != 0 {
		goto dc
	}
	d = c
	e = 461
	goto a
cY:
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		bp = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ep + 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = hU
	goto k
cZ:
	hT = m.Env.PyObject_GetAttr(m, G, ek)
	a = m.M
	bo = hT
	goto c0
am:
	em = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	eo = 457
	if bn == 0 {
		d = c
		e = eo
		goto a
	}
	u = eo
	o = bn
	v = 0
	goto b
cX:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto dd
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, ed, hO)
	a = m.M
	if hP == 0 {
		goto de
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ee = Fn6258(m, bm)
	a = m.M
	if ee != 0 {
		s = ee
		goto al
	}
de:
	bn = 0
	goto am
c8:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto ay
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, es, hY)
	a = m.M
	if hZ != 0 {
		goto df
	}
	d = c
	e = 461
	goto a
ay:
	et = Fn6258(m, bq)
	a = m.M
	if et != 0 {
		i = et
		goto at
	}
	d = c
	e = 461
	goto a
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
az:
	p = 0
	q = 461
	w = i
	goto e
c9:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto dg
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ew, h3)
	a = m.M
	if h4 == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	ex = Fn6258(m, br)
	a = m.M
	if ex == 0 {
		goto az
	}
	H = ex
	goto au
da:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ey {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ey + 1
dh:
	ez = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ez {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ez + 1
di:
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	I = bt
	eC = b + 64
	R = bs
	eD = 3
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eF
	eM = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[72])))
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[75])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bu, h9)
	a = m.M
	if S == 0 {
		goto dj
	}
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		t = S
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eN + 1
	t = S
aB:
	eQ = m.Env.PyObject_IsInstance(m, f, t)
	a = m.M
	if eQ != -1 {
		goto dk
	}
	u = 462
	o = t
	v = 0
	goto b
dj:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto aC
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, eO, ib)
	a = m.M
	if ic != 0 {
		goto dl
	}
	d = c
	e = 462
	goto a
aC:
	eP = Fn6258(m, bu)
	a = m.M
	if eP != 0 {
		t = eP
		goto aB
	}
	d = c
	e = 462
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
dk:
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	if eQ == 0 {
		goto dm
	}
	id = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[81])))
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eU == 0 {
		goto dn
	}
	ig = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, f, eT)
	a = m.M
	bv = ig
do:
	if bv != 0 {
		bw = bv
		goto m
	}
	d = c
	e = 463
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto dp
	}
	d = c
	e = 467
	goto a
dm:
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eV {
		bw = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eV + 1
	bw = f
	goto m
dn:
	ih = m.Env.PyObject_GetAttr(m, f, eT)
	a = m.M
	bv = ih
	goto do
dp:
	eW = 0
	bx = 467
	eX = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[84])))
	ij = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[85])))
	ik = m.Env.PyDict_SetItem(m, g, ii, ij)
	a = m.M
	if ik < eW {
		u = bx
		o = g
		v = eW
		goto b
	}
	by = 0
	eY = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[86])))
	im = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[87])))
	in = m.Env.PyDict_SetItem(m, g, il, im)
	a = m.M
	if in < by {
		u = bx
		o = g
		v = by
		goto b
	}
	T = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	ip = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	j = Fn6233(m, T+815528, 8, io, c, ip, iq, ir)
	a = m.M
	if j == 0 {
		u = bx
		o = g
		v = by
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = g
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	if U == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= V {
		W = j
		x = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	if V == 1073741823 {
		W = j
		x = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		W = j
		x = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = j
	x = c
	goto c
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
	Fn6255(m, fW+51570, t, fW+2714)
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
	iv = m.Env.PyErr_Format(m, iu, fM+55209, b+32)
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
	ft = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[91])))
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
	Fn6255(m, eQ+51530, aE, eQ+2714)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[92])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[93])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[94])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[72])))
	be = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[95])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[96])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[97])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gw
	P = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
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
	gD = m.Env.PyErr_Format(m, gC, gA+106128, b+48)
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
	gG = m.Env.PyErr_Format(m, gF, cX+55209, b+64)
	a = m.M
	d = bo
	e = u
	goto a
bA:
	cY = 106664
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
	gL = m.Env.PyErr_Format(m, gK, da+55209, b+80)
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
	db = 106664
	goto bF
bv:
	bv = 0
	df = 665
	dg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[86])))
	gP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[100])))
	gQ = m.Env.PyDict_SetItem(m, D, gO, gP)
	a = m.M
	if gQ < bv {
		d = bv
		e = df
		goto a
	}
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[89])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[72])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	bw = Fn6233(m, an+815688, 8, gR, c, gS, gT, gU)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[95])))
	E = Fn6228(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		i = dh
		t = 671
		goto b
	}
	gX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[94])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	F = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[99])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[86])))
	hj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[100])))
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
	hb = m.Env.PyErr_Format(m, ha, g8+106128, b)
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
	he = m.Env.PyErr_Format(m, hd, dI+55209, b+16)
	a = m.M
	d = f
	e = dH
	goto a
bX:
	dJ = 106664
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
	hl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[103])))
	hm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[89])))
	hn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[72])))
	ho = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[104])))
	aT = Fn6233(m, av+815704, 8, hl, c, hm, hn, ho)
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
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[95])))
	G = Fn6228(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	if G == 0 {
		d = dX
		e = 689
		goto a
	}
	hr = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[105])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[106])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[92])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[107])))
	if eH != 0 {
		eI = m.G1
		eJ = eH + -1
		*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(eI+957284+eJ<<2)+uint32(_consts[108])))
		m.Env.X_Py_NewReference(m, eK)
		a = m.M
		a1 = eK
		goto T
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[109])))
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
	m.Env.PyErr_SetString(m, h2, h0+52899)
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
	m.Env.PyErr_SetString(m, ip, in+52899)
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
	fN = 106664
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
	ky = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 57445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bT + 29040
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_Format(m, ie, bT+106044, b+16)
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
	Fn6255(m, h5+57409, 2524, h5+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC + 57445
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC + 29040
	kv = m.G16
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, cC+106044, b+176)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP + 57445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = m.G16
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, dP+96156, b+48)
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
	ii = Fn6687(m, l3, dG, b+208, cK, b+224, l2, bS, ih+57445, cK)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ + 57445
	h9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h9
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, cJ+96156, b)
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
	h8 = Fn6687(m, l3, dG, b+208, cI, b+224, l2, bS, h7+57445, cI)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[113])))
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
	Fn6255(m, hC+57409, bE, hC+2714)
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
	jy = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[72])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[114])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[115])))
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
	ku = m.Env.PyErr_Format(m, kt, hm+55209, b+96)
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
	iP = m.Env.PyErr_Format(m, iO, iM+106128, b+144)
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
	eX = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[116])))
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
	i2 = m.Env.PyErr_Format(m, i1, iZ+106128, b+112)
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
	iT = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[72])))
	cV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[117])))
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
	iS = m.Env.PyErr_Format(m, iR, ee+55209, b+160)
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
	ef = 106664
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
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[72])))
	cY = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[117])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[118])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[117])))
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
	i7 = m.Env.PyErr_Format(m, i6, es+55209, b+128)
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
	et = 106664
	goto bS
bQ:
	jc = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[119])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[120])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[72])))
	df = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[121])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[72])))
	dj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[117])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[116])))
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
	jR = m.Env.PyErr_Format(m, jQ, jO+106128, b+64)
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
	jU = m.Env.PyErr_Format(m, jT, fJ+55209, b+80)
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
	fK = 106664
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
	kg = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[72])))
	dk = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[117])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[119])))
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
	hn = 106664
	goto bn
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[123])))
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
	hj = m.Env.PyErr_Format(m, hi, aO+106044, b)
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
	Fn9664(m, hd+8348, 240, hd+3039)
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
	jw = m.Env.PyErr_Format(m, jv, bv+106044, b+32)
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
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[124])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[125])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[124])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[126])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[124])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[127])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[124])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[127])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[128])))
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
	iV = Fn9669(m, P, a9, a8)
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
	hl = Fn9766(m, l3, cK, b+80, b+64, l2, aN, hk+8370)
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
	hg = Fn9766(m, l3, cK, b+80, b+64, l2, aN, hf+8370)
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
	Fn9664(m, g0+8348, aJ, g0+3039)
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
	bL = Fn9676(m, bK)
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
	Fn9664(m, bm+8348, 251, bm+3039)
	a = m.M
	Fn9665(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[124])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[129])))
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
	aI = Fn9669(m, aH, gk, gj)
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
	bN = Fn9676(m, bM)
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
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[125])))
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
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[130])))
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
	Y = Fn9669(m, aq, dr, dq)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[124])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[125])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[131])))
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
	dh = Fn9676(m, bR)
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
	hY = Fn9677(m, L, E)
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
	dY = Fn9676(m, bX)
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
	ca = Fn9676(m, b9)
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
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[124])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[129])))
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
	cy = Fn9669(m, aD, fX, fY)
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
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[124])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[127])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[132])))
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
	cf = Fn9676(m, ce)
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
	ck = Fn9676(m, cj)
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
	cw = Fn9676(m, cv)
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
	ge = Fn9676(m, cB)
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
