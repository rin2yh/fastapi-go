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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 49065
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 107899
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aY+107279, b+64)
	a = m.M
e:
	gh = m.G1
	Fn780(m, gh+49038, 2442, gh+2244)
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
	Fn780(m, f8+49038, n, f8+2244)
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
	Fn780(m, cz+49038, 2451, cz+2244)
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
	gl = Fn927(m, l3, l1+l2<<2, b+128, bu, b+124, l2, bs, gk+49065, bu)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 49065
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 107899
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aW+107279, b+96)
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
	Fn780(m, f7+49038, t, f7+2244)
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
	hk = m.Env.Py_EnterRecursiveCall(m, hj+14230)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g6
		g7 = m.G16
		g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
		g9 = m.Env.PyErr_Format(m, g8, cZ+29047, b)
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
	hz = m.Env.PyErr_Format(m, hy, hw+72199, b+16)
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
	m.Env.PyErr_SetString(m, ho, hm+53532)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = hX
		hY = m.G16
		hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
		h0 = m.Env.PyErr_Format(m, hZ, d0+29047, b+32)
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
	il = m.Env.PyErr_Format(m, ik, ii+72199, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 52260
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a0
	}
	cS = Q + 7868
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
	cU = Q + 29282
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, Q+107279, b)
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
	Fn2591(m, cZ+52246, 39, cZ+2886)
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
	Fn2591(m, ju+52246, ct, cs)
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
	gL = Fn2694(m, l3, l1+l2<<2, b+80, bC, b+64, l2, by, gK+52260, bC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 52260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 107899
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, a4+107279, b+32)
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
	cS = Q + 8549
	goto a1
a2:
	cT = 1
	goto a3
a4:
	cU = Q + 107899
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
	Fn2591(m, bU+52246, bO, bP)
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
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cj, gI, b, c, gJ, gK, ck, gL, gM, gN, cl, gO, bz, gP, aq, cm int32
	var cn, gQ, gR, gS, co, n, gT, gU, bA, bB, cp, cq, cr, cs, ar, ct int32
	var cu, S, gV, cv, f, cw, cx, cy, cz, gW, gX, gY, gZ, cA, cB, cC int32
	var cD, J, cE, T, cF, g0, g1, g2, t, cG, cH, as, bC, e, cI, g3 int32
	var g4, cJ, cK, bc, cL, g5, bD, bd, cM, g6, bE, be, cN, g7, cO, bF int32
	var cP, cQ, at, g8, g9, ha, hb, bG, cR, cS, cT, hc, hd, he, bf, cU int32
	var bg, cV, bh, cW, bH, cX, cY, cZ, c0, bI, c1, au, av, aw, ax, c2 int32
	var c3, i, c4, c5, hf, hg, ay, U, bJ, hh, c6, K, hi, V, hj, az int32
	var hk, hl, c7, c8, c9, da, db, dc, dd, aA, aB, aC, aD, de, hm, bK int32
	var hn, aE, df, dg, ho, hp, hq, dh, o, hr, di, hs, dj, ht, hu, L int32
	var dk, dl, dm, hv, dn, do, dp, hw, hx, dq, hy, bL, hz, aF, dr, ds int32
	var hA, hB, hC, dt, du, hD, hE, u, hF, hG, bM, bN, dv, dw, dx, dy int32
	var dz, aG, dA, bO, hH, hI, bi, dB, dC, dD, dE, hJ, hK, W, hL, dF int32
	var dG, dH, bj, dI, hM, hN, hO, hP, hQ, dJ, aH, dK, dL, dM, dN, bP int32
	var dO, dP, dQ, dR, hR, hS, hT, dS, hU, hV, h, hW, dT, bQ, hX, dU int32
	var hY, hZ, N, h0, h1, h2, g, dV, dW, dX, h3, h4, h5, h6, dY, dZ int32
	var d0, O, d1, h7, d2, bR, h8, d3, h9, ia, p, aI, bS, j, d4, ib int32
	var ic, v, d5, id, d6, ie, d7, ig, ih, P, d8, d9, ii, ea, eb, ec int32
	var ij, ik, w, ed, il, im, bT, bU, ee, ef, eg, eh, bk, ei, X, ej int32
	var in, io, Q, ek, bl, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ip, iq, x, ir, is, bV, bW, ew, ex, ey, ez, bX, aJ, eA, eB, it int32
	var R, eC, eD, iu, iv, Y, eE, iw, ix, eF, eG, eH, eI, iy, eJ, bY int32
	var iz, eK, iA, iB, bZ, iC, iD, Z, iE, eL, eM, eN, eO, iF, iG, iH int32
	var iI, iJ, bm, eP, iK, iL, iM, iN, iO, eQ, aK, eR, eS, eT, eU, b0 int32
	var eV, eW, eX, eY, iP, eZ, iQ, iR, l, iS, e0, b1, iT, e1, iU, iV int32
	var y, iW, e2, b2, iX, e3, iY, iZ, q, e4, i0, e5, i1, e6, i2, i3 int32
	var aa, e7, e8, i4, i5, b3, b4, e9, fa, fb, fc, fd, b5, aL, fe, aM int32
	var ff, fg, fh, fi, fj, fk, fl, i6, z, i7, i8, b6, b7, fm, fn, fo int32
	var fp, aN, fq, fr, b8, i9, ja, jb, aO, fs, ft, fu, fv, fw, fx, b9 int32
	var fy, fz, fA, fB, jc, k, jd, fC, ca, je, fD, jf, jg, r, fE, fF int32
	var fG, jh, fH, ji, fI, jj, jk, A, fJ, fK, jl, fL, cb, jm, fM, jn int32
	var jo, s, fN, fO, fP, jp, fQ, jq, fR, jr, js, ab, fS, fT, jt, ju int32
	var cc, cd, fU, fV, fW, fX, fY, ac, aP, fZ, f0, aQ, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, jv, B, jw, jx, ce, cf, ga, gb, gc, gd, aR int32
	var ge, gf, cg, jy, jz, jA, aS, gg, gh, gi, gj, gk, gl, ch, gm, gn int32
	var gp, gq, jB, bn, bo, bp, bq, gr, gs, jC, jD, jE, jF, jG, br, bs int32
	var bt, gt, C, ad, ae, af, ag, gu, gv, bu, bv, bw, bx, by, ci, D int32
	var E, F, G, H, I, gw, gx, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, gy, gz, ah, ai, aj, ak, a3, a4, a5, a6, gA, gB, a7, a8, a9 int32
	var al, am, an, gC, gD, ba, bb, ao, ap, gE, gF, d, jH, gG, jI, gH int32
	_, _, _ = hb, he, jG
	cj = 0
	gI = m.G0
	b = gI - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	default:
		gH = cj
	}
aP:
	m.G0 = b + 80
	return gH
g:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gH = jI
	goto aP
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
a:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jH == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	gG = m.G1
	Fn6255(m, gG+77784, d, gG+2714)
	a = m.M
	goto b
i:
	gE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gE {
		d = ao
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gF
	if gF != 0 {
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = ao
	goto a
j:
	if bb == 0 {
		d = ba
		goto a
	}
	ao = ba
	ap = bb
	goto i
k:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		ba = al
		bb = an
		goto j
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		ba = al
		bb = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ba = al
	bb = an
	goto j
l:
	if a8 == 0 {
		ba = a7
		bb = a9
		goto j
	}
	al = a7
	am = a8
	an = a9
	goto k
u:
	gA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gA {
		a7 = a4
		a8 = a5
		a9 = a6
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gB
	if gB != 0 {
		a7 = a4
		a8 = a5
		a9 = a6
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a7 = a4
	a8 = a5
	a9 = a6
	goto l
h:
	if ah == 0 {
		a7 = ai
		a8 = aj
		a9 = ak
		goto l
	}
	a3 = ah
	a4 = ai
	a5 = aj
	a6 = ak
	goto u
v:
	gy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gy {
		ah = aY
		ai = aZ
		aj = a1
		ak = a2
		goto h
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gz
	if gz != 0 {
		ah = aY
		ai = aZ
		aj = a1
		ak = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ah = aY
	ai = aZ
	aj = a1
	ak = a2
	goto h
m:
	if aV == 0 {
		ah = aT
		ai = aU
		aj = aW
		ak = aX
		goto h
	}
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	goto v
e:
	gw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gw {
		aT = D
		aU = F
		aV = G
		aW = H
		aX = I
		goto m
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gx
	if gx != 0 {
		aT = D
		aU = F
		aV = G
		aW = H
		aX = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aT = D
	aU = F
	aV = G
	aW = H
	aX = I
	goto m
w:
	ci = 0
	if bv == ci {
		aT = bu
		aU = bw
		aV = bx
		aW = ci
		aX = by
		goto m
	}
	D = bu
	E = bv
	F = bw
	G = bx
	H = ci
	I = by
	goto e
f:
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bu = 0
	bv = ag
	bw = ad
	bx = ae
	by = af
	goto w
n:
	gt = 0
	C = br
	ad = bs
	ae = gt
	af = gt
	ag = bt
	goto f
o:
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	jC = Fn6738(m)
	a = m.M
	if jC != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	jD = m.G1
	jE = m.G34
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, jD+56102, b+32)
	a = m.M
aQ:
	bu = bn
	bv = U
	bw = 2099
	bx = bp
	by = 0
	goto w
aR:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
p:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		goto b
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = gq + 1
	goto b
x:
	jd = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[43])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	je = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fD == 0 {
		goto aS
	}
	jf = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, ca, fC)
	a = m.M
	r = jf
aT:
	fE = 2104
	fF = 0
	if r != 0 {
		goto aU
	}
	fG = 0
	aY = fG
	aZ = fE
	a0 = k
	a1 = fG
	a2 = fF
	goto v
aV:
	C = w
	ad = 2113
	ae = bk
	af = X
	ag = j
	goto f
aW:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto g
q:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < fB {
		goto b
	}
	jc = m.G5
	*(*int32)(unsafe.Add(a, uint32(jc))) = fB + 1
	goto b
D:
	eZ = 2129
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[42])))
	l = Fn6228(m, iR)
	a = m.M
	if l == 0 {
		d = eZ
		goto a
	}
	iS = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[47])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if e1 == 0 {
		goto aX
	}
	iU = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, b1, e0)
	a = m.M
	y = iU
aY:
	if y != 0 {
		goto aZ
	}
	ao = 2130
	ap = l
	goto i
a0:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
r:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < eY {
		goto b
	}
	iP = m.G5
	*(*int32)(unsafe.Add(a, uint32(iP))) = eY + 1
	goto b
a1:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hT = m.G5
	if hS == hT {
		goto D
	}
	dS = 2113
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[48])))
	h = Fn6228(m, hV)
	a = m.M
	if h == 0 {
		d = dS
		goto a
	}
	hW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[49])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dU == 0 {
		goto a2
	}
	hY = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, bQ, dT)
	a = m.M
	N = hY
a3:
	if N != 0 {
		goto a4
	}
	ao = 2115
	ap = h
	goto i
a5:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
s:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < dR {
		goto b
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(hR))) = dR + 1
	goto b
y:
	gT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = m.G32
	if gT == gU {
		goto a6
	}
	ar = n
	ct = b + 52
	cu = -2147483647
	S = 0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	gV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV
	cv = 0
	f = Fn6235(m, ar, ct, cu, cv)
	a = m.M
	if S == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if f != 0 {
		goto a8
	}
	d = 2099
	goto a
aO:
	if l2 != 0 {
		goto q
	}
	d = 2132
	goto a
aN:
	if l2 != 0 {
		goto r
	}
	d = 2125
	goto a
aM:
	if l2 != 0 {
		goto s
	}
	d = 2110
	goto a
aL:
	if l2 != 0 {
		goto p
	}
	d = 2106
	goto a
aK:
	gK = m.G5
	if l2 == gK {
		goto a9
	}
	ck = 2096
	if l2 == 0 {
		d = ck
		goto a
	}
	gL = m.G1
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+68829)
	a = m.M
	d = ck
	goto a
a9:
	cl = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[38])))
	bz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[39])))
	gP = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bz, gP)
	a = m.M
	if aq == 0 {
		goto ba
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cm {
		n = aq
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm + 1
	n = aq
	goto y
ba:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto F
	}
	gQ = m.G20
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cn, gR)
	a = m.M
	if gS != 0 {
		goto bb
	}
	d = 2099
	goto a
F:
	co = Fn6258(m, bz)
	a = m.M
	if co != 0 {
		n = co
		goto y
	}
	d = 2099
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cp + 1
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cq + 1
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	ar = bA
	ct = b + 48
	cu = 2
	S = bB
	goto a7
a8:
	gW = m.G26
	if f == gW {
		goto H
	}
	gX = m.G14
	if f == gX {
		goto H
	}
	gY = m.G5
	if f != gY {
		goto be
	}
H:
	gZ = m.G26
	cD = base.B2i32(f == gZ)
bf:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD != 0 {
		goto bg
	}
	if 1073741823 < J {
		goto I
	}
	cE = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cF + 1
bh:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	t = m.Env.PyObject_VectorcallMethod(m, g2, b+48, int32(-2147483646), int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto J
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if t != 0 {
		goto bi
	}
	d = 2101
	goto a
be:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cA <= cB {
		cD = cB
		goto bf
	}
	cC = 0
	bu = cA
	bv = f
	bw = 2099
	bx = cC
	by = cC
	goto w
c:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g3 = m.G13
	if cI == g3 {
		goto bj
	}
	g4 = m.G11
	if cI != g4 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ != 4 {
		at = cJ
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		bD = cK
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = g5
bl:
	bd = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cM {
		bE = bD
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = g6
bm:
	be = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cN {
		cO = bE
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cN + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = g7
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cP <= 1073741823 {
		cY = bd
		cZ = cP
		c0 = be
		bI = bF
		c1 = bc
		goto L
	}
	au = bd
	av = be
	aw = bF
	ax = bc
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		aA = au
		aB = av
		aC = aw
		aD = ax
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 == 0 {
		c9 = au
		da = e
		db = av
		dc = aw
		dd = ax
		goto N
	}
	aA = au
	aB = av
	aC = aw
	aD = ax
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	de = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[38])))
	bK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	hn = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bK, hn)
	a = m.M
	if aE == 0 {
		goto bo
	}
	df = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < df {
		o = aE
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = df + 1
	o = aE
O:
	hr = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[41])))
	hs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dj == 0 {
		goto bp
	}
	ht = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, o, di)
	a = m.M
	L = ht
bq:
	if L != 0 {
		goto br
	}
	br = o
	bs = 2102
	bt = 0
	goto n
P:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	e = bC
	goto c
bi:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		e = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	if as == 1073741823 {
		e = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		e = t
		goto c
	}
	bC = t
	goto P
bg:
	if 1073741823 < J {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J == 0 {
		bC = f
		goto P
	}
	e = f
	goto c
N:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aA = c9
	aB = db
	aC = dc
	aD = dd
	goto t
bs:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto Q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(hg)+112))
	U = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if U != 0 {
		goto bt
	}
	bJ = 0
	bn = bJ
	bo = hf + 29282
	bp = bJ
	bq = bJ
	goto o
R:
	br = e
	bs = 2099
	bt = 0
	goto n
bk:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bs
	}
	goto R
L:
	*(*int32)(unsafe.Add(a, uint32(bI))) = cZ + 1
	au = cY
	av = c0
	aw = bI
	ax = c1
	goto M
bu:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cU + 1
bv:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cV + 1
bw:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW + 1
bx:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= cX {
		au = bg
		av = bh
		aw = bH
		ax = bf
		goto M
	}
	cY = bg
	cZ = cX
	c0 = bh
	bI = bH
	c1 = bf
	goto L
K:
	if at < 5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	g8 = m.G1
	g9 = m.G34
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, g8+107363, b)
	a = m.M
	goto R
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cQ == 4 {
		goto bu
	}
	at = cQ
	goto K
by:
	bG = 0
	cR = 2099
	if at < bG {
		br = e
		bs = cR
		bt = bG
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	cS = m.G1
	if at == 1 {
		goto bz
	}
	cT = 29282
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS + cT
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, cS+56102, b+16)
	a = m.M
	br = e
	bs = cR
	bt = bG
	goto n
bz:
	cT = 107899
	goto bA
bt:
	hh = m.G1
	c6 = 0
	K = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		bn = 0
		bo = hh + 107899
		bp = c6
		bq = 1
		goto o
	}
	hi = m.G1
	V = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if V == 0 {
		bn = K
		bo = hi + 29282
		bp = c6
		bq = 2
		goto o
	}
	hj = m.G1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if az == 0 {
		bn = K
		bo = hj + 29282
		bp = V
		bq = 3
		goto o
	}
	hk = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hl = Fn6741(m, hk, 4)
	a = m.M
	if !(0 <= hl) {
		D = K
		E = U
		F = 2099
		G = V
		H = az
		I = i
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		aA = K
		aB = V
		aC = az
		aD = U
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		aA = K
		aB = V
		aC = az
		aD = U
		goto t
	}
	c9 = K
	da = i
	db = V
	dc = az
	dd = U
	goto N
bo:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto S
	}
	ho = m.G20
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dg, hp)
	a = m.M
	if hq != 0 {
		goto bB
	}
	d = 2102
	goto a
S:
	dh = Fn6258(m, bK)
	a = m.M
	if dh != 0 {
		o = dh
		goto O
	}
	d = 2102
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
bp:
	hu = m.Env.PyObject_GetAttr(m, o, di)
	a = m.M
	L = hu
	goto bq
br:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto T
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dm = 0
	hv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = Fn6847(m, hv, L)
	a = m.M
	if !(dm <= dn) {
		al = 2102
		am = L
		an = dm
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if dn != 0 {
		goto bC
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hx = m.G5
	if hw != hx {
		goto bD
	}
bC:
	dq = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[42])))
	hz = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bL, hz)
	a = m.M
	if aF == 0 {
		goto bE
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		k = aF
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
	k = aF
	goto x
bD:
	du = 2108
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[51])))
	u = Fn6228(m, hE)
	a = m.M
	if u == 0 {
		d = du
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G32
	if hF == hG {
		goto bF
	}
	dz = b + 52
	aG = u
	dA = -2147483646
	bO = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	hH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	bi = Fn6235(m, aG, dz, dA, 0)
	a = m.M
	Fn6160(m, bO)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto V
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	if bi == 0 {
		d = du
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dD {
		goto W
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dE
	if dE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
W:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[52])))
	W = Fn6228(m, hK)
	a = m.M
	if W != 0 {
		goto bH
	}
	d = 2109
	goto a
bE:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto X
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, ds, hB)
	a = m.M
	if hC != 0 {
		goto bI
	}
	d = 2103
	goto a
X:
	dt = Fn6258(m, bL)
	a = m.M
	if dt != 0 {
		k = dt
		goto x
	}
	d = 2103
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dv + 1
bJ:
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto Y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	if dy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	dz = b + 48
	aG = bM
	dA = 3
	bO = bN
	goto bG
bH:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dF = m.Env.PyObject_IsInstance(m, hL, W)
	a = m.M
	if dF == -1 {
		al = 2109
		am = W
		an = 0
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if dF == 0 {
		goto a1
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dI + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	hM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hO
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[47])))
	dJ = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hQ, b+48, int32(-2147483644), dJ)
	a = m.M
	Fn6160(m, bj)
	a = m.M
	dK = 2110
	if aH == dJ {
		d = dK
		goto a
	}
	dL = Fn6701(m, l0, aH, b+76)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dM {
		goto aa
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dN
	if dN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aa:
	if dL == 1 {
		goto a5
	}
	if dL != 0 {
		d = dK
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
a2:
	hZ = m.Env.PyObject_GetAttr(m, bQ, dT)
	a = m.M
	N = hZ
	goto a3
a4:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[53])))
	h2 = m.G5
	g = Fn6733(m, N, h1, h2)
	a = m.M
	if g == 0 {
		dV = 0
		C = N
		ad = 2115
		ae = dV
		af = h
		ag = dV
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	h3 = m.G26
	if g == h3 {
		goto ac
	}
	h4 = m.G14
	if g == h4 {
		goto ac
	}
	h5 = m.G5
	if g != h5 {
		goto bM
	}
ac:
	h6 = m.G26
	d0 = base.B2i32(g == h6)
bN:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if d0 != 0 {
		goto bO
	}
	if 1073741823 < O {
		goto ad
	}
	d1 = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	h7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[53])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if d3 == 0 {
		goto bP
	}
	h9 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, bR, d2)
	a = m.M
	p = h9
bQ:
	if p != 0 {
		goto bR
	}
	ao = 2116
	ap = h
	goto i
bM:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto bN
	}
	ah = g
	ai = 2115
	aj = dY
	ak = h
	goto h
d:
	d4 = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[54])))
	v = Fn6228(m, ic)
	a = m.M
	if v != 0 {
		goto bS
	}
	d5 = 0
	D = d5
	E = j
	F = 2117
	G = d5
	H = d4
	I = h
	goto e
ae:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = bS
	goto d
bR:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
	if aI == 1073741823 {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		j = p
		goto d
	}
	bS = p
	goto ae
bO:
	if 1073741823 < O {
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	if O == 1073741823 {
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O == 0 {
		bS = g
		goto ae
	}
	j = g
	goto d
bP:
	ia = m.Env.PyObject_GetAttr(m, bR, d2)
	a = m.M
	p = ia
	goto bQ
bS:
	id = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[55])))
	ie = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if d7 == 0 {
		goto bT
	}
	ig = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, d6)
	a = m.M
	P = ig
bU:
	if P != 0 {
		goto bV
	}
	D = v
	E = j
	F = 2117
	G = 0
	H = d4
	I = h
	goto e
bT:
	ih = m.Env.PyObject_GetAttr(m, v, d6)
	a = m.M
	P = ih
	goto bU
bV:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto af
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ea = m.Env.PyObject_IsInstance(m, ii, P)
	a = m.M
	if ea == -1 {
		C = P
		ad = 2117
		ae = 0
		af = h
		ag = j
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto ag
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	ij = m.G14
	ik = m.G26
	if ea != 0 {
		goto bW
	}
	w = ij
bX:
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ed {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ed + 1
bY:
	il = *(*int32)(unsafe.Add(a, uint32(h)+4))
	im = m.G32
	if il == im {
		goto bZ
	}
	bk = 0
	ei = b + 48 | 4
	X = h
	ej = -2147483648
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	in = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = in
	io = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[56])))
	if Q == 0 {
		goto aV
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek + 1
b1:
	bl = m.Env.PyObject_Vectorcall(m, X, ei, ej, Q)
	a = m.M
	Fn6160(m, bk)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto ah
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto ai
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	if bl == 0 {
		d = dS
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	ev = 2119
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[57])))
	x = Fn6228(m, iq)
	a = m.M
	if x == 0 {
		d = ev
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(x)+4))
	is = m.G32
	if ir == is {
		goto b2
	}
	bX = 0
	aJ = x
	eA = -2147483647
	eB = b + 52
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	it = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = it
	R = Fn6235(m, aJ, eB, eA, 0)
	a = m.M
	Fn6160(m, bX)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if R == 0 {
		d = ev
		goto a
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[58])))
	Y = Fn6228(m, iv)
	a = m.M
	if Y != 0 {
		goto b4
	}
	al = 2119
	am = R
	an = 0
	goto k
bW:
	w = ik
	goto bX
bZ:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ee {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ee + 1
b5:
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ef {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ef + 1
b6:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	bk = bU
	ei = b + 48
	X = bT
	ej = 1
	goto b0
b2:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ew {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ew + 1
b7:
	ex = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ex {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ex + 1
b8:
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bX = bW
	aJ = bV
	eA = 2
	eB = b + 48
	goto b3
b4:
	eE = 0
	iw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ix = m.Env.PyObject_SetItem(m, R, Y, iw)
	a = m.M
	if !(eE <= ix) {
		a3 = Y
		a4 = 2119
		a5 = R
		a6 = eE
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	iy = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[59])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eK == 0 {
		goto b9
	}
	iA = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, bY, eJ)
	a = m.M
	bZ = iA
ca:
	if bZ != 0 {
		goto cb
	}
	d = 2122
	goto a
b9:
	iB = m.Env.PyObject_GetAttr(m, bY, eJ)
	a = m.M
	bZ = iB
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[60])))
	Z = Fn6228(m, iD)
	a = m.M
	if Z == 0 {
		d = 2123
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eL = m.Env.PyObject_IsInstance(m, iE, Z)
	a = m.M
	if eL == -1 {
		eM = 0
		a3 = Z
		a4 = 2123
		a5 = eM
		a6 = eM
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto ar
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if eL == 0 {
		goto D
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[61])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iJ = m.Env.PyObject_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		d = 2124
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eP {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eP + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	iK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[47])))
	eQ = 0
	aK = m.Env.PyObject_VectorcallMethod(m, iO, b+48, int32(-2147483644), eQ)
	a = m.M
	Fn6160(m, bm)
	a = m.M
	eR = 2125
	if aK == eQ {
		d = eR
		goto a
	}
	eS = Fn6701(m, l0, aK, b+76)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
as:
	if eS == 1 {
		goto a0
	}
	if eS != 0 {
		d = eR
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto r
aX:
	iV = m.Env.PyObject_GetAttr(m, b1, e0)
	a = m.M
	y = iV
	goto aY
aZ:
	iW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[45])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e3 == 0 {
		goto cd
	}
	iY = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, b2, e2)
	a = m.M
	q = iY
ce:
	e4 = 0
	if q != 0 {
		goto cf
	}
	C = y
	ad = 2130
	ae = e4
	af = l
	ag = 0
	goto f
cd:
	iZ = m.Env.PyObject_GetAttr(m, b2, e2)
	a = m.M
	q = iZ
	goto ce
cf:
	i0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[46])))
	i1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e6 == 0 {
		goto cg
	}
	i2 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, q, e5)
	a = m.M
	aa = i2
ch:
	if aa != 0 {
		goto ci
	}
	C = y
	ad = 2130
	ae = e4
	af = l
	ag = q
	goto f
cg:
	i3 = m.Env.PyObject_GetAttr(m, q, e5)
	a = m.M
	aa = i3
	goto ch
ci:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i5 = m.G32
	if i4 == i5 {
		goto cj
	}
	fd = b + 52
	b5 = 0
	aL = l
	fe = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aM = Fn6235(m, aL, fd, fe, 0)
	a = m.M
	Fn6160(m, b5)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto au
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto av
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	fj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	if aM == 0 {
		d = eZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	fl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fl {
		z = aM
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = i6
cl:
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cm
	}
	aN = z
	fq = b + 48 | 4
	fr = -2147483645
	b8 = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	aO = Fn6235(m, aN, fq, fr, 0)
	a = m.M
	Fn6160(m, b8)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto ax
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	fu = 2132
	if aO == 0 {
		d = fu
		goto a
	}
	fv = Fn6701(m, l0, aO, b+76)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fw {
		goto ay
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fx
	if fx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	if fv == 1 {
		goto aW
	}
	if fv != 0 {
		d = fu
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fy {
		goto q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fz
	if fz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto q
cj:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < e9 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = e9 + 1
co:
	fa = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto az
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	if fc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	fd = b + 48
	b5 = b4
	aL = b3
	fe = 3
	goto ck
cm:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fm + 1
cq:
	fn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fn {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fn + 1
cr:
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	aN = b6
	fq = b + 48
	fr = 4
	b8 = b7
	goto cn
aS:
	jg = m.Env.PyObject_GetAttr(m, ca, fC)
	a = m.M
	r = jg
	goto aT
aU:
	jh = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[44])))
	ji = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fI == 0 {
		goto cs
	}
	jj = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, r, fH)
	a = m.M
	A = jj
ct:
	if A != 0 {
		goto cu
	}
	aY = r
	aZ = fE
	a0 = k
	a1 = 0
	a2 = fF
	goto v
cs:
	jk = m.Env.PyObject_GetAttr(m, r, fH)
	a = m.M
	A = jk
	goto ct
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto aB
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	jl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[45])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jm = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fM == 0 {
		goto cv
	}
	jn = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, cb, fL)
	a = m.M
	s = jn
cw:
	fN = 0
	fO = 2104
	if s != 0 {
		goto cx
	}
	fP = 0
	D = fP
	E = A
	F = fO
	G = k
	H = fP
	I = fN
	goto e
cv:
	jo = m.Env.PyObject_GetAttr(m, cb, fL)
	a = m.M
	s = jo
	goto cw
cx:
	jp = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[46])))
	jq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fR == 0 {
		goto cy
	}
	jr = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, s, fQ)
	a = m.M
	ab = jr
cz:
	if ab != 0 {
		goto cA
	}
	D = s
	E = A
	F = fO
	G = k
	H = 0
	I = fN
	goto e
cy:
	js = m.Env.PyObject_GetAttr(m, s, fQ)
	a = m.M
	ab = js
	goto cz
cA:
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	jt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ju = m.G32
	if jt == ju {
		goto cB
	}
	fY = b + 52
	ac = 0
	aP = k
	fZ = -2147483646
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	f0 = 0
	aQ = Fn6235(m, aP, fY, fZ, f0)
	a = m.M
	if ac == f0 {
		goto A
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f1 {
		goto A
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f2
	if f2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	f3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f3 {
		goto aD
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f4
	if f4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aE:
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	if aQ != 0 {
		goto cD
	}
	d = 2103
	goto a
cB:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fU {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fU + 1
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fV + 1
cF:
	fW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fW {
		goto aG
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fX
	if fX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	fY = b + 48
	ac = cd
	aP = cc
	fZ = 3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		B = aQ
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9 + 1
	jv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = jv
cG:
	jw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jx = m.G32
	if jw == jx {
		goto cH
	}
	aR = B
	ge = b + 48 | 4
	gf = -2147483645
	cg = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jA
	aS = Fn6235(m, aR, ge, gf, 0)
	a = m.M
	Fn6160(m, cg)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto aH
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aH:
	gi = 2106
	if aS == 0 {
		d = gi
		goto a
	}
	gj = Fn6701(m, l0, aS, b+76)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gk {
		goto aI
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gl
	if gl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aI:
	if gj == 1 {
		goto aR
	}
	if gj != 0 {
		d = gi
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto p
cH:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ga {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ga + 1
cJ:
	gb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gb {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gb + 1
cK:
	gc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gc {
		goto aJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gd
	if gd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	aR = ce
	ge = b + 48
	gf = 4
	cg = cf
	goto cI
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
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hS
	jO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 76957
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 29282
	h7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto be
	}
	dp = aj + 7868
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
	ia = m.Env.PyErr_Format(m, h9, aj+107279, b)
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
	Fn8042(m, hQ+76943, 58, hQ+1882)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE + 76957
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE + 29282
	jL = m.G16
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bE+107279, b+32)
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
	ic = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[66])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[67])))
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
	Fn8042(m, ho+76943, g, ho+1882)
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
	hU = Fn8089(m, l3, l1+l2<<2, b+64, b+96, l2, bL, hT+76957)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[68])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[68])))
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
	dp = aj + 8549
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[69])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[66])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[70])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[71])))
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
	P = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[72])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[73])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[75])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[66])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[76])))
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
	N = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[77])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[66])))
	cj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[78])))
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
	Fn8042(m, fy+76943, 73, fy+1882)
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
	jn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[66])))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[79])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[80])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[66])))
	cv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[81])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[82])))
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
	R = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[83])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[84])))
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
func Fn9608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, dd, b, de, au, av, a1, aw, df, dg, v, aa, dh, di, dj, ab int32
	var a2, w, ac, dk, dl, dm, dn, do, dp, dq, dr, ad, ds, dt, du, a3 int32
	var a4, a5, dv, ax, dw, J, a6, a7, dx, dy, dz, a8, ay, K, a9, ba int32
	var bb, bc, bd, be, dA, az, dB, L, bf, bg, dC, dD, dE, bh, l, dF int32
	var dG, ae, aA, bi, bj, bk, bl, bm, N, bn, bo, dH, af, bp, bq, br int32
	var bs, bt, bu, bv, D, dI, aB, x, dJ, bw, aC, bx, aD, by, dK, ag int32
	var e, f, bz, dL, aE, dM, O, bA, bB, dN, dO, dP, aF, n, bC, dQ int32
	var dR, q, dS, dT, dU, bD, dV, dW, c, bE, bF, bG, bH, bI, bJ, dX int32
	var dY, E, P, bK, bL, aG, aH, bM, bN, r, o, ah, ai, dZ, d0, s int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aI, bX, bY, bZ, b0, aj, b1 int32
	var b2, b3, b4, b5, b6, Q, R, S, T, b7, b8, b9, g, t, F, ca int32
	var ak, cb, cc, cd, ce, cf, al, cg, ch, aJ, ci, d1, d, d2, y, d3 int32
	var i, d4, d5, d6, U, aK, aL, cj, ck, aM, aN, cl, aO, d7, aP, cm int32
	var d8, cn, aQ, co, aR, aS, cp, cq, aT, cr, d9, h, am, ea, eb, cs int32
	var an, ec, aU, ed, V, ct, cu, ee, ef, eg, cv, p, eh, ei, aV, aW int32
	var cw, cx, cy, cz, cA, W, G, cB, X, cC, cD, cE, cF, aX, cG, cH int32
	var aY, cI, cJ, aZ, cK, cL, cM, ao, cN, cO, cP, cQ, cR, cS, cT, Y int32
	var cU, ap, cV, cW, cX, cY, cZ, c0, c1, j, k, aq, c2, c3, z, A int32
	var ar, c4, c5, as, c6, c7, c8, H, I, B, C, c9, da, u, at, db int32
	var dc, Z int32
	var ej int64
	_, _ = dj, du
	a0 = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	de = m.G1
	ej = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	if l3 == a0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto d
	}
	if au == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 37575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 107899
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ad+107279, b)
	a = m.M
d:
	c1 = m.G1
	Fn9547(m, c1+37567, 132, c1+3069)
	a = m.M
	Z = 0
h:
	m.G0 = b + 80
	return Z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		Z = u
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < db {
		Z = u
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	if dc != 0 {
		Z = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = u
	goto h
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		u = B
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		u = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = B
	goto e
g:
	if I == 0 {
		u = H
		goto e
	}
	B = H
	C = I
	goto f
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	c8 = m.G1
	Fn9547(m, c8+37567, A, c8+3069)
	a = m.M
	H = 0
	I = z
	goto g
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		z = j
		A = k
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c2 {
		z = j
		A = k
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c3
	if c3 != 0 {
		z = j
		A = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = j
	A = k
	goto b
E:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[86])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[87])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ax, dw)
	a = m.M
	if J == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a6 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	K = J
af:
	a9 = 0
	ba = m.Env.PySequence_Contains(m, K, w)
	a = m.M
	if a9 <= ba {
		goto ag
	}
	j = a9
	k = 135
	goto c
ah:
	if v == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[88])))
	if dl == ac {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 != 0 {
		goto E
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[89])))
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn9600(m, dr, dp)
	a = m.M
	j = 0
	k = 134
	goto c
C:
	if l2 != 1 {
		goto ac
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	w = ab
	goto l
D:
	aw = 0
	df = m.G1
	dg = Fn9599(m, l3, l1+l2<<2, b+56, aw, b+52, l2, au, df+37575, aw)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < aw {
		goto ah
	}
	if l2 != 0 {
		w = v
		goto l
	}
	if v != 0 {
		w = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 37575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107899
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+107279, b+32)
	a = m.M
	goto d
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto D
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto F
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz != 0 {
		goto ak
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	z = a8
	A = 135
	goto b
F:
	ay = Fn9556(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if ay != 0 {
		K = ay
		goto af
	}
	z = 0
	A = 135
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ba != 1 {
		goto al
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	dB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dA, az, dB)
	a = m.M
	if L == bd {
		goto am
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		l = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
	l = L
H:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G32
	if dF == dG {
		goto an
	}
	bm = b + 60
	N = l
	bn = 0
	bo = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	dH = Fn9545(m, N, bm, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		u = bu
		goto e
	}
	z = br
	A = 137
	goto b
J:
	j = 0
	k = 137
	goto c
al:
	bv = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aB = dI
ap:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aq
	}
	dJ = m.G5
	if x != dJ {
		goto ar
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bw != 0 {
		aB = bw
		goto ap
	}
	aC = 0
	ag = aC
	e = aC
	f = aC
as:
	bz = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[86])))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[91])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	n = O
av:
	bC = 141
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[92])))
	q = m.Env.PyNumber_Add(m, dR, w)
	a = m.M
	if q != 0 {
		goto aw
	}
	Q = n
	R = 0
	S = 0
	T = bC
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		g = R
		t = S
		F = T
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		g = R
		t = S
		F = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = R
	t = S
	F = T
i:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == ca {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	if t == cd {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	ci = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ci == aJ {
		d = aJ
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	d = d1
ax:
	d2 = m.G4
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = m.G34
	if d == y {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d == i {
		goto q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < d5 {
		goto L
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if d6&64 == 0 {
		goto L
	}
	if y == 0 {
		goto ay
	}
	U = 1
	if d == y {
		h = U
		goto a
	}
	if d == i {
		h = U
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK != 0 {
		goto az
	}
	aL = d
aA:
	if aL == 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if cj != y {
		aL = cj
		goto aA
	}
	h = U
a:
	am = h
r:
	cs = am
aC:
	if cs == 0 {
		Y = F
		goto M
	}
q:
	an = m.G1
	Fn9547(m, an+37567, F, an+3069)
	a = m.M
	Fn9548(m, D, b+72, b+76, b+68)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	ed = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aU, ed)
	a = m.M
	if V == 0 {
		goto aD
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		p = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ct + 1
	p = V
N:
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	cA = -2147483647
	W = p
	G = 0
	cB = bv
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	X = Fn9545(m, W, cB, cA)
	a = m.M
	if G == 0 {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto s
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto O
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if X == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cK {
		goto R
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cL
	if cL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ag
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	if ao == cN {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		H = X
		I = g
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		H = X
		I = g
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		H = X
		I = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = X
	I = g
	goto g
am:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aG
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bg, dD)
	a = m.M
	if dE == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bh = Fn9556(m, az)
	a = m.M
	if bh == 0 {
		goto J
	}
	l = bh
	goto H
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bj + 1
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	bm = b + 56
	N = aA
	bn = ae
	bo = 2
	goto ao
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx + 1
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aK:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ag = x
	e = aD
	f = dK
	goto as
T:
	b9 = 0
	g = b9
	t = b9
	F = 141
	goto i
at:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aL
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bB, dO)
	a = m.M
	if dP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aF = Fn9556(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF == 0 {
		goto T
	}
	n = aF
	goto av
aw:
	dS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+87)))
	if dT&16 == 0 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto U
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, q)
	a = m.M
	c = dV
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c != 0 {
		goto aN
	}
	Q = n
	R = 0
	S = q
	T = bC
	goto K
U:
	dW = m.Env.PyObject_GetAttr(m, n, q)
	a = m.M
	c = dW
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = m.G32
	if dX != dY {
		r = c
		o = bI
		ah = -2147483648
		ai = bv
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aG = 1
	aH = b + 56
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = E
	o = P
	ah = aG
	ai = aH
w:
	dZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d0 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s == 0 {
		goto aR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bO + 1
aS:
	bP = m.Env.PyObject_Vectorcall(m, r, ai, ah, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if o == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bP != 0 {
		goto aT
	}
	g = c
	t = bU
	F = 155
	goto i
aR:
	Q = r
	R = c
	S = o
	T = 155
	goto K
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ag
	if aj == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f == 0 {
		B = c
		C = c
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b5 <= 1073741823) {
		B = c
		C = c
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		B = c
		C = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = c
	C = c
	goto f
M:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ag
	if ap == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		j = g
		k = Y
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		j = g
		k = Y
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		j = g
		k = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	k = Y
	goto c
L:
	ea = m.Env.PyErr_GivenExceptionMatches(m, d, y)
	a = m.M
	if ea != 0 {
		goto q
	}
	eb = m.Env.PyErr_GivenExceptionMatches(m, d, i)
	a = m.M
	cs = eb
	goto aC
ay:
	cn = 1
	if d == i {
		h = cn
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aQ == 0 {
		goto aV
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= co {
		goto aW
	}
	am = 0
	goto r
aB:
	d7 = m.G23
	if y == d7 {
		h = U
		goto a
	}
	aP = d
aX:
	if aP == 0 {
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cm != i {
		aP = cm
		goto aX
	}
	h = U
	goto a
az:
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if !(1 <= ck) {
		am = 0
		goto r
	}
	aM = aK + 16
	aN = ck + -1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = base.B2i32(cl == y) | base.B2i32(cl == i)
	if aO != 0 {
		h = aO
		goto a
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto aZ
	}
	h = aO
	goto a
aY:
	d8 = m.G23
	am = base.B2i32(i == d8)
	goto r
aV:
	aT = d
a0:
	if aT == 0 {
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cr != i {
		aT = cr
		goto a0
	}
	h = cn
	goto a
aW:
	aR = aQ + 16
	aS = co + -1
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	cq = base.B2i32(cp == i)
	if cp == i {
		h = cq
		goto a
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto a2
	}
	h = cq
	goto a
a1:
	d9 = m.G23
	h = base.B2i32(i == d9)
	goto a
t:
	Y = 159
	goto M
aD:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto a3
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, cu, ef)
	a = m.M
	if eg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cv = Fn9556(m, aU)
	a = m.M
	if cv == 0 {
		goto t
	}
	p = cv
	goto N
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	cA = 2
	W = aV
	G = aW
	cB = b + 56
	goto aF
}
func Fn9921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 29282
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+107279, b)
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
	Fn9793(m, hd+8520, 240, hd+3039)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29282
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+107279, b+32)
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
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[96])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[97])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[96])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[98])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[96])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[99])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[96])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[99])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[100])))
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
	iV = Fn9798(m, P, a9, a8)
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
	hl = Fn9895(m, l3, cK, b+80, b+64, l2, aN, hk+8542)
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
	hg = Fn9895(m, l3, cK, b+80, b+64, l2, aN, hf+8542)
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
	Fn9793(m, g0+8520, aJ, g0+3039)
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
	bL = Fn9805(m, bK)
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
	Fn9793(m, bm+8520, 251, bm+3039)
	a = m.M
	Fn9794(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[96])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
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
	aI = Fn9798(m, aH, gk, gj)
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
	bN = Fn9805(m, bM)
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
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[96])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[97])))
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
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[102])))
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
	Y = Fn9798(m, aq, dr, dq)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[96])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[97])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[103])))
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
	dh = Fn9805(m, bR)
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
	hY = Fn9806(m, L, E)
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
	dY = Fn9805(m, bX)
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
	ca = Fn9805(m, b9)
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
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[96])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[101])))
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
	cy = Fn9798(m, aD, fX, fY)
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
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[96])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[99])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[104])))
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
	cf = Fn9805(m, ce)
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
	ck = Fn9805(m, cj)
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
	cw = Fn9805(m, cv)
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
	ge = Fn9805(m, cB)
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
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, f7, b, f8, a6, a7, bI, a8, f9, ga, C, aw, gb, gc, gd, ax int32
	var bJ, c, a9, ge, bK, gf, bL, gg, ay, gh, gi, gj, bM, bN, gk, g int32
	var gl, gm, gn, gp, bO, bP, bQ, bR, bS, bT, gq, bU, gr, bV, gs, gt int32
	var f, ba, bW, bb, gu, gv, j, bX, bc, bY, bZ, b0, b1, gw, gx, gy int32
	var gz, aj, b2, b3, b4, b5, b6, gA, b7, gB, b8, gC, gD, gE, gF, b9 int32
	var ca, gG, cb, gH, cc, gI, gJ, D, cd, gK, bd, gL, ak, ce, cf, gM int32
	var gN, gO, cg, be, al, ch, bf, ci, cj, ck, cl, cm, gP, cn, gQ, co int32
	var gR, gS, h, gT, gU, gV, gW, am, cp, cq, cr, cs, ct, cu, cv, gX int32
	var bg, gY, an, cw, cx, gZ, g0, g1, cy, k, g2, cz, g3, cA, g4, g5 int32
	var W, bh, cB, g6, g7, az, bi, cC, cD, cE, cF, cG, ao, cH, cI, cJ int32
	var g8, aA, cK, cL, cM, cN, cO, cP, ap, aB, cQ, cR, g9, cS, ha, cT int32
	var hb, hc, E, cU, aq, hd, he, cV, cW, cX, cY, aC, hf, cZ, hg, c0 int32
	var hh, hi, l, c1, hj, c2, hk, c3, hl, hm, F, c4, hn, c5, ho, c6 int32
	var hp, hq, G, c7, hr, H, c8, hs, ht, bj, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, hu, dm, hv, dn, hw, hx, I, do, hy int32
	var dp, hz, dq, hA, hB, J, dr, hC, K, ds, hD, hE, bk, dt, du, dv int32
	var dw, dx, dy, dz, dA, d, aD, hF, bl, L, hG, dB, bm, dC, bn, dD int32
	var hH, bo, n, o, aE, hI, bp, N, hJ, dE, bq, dF, br, dG, hK, X int32
	var p, q, hL, dH, hM, dI, hN, hO, Y, dJ, dK, dL, hP, aF, dM, hQ int32
	var hR, aG, dN, dO, dP, dQ, hS, dR, hT, dS, hU, hV, r, hW, x, dT int32
	var hX, hY, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, hZ, h0, h1, ea, h2, eb, h3, ec, ed, ee, bs, ef, eg int32
	var h4, O, h5, h6, Z, bt, eh, ei, ej, ek, el, h7, h8, bu, em, h9 int32
	var bv, ia, as, en, eo, ib, ic, id, bw, aa, ie, ep, ig, eq, ih, ii int32
	var er, es, et, ij, eu, ik, ev, il, im, i, ew, in, io, ip, iq, ex int32
	var ey, ez, eA, eB, eC, eD, ir, is, at, eE, eF, eG, eH, it, eI, iu int32
	var eJ, iv, iw, eK, eL, eM, aH, eN, eO, eP, eQ, eR, eS, eT, eU, s int32
	var aI, eV, eW, eX, eY, ix, P, y, iy, eZ, iz, iA, iB, iC, iD, bx int32
	var e0, by, e1, iE, e2, bz, e3, iF, iG, bA, e4, e5, e6, iH, iI, aJ int32
	var e7, e8, e9, fa, iJ, iK, iL, iM, bB, t, fb, aK, fc, fd, fe, ff int32
	var fg, fh, e, aL, fi, fj, ab, aM, fk, fl, aN, fm, fn, fo, fp, fq int32
	var iN, iO, aO, fr, fs, ft, fu, fv, ac, aP, aQ, iP, iQ, aR, fw, fx int32
	var fy, fz, fA, fB, bC, fC, fD, aS, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var bD, bE, fM, aT, z, A, fN, Q, R, S, T, ad, ae, af, ag, ah int32
	var aU, fO, fP, aV, aW, aX, aY, aZ, fQ, fR, fS, bF, u, v, w, U int32
	var ai, a0, fT, fU, fV, fW, a1, fX, fY, fZ, f0, f1, bG, a2, a3, a4 int32
	var f2, f3, V, B, a5, f4, f5, f6, au, av int32
	var iR int64
	_, _, _ = gd, gj, iQ
	bH = 0
	f7 = m.G0
	b = f7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	f8 = m.G1
	iR = *(*int64)(unsafe.Add(a, uint32(f8)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iR
	if l3 == bH {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto c
	}
	if a6 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 65834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 107899
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, ay+107279, b)
	a = m.M
c:
	f6 = m.G1
	Fn10121(m, f6+65807, 1446, f6+1036)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 96
	return au
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aT
	}
	fS = 1460
aU:
	bF = 0
	u = bF
	v = b
	w = bF
	U = bF
	ai = fS
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if a0 == 0 {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fT {
		goto o
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fU
	if fU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto p
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if a1 == 0 {
		goto q
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto q
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fY
	if fY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fZ {
		goto r
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f0
	if f0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	f1 = m.G1
	Fn10121(m, f1+65807, ai, f1+1036)
	a = m.M
	bG = 0
	if U == bG {
		V = bG
		B = v
		goto s
	}
	a2 = bG
	a3 = v
	a4 = U
aV:
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		V = a2
		B = a3
		goto s
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		V = a2
		B = a3
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	V = a2
	B = a3
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if a5 == 0 {
		au = V
		av = B
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f4 {
		au = V
		av = B
		goto i
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f5
	if f5 != 0 {
		au = V
		av = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	au = V
	av = B
	goto i
aW:
	gk = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	g = gk
	goto T
aX:
	if C == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
t:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ge = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[106])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if bL == a9 {
		goto aW
	}
	gg = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	g = gg
	goto T
R:
	if l2 != 1 {
		goto aS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	c = ax
	goto t
S:
	a8 = 0
	f9 = m.G1
	ga = Fn10222(m, l3, l1+l2<<2, b+64, a8, b+60, l2, a6, f9+65834, a8)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ga < a8 {
		goto aX
	}
	if l2 != 0 {
		c = C
		goto t
	}
	if C != 0 {
		c = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 65834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 107899
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aw+107279, b+32)
	a = m.M
	goto c
aR:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	goto S
aT:
	gl = m.G26
	if g == gl {
		goto U
	}
	gm = m.G14
	if g == gm {
		goto U
	}
	gn = m.G5
	if g != gn {
		goto a0
	}
U:
	gp = m.G26
	bQ = base.B2i32(g == gp)
a1:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if bQ == bT {
		goto u
	}
	gq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[106])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if bV == 0 {
		goto a2
	}
	gs = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	f = gs
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ba = 1460
	if f == 0 {
		aT = ba
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
a4:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483647), bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto v
	}
	bc = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		bZ = bc
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY
a5:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	if j == b1 {
		z = bb
		A = ba
		goto b
	}
	gw = m.G26
	if j == gw {
		goto W
	}
	gx = m.G14
	if j == gx {
		goto W
	}
	gy = m.G5
	if j != gy {
		goto a6
	}
W:
	gz = m.G26
	b3 = base.B2i32(j == gz)
a7:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	if b3 == b6 {
		goto u
	}
	gA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[106])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(gB)+76))
	if b8 == 0 {
		goto a8
	}
	gC = m.G5
	gD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, gC)
	a = m.M
	b9 = gD
a9:
	ca = 0
	if ca <= b9 {
		goto u
	}
	z = ca
	A = 1461
b:
	fN = 0
	Q = z
	R = fN
	S = fN
	T = A
d:
	ad = Q
	ae = R
	af = S
	ag = 0
	ah = T
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto w
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if ae == 0 {
		u = ad
		v = b
		w = af
		U = ag
		ai = ah
		goto e
	}
	aV = ad
	aW = ae
	aX = af
	aY = ag
	aZ = ah
ba:
	fQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fQ {
		u = aV
		v = b
		w = aX
		U = aY
		ai = aZ
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fR
	if fR != 0 {
		u = aV
		v = b
		w = aX
		U = aY
		ai = aZ
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	u = aV
	v = b
	w = aX
	U = aY
	ai = aZ
	goto e
a0:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto a1
	}
	z = bO
	A = 1460
	goto b
j:
	z = 0
	A = aT
	goto b
u:
	gG = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[108])))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if cc == 0 {
		goto bb
	}
	gI = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	D = gI
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D != 0 {
		goto bd
	}
	fS = 1478
	goto aU
a2:
	gt = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	f = gt
	goto a3
a6:
	aj = 0
	b2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b2 < aj {
		ad = aj
		ae = aj
		af = aj
		ag = aj
		ah = ba
		goto k
	}
	b3 = b2
	goto a7
a8:
	gE = m.G5
	gF = m.Env.PyObject_SetAttr(m, c, b7, gE)
	a = m.M
	b9 = gF
	goto a9
bb:
	gJ = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	D = gJ
	goto bc
bd:
	cd = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[109])))
	bd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[110])))
	gL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bd, gL)
	a = m.M
	if ak == 0 {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = ak
bg:
	ch = 0
	bf = 1478
	ci = Fn10258(m, D, al)
	a = m.M
	if ci < ch {
		bD = ch
		bE = bf
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ci != 0 {
		goto bh
	}
	gP = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[106])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if co == 0 {
		goto bi
	}
	gR = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	h = gR
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h == 0 {
		aT = bf
		goto j
	}
	gT = m.G26
	if h == gT {
		goto aa
	}
	gU = m.G14
	if h == gU {
		goto aa
	}
	gV = m.G5
	if h != gV {
		goto bk
	}
aa:
	gW = m.G26
	cq = base.B2i32(h == gW)
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	if cq == ct {
		goto bm
	}
bh:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	cv = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[109])))
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[111])))
	gY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bg, gY)
	a = m.M
	if an == cu {
		goto bn
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		k = an
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	k = an
ac:
	g2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[108])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cA == 0 {
		goto bo
	}
	g4 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	W = g4
bp:
	bh = 1479
	if W != 0 {
		goto bq
	}
	cB = 0
	Q = cB
	R = k
	S = cB
	T = bh
	goto d
be:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ad
	}
	gM = m.G20
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cf, gN)
	a = m.M
	if gO != 0 {
		goto br
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	z = cg
	A = 1478
	goto b
ad:
	be = Fn10124(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be != 0 {
		al = be
		goto bg
	}
	z = 0
	A = 1478
	goto b
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
x:
	fM = 0
	Q = fM
	R = fM
	S = bD
	T = bE
	goto d
ae:
	z = 0
	A = 1479
	goto b
bm:
	g9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[112])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if cT == 0 {
		goto bs
	}
	hb = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	E = hb
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	cU = 1481
	if E == 0 {
		aT = cU
		goto j
	}
	aq = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[113])))
	cV = Fn10251(m, E, he)
	a = m.M
	if cV < aq {
		ad = aq
		ae = aq
		af = aq
		ag = aq
		ah = cU
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV == cY {
		goto bu
	}
	if 1073741823 < aC {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
bv:
	hf = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[114])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c0 == 0 {
		goto bw
	}
	hh = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	l = hh
bx:
	if l != 0 {
		goto by
	}
	c1 = 0
	Q = c1
	R = c
	S = c1
	T = 1482
	goto d
bi:
	gS = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	h = gS
	goto bj
bk:
	am = 0
	cp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cp < am {
		ad = am
		ae = am
		af = am
		ag = am
		ah = bf
		goto k
	}
	cq = cp
	goto bl
bn:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bz
	}
	gZ = m.G20
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cx, g0)
	a = m.M
	if g1 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cy = Fn10124(m, bg)
	a = m.M
	if cy == 0 {
		goto ae
	}
	k = cy
	goto ac
bo:
	g5 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	W = g5
	goto bp
bq:
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g7 = m.G32
	if g6 == g7 {
		goto bA
	}
	cG = 0
	ao = k
	cH = b + 68
	cI = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	cJ = 0
	g8 = Fn10105(m, ao, cH, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g8
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == cJ {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		aT = bh
		goto j
	}
	aB = 0
	Fn10158(m, ap, aB, aB, aB)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = aB
	A = bh
	goto b
bA:
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cC + 1
bC:
	cD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cD + 1
bD:
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cG = az
	ao = bi
	cH = b + 64
	cI = 2
	goto bB
bs:
	hc = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	E = hc
	goto bt
ak:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bl = hF
bE:
	L = *(*int32)(unsafe.Add(a, uint32(bl)))
	if L == 0 {
		goto bF
	}
	hG = m.G5
	if L != hG {
		goto bG
	}
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dB != 0 {
		bl = dB
		goto bE
	}
	bm = 0
	bo = bm
	n = bm
	o = bm
bH:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bp = hI
bI:
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	if N == 0 {
		goto bJ
	}
	hJ = m.G5
	if N != hJ {
		goto bK
	}
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dE != 0 {
		bp = dE
		goto bI
	}
	bq = 0
	X = bq
	p = bq
	q = bq
bL:
	hL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[115])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dI == 0 {
		goto bM
	}
	hN = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Y = hN
bN:
	if Y != 0 {
		goto bO
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	s = 1489
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	ix = m.G72
	if eY == eX {
		t = s
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ix)))
	if P == y {
		goto A
	}
	iy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iy)+84))
	if eZ&67108864 == 0 {
		goto bP
	}
	iz = Fn10132(m, P, y)
	a = m.M
	bA = iz
al:
	if bA == 0 {
		t = s
		goto f
	}
A:
	e4 = m.G1
	Fn10121(m, e4+65807, s, e4+1036)
	a = m.M
	Fn10223(m, aE, b+88, b+84, b+92)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e5 + 1
bQ:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aJ = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if aJ != 0 {
		goto bR
	}
	t = 1494
f:
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = X
	if aK == 0 {
		goto B
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		goto C
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if q == 0 {
		e = t
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fg {
		e = t
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fh
	if fh != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = t
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		ab = e
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fi {
		ab = e
		goto g
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fj
	if fj != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ab = e
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	fo = m.G1
	Fn10121(m, fo+65807, ab, fo+1036)
	a = m.M
	Fn10223(m, aD, b+84, b+92, b+88)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fp + 1
bS:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = m.Env.PyObject_VectorcallMethod(m, iO, b+64, int32(-2147483647), fq)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto an
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if aO != 0 {
		goto bT
	}
	fC = 1508
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bo
	if aS == 0 {
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fE {
		goto F
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fF
	if fF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	fI = 0
	if o == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	fL = 0
	ad = fI
	ae = fL
	af = fL
	ag = d
	ah = fC
	goto k
bu:
	if 1073741823 < aC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
bV:
	hu = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[114])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dn == 0 {
		goto bW
	}
	hw = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	I = hw
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if I != 0 {
		goto bY
	}
	do = 0
	Q = do
	R = do
	S = c
	T = 1485
	goto d
bw:
	hi = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	l = hi
	goto bx
by:
	hj = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[112])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if c3 == 0 {
		goto bZ
	}
	hl = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	F = hl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if F != 0 {
		goto b1
	}
	c4 = 0
	aV = l
	aW = c
	aX = c4
	aY = c4
	aZ = 1482
	goto ba
bZ:
	hm = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	F = hm
	goto b0
b1:
	hn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[117])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if c6 == 0 {
		goto b2
	}
	hp = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	G = hp
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	c7 = 0
	if G != 0 {
		goto b4
	}
	Q = l
	R = c
	S = c7
	T = 1483
	goto d
b2:
	hq = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	G = hq
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hr = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[118])))
	if H != 0 {
		goto b5
	}
	dk = l
	dl = c
b6:
	Q = dk
	R = dl
	S = c7
	T = 1482
	goto d
b5:
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c8 + 1
b7:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[119])))
	bj = m.Env.PyObject_VectorcallMethod(m, ht, b+64, int32(-2147483645), H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ap
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto aq
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		goto as
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	if di != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	if bj != 0 {
		d = bj
		goto ak
	}
	dj = 0
	dk = dj
	dl = dj
	goto b6
bW:
	hx = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	I = hx
	goto bX
bY:
	hy = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[117])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if dq == 0 {
		goto b8
	}
	hA = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	J = hA
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	if J != 0 {
		goto ca
	}
	dr = 0
	u = dr
	v = b
	w = c
	U = dr
	ai = 1485
	goto e
b8:
	hB = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	J = hB
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[118])))
	if K == 0 {
		bD = c
		bE = 1485
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ds + 1
cb:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[119])))
	bk = m.Env.PyObject_VectorcallMethod(m, hE, b+64, int32(-2147483646), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dz {
		goto aw
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dA
	if dA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if bk != 0 {
		d = bk
		goto ak
	}
	bD = 0
	bE = 1485
	goto x
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dD + 1
cd:
	hH = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	bo = L
	n = bn
	o = hH
	goto bH
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dF + 1
ce:
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dG {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dG + 1
cf:
	hK = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	X = N
	p = br
	q = hK
	goto bL
bM:
	hO = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Y = hO
	goto bN
bO:
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	hP = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != hP {
		goto cg
	}
	if 1073741823 < aF {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ch:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aG = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	if aG != 0 {
		goto ci
	}
	eT = 1490
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	s = eT
	goto l
az:
	em = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[109])))
	bv = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[121])))
	ia = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h9, bv, ia)
	a = m.M
	if as == 0 {
		goto ck
	}
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = en + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	aa = as
cm:
	ie = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[108])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ig)+76))
	if eq == 0 {
		goto cn
	}
	ih = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, aa)
	a = m.M
	er = ih
co:
	if 0 <= er {
		goto cp
	}
	e = 1497
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O != 0 {
		goto cq
	}
	ab = 1496
	goto g
cr:
	h4 = m.Env.PyObject_GetAttr(m, d, ea)
	a = m.M
	O = h4
	goto aA
m:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	bs = 1492
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		s = bs
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		s = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto l
cs:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto m
h:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	if p == d3 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if X == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d8 {
		goto K
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[122])))
	if h0 == 0 {
		goto az
	}
	h1 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[123])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eb == 0 {
		goto cr
	}
	h3 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, d, ea)
	a = m.M
	O = h3
	goto aA
aB:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto h
cg:
	if 1073741823 < aF {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ct:
	hS = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[115])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dS == 0 {
		goto cu
	}
	hU = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	r = hU
cv:
	if r == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	if x == 0 {
		goto cs
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dT {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dT + 1
cw:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[120])))
	ar = m.Env.PyObject_VectorcallMethod(m, hY, b+64, int32(-2147483647), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	dW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dW {
		goto aD
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dX
	if dX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ar != 0 {
		goto cx
	}
	eT = 1492
	goto cj
ci:
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ == 0 {
		d2 = aG
		goto aB
	}
	goto h
cu:
	hV = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	r = hV
	goto cv
cx:
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto h
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d1
	if d1 != 0 {
		goto h
	}
	d2 = ar
	goto aB
cq:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[125])))
	Z = Fn10102(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	bt = 1496
	if Z == 0 {
		e = bt
		goto a
	}
	eh = Fn10258(m, O, Z)
	a = m.M
	if eh < 0 {
		e = bt
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ei {
		goto aF
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	if ej != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if eh != 0 {
		goto az
	}
	h7 = m.G12
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	bu = 0
	Fn10158(m, h8, bu, bu, bu)
	a = m.M
	e = bt
	goto a
ck:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aH
	}
	ib = m.G20
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_GivenExceptionMatches(m, eo, ic)
	a = m.M
	if id != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e = 1497
	goto a
aH:
	bw = Fn10124(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bw != 0 {
		aa = bw
		goto cm
	}
	e = 1497
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cn:
	ii = m.Env.PyObject_SetAttr(m, c, ep, aa)
	a = m.M
	er = ii
	goto co
cp:
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto aI
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	ij = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[123])))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if ev == 0 {
		goto cz
	}
	il = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	i = il
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ew = 1499
	if i == 0 {
		e = ew
		goto a
	}
	in = m.G26
	if i == in {
		goto aJ
	}
	io = m.G14
	if i == io {
		goto aJ
	}
	ip = m.G5
	if i != ip {
		goto cB
	}
aJ:
	iq = m.G26
	ey = base.B2i32(i == iq)
cC:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	if ey == eB {
		goto cD
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cE:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	at = m.Env.PyObject_VectorcallMethod(m, is, b+64, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aL
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if at != 0 {
		goto cF
	}
	ab = 1501
	goto g
cz:
	im = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	i = im
	goto cA
cB:
	ex = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ex < 0 {
		e = ew
		goto a
	}
	ey = ex
	goto cC
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
cG:
	eM = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bo
	if aH == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	if n == 0 {
		goto M
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto M
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if o == 0 {
		goto N
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	a2 = d
	a3 = b
	a4 = d
	goto aV
cD:
	it = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[106])))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iu)+76))
	if eJ == 0 {
		goto cH
	}
	iv = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, eI, d)
	a = m.M
	eK = iv
cI:
	if 0 <= eK {
		goto aM
	}
	e = 1504
	goto a
cF:
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto aM
cH:
	iw = m.Env.PyObject_SetAttr(m, c, eI, d)
	a = m.M
	eK = iw
	goto cI
bP:
	iA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+84))
	if -1 < iB {
		goto n
	}
	if -1 < eZ {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if iC&1073741824 == 0 {
		goto n
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if iD&64 == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bx == 0 {
		goto cJ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if e0 < 1 {
		t = s
		goto f
	}
	by = bx + 16
	e1 = e0
cK:
	iE = *(*int32)(unsafe.Add(a, uint32(by)))
	if iE == y {
		goto A
	}
	e2 = e1 + -1
	if e2 == 0 {
		t = s
		goto f
	}
	by = by + 4
	e1 = e2
	goto cK
n:
	iG = m.Env.PyErr_GivenExceptionMatches(m, P, y)
	a = m.M
	bA = iG
	goto al
cJ:
	bz = P
cL:
	if bz == 0 {
		goto cM
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if e3 != y {
		bz = e3
		goto cL
	}
	goto A
cM:
	iF = m.G23
	bA = base.B2i32(y == iF)
	goto al
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	iJ = m.Env.PyThreadState_Get(m)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10134(m, iJ, iK, iL, iM)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	t = 1495
	goto f
bT:
	ft = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aP:
	fv = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ == 0 {
		goto aQ
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if iP == ac {
		goto aQ
	}
	iQ = m.Env.PyException_SetTraceback(m, aQ, ac)
	a = m.M
aQ:
	aR = *(*int32)(unsafe.Add(a, uint32(fv)+88))
	*(*int32)(unsafe.Add(a, uint32(fv)+88)) = aQ
	if aR == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	if aP == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	if ac == 0 {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	fC = 1509
	goto bU
}
func Fn10508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, jr, b, er, cD, dC, dD, es, dE, et, dF, eu, js, jt, a5, ju int32
	var cE, ev, cF, ew, cG, ex, cH, ey, cI, ez, cJ, eA, eB, cK, eC, dG int32
	var dH, bO, eD, jv, cL, eE, eF, eG, cM, eH, cN, dI, cO, cP, eI, bP int32
	var jw, eJ, eK, jx, jy, jz, eL, eM, cQ, eN, eO, cR, eP, eQ, eR, cS int32
	var bQ, cT, a6, a7, dJ, eS, jA, eT, u, eU, eV, cU, bR, jB, eW, jC int32
	var jD, dK, jE, jF, jG, a8, eX, bS, bT, jH, jI, cV, dL, dM, eY, jJ int32
	var a9, bU, bV, bW, c, bX, jK, eZ, jL, jM, dN, jN, jO, jP, dO, e0 int32
	var bY, jQ, jR, cW, dP, jS, e1, e2, cX, dQ, dR, dS, d, bZ, e3, e4 int32
	var e5, jT, jU, b0, b1, e6, e7, dT, dU, e8, e9, ad, cY, aF, cZ, fa int32
	var n, fb, fc, fd, fe, ff, x, fg, b2, Y, jV, jW, b3, b4, fh, fi int32
	var dV, dW, fj, fk, c0, ae, c1, aG, e, fl, fm, fn, fo, fp, fq, Z int32
	var fr, jX, jY, fs, ft, c2, fu, jZ, dX, c3, fv, j0, dY, c4, fw, j1 int32
	var dZ, c5, fx, j2, d0, c6, fy, j3, d1, c7, fz, j4, d2, c8, fA, j5 int32
	var d3, c9, fB, j6, fC, d4, fD, fE, b5, j7, j8, j9, ka, d5, fF, fG int32
	var fH, kb, kc, kd, da, fI, db, fJ, dc, fK, dd, fL, de, fM, df, fN int32
	var dg, fO, dh, fP, d6, fQ, fR, fS, fT, fU, fV, fW, fX, d7, fY, fZ int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, f0, f1, o, f2, f3, ke, kf int32
	var V, aH, af, kg, d8, v, kh, y, f4, f5, f6, ki, W, kj, aa, kk int32
	var ag, kl, aI, km, ba, kn, cf, ko, kp, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, f, g, h, i, k, j, l, p, q, gj, gk int32
	var gl, gm, kq, kr, ks, kt, ah, ku, gn, di, kv, kw, kx, gp, s, gq int32
	var gr, gs, ky, gt, gu, gv, dj, kz, kA, gw, gx, d9, kB, kC, kD, kE int32
	var aJ, kF, kG, t, gy, gz, gA, gB, gC, gD, kH, kI, kJ, kK, ai, bb int32
	var bc, dk, cg, kL, kM, w, gE, gF, gG, gH, gI, kN, gJ, gK, gL, dl int32
	var kO, kP, gM, kQ, kR, kS, kT, aK, kU, kV, z, gN, gO, gP, kW, gQ int32
	var ea, gR, gS, dm, kX, kY, gT, kZ, k0, k1, k2, aL, k3, k4, X, gU int32
	var gV, gW, k5, gX, gY, gZ, g0, dn, k6, k7, g1, k8, k9, la, lb, aM int32
	var lc, ld, ab, g2, g3, g4, le, g5, g6, g7, do, lf, lg, g8, lh, li int32
	var lj, lk, aN, ll, lm, aj, g9, ha, dp, ln, eb, hb, lo, hc, hd, he int32
	var hf, hg, hh, lp, lq, lr, ls, lt, lu, lv, aO, aP, aQ, aR, hi, dq int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, ec, ch int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var bd, be, ci, bf, cj, bg, bh, bi, bj, hN, hO, lw, lx, ly, lz, lA int32
	var ck, ed, ee, ef, cl, eg, eh, ei, ej, ek, el, hP, hQ, dr, cm, ds int32
	var cn, dt, du, dv, dw, dx, hR, hS, hT, hU, hV, hW, r, ak, em, en int32
	var co, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, eo, ep, lB, lC int32
	var lD, lE, al, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ac, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, bk, bl, am, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, an, ao, ap, aq, by, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, iS, iT, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, aS, dy, iU, iV, iW, eq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, iX, iY, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, aE, dz, jl int32
	var jm, dA, jn, jo, dB, jp, jq, cB int32
	var lF, lG int64
	_, _, _, _, _, _ = jw, jz, ka, kd, lA, lE
	cC = 0
	jr = m.G0
	b = jr - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	er = m.G1
	lF = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lG
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cC {
		goto ae
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC <= -1 {
		goto b
	}
	if dC == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 64108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP + 29282
	jw = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto a8
	}
	eJ = bP + 7868
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	if l2 < 0 {
		goto ba
	}
	eK = 3
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, bP+107279, b)
	a = m.M
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ == 0 {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eN {
		goto o
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eO
	if eO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
o:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cR == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
p:
	eR = m.G1
	Fn10402(m, eR+64095, 238, eR+2132)
	a = m.M
	cB = 0
e:
	m.G0 = b + 176
	return cB
q:
	eS = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	u = Fn10386(m, eT, b+112, 2)
	a = m.M
	if u != 0 {
		goto bc
	}
	eU = m.G1
	Fn10402(m, eU+64095, 239, eU+2132)
	a = m.M
	aE = 0
f:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dz == 0 {
		goto r
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jl {
		goto r
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jm
	if jm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
r:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dA == 0 {
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jn {
		goto s
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jo
	if jo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
s:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dB == 0 {
		cB = aE
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jp {
		cB = aE
		goto e
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = jq
	if jq != 0 {
		cB = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	cB = aE
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	a6 = cS
	a7 = bQ
	dJ = cT
	goto q
bd:
	if a5 == 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eL {
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eM
	if eM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
ae:
	switch l2 {
	case 0:
		goto be
	case 1:
		dG = 0
		dH = cC
		goto ai
	case 2:
		eB = cC
		goto aj
	case 3:
		goto bf
	default:
		goto a7
	}
af:
	js = m.G1
	jt = Fn10494(m, l3, l1+l2<<2, b+112, b+96, l2, dC, js+64108)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jt < 0 {
		goto bd
	}
	if a5 != 0 {
		cF = a5
		goto bg
	}
	ju = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[128])))
	ev = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ev {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ev + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = cE
bg:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ew != 0 {
		cH = ew
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ex {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ex + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = cG
bi:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ey != 0 {
		a6 = cH
		a7 = ey
		dJ = cF
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ez {
		cS = cH
		bQ = cI
		cT = cF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ez + 1
	cS = cH
	bQ = cI
	cT = cF
	goto g
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < eu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = eu + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	goto af
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < et {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = et + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	goto ag
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	es = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < es {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = es + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	goto ah
ak:
	if dI != 0 {
		a6 = cN
		a7 = dI
		dJ = cO
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eI {
		cS = cN
		bQ = cP
		cT = cO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eI + 1
	cS = cN
	bQ = cP
	cT = cO
	goto g
al:
	cM = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eH + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = cM
	dI = eF
	cO = eG
	goto ak
be:
	jv = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[128])))
	eE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eE + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	eF = 0
	eG = cL
	goto al
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	if dG == 0 {
		eF = dH
		eG = bO
		goto al
	}
	cN = dG
	dI = dH
	cO = bO
	goto ak
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	dG = cK
	dH = eB
	goto ai
bf:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eA + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	eB = cJ
	goto aj
a8:
	eJ = bP + 8549
	goto a9
ba:
	eK = 0
	goto bb
bc:
	eV = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[130])))
	bR = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[129])))
	jB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto bs
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, u, bR)
	a = m.M
	dK = jC
bt:
	if dK != 0 {
		c = dK
		goto am
	}
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_ExceptionMatches(m, jF)
	a = m.M
	if jG != 0 {
		goto bu
	}
	eo = bR
	ep = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	lB = m.G1
	lC = m.G3
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, lB+97427, b+32)
	a = m.M
	al = 0
	h8 = al
	h9 = u
	ia = al
	ib = al
	ic = al
	id = ep
	ie = al
	ig = al
	ih = al
	ii = al
	ij = 239
bv:
	ac = 0
	A = h8
	B = h9
	C = ia
	D = ib
	E = ic
	F = id
	G = ac
	H = ac
	I = ac
	J = ac
	K = ac
	L = ac
	N = ac
	O = ac
	P = ac
	Q = ie
	R = ig
	S = ih
	T = ii
	U = ij
a:
	ik = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ik {
		bk = A
		bl = C
		am = D
		bm = E
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		bu = N
		bv = O
		bw = P
		bx = 0
		an = Q
		ao = R
		ap = S
		aq = T
		by = U
		goto h
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = il
	im = 0
	if il != 0 {
		bk = A
		bl = C
		am = D
		bm = E
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		bu = N
		bv = O
		bw = P
		bx = im
		an = Q
		ao = R
		ap = S
		aq = T
		by = U
		goto h
	}
	in = A
	io = B
	ip = C
	iq = D
	ir = E
	is = F
	it = G
	iu = H
	iv = I
	iw = J
	ix = K
	iy = L
	iz = N
	iA = O
	iB = P
	iC = im
	iD = Q
	iE = R
	iF = S
	iG = T
	iH = U
bw:
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	bk = in
	bl = ip
	am = iq
	bm = ir
	bn = is
	bo = it
	bp = iu
	bq = iv
	br = iw
	bs = ix
	bt = iy
	bu = iz
	bv = iA
	bw = iB
	bx = iC
	an = iD
	ao = iE
	ap = iF
	aq = iG
	by = iH
h:
	if aq == 0 {
		goto t
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iI {
		goto t
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iJ
	if iJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if ap == 0 {
		goto u
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iK {
		goto u
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iL
	if iL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iM {
		goto v
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iN
	if iN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iO {
		goto w
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iP
	if iP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if an == 0 {
		goto x
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iQ {
		goto x
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iR
	if iR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if bk == 0 {
		cp = bl
		cq = bm
		cr = bn
		cs = bo
		ct = bp
		cu = bq
		cv = br
		cw = bs
		cx = bt
		cy = bu
		cz = bv
		cA = bw
		aS = bx
		dy = by
		goto y
	}
	bz = bk
	bA = bl
	bB = bm
	bC = bn
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bu
	bK = bv
	bL = bw
	bM = bx
	bN = by
z:
	iS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iS {
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		cw = bH
		cx = bI
		cy = bJ
		cz = bK
		cA = bL
		aS = bM
		dy = bN
		goto y
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iT
	if iT != 0 {
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		cw = bH
		cx = bI
		cy = bJ
		cz = bK
		cA = bL
		aS = bM
		dy = bN
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	cp = bA
	cq = bB
	cr = bC
	cs = bD
	ct = bE
	cu = bF
	cv = bG
	cw = bH
	cx = bI
	cy = bJ
	cz = bK
	cA = bL
	aS = bM
	dy = bN
y:
	if aS == 0 {
		goto A
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iU {
		goto A
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iV
	if iV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	iW = m.G1
	Fn10402(m, iW+64095, dy, iW+2132)
	a = m.M
	eq = 0
	if cr == eq {
		aT = cp
		aU = eq
		aV = cq
		aW = cs
		aX = ct
		aY = cu
		aZ = cv
		a0 = cw
		a1 = cx
		a2 = cy
		a3 = cz
		a4 = cA
		goto B
	}
	ar = cp
	as = eq
	at = cq
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
c:
	iX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iX {
		aT = ar
		aU = as
		aV = at
		aW = av
		aX = aw
		aY = ax
		aZ = ay
		a0 = az
		a1 = aA
		a2 = aB
		a3 = aC
		a4 = aD
		goto B
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iY
	if iY != 0 {
		aT = ar
		aU = as
		aV = at
		aW = av
		aX = aw
		aY = ax
		aZ = ay
		a0 = az
		a1 = aA
		a2 = aB
		a3 = aC
		a4 = aD
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aT = ar
	aU = as
	aV = at
	aW = av
	aX = aw
	aY = ax
	aZ = ay
	a0 = az
	a1 = aA
	a2 = aB
	a3 = aC
	a4 = aD
B:
	if aT == 0 {
		goto C
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iZ {
		goto C
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i0
	if i0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	if aV == 0 {
		goto D
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i1 {
		goto D
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i2
	if i2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	if aY == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if a0 == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	if aX == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	if aW == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	if aZ == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jd {
		goto J
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = je
	if je != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jf {
		goto K
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jg
	if jg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	if a4 == 0 {
		goto L
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jh {
		goto L
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ji
	if ji != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	if a3 == 0 {
		aE = aU
		goto f
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jj {
		aE = aU
		goto f
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jk
	if jk != 0 {
		aE = aU
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aE = aU
	goto f
bs:
	jD = m.Env.PyObject_GetAttr(m, u, bR)
	a = m.M
	dK = jD
	goto bt
am:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	if bX == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	jK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eZ == 0 {
		goto bx
	}
	jL = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, u, cU)
	a = m.M
	dN = jL
by:
	if dN != 0 {
		d = dN
		goto bz
	}
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_ExceptionMatches(m, jO)
	a = m.M
	if jP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	dO = 0
	e0 = m.Env.PyModule_GetName(m, u)
	a = m.M
	if e0 == dO {
		goto ap
	}
	bY = m.Env.PyUnicode_FromString(m, e0)
	a = m.M
	if bY == 0 {
		goto ap
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[131])))
	cW = m.Env.PyUnicode_Concat(m, bY, jR)
	a = m.M
	if cW == 0 {
		e1 = bY
		goto aq
	}
	dP = m.Env.PyUnicode_Concat(m, cW, cU)
	a = m.M
	if dP != 0 {
		goto bA
	}
	cX = dO
	dQ = 0
	dR = bY
	dS = cW
ar:
	Fn10376(m, dQ)
	a = m.M
	Fn10376(m, dS)
	a = m.M
	Fn10376(m, dR)
	a = m.M
	if cX == 0 {
		goto ao
	}
	d = cX
bz:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
	if bZ == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e5 + 1
bB:
	jT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jU = m.G32
	if jT == jU {
		goto bC
	}
	ad = 0
	cY = b + 116
	aF = d
	cZ = -2147483648
O:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	n = Fn10394(m, aF, cY, cZ)
	a = m.M
	if ad == fa {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto at
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
at:
	if n != 0 {
		goto bD
	}
	ff = m.G1
	Fn10402(m, ff+64095, 240, ff+2132)
	a = m.M
	x = 0
	ar = d
	as = x
	at = x
	au = c
	av = x
	aw = x
	ax = x
	ay = x
	az = x
	aA = x
	aB = x
	aC = x
	aD = x
	goto c
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = 0
	eX = m.Env.PyModule_GetName(m, u)
	a = m.M
	if eX == a8 {
		a9 = a8
		bU = a8
		bV = a8
		bW = a8
		goto i
	}
	bS = 0
	bT = m.Env.PyUnicode_FromString(m, eX)
	a = m.M
	if bT == bS {
		a9 = bS
		bU = bS
		bV = bS
		bW = bS
		goto i
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[131])))
	cV = m.Env.PyUnicode_Concat(m, bT, jI)
	a = m.M
	if cV != 0 {
		goto bE
	}
	dL = 0
	a9 = dL
	bU = bT
	bV = dL
	bW = dL
i:
	Fn10376(m, bW)
	a = m.M
	Fn10376(m, bV)
	a = m.M
	Fn10376(m, bU)
	a = m.M
	if a9 == 0 {
		eo = bR
		ep = a8
		goto an
	}
	c = a9
	goto am
bE:
	dM = m.Env.PyUnicode_Concat(m, cV, bR)
	a = m.M
	if dM == 0 {
		eY = 0
		a9 = eY
		bU = bT
		bV = cV
		bW = eY
		goto i
	}
	jJ = m.Env.PyImport_GetModule(m, dM)
	a = m.M
	a9 = jJ
	bU = bT
	bV = cV
	bW = dM
	goto i
bx:
	jM = m.Env.PyObject_GetAttr(m, u, cU)
	a = m.M
	dN = jM
	goto by
ao:
	eo = cU
	ep = c
	goto an
aq:
	e2 = 0
	cX = dO
	dQ = e2
	dR = e1
	dS = e2
	goto ar
ap:
	e1 = 0
	goto aq
bA:
	jS = m.Env.PyImport_GetModule(m, dP)
	a = m.M
	cX = jS
	dQ = dP
	dR = bY
	dS = cW
	goto ar
bC:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e6 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e6 + 1
bF:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e7 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = e7 + 1
bG:
	dT = 1
	dU = b + 112
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		ad = b1
		cY = dU
		aF = b0
		cZ = dT
		goto O
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		ad = b1
		cY = dU
		aF = b0
		cZ = dT
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = b1
	cY = dU
	aF = b0
	cZ = dT
	goto O
bD:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fg + 1
bH:
	b2 = Fn10393(m, n, dJ)
	a = m.M
	if b2 != 0 {
		goto bI
	}
	Y = 0
	ed = Y
	ee = Y
	ef = Y
	cl = c
	eg = Y
	eh = Y
	ei = Y
	ej = Y
	ek = Y
	el = Y
au:
	hP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hP {
		goto av
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hQ
	if hQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
av:
	dr = eg
	cm = ed
	ds = ee
	cn = ef
	dt = eh
	du = ei
	dv = ej
	dw = ek
	dx = el
bJ:
	if cn == 0 {
		goto Q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hR {
		goto Q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hS
	if hS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
Q:
	hT = 0
	if cm == hT {
		goto aw
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hU {
		goto aw
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hV
	hW = 241
	r = 0
	if hV != 0 {
		bk = dr
		bl = d
		am = ds
		bm = n
		bn = c
		bo = r
		bp = r
		bq = r
		br = r
		bs = r
		bt = r
		bu = r
		bv = r
		bw = r
		bx = dt
		an = du
		ao = dv
		ap = dw
		aq = dx
		by = hW
		goto h
	}
	in = dr
	io = cm
	ip = d
	iq = ds
	ir = n
	is = c
	it = r
	iu = r
	iv = r
	iw = r
	ix = r
	iy = r
	iz = r
	iA = r
	iB = r
	iC = dt
	iD = du
	iE = dv
	iF = dw
	iG = dx
	iH = hW
	goto bw
ax:
	h7 = m.G1
	Fn10402(m, h7+64095, hX, h7+2132)
	a = m.M
	ar = d
	as = 0
	at = n
	au = c
	av = hY
	aw = hZ
	ax = h0
	ay = h1
	az = h2
	aA = h3
	aB = h4
	aC = h5
	aD = h6
	goto c
R:
	co = 0
	h8 = co
	h9 = e
	ia = d
	ib = co
	ic = n
	id = c
	ie = co
	ig = co
	ih = co
	ii = em
	ij = en
	goto bv
bI:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G32
	if jV == jW {
		goto bK
	}
	c0 = b + 116
	ae = 0
	c1 = -2147483647
	aG = c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	e = Fn10394(m, aG, c0, c1)
	a = m.M
	if ae == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	fn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fn {
		goto ay
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fo
	if fo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ay:
	fp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fp {
		goto az
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fq
	if fq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	if e != 0 {
		goto bL
	}
	Z = 0
	hX = 241
	hY = Z
	hZ = Z
	h0 = Z
	h1 = Z
	h2 = Z
	h3 = Z
	h4 = Z
	h5 = Z
	h6 = Z
	goto ax
bK:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fh + 1
bM:
	fi = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fi {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fi + 1
bN:
	dV = 2
	dW = b + 112
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		c0 = dW
		ae = b4
		c1 = dV
		aG = b3
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	if fk != 0 {
		c0 = dW
		ae = b4
		c1 = dV
		aG = b3
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c0 = dW
	ae = b4
	c1 = dV
	aG = b3
	goto S
bL:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jX = m.G13
	if fr == jX {
		goto bO
	}
	jY = m.G11
	if fr != jY {
		goto bP
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fs != 9 {
		b5 = fs
		goto aA
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fu {
		dX = ft
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fu + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dX = jZ
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fv {
		dY = dX
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fv + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dY = j0
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fw {
		dZ = dY
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fw + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dZ = j1
bS:
	c5 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fx {
		d0 = dZ
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fx + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d0 = j2
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fy {
		d1 = d0
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fy + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d1 = j3
bU:
	c7 = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fz {
		d2 = d1
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fz + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = j4
bV:
	c8 = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fA {
		d3 = d2
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fA + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d3 = j5
bW:
	c9 = *(*int32)(unsafe.Add(a, uint32(d3)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fB {
		fC = d3
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fB + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fC = j6
bX:
	d4 = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(d4)))
	if fD <= 1073741823 {
		fR = c5
		fS = c4
		fT = c2
		fU = c6
		fV = c3
		fW = c7
		fX = c8
		d7 = d4
		fY = c9
		fZ = fD
		goto aB
	}
	b6 = c5
	b7 = c4
	b8 = c2
	b9 = c6
	ca = c3
	cb = c7
	cc = c8
	cd = d4
	ce = c9
aC:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f0 {
		f = b6
		g = b7
		h = b8
		i = b9
		k = ca
		j = cb
		l = cc
		p = cd
		q = ce
		goto j
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	if f1 == 0 {
		f9 = e
		ga = b6
		gb = b7
		gc = b8
		gd = b9
		ge = ca
		gf = cb
		gg = cc
		gh = cd
		gi = ce
		goto aD
	}
	f = b6
	g = b7
	h = b8
	i = b9
	k = ca
	j = cb
	l = cc
	p = cd
	q = ce
j:
	gj = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+52))
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+56))
	if gl == 0 {
		goto aE
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if gm == 0 {
		goto aE
	}
	kq = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, a6, l)
	a = m.M
	ah = kq
aF:
	if ah != 0 {
		goto bY
	}
	hX = 243
	hY = f
	hZ = g
	h0 = h
	h1 = i
	h2 = k
	h3 = j
	h4 = l
	h5 = p
	h6 = q
	goto ax
d:
	hN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hN {
		goto aG
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hO
	if hO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	lw = Fn10514(m)
	a = m.M
	if lw != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	lx = m.G1
	ly = m.G34
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, lx+56102, b+80)
	a = m.M
bZ:
	ck = 0
	if aH == ck {
		dr = ck
		cm = bd
		ds = be
		cn = bf
		dt = ck
		du = bg
		dv = bh
		dw = bi
		dx = bj
		goto bJ
	}
	ed = bd
	ee = be
	ef = bf
	cl = aH
	eg = ck
	eh = ck
	ei = bg
	ej = bh
	ek = bi
	el = bj
	goto au
aH:
	hM = 0
	bd = hG
	be = hM
	ci = hH
	bf = hI
	cj = hJ
	bg = d8
	bh = hM
	bi = hK
	bj = hL
	goto d
aI:
	hG = hB
	hH = hC
	hI = hD
	hJ = hE
	hK = 0
	hL = hF
	goto aH
aJ:
	hB = hx
	hC = hy
	hD = hz
	hE = hA
	hF = 0
	goto aI
aD:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	f = ga
	g = gb
	h = gc
	i = gd
	k = ge
	j = gf
	l = gg
	p = gh
	q = gi
	goto j
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f2 {
		goto aK
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	if f3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(kf)+112))
	aH = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH != 0 {
		goto b1
	}
	af = 0
	bd = af
	be = af
	ci = ke + 29282
	bf = af
	cj = af
	bg = af
	bh = af
	bi = af
	bj = af
	goto d
aL:
	em = 0
	en = 241
	goto R
bP:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto b0
	}
	goto aL
aB:
	*(*int32)(unsafe.Add(a, uint32(d7))) = fZ + 1
	b6 = fR
	b7 = fS
	b8 = fT
	b9 = fU
	ca = fV
	cb = fW
	cc = fX
	cd = d7
	ce = fY
	goto aC
b2:
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fI + 1
b3:
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fJ + 1
b4:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fK + 1
b5:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fL + 1
b6:
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fM + 1
b7:
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fN + 1
b8:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fO + 1
b9:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fP + 1
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= fQ {
		b6 = dd
		b7 = dc
		b8 = da
		b9 = de
		ca = db
		cb = df
		cc = dg
		cd = d6
		ce = dh
		goto aC
	}
	fR = dd
	fS = dc
	fT = da
	fU = de
	fV = db
	fW = df
	fX = dg
	d7 = d6
	fY = dh
	fZ = fQ
	goto aB
aA:
	if b5 < 10 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9
	j7 = m.G1
	j8 = m.G34
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+107363, b+48)
	a = m.M
	goto aL
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fE == 9 {
		goto b2
	}
	b5 = fE
	goto aA
cb:
	d5 = 0
	fF = 241
	if b5 < d5 {
		em = d5
		en = fF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	fG = m.G1
	if b5 == 1 {
		goto cc
	}
	fH = 29282
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG + fH
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, fG+56102, b+64)
	a = m.M
	em = d5
	en = fF
	goto R
cc:
	fH = 107899
	goto cd
b1:
	kg = m.G1
	d8 = 0
	v = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if v != 0 {
		goto ce
	}
	f4 = 0
	f5 = kg + 107899
	f6 = 1
cf:
	hx = f4
	hy = f5
	hz = 0
	hA = f6
	goto aJ
cg:
	ki = m.G1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if W != 0 {
		goto ch
	}
	hx = v
	hy = ki + 29282
	hz = y
	hA = 3
	goto aJ
ce:
	kh = m.G1
	y = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y != 0 {
		goto cg
	}
	f4 = v
	f5 = kh + 29282
	f6 = 2
	goto cf
ch:
	kj = m.G1
	aa = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa == 0 {
		hB = v
		hC = kj + 29282
		hD = y
		hE = 4
		hF = W
		goto aI
	}
	kk = m.G1
	ag = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ag == 0 {
		hG = v
		hH = kk + 29282
		hI = y
		hJ = 5
		hK = aa
		hL = W
		goto aH
	}
	kl = m.G1
	aI = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aI == 0 {
		bd = v
		be = 0
		ci = kl + 29282
		bf = y
		cj = 6
		bg = d8
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	km = m.G1
	ba = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ba == 0 {
		bd = v
		be = aI
		ci = km + 29282
		bf = y
		cj = 7
		bg = d8
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	kn = m.G1
	cf = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cf == 0 {
		bd = v
		be = aI
		ci = kn + 29282
		bf = y
		cj = 8
		bg = ba
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	ko = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kp = Fn10509(m, ko, 9)
	a = m.M
	if !(0 <= kp) {
		ed = v
		ee = aI
		ef = y
		cl = aH
		eg = cf
		eh = o
		ei = ba
		ej = ag
		ek = aa
		el = W
		goto au
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		f = W
		g = y
		h = aH
		i = aa
		k = v
		j = ag
		l = aI
		p = cf
		q = ba
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 != 0 {
		f = W
		g = y
		h = aH
		i = aa
		k = v
		j = ag
		l = aI
		p = cf
		q = ba
		goto j
	}
	f9 = o
	ga = W
	gb = y
	gc = aH
	gd = aa
	ge = v
	gf = ag
	gg = aI
	gh = cf
	gi = ba
	goto aD
aE:
	if gk == 0 {
		goto ci
	}
	kr = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	if kr != 0 {
		ks = Fn10510(m, a6, l)
		a = m.M
		ah = ks
		goto aF
	}
ci:
	kt = Fn10511(m, a6, l)
	a = m.M
	ah = kt
	goto aF
bY:
	ku = m.G1
	gn = 0
	di = m.Env.PyObject_Str(m, ah)
	a = m.M
	if di == gn {
		goto aM
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[132])))
	kw = *(*int32)(unsafe.Add(a, uint32(di)+4))
	kx = m.G33
	if kw == kx {
		s = di
		goto cj
	}
	gp = Fn10512(m, di, kv)
	a = m.M
	if gp == 0 {
		goto aM
	}
	s = gp
cj:
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto aN
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if ky&1 == 0 {
		goto ck
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		aJ = g
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gt + 1
	aJ = g
U:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[133])))
	t = m.Env.PyObject_Format(m, aJ, kG)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gy {
		goto aO
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gz
	if gz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	if t == 0 {
		goto aP
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+52))
	gC = *(*int32)(unsafe.Add(a, uint32(gA)+56))
	if gC == 0 {
		goto aQ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if gD == 0 {
		goto aQ
	}
	kH = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, a7, k)
	a = m.M
	ai = kH
aR:
	bb = 243
	bc = 0
	if ai != 0 {
		goto cl
	}
	dk = 0
	A = s
	B = t
	C = d
	D = dk
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = dk
	R = dk
	S = dk
	T = bc
	U = bb
	goto a
aM:
	ch = 0
	A = ch
	B = ah
	C = d
	D = ch
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ch
	R = ch
	S = ch
	T = gn
	U = 243
	goto a
aQ:
	if gB == 0 {
		goto aS
	}
	kI = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	if kI == 0 {
		goto aS
	}
	kJ = Fn10510(m, a7, k)
	a = m.M
	ai = kJ
	goto aR
aP:
	bz = s
	bA = d
	bB = n
	bC = c
	bD = f
	bE = g
	bF = h
	bG = i
	bH = k
	bI = j
	bJ = l
	bK = p
	bL = q
	bM = 0
	bN = 243
	goto z
ck:
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+48))
	if gu == 0 {
		goto V
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+64))
	if gv == 0 {
		goto V
	}
	dj = m.T0[gv].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dj == 0 {
		goto V
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	kA = m.G27
	if kz == kA {
		aJ = dj
		goto U
	}
	gw = Fn10505(m, dj)
	a = m.M
	if gw != 0 {
		aJ = gw
		goto U
	}
	goto aP
V:
	gx = 243
	d9 = 0
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != d9 {
		bz = s
		bA = d
		bB = n
		bC = c
		bD = f
		bE = g
		bF = h
		bG = i
		bH = k
		bI = j
		bJ = l
		bK = p
		bL = q
		bM = d9
		bN = gx
		goto z
	}
	kC = m.G1
	kD = m.G16
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.Env.PyErr_SetString(m, kE, kC+78107)
	a = m.M
	bz = s
	bA = d
	bB = n
	bC = c
	bD = f
	bE = g
	bF = h
	bG = i
	bH = k
	bI = j
	bJ = l
	bK = p
	bL = q
	bM = d9
	bN = gx
	goto z
aS:
	kK = Fn10511(m, a7, k)
	a = m.M
	ai = kK
	goto aR
cl:
	cg = m.Env.PyObject_Str(m, ai)
	a = m.M
	if cg == 0 {
		goto aT
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[134])))
	w = m.Env.PyObject_Format(m, cg, kM)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gE {
		goto aU
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gF
	if gF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aU:
	if w == 0 {
		goto aT
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto aV
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+87)))
	if kN&1 == 0 {
		goto cm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gJ {
		aK = h
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gJ + 1
	aK = h
W:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[135])))
	z = m.Env.PyObject_Format(m, aK, kV)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gN {
		goto aW
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gO
	if gO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	if z == 0 {
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+87)))
	if kW&1 == 0 {
		goto cn
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		aL = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gQ + 1
	aL = f
X:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[133])))
	X = m.Env.PyObject_Format(m, aL, k4)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gU {
		goto aX
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gV
	if gV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aX:
	if X == 0 {
		goto l
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+87)))
	if k5&1 == 0 {
		goto co
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		aM = i
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gX + 1
	aM = i
Y:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[133])))
	ab = m.Env.PyObject_Format(m, aM, ld)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aY:
	if ab == 0 {
		goto m
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+87)))
	if le&1 == 0 {
		goto cp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		aN = j
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g5 + 1
	aN = j
Z:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[133])))
	aj = m.Env.PyObject_Format(m, aN, lm)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aZ:
	if aj == 0 {
		goto n
	}
	dp = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ln
	eb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eb
	hb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hb
	lo = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	hc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	he = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	hf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	hg = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	lp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(X)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aO = 25
	aP = 31
	aQ = 2
	aR = 7
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dq = Fn10513(m, b+112, 14, lp+lq+lr+ls+lt+lu+lv+11, hd<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hd)>>(uint(aQ)%32))&aR|(hc<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hc)>>(uint(aQ)%32))&aR)|(he<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(he)>>(uint(aQ)%32))&aR)|(hf<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hf)>>(uint(aQ)%32))&aR)|(hg<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hg)>>(uint(aQ)%32))&aR)|(hh<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hh)>>(uint(aQ)%32))&aR)|(hi<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hi)>>(uint(aQ)%32))&aR))
	a = m.M
	if dq != 0 {
		goto cq
	}
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = ab
	T = aj
	U = 242
	goto a
aT:
	ec = 0
	A = s
	B = t
	C = d
	D = ec
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ai
	R = ec
	S = ec
	T = bc
	U = bb
	goto a
cq:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto a0
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	hl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hl {
		goto a1
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hm
	if hm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a1:
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto a3
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	hr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hr {
		goto a4
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hs
	if hs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	ht = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ht {
		goto a5
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hu
	if hu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hv <= 1073741823 {
		goto cr
	}
	ar = d
	as = dq
	at = n
	au = c
	av = f
	aw = g
	ax = h
	ay = i
	az = k
	aA = j
	aB = l
	aC = p
	aD = q
	goto c
n:
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = ab
	T = bc
	U = bb
	goto a
cp:
	g6 = *(*int32)(unsafe.Add(a, uint32(g4)+48))
	if g6 == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if g7 == 0 {
		goto aa
	}
	do = m.T0[g7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if do == 0 {
		goto aa
	}
	lf = *(*int32)(unsafe.Add(a, uint32(do)+4))
	lg = m.G27
	if lf == lg {
		aN = do
		goto Z
	}
	g8 = Fn10505(m, do)
	a = m.M
	if g8 != 0 {
		aN = g8
		goto Z
	}
	goto n
m:
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = 0
	T = bc
	U = bb
	goto a
co:
	gZ = *(*int32)(unsafe.Add(a, uint32(gW)+48))
	if gZ == 0 {
		goto ab
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+64))
	if g0 == 0 {
		goto ab
	}
	dn = m.T0[g0].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dn == 0 {
		goto ab
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	k7 = m.G27
	if k6 == k7 {
		aM = dn
		goto Y
	}
	g1 = Fn10505(m, dn)
	a = m.M
	if g1 != 0 {
		aM = g1
		goto Y
	}
	goto m
l:
	gY = 0
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = gY
	S = gY
	T = bc
	U = bb
	goto a
cn:
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+48))
	if gR == 0 {
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+64))
	if gS == 0 {
		goto ac
	}
	dm = m.T0[gS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dm == 0 {
		goto ac
	}
	kX = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	kY = m.G27
	if kX == kY {
		aL = dm
		goto X
	}
	gT = Fn10505(m, dm)
	a = m.M
	if gT != 0 {
		aL = gT
		goto X
	}
	goto l
k:
	ea = 0
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ea
	R = ea
	S = ea
	T = bc
	U = bb
	goto a
cm:
	gK = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	if gK == 0 {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if gL == 0 {
		goto ad
	}
	dl = m.T0[gL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dl == 0 {
		goto ad
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	kP = m.G27
	if kO == kP {
		aK = dl
		goto W
	}
	gM = Fn10505(m, dl)
	a = m.M
	if gM != 0 {
		aK = gM
		goto W
	}
	goto k
ad:
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ != 0 {
		goto k
	}
	kR = m.G1
	kS = m.G16
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetString(m, kT, kR+78107)
	a = m.M
	goto k
ac:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto l
	}
	k0 = m.G1
	k1 = m.G16
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	m.Env.PyErr_SetString(m, k2, k0+78107)
	a = m.M
	goto l
ab:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto m
	}
	k9 = m.G1
	la = m.G16
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.Env.PyErr_SetString(m, lb, k9+78107)
	a = m.M
	goto m
aa:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto n
	}
	li = m.G1
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+78107)
	a = m.M
	goto n
cr:
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		ar = d
		as = dq
		at = n
		au = c
		av = f
		aw = g
		ax = h
		ay = i
		az = k
		aA = j
		aB = l
		aC = p
		aD = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ar = d
	as = dq
	at = n
	au = c
	av = f
	aw = g
	ax = h
	ay = i
	az = k
	aA = j
	aB = l
	aC = p
	aD = q
	goto c
aw:
	ak = 0
	bk = dr
	bl = d
	am = ds
	bm = n
	bn = c
	bo = ak
	bp = ak
	bq = ak
	br = ak
	bs = ak
	bt = ak
	bu = ak
	bv = ak
	bw = hT
	bx = dt
	an = du
	ao = dv
	ap = dw
	aq = dx
	by = 241
	goto h
}
