//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p65"
	"unsafe"
)

func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, eZ, e0, e1, e2, bB, bC int64
	var e3, b, aV, e4, aW, aX, bD, aY, bE, aZ, bF, a0, bG, e5, e6, bH int32
	var e7, bI, e8, bJ, a1, bK, e9, af, bL, a2, bM, fa, bN, fb, bO, a3 int32
	var fc, ag, fd, fe, ff, ah, bP, bQ, E, ai, bR, bS, aj, bT, bU, bV int32
	var ak, bW, a4, a5, a6, a7, bX, fg, bY, fh, bZ, a8, fi, al, b0, a9 int32
	var fj, b1, fk, b2, y, g, s, f, b3, fl, b4, fm, ba, fn, Q, b5 int32
	var F, fo, b6, b7, b8, fp, fq, fr, am, b9, ca, an, cb, cc, ao, cd int32
	var ce, cf, cg, fs, ft, fu, fv, fw, ch, t, fx, ci, fy, cj, fz, fA int32
	var R, fB, ck, cl, cm, fC, cn, fD, co, fE, d, cp, fF, fG, cq, bb int32
	var cr, cs, ct, fH, fI, fJ, fK, fL, fM, fN, fO, S, cu, z, fP, fQ int32
	var c, bc, cv, cw, cx, bd, fR, fS, e, cy, cz, cA, cB, fT, ap, fU int32
	var fV, fW, cC, fX, cD, cE, fY, fZ, f0, f1, cF, cG, f2, cH, cI, f3 int32
	var cJ, f4, cK, f5, cL, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, be int32
	var gg, cM, gh, cN, cO, cP, gi, cQ, cR, gj, gk, cS, gl, cT, cU, gm int32
	var gn, cV, gp, cW, cX, gq, gr, cY, cZ, gs, c0, gt, c1, gu, c2, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, p, bf, T, gF, bg, bh, aq int32
	var c3, u, c4, c5, gG, A, c6, gH, gI, ar, c7, c8, c9, da, db, dc int32
	var gJ, gK, gL, gM, dd, de, df, dg, bi, gN, gO, w, dh, di, gP, bj int32
	var gQ, dj, gR, gS, gT, gU, B, dk, dl, bk, gV, C, dm, gW, gX, as int32
	var dn, do, dp, dq, dr, ds, dt, bl, gY, D, du, gZ, g0, at, dv, dw int32
	var dx, dy, dz, dA, bm, g1, g2, q, dB, dC, g3, g4, g5, g6, dD, dE int32
	var au, av, bn, dF, dG, dH, dI, dJ, dK, bo, g7, g8, n, dL, dM, dN int32
	var g9, ha, dO, dP, dQ, dR, aw, hb, dS, hc, ax, bp, ay, az, dT, l int32
	var aA, U, o, v, hd, he, dU, hf, bq, dV, br, dW, dX, bs, bt, dY int32
	var dZ, hg, hh, hi, d0, d1, aB, x, d2, d3, d4, hj, bu, hk, V, d5 int32
	var d6, hl, hm, hn, d7, r, d8, ho, hp, G, bv, d9, ea, eb, hq, hr int32
	var hs, ht, hu, hv, hw, hx, ec, ed, hy, H, I, hz, hA, bw, bx, ee int32
	var ef, eg, eh, W, J, ei, ej, aC, ek, el, em, en, eo, ep, eq, er int32
	var X, es, et, eu, K, aD, aE, aF, aG, ev, ew, aH, aI, aJ, aK, aL int32
	var ex, ey, ez, eA, eB, Y, L, Z, aa, ab, ac, eC, eD, aM, aN, aO int32
	var aP, aQ, eE, eF, eG, eH, h, i, j, k, eI, N, ad, O, P, eJ int32
	var eK, eL, eM, eN, eO, aR, eP, eQ, aS, eR, eS, aT, eT, eU, aU, eV int32
	var eW, ae int32
	var hB, hC, hD, eX, by, hE, eY, bz, hF, hG float64
	_, _, _, _, _ = ff, fo, fr, ge, gD
	bA = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	aV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e4
	eZ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto r
	}
	if aW == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 57921
	fo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	b6 = F + 7019
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto aM
	}
	b7 = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aO
	}
	b8 = F + 26280
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, F+98397, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	cf = m.G1
	Fn2678(m, cf+57905, 56, cf+1379)
	a = m.M
	ae = 0
g:
	m.G0 = b + 144
	return ae
v:
	if P == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eL {
		goto x
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eM
	if eM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto z
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto A
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		ae = N
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		ae = N
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		ae = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ae = N
	goto g
a:
	eI = m.G1
	Fn2678(m, eI+57905, j, eI+1379)
	a = m.M
	N = 0
	ad = h
	O = i
	P = k
	goto v
T:
	eH = 0
	h = eG
	i = eH
	j = 59
	k = eH
	goto a
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	h = aN
	i = aO
	j = aP
	k = aQ
	goto a
h:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if Y == 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		goto a
	}
	aM = Y
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto U
W:
	Y = 0
	L = ex
	Z = ey
	aa = eB
	ab = ez
	ac = eA
	goto h
B:
	if aH != 0 {
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		goto W
	}
	h = aI
	i = aL
	j = aJ
	k = aK
	goto a
i:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
	aL = 0
	goto B
j:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = m.G11
	fG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[3])))
	if cp != fF {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb&1 == 0 {
		goto aR
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		z = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
	z = g
Y:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[4])))
	c = m.Env.PyNumber_Multiply(m, fQ, z)
	a = m.M
	if c != 0 {
		goto aS
	}
	bc = 0
	Y = bc
	L = z
	Z = d
	aa = bc
	ab = 60
	ac = bc
	goto h
C:
	fx = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[5])))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cj == 0 {
		goto aT
	}
	fz = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	R = fz
aU:
	fB = m.G5
	if R != 0 {
		goto aV
	}
	ck = 0
	K = t
	aD = ck
	aE = fB
	aF = 59
	aG = ck
	goto i
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	fs = m.G8
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.G5
	fv = m.Env.PyErr_GivenExceptionMatches(m, cg, ft)
	a = m.M
	if fv == 0 {
		eG = fu
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	fw = m.G5
	ch = Fn2701(m, ba)
	a = m.M
	if ch == 0 {
		eG = fw
		goto T
	}
	t = ch
	goto C
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
aY:
	fl = m.G5
	if y != fl {
		d = y
		goto j
	}
	b4 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	ba = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[7])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fm, ba, fn)
	a = m.M
	if Q == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		t = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	t = Q
	goto C
N:
	E = 0
	switch l2 + -1 {
	case 0:
		a4 = E
		a5 = E
		a6 = E
		goto Z
	case 1:
		bU = E
		bV = E
		goto aa
	case 2:
		bS = E
		goto ab
	case 3:
		goto aZ
	default:
		goto aJ
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
O:
	e5 = m.G1
	e6 = Fn2767(m, l3, l1+l2<<2, b+112, b+96, l2, aW, e5+57921)
	a = m.M
	if e6 < 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		a1 = bH
		goto a0
	}
	e7 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < bI {
		goto a1
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bI + 1
a1:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	a1 = bJ
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		a2 = bK
		goto a2
	}
	e9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[8])))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a2 = af
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM != 0 {
		a3 = bM
		goto a4
	}
	fa = m.G34
	bN = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bN {
		goto a5
	}
	fb = m.G34
	*(*int32)(unsafe.Add(a, uint32(fb))) = bN + 1
a5:
	bO = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	a3 = bO
a4:
	if l2 != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fc != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 57921
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 99017
	fd = m.G26
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+98397, b+64)
	a = m.M
	goto r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	goto O
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto P
R:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	goto Q
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	goto R
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	if a4 != 0 {
		a8 = a4
		goto bb
	}
	fg = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bY {
		goto bc
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY + 1
bc:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	a8 = bZ
bb:
	if a5 != 0 {
		a9 = a5
		goto bd
	}
	fi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[8])))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	a9 = al
bd:
	if a6 != 0 {
		y = a8
		g = a9
		s = a6
		goto k
	}
	fj = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < b1 {
		goto bf
	}
	fk = m.G34
	*(*int32)(unsafe.Add(a, uint32(fk))) = b1 + 1
bf:
	b2 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	y = a8
	g = a9
	s = b2
	goto k
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	a4 = ak
	a5 = bU
	a6 = bV
	goto Z
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	bU = aj
	bV = bS
	goto aa
aZ:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bS = ai
	goto ab
aK:
	b6 = F + 7679
	goto aL
aM:
	b7 = 1
	goto aN
aO:
	b8 = F + 99017
	goto aP
aT:
	fA = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	R = fA
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	fC = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cn {
		d = R
		goto j
	}
	fD = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = co
	if co != 0 {
		d = R
		goto j
	}
	fE = m.G5
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	d = R
	goto j
l:
	if S != 0 {
		z = S
		goto Y
	}
	cu = 0
	h = d
	i = cu
	j = 60
	k = cu
	goto a
aQ:
	fM = m.G12
	if cp != fM {
		goto bj
	}
	hB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fN = m.Env.PyFloat_FromDouble(m, base.F64_mul(hB, float64(4)))
	a = m.M
	S = fN
	goto l
aR:
	if bb&-8 != 8 {
		goto bk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb&2 != 0 {
		goto bl
	}
	ct = cs
bm:
	fH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ct)<<2)
	a = m.M
	S = fH
	goto l
bk:
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	S = fL
	goto l
bl:
	ct = 0 - cs
	goto bm
bj:
	fO = m.Env.PyNumber_Multiply(m, g, cq)
	a = m.M
	S = fO
	goto l
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
bn:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	e = m.Env.PyObject_VectorcallMethod(m, fS, b+112, int32(-2147483647), bd)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cA = 61
	if e == 0 {
		h = d
		i = bd
		j = cA
		k = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = m.G12
	if cB != fT {
		goto bo
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G12
	if ap != fU {
		goto bp
	}
	hC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fV = m.Env.PyFloat_FromDouble(m, base.F64_add(hC, hD))
	a = m.M
	p = fV
b:
	if p == 0 {
		goto c
	}
	T = p
m:
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = gF
	aq = T
bq:
	if 1073741823 < bh {
		u = aq
		goto n
	}
	c3 = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		u = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = aq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c5 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gG
	A = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[11])))
	if A == c4 {
		goto br
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bs:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[12])))
	ar = m.Env.PyObject_Vectorcall(m, gI, b+112|4, int32(-2147483647), A)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto af
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	if ar != 0 {
		goto bt
	}
	h = d
	i = 0
	j = cA
	k = c
	goto a
c:
	aM = e
	aN = d
	aO = 0
	aP = 61
	aQ = c
	goto U
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
	aq = e
	goto bq
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	T = c
	goto m
bo:
	gf = m.G11
	if cB != gf {
		goto bu
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = m.G11
	if be != gg {
		goto bv
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = gh * (1 - cM&3)
	if cN != 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO <= 1073741823 {
		goto by
	}
	u = e
	goto n
bp:
	fW = m.G11
	if ap != fW {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = fX * (1 - cC&3)
	if cD != 0 {
		goto bB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE < 1073741824 {
		bf = cE
		goto D
	}
	T = c
	goto m
bz:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if f0&1 == 0 {
		goto E
	}
	f1 = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+48))
	if cF == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		goto E
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = f2
	goto b
F:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_add(by, hE))
	a = m.M
	p = fZ
	goto b
bB:
	by = base.F64_convert_i32_s(cD)
	goto F
bA:
	eX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		by = eX
		goto F
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		by = float64(-1)
		goto F
	}
	goto c
E:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if cH == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		goto o
	}
	f3 = m.G43
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if f3 != cJ {
		p = cJ
		goto b
	}
	f4 = m.G43
	cK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cK {
		goto o
	}
	f5 = m.G43
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cL
	if cL != 0 {
		goto o
	}
	f6 = m.G43
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	gc = m.G26
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+98797, b+32)
	a = m.M
	goto c
bu:
	gE = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	p = gE
	goto b
G:
	cY = *(*int32)(unsafe.Add(a, uint32(be)+48))
	if cY == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == 0 {
		goto p
	}
	gs = m.G43
	c0 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gs != c0 {
		p = c0
		goto b
	}
	gt = m.G43
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < c1 {
		goto p
	}
	gu = m.G43
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = c2
	if c2 != 0 {
		goto p
	}
	gv = m.G43
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	gB = m.G26
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+98797, b+48)
	a = m.M
	goto c
bv:
	gn = m.G12
	if be != gn {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cV) {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = gp * (1 - cV&3)
	if cW != 0 {
		goto bD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX <= 1073741823 {
		goto bE
	}
	u = e
	goto n
ai:
	gl = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	if cT == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto G
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = gm
	goto b
bw:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gk&1 == 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS < 1073741824 {
		bf = cS
		goto D
	}
	T = c
	goto m
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cP) {
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = gi * (1 - cP&3)
	if cQ != 0 {
		goto bF
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cR {
		T = c
		goto m
	}
	bf = cR
	goto D
by:
	bg = cO + 1
	goto ah
bF:
	gj = m.Env.PyLong_FromSsize_t(m, cQ+cN)
	a = m.M
	p = gj
	goto b
H:
	hF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, hF))
	a = m.M
	p = gr
	goto b
bD:
	bz = base.F64_convert_i32_s(cW)
	goto H
bC:
	eY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eY, float64(-1)) != 0 {
		bz = eY
		goto H
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	bz = float64(-1)
	goto H
bE:
	bg = cX + 1
	goto ah
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	if dH != 0 {
		goto bG
	}
	X = 0
I:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		N = es
		ad = d
		O = X
		P = c
		goto v
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	N = eu
	ad = d
	O = X
	P = c
	goto v
al:
	bn = 0
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = d
	i = bn
	j = au
	k = c
	goto a
am:
	if df == 0 {
		goto bH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
bI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	w = m.Env.PyObject_VectorcallMethod(m, gO, b+112, int32(-2147483647), bi)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if w != 0 {
		goto bJ
	}
	h = d
	i = bi
	j = 63
	k = c
	goto a
br:
	au = 61
	av = u
	goto al
bt:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	gJ = m.G33
	if s == gJ {
		goto ap
	}
	gK = m.G34
	if s == gK {
		goto ap
	}
	gL = m.G5
	if s != gL {
		goto bK
	}
ap:
	gM = m.G33
	df = base.B2i32(s == gM)
	goto am
bK:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dd <= de {
		df = de
		goto am
	}
	h = d
	i = dd
	j = 62
	k = c
	goto a
d:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
bL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	q = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483647), bm)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if q != 0 {
		goto bM
	}
	h = d
	i = bm
	j = 66
	k = c
	goto a
ar:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	gY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[15])))
	if D == bl {
		goto bN
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = du + 1
bO:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[12])))
	at = m.Env.PyObject_Vectorcall(m, g0, b+116, int32(-2147483648), D)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	if at != 0 {
		goto bP
	}
bN:
	h = d
	i = bl
	j = 65
	k = c
	goto a
bJ:
	gP = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[16])))
	gQ = m.G5
	if bj == gQ {
		goto bQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	gS = m.G15
	if dj == gS {
		goto at
	}
	if gR&268435456 == 0 {
		goto at
	}
bQ:
	gT = m.Env.PyNumber_Remainder(m, bj, w)
	a = m.M
	B = gT
bR:
	if B != 0 {
		goto bS
	}
	au = 63
	av = w
	goto al
at:
	gU = m.Env.PyUnicode_Format(m, bj, w)
	a = m.M
	B = gU
	goto bR
bS:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	gV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[15])))
	if C == bk {
		dr = B
		goto bT
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
bU:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[12])))
	as = m.Env.PyObject_Vectorcall(m, gX, b+116, int32(-2147483647), C)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto aw
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	if as != 0 {
		goto bV
	}
	dr = 0
bT:
	aH = dr
	aI = d
	aJ = 63
	aK = c
	aL = bk
	goto B
bV:
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ds {
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dt
	if dt == 0 {
		dz = as
		goto ar
	}
	goto d
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto d
	}
	dz = at
	goto ar
bM:
	g3 = m.G33
	if q == g3 {
		goto ax
	}
	g4 = m.G34
	if q == g4 {
		goto ax
	}
	g5 = m.G5
	if q != g5 {
		goto bW
	}
ax:
	g6 = m.G33
	dH = base.B2i32(q == g6)
	goto aj
bW:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dD <= dE {
		dH = dE
		goto aj
	}
	K = q
	aD = dD
	aE = d
	aF = 66
	aG = c
	goto i
ay:
	ex = l
	ey = d
	ez = 68
	eA = c
	eB = x
	goto W
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bX:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, g8, b+112, int32(-2147483647), bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if n == 0 {
		h = d
		i = bo
		j = 67
		k = c
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G22
	if dN == g9 {
		goto bY
	}
	ha = m.G16
	if dN != ha {
		goto bZ
	}
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if dO <= 1073741823 {
		goto b0
	}
	l = n
	aA = 0
	U = 0
J:
	o = 0
	v = aA
K:
	if U != 0 {
		goto b1
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != he {
		goto b2
	}
	if dU <= v {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(hf+v<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV < 1073741824 {
		dX = dV
		bs = bq
		goto aA
	}
	bt = bq
aB:
	aB = v + 1
	x = bt
b3:
	if o == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d4 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[18])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if V == 0 {
		goto b4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		r = V
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
	r = V
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ho = m.G11
	hp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[19])))
	if d8 != ho {
		goto b5
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bv&1 == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d9 {
		I = G
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d9 + 1
	I = G
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hA = m.G32
	if hz == hA {
		goto b7
	}
	W = r
	J = 0
	ei = -2147483644
	ej = b + 112 | 4
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	aC = Fn2700(m, W, ej, ei)
	a = m.M
	if J == 0 {
		goto M
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto M
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	if aC != 0 {
		goto b9
	}
	aH = l
	aI = d
	aJ = 68
	aK = c
	aL = x
	goto B
aG:
	if 1073741823 < bp {
		l = ax
		aA = ay
		U = az
		goto J
	}
	dT = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		l = ax
		aA = ay
		U = az
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = ax
	aA = ay
	U = az
	goto J
bZ:
	dR = 67
	aw = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aw != 0 {
		goto ca
	}
	K = n
	aD = 0
	aE = d
	aF = dR
	aG = c
	goto i
b0:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	dQ = 0
	ax = n
	bp = dP
	ay = dQ
	az = dQ
	goto aG
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hb)+112))
	if dS == 0 {
		K = n
		aD = aw
		aE = d
		aF = dR
		aG = c
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw
	bp = hc
	ay = -1
	az = dS
	goto aG
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		X = o
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		X = o
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = o
	goto I
b1:
	dY = m.T0[U].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dY != 0 {
		aB = v
		x = dY
		goto b3
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto q
	}
	hg = m.G37
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn2702(m, dZ, hh)
	a = m.M
	if hi != 0 {
		goto cb
	}
	Y = 0
	L = l
	Z = d
	aa = o
	ab = 67
	ac = c
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dX + 1
	bt = bs
	goto aB
b2:
	if dU <= v {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+16+v<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		bt = br
		goto aB
	}
	dX = dW
	bs = br
	goto aA
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b4:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cc
	}
	hl = m.G8
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, d6, hm)
	a = m.M
	if hn == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d7 = Fn2701(m, bu)
	a = m.M
	if d7 == 0 {
		goto ay
	}
	r = d7
	goto aC
e:
	if H != 0 {
		I = H
		goto aD
	}
	Y = r
	L = l
	Z = d
	aa = x
	ab = 68
	ac = c
	goto h
cd:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ea != 0 {
		goto ce
	}
	ed = ec
cf:
	hy = m.Env.PyLong_FromLong(m, ed+1)
	a = m.M
	H = hy
	goto e
b5:
	hv = m.G12
	if d8 != hv {
		goto cg
	}
	hG = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hw = m.Env.PyFloat_FromDouble(m, base.F64_add(hG, float64(1)))
	a = m.M
	H = hw
	goto e
b6:
	ea = bv & 2
	eb = int32(uint32(bv) >> 3)
	if eb == 1 {
		goto cd
	}
	if eb != 2 {
		goto ch
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bB = e1<<30 | e2
	if ea != 0 {
		goto ci
	}
	bC = bB
cj:
	hq = m.Env.PyLong_FromLongLong(m, bC+1)
	a = m.M
	H = hq
	goto e
ch:
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	H = hu
	goto e
ci:
	bC = 0 - bB
	goto cj
cg:
	hx = m.Env.PyNumber_Add(m, g, G)
	a = m.M
	H = hx
	goto e
ce:
	ed = 0 - ec
	goto cf
b7:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cl:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	W = bw
	J = bx
	ei = 5
	ej = b + 112
	goto b8
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		o = x
		v = aB
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		o = x
		v = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	o = x
	v = aB
	goto K
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fh, b, fi, aZ, a0, bN, fj, fk, G, aL, fl, fm, fn, aM, bO int32
	var H, bP, fo, a1, fp, ae, bQ, aN, fq, fr, fs, bR, bS, bT, ft, fu int32
	var fv, bU, v, fw, fx, a2, a3, bV, bW, bX, bY, bZ, R, af, b0, c int32
	var b1, b2, b3, b4, h, b5, fy, a4, fz, ag, b6, b7, b8, fA, fB, fC int32
	var a5, fD, a6, ah, b9, ca, fE, a7, fF, ai, cb, cc, fG, fH, fI, cd int32
	var o, ce, fJ, a8, fK, aj, cf, cg, fL, fM, fN, ch, w, fO, fP, a9 int32
	var ba, ci, cj, ck, cl, ak, S, cm, cn, T, co, cp, cq, cr, cs, al int32
	var ct, cu, fQ, fR, bb, bc, cv, cw, cx, cy, am, cz, U, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, fS, bd, fT, an, cK, cL, cM, fU, fV int32
	var fW, be, fX, bf, ao, cN, cO, fY, bg, fZ, ap, cP, cQ, cR, f0, f1 int32
	var f2, bh, f3, bi, aq, cS, cT, f4, bj, f5, ar, cU, cV, f6, f7, f8 int32
	var cW, x, f9, ga, bk, bl, cX, cY, cZ, c0, as, V, c1, c2, p, c3 int32
	var c4, c5, c6, c7, gb, gc, c8, c9, da, db, bm, aO, gd, dc, ge, bn int32
	var aP, aQ, aR, dd, g, aS, at, de, gf, y, E, au, gg, gh, df, gi int32
	var bo, dg, bp, dh, bq, di, br, dj, dk, gj, gk, gl, dl, dm, dn, i int32
	var bs, do, dp, dq, gm, bt, gn, av, dr, ds, gp, gq, gr, dt, z, gs int32
	var gt, bu, bv, du, dv, dw, dx, aw, dy, W, dz, s, dA, dB, dC, dD int32
	var gu, gv, gw, gx, dE, dF, dG, dH, gy, dI, gz, bw, gA, ax, dJ, dK int32
	var gB, gC, gD, dL, A, gE, gF, bx, by, dM, dN, dO, dP, ay, dQ, X int32
	var dR, t, dS, dT, dU, dV, gG, gH, gI, gJ, dW, dX, dY, dZ, gK, d0 int32
	var gL, d1, d2, d3, d4, d5, d6, gM, bz, gN, az, d7, d8, gO, gP, gQ int32
	var d9, B, gR, gS, bA, bB, ea, eb, ec, ed, Y, aA, ee, ef, j, eg int32
	var eh, ei, ej, gT, gU, gV, gW, ek, el, em, I, en, eo, gX, bC, gY int32
	var aB, ep, eq, gZ, g0, g1, er, bD, C, g2, g3, bE, bF, es, et, eu int32
	var ev, aC, ew, Z, ex, u, ey, ez, eA, eB, eC, aT, eD, g4, eE, eF int32
	var aD, g5, g6, eG, eH, eI, eJ, J, eK, g7, aE, g8, g9, ha, hb, hc int32
	var D, eL, eM, eN, eO, hd, he, bG, hf, hg, hh, aF, aU, eP, bH, eQ int32
	var eR, aV, aW, aX, hi, hj, bI, F, eS, eT, bJ, aG, bK, eU, K, L int32
	var N, O, eV, eW, aa, ab, ac, aH, aI, aJ, eX, eY, ad, P, Q, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, d, e, f, e8, bL, k, l, n int32
	var e9, fa, q, r, fb, fc, aY, fd, fe, ff, aK int32
	var hk, fg int64
	_, _, _, _ = fn, fs, g5, hj
	bM = 0
	fh = m.G0
	b = fh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	fi = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	if l3 == bM {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto d
	}
	if aZ == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 65507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 99017
	fq = m.G26
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+98397, b)
	a = m.M
d:
	ff = m.G1
	Fn3615(m, ff+65484, 113, ff+3112)
	a = m.M
	aK = 0
h:
	m.G0 = b + 64
	return aK
c:
	if q == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto l
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == 0 {
		aK = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		aK = r
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		aK = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = r
	goto h
b:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		q = k
		r = n
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		q = k
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = k
	r = n
	goto c
a:
	e8 = m.G1
	Fn3615(m, e8+65484, f, e8+3112)
	a = m.M
	bL = 0
	if e == bL {
		q = d
		r = bL
		goto c
	}
	k = d
	l = e
	n = bL
	goto b
G:
	d = e7
	e = 0
	f = 114
	goto a
H:
	e7 = 0
	goto G
m:
	fw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = m.G32
	if fw == fx {
		goto aS
	}
	bZ = b + 60
	R = 0
	af = v
	b0 = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn3612(m, af, bZ, b0)
	a = m.M
	if R == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	h = 0
	if c == h {
		e7 = h
		goto G
	}
	b5 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[21])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[22])))
	fz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a4, fz)
	a = m.M
	if ag == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 < 1073741824 {
		goto aV
	}
	if c == ag {
		goto o
	}
J:
	cJ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[21])))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
	fT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bd, fT)
	a = m.M
	if an == 0 {
		goto aW
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if cK < 1073741824 {
		goto aX
	}
	if c != an {
		goto p
	}
e:
	cT = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[21])))
	bj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[24])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if ar == 0 {
		goto aY
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		x = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
	x = ar
K:
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ga = m.G32
	if f9 == ga {
		goto aZ
	}
	as = x
	V = 0
	c1 = b + 60
	c2 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	p = Fn3612(m, as, c1, c2)
	a = m.M
	if V == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if p != 0 {
		goto a1
	}
	d = 0
	e = c
	f = 121
	goto a
a2:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a3
	}
	ft = m.G8
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bT, fu)
	a = m.M
	if fv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bU = Fn3618(m, a1)
	a = m.M
	if bU == 0 {
		goto H
	}
	v = bU
	goto m
a4:
	if G == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
r:
	bP = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[21])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a1, fp)
	a = m.M
	if ae == 0 {
		goto a2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bQ {
		v = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ + 1
	v = ae
	goto m
E:
	if l2 != 1 {
		goto aR
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	H = aM
	goto r
F:
	fj = m.G1
	fk = Fn3716(m, l3, l1+l2<<2, b+56, b+52, l2, aZ, fj+65507)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fk < 0 {
		goto a4
	}
	if l2 != 0 {
		H = G
		goto r
	}
	if G != 0 {
		H = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 65507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 99017
	fl = m.G26
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aL+98397, b+32)
	a = m.M
	goto d
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	goto F
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bZ = b + 56
	R = a3
	af = a2
	b0 = 2
	goto aT
N:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	d = e4
	e = c
	f = e6
	goto a
i:
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
O:
	if P == 0 {
		d = h
		e = c
		f = Q
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		d = h
		e = c
		f = Q
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	e3 = 0
	if e2 != 0 {
		d = e3
		e = c
		f = Q
		goto a
	}
	e4 = e3
	e5 = P
	e6 = Q
	goto N
o:
	ca = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[26])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if ai == 0 {
		goto a9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		o = ai
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb + 1
	o = ai
P:
	ce = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[21])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[24])))
	fK = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, a8, fK)
	a = m.M
	if aj == 0 {
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cf {
		w = aj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf + 1
	w = aj
Q:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fP = m.G32
	if fO == fP {
		goto bb
	}
	ak = w
	S = 0
	cm = b + 60
	cn = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = Fn3612(m, ak, cm, cn)
	a = m.M
	if S == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	cs = 117
	if T != 0 {
		goto bd
	}
	ad = o
	P = 0
	Q = cs
	goto i
S:
	if 1073741823 < a6 {
		goto T
	}
	b9 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto J
	}
	goto o
aU:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto U
	}
	fA = m.G8
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, b8, fB)
	a = m.M
	if fC != 0 {
		goto be
	}
	d = h
	e = c
	f = 116
	goto a
aV:
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	a6 = b7
	ah = ag
	goto S
U:
	a5 = Fn3618(m, a4)
	a = m.M
	if a5 != 0 {
		goto bf
	}
	d = h
	e = c
	f = 116
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = fD
	ah = a5
	goto S
T:
	if c != ah {
		goto J
	}
	goto o
a9:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fG = m.G8
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cc, fH)
	a = m.M
	if fI != 0 {
		goto bg
	}
	d = h
	e = c
	f = 117
	goto a
V:
	cd = Fn3618(m, a7)
	a = m.M
	if cd != 0 {
		o = cd
		goto P
	}
	d = h
	e = c
	f = 117
	goto a
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
W:
	ad = o
	P = 0
	Q = 117
	goto i
ba:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	fL = m.G8
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cg, fM)
	a = m.M
	if fN == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn3618(m, a8)
	a = m.M
	if ch == 0 {
		goto W
	}
	w = ch
	goto Q
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ak = a9
	S = ba
	cm = b + 56
	cn = 2
	goto bc
bd:
	al = Fn3726(m, T)
	a = m.M
	if al == 0 {
		ad = o
		P = T
		Q = cs
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G32
	if fQ == fR {
		goto bk
	}
	am = o
	cz = b + 60
	U = 0
	cA = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	cB = Fn3612(m, am, cz, cA)
	a = m.M
	if U == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	cI = 0
	if cB != 0 {
		k = cI
		l = c
		n = cB
		goto b
	}
	d = cI
	e = c
	f = 117
	goto a
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cv {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cv + 1
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw + 1
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	am = bb
	cz = b + 56
	U = bc
	cA = 2
	goto bl
u:
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		d = aH
		e = c
		f = aJ
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY
	if eY != 0 {
		d = aH
		e = c
		f = aJ
		goto a
	}
	e4 = aH
	e5 = aI
	e6 = aJ
	goto N
f:
	if ab == 0 {
		d = aa
		e = c
		f = ac
		goto a
	}
	aH = aa
	aI = ab
	aJ = ac
	goto u
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aa = K
		ab = N
		ac = O
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aa = K
		ab = N
		ac = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aa = K
	ab = N
	ac = O
	goto f
ac:
	ad = D
	P = eU
	Q = 129
	goto i
ad:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	k = 0
	l = c
	n = bK
	goto b
bo:
	hi = m.G5
	hj = Fn3633(m, D, hi, b+56)
	a = m.M
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(bI)
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == bI {
		eU = bI
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto ae
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	bJ = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	if aG == 1073741823 {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		k = bJ
		l = c
		n = F
		goto b
	}
	bK = F
	goto ad
j:
	K = aV
	L = aW
	N = 0
	O = aX
	goto g
v:
	d6 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[21])))
	bz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	gN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bz, gN)
	a = m.M
	if az == 0 {
		goto bp
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		B = az
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	B = az
af:
	gR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G32
	if gR == gS {
		goto bq
	}
	Y = 0
	aA = B
	ee = b + 60
	ef = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	j = Fn3612(m, aA, ee, ef)
	a = m.M
	if Y == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto ag
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	if j != 0 {
		goto bs
	}
	d = 0
	e = c
	f = 128
	goto a
p:
	cO = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	bg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[28])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bg, fZ)
	a = m.M
	if ap == 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cP < 1073741824 {
		goto bu
	}
	if c == ap {
		goto e
	}
	goto v
ah:
	if 1073741823 < bf {
		goto ai
	}
	cN = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	if c != ao {
		goto p
	}
	goto e
aW:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aj
	}
	fU = m.G8
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cM, fV)
	a = m.M
	if fW != 0 {
		goto bv
	}
	d = h
	e = c
	f = 119
	goto a
aX:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	bf = cL
	ao = an
	goto ah
aj:
	be = Fn3618(m, bd)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = h
	e = c
	f = 119
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = fX
	ao = be
	goto ah
ai:
	if c == ao {
		goto e
	}
	goto p
ak:
	if 1073741823 < bi {
		goto al
	}
	cS = bi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if c != aq {
		goto v
	}
	goto e
bt:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto am
	}
	f0 = m.G8
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cR, f1)
	a = m.M
	if f2 != 0 {
		goto bx
	}
	d = h
	e = c
	f = 119
	goto a
bu:
	cQ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	bi = cQ
	aq = ap
	goto ak
am:
	bh = Fn3618(m, bg)
	a = m.M
	if bh != 0 {
		goto by
	}
	d = h
	e = c
	f = 119
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = f3
	aq = bh
	goto ak
al:
	if c != aq {
		goto v
	}
	goto e
aY:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto an
	}
	f6 = m.G8
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cV, f7)
	a = m.M
	if f8 != 0 {
		goto bz
	}
	d = h
	e = c
	f = 121
	goto a
an:
	cW = Fn3618(m, bj)
	a = m.M
	if cW != 0 {
		x = cW
		goto K
	}
	d = h
	e = c
	f = 121
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	as = bk
	V = bl
	c1 = b + 56
	c2 = 2
	goto a0
a1:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gb = m.G22
	if c7 == gb {
		goto bC
	}
	gc = m.G16
	if c7 != gc {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8 <= 1073741823 {
		goto bE
	}
	g = p
	aS = 0
	at = 0
x:
	de = b + 60
	gf = m.G34
	y = 0
	E = aS
	au = gf
ap:
	if at != 0 {
		goto bF
	}
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gg != gh {
		goto bG
	}
	if df <= E {
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gi+E<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dg < 1073741824 {
		bq = bo
		di = dg
		goto aq
	}
	br = bo
ar:
	i = br
	bs = E + 1
bH:
	if y == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dq = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[21])))
	bt = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[26])))
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bt, gn)
	a = m.M
	if av == 0 {
		goto bI
	}
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		z = av
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dr + 1
	z = av
as:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gt = m.G32
	if gs == gt {
		goto bJ
	}
	aw = z
	dy = -2147483647
	W = 0
	dz = de
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	s = Fn3612(m, aw, dz, dy)
	a = m.M
	if W == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if s != 0 {
		goto bL
	}
	aa = i
	ab = g
	ac = 122
	goto f
au:
	if 1073741823 < bn {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	dd = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = aP
	aS = aQ
	at = aR
	goto x
bD:
	db = 121
	bm = 0
	aO = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aO == bm {
		aV = bm
		aW = p
		aX = db
		goto j
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	if dc == 0 {
		K = bm
		L = p
		N = aO
		O = db
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = ge
	aP = aO
	aQ = -1
	aR = dc
	goto au
bE:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	da = 0
	bn = c9
	aP = p
	aQ = da
	aR = da
	goto au
av:
	aH = i
	aI = g
	aJ = 122
	goto u
A:
	aa = i
	ab = g
	ac = 125
	goto f
bM:
	gK = m.G34
	d0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < d0 {
		goto bN
	}
	gL = m.G34
	*(*int32)(unsafe.Add(a, uint32(gL))) = d0 + 1
bN:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	d2 = m.G34
	if d1 <= 1073741823 {
		goto bO
	}
	if c != 0 {
		k = i
		l = c
		n = d2
		goto b
	}
	q = i
	r = d2
	goto c
k:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dn + 1
bP:
	if c != 0 {
		k = y
		l = c
		n = au
		goto b
	}
	q = y
	r = au
	goto c
bF:
	dj = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dj != 0 {
		i = dj
		bs = E
		goto bH
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto k
	}
	gj = m.G37
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn3639(m, dk, gk)
	a = m.M
	if gl != 0 {
		goto bQ
	}
	aH = y
	aI = g
	aJ = 121
	goto u
aq:
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
	br = bq
	goto ar
bG:
	if df <= E {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g+16+E<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		br = bp
		goto ar
	}
	bq = bp
	di = dh
	goto aq
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bI:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bR
	}
	gp = m.G8
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, ds, gq)
	a = m.M
	if gr == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dt = Fn3618(m, bt)
	a = m.M
	if dt == 0 {
		goto av
	}
	z = dt
	goto as
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bS:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bT:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	aw = bu
	dy = 2
	W = bv
	dz = b + 56
	goto bK
bL:
	gu = m.G33
	if s == gu {
		goto ay
	}
	gv = m.G34
	if s == gv {
		goto ay
	}
	gw = m.G5
	if s != gw {
		goto bU
	}
ay:
	gx = m.G33
	dF = base.B2i32(s == gx)
bV:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	gy = m.G33
	if dF == 0 {
		goto bW
	}
	y = i
	E = bs
	au = gy
	goto ap
bU:
	dE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto bV
	}
	K = i
	L = s
	N = g
	O = 122
	goto g
bW:
	dI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[21])))
	bw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bw, gA)
	a = m.M
	if ax == 0 {
		goto bX
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		A = ax
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ + 1
	A = ax
aA:
	gE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gF = m.G32
	if gE == gF {
		goto bY
	}
	ay = A
	dQ = -2147483647
	X = 0
	dR = de
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	t = Fn3612(m, ay, dR, dQ)
	a = m.M
	if X == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if t == 0 {
		goto A
	}
	gG = m.G33
	if t == gG {
		goto aC
	}
	gH = m.G34
	if t == gH {
		goto aC
	}
	gI = m.G5
	if t != gI {
		goto b0
	}
aC:
	gJ = m.G33
	dX = base.B2i32(t == gJ)
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	if dX != 0 {
		y = i
		E = bs
		goto ap
	}
	goto bM
bX:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto b2
	}
	gB = m.G8
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dK, gC)
	a = m.M
	if gD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dL = Fn3618(m, bw)
	a = m.M
	if dL == 0 {
		goto A
	}
	A = dL
	goto aA
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dM + 1
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dN {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dN + 1
b4:
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto aE
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	ay = bx
	dQ = 2
	X = by
	dR = b + 56
	goto bZ
b0:
	dW = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto b1
	}
	K = i
	L = t
	N = g
	O = 125
	goto g
bO:
	d3 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	d4 = m.G34
	if d3 == 0 {
		goto b5
	}
	if c != 0 {
		k = i
		l = c
		n = d4
		goto b
	}
	q = i
	r = d4
	goto c
b5:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d5 = m.G34
	if c != 0 {
		k = i
		l = c
		n = d5
		goto b
	}
	q = i
	r = d5
	goto c
bp:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aF
	}
	gO = m.G8
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, d8, gP)
	a = m.M
	if gQ != 0 {
		goto b6
	}
	d = h
	e = c
	f = 128
	goto a
aF:
	d9 = Fn3618(m, bz)
	a = m.M
	if d9 != 0 {
		B = d9
		goto af
	}
	d = h
	e = c
	f = 128
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bq:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ea + 1
b7:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eb {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eb + 1
b8:
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	Y = bB
	aA = bA
	ee = b + 56
	ef = 2
	goto br
bs:
	gT = m.G33
	if j == gT {
		goto aH
	}
	gU = m.G34
	if j == gU {
		goto aH
	}
	gV = m.G5
	if j != gV {
		goto b9
	}
aH:
	gW = m.G33
	em = base.B2i32(j == gW)
ca:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if em == 0 {
		goto cb
	}
	if 1073741823 < I {
		goto aI
	}
	en = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eo = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[21])))
	bC = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[24])))
	gY = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bC, gY)
	a = m.M
	if aB == 0 {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		C = aB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ep + 1
	C = aB
aJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g3 = m.G32
	if g2 == g3 {
		goto cd
	}
	aC = C
	ew = b + 60
	Z = 0
	ex = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	u = Fn3612(m, aC, ew, ex)
	a = m.M
	if Z == 0 {
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto C
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aK:
	if u != 0 {
		goto cf
	}
	d = 0
	e = c
	f = 130
	goto a
b9:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ek <= el {
		em = el
		goto ca
	}
	K = ek
	L = j
	N = 0
	O = 128
	goto g
aL:
	d = 0
	e = c
	f = 130
	goto a
cb:
	bD = 0
	if 1073741823 < I {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I == 0 {
		bK = j
		goto ad
	}
	k = bD
	l = c
	n = j
	goto b
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cg
	}
	gZ = m.G8
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, eq, g0)
	a = m.M
	if g1 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	er = Fn3618(m, bC)
	a = m.M
	if er != 0 {
		C = er
		goto aJ
	}
	goto aL
cd:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < es {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = es + 1
ch:
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = et + 1
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eu {
		goto aM
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ev
	if ev != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	aC = bE
	ew = b + 56
	Z = bF
	ex = 2
	goto ce
cf:
	eC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[30])))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[31])))
	if eD < 1 {
		goto aN
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if g4 != 16 {
		goto aN
	}
	eE = m.G1
	eF = eD + -1
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[31]))) = eF
	aD = *(*int32)(unsafe.Add(a, uint32(eE+907284+eF<<2)+796))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(aD))) = fg
	g5 = m.Env.PyObject_Init(m, aD, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aD)
	a = m.M
	J = aD
cj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eK + 1
ck:
	g7 = m.G2
	aE = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	hb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	hc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[36])))
	D = Fn3620(m, g8, g7+1845, g9, J, ha, hb, hc)
	a = m.M
	if D == 0 {
		aF = J
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto aP
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(he)
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	if hd == bG {
		goto bo
	}
	hf = m.G1
	hg = m.G39
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+51096)
	a = m.M
	eU = bG
	goto ac
D:
	aU = 129
	eP = m.G1
	Fn3615(m, eP+33727, aU, eP+3112)
	a = m.M
	bH = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eQ {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eR
	if eR != 0 {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aV = bH
	aW = u
	aX = aU
	goto j
aN:
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	eG = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if eG != 0 {
		J = eG
		goto cj
	}
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aF = eH
		goto D
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aF = eJ
	goto D
}
func Fn7092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, e7, b, e8, a1, a2, bA, e9, fa, V, aG, fb, fc, fd, aH, bB int32
	var i, a3, bC, fe, a4, ff, am, bD, aI, fg, fh, fi, bE, bF, bG, fj int32
	var fk, fl, bH, a5, bI, J, fm, fn, aJ, a6, bJ, bK, bL, bM, bN, an int32
	var W, bO, fo, X, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var fp, fq, j, b0, a7, b1, b2, b3, fr, ao, fs, a8, Y, ft, b4, a9 int32
	var b5, ba, b6, fu, Z, k, l, b7, fv, bb, fw, ap, b8, b9, fx, fy int32
	var fz, bc, K, fA, fB, ae, fC, fD, aK, bd, ca, cb, cc, cd, ce, aq int32
	var af, cf, c, cg, ch, ci, cj, ck, cl, cm, fE, cn, fF, co, fG, fH int32
	var d, fI, cp, fJ, cq, fK, fL, s, be, cr, cs, ct, cu, cv, cw, fM int32
	var cx, fN, cy, fO, cz, cA, cB, fP, aa, ag, ar, cC, cD, fQ, fR, cE int32
	var fS, cF, fT, fU, v, fV, fW, fX, fY, cG, cH, cI, cJ, fZ, f0, aL int32
	var e, cK, cL, f1, as, at, f2, f3, f4, f5, cM, cN, f6, au, cO, cP int32
	var ab, cQ, f7, bf, cR, f8, f9, bg, f, cS, ga, gb, cT, cU, bh, cV int32
	var gc, cW, bi, cX, cY, av, gd, ge, gf, gg, gh, bj, gi, cZ, c0, gj int32
	var gk, gl, gm, bk, c1, bl, c2, c3, c4, gn, gp, gq, t, aw, c5, c6 int32
	var bm, gr, bn, ah, ax, c7, c8, c9, gs, bo, gt, da, gu, gv, gw, aM int32
	var db, dc, aN, aO, bp, dd, de, gx, gy, gz, gA, ay, az, aA, df, dg int32
	var dh, gB, di, gC, dj, gD, gE, w, gF, gG, gH, gI, dk, dl, dm, dn int32
	var do, gJ, dp, gK, dq, gL, gM, x, gN, gO, gP, gQ, dr, ds, dt, du int32
	var dv, dw, bq, dx, gR, F, gS, ai, dy, dz, gT, gU, gV, gW, dA, dB int32
	var gX, gY, gZ, g0, dC, dD, g1, g2, g3, g4, aP, dE, g5, g6, g7, g8 int32
	var g9, dF, ha, dG, hb, hc, ac, hd, he, hf, aj, hg, dH, dI, aB, hh int32
	var dJ, dK, dL, dM, dN, hi, dO, hj, dP, hk, G, H, u, aC, hl, hm int32
	var dQ, hn, dR, dS, ho, hp, hq, ak, dT, hr, hs, ht, hu, dU, dV, dW int32
	var dX, dY, dZ, br, d0, n, o, p, q, r, d1, aQ, aR, d2, d3, L int32
	var N, d4, aS, d5, d6, al, I, d7, aT, d8, d9, ea, eb, hv, ad, O int32
	var hw, ec, hx, hy, hz, hA, hB, bs, ed, bt, ee, hC, ef, bu, eg, hD int32
	var hE, bv, eh, ei, aD, ej, aU, ek, el, em, en, bw, eo, ep, bx, eq int32
	var er, by, es, et, eu, aV, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, aW, eG, eH, eI, eJ, aE, y, z, g, A, B, C, h, D, aX int32
	var eK, eL, aY, eM, eN, eO, eP, eQ, eR, aZ, eS, eT, eU, P, Q, R int32
	var S, T, U, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, a0, e5, e6 int32
	var aF int32
	var hF int64
	_, _, _, _, _ = fd, fi, gg, gl, gz
	bz = 0
	e7 = m.G0
	b = e7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	e8 = m.G1
	hF = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hF
	if l3 == bz {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto c
	}
	if a1 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 22519
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 99017
	fg = m.G26
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+98397, b+48)
	a = m.M
c:
	bI = m.G1
	Fn6945(m, bI+22495, 129, bI+2772)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
d:
	if R == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		aF = S
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		aF = S
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		aF = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aF = S
	goto g
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto w
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto w
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	eU = m.G1
	Fn6945(m, eU+22495, D, eU+2772)
	a = m.M
	P = y
	Q = z
	R = A
	S = 0
	T = B
	U = C
	goto d
Q:
	aE = 0
	y = aE
	z = aE
	g = eH
	A = aE
	B = aE
	C = aE
	h = eI
	D = eJ
	goto b
R:
	eH = eG
	eI = 0
	eJ = 132
	goto Q
S:
	eG = 0
	goto R
T:
	fm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fn = m.G32
	if fm == fn {
		goto aH
	}
	bN = b + 108
	an = J
	W = 0
	bO = -2147483648
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	fo = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[38])))
	if X == 0 {
		bX = W
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bP + 1
aK:
	E = m.Env.PyObject_Vectorcall(m, an, bN, bO, X)
	a = m.M
	if W == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if E != 0 {
		goto aL
	}
	bX = bW
aJ:
	eH = bX
	eI = 0
	eJ = 132
	goto Q
aM:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	fj = m.G8
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, bG, fk)
	a = m.M
	if fl != 0 {
		goto aN
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eG = bH
	goto R
aO:
	if V == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	bC = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[39])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[40])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fe, a4, ff)
	a = m.M
	if am == a3 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	J = am
	goto T
O:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	i = aH
	goto y
P:
	e9 = m.G1
	fa = Fn7076(m, l3, l1+l2<<2, b+104, b+100, l2, a1, e9+22519)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fa < 0 {
		goto aO
	}
	if l2 != 0 {
		i = V
		goto y
	}
	if V != 0 {
		i = V
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 22519
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 99017
	fb = m.G26
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, aG+98397, b+80)
	a = m.M
	goto c
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	goto P
W:
	a5 = Fn6948(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if a5 != 0 {
		J = a5
		goto T
	}
	goto S
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	bN = b + 104
	an = aJ
	W = a6
	bO = 1
	goto aI
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bY + 1
aU:
	bZ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	j = m.Env.PyObject_VectorcallMethod(m, fq, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b0 < 1073741824 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
z:
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fr = m.G5
	if j == fr {
		goto aW
	}
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	a8 = fs
aX:
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Y == 0 {
		goto aY
	}
	ft = m.G5
	if Y != ft {
		goto aZ
	}
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b4 != 0 {
		a8 = b4
		goto aX
	}
	a9 = 0
	Z = a9
	k = a9
	l = a9
a0:
	b7 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[39])))
	bb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[43])))
	fw = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bb, fw)
	a = m.M
	if ap == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	K = ap
a3:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[44])))
	ae = m.Env.PyNumber_Add(m, fB, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	if ae != 0 {
		goto a4
	}
	cB = 135
a5:
	L = 0
	N = cB
h:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == d4 {
		al = L
		I = N
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		al = L
		I = N
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d6
	if d6 != 0 {
		al = L
		I = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	al = L
	I = N
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == d7 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	hv = m.G39
	if eb == ea {
		aD = I
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	O = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ad == O {
		goto B
	}
	hw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	if ec&67108864 == 0 {
		goto a6
	}
	hx = Fn7096(m, ad, O)
	a = m.M
	bv = hx
Y:
	if bv == 0 {
		aD = I
		goto j
	}
B:
	eh = m.G1
	Fn6945(m, eh+22495, I, eh+2772)
	a = m.M
	Fn7091(m, ao, b+120, b+124, b+116)
	a = m.M
	ei = m.Env.PyDict_New(m)
	a = m.M
	if ei != 0 {
		goto a7
	}
	aD = 139
j:
	ej = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = Z
	if aU == 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ek {
		goto C
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = el
	if el != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto D
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if l != 0 {
		goto a8
	}
E:
	aW = 0
	y = al
	z = aW
	g = 0
	A = j
	B = aW
	C = aW
	h = aW
	D = aD
	goto b
aV:
	a7 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b2 = a7
ba:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto z
a9:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1
	goto ba
Z:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d2 {
		L = c
		N = aR
		goto h
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d3
	if d3 != 0 {
		L = c
		N = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = c
	N = aR
	goto h
a:
	d1 = 0
	y = n
	z = d1
	g = o
	A = j
	B = p
	C = q
	h = d1
	D = r
	goto b
F:
	d0 = 0
	y = c
	z = d0
	g = d0
	A = j
	B = d
	C = s
	h = br
	D = ar
	goto b
aa:
	n = dW
	o = 0
	p = dX
	q = dY
	r = dZ
	goto a
ab:
	n = c
	o = aP
	p = d
	q = dV
	r = 144
	goto a
e:
	aC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	hl = m.G5
	if H != hl {
		goto bb
	}
	hm = m.G5
	if aC != 0 {
		goto bc
	}
	n = G
	o = 0
	p = hm
	q = u
	r = 149
	goto a
bd:
	gR = m.G5
	if s != gR {
		G = c
		H = d
		u = s
		goto e
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	gS = m.G5
	ai = 143
	if F == 0 {
		dW = c
		dX = d
		dY = gS
		dZ = ai
		goto aa
	}
	dy = 0
	dz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[45])))
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[46])))
	gV = m.Env.PyDict_SetItem(m, F, gT, gU)
	a = m.M
	gW = m.G5
	if gV < dy {
		n = c
		o = dy
		p = d
		q = gW
		r = ai
		goto a
	}
	dA = 0
	dB = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	gY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48])))
	gZ = m.Env.PyDict_SetItem(m, F, gX, gY)
	a = m.M
	g0 = m.G5
	if gZ < dA {
		n = c
		o = dA
		p = d
		q = g0
		r = ai
		goto a
	}
	dC = 0
	dD = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[49])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[46])))
	g3 = m.Env.PyDict_SetItem(m, F, g1, g2)
	a = m.M
	g4 = m.G5
	if g3 < dC {
		n = c
		o = dC
		p = d
		q = g4
		r = ai
		goto a
	}
	aP = 0
	dE = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[50])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[48])))
	g7 = m.Env.PyDict_SetItem(m, F, g5, g6)
	a = m.M
	g8 = m.G5
	if g7 < aP {
		n = c
		o = aP
		p = d
		q = g8
		r = ai
		goto a
	}
	g9 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[42])))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dG == 0 {
		goto be
	}
	hb = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, i, dF)
	a = m.M
	ac = hb
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	hd = m.G5
	if ac == 0 {
		dV = hd
		goto ab
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[51])))
	aj = Fn6982(m, ac, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	hg = m.G5
	if aj == 0 {
		dV = hg
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	aB = Fn7095(m, F, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	hh = m.G5
	if aB != 0 {
		goto bg
	}
	dJ = 0
	y = c
	z = dJ
	g = aP
	A = j
	B = d
	C = hh
	h = dJ
	D = ai
	goto b
k:
	bq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq != 0 {
		goto bh
	}
	n = c
	o = ag
	p = d
	q = s
	r = 141
	goto a
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if df != 0 {
		goto k
	}
	gB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dj == 0 {
		goto bi
	}
	gD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	w = gD
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gF = m.G33
	if w == gF {
		goto af
	}
	gG = m.G34
	if w == gG {
		goto af
	}
	gH = m.G5
	if w != gH {
		goto bk
	}
af:
	gI = m.G33
	dm = base.B2i32(w == gI)
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	if dm != 0 {
		goto k
	}
	gJ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[53])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dq == 0 {
		goto bm
	}
	gL = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	x = gL
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gN = m.G33
	if x == gN {
		goto ah
	}
	gO = m.G34
	if x == gO {
		goto ah
	}
	gP = m.G5
	if x != gP {
		goto bo
	}
ah:
	gQ = m.G33
	dt = base.B2i32(x == gQ)
bp:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if dt == dw {
		goto bd
	}
	goto k
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP != 0 {
		goto bq
	}
	if 1073741823 < ab {
		goto ak
	}
	cQ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[54])))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cR {
		bg = bf
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cR + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[54])))
	bg = f9
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	f = bg
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ga = m.G16
	if cS == ga {
		goto bt
	}
	gb = m.G22
	if cS != gb {
		goto bu
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cT != 2 {
		av = cT
		goto al
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		cW = cU
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
	gc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = gc
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aN = gp
	aO = gn
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	G = bp
	H = aN
	u = aO
	goto e
ao:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	al = cO
	I = 135
	goto i
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bx:
	cJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aL = 0
	e = m.Env.PyObject_VectorcallMethod(m, f0, b+104, int32(-2147483646), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto ap
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	f1 = m.G5
	as = 147
	if e != 0 {
		goto by
	}
	at = 0
	y = at
	z = at
	g = aL
	A = f1
	B = at
	C = at
	h = at
	D = as
	goto b
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
bz:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b6 + 1
bA:
	fu = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	k = ba
	l = fu
	goto a0
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bB
	}
	fx = m.G8
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b9, fy)
	a = m.M
	if fz == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	bc = Fn6948(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if bc == 0 {
		goto ao
	}
	K = bc
	goto a3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ag = 0
	ar = 140
	if aa == ag {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	fQ = m.G5
	if aa != fQ {
		goto k
	}
	fR = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[56])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cF == 0 {
		goto bC
	}
	fT = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	v = fT
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if v == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	fV = m.G33
	if v == fV {
		goto as
	}
	fW = m.G34
	if v == fW {
		goto as
	}
	fX = m.G5
	if v != fX {
		goto bE
	}
as:
	fY = m.G33
	df = base.B2i32(v == fY)
	goto ad
bF:
	fP = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	aa = fP
	goto aq
a4:
	fC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fD = m.G32
	if fC == fD {
		goto bG
	}
	ce = -2147483647
	aq = K
	af = 0
	cf = b + 108
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	c = Fn6944(m, aq, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if af == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto at
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto au
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if c == cm {
		goto bI
	}
	fE = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[57])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if co == 0 {
		goto bJ
	}
	fG = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = fG
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto bL
	}
	L = c
	N = 136
	goto h
bG:
	aK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ca + 1
bM:
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cb {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cb + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto av
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ce = 2
	aq = aK
	af = bd
	cf = b + 104
	goto bH
bI:
	cz = 135
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cA != 0 {
		aQ = cA
		aR = cz
		goto Z
	}
	cB = cz
	goto a5
bJ:
	fH = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = fH
	goto bK
bL:
	fI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[58])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cq == 0 {
		goto bO
	}
	fK = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	s = fK
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto bQ
	}
	aQ = d
	aR = 136
	goto Z
bO:
	fL = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	s = fL
	goto bP
bQ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if k == be {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto K
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[59])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cy == 0 {
		goto bF
	}
	fO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	aa = fO
	goto aq
bC:
	fU = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	v = fU
	goto bD
bE:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cG <= cH {
		df = cH
		goto ad
	}
	br = cG
	goto F
by:
	f2 = m.G33
	if e == f2 {
		goto aw
	}
	f3 = m.G34
	if e == f3 {
		goto aw
	}
	f4 = m.G5
	if e != f4 {
		goto bR
	}
aw:
	f5 = m.G33
	cP = base.B2i32(e == f5)
	goto aj
bR:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	f6 = m.G5
	if cM <= cN {
		cP = cN
		goto aj
	}
	au = 0
	y = au
	z = au
	g = au
	A = f6
	B = au
	C = au
	h = cM
	D = as
	goto b
bq:
	if ab < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = e
	goto bs
bS:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if ab == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto L
f:
	aA = 0
	y = aA
	z = aA
	g = ay
	A = az
	B = aA
	C = aA
	h = aA
	D = as
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dd = m.G1
	if ah != 0 {
		goto bU
	}
	de = 26280
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	gx = m.G39
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dd+49410, b+32)
	a = m.M
	gA = m.G5
	ay = bo
	az = gA
	goto f
bu:
	gq = m.G5
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto bW
	}
	aw = 0
	y = aw
	z = aw
	g = aL
	A = gq
	B = aw
	C = aw
	h = aw
	D = as
	goto b
bX:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c1 + 1
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c2 + 1
	goto am
al:
	if av < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G39
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+98481, b)
	a = m.M
	gh = m.G5
	ay = aL
	az = gh
	goto f
bt:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY == 2 {
		goto bX
	}
	av = cY
	goto al
bZ:
	bj = 0
	gi = m.G5
	if av < bj {
		ay = bj
		az = gi
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cZ = m.G1
	if av == 1 {
		goto b0
	}
	c0 = 26280
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + c0
	gj = m.G39
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cZ+49410, b+16)
	a = m.M
	gm = m.G5
	ay = bj
	az = gm
	goto f
b0:
	c0 = 99017
	goto b1
bW:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto ax
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	gr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	ah = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == bm {
		c7 = bm
		goto b2
	}
	ax = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if ax != 0 {
		goto b3
	}
	c7 = 1
b2:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ay
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	gs = m.G5
	bo = 0
	gt = Fn7093(m)
	a = m.M
	if gt == bo {
		goto bT
	}
	ay = bo
	az = gs
	goto f
b3:
	da = 0
	gu = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	gv = Fn7094(m, gu)
	a = m.M
	gw = m.G5
	if !(da <= gv) {
		aM = 0
		y = aM
		z = aM
		g = da
		A = gw
		B = aM
		C = aM
		h = t
		D = as
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		aN = ah
		aO = ax
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		aN = ah
		aO = ax
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aN = ah
	aO = ax
	goto G
bU:
	de = 99017
	goto bV
bi:
	gE = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	w = gE
	goto bj
bk:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dl < dk {
		br = dk
		goto F
	}
	dm = dl
	goto bl
bm:
	gM = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	x = gM
	goto bn
bo:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ds < dr {
		br = dr
		goto F
	}
	dt = ds
	goto bp
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	P = c
	Q = dx
	R = j
	S = bq
	T = d
	U = s
	goto d
be:
	hc = m.Env.PyObject_GetAttr(m, i, dF)
	a = m.M
	ac = hc
	goto bf
bg:
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hi = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < dO {
		G = c
		H = d
		u = aB
		goto e
	}
	hj = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = dP
	if dP != 0 {
		G = c
		H = d
		u = aB
		goto e
	}
	hk = m.G5
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	G = c
	H = d
	u = aB
	goto e
bb:
	dR = 150
	if aC == 0 {
		dW = G
		dX = H
		dY = u
		dZ = dR
		goto aa
	}
	dS = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[60])))
	hq = m.Env.PyDict_SetItem(m, aC, hp, H)
	a = m.M
	if hq < dS {
		n = G
		o = dS
		p = H
		q = u
		r = dR
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dT
	hr = m.G5
	if u == hr {
		goto aB
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[61])))
	hu = m.Env.PyDict_SetItem(m, ak, ht, u)
	a = m.M
	if 0 <= hu {
		goto aB
	}
	y = G
	z = ak
	g = dT
	A = j
	B = H
	C = u
	h = 0
	D = 152
	goto b
bc:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	hn = m.G5
	P = G
	Q = dQ
	R = j
	S = aC
	T = hn
	U = u
	goto d
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dU + 1
b4:
	P = G
	Q = ak
	R = j
	S = ak
	T = H
	U = u
	goto d
l:
	eF = 0
	P = al
	Q = eA
	R = j
	S = ei
	T = eF
	U = eF
	goto d
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto E
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	es = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = Z
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	if aV == ev {
		goto M
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	eA = 0
	if l == eA {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto l
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
a6:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	if -1 < hz {
		goto m
	}
	if -1 < ec {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if hA&1073741824 == 0 {
		goto m
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if hB&64 == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if bs == 0 {
		goto b5
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if ed < 1 {
		aD = I
		goto j
	}
	bt = bs + 16
	ee = ed
b6:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hC == O {
		goto B
	}
	ef = ee + -1
	if ef == 0 {
		aD = I
		goto j
	}
	bt = bt + 4
	ee = ef
	goto b6
m:
	hE = m.Env.PyErr_GivenExceptionMatches(m, ad, O)
	a = m.M
	bv = hE
	goto Y
b5:
	bu = ad
b7:
	if bu == 0 {
		goto b8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if eg != O {
		bu = eg
		goto b7
	}
	goto B
b8:
	hD = m.G30
	bv = base.B2i32(O == hD)
	goto Y
}
func Fn7129(m *base.Module, l0 int32) int32 {
	a := m.M
	var fg, b, fh, bF, fi, fj, fk, bG, bH, aP, a3, bI, bJ, bK, bL, bM int32
	var bN, a4, fl, fm, fn, fo, a5, bO, a6, bP, fp, bQ, a7, fq, bR, fr int32
	var bS, bT, bU, bV, a8, bW, bX, a9, aQ, ba, bb, bY, fs, bZ, b0, aR int32
	var ft, aS, fu, b1, b2, bc, fv, fw, fx, b3, fy, fz, fA, bd, fB, fC int32
	var fD, fE, be, fF, fG, b4, fH, fI, b5, fJ, b6, b7, aI, fK, fL, U int32
	var b8, fM, fN, fO, b9, ca, cb, fP, cc, fQ, H, cd, fR, ce, V, cf int32
	var fS, fT, fU, cg, ch, ci, cj, ck, fV, bf, fW, I, cl, fX, cm, W int32
	var cn, fY, fZ, f0, co, cp, cq, cr, bg, f1, f2, g, bh, cs, ct, X int32
	var cu, Y, cv, f3, f4, f5, cw, cx, Z, cy, f6, f7, f8, cz, cA, aa int32
	var cB, f9, ga, gb, cC, cD, cE, cF, cG, gc, cH, gd, J, cI, ge, cJ int32
	var ab, cK, gf, gg, gh, cL, cM, cN, cO, cP, gi, ac, gj, K, cQ, gk int32
	var cR, ad, cS, gl, gm, gn, cT, cU, cV, cW, gp, gq, z, bi, gr, gs int32
	var L, cX, gt, gu, ae, gv, af, cY, cZ, ag, c0, c1, c2, c3, c4, bj int32
	var c5, gw, N, c6, ah, c7, c8, c9, da, db, dc, dd, de, df, aT, dg int32
	var gx, gy, gz, dh, di, gA, gB, O, dj, gC, gD, ai, gE, gF, aj, dk int32
	var dl, dm, dn, do, gG, gH, gI, dp, dq, gJ, gK, ak, gL, B, dr, ds int32
	var dt, du, gM, gN, al, dv, gO, am, dw, dx, an, dy, dz, dA, dB, gP int32
	var ao, dC, dD, gQ, ap, dE, dF, dG, dH, gR, gS, gT, dI, dJ, gU, gV int32
	var C, gW, gX, aq, gY, ar, dK, dL, as, dM, dN, dO, dP, gZ, D, dQ int32
	var dR, g0, at, bk, g1, au, dS, dT, g2, av, dU, dV, dW, dX, g3, aw int32
	var dY, dZ, d0, g4, g5, g6, d1, d2, ax, d3, g7, g8, g9, d4, d5, d6 int32
	var d7, d8, d9, ea, ay, az, eb, ec, ed, ee, r, s, t, u, h, v int32
	var i, j, k, ef, eg, aJ, eh, ei, aA, aB, aC, aD, l, n, o, w int32
	var p, ej, ek, el, em, aE, aF, E, en, eo, x, y, bl, ep, eq, bm int32
	var d, c, ha, hb, hc, hd, he, aK, aL, hf, aU, er, hg, aV, bn, aM int32
	var bo, bp, bq, hh, hi, hj, hk, hl, es, et, br, eu, hm, aW, ev, A int32
	var bs, P, ew, q, ex, ey, bt, ez, eA, eB, eC, eD, eE, hn, ho, eF int32
	var eG, eH, aG, e, aH, aX, eI, eJ, eK, eL, eM, eN, hp, Q, aY, eO int32
	var eP, hq, F, eQ, hr, aZ, bu, aN, bv, bw, bx, hs, eR, eS, aO, by int32
	var ht, bz, eT, eU, eV, R, hu, hv, eW, bA, bB, hw, G, a0, bC, a1 int32
	var eX, eY, bD, S, eZ, e0, e1, e2, e3, hx, hy, e4, hz, e5, e6, f int32
	var hA, hB, e7, T, hC, e8, e9, fa, fb, fc, hD, a2, hE, fd, fe, hF int32
	var hG, ff, bE int32
	var hH, hI, hJ, hK, hL, hM, hN int64
	_, _, _ = fp, ho, hC
	fg = m.G0
	b = fg - 240
	m.G0 = b
	fh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[62])))
	if bF == 0 {
		goto av
	}
	if bF != l0 {
		goto aw
	}
	bE = 0
u:
	m.G0 = b + 240
	return bE
av:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG + 1
ax:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[62]))) = l0
	aP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[63]))) = aP
	a3 = 0
	if aP != 0 {
		goto ay
	}
	d = a3
	c = 1
a:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[62])))
	if hb == 0 {
		goto az
	}
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[63])))
	if d^1|base.B2i32(hd == 0) != 0 {
		goto d
	}
	he = m.G1
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[64])))
	if aL == 0 {
		goto k
	}
	hf = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[65])))
	if aU < 1 {
		goto v
	}
	er = aU + -1
	hg = *(*int32)(unsafe.Add(a, uint32(aL+er<<3)+4))
	if hg < c {
		goto k
	}
	if aU == 1 {
		goto v
	}
	aV = 0
	bn = er
aA:
	aM = int32(uint32(bn-aV)>>1) + aV
	bo = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+4))
	if c < bo {
		bp = aV
		bq = aM
		goto aB
	}
	if c <= bo {
		br = aM
		goto aC
	}
	bp = aM + 1
	bq = bn
aB:
	if bp < bq {
		aV = bp
		bn = bq
		goto aA
	}
	es = aM
	et = bo
aD:
	br = es + base.B2i32(et < c)
aC:
	if aU <= br {
		goto k
	}
	eu = aL + br<<3
	hm = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if hm != c {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		f = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev + 1
	f = aW
b:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[63])))
	e7 = 0
	T = m.Env.PyFrame_New(m, aK, f, hB, e7)
	a = m.M
	if T == e7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = c
	hC = m.Env.PyTraceBack_Here(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if T == 0 {
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto d
	}
	fc = T
aF:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
d:
	hD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[62])))
	if a2 == 0 {
		goto e
	}
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[62]))) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fe
	if fe != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[62])))
	if hG != 0 {
		goto aG
	}
	ff = -1
aH:
	bE = ff
	goto u
aw:
	fi = m.G1
	fj = m.G6
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+94219)
	a = m.M
	bE = -1
	goto u
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI + 1
aI:
	bJ = m.G1
	bK = m.Env.PyImport_AddModuleRef(m, bJ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66]))) = bK
	if bK == 0 {
		d = a3
		c = 1
		goto a
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67]))) = bM
	if bM == 0 {
		d = a3
		c = 1
		goto a
	}
	bN = 0
	a4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	fn = m.Env.PyObject_SetAttrString(m, fl, a4+79331, fm)
	a = m.M
	if !(bN <= fn) {
		d = bN
		c = 1
		goto a
	}
	fo = m.G7
	a5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if a5&-65536 == 51314688 {
		goto aJ
	}
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(b+bO))) = int32(uint32(a5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(a5)>>(uint(bO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6 + 23483
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 50919
	bP = b + 32
	fp = m.Env.PyOS_snprintf(m, bP, int32(200), a6+70480, b)
	a = m.M
	bQ = 1
	a7 = 0
	fq = m.Env.PyErr_WarnEx(m, a7, bP, bQ)
	a = m.M
	if fq < a7 {
		d = a7
		c = bQ
		goto a
	}
aJ:
	bR = 0
	fr = m.G1
	bS = m.Env.PyTuple_New(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[68]))) = bS
	if bS == 0 {
		d = bR
		c = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, bU+99017, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[69]))) = bV
	if bV == 0 {
		d = bT
		c = 1
		goto a
	}
	a8 = 0
	bW = m.G1
	bX = m.Env.PyUnicode_FromStringAndSize(m, bW+99017, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[70]))) = bX
	if bX == a8 {
		d = a8
		c = 1
		goto a
	}
	a9 = 0
	aQ = a9
	ba = a9
	bb = a9
aK:
	bY = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bY+382560+aQ))))
	bZ = fs & 31
	b0 = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, bY+382672+ba, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	if aR == b0 {
		aS = aR
		goto x
	}
	if uint32(bb) < 2 {
		aS = aR
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = ft
x:
	if aS == 0 {
		goto y
	}
	fu = m.G1
	b1 = 28
	*(*int32)(unsafe.Add(a, uint32(fu+937812+aQ+b1))) = aS
	b2 = bb + 1
	if b2 != b1 {
		aQ = aQ + 4
		ba = ba + bZ
		bb = b2
		goto aK
	}
	bc = 28
aL:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv+937812+bc)))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		goto y
	}
	b3 = bc + 4
	if b3 != 140 {
		bc = b3
		goto aL
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto i
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[71])))
	if fA == 0 {
		goto aM
	}
	bd = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	fE = m.Env.PyObject_SetAttr(m, fB, fC, fD)
	a = m.M
	if fE < 0 {
		goto i
	}
aM:
	be = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if be == 0 {
		goto i
	}
	fF = m.G1
	fG = m.Env.PyDict_GetItemString(m, be, fF+23483)
	a = m.M
	if fG != 0 {
		goto aN
	}
	b4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	fI = m.Env.PyDict_SetItemString(m, be, b4+23483, fH)
	a = m.M
	if fI < 0 {
		goto i
	}
aN:
	b5 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	b6 = 1
	b7 = m.Env.PyTuple_FromArray(m, b+32, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75]))) = b7
	if b7 == 0 {
		bm = b6
		goto n
	}
	aI = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[76])))
	U = Fn7130(m, fL, aI, aI)
	a = m.M
	if U == aI {
		goto i
	}
	b8 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[63])))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, U)
	a = m.M
	if 0 <= fO {
		goto aO
	}
	r = 1
	s = U
	t = aI
	u = 0
c:
	h = r
	v = s
	i = 0
	j = t
	k = u
g:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	aJ = 0
	if i == aJ {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aA = h
	aB = j
	aC = k
	aD = aJ
l:
	if aC != 0 {
		goto aP
	}
	aE = aA
	aF = aB
	E = aD
m:
	if E == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto o
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if aF == 0 {
		bm = aE
		goto n
	}
	x = aE
	y = aF
h:
	bl = 1
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		d = bl
		c = x
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq != 0 {
		d = bl
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = bl
	c = x
	goto a
y:
	d = 0
	c = 1
	goto a
n:
	d = 1
	c = bm
	goto a
i:
	bm = 1
	goto n
f:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if n == 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		aE = l
		aF = o
		E = p
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aE = l
	aF = o
	E = p
	goto m
aO:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	cb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP
	cc = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[78])))
	H = Fn7130(m, fQ, b+32, cc)
	a = m.M
	if H == 0 {
		d = cc
		c = 2
		goto a
	}
	cd = 2
	fR = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[77])))
	V = Fn7131(m, H, ce)
	a = m.M
	if V == 0 {
		ec = cd
		ed = H
		ee = aI
		goto C
	}
	cf = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[63])))
	fU = m.Env.PyDict_SetItem(m, fT, ce, V)
	a = m.M
	if cf <= fU {
		goto aQ
	}
	h = cd
	v = H
	i = V
	j = cf
	k = 0
	goto g
C:
	r = ec
	s = ed
	t = ee
	u = 0
	goto c
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	ck = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fV
	bf = 1
	fW = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[80])))
	I = Fn7130(m, fW, b+32, bf)
	a = m.M
	if I == 0 {
		d = bf
		c = 3
		goto a
	}
	cl = 3
	fX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[79])))
	W = Fn7131(m, I, cm)
	a = m.M
	if W == 0 {
		ay = cl
		az = I
		goto j
	}
	cn = 0
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[63])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cm, W)
	a = m.M
	if cn <= f0 {
		goto aR
	}
	h = cl
	v = I
	i = W
	j = cn
	k = 0
	goto g
j:
	eb = 0
	r = ay
	s = az
	t = eb
	u = eb
	goto c
aR:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f1
	hH = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hH
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	g = Fn7130(m, f2, b+32, 3)
	a = m.M
	if g == 0 {
		d = bf
		c = 4
		goto a
	}
	bh = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[84])))
	ct = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	X = 4
	cu = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	Y = Fn7131(m, g, cu)
	a = m.M
	if Y == 0 {
		ay = X
		az = g
		goto j
	}
	cv = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[63])))
	f5 = m.Env.PyDict_SetItem(m, f4, cu, Y)
	a = m.M
	if !(cv <= f5) {
		h = X
		v = g
		i = Y
		j = cv
		k = 0
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	Z = Fn7131(m, g, ct)
	a = m.M
	if Z == 0 {
		ay = X
		az = g
		goto j
	}
	cy = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[63])))
	f8 = m.Env.PyDict_SetItem(m, f7, ct, Z)
	a = m.M
	if !(cy <= f8) {
		h = X
		v = g
		i = Z
		j = cy
		k = 0
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	aa = Fn7131(m, g, cs)
	a = m.M
	if aa == 0 {
		ay = X
		az = g
		goto j
	}
	cB = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[63])))
	gb = m.Env.PyDict_SetItem(m, ga, cs, aa)
	a = m.M
	if !(cB <= gb) {
		h = X
		v = g
		i = aa
		j = cB
		k = 0
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto K
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	cG = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc
	cH = 1
	gd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[86])))
	J = Fn7130(m, gd, b+32, cH)
	a = m.M
	if J == 0 {
		d = cH
		c = 6
		goto a
	}
	cI = 6
	ge = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[85])))
	ab = Fn7131(m, J, cJ)
	a = m.M
	if ab == 0 {
		ay = cI
		az = J
		goto j
	}
	cK = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[63])))
	gh = m.Env.PyDict_SetItem(m, gg, cJ, ab)
	a = m.M
	if !(cK <= gh) {
		h = cI
		v = J
		i = ab
		j = cK
		k = 0
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	cP = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	ac = 1
	gj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[88])))
	K = Fn7130(m, gj, b+32, ac)
	a = m.M
	if K == 0 {
		d = ac
		c = 7
		goto a
	}
	cQ = 7
	gk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[87])))
	ad = Fn7131(m, K, cR)
	a = m.M
	if ad == 0 {
		ay = cQ
		az = K
		goto j
	}
	cS = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[63])))
	gn = m.Env.PyDict_SetItem(m, gm, cR, ad)
	a = m.M
	if !(cS <= gn) {
		h = cQ
		v = K
		i = ad
		j = cS
		k = 0
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[82])))
	z = Fn7132(m, gq)
	a = m.M
	if z == 0 {
		d = ac
		c = 9
		goto a
	}
	bi = 9
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[77])))
	L = Fn7132(m, gs)
	a = m.M
	if L == 0 {
		cX = 0
		l = bi
		n = 0
		o = cX
		w = z
		p = cX
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[81])))
	ae = Fn7132(m, gu)
	a = m.M
	if ae != 0 {
		goto aS
	}
	c0 = 0
aT:
	l = bi
	n = L
	o = c0
	w = z
	p = 0
	goto f
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	c5 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	N = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[75])))
	if N == bj {
		de = z
		df = ag
		goto aV
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = c6 + 1
aW:
	ah = m.Env.PyObject_Vectorcall(m, z, b+36, int32(-2147483647), N)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	db = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if ah != 0 {
		goto aX
	}
	dd = 0
	de = dd
	df = dd
aV:
	aA = 9
	aB = bj
	aC = de
	aD = df
	goto l
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	gv = m.G64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	af = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if af == 0 {
		l = bi
		n = L
		o = 0
		w = z
		p = ae
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	ag = Fn7133(m, L, af)
	a = m.M
	if ag != 0 {
		goto aU
	}
	c0 = af
	goto aT
aX:
	aT = 0
	dg = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[63])))
	gy = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[89])))
	gz = m.Env.PyDict_SetItem(m, gx, gy, ah)
	a = m.M
	if !(aT <= gz) {
		r = 9
		s = ah
		t = aT
		u = 0
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[76])))
	O = Fn7132(m, gB)
	a = m.M
	if O == 0 {
		d = ac
		c = 10
		goto a
	}
	dj = 10
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[84])))
	ai = Fn7132(m, gD)
	a = m.M
	if ai == 0 {
		ec = dj
		ed = O
		ee = aT
		goto C
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[90])))
	aj = Fn7134(m, O, gF, ai)
	a = m.M
	if aj == 0 {
		r = dj
		s = O
		t = aT
		u = ai
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	do = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[63])))
	gH = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[90])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, aj)
	a = m.M
	if !(0 <= gI) {
		x = 10
		y = aj
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[85])))
	ak = Fn7132(m, gK)
	a = m.M
	if ak == 0 {
		d = ac
		c = 11
		goto a
	}
	gL = m.G10
	B = Fn7133(m, gL, ak)
	a = m.M
	if B == 0 {
		x = 11
		y = ak
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dt = 0
	du = 11
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[79])))
	al = Fn7132(m, gN)
	a = m.M
	if al == 0 {
		dv = 0
		l = du
		n = dv
		o = dv
		w = B
		p = dt
		goto f
	}
	gO = m.G10
	am = Fn7133(m, gO, al)
	a = m.M
	if am == 0 {
		l = du
		n = 0
		o = al
		w = B
		p = dt
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	an = Fn7135(m, B, am)
	a = m.M
	if an == 0 {
		r = 11
		s = am
		t = 0
		u = B
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	gP = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ao == 0 {
		x = 11
		y = an
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	gQ = m.G23
	ap = Fn7133(m, gQ, ao)
	a = m.M
	if ap == 0 {
		dE = 0
		r = 11
		s = ao
		t = dE
		u = dE
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto ae
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[63])))
	gS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[91])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, ap)
	a = m.M
	if !(0 <= gT) {
		x = 11
		y = ap
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[77])))
	C = Fn7132(m, gV)
	a = m.M
	if C == 0 {
		d = ac
		c = 12
		goto a
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[81])))
	aq = Fn7132(m, gX)
	a = m.M
	if aq == 0 {
		x = 12
		y = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	gY = m.G64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	ar = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ar == 0 {
		r = 12
		s = aq
		t = C
		u = 0
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	as = Fn7133(m, C, ar)
	a = m.M
	if as == 0 {
		d8 = C
		d9 = ar
		goto ah
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto ai
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	if dN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	gZ = m.G5
	D = Fn7135(m, as, gZ)
	a = m.M
	if D == 0 {
		d6 = as
		goto ak
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto al
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	g0 = m.G1
	hI = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hI
	at = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if at != 0 {
		goto aY
	}
	bk = 0
	l = 12
	n = bk
	o = bk
	w = D
	p = bk
	goto f
ah:
	ea = 0
	l = 12
	n = ea
	o = d8
	w = d9
	p = ea
	goto f
ak:
	d7 = 0
	r = 12
	s = d6
	t = d7
	u = d7
	goto c
aY:
	g1 = m.G16
	au = Fn7133(m, g1, at)
	a = m.M
	if au == 0 {
		r = 12
		s = at
		t = 0
		u = D
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	g2 = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	av = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if av == 0 {
		d8 = au
		d9 = D
		goto ah
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	g3 = m.G16
	aw = Fn7133(m, g3, av)
	a = m.M
	if aw == 0 {
		d6 = av
		goto ak
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	d0 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[63])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[93])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, aw)
	a = m.M
	if !(0 <= g6) {
		x = 12
		y = aw
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto i
	}
	d3 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[63])))
	g8 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[94])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ax)
	a = m.M
	if !(0 <= g9) {
		x = 1
		y = ax
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
aP:
	l = aA
	n = 0
	o = aB
	w = aC
	p = aD
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bs
	if A == bs {
		goto aZ
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ew + 1
a0:
	q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if q == 0 {
		goto ar
	}
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ex + 1
ar:
	ey = m.G1
	bt = m.Env.PyCode_NewEmpty(m, ey+2194, ey+23478, c)
	a = m.M
	if bt != 0 {
		goto a1
	}
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto at
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	if q == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE == 0 {
		fc = q
		goto aF
	}
	goto d
v:
	hl = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	es = 0
	et = hl
	goto aD
az:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto e
	}
	hi = m.G1
	hj = m.G3
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+23478)
	a = m.M
	goto e
p:
	aX = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = A
	if aX == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eK {
		goto r
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eL
	if eL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eM {
		goto s
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eN
	if eN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	hp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[64])))
	if Q != 0 {
		goto a2
	}
	aY = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aY == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[64]))) = aY
	*(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[65]))) = 274877906945
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
	f = e
	goto b
aZ:
	eF = 0
	eG = m.G1
	eH = m.Env.PyCode_NewEmpty(m, eG+2194, eG+23478, c)
	a = m.M
	if eH == eF {
		goto d
	}
	aG = eF
	e = eH
	aH = bs
	goto p
a1:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hn == q {
		aG = q
		e = bt
		aH = P
		goto p
	}
	ho = m.Env.PyException_SetTraceback(m, A, q)
	a = m.M
	aG = q
	e = bt
	aH = P
	goto p
a2:
	hq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[65])))
	if F < 1 {
		goto au
	}
	eQ = F + -1
	hr = *(*int32)(unsafe.Add(a, uint32(Q+eQ<<3)+4))
	if hr < c {
		R = F
		goto t
	}
	if F == 1 {
		goto au
	}
	aZ = 0
	bu = eQ
a3:
	aN = int32(uint32(bu-aZ)>>1) + aZ
	bv = *(*int32)(unsafe.Add(a, uint32(Q+aN<<3)+4))
	if c < bv {
		bw = aZ
		bx = aN
		goto a4
	}
	if c <= bv {
		aO = aN
		goto a5
	}
	bw = aN + 1
	bx = bu
a4:
	if bw < bx {
		aZ = bw
		bu = bx
		goto a3
	}
	eR = aN
	eS = bv
a6:
	aO = eR + base.B2i32(eS < c)
a5:
	if F <= aO {
		R = aO
		goto t
	}
	by = Q + aO<<3
	ht = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ht != c {
		R = aO
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eU {
		f = e
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eV
	if eV != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	f = e
	goto b
t:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[95])))
	if F != hv {
		G = F
		a0 = Q
		goto a8
	}
	eW = F + 64
	bA = m.Env.PyMem_Realloc(m, Q, eW<<3)
	a = m.M
	if bA == 0 {
		f = e
		goto b
	}
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[95]))) = eW
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[64]))) = bA
	hw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	G = hw
	a0 = bA
a8:
	if G <= R {
		e4 = G
		goto a9
	}
	bC = (G - R) & 3
	if bC == 0 {
		bD = G
		goto ba
	}
	a1 = G<<3 + a0 + -8
	eX = bC
bb:
	hJ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1+8))) = hJ
	eY = eX + -1
	if eY != 0 {
		a1 = a1 + -8
		eX = eY
		goto bb
	}
	bD = G - bC
ba:
	if 4294967292 < uint32(R-G) {
		goto bc
	}
	S = bD<<3 + a0 + -32
	eZ = bD
bd:
	e0 = S + 24
	hK = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(S+32))) = hK
	e1 = S + 16
	hL = *(*int64)(unsafe.Add(a, uint32(e1)))
	e2 = S + 8
	hM = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = hM
	*(*int64)(unsafe.Add(a, uint32(e0))) = hL
	hN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e2))) = hN
	e3 = eZ + -4
	if R < e3 {
		S = S + -32
		eZ = e3
		goto bd
	}
bc:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[65])))
	e4 = hy
a9:
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[65]))) = e4 + 1
	e5 = a0 + R<<3
	*(*int32)(unsafe.Add(a, uint32(e5))) = e
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
	f = e
	goto b
au:
	hs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eR = 0
	eS = hs
	goto a6
aG:
	ff = 0
	goto aH
}
func Fn7511(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, e, d6, a3, d7, d8, d9, a4, a5, al, aC, a6, a7, a8, a9, ba int32
	var bb, aD, ea, eb, ec, ed, aE, bc, aF, bd, ee, be, aG, ef, bf, eg int32
	var bg, bh, bi, bj, bk, bl, bm, aH, h, Z, bn, bo, aI, eh, ei, J int32
	var am, r, ej, ek, bp, bq, el, br, bs, aJ, aa, em, en, aK, an, aL int32
	var aM, ao, ap, aN, aq, aO, aP, eo, ep, bt, bu, ar, eq, as, bv, bw int32
	var er, bx, by, es, i, bz, et, bA, eu, bB, ev, bC, ew, bD, ex, bE int32
	var ey, bF, ez, bG, eA, bH, bI, bJ, aQ, aR, eB, eC, eD, bK, j, eE int32
	var bL, eF, bM, K, eG, bN, eH, bO, eI, bP, eJ, bQ, eK, bR, eL, bS int32
	var eM, ab, ac, bT, bU, bV, bW, bX, eN, bY, eO, eP, eQ, bZ, ad, b0 int32
	var b1, b2, b3, eR, eS, b4, eT, eU, aS, eV, b5, eW, eX, eY, aT, eZ int32
	var e0, e1, e2, aU, e3, e4, b6, e5, e6, k, aV, e7, e8, e9, d, fa int32
	var fb, fc, L, b7, fd, fe, ff, b8, b9, fg, fh, N, ca, fi, fj, fk int32
	var cb, cc, fl, fm, O, cd, fn, fo, fp, ce, cf, fq, fr, P, cg, fs int32
	var ft, fu, ch, ci, fv, fw, Q, cj, fx, fy, fz, ck, cl, aW, fA, R int32
	var cm, fB, fC, fD, cn, co, at, cp, fE, fF, s, fG, cq, fH, fI, fJ int32
	var cr, cs, fK, fL, l, fM, ct, fN, cu, fO, fP, t, cv, cw, cx, fQ int32
	var cy, fR, u, cz, S, cA, cB, cC, cD, ae, fS, fT, fU, fV, T, fW int32
	var U, cE, cF, cG, cH, cI, fX, fY, fZ, cJ, cK, af, f0, f1, f2, f3 int32
	var v, f4, cL, f5, f6, f7, cM, cN, ag, f8, f9, ga, gb, w, gc, cO int32
	var gd, ge, gf, cP, cQ, ah, gg, gh, gi, gj, x, gk, cR, gl, gm, gn int32
	var cS, cT, ai, gp, gq, gr, gs, y, gt, cU, gu, gv, gw, cV, cW, gx int32
	var gy, n, gz, cX, gA, cY, gB, gC, V, cZ, c0, gD, gE, o, c1, c2 int32
	var gF, c3, gG, c4, gH, gI, z, c5, c6, c7, gJ, gK, gL, c8, c9, gM int32
	var gN, p, gO, da, gP, db, gQ, gR, A, dc, dd, de, df, gS, B, dg int32
	var C, dh, di, dj, dk, dl, dm, gT, gU, q, gV, dn, gW, do, gX, gY int32
	var W, dp, dq, X, dr, ds, dt, du, dv, gZ, g0, g1, dw, dx, aj, g2 int32
	var g3, g4, g5, D, g6, dy, g7, g8, g9, dz, dA, ak, ha, hb, hc, hd int32
	var E, he, dB, hf, hg, hh, dC, dD, Y, dE, hi, hj, hk, dF, dG, au int32
	var av, dH, dI, F, G, dJ, dK, dL, dM, aw, ax, ay, dN, dO, H, I int32
	var dP, dQ, az, aA, dR, dS, f, g, dT, dU, dV, aX, aY, dW, dX, hl int32
	var hm, hn, aZ, a0, dY, dZ, b, c, ho, d0, hp, hq, a1, d1, aB, hr int32
	var d2, d3, hs, ht, hu, hv, hw, hx, d4, a2 int32
	var hy, hz int64
	_, _, _, _, _, _, _, _, _ = ee, fG, fW, f4, gc, gk, gt, g6, he
	d5 = m.G0
	e = d5 - 256
	m.G0 = e
	d6 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[96])))
	if a3 == 0 {
		goto X
	}
	if a3 != l0 {
		goto Y
	}
	a2 = 0
i:
	m.G0 = e + 256
	return a2
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
Z:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[97]))) = al
	aC = 0
	if al != 0 {
		goto aa
	}
	b = aC
	c = 1
a:
	ho = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[96])))
	if d0 == 0 {
		goto ab
	}
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[97])))
	if b^1|base.B2i32(hq == 0) != 0 {
		aB = d0
		goto ac
	}
	a1 = m.G1
	Fn7522(m, a1+50869, c, a1+2806)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	if d1 == 0 {
		goto e
	}
	aB = d1
ac:
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[96]))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
e:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[96])))
	if hx != 0 {
		goto ad
	}
	d4 = -1
ae:
	a2 = d4
	goto i
Y:
	d7 = m.G1
	d8 = m.G6
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+96243)
	a = m.M
	a2 = -1
	goto i
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
af:
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[98]))) = a8
	if a8 == 0 {
		b = aC
		c = 1
		goto a
	}
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[99]))) = ba
	if ba == 0 {
		b = aC
		c = 1
		goto a
	}
	bb = 0
	aD = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	ec = m.Env.PyObject_SetAttrString(m, ea, aD+79331, eb)
	a = m.M
	if !(bb <= ec) {
		b = bb
		c = 1
		goto a
	}
	ed = m.G7
	aE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aE&-65536 == 51314688 {
		goto ag
	}
	bc = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aE)>>(uint(bc)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 50874
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF + 50919
	bd = e + 48
	ee = m.Env.PyOS_snprintf(m, bd, int32(200), aF+70480, e+bc)
	a = m.M
	be = 1
	aG = 0
	ef = m.Env.PyErr_WarnEx(m, aG, bd, be)
	a = m.M
	if ef < aG {
		b = aG
		c = be
		goto a
	}
ag:
	bf = 0
	eg = m.G1
	bg = m.Env.PyTuple_New(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[100]))) = bg
	if bg == 0 {
		b = bf
		c = 1
		goto a
	}
	bh = 0
	bi = m.G1
	bj = m.Env.PyBytes_FromStringAndSize(m, bi+99017, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101]))) = bj
	if bj == 0 {
		b = bh
		c = 1
		goto a
	}
	bk = 0
	bl = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, bl+99017, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[102]))) = bm
	if bm == 0 {
		b = bk
		c = 1
		goto a
	}
	aH = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aH, int32(1863))
	a = m.M
	if h == aH {
		b = aH
		c = 1
		goto a
	}
	Z = h + 16
	bn = 0
	bo = bn
	aI = bn
ah:
	eh = m.G1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+392800+aI))))
	J = bo
	am = ei | 65280
	r = aI + 1
ai:
	if am&1 == 0 {
		goto aj
	}
	ej = m.G1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+392800+r))))
	*(*uint8)(unsafe.Add(a, uint32(Z+J))) = uint8(ek)
	bp = 1
	ao = J + bp
	ap = r + bp
ak:
	if 1863 <= uint32(ao) {
		goto al
	}
	if am&512 == 0 {
		bo = ao
		aI = ap
		goto ah
	}
	J = ao
	am = int32(uint32(am) >> 1)
	r = ap
	goto ai
al:
	if ap != 1487 {
		goto am
	}
	aN = 0
	aq = aN
	aO = aN
	aP = aN
an:
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+392384+aq))))
	bt = ep & 31
	bu = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, Z+aO, bt, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ar
	if ar == bu {
		as = ar
		goto j
	}
	if uint32(aP) < 28 {
		as = ar
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as = eq
j:
	if as != 0 {
		goto ao
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b = 0
	c = 1
	goto a
aj:
	bq = r + 2
	el = m.G1
	br = el + 392800 + r
	bs = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	aJ = bs & 255
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(br+1))))
	if bs <= -1 {
		goto ap
	}
	aK = bq
	an = aa
	aL = aJ
l:
	aM = an + 3
	if aM == 0 {
		goto aq
	}
	base.MemoryCopy(m, Z+J, Z+(J-(aL+an))+-3, aM)
aq:
	ao = aM + J
	ap = aK
	goto ak
ap:
	if !(base.I32_extend8_s(aa) < 0) {
		aK = bq
		an = aa & 31
		aL = aa<<2&384 + aJ
		goto l
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+392800+r+2))))
	aK = r + 3
	an = en
	aL = aa<<7&16256 + aJ
	goto l
am:
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+69012)
	a = m.M
	aZ = 0
	a0 = 1
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		b = aZ
		c = a0
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		b = aZ
		c = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aZ
	c = a0
	goto a
ar:
	es = m.G1
	i = Z + bx
	bz = m.Env.PyBytes_FromStringAndSize(m, i, int32(156))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[103]))) = bz
	if bz == 0 {
		goto d
	}
	et = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, i+156, int32(654))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[104]))) = bA
	if bA == 0 {
		goto d
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, i+810, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[105]))) = bB
	if bB == 0 {
		goto d
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, i+876, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[106]))) = bC
	if bC == 0 {
		goto d
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, i+976, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[107]))) = bD
	if bD == 0 {
		goto d
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, i+1080, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[108]))) = bE
	if bE == 0 {
		goto d
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, i+1111, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[109]))) = bF
	if bF == 0 {
		goto d
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, i+1138, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[110]))) = bG
	if bG == 0 {
		goto d
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, i+1179, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[111]))) = bH
	if bH == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aQ = 152
as:
	aR = 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+941236+aQ)))
	eD = m.Env.PyObject_Hash(m, eC)
	a = m.M
	if eD == -1 {
		goto at
	}
	bK = aQ + 4
	if bK == 600 {
		goto au
	}
	aQ = bK
	goto as
ao:
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(er+941236+aq+152))) = as
	bx = aO + bt
	by = aP + 1
	if by != 103 {
		aq = aq + 4
		aO = bx
		aP = by
		goto an
	}
	goto ar
d:
	aX = 0
	aY = 1
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		b = aX
		c = aY
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		b = aX
		c = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aX
	c = aY
	goto a
au:
	j = 0
	eE = m.G1
	bL = m.Env.PyLong_FromLong(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[112]))) = bL
	if bL == j {
		b = j
		c = aR
		goto a
	}
	eF = m.G1
	bM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[113]))) = bM
	if bM == 0 {
		b = j
		c = aR
		goto a
	}
	K = 1
	eG = m.G1
	bN = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[114]))) = bN
	if bN == 0 {
		b = j
		c = K
		goto a
	}
	eH = m.G1
	bO = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[115]))) = bO
	if bO == 0 {
		b = j
		c = K
		goto a
	}
	eI = m.G1
	bP = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[116]))) = bP
	if bP == 0 {
		b = j
		c = K
		goto a
	}
	eJ = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[117]))) = bQ
	if bQ == 0 {
		b = j
		c = K
		goto a
	}
	eK = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(32768))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[118]))) = bR
	if bR == 0 {
		b = j
		c = K
		goto a
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto c
	}
	bS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bS == 0 {
		goto g
	}
	eM = m.G1
	ab = m.Env.PyUnicode_FromStringAndSize(m, eM+86372, int32(9))
	a = m.M
	if ab == 0 {
		goto g
	}
	ac = m.Env.PyObject_GetItem(m, bS, ab)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if ac == 0 {
		goto g
	}
	bV = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	if bV == -1 {
		goto g
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[119]))) = bV
av:
	eQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	bZ = 1
	ad = m.Env.PyTuple_Pack(m, bZ, e)
	a = m.M
	if ad == 0 {
		goto aw
	}
	b0 = m.G1
	b1 = Fn7512(m, 0, b0+805152, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[120]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		b4 = b1
		goto ax
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[120])))
	b4 = eS
ax:
	if b4 != 0 {
		goto p
	}
aw:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto p
	}
	b = 1
	c = bZ
	goto a
at:
	b = 0
	c = aR
	goto a
c:
	dV = 1
	b = dV
	c = dV
	goto a
g:
	bY = 1
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[119]))) = bY
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto av
	}
	b = 1
	c = bY
	goto a
p:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto c
	}
	aS = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[120])))
	b5 = Fn7512(m, eV, aS+805240, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121]))) = b5
	if b5 != 0 {
		goto az
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto c
	}
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[122])))
	if eY == 0 {
		goto aA
	}
	aT = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[96])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[123])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[124])))
	e2 = m.Env.PyObject_SetAttr(m, eZ, e0, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aA:
	aU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aU == 0 {
		goto c
	}
	e3 = m.G1
	e4 = m.Env.PyDict_GetItemString(m, aU, e3+50874)
	a = m.M
	if e4 != 0 {
		goto aB
	}
	b6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[96])))
	e6 = m.Env.PyDict_SetItemString(m, aU, b6+50874, e5)
	a = m.M
	if e6 < 0 {
		goto c
	}
aB:
	k = m.G1
	aV = m.G23
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))) = k + 941796
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))) = k + 941720
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))) = k + 941648
	e7 = Fn7513(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn7514(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = Fn7515(m)
	a = m.M
	if e9 < 0 {
		goto c
	}
	d = 1
	fa = Fn7516(m)
	a = m.M
	if !(0 <= fa) {
		b = d
		c = 1
		goto a
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[131])))
	L = Fn7517(m, fc)
	a = m.M
	if L == 0 {
		b = d
		c = 13
		goto a
	}
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[97])))
	fe = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[131])))
	ff = m.Env.PyDict_SetItem(m, fd, fe, L)
	a = m.M
	if 0 <= ff {
		goto aC
	}
	f = 13
	g = L
b:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		b = d
		c = f
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		b = d
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = d
	c = f
	goto a
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[132])))
	N = Fn7517(m, fh)
	a = m.M
	if N == 0 {
		b = d
		c = 14
		goto a
	}
	ca = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[97])))
	fj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[132])))
	fk = m.Env.PyDict_SetItem(m, fi, fj, N)
	a = m.M
	if !(0 <= fk) {
		f = 14
		g = N
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[133])))
	O = Fn7517(m, fm)
	a = m.M
	if O == 0 {
		b = d
		c = 15
		goto a
	}
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[97])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[133])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, O)
	a = m.M
	if !(0 <= fp) {
		f = 15
		g = O
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[134])))
	P = Fn7517(m, fr)
	a = m.M
	if P == 0 {
		b = d
		c = 16
		goto a
	}
	cg = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[97])))
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, P)
	a = m.M
	if !(0 <= fu) {
		f = 16
		g = P
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[135])))
	Q = Fn7517(m, fw)
	a = m.M
	if Q == 0 {
		b = d
		c = 17
		goto a
	}
	cj = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[97])))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[135])))
	fz = m.Env.PyDict_SetItem(m, fx, fy, Q)
	a = m.M
	if !(0 <= fz) {
		f = 17
		g = Q
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aW = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fA
	R = Fn7518(m, e+48)
	a = m.M
	if R == 0 {
		b = d
		c = 19
		goto a
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[97])))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	fD = m.Env.PyDict_SetItem(m, fB, fC, R)
	a = m.M
	if !(0 <= fD) {
		f = 19
		g = R
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[137])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97])))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	s = Fn7519(m, at+805024, cp, cp, fE, fF)
	a = m.M
	if s == 0 {
		b = d
		c = 22
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[97])))
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	fJ = m.Env.PyDict_SetItem(m, fH, fI, s)
	a = m.M
	if !(0 <= fJ) {
		f = 22
		g = s
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[131])))
	l = Fn7520(m, fL)
	a = m.M
	if l == 0 {
		b = d
		c = 42
		goto a
	}
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[141])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cu == 0 {
		goto aD
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	t = fO
aE:
	if t != 0 {
		goto aF
	}
	az = 42
	aA = l
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dR {
		b = d
		c = az
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS
	if dS != 0 {
		b = d
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	b = d
	c = az
	goto a
aD:
	fP = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	t = fP
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cx
	fQ = m.G33
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fQ
	cy = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fR
	u = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[142])))
	if u == cx {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cz + 1
aI:
	S = m.Env.PyObject_Vectorcall(m, t, e+52, int32(-2147483648), u)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if S != 0 {
		goto aJ
	}
	b = d
	c = 42
	goto a
h:
	if I == 0 {
		b = d
		c = H
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		b = d
		c = H
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		b = d
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = d
	c = H
	goto a
A:
	dN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dN {
		H = aw
		I = ax
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO
	if dO != 0 {
		H = aw
		I = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = aw
	I = ax
	goto h
B:
	aw = dL
	ax = 0
	ay = dM
	goto A
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		b = d
		c = F
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		b = d
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	b = d
	c = F
	goto a
C:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		b = d
		c = au
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		b = d
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	b = d
	c = au
	goto a
aH:
	au = 42
	av = t
	goto C
aJ:
	ae = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	T = Fn7519(m, ae+805040, fS, fT, fU, fV)
	a = m.M
	if T == 0 {
		dL = 42
		dM = S
		goto B
	}
	fW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	U = Fn7521(m, S, e+52, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if U == 0 {
		b = d
		c = 42
		goto a
	}
	cI = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[97])))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[143])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, U)
	a = m.M
	if !(0 <= fZ) {
		f = 42
		g = U
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	af = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[136])))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	v = Fn7519(m, af+805056, f0, f1, f2, f3)
	a = m.M
	if v == 0 {
		b = d
		c = 53
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cL = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[97])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, v)
	a = m.M
	if !(0 <= f7) {
		f = 53
		g = v
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ag = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[146])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[137])))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[97])))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
	w = Fn7519(m, ag+805072, f8, f9, ga, gb)
	a = m.M
	if w == 0 {
		b = d
		c = 70
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[97])))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[146])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, w)
	a = m.M
	if !(0 <= gf) {
		f = 70
		g = w
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ah = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148])))
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[137])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[149])))
	x = Fn7519(m, ah+805088, gg, gh, gi, gj)
	a = m.M
	if x == 0 {
		b = d
		c = 85
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cR = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[97])))
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[148])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, x)
	a = m.M
	if !(0 <= gn) {
		f = 85
		g = x
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	ai = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[138])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[137])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	y = Fn7519(m, ai+805104, gp, gq, gr, gs)
	a = m.M
	if y == 0 {
		b = d
		c = 95
		goto a
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cU = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[97])))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, y)
	a = m.M
	if !(0 <= gw) {
		f = 95
		g = y
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[135])))
	n = Fn7520(m, gy)
	a = m.M
	if n == 0 {
		b = d
		c = 105
		goto a
	}
	gz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[151])))
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cY == 0 {
		goto aK
	}
	gB = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, n, cX)
	a = m.M
	V = gB
aL:
	if V != 0 {
		goto aM
	}
	au = 105
	av = n
	goto C
aK:
	gC = m.Env.PyObject_GetAttr(m, n, cX)
	a = m.M
	V = gC
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gE
	o = Fn7521(m, V, e+52, -2147483647)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	if o == 0 {
		b = d
		c = 105
		goto a
	}
	gF = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[153])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c4 == 0 {
		goto aN
	}
	gH = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	z = gH
aO:
	if z != 0 {
		goto aP
	}
	f = 105
	g = o
	goto b
aN:
	gI = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	z = gI
	goto aO
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c7 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[97])))
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[154])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, z)
	a = m.M
	if !(0 <= gL) {
		F = 105
		G = z
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto N
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[131])))
	p = Fn7520(m, gN)
	a = m.M
	if p == 0 {
		b = d
		c = 106
		goto a
	}
	gO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[141])))
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if db == 0 {
		goto aQ
	}
	gQ = m.T0[db].(func(*base.Module, int32, int32) int32)(m, p, da)
	a = m.M
	A = gQ
aR:
	if A != 0 {
		goto aS
	}
	az = 106
	aA = p
	goto aG
aQ:
	gR = m.Env.PyObject_GetAttr(m, p, da)
	a = m.M
	A = gR
	goto aR
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	df = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gS
	B = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[155])))
	if B == de {
		dl = A
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dg + 1
aU:
	C = m.Env.PyObject_Vectorcall(m, A, e+52, int32(-2147483648), B)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto P
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if C != 0 {
		goto aV
	}
	dl = 0
aT:
	H = 106
	I = dl
	goto h
aV:
	dm = 106
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[135])))
	q = Fn7520(m, gU)
	a = m.M
	if q == 0 {
		dL = dm
		dM = C
		goto B
	}
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[156])))
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if do == 0 {
		goto aW
	}
	gX = m.T0[do].(func(*base.Module, int32, int32) int32)(m, q, dn)
	a = m.M
	W = gX
aX:
	if W == 0 {
		aw = dm
		ax = q
		ay = C
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	X = Fn7521(m, C, e+52, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if X != 0 {
		goto aY
	}
	b = d
	c = 106
	goto a
aW:
	gY = m.Env.PyObject_GetAttr(m, q, dn)
	a = m.M
	W = gY
	goto aX
aY:
	dv = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[97])))
	g0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[157])))
	g1 = m.Env.PyDict_SetItem(m, gZ, g0, X)
	a = m.M
	if !(0 <= g1) {
		F = 106
		G = X
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		goto U
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dx
	if dx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	aj = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[97])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[159])))
	D = Fn7519(m, aj+805120, g2, g3, g4, g5)
	a = m.M
	if D == 0 {
		b = d
		c = 109
		goto a
	}
	g6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	dy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[97])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[158])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, D)
	a = m.M
	if !(0 <= g9) {
		F = 109
		G = D
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto V
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	ak = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[160])))
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161])))
	E = Fn7519(m, ak+805136, ha, hb, hc, hd)
	a = m.M
	if E == 0 {
		b = d
		c = 186
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[97])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[160])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, E)
	a = m.M
	if !(0 <= hh) {
		F = 186
		G = E
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		goto c
	}
	dE = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[97])))
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[162])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, Y)
	a = m.M
	if !(0 <= hk) {
		F = 1
		G = Y
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
ab:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs != 0 {
		goto e
	}
	ht = m.G1
	hu = m.G3
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+50869)
	a = m.M
	goto e
ad:
	d4 = 0
	goto ae
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gW, b, cS, gX, cc, cd, cT, ce, cU, gY, gZ, cV, g0, by, cW, cf int32
	var g1, bz, g2, g3, g4, bA, cX, cY, bB, cZ, cg, ch, c0, g5, bC, c1 int32
	var k, g6, n, g7, c2, av, g8, c3, c4, c5, g9, ha, hb, bD, c6, c7 int32
	var c8, c9, hc, hd, bE, he, hf, aV, da, db, dc, hg, dd, hh, de, hi int32
	var hj, J, df, dg, A, dh, di, dj, hk, ci, hl, aW, dk, dl, hm, hn int32
	var ho, dm, hp, aX, dn, hq, aw, do, hr, bF, dp, aY, hs, aZ, dq, ht int32
	var dr, hu, ds, hv, hw, ax, cj, hx, dt, hy, du, hz, hA, a0, ay, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, e, ck, a1, cl, h, cm, c, cn int32
	var i, co, g, cp, d, cq, j, cr, K, cs, dE, dF, dG, az, f, bG int32
	var dH, dI, dJ, dK, a2, dL, dM, dN, dO, aA, a3, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, aB, bH, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, hB, hC, ec, hD, ed, ee, hE, hF, hG, hH, ef, eg int32
	var hI, hJ, eh, hK, ei, hL, ej, hM, hN, ek, el, hO, hP, em, en, hQ int32
	var eo, ep, hR, hS, hT, eq, hU, er, es, hV, hW, et, eu, hX, ev, hY int32
	var ew, hZ, ex, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, L, ct, aC int32
	var l, bI, ey, ez, eA, ia, ib, eB, cu, eC, eD, eE, ic, id, ie, ig int32
	var ih, ii, ij, ik, a4, B, eF, aD, aE, eG, eH, eI, N, eJ, eK, eL int32
	var eM, il, eN, im, eO, in, io, O, cv, eP, eQ, eR, eS, eT, eU, eV int32
	var ip, bJ, iq, C, eW, eX, ir, is, it, eY, D, iu, eZ, iv, e0, iw int32
	var ix, E, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, iy, iz, cw, cx int32
	var fb, fc, fd, fe, a5, ff, aF, fg, fh, fi, fj, fk, fl, fm, fn, iA int32
	var iB, iC, fo, I, iD, fp, iE, fq, iF, iG, o, cy, fr, fs, ft, aG int32
	var P, fu, fv, fw, aH, a6, fx, fy, iH, iI, cz, cA, fz, fA, fB, fC int32
	var a7, aI, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, p, q, r int32
	var s, t, u, v, w, x, y, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var Q, R, S, T, U, V, W, F, iJ, iK, cB, cC, fX, fY, fZ, f0 int32
	var f1, a8, aJ, f2, f3, f4, f5, f6, f7, bK, bL, bM, a9, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, f8, f9, ba, ga, gb, gc, gd, ge, gf, gg int32
	var gh, bW, gi, gj, gk, gl, gm, gn, gp, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, gq, gr, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gs, gt, bn int32
	var bo, bp, bq, br, ak, b9, bs, bt, bu, bv, gu, gv, gw, cQ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, gx, gy, al, am, an, ao, ap int32
	var aq, ar, as, at, au, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, G, gP, z, H, ca, gQ, gR, cb, gS, gT, bw int32
	var bx int32
	var iL int64
	var gU, cR, iM, gV float64
	_, _, _, _ = g4, g8, hb, h8
	gW = m.G0
	b = gW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gX
	iL = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iL
	if l3 == 0 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto m
	}
	if cc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 35975
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aH
	}
	c3 = av + 7019
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if l2 < 1 {
		goto aJ
	}
	c4 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if l2 < 1 {
		goto aL
	}
	c5 = av + 26280
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	g9 = m.G26
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, av+98397, b)
	a = m.M
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bD == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
n:
	c8 = m.G1
	Fn7660(m, c8+35956, 384, c8+1735)
	a = m.M
	bw = b
	bx = 0
g:
	m.G0 = bw + 96
	return bx
d:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if ca == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if cb == 0 {
		bw = z
		bx = H
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gS {
		bw = z
		bx = H
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gT
	if gT != 0 {
		bw = z
		bx = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bw = z
	bx = H
	goto g
b:
	gP = m.G1
	Fn7660(m, gP+35956, G, gP+1735)
	a = m.M
	z = b
	H = 0
	goto d
aN:
	if c2 == 0 {
		goto aO
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	bE = 417
	he = m.G39
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aV = Fn7646(m, hf, b+84, -2147483647)
	a = m.M
	if aV == c9 {
		G = bE
		goto b
	}
	da = 0
	Fn7692(m, aV, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		G = bE
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc
	if dc != 0 {
		G = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	G = bE
	goto b
h:
	g6 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[166])))
	c2 = Fn7790(m, k, g7)
	a = m.M
	if 0 <= c2 {
		goto aN
	}
	G = 416
	goto b
L:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto O
	case 1:
		goto aP
	default:
		goto aG
	}
m:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
M:
	gY = m.G1
	gZ = Fn7760(m, l3, l1+l2<<2, b+80, b+72, l2, cc, gY+35975)
	a = m.M
	if gZ < 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cV != 0 {
		cf = cV
		goto aQ
	}
	g0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[167])))
	cW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	cf = by
aQ:
	if l2 != 0 {
		k = cf
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 != 0 {
		k = cf
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 35975
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 99017
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, bz+98397, b+48)
	a = m.M
	goto m
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	goto M
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	if cg != 0 {
		k = cg
		goto h
	}
	g5 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[167])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	k = bC
	goto h
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	cg = bB
	goto O
aH:
	c3 = av + 7679
	goto aI
aJ:
	c4 = 1
	goto aK
aL:
	c5 = av + 99017
	goto aM
aO:
	hg = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[168])))
	hh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if de == 0 {
		goto aX
	}
	hi = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	J = hi
aY:
	if J != 0 {
		goto aZ
	}
	G = 418
	goto b
aX:
	hj = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	J = hj
	goto aY
aZ:
	df = 0
	dg = Fn7804(m, J, k)
	a = m.M
	if df <= dg {
		goto a0
	}
	A = 0
	bK = A
	bL = A
	bM = A
	a9 = J
	bN = A
	bO = df
	bP = 418
	bQ = A
	bR = A
	bS = A
	bT = A
	bU = A
	bV = A
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f8 {
		goto Q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f9
	if f9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ba = 0
	if bQ == ba {
		cD = bT
		cE = bK
		cF = bN
		cG = bL
		cH = bM
		cI = ba
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bU
		cO = bV
		cP = ba
		goto a1
	}
	ga = bK
	gb = bL
	gc = bM
	gd = ba
	ge = bN
	gf = ba
	gg = bO
	gh = bP
	bW = bQ
	gi = bR
	gj = bS
	gk = bT
	gl = bU
	gm = bV
a2:
	gn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
R:
	cD = gk
	cE = ga
	cF = ge
	cG = gb
	cH = gc
	cI = gd
	cJ = gg
	cK = gh
	cL = gi
	cM = gj
	cN = gl
	cO = gm
	cP = gf
a1:
	if cJ == 0 {
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cK
		bi = cL
		bj = cM
		bk = cN
		bl = cO
		bm = cP
		goto p
	}
	X = cD
	Y = cE
	Z = cF
	aa = cG
	ab = cH
	ac = cI
	ad = cJ
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
i:
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bb = X
	bc = Y
	bd = Z
	be = aa
	bf = ab
	bg = ac
	bh = ae
	bi = af
	bj = ag
	bk = ah
	bl = ai
	bm = aj
p:
	if bm == 0 {
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		ak = bg
		b9 = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		goto q
	}
	bX = bb
	bY = bc
	bZ = bd
	b0 = be
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gs {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gt
	if gt != 0 {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bn = bX
	bo = bY
	bp = bZ
	bq = b0
	br = b1
	ak = b2
	b9 = b3
	bs = b4
	bt = b5
	bu = b6
	bv = b7
q:
	if ak == 0 {
		goto r
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gu {
		goto r
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	if gv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	gw = m.G1
	Fn7660(m, gw+35956, b9, gw+1735)
	a = m.M
	cQ = 0
	if bv == cQ {
		al = bn
		am = bo
		an = bp
		ao = b
		ap = bq
		aq = br
		ar = cQ
		as = bs
		at = bt
		au = bu
		goto s
	}
	aK = bn
	aL = bo
	aM = bp
	aN = b
	aO = bq
	aP = br
	aQ = cQ
	aR = bs
	aS = bt
	aT = bu
	aU = bv
t:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	at = aS
	au = aT
s:
	if au == 0 {
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto u
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto w
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gJ {
		goto z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gK
	if gK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if ap == 0 {
		goto A
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gL {
		goto A
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gM
	if gM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if as == 0 {
		z = ao
		H = ar
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gN {
		z = ao
		H = ar
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gO
	if gO != 0 {
		z = ao
		H = ar
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = ao
	H = ar
	goto d
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if dg == 0 {
		goto a4
	}
	dj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[169])))
	ci = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[170])))
	hl = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hk, ci, hl)
	a = m.M
	if aW == 0 {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dk {
		F = aW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dk + 1
	F = aW
T:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G32
	if iJ == iK {
		goto a6
	}
	f1 = b + 84
	a8 = F
	aJ = 0
	f2 = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	f3 = Fn7646(m, a8, f1, f2)
	a = m.M
	if aJ == 0 {
		goto B
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto B
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f5
	if f5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
U:
	if f3 != 0 {
		z = b
		H = f3
		goto d
	}
	G = 419
	goto b
a4:
	hp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[171])))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dn + 1
a8:
	hq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[166])))
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		aY = aw
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = do + 1
	hr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[166])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		aY = bF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
	aY = bF
V:
	hs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[171])))
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dq + 1
a9:
	ht = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[172])))
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ds == 0 {
		goto ba
	}
	hv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	ax = hv
bb:
	if ax != 0 {
		goto bc
	}
	cj = 0
	dx = cj
	dy = cj
	dz = cj
	dA = 422
bd:
	dB = 0
	p = aY
	q = dx
	r = aZ
	s = dB
	t = dy
	u = dB
	v = dz
	w = aw
	x = aX
	y = dA
a:
	fO = m.G1
	Fn7660(m, fO+35956, y, fO+1735)
	a = m.M
	aK = p
	aL = q
	aM = r
	aN = b
	aO = s
	aP = t
	aQ = 0
	aR = u
	aS = v
	aT = w
	aU = x
	goto t
a5:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto W
	}
	hm = m.G8
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dl, hn)
	a = m.M
	if ho != 0 {
		goto be
	}
	G = 419
	goto b
W:
	dm = Fn7656(m, ci)
	a = m.M
	if dm != 0 {
		F = dm
		goto T
	}
	G = 419
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ba:
	hw = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	ax = hw
	goto bb
c:
	ga = c
	gb = Q
	gc = h
	gd = R
	ge = e
	gf = S
	gg = T
	gh = U
	bW = V
	gi = W
	gj = i
	gk = g
	gl = d
	gm = j
	goto a2
X:
	Q = f
	R = fT
	S = 0
	T = fU
	U = fV
	V = fW
	W = l
	goto c
Y:
	bK = c
	bL = f
	bM = h
	a9 = fP
	bN = e
	bO = fQ
	bP = fR
	bQ = fS
	bR = l
	bS = i
	bT = g
	bU = d
	bV = j
	goto P
bf:
	dC = b + 84
	dD = 0
	ck = aZ
	cl = dD
	cm = dw
	cn = a0
	co = ax
	cp = aY
	cq = aw
	cr = aX
	cs = dD
	e = ck
	a1 = cl
	h = cm
	c = cn
	i = co
	g = cp
	d = cq
	j = cr
	K = cs
bg:
	if a1 == 0 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	dG = 0
	az = Fn7776(m, h, e, dG)
	a = m.M
	if az != 0 {
		goto bh
	}
	p = g
	q = c
	r = e
	s = K
	t = h
	u = dG
	v = i
	w = d
	x = j
	y = 425
	goto a
bc:
	hx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[168])))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if du == 0 {
		goto bi
	}
	hz = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	a0 = hz
bj:
	if a0 != 0 {
		goto bk
	}
	ay = 0
	bX = aY
	bY = ay
	bZ = aZ
	b0 = ay
	b1 = ay
	b2 = ay
	b3 = 422
	b4 = ay
	b5 = ay
	b6 = aw
	b7 = aX
	b8 = ax
	goto a3
bi:
	hA = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	a0 = hA
	goto bj
bk:
	dv = 424
	dw = m.Env.PyNumber_FloorDivide(m, ax, a0)
	a = m.M
	if dw != 0 {
		goto bf
	}
	dx = a0
	dy = 0
	dz = ax
	dA = dv
	goto bd
Z:
	iD = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[173])))
	iE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if fq == 0 {
		goto bl
	}
	iF = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, I, fp)
	a = m.M
	o = iF
bm:
	if o != 0 {
		goto bn
	}
	cy = 0
	Q = f
	R = cy
	S = cy
	T = cy
	U = 439
	V = I
	W = l
	goto c
D:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 437
	goto a
bo:
	if C == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fm + 1
bq:
	I = C
	goto Z
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G32
	if iy == iz {
		goto bs
	}
	a5 = E
	ff = -2147483646
	aF = 0
	fg = dC
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	fh = Fn7646(m, a5, fg, ff)
	a = m.M
	if aF == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if fh == 0 {
		goto D
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fh
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
ac:
	e8 = 0
	X = e1
	Y = c
	Z = e2
	aa = f
	ab = h
	ac = e8
	ad = e3
	ae = e4
	af = e5
	ag = i
	ah = e6
	ai = e7
	aj = e8
	goto i
bu:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = m.G12
	if eb != hB {
		goto bv
	}
	hC = m.G5
	if d == hC {
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ec) {
		goto bx
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = hD * (1 - ec&3)
	if ed != 0 {
		goto by
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if ee < 1073741824 {
		ct = ee
		goto F
	}
G:
	aC = k
bz:
	l = m.Env.PyNumber_FloorDivide(m, aC, e)
	a = m.M
	if l != 0 {
		goto bA
	}
	bI = 0
	Q = f
	R = bI
	S = bI
	T = bI
	U = 430
	V = aC
	W = bI
	goto c
bB:
	p = a3
	q = bH
	r = f
	s = f
	t = h
	u = 0
	v = c
	w = e
	x = g
	y = dv
	goto a
bh:
	f = Fn7781(m, d, az)
	a = m.M
	if f == 0 {
		bG = 0
		Q = K
		R = bG
		S = bG
		T = bG
		U = 425
		V = az
		W = bG
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if K == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	a2 = 0
	dL = Fn7805(m, f, k)
	a = m.M
	if !(a2 <= dL) {
		p = g
		q = c
		r = e
		s = f
		t = h
		u = a2
		v = i
		w = d
		x = j
		y = 426
		goto a
	}
	if dL != 0 {
		goto bu
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
bC:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bD:
	dO = 0
	aA = Fn7776(m, h, g, dO)
	a = m.M
	if aA != 0 {
		goto bE
	}
	dP = 0
bF:
	Q = f
	R = dO
	S = g
	T = dP
	U = 428
	V = e
	W = 0
	goto c
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dS + 1
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		goto ai
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bI:
	d2 = 0
	aB = Fn7776(m, h, c, d2)
	a = m.M
	if aB != 0 {
		goto bJ
	}
	e1 = a3
	e2 = f
	e3 = c
	e4 = 429
	e5 = d2
	e6 = e
	e7 = g
	goto ac
bE:
	a3 = Fn7777(m, j, aA)
	a = m.M
	if a3 != 0 {
		goto bG
	}
	dP = aA
	goto bF
bJ:
	bH = Fn7782(m, i, aB)
	a = m.M
	if bH == 0 {
		d3 = 0
		bK = c
		bL = f
		bM = h
		a9 = aB
		bN = f
		bO = c
		bP = 429
		bQ = d3
		bR = d3
		bS = i
		bT = a3
		bU = e
		bV = g
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto al
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	ea = m.Env.PyNumber_FloorDivide(m, c, bH)
	a = m.M
	if ea != 0 {
		ck = f
		cl = h
		cm = ea
		cn = bH
		co = c
		cp = a3
		cq = e
		cr = g
		cs = f
		e = ck
		a1 = cl
		h = cm
		c = cn
		i = co
		g = cp
		d = cq
		j = cr
		K = cs
		goto bg
	}
	goto bB
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = ct + 1
	goto G
e:
	if L != 0 {
		aC = L
		goto bz
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bv:
	hO = m.G11
	if eb != hO {
		goto bK
	}
	hP = m.G5
	if d == hP {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(em) {
		goto bL
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(en) {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = hQ * (1 - en&3)
	if eo != 0 {
		goto bM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= ep {
		goto G
	}
	ct = ep
	goto F
bw:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	if ef == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto j
	}
	hI = m.G43
	hJ = m.G5
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, k, hJ)
	a = m.M
	if hI != eh {
		L = eh
		goto e
	}
	hK = m.G43
	ei = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < ei {
		goto j
	}
	hL = m.G43
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = ej
	if ej != 0 {
		goto j
	}
	hM = m.G43
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
j:
	hN = m.G1
	ek = 0
	el = m.G5
	Fn7774(m, k, el, hN+98309, ek)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = ek
	v = i
	w = el
	x = j
	y = 430
	goto a
J:
	iM = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hF = m.Env.PyFloat_FromDouble(m, base.F64_sub(iM, cR))
	a = m.M
	L = hF
	goto e
by:
	cR = base.F64_convert_i32_s(ed)
	goto J
bx:
	gU = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(gU, float64(-1)) != 0 {
		cR = gU
		goto J
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		cR = float64(-1)
		goto J
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bK:
	h9 = m.Env.PyNumber_Subtract(m, k, d)
	a = m.M
	L = h9
	goto e
I:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	if et == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto k
	}
	hX = m.G43
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	if hX != ev {
		L = ev
		goto e
	}
	hY = m.G43
	ew = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ew {
		goto k
	}
	hZ = m.G43
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ex
	if ex != 0 {
		goto k
	}
	h0 = m.G43
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	h6 = m.G26
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+98797, b+32)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
am:
	hU = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	if er == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto I
	}
	hV = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = hV
	goto e
bL:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if hT&1 == 0 {
		goto am
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if eq < 1073741824 {
		ct = eq
		goto F
	}
	goto G
bM:
	hR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hS = m.Env.PyLong_FromSsize_t(m, hR*(1-em&3)-eo)
	a = m.M
	L = hS
	goto e
bA:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = m.G11
	ib = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[174])))
	if eA != ia {
		goto bN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu&1 == 0 {
		goto bO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
	B = c
ao:
	eF = 0
	aD = Fn7776(m, l, e, eF)
	a = m.M
	if aD != 0 {
		goto bP
	}
	X = g
	Y = c
	Z = e
	aa = f
	ab = h
	ac = 0
	ad = B
	ae = 436
	af = l
	ag = i
	ah = d
	ai = j
	aj = eF
	goto i
l:
	if a4 != 0 {
		B = a4
		goto ao
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 436
	goto a
bN:
	ii = m.G12
	if eA != ii {
		goto bQ
	}
	gV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ij = m.Env.PyFloat_FromDouble(m, base.F64_add(gV, gV))
	a = m.M
	a4 = ij
	goto l
bO:
	if cu&-8 != 8 {
		goto bR
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu&2 != 0 {
		goto bS
	}
	eE = eD
bT:
	ic = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eE)<<1)
	a = m.M
	a4 = ic
	goto l
bR:
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ih = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, eB, c)
	a = m.M
	a4 = ih
	goto l
bS:
	eE = 0 - eD
	goto bT
bQ:
	ik = m.Env.PyNumber_Multiply(m, eB, c)
	a = m.M
	a4 = ik
	goto l
bP:
	aE = Fn7777(m, d, aD)
	a = m.M
	if aE == 0 {
		fT = 0
		fU = B
		fV = 436
		fW = aD
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	eI = 0
	N = Fn7776(m, B, aE, eI)
	a = m.M
	if N == 0 {
		fP = aE
		fQ = B
		fR = 436
		fS = eI
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto aq
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eL {
		goto ar
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eM
	if eM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	il = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[168])))
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if eO == 0 {
		goto bU
	}
	in = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, n, eN)
	a = m.M
	O = in
bV:
	if O != 0 {
		goto bW
	}
	cv = 0
	Q = f
	R = cv
	S = cv
	T = cv
	U = 436
	V = N
	W = l
	goto c
bU:
	io = m.Env.PyObject_GetAttr(m, n, eN)
	a = m.M
	O = io
	goto bV
bW:
	eP = 0
	eQ = Fn7804(m, N, O)
	a = m.M
	if !(eP <= eQ) {
		fP = O
		fQ = eP
		fR = 436
		fS = N
		goto Y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	eV = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[169])))
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[170])))
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bJ, iq)
	a = m.M
	if eQ == 0 {
		goto bo
	}
	if C == 0 {
		goto bX
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		D = C
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW + 1
	D = C
au:
	iu = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[173])))
	iv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e0 == 0 {
		goto bY
	}
	iw = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	E = iw
bZ:
	if E != 0 {
		goto br
	}
	e1 = g
	e2 = e
	e3 = D
	e4 = 437
	e5 = l
	e6 = d
	e7 = j
	goto ac
bX:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto b0
	}
	ir = m.G8
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eX, is)
	a = m.M
	if it == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eY = Fn7656(m, bJ)
	a = m.M
	if eY == 0 {
		goto D
	}
	D = eY
	goto au
bY:
	ix = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	E = ix
	goto bZ
bs:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fb {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fb + 1
b1:
	fc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fc {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fc + 1
b2:
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fd {
		goto av
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fe
	if fe != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	a5 = cw
	ff = 3
	aF = cx
	fg = b + 80
	goto bt
bp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aw
	}
	iA = m.G8
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fn, iB)
	a = m.M
	if iC != 0 {
		goto b3
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
aw:
	fo = Fn7656(m, bJ)
	a = m.M
	if fo != 0 {
		I = fo
		goto Z
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bl:
	iG = m.Env.PyObject_GetAttr(m, I, fp)
	a = m.M
	o = iG
	goto bm
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	ft = 0
	aG = Fn7776(m, l, g, ft)
	a = m.M
	if aG == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = 0
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = ft
		goto i
	}
	P = Fn7777(m, j, aG)
	a = m.M
	if P == 0 {
		fT = 0
		fU = o
		fV = 439
		fW = aG
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	fw = 0
	aH = Fn7776(m, l, e, fw)
	a = m.M
	if aH == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = P
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = fw
		goto i
	}
	a6 = Fn7777(m, d, aH)
	a = m.M
	if a6 == 0 {
		Q = f
		R = P
		S = 0
		T = o
		U = 439
		V = aH
		W = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fx {
		goto az
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fy
	if fy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	iH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iI = m.G32
	if iH == iI {
		goto b4
	}
	a7 = o
	aI = 0
	fD = -2147483646
	fE = dC
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	fF = Fn7646(m, a7, fE, fD)
	a = m.M
	if aI == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto aA
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto aB
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if fF == 0 {
		goto b6
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fF
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
b4:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz + 1
b7:
	fA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fA + 1
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto aD
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aD:
	a7 = cz
	aI = cA
	fD = 3
	fE = b + 80
	goto b5
b6:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fX + 1
b9:
	fY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fY + 1
ca:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto aE
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	f1 = b + 80
	a8 = cB
	aJ = cC
	f2 = 2
	goto a7
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, e6, b, aO, aP, aQ, bz, e7, e8, bA, e9, bB, fa, bC, aR, bD int32
	var fb, bE, fc, bF, aS, bG, fd, bH, fe, bI, aT, bJ, ff, bK, fg, bL int32
	var aU, fh, ag, fi, fj, fk, ah, bM, bN, aV, bO, fl, ai, fm, bP, fn int32
	var fo, fp, aj, fq, bQ, fr, aW, bR, c, i, ak, aX, f, bS, bT, fs int32
	var aY, ft, R, bU, al, fu, fv, fw, am, bV, bW, an, bX, bY, ao, bZ int32
	var b0, ap, b1, b2, b3, b4, fx, fy, fz, b5, l, fA, b6, fB, b7, fC int32
	var fD, n, b8, b9, fE, fF, aZ, a0, ca, cb, cc, cd, S, J, ce, cf int32
	var fG, fH, aq, cg, ch, ci, cj, ck, cl, cm, fI, a1, fJ, T, cn, co int32
	var fK, fL, fM, cp, o, fN, cq, fO, cr, fP, fQ, p, cs, ct, fR, fS int32
	var a2, a3, cu, cv, cw, cx, K, U, cy, cz, fT, fU, ar, cA, cB, cC int32
	var cD, cE, cF, fV, cG, fW, a4, fX, V, cH, cI, fY, fZ, f0, cJ, q int32
	var f1, cK, f2, cL, f3, f4, r, cM, cN, f5, f6, a5, a6, cO, cP, cQ int32
	var cR, W, L, cS, cT, as, cU, cV, cW, cX, cY, cZ, c0, c1, c2, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, at, gg, c3, gh, c4, c5, d, c6 int32
	var gi, a7, gj, X, c7, c8, gk, gl, gm, c9, s, gn, gp, a8, a9, da int32
	var db, dc, dd, u, z, de, df, gq, gr, A, dg, e, dh, di, dj, dk int32
	var dl, dm, gs, gt, gu, gv, dn, do, dp, ba, au, bb, bc, dq, dr, bd int32
	var Y, be, ds, dt, du, dv, gw, gx, gy, gz, dw, dx, dy, dz, gA, bf int32
	var gB, Z, dA, dB, gC, gD, gE, dC, j, dD, dE, dF, gF, gG, gH, gI int32
	var gJ, gK, gL, aa, gM, gN, bg, bh, dG, dH, dI, dJ, N, dK, ab, dL int32
	var g, dM, dN, dO, dP, dQ, dR, av, gO, gP, gQ, gR, aw, dS, dT, dU int32
	var dV, O, gS, bi, B, gT, dW, bj, dX, bk, dY, gU, C, D, E, dZ int32
	var d0, h, gV, gW, gX, gY, d1, d2, d3, d4, gZ, g0, g1, g2, g3, d5 int32
	var d6, g4, bl, g5, ac, d7, d8, g6, g7, g8, d9, t, g9, ea, ha, eb int32
	var hb, hc, k, bm, ec, ed, P, ee, hd, he, bn, bo, ef, eg, eh, ei int32
	var ad, Q, ej, ek, ax, el, em, en, eo, ep, eq, er, es, ay, et, eu int32
	var ev, ew, ex, ey, az, aA, bp, bq, br, aB, bs, hf, hg, hh, aC, ez int32
	var eA, eB, ae, v, eC, eD, eE, aD, bt, bu, eF, eG, eH, eI, w, x int32
	var eJ, eK, eL, bv, hi, bw, aE, aF, aG, bx, eM, aH, F, aI, eN, eO int32
	var eP, eQ, eR, G, H, eS, y, I, eT, eU, aJ, eV, eW, aK, eX, eY int32
	var aL, eZ, e0, aM, e1, e2, aN, e3, e4, af int32
	var e5, hj, hk, hl int64
	_, _, _, _, _ = fk, fw, gb, gJ, g3
	by = 0
	e6 = m.G0
	b = e6 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	aO = m.G1
	hj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hl
	if l3 == by {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 71316
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 99017
	fu = m.G26
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, al+98397, b+48)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	b3 = m.G1
	Fn8278(m, b3+71311, 46, b3+3209)
	a = m.M
	af = 0
f:
	m.G0 = b + 176
	return af
c:
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto M
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 0 {
		af = y
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		af = y
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		af = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	af = y
	goto f
b:
	eS = m.G1
	Fn8278(m, eS+71311, G, eS+3209)
	a = m.M
	y = 0
	I = H
	goto c
r:
	G = 73
	H = c
	goto b
s:
	fA = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[178])))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if b7 == 0 {
		goto aN
	}
	fC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = fC
aO:
	if n != 0 {
		goto aP
	}
	bd = 73
	Y = l
	be = c
N:
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	du = m.G1
	Fn8278(m, du+71311, bd, du+3209)
	a = m.M
	y = 0
	I = be
	goto c
aQ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aR
	}
	fx = m.G8
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b4, fy)
	a = m.M
	if fz == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	b5 = Fn8285(m, aY)
	a = m.M
	if b5 == 0 {
		goto r
	}
	l = b5
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aS:
	bT = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[179])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[180])))
	ft = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aY, ft)
	a = m.M
	if R == 0 {
		goto aQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		l = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	l = R
	goto s
K:
	if l2 != 1 {
		goto aM
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	fl = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	if ai < 1073741824 {
		goto aU
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fm
P:
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	fp = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if aj < 1073741824 {
		goto aV
	}
	fq = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fq
Q:
	aW = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	bR = m.G5
	c = bR
	i = aW
	ak = bR
	aX = aW
	goto t
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
L:
	e7 = m.G1
	e8 = Fn8428(m, l3, l1+l2<<2, b+144, b+112, l2, aP, e7+71316)
	a = m.M
	if e8 < 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA != 0 {
		aR = bA
		goto aW
	}
	e9 = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < bB {
		goto aX
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = bB + 1
aX:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	aR = bC
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD != 0 {
		aS = bD
		goto aY
	}
	fb = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < bE {
		goto aZ
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = bE + 1
aZ:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	aS = bF
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG != 0 {
		aT = bG
		goto a0
	}
	fd = m.G34
	bH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bH {
		goto a1
	}
	fe = m.G34
	*(*int32)(unsafe.Add(a, uint32(fe))) = bH + 1
a1:
	bI = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	aT = bI
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bJ != 0 {
		aU = bJ
		goto a2
	}
	ff = m.G34
	bK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bK {
		goto a3
	}
	fg = m.G34
	*(*int32)(unsafe.Add(a, uint32(fg))) = bK + 1
a3:
	bL = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	aU = bL
a2:
	if l2 != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 71316
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 99017
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, ag+98397, b+80)
	a = m.M
	goto i
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	goto L
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	if ai == 1073741823 {
		goto P
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = ai + 2
	goto P
aV:
	bQ = m.G34
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	if aj == 1073741823 {
		goto Q
	}
	fr = m.G34
	*(*int32)(unsafe.Add(a, uint32(fr))) = aj + 2
	goto Q
aN:
	fD = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = fD
	goto aO
u:
	G = 74
	H = c
	goto b
v:
	G = 76
	H = c
	goto b
R:
	eR = m.G1
	Fn8278(m, eR+71311, eP, eR+3209)
	a = m.M
	y = 0
	I = eQ
	goto c
g:
	if F == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	y = aH
	I = aI
	goto c
S:
	if 1073741823 < bw {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	eM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eM
	if eM != 0 {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aH = aE
	F = aF
	aI = aG
	goto g
T:
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = hi
	aE = 0
	aF = eK
	aG = eL
	bx = bv
	goto S
a:
	eJ = m.G1
	Fn8278(m, eJ+71311, x, eJ+3209)
	a = m.M
	eK = w
	eL = d
	bv = e
	goto T
U:
	w = 0
	x = 81
	goto a
V:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	eH = m.G1
	Fn8278(m, eH+71311, eE, eH+3209)
	a = m.M
	eI = 0
	if bu != 0 {
		eK = eI
		eL = bt
		bv = bu
		goto T
	}
	y = eI
	I = bt
	goto c
X:
	if dv == 0 {
		goto Y
	}
	gw = m.G33
	if i == gw {
		goto Z
	}
	gx = m.G34
	if i == gx {
		goto Z
	}
	gy = m.G5
	if i != gy {
		goto a5
	}
Z:
	gz = m.G33
	dy = base.B2i32(i == gz)
a6:
	if dy != 0 {
		goto a7
	}
	ae = 0
	v = e
x:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if eC <= 1073741823 {
		goto a8
	}
	aH = v
	F = ae
	aI = d
	goto g
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fF = m.G32
	if fE == fF {
		goto a9
	}
	S = n
	J = 0
	ce = b + 144 | 4
	cf = -2147483645
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fH
	aq = Fn8271(m, S, ce, cf)
	a = m.M
	if J == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if aq == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cm = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[179])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a1, fJ)
	a = m.M
	if T == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		o = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cn + 1
	o = T
ad:
	fN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[178])))
	fO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cr == 0 {
		goto bc
	}
	fP = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, o, cq)
	a = m.M
	p = fP
bd:
	if p != 0 {
		goto be
	}
	ba = 74
	au = o
	bb = 0
	bc = c
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if bb == 0 {
		eP = ba
		eQ = bc
		goto R
	}
	bd = ba
	Y = bb
	be = bc
	goto N
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cb {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cb + 1
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto af
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	S = aZ
	J = a0
	ce = b + 144
	cf = 4
	goto ba
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bi
	}
	fK = m.G8
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, co, fL)
	a = m.M
	if fM == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cp = Fn8285(m, a1)
	a = m.M
	if cp == 0 {
		goto u
	}
	o = cp
	goto ad
bc:
	fQ = m.Env.PyObject_GetAttr(m, o, cq)
	a = m.M
	p = fQ
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fS = m.G32
	if fR == fS {
		goto bj
	}
	K = 0
	U = p
	cy = b + 144 | 4
	cz = -2147483643
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	ar = Fn8271(m, U, cy, cz)
	a = m.M
	if K == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	if ar == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	fV = m.G5
	if c == fV {
		goto bl
	}
	cG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[179])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[183])))
	fX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a4, fX)
	a = m.M
	if V == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		q = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cH + 1
	q = V
aj:
	f1 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[184])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cL == 0 {
		goto bn
	}
	f3 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, q, cK)
	a = m.M
	r = f3
bo:
	if r != 0 {
		goto bp
	}
	eE = 76
	aD = q
	bt = c
	bu = 0
	goto V
bj:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cu + 1
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv + 1
br:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	K = a3
	U = a2
	cy = b + 144
	cz = 6
	goto bk
d:
	c6 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[179])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[185])))
	gj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gi, a7, gj)
	a = m.M
	if X == 0 {
		goto bs
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		s = X
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c7 + 1
	s = X
al:
	gn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gp = m.G32
	if gn == gp {
		goto bt
	}
	u = 0
	z = s
	de = b + 144 | 4
	df = -2147483643
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	gq = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	gr = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[186])))
	if A == 0 {
		goto bv
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dg + 1
bw:
	e = m.Env.PyObject_Vectorcall(m, z, de, df, A)
	a = m.M
	if u == 0 {
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	if e != 0 {
		goto bx
	}
	eP = 79
	eQ = d
	goto R
ao:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c5
	goto d
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c1 == 0 {
		goto by
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto bz
	}
by:
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = m.G1
	f9 = m.G26
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+62991, b)
	a = m.M
	gc = m.G5
	G = 78
	H = gc
	goto b
bm:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bA
	}
	fY = m.G8
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cI, fZ)
	a = m.M
	if f0 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cJ = Fn8285(m, a4)
	a = m.M
	if cJ == 0 {
		goto v
	}
	q = cJ
	goto aj
bn:
	f4 = m.Env.PyObject_GetAttr(m, q, cK)
	a = m.M
	r = f4
	goto bo
bp:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f6 = m.G32
	if f5 == f6 {
		goto bB
	}
	W = r
	L = 0
	cS = b + 148
	cT = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	as = Fn8271(m, W, cS, cT)
	a = m.M
	if L == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	if as == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		d = as
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ == 0 {
		c5 = as
		goto ao
	}
	d = as
	goto d
bB:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bD:
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
bE:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	W = a5
	L = a6
	cS = b + 144
	cT = 2
	goto bC
bz:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[187])))
	gf = m.G5
	at = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, f, ge)
	a = m.M
	if at == 0 {
		G = 78
		H = gf
		goto b
	}
	gg = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < c3 {
		d = at
		goto d
	}
	gh = m.G5
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = c4
	if c4 != 0 {
		d = at
		goto d
	}
	c5 = at
	goto ao
bs:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto as
	}
	gk = m.G8
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, c8, gl)
	a = m.M
	if gm != 0 {
		goto bF
	}
	G = 79
	H = d
	goto b
as:
	c9 = Fn8285(m, a7)
	a = m.M
	if c9 != 0 {
		s = c9
		goto al
	}
	G = 79
	H = d
	goto b
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = db + 1
bH:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto at
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	u = a9
	z = a8
	de = b + 144
	df = 6
	goto bu
bv:
	dp = 79
	if u == 0 {
		bd = dp
		Y = z
		be = d
		goto N
	}
	ba = dp
	au = u
	bb = z
	bc = d
	goto bf
bx:
	gs = m.G33
	if f == gs {
		goto au
	}
	gt = m.G34
	if f == gt {
		goto au
	}
	gu = m.G5
	if f != gu {
		goto bI
	}
au:
	gv = m.G33
	dv = base.B2i32(f == gv)
	goto X
bI:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dn <= do {
		dv = do
		goto X
	}
	w = dn
	x = 81
	goto a
av:
	eE = 81
	aD = j
	bt = d
	bu = e
	goto V
bJ:
	Fn8436(m, O, D, C, E)
	a = m.M
	w = aB
	x = bs
	goto a
C:
	Fn8246(m, br)
	a = m.M
	Fn8246(m, bq)
	a = m.M
	hf = m.G37
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn8435(m, O, hg)
	a = m.M
	if hh == 0 {
		goto bJ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ez
	if aC == ez {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto D
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	Fn8436(m, O, D, C, E)
	a = m.M
	ae = aB
	v = e
	goto x
aw:
	bp = 0
	bq = bp
	br = bp
	aB = bp
	bs = 83
	goto C
h:
	bq = az
	br = 0
	aB = h
	bs = aA
	goto C
ax:
	if d5 != 0 {
		goto bK
	}
	ay = e
E:
	if D == 0 {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	ae = h
	v = ay
	goto x
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = m.G1
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+35421, b+16)
	a = m.M
	goto aw
bM:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		w = aw
		x = av
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		w = aw
		x = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = aw
	x = av
	goto a
Y:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bi = gS
bN:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bO
	}
	gT = m.G5
	if B != gT {
		goto bP
	}
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dW != 0 {
		bi = dW
		goto bN
	}
	bj = 0
	C = bj
	D = bj
	E = bj
bQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	if d0 == 0 {
		goto bL
	}
	h = m.T0[d0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto bR
	}
	Fn8434(m)
	a = m.M
	goto aw
a5:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dw <= dx {
		dy = dx
		goto a6
	}
	w = dw
	x = 81
	goto a
a7:
	dz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[179])))
	bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[188])))
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bf, gB)
	a = m.M
	if Z == 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		j = Z
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA + 1
	j = Z
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+56))
	if dE == 0 {
		goto bT
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF != 0 {
		goto bU
	}
bT:
	gF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = m.G1
	gH = m.G26
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, gG+62991, b+32)
	a = m.M
	goto av
bS:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bV
	}
	gC = m.G8
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dB, gD)
	a = m.M
	if gE == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	dC = Fn8285(m, bf)
	a = m.M
	if dC == 0 {
		goto U
	}
	j = dC
	goto ay
bU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[189])))
	aa = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, f, gL)
	a = m.M
	if aa == 0 {
		goto av
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gN = m.G32
	if gM == gN {
		goto bW
	}
	N = 0
	dK = b + 148
	ab = j
	dL = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	g = Fn8271(m, ab, dK, dL)
	a = m.M
	if N == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dO {
		goto az
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dP
	if dP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	av = 81
	if g != 0 {
		goto bY
	}
	w = 0
	x = av
	goto a
bW:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dG + 1
bZ:
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dH {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dH + 1
b0:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto aB
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	N = bh
	dK = b + 144
	ab = bg
	dL = 2
	goto bX
bY:
	gO = m.G33
	if g == gO {
		goto aC
	}
	gP = m.G34
	if g == gP {
		goto aC
	}
	gQ = m.G5
	if g != gQ {
		goto b1
	}
aC:
	gR = m.G33
	dT = base.B2i32(g == gR)
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	if dT != 0 {
		goto Y
	}
	ae = 0
	v = e
	goto x
b1:
	aw = 0
	dS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dS < aw {
		goto bM
	}
	dT = dS
	goto b2
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dX + 1
b3:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dY + 1
b4:
	gU = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bk
	E = gU
	goto bQ
bR:
	gV = m.G33
	if h == gV {
		goto aE
	}
	gW = m.G34
	if h == gW {
		goto aE
	}
	gX = m.G5
	if h != gX {
		goto b5
	}
aE:
	gY = m.G33
	d5 = base.B2i32(h == gY)
	goto ax
b5:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d1 <= d2 {
		d5 = d2
		goto ax
	}
	az = d1
	aA = 84
	goto h
aF:
	az = 0
	aA = 85
	goto h
bK:
	d6 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[179])))
	bl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[190])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bl, g5)
	a = m.M
	if ac == 0 {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d7 {
		t = ac
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7 + 1
	t = ac
aG:
	g9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[191])))
	ha = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if eb == 0 {
		goto b7
	}
	hb = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, t, ea)
	a = m.M
	k = hb
b8:
	bm = 85
	if k != 0 {
		goto b9
	}
	bq = 0
	br = t
	aB = h
	bs = bm
	goto C
b6:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ca
	}
	g6 = m.G8
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d8, g7)
	a = m.M
	if g8 == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	d9 = Fn8285(m, bl)
	a = m.M
	if d9 == 0 {
		goto aF
	}
	t = d9
	goto aG
b7:
	hc = m.Env.PyObject_GetAttr(m, t, ea)
	a = m.M
	k = hc
	goto b8
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	P = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if P == 0 {
		az = k
		aA = bm
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ee + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G32
	if hd == he {
		goto cc
	}
	ad = k
	Q = 0
	ej = b + 148
	ek = -2147483646
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	ax = Fn8271(m, ad, ej, ek)
	a = m.M
	if Q == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto aI
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto aJ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	if ax != 0 {
		goto ce
	}
	az = 0
	aA = bm
	goto h
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ef {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef + 1
cf:
	eg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eg + 1
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aK
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	ad = bn
	Q = bo
	ej = b + 144
	ek = 3
	goto cd
ce:
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		ay = ax
		goto E
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		ay = ax
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = ax
	goto E
a8:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	bw = eD
	aE = v
	aF = ae
	aG = d
	bx = v
	goto S
}
func Fn10402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, C, b, D, l, n, p, E, F, d, g, G, H, I, h, q int32
	var c, J, r, K, s, L, i, N, O, P, t, u, Q, e, v, j int32
	var w, x, y, f, z, A, B, k int32
	var R int64
	_, _ = I, P
	o = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+98397, b)
	a = m.M
a:
	B = m.G1
	Fn10341(m, B+59101, 50, B+977)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	v = 0
	j = Fn10403(m, e, v)
	a = m.M
	if j == v {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = j
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = f
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	Q = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = Q
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if s == 0 {
		goto k
	}
	L = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = L
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	E = m.G1
	F = Fn10396(m, l3, l1+l2<<2, b+64, b+76, l2, l, E+59354)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 59354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, g+98397, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10325(m, e)
	a = m.M
	y = m.G1
	Fn10341(m, y+59101, 52, y+977)
	a = m.M
	f = 0
	goto d
}
func Fn11269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cq, fR, a6, cr, bE, cs, bF, ct, fS, fT, bG, cu, bH, cv int32
	var a7, fU, fV, fW, fX, fY, cw, bI, bJ, cx, fZ, cy, cz, bK, ag, ah int32
	var f0, f1, f2, f3, cA, j, cB, f4, bL, cC, f5, f6, a8, f7, bM, cD int32
	var cE, f8, f9, a9, ba, cF, cG, ga, gb, ay, bN, cH, gc, az, cI, gd int32
	var ge, bb, bc, cJ, gf, gg, cK, cL, cM, bd, gh, cN, cO, cP, be, bO int32
	var x, cQ, e, o, h, p, i, q, d, P, c, Q, f, r, g, s int32
	var v, t, gi, gj, cR, gk, bP, cS, bQ, cT, bR, cU, bS, cV, cW, gl int32
	var gm, gn, cX, cY, cZ, c0, gp, gq, ai, gr, bT, aA, bU, c1, bV, c2 int32
	var c3, c4, c5, aB, c6, bW, bX, bY, gs, gt, bZ, c7, c8, gu, c9, gv int32
	var gw, aC, da, bf, db, dc, gx, gy, dd, gz, de, df, gA, gB, gC, gD int32
	var dg, dh, gE, gF, di, gG, dj, gH, dk, gI, gJ, dl, dm, gK, gL, dn int32
	var gM, do, dp, dq, gN, dr, ds, gO, gP, dt, gQ, du, dv, gR, gS, dw int32
	var dx, gT, dy, gU, dz, gV, dA, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, L, b0, k, dB, dC, I, g6, g7, dD, g8, g9, ha, bg, b1, dE int32
	var dF, dG, dH, dI, aD, dJ, b2, b3, b4, hb, hc, b5, dK, hd, he, b6 int32
	var dL, hf, hg, b7, R, dM, dN, S, hh, b8, dO, hi, hj, dP, hk, dQ int32
	var dR, dS, dT, dU, w, N, hl, b9, dV, hm, hn, dW, ho, dX, ca, hp int32
	var dY, hq, aE, hr, hs, dZ, d0, d1, d2, ht, d3, d4, hu, hv, hw, hx int32
	var d5, hy, hz, hA, hB, hC, cb, T, hD, cc, d6, hE, hF, d7, hG, d8 int32
	var d9, ea, eb, ec, O, aj, ed, l, K, ee, ef, eg, eh, ei, ej, hH int32
	var hI, ak, cd, ek, el, em, hJ, hK, hL, hM, hN, hO, hP, hQ, en, eo int32
	var hR, al, J, ep, eq, hS, er, hT, hU, hV, hW, aF, ce, es, et, hX int32
	var eu, hY, hZ, h0, h1, h2, ev, h3, ew, h4, aG, ex, h5, ey, ez, h6 int32
	var h7, am, cf, eA, eB, eC, h8, h9, ia, ib, ic, id, ie, ig, eD, eE int32
	var ih, an, n, eF, eG, ii, eH, eI, ij, ik, il, im, eJ, in, eK, cg int32
	var eL, eM, eN, u, io, ip, aH, ch, eO, ci, eP, eQ, eR, eS, aI, eT int32
	var eU, cj, ck, cl, iq, ir, cm, eV, eW, is, eX, it, iu, aJ, eY, bh int32
	var eZ, e0, e1, e2, e3, e4, e5, bi, bj, bk, bl, iv, cn, e6, iw, ix int32
	var bm, e7, e8, iy, co, e9, iz, iA, bn, fa, fb, fc, fd, fe, ff, fg int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, fh, fi, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fj, fk, y, z int32
	var A, B, C, D, E, F, G, H, fl, aV, aW, af, aX, aY, aZ, by int32
	var a0, a1, a2, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, bz, fC, fD, bA, fE, fF, a3, bB, iB, iC, iD, bC, fG int32
	var fH, bD, fI, fJ, fK, a4, a5 int32
	var iE, iF, iG, fL, fM, iH, iI, fN, fO int64
	var fP, cp, iJ, iK, iL, iM, iN float64
	_, _, _, _ = fW, g4, hC, iD
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	iE = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	if l3 == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto j
	}
	if a6 == 0 {
		goto Q
	}
	cr = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto R
	case 2:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 15882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 26280
	fU = m.G26
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, a7+98397, b+32)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	fK = m.G1
	Fn10864(m, fK+15864, 1787, fK+1359)
	a = m.M
	a4 = 0
	a5 = b
l:
	m.G0 = a5 + 112
	return a4
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bC == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 15882
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 26280
	iB = m.G26
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, bB+98397, b+64)
	a = m.M
	goto j
aE:
	a3 = ag + 2
	goto e
aF:
	a3 = ag + 3
	goto e
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cB + 1
aG:
	f4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[196])))
	cC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cC {
		a8 = bL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cC + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[196])))
	a8 = f6
aH:
	f7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[197])))
	cD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cD <= 1073741823 {
		goto aI
	}
	a9 = bM
	ba = a8
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cF <= 1073741823 {
		goto aK
	}
	ay = a9
	bN = ba
aL:
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH <= 1073741823 {
		goto aM
	}
	bb = ay
	bc = ay
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G22
	if cJ == gf {
		goto aN
	}
	gg = m.G16
	if cJ != gg {
		goto aO
	}
aN:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		be = cK
		bO = cK
		x = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cL + 1
	cM = 0
	be = cM
	bO = cM
	x = j
T:
	cQ = 0
	o = bb
	p = cQ
	q = cQ
	P = a8
	Q = a9
	r = bN
	s = bc
	t = bO
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
b:
	if be != 0 {
		goto aP
	}
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gi != gj {
		goto aQ
	}
	if cR <= v {
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gk+v<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cS < 1073741824 {
		bR = bP
		cU = cS
		goto U
	}
	bS = bP
V:
	l = bS
	K = v + 1
aR:
	if h == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
aS:
	if i == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hH = m.G11
	hI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[198])))
	if ej != hH {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cd&1 == 0 {
		goto aU
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		J = ak
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek + 1
	J = ak
W:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	hS = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[199])))
	if l == er {
		goto Y
	}
	hT = m.G5
	if l == hT {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G15
	if hU != hV {
		goto aV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW != 1 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aF & 32
	es = int32(uint32(aF)>>2) & 7
	if es == 1 {
		goto aW
	}
	if es != 2 {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if aF&64 != 0 {
		goto aZ
	}
	et = 28
a0:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aG = hX
p:
	if aG != 48 {
		goto o
	}
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G11
	h7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[198])))
	if ez != h6 {
		goto a1
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf&1 == 0 {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		n = am
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
	n = am
Z:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aa
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ii = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[196])))
	if f == eH {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ij = m.G11
	if eI != ij {
		goto a3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ik&-6 != 10 {
		goto a4
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = base.B2i32(il == 1)
ac:
	if cg != 0 {
		goto ab
	}
a4:
	u = f
z:
	io = m.G5
	if c == io {
		goto ad
	}
	ip = m.G5
	if n == ip {
		goto ad
	}
	if n == c {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != ch {
		goto a5
	}
	aI = int32(uint32(aH) >> 3)
a6:
	if aI == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aI == 1 {
		goto a7
	}
	eT = aI << 2
	eU = 8
	cj = n + eT + eU
	ck = aI
	cl = c + eT + eU
a8:
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = iq - ir
	if uint32(ck) < 2 {
		aJ = cm
		goto ae
	}
	eV = -4
	if cm == 0 {
		cj = cj + eV
		ck = ck + -1
		cl = cl + eV
		goto a8
	}
	aJ = cm
ae:
	if aJ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aH&2 != 0 {
		goto a9
	}
	eY = aJ
ba:
	bh = eY
A:
	eZ = base.B2i32(0 < bh)
bb:
	if eZ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e0 + 1
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e3 + 1
bd:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	fc = n
	fd = d
	fe = n
	ff = u
	fg = u
be:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	o = fc
	p = l
	q = g
	P = fg
	Q = fe
	r = ff
	s = J
	t = K
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
	goto b
ag:
	cw = (2 - l2) & 3
	if cw == 0 {
		bK = l2
		goto bf
	}
	bI = l2
	bJ = b + 104 + l2<<2
	cx = cw
bg:
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fZ == 0 {
		a3 = bI
		goto e
	}
	cy = bI + 1
	cz = cx + -1
	if cz != 0 {
		bI = cy
		bJ = bJ + 4
		cx = cz
		goto bg
	}
	bK = cy
bf:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bK
	ah = b + 104 + bK<<2
bh:
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f0 == 0 {
		a3 = ag
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if f1 != 0 {
		goto bi
	}
	a3 = ag + 1
	goto e
aB:
	fX = m.G1
	fY = Fn11049(m, l3, cr, b+88, b+104, l2, a6, fX+15882)
	a = m.M
	if fY < 0 {
		goto j
	}
	goto ag
Q:
	if l2 != 2 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto m
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ct + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	fS = m.G1
	fT = Fn11049(m, l3, cr, b+88, b+104, l2, a6, fS+15882)
	a = m.M
	if fT < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ag
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cs {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cs + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	goto R
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if f2 == 0 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if f3 == 0 {
		goto aF
	}
	cA = ag + 4
	if cA != 2 {
		ag = cA
		ah = ah + 16
		goto bh
	}
	goto m
aI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cD + 1
	cE = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[196])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[197])))
	a9 = f9
	ba = f8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	cG = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[197])))
	gb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[196])))
	ay = ga
	bN = gb
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH + 1
	gc = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[197])))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(cI <= 1073741823) {
		bb = az
		bc = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cI + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[197])))
	bb = az
	bc = ge
	goto S
ah:
	if a2 == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto D
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fs {
		goto E
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ft
	if ft != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto F
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if bz == 0 {
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	bA = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if bA == 0 {
		a4 = aW
		a5 = af
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		a4 = aW
		a5 = af
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		a4 = aW
		a5 = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a4 = aW
	a5 = af
	goto l
a:
	fl = m.G1
	Fn10864(m, fl+15864, F, fl+1359)
	a = m.M
	aV = y
	aW = 0
	af = z
	aX = A
	aY = B
	aZ = C
	by = D
	a0 = E
	a1 = G
	a2 = H
	goto ah
f:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ac
	G = ad
	H = ae
	goto a
q:
	if aR == 0 {
		y = aK
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		goto a
	}
	U = aK
	V = aL
	W = aM
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto f
r:
	fh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fh {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fi
	if fi != 0 {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aK = ao
	aL = b
	aM = aq
	aN = ar
	aO = as
	aP = j
	aQ = at
	aR = au
	aS = av
	aT = aw
	aU = ax
	goto q
J:
	if bp == 0 {
		aK = bo
		aL = b
		aM = bq
		aN = br
		aO = bs
		aP = j
		aQ = bt
		aR = bu
		aS = bv
		aT = bw
		aU = bx
		goto q
	}
	ao = bo
	ap = bp
	aq = bq
	ar = br
	as = bs
	at = bt
	au = bu
	av = bv
	aw = bw
	ax = bx
	goto r
aO:
	bd = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bd != 0 {
		goto bn
	}
	cO = 0
bo:
	cP = 0
	bo = bb
	bp = bc
	bq = bN
	br = cP
	bs = cP
	bt = a9
	bu = cO
	bv = 1808
	bw = 0
	bx = a8
	goto J
bn:
	gh = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cN != 0 {
		be = cN
		bO = -1
		x = bd
		goto T
	}
	cO = bd
	goto bo
n:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ak
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	gp = m.G5
	gq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[198])))
	if c == gp {
		goto al
	}
	gr = m.G5
	if ai == gr {
		goto al
	}
	bT = 0
	if c == ai {
		O = j
		aj = bT
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aA != bU {
		goto bp
	}
	aB = int32(uint32(aA) >> 3)
bq:
	if aB == 0 {
		O = j
		aj = bT
		goto g
	}
	if aB == 1 {
		goto br
	}
	c6 = aB<<2 + 8
	bW = c + c6
	bX = aB
	bY = ai + c6
bs:
	gs = *(*int32)(unsafe.Add(a, uint32(bW)))
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gs - gt
	if uint32(bX) < 2 {
		aC = bZ
		goto am
	}
	c7 = -4
	if bZ == 0 {
		bW = bW + c7
		bX = bX + -1
		bY = bY + c7
		goto bs
	}
	aC = bZ
am:
	if aC == 0 {
		O = j
		aj = bT
		goto g
	}
	if aA&2 != 0 {
		goto bt
	}
	da = aC
bu:
	bf = da
K:
	db = base.B2i32(0 < bf)
bv:
	if db != 0 {
		goto bw
	}
	O = j
	aj = 0
g:
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ed {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ed + 1
bx:
	aV = e
	aW = O
	af = b
	aX = f
	aY = h
	aZ = i
	by = O
	a0 = c
	a1 = aj
	a2 = d
	goto ah
aP:
	cV = m.T0[be].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cV != 0 {
		l = cV
		K = v
		goto aR
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto n
	}
	gl = m.G37
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn10887(m, cW, gm)
	a = m.M
	if gn != 0 {
		goto by
	}
	bo = e
	bp = g
	bq = f
	br = h
	bs = i
	bt = c
	bu = x
	bv = 1808
	bw = 0
	bx = d
	goto J
U:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
	bS = bR
	goto V
aQ:
	if cR <= v {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x+16+v<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		bS = bQ
		goto V
	}
	bR = bQ
	cU = cT
	goto U
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1823
	G = 0
	H = d
	goto a
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aC = gv - gw
	goto am
al:
	c8 = 0
	gu = m.Env.PyObject_RichCompare(m, c, ai, int32(4))
	a = m.M
	c9 = Fn11078(m, gu)
	a = m.M
	if c8 <= c9 {
		db = c9
		goto bv
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1822
	G = c8
	H = d
	goto a
bp:
	c1 = 3
	bV = aA & c1
	c2 = bU & c1
	if !(uint32(bV) <= uint32(c2)) {
		bf = -1
		goto K
	}
	if !(uint32(c2) <= uint32(bV)) {
		bf = 1
		goto K
	}
	c3 = 3
	c4 = int32(uint32(aA) >> (uint(c3) % 32))
	c5 = (c4 - int32(uint32(bU)>>(uint(c3)%32))) * (1 - bV)
	if c5 != 0 {
		bf = c5
		goto K
	}
	aB = c4
	goto bq
bt:
	da = 0 - aC
	goto bu
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = m.G12
	if dc != gx {
		goto bz
	}
	gy = m.G5
	if c == gy {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dd) {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = gz * (1 - dd&3)
	if de != 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df < 1073741824 {
		b0 = df
		goto M
	}
	k = d
s:
	dB = 1826
	dC = m.Env.PyObject_Size(m, j)
	a = m.M
	if dC == -1 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if I == 0 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	g6 = m.G5
	if I != g6 {
		goto bD
	}
	g7 = m.G5
	if k != g7 {
		goto an
	}
	R = 1
d:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if R == 0 {
		w = j
		goto ap
	}
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S != 0 {
		goto bE
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1827
	G = k
	H = d
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	k = d
	goto s
c:
	if L == 0 {
		goto L
	}
	k = L
	goto s
bz:
	gK = m.G11
	if dc != gK {
		goto bF
	}
	gL = m.G5
	if c == gL {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dn) {
		goto bG
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = gM * (1 - dn&3)
	if do != 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		L = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
	L = c
	goto c
bA:
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+48))
	if dg == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto t
	}
	gE = m.G43
	gF = m.G5
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, gF)
	a = m.M
	if gE != di {
		L = di
		goto c
	}
	gG = m.G43
	dj = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < dj {
		goto t
	}
	gH = m.G43
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	if dk != 0 {
		goto t
	}
	gI = m.G43
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
t:
	gJ = m.G1
	dl = 0
	dm = m.G5
	Fn11088(m, d, dm, gJ+98311, dl)
	a = m.M
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = dm
	F = 1823
	G = dl
	H = d
	goto a
O:
	iJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(cp, iJ))
	a = m.M
	L = gB
	goto c
bC:
	cp = base.F64_convert_i32_s(de)
	goto O
bB:
	fP = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(fP, float64(-1)) != 0 {
		cp = fP
		goto O
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		cp = float64(-1)
		goto O
	}
	goto L
bF:
	g5 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	L = g5
	goto c
N:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dw == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto u
	}
	gT = m.G43
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gT != dy {
		L = dy
		goto c
	}
	gU = m.G43
	dz = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dz {
		goto u
	}
	gV = m.G43
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dA
	if dA != 0 {
		goto u
	}
	gW = m.G43
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+98797, b+16)
	a = m.M
	goto L
aq:
	gQ = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if du == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto N
	}
	gR = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	L = gR
	goto c
bG:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gP&1 == 0 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt < 1073741824 {
		b0 = dt
		goto M
	}
	k = d
	goto s
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dq) {
		goto aq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = gN * (1 - dq&3)
	if dr != 0 {
		goto bI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ds {
		k = d
		goto s
	}
	b0 = ds
	goto M
bI:
	gO = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	L = gO
	goto c
P:
	R = base.B2i32(b7 == 0)
	goto d
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b7 = hf - hg
	goto P
ar:
	dL = 0
	if dL <= b6 {
		R = b6
		goto d
	}
	bo = e
	bp = I
	bq = f
	br = h
	bs = i
	bt = c
	bu = dL
	bv = 1826
	bw = k
	bx = d
	goto J
an:
	hd = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	he = Fn11078(m, hd)
	a = m.M
	b6 = he
	goto ar
bD:
	if k == I {
		R = 1
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g8 = m.G12
	if dD == g8 {
		g9 = Fn11110(m, k, I)
		a = m.M
		b6 = g9
		goto ar
	}
	ha = m.G11
	if dD != ha {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bg != b1 {
		goto bK
	}
	aD = int32(uint32(bg) >> 3)
bL:
	if aD == 0 {
		R = 1
		goto d
	}
	if aD == 1 {
		goto bJ
	}
	dJ = aD<<2 + 8
	b2 = aD
	b3 = k + dJ
	b4 = I + dJ
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b3)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = hb - hc
	if uint32(b2) < 2 {
		b7 = b5
		goto P
	}
	dK = -4
	if b5 == 0 {
		b2 = b2 + -1
		b3 = b3 + dK
		b4 = b4 + dK
		goto bM
	}
	b7 = b5
	goto P
bK:
	dE = 3
	dF = bg & dE
	if dF != b1&dE {
		R = 0
		goto d
	}
	dG = 0
	dH = 3
	dI = int32(uint32(bg) >> (uint(dH) % 32))
	if base.B2i32(dI-int32(uint32(b1)>>(uint(dH)%32)) != dG)&base.B2i32(dF != 1) != 0 {
		R = dG
		goto d
	}
	aD = dI
	goto bL
ap:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N != 0 {
		goto bN
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1828
	G = k
	H = d
	goto a
bE:
	hh = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[200])))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		dP = b8
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dO + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[200])))
	dP = hj
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dP
	dQ = m.Env.PyNumber_InPlaceAdd(m, j, S)
	a = m.M
	if dQ == 0 {
		ao = e
		ap = S
		aq = f
		ar = h
		as = i
		at = c
		au = 0
		av = 1827
		aw = k
		ax = d
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	w = dQ
	goto ap
bN:
	hl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[200])))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dV {
		dW = b9
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV + 1
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[200])))
	dW = hn
bP:
	ho = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if ca == 0 {
		goto au
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if hp == 0 {
		goto au
	}
	dY = 1828
	hq = m.G5
	aE = m.Env.PySlice_New(m, d, k, hq)
	a = m.M
	if aE == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, w, aE, N)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if hs < 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[197])))
	if d == d3 {
		goto bQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hu = m.G11
	if d4 != hu {
		goto bR
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = hv & 1
ax:
	if cb == 0 {
		O = w
		aj = k
		goto g
	}
bQ:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto bS
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1831
	G = k
	H = d
	goto a
au:
	hy = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G26
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+9702, b)
	a = m.M
	U = e
	V = b
	W = f
	X = h
	Y = i
	Z = w
	aa = c
	ab = N
	ac = 1828
	ad = k
	ae = d
	goto f
bR:
	hw = m.G12
	if d4 == hw {
		iK = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cb = base.F64_eq(iK, float64(0))
		goto ax
	}
	hx = m.Env.PyObject_RichCompare(m, d, d3, int32(2))
	a = m.M
	d5 = Fn11078(m, hx)
	a = m.M
	if 0 <= d5 {
		cb = d5
		goto ax
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1830
	G = k
	H = d
	goto a
bS:
	hD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[200])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d6 {
		d7 = cc
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d6 + 1
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[200])))
	d7 = hF
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(hG))) = d7
	d8 = m.Env.PyNumber_Add(m, T, w)
	a = m.M
	if d8 == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = T
		ac = 1831
		ad = k
		ae = d
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	O = d8
	aj = k
	goto g
h:
	if al != 0 {
		J = al
		goto W
	}
	ao = e
	ap = g
	aq = f
	ar = l
	as = g
	at = c
	au = x
	av = 1808
	aw = 0
	ax = d
	goto r
bU:
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if el != 0 {
		goto bV
	}
	eo = en
bW:
	hR = m.Env.PyLong_FromLong(m, eo+1)
	a = m.M
	al = hR
	goto h
aT:
	hO = m.G12
	if ej != hO {
		goto bX
	}
	iL = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	al = hP
	goto h
aU:
	el = cd & 2
	em = int32(uint32(cd) >> 3)
	if em == 1 {
		goto bU
	}
	if em != 2 {
		goto bY
	}
	iF = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fL = iF<<30 | iG
	if el != 0 {
		goto bZ
	}
	fM = fL
b0:
	hJ = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	al = hJ
	goto h
bY:
	hK = m.G11
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	al = hN
	goto h
bZ:
	fM = 0 - fL
	goto b0
bX:
	hQ = m.Env.PyNumber_Add(m, g, ak)
	a = m.M
	al = hQ
	goto h
bV:
	eo = 0 - en
	goto bW
o:
	iv = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[197])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		bm = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[197])))
	bm = ix
b1:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	iy = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[196])))
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		bn = co
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[196])))
	bn = iA
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fc = bm
	fd = f
	fe = c
	ff = bn
	fg = d
	goto be
v:
	ao = bi
	ap = J
	aq = bj
	ar = l
	as = g
	at = c
	au = x
	av = bk
	aw = bl
	ax = d
	goto r
aV:
	ex = 0
	h5 = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn11078(m, h5)
	a = m.M
	if ex <= ey {
		goto b3
	}
	bi = e
	bj = f
	bk = 1809
	bl = ex
	goto v
aX:
	if ce == 0 {
		goto b4
	}
	if aF&64 != 0 {
		goto b5
	}
	ev = 28
b6:
	ew = l + ev
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = h4
	goto p
aY:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	aG = h2
	goto p
aW:
	if ce == 0 {
		goto b8
	}
	if aF&64 != 0 {
		goto b9
	}
	eu = 28
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aG = hY
	goto p
aZ:
	et = 20
	goto a0
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	aG = h0
	goto p
b9:
	eu = 20
	goto ca
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = h3
	goto b7
b5:
	ev = 20
	goto b6
b3:
	if ey == 0 {
		goto o
	}
	goto Y
i:
	if an != 0 {
		n = an
		goto Z
	}
	bi = e
	bj = f
	bk = 1810
	bl = 0
	goto v
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eB != 0 {
		goto cc
	}
	eE = eD
cd:
	ih = m.Env.PyLong_FromLong(m, eE+1)
	a = m.M
	an = ih
	goto i
a1:
	id = m.G12
	if ez != id {
		goto ce
	}
	iM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(iM, float64(1)))
	a = m.M
	an = ie
	goto i
a2:
	eB = cf & 2
	eC = int32(uint32(cf) >> 3)
	if eC == 1 {
		goto cb
	}
	if eC != 2 {
		goto cf
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fN = iH<<30 | iI
	if eB != 0 {
		goto cg
	}
	fO = fN
ch:
	h8 = m.Env.PyLong_FromLongLong(m, fO+1)
	a = m.M
	an = h8
	goto i
cf:
	h9 = m.G11
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	an = ic
	goto i
cg:
	fO = 0 - fN
	goto ch
ce:
	ig = m.Env.PyNumber_InPlaceAdd(m, e, am)
	a = m.M
	an = ig
	goto i
cc:
	eE = 0 - eD
	goto cd
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		u = g
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		u = g
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto z
a3:
	im = m.G12
	if eI == im {
		iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cg = base.F64_eq(iN, float64(-1))
		goto ac
	}
	eJ = 0
	in = m.Env.PyObject_RichCompare(m, f, eH, int32(2))
	a = m.M
	eK = Fn11078(m, in)
	a = m.M
	if eJ <= eK {
		cg = eK
		goto ac
	}
	bi = n
	bj = f
	bk = 1811
	bl = eJ
	goto v
a7:
	it = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = it - iu
	goto ae
ad:
	eW = 0
	is = m.Env.PyObject_RichCompare(m, n, c, int32(4))
	a = m.M
	eX = Fn11078(m, is)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bb
	}
	bi = n
	bj = u
	bk = 1814
	bl = eW
	goto v
a5:
	eO = 3
	ci = aH & eO
	eP = ch & eO
	if !(uint32(ci) <= uint32(eP)) {
		bh = -1
		goto A
	}
	if !(uint32(eP) <= uint32(ci)) {
		bh = 1
		goto A
	}
	eQ = 3
	eR = int32(uint32(aH) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(ch)>>(uint(eQ)%32))) * (1 - ci)
	if eS != 0 {
		bh = eS
		goto A
	}
	aI = eR
	goto a6
a9:
	eY = 0 - aJ
	goto ba
}
func Fn11764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, cL, gr, bP, bQ, cM, bR, cN, gs, gt, cO, gu, cP, gv, cQ int32
	var bS, gw, bk, gx, gy, gz, bl, cR, cS, bm, cT, bT, bU, cU, gA, cV int32
	var gB, cW, W, l, cX, cY, gC, bV, gD, aP, cZ, aJ, gE, c0, c1, c2 int32
	var gF, gG, gH, bn, c3, c4, c5, c6, gI, gJ, gK, c7, af, gL, gM, bW int32
	var bX, c8, c9, da, db, aK, aQ, dc, dd, de, i, df, dg, dh, di, aR int32
	var gN, gO, gP, dj, gQ, dk, dl, dm, gR, aS, gS, gT, gU, gV, dn, do int32
	var dp, dq, bY, dr, ds, bZ, dt, du, dv, dw, gW, ag, dx, dy, dz, dA int32
	var gX, gY, gZ, g0, j, dB, dC, g1, dD, dE, dF, g2, aT, g3, g4, g5 int32
	var g6, dG, dH, dI, dJ, b0, dK, dL, b1, dM, dN, dO, dP, g7, ah, dQ int32
	var dR, dS, dT, g8, g9, ha, hb, c, aL, dU, dV, hc, hd, he, hf, dW int32
	var dX, dY, bo, dZ, d0, hg, b2, d1, hh, hi, d2, aU, d3, p, d4, hj int32
	var d5, hk, hl, hm, hn, aV, b3, d6, d7, ho, d8, hp, hq, hr, hs, ht int32
	var d9, hu, ea, hv, aW, hw, eb, aX, ec, ed, ee, an, hx, hy, q, ef int32
	var eg, aY, eh, ei, b4, hz, aZ, ej, a0, ek, el, hA, bp, em, en, eo int32
	var ep, eq, hB, b5, er, hC, hD, es, ai, g, f, hE, b6, et, hF, hG int32
	var k, b7, d, eu, hH, b8, hI, a1, ev, ew, hJ, hK, hL, ex, aj, hM int32
	var hN, b9, ca, ey, ez, eA, eB, eC, a2, eD, aM, J, eE, eF, eG, eH int32
	var eI, hO, hP, eJ, eK, eL, eM, eN, bq, hQ, eO, hR, cb, br, bs, bt int32
	var eP, bu, h, a3, K, e, ak, hS, hT, eQ, hU, cc, eR, cd, eS, ce int32
	var eT, cf, eU, eV, hV, hW, hX, eW, eX, o, bv, eY, eZ, hY, hZ, h0 int32
	var h1, e0, e1, e2, az, h2, e3, e4, e5, e6, e7, e8, e9, fa, h3, cg int32
	var fb, h4, h5, bw, fc, fd, fe, ff, ao, fg, ch, h6, fh, fi, a4, h7 int32
	var al, fj, fk, fl, fm, fn, bx, fo, h8, h9, fp, fq, fr, y, r, n int32
	var ia, ib, ic, id, fs, ie, ig, ih, ii, ij, ft, fu, by, fv, ik, il int32
	var im, fw, in, io, aN, fx, fy, fz, aO, fA, fB, fC, fD, bz, fE, fF int32
	var fG, fH, ci, bA, fI, fJ, cj, ap, fK, ck, ip, fL, a5, iq, bB, fM int32
	var fN, fO, fP, fQ, fR, ir, is, it, iu, iv, iw, ix, iy, iz, iA, fS int32
	var fT, cl, cm, cn, a6, fU, L, N, O, P, Q, R, S, T, U, V int32
	var co, fV, fW, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, A, B int32
	var C, D, E, F, G, H, I, fX, fY, aq, ar, as, at, au, av, aw int32
	var ax, ay, fZ, f0, X, Y, Z, aa, ab, ac, ad, ae, f1, cp, bh, s int32
	var t, u, v, w, x, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var f2, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, f3, f4, aA, aB, aC, am, aD, aE, aF, aG int32
	var aH, aI, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bN, gl, gm, bO, gn, gp, bi, bj int32
	var iB int64
	_, _, _, _, _, _ = gz, gE, gH, ij, iv, iA
	gq = m.G0
	b = gq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr
	iB = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iB
	if l3 == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto p
	}
	if bP == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 40888
	gE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aQ
	}
	c0 = aJ + 7019
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 1 {
		goto aS
	}
	c1 = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	if l2 < 1 {
		goto aU
	}
	c2 = aJ + 26280
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	gF = m.G26
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aJ+98397, b)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	c5 = m.G1
	Fn11639(m, c5+40881, 137, c5+3007)
	a = m.M
	bi = b
	bj = 0
h:
	m.G0 = bi + 128
	return bj
i:
	if aH == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aE == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aB == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(am)+120))
	if bN == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(am)+124))
	if bO == 0 {
		bi = am
		bj = aD
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gn {
		bi = am
		bj = aD
		goto h
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gp
	if gp != 0 {
		bi = am
		bj = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bi = am
	bj = aD
	goto h
L:
	f3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f3 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f4
	if f4 != 0 {
		aA = bC
		aB = bD
		aC = bE
		am = bF
		aD = bG
		aE = bH
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aA = bC
	aB = bD
	aC = bE
	am = bF
	aD = bG
	aE = bH
	aF = bJ
	aG = bK
	aH = bL
	aI = bM
	goto i
M:
	if cG == 0 {
		aA = cB
		aB = cC
		aC = cD
		am = b
		aD = cE
		aE = cF
		aF = cH
		aG = cI
		aH = cJ
		aI = cK
		goto i
	}
	bC = cB
	bD = cC
	bE = cD
	bF = b
	bG = cE
	bH = cF
	bI = cG
	bJ = cH
	bK = cI
	bL = cJ
	bM = cK
	goto L
A:
	f2 = m.G1
	Fn11639(m, f2+40881, cy, f2+3007)
	a = m.M
	cB = cr
	cC = cs
	cD = ct
	cE = 0
	cF = cu
	cG = cv
	cH = cw
	cI = cx
	cJ = cz
	cK = cA
	goto M
a:
	cq = 0
	cr = cq
	cs = l
	ct = s
	cu = t
	cv = u
	cw = cq
	cx = v
	cy = w
	cz = x
	cA = cq
	goto A
N:
	bh = 0
	s = bh
	t = bh
	u = bh
	v = bh
	w = 138
	x = bh
	goto a
B:
	gL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gM = m.G32
	if gL == gM {
		goto aW
	}
	aK = 0
	aQ = af
	dc = b + 108
	dd = -2147483648
aX:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	i = Fn11643(m, aQ, dc, dd)
	a = m.M
	if aK == de {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	if i != 0 {
		goto aY
	}
	aR = 0
	s = aR
	t = aR
	u = aR
	v = aR
	w = 138
	x = aR
	goto a
aZ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto a0
	}
	gI = m.G8
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, c6, gJ)
	a = m.M
	if gK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	c7 = Fn11659(m, bV)
	a = m.M
	if c7 == 0 {
		goto N
	}
	af = c7
	goto B
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
a1:
	cY = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[203])))
	bV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[204])))
	gD = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bV, gD)
	a = m.M
	if aP == 0 {
		goto aZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		af = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
	af = aP
	goto B
I:
	switch l2 + -1 {
	case 0:
		bT = 0
		goto P
	case 1:
		goto a2
	default:
		goto aP
	}
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
J:
	gs = m.G1
	gt = Fn11735(m, l3, l1+l2<<2, b+104, b+120, l2, bP, gs+40888)
	a = m.M
	if gt < 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cO != 0 {
		bS = cO
		goto a3
	}
	gu = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < cP {
		goto a4
	}
	gv = m.G34
	*(*int32)(unsafe.Add(a, uint32(gv))) = cP + 1
a4:
	cQ = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	bS = cQ
a3:
	if l2 != 0 {
		W = bS
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		W = bS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 40888
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 99017
	gx = m.G26
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, bk+98397, b+80)
	a = m.M
	goto p
K:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	goto J
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cM + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	goto K
P:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cU + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if bT != 0 {
		W = bT
		goto j
	}
	gA = m.G34
	cV = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cV {
		goto a8
	}
	gB = m.G34
	*(*int32)(unsafe.Add(a, uint32(gB))) = cV + 1
a8:
	cW = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	W = cW
	goto j
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bT = bm
	goto P
aQ:
	c0 = aJ + 7679
	goto aR
aS:
	c1 = 1
	goto aT
aU:
	c2 = aJ + 99017
	goto aV
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c8 + 1
ba:
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bb:
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	aK = bX
	aQ = bW
	dc = b + 104
	dd = 1
	goto aX
aY:
	gN = m.G5
	gO = m.G34
	gP = m.G33
	dj = base.B2i32(W == gP) | (base.B2i32(W == gO) | base.B2i32(W == gN))
	if dj != 1 {
		goto bc
	}
	gQ = m.G33
	dm = base.B2i32(W == gQ)
bd:
	if dm == 0 {
		goto R
	}
	gR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[205])))
	gS = m.G33
	if aS == gS {
		goto S
	}
	gT = m.G34
	if aS == gT {
		goto S
	}
	gU = m.G5
	if aS != gU {
		goto be
	}
S:
	gV = m.G33
	dp = base.B2i32(aS == gV)
bf:
	if dp == 0 {
		goto R
	}
	dq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[205])))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dr {
		ag = bY
		goto T
	}
	du = bY
	dv = dr
	dw = dq + 997984
bg:
	*(*int32)(unsafe.Add(a, uint32(du))) = dv + 1
	gW = *(*int32)(unsafe.Add(a, uint32(dw)))
	ag = gW
T:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+52))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dz == 0 {
		goto U
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if dA == 0 {
		goto U
	}
	gX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, i, ag)
	a = m.M
	j = gX
V:
	if j != 0 {
		goto bh
	}
	cl = ag
	cm = 0
	cn = 139
bi:
	a6 = 0
	if cl != 0 {
		L = a6
		N = l
		O = cl
		P = a6
		Q = cm
		R = cn
		S = 0
		T = a6
		U = a6
		V = a6
		goto d
	}
	fU = 0
	s = fU
	t = fU
	u = i
	v = cm
	w = cn
	x = j
	goto a
W:
	cp = 0
	s = cp
	t = cp
	u = i
	v = cp
	w = 139
	x = f1
	goto a
bc:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dl < dk {
		f1 = dk
		goto W
	}
	dm = dl
	goto bd
R:
	ds = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[206])))
	dt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dt {
		ag = bZ
		goto T
	}
	du = bZ
	dv = dt
	dw = ds + 999100
	goto bg
be:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if do < dn {
		f1 = dn
		goto W
	}
	dp = do
	goto bf
U:
	if dy == 0 {
		goto bj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	if gY != 0 {
		gZ = Fn11765(m, i, ag)
		a = m.M
		j = gZ
		goto V
	}
bj:
	g0 = Fn11766(m, i, ag)
	a = m.M
	j = g0
	goto V
c:
	cr = X
	cs = Y
	ct = ae
	cu = ac
	cv = i
	cw = Z
	cx = aa
	cy = ab
	cz = j
	cA = ad
	goto A
e:
	if as == 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fZ {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f0
	if f0 != 0 {
		X = aq
		Y = ar
		Z = at
		aa = au
		ab = av
		ac = aw
		ad = ax
		ae = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = aq
	Y = ar
	Z = at
	aa = au
	ab = av
	ac = aw
	ad = ax
	ae = ay
	goto c
b:
	fX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fX {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fY
	if fY != 0 {
		aq = z
		ar = A
		as = B
		at = C
		au = D
		av = E
		aw = F
		ax = G
		ay = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aq = z
	ar = A
	as = B
	at = C
	au = D
	av = E
	aw = F
	ax = G
	ay = H
	goto e
k:
	if bg == 0 {
		aq = a7
		ar = a8
		as = a9
		at = ba
		au = bb
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto e
	}
	z = a7
	A = a8
	B = a9
	C = ba
	D = bb
	E = bc
	F = bd
	G = be
	H = bf
	I = bg
	goto b
d:
	co = 0
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		a7 = L
		a8 = N
		a9 = co
		ba = P
		bb = Q
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a7 = L
	a8 = N
	a9 = co
	ba = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	goto k
bh:
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if dj == 0 {
		goto bk
	}
	g1 = m.G33
	dF = base.B2i32(W == g1)
bl:
	if dF == 0 {
		goto Y
	}
	g2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[207])))
	g3 = m.G33
	if aT == g3 {
		goto Z
	}
	g4 = m.G34
	if aT == g4 {
		goto Z
	}
	g5 = m.G5
	if aT != g5 {
		goto bm
	}
Z:
	g6 = m.G33
	dI = base.B2i32(aT == g6)
bn:
	if dI == 0 {
		goto Y
	}
	dJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[207])))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= dK {
		ah = b0
		goto aa
	}
	dN = dJ + 997980
	dO = dK
	dP = b0
bo:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	ah = g7
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	if dS == 0 {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto ab
	}
	g8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = g8
ac:
	if c != 0 {
		goto bp
	}
	aL = 0
	aq = aL
	ar = l
	as = ah
	at = aL
	au = aL
	av = 140
	aw = aL
	ax = aL
	ay = aL
	goto e
ad:
	fT = 0
	s = fT
	t = fT
	u = i
	v = fS
	w = 140
	x = j
	goto a
bk:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dE < dD {
		fS = dD
		goto ad
	}
	dF = dE
	goto bl
Y:
	dL = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[208])))
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dM {
		ah = b1
		goto aa
	}
	dN = dL + 997116
	dO = dM
	dP = b1
	goto bo
bm:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if dH < dG {
		fS = dG
		goto ad
	}
	dI = dH
	goto bn
ab:
	if dR == 0 {
		goto bq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if g9 != 0 {
		ha = Fn11765(m, i, ah)
		a = m.M
		c = ha
		goto ac
	}
bq:
	hb = Fn11766(m, i, ah)
	a = m.M
	c = hb
	goto ac
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	hc = m.G33
	if c == hc {
		goto af
	}
	hd = m.G34
	if c == hd {
		goto af
	}
	he = m.G5
	if c != he {
		goto br
	}
af:
	hf = m.G33
	dY = base.B2i32(c == hf)
bs:
	if dY != 0 {
		goto bt
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto bu
	}
	dZ = 0
	s = dZ
	t = dZ
	u = i
	v = c
	w = 142
	x = j
	goto a
br:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dW <= dX {
		dY = dX
		goto bs
	}
	s = 0
	t = dW
	u = i
	v = c
	w = 141
	x = j
	goto a
bt:
	d3 = 1
	p = Fn11767(m, l, -1, d3)
	a = m.M
	if p != 0 {
		goto bv
	}
	d4 = 0
	s = d4
	t = d4
	u = i
	v = c
	w = 143
	x = j
	goto a
bu:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = l
	hg = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[209])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d1 {
		d2 = b2
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[209])))
	d2 = hi
bx:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = d2
	aU = 0
	bC = aU
	bD = l
	bE = aU
	bF = b
	bG = bo
	bH = aU
	bI = i
	bJ = aU
	bK = c
	bL = j
	bM = aU
	goto L
bv:
	hj = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[210])))
	if p == d5 {
		aX = d3
		goto l
	}
	hk = m.G5
	if p == hk {
		aX = 0
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hm = m.G15
	if hl != hm {
		goto by
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hn != 1 {
		goto bz
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b3 = aV & 32
	d6 = int32(uint32(aV)>>2) & 7
	if d6 == 1 {
		goto bA
	}
	if d6 != 2 {
		goto bB
	}
	if b3 == 0 {
		goto bC
	}
	if aV&64 != 0 {
		goto bD
	}
	d7 = 28
bE:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(p+d7))))
	aW = ho
m:
	if aW == 32 {
		aX = 1
		goto l
	}
bz:
	aX = 0
l:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if aX == 0 {
		goto bF
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ee + 1
bG:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	q = m.Env.PyObject_VectorcallMethod(m, hy, b+104, int32(-2147483647), an)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	if q != 0 {
		goto bH
	}
	s = an
	t = 0
	u = i
	v = c
	w = 144
	x = j
	goto a
by:
	hw = m.Env.PyObject_RichCompare(m, p, d5, int32(2))
	a = m.M
	eb = Fn11752(m, hw)
	a = m.M
	if 0 <= eb {
		aX = eb
		goto l
	}
	cl = p
	cm = c
	cn = 143
	goto bi
bB:
	if b3 == 0 {
		goto bI
	}
	if aV&64 != 0 {
		goto bJ
	}
	d9 = 28
bK:
	ea = p + d9
bL:
	hv = *(*int32)(unsafe.Add(a, uint32(ea)))
	aW = hv
	goto m
bC:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	aW = ht
	goto m
bA:
	if b3 == 0 {
		goto bM
	}
	if aV&64 != 0 {
		goto bN
	}
	d8 = 28
bO:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(p+d8))))
	aW = hp
	goto m
bD:
	d7 = 20
	goto bE
bM:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	aW = hr
	goto m
bN:
	d8 = 20
	goto bO
bI:
	hu = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ea = hu
	goto bL
bJ:
	d9 = 20
	goto bK
ai:
	X = b7
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
aj:
	iw = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = m.G1
	iy = m.G26
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, ix+62991, b+64)
	a = m.M
	s = an
	t = q
	u = i
	v = c
	w = aY
	x = j
	goto a
n:
	hE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[212])))
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < et {
		k = b6
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = et + 1
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[212])))
	k = hG
bP:
	b7 = 0
	d = m.Env.PyList_New(m, b7)
	a = m.M
	if d != 0 {
		goto bQ
	}
	cr = b7
	cs = ai
	ct = f
	cu = g
	cv = i
	cw = 0
	cx = c
	cy = 150
	cz = j
	cA = k
	goto A
bF:
	hB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[212])))
	er = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < er {
		es = b5
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = er + 1
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[212])))
	es = hD
bR:
	ai = l
	g = 0
	f = es
	goto n
bH:
	aY = 145
	eh = m.Env.PyObject_Size(m, q)
	a = m.M
	if eh == -1 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ei)+56))
	if b4 == 0 {
		goto aj
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if hz == 0 {
		goto aj
	}
	aZ = m.Env.PyLong_FromSsize_t(m, eh)
	a = m.M
	if aZ == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	ej = m.G5
	a0 = m.Env.PySlice_New(m, aZ, ej, ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ek {
		goto ak
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = el
	if el != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	if a0 == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	bp = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l, a0)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < em {
		goto al
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = en
	if en != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if bp == 0 {
		s = an
		t = q
		u = i
		v = c
		w = aY
		x = j
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eo + 1
bS:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(ep <= 1073741823) {
		ai = q
		g = q
		f = bp
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	if eq != 0 {
		ai = q
		g = q
		f = bp
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = q
	g = q
	f = bp
	goto n
bQ:
	eu = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[203])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[213])))
	hI = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, hH, b8, hI)
	a = m.M
	if a1 == 0 {
		goto bT
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ev {
		aj = a1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ev + 1
	aj = a1
am:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hN = m.G32
	if hM == hN {
		goto bU
	}
	eC = -2147483647
	a2 = aj
	eD = b + 108
	aM = 0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	J = Fn11643(m, a2, eD, eC)
	a = m.M
	if aM == 0 {
		goto D
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto D
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	eG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	if J != 0 {
		goto bW
	}
	X = 0
	Y = ai
	Z = d
	aa = c
	ab = 151
	ac = g
	ad = k
	ae = f
	goto c
bT:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	hJ = m.G8
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ew, hK)
	a = m.M
	if hL == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn11659(m, b8)
	a = m.M
	if ex == 0 {
		goto ai
	}
	aj = ex
	goto am
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey + 1
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ez {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ez + 1
bZ:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	eC = 2
	a2 = b9
	eD = b + 104
	aM = ca
	goto bV
bW:
	eI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hO = m.G22
	if eI == hO {
		goto b0
	}
	hP = m.G16
	if eI != hP {
		goto b1
	}
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if eJ <= 1073741823 {
		goto b2
	}
	bu = 0
	h = J
	a3 = 0
E:
	K = 0
	e = ai
	ak = bu
F:
	if a3 != 0 {
		goto b3
	}
	hS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hT = m.G22
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hS != hT {
		goto b4
	}
	if eQ <= ak {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(hU+ak<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eR < 1073741824 {
		ce = cc
		eT = eR
		goto ap
	}
	cf = cc
aq:
	o = cf
	bv = ak + 1
b5:
	if K == 0 {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	hY = m.G33
	if e == hY {
		goto ar
	}
	hZ = m.G34
	if e == hZ {
		goto ar
	}
	h0 = m.G5
	if e != h0 {
		goto b6
	}
ar:
	h1 = m.G33
	e2 = base.B2i32(e == h1)
b7:
	if e2 == 0 {
		goto as
	}
	az = Fn11767(m, e, -1, 1)
	a = m.M
	if az != 0 {
		goto b8
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
at:
	if 1073741823 < cb {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	eP = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eP
	if eP != 0 {
		bu = br
		h = bs
		a3 = bt
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = br
	h = bs
	a3 = bt
	goto E
b1:
	eM = 151
	eN = 0
	bq = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if bq != 0 {
		goto b9
	}
	L = eN
	N = ai
	O = J
	P = d
	Q = c
	R = eM
	S = g
	T = k
	U = f
	V = 0
	goto d
b2:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	eL = 0
	cb = eK
	br = eL
	bs = J
	bt = eL
	goto at
b9:
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	if eO == 0 {
		L = eN
		N = ai
		O = J
		P = d
		Q = c
		R = eM
		S = g
		T = k
		U = f
		V = bq
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hR
	br = -1
	bs = bq
	bt = eO
	goto at
ca:
	ir = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	is = m.G1
	it = m.G26
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, is+62991, b+48)
	a = m.M
	z = o
	A = e
	B = ap
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
au:
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	cj = 158
	ap = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ap != 0 {
		goto cb
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = cj
	F = g
	G = k
	H = f
	I = h
	goto b
aw:
	if ft == 0 {
		goto ax
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fu <= by {
		goto ay
	}
	if by <= fu>>1 {
		goto ay
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fv + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ik+by<<2))) = n
ax:
	im = m.Env.PyList_Reverse(m, d)
	a = m.M
	if im != -1 {
		goto cd
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 161
	ac = g
	ad = r
	ae = f
	goto c
az:
	ie = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ie
	ig = m.G1
	ih = m.G26
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+62991, b+32)
	a = m.M
	L = o
	N = e
	O = ao
	P = d
	Q = c
	R = 157
	S = g
	T = k
	U = f
	V = h
	goto d
ce:
	L = o
	N = e
	O = az
	P = d
	Q = c
	R = 152
	S = g
	T = k
	U = f
	V = h
	goto d
f:
	ia = m.G33
	if n == ia {
		goto aA
	}
	ib = m.G34
	if n == ib {
		goto aA
	}
	ic = m.G5
	if n != ic {
		goto cf
	}
aA:
	id = m.G33
	ft = base.B2i32(n == id)
	goto aw
aB:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = fp
	r = fq
	n = fr
	goto f
o:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if eW <= 1073741823 {
		goto cg
	}
	y = K
	r = k
	n = e
	goto f
b3:
	eU = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eU != 0 {
		o = eU
		bv = ak
		goto b5
	}
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto o
	}
	hV = m.G37
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = Fn11660(m, eV, hW)
	a = m.M
	if hX != 0 {
		goto ch
	}
	z = K
	A = e
	B = 0
	C = d
	D = c
	E = 151
	F = g
	G = k
	H = f
	I = h
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eT + 1
	cf = ce
	goto aq
b4:
	if eQ <= ak {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+16+ak<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eS {
		cf = cd
		goto aq
	}
	ce = cd
	eT = eS
	goto ap
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cg:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		y = K
		r = k
		n = e
		goto f
	}
	fp = K
	fq = k
	fr = e
	goto aB
b6:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto b7
	}
	z = o
	A = e
	B = e0
	C = d
	D = c
	E = 152
	F = g
	G = k
	H = f
	I = h
	goto b
ci:
	ao = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if ao != 0 {
		goto cj
	}
	z = o
	A = e
	B = 0
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
as:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e8 + 1
ck:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	h3 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[212])))
	fb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fb {
		bw = cg
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fb + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[212])))
	bw = h5
cl:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if fe <= 1073741823 {
		goto cm
	}
	y = o
	r = e
	n = bw
	goto f
b8:
	h2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[214])))
	if az != e3 {
		goto cn
	}
	e5 = 1
co:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if e5 != 0 {
		goto ci
	}
	goto as
cn:
	e4 = m.Env.PyUnicode_Contains(m, e3, az)
	a = m.M
	if e4 < 0 {
		goto ce
	}
	e5 = base.B2i32(e4 != 0)
	goto co
cm:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff == 0 {
		fp = o
		fq = e
		fr = bw
		goto aB
	}
	y = o
	r = e
	n = bw
	goto f
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+56))
	if ch == 0 {
		goto az
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if h6 == 0 {
		goto az
	}
	fh = 157
	fi = m.G5
	a4 = m.Env.PySlice_New(m, ao, fi, fi)
	a = m.M
	if a4 == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	al = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, e, a4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto aF
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if al == 0 {
		L = o
		N = e
		O = ao
		P = d
		Q = c
		R = fh
		S = g
		T = k
		U = f
		V = h
		goto d
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fn <= bx {
		goto aH
	}
	if bx <= fn>>1 {
		goto aH
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bx<<2))) = al
	goto au
aH:
	h9 = m.Env.PyList_Append(m, d, al)
	a = m.M
	if h9 != -1 {
		goto au
	}
	z = o
	A = e
	B = al
	C = d
	D = c
	E = 157
	F = g
	G = k
	H = f
	I = h
	goto b
cf:
	fs = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto aw
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 159
	ac = g
	ad = r
	ae = f
	goto c
ay:
	il = m.Env.PyList_Append(m, d, n)
	a = m.M
	if il != -1 {
		goto ax
	}
	X = y
	Y = n
	Z = d
	aa = c
	ab = 160
	ac = g
	ad = r
	ae = f
	goto c
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fw + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aN = m.Env.PyObject_VectorcallMethod(m, io, b+104, int32(-2147483646), int32(0))
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	if aN == 0 {
		X = y
		Y = n
		Z = d
		aa = c
		ab = 163
		ac = g
		ad = r
		ae = f
		goto c
	}
	fz = 0
	aO = Fn11768(m, r, aN, fz)
	a = m.M
	if aO == 0 {
		z = y
		A = n
		B = fz
		C = d
		D = c
		E = 163
		F = g
		G = r
		H = f
		I = aN
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aJ:
	fC = 163
	fD = 0
	bz = Fn11768(m, aO, f, fD)
	a = m.M
	if bz == 0 {
		L = y
		N = n
		O = aO
		P = d
		Q = c
		R = fC
		S = g
		T = r
		U = f
		V = fD
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	fG = m.Env.PyObject_Size(m, j)
	a = m.M
	if fG == -1 {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fH == -1 {
		goto H
	}
	ci = m.Env.PyLong_FromSsize_t(m, (fH+-1)*fG)
	a = m.M
	if ci == 0 {
		goto H
	}
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bA != 0 {
		goto cr
	}
	L = y
	N = n
	O = ci
	P = d
	Q = c
	R = fC
	S = g
	T = r
	U = f
	V = bz
	goto d
H:
	z = y
	A = n
	B = 0
	C = d
	D = c
	E = 164
	F = g
	G = r
	H = f
	I = bz
	goto b
cr:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = bz
	cB = y
	cC = n
	cD = f
	cE = bA
	cF = g
	cG = i
	cH = d
	cI = c
	cJ = j
	cK = r
	goto M
cb:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if ck == 0 {
		goto aL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ip == 0 {
		goto aL
	}
	fL = m.G5
	a5 = m.Env.PySlice_New(m, fL, ap, fL)
	a = m.M
	if a5 == 0 {
		z = o
		A = e
		B = ap
		C = d
		D = c
		E = cj
		F = g
		G = k
		H = f
		I = h
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aM:
	if bB != 0 {
		goto cs
	}
	a7 = o
	a8 = e
	a9 = ap
	ba = d
	bb = c
	bc = 158
	bd = g
	be = k
	bf = f
	bg = h
	goto k
aL:
	goto ca
cs:
	fO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aN:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fQ {
		K = o
		e = bB
		ak = bv
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	if fR != 0 {
		K = o
		e = bB
		ak = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = o
	e = bB
	ak = bv
	goto F
}
