//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p72"
	"unsafe"
)

func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, fm, b, fn, a8, a9, bU, ba, fo, fp, Y, aK, fq, fr, fs, aL int32
	var bV, as, ft, bW, fu, bX, fv, aM, fw, fx, fy, bY, bZ, fz, K, b0 int32
	var bb, w, aN, b1, b2, k, b3, b4, b5, b6, at, aO, Z, fA, bc, aa int32
	var fB, b7, bd, b8, be, b9, fC, B, bf, C, am, D, o, n, l, x int32
	var y, ca, fD, bg, fE, au, cb, cc, fF, fG, fH, cd, E, fI, fJ, bh int32
	var bi, ce, cf, cg, ch, an, av, ci, cj, ck, u, cl, cm, cn, co, cp int32
	var fK, fL, cq, bj, cr, cs, ct, cu, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var aw, fU, aP, bk, cv, d, cw, cx, cy, fV, bl, fW, ax, cz, cA, fX int32
	var fY, fZ, cB, F, f0, f1, bm, bn, cC, cD, cE, cF, ay, cG, ao, cH int32
	var cI, r, cJ, cK, cL, cM, cN, cO, f2, f3, cP, bo, cQ, cR, cS, cT int32
	var f4, f5, f6, f7, f8, f9, ga, gb, az, bp, bq, aQ, cU, p, cV, cW int32
	var v, cX, cY, cZ, gc, br, gd, aA, c0, c1, ge, gf, gg, c2, c3, c4 int32
	var G, gh, gi, bs, bt, c5, c6, c7, c8, aB, c9, ap, da, db, s, dc int32
	var dd, de, df, dg, dh, gj, gk, di, bu, dj, dk, dl, dm, gl, gm, gn int32
	var gp, gq, gr, gs, gt, aC, bv, bw, aR, dn, z, do, dp, dq, gu, bx int32
	var gv, aD, dr, ds, gw, gx, gy, dt, H, gz, gA, by, bz, du, dv, dw int32
	var dx, dy, aE, aq, dz, dA, c, dB, dC, dD, dE, dF, dG, gB, gC, gD int32
	var dH, bA, dI, dJ, dK, gE, gF, gG, gH, gI, dL, bB, gJ, dM, dN, gK int32
	var aF, L, dO, dP, gL, gM, dQ, dR, dS, dT, gN, gO, gP, gQ, bC, A int32
	var gR, gS, gT, gU, dU, dV, dW, dX, dY, gV, bD, gW, aG, dZ, d0, gX int32
	var gY, gZ, d1, I, g0, g1, ab, d2, g2, g3, bE, bF, d3, d4, d5, d6 int32
	var d7, aH, ar, d8, d9, J, ea, eb, ec, ed, ee, ef, eg, aS, eh, g4 int32
	var g5, ei, ej, N, ek, el, t, em, en, eo, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, ep, eq, bG, bH, bI, bJ, bK, bL, bM, bN, a1, a2, e, f int32
	var q, g, h, i, j, aI, g6, ac, O, g7, er, g8, g9, ha, hb, hc int32
	var bO, es, et, bP, hd, eu, bQ, ev, he, hf, bR, hg, a3, ew, a4, ex int32
	var ey, ez, eA, a5, eB, eC, eD, eE, eF, eG, eH, a6, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, eY, P, Q, R, S, T, U, V, W, X, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, a7 int32
	var ff, fg, fh, aJ int32
	var hh, hi, hj, fi, bS int64
	var fj, fk, fl float64
	_, _ = fs, fy
	bT = 0
	fm = m.G0
	b = fm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	fn = m.G1
	hh = *(*int64)(unsafe.Add(a, uint32(fn)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	if l3 == bT {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 71285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 107136
	fw = m.G16
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+106516, b)
	a = m.M
b:
	fh = m.G1
	Fn277(m, fh+71281, 745, fh+2009)
	a = m.M
	aJ = 0
d:
	m.G0 = b + 96
	return aJ
X:
	b0 = 746
	if K != 0 {
		goto aH
	}
	bb = 0
	b3 = bb
	b4 = bb
	b5 = b0
	b6 = bb
aI:
	at = 0
	ad = b3
	ae = at
	af = b4
	ag = b5
	ah = b6
	ai = at
	aj = at
	ak = at
	al = at
c:
	eY = m.G1
	Fn277(m, eY+71281, ag, eY+2009)
	a = m.M
	P = ad
	Q = ae
	R = af
	S = 0
	T = ah
	U = ai
	V = aj
	W = ak
	X = al
e:
	if R == 0 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eZ {
		goto m
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e0
	if e0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aJ = S
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		aJ = S
		goto d
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fg
	if fg != 0 {
		aJ = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aJ = S
	goto d
aJ:
	fz = m.Env.PyObject_GetAttr(m, as, bW)
	a = m.M
	K = fz
	goto X
aK:
	if Y == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto b
u:
	ft = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if bX == 0 {
		goto aJ
	}
	fv = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, as, bW)
	a = m.M
	K = fv
	goto X
V:
	if l2 != 1 {
		goto aG
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	as = aL
	goto u
W:
	ba = 0
	fo = m.G1
	fp = Fn411(m, l3, l1+l2<<2, b+64, ba, b+60, l2, a8, fo+71285, ba)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fp < ba {
		goto aK
	}
	if l2 != 0 {
		as = Y
		goto u
	}
	if Y != 0 {
		as = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 71285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 107136
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aK+106516, b+32)
	a = m.M
	goto b
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	goto W
Y:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	ad = eO
	ae = eP
	af = eQ
	ag = eS
	ah = eT
	ai = eU
	aj = eV
	ak = eW
	al = eX
	goto c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	g6 = m.G15
	if aI == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g6)))
	if ac != O {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = 0
	a4 = aI
aO:
	ex = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ex {
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ey
	if ey != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ez + 1
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bf
	if a5 == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if B != 0 {
		goto aQ
	}
	P = e
	Q = f
	R = w
	S = k
	T = k
	U = g
	V = h
	W = i
	X = j
	goto e
g:
	e = a1
	f = y
	q = a2
	g = x
	h = o
	i = n
	j = l
	goto a
y:
	a1 = D
	a2 = 750
	goto g
z:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bG
	f = bI
	q = bJ
	g = bK
	h = bL
	i = bM
	j = bN
	goto a
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		e = aT
		f = aV
		q = aW
		g = aX
		h = aY
		i = aZ
		j = a0
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		e = aT
		f = aV
		q = aW
		g = aX
		h = aY
		i = aZ
		j = a0
		goto a
	}
	bG = aT
	bH = aU
	bI = aV
	bJ = aW
	bK = aX
	bL = aY
	bM = aZ
	bN = a0
	goto z
aa:
	a1 = d
	a2 = 751
	goto g
A:
	e = d
	f = p
	q = 754
	g = v
	h = z
	i = n
	j = l
	goto a
ab:
	e = d
	f = p
	q = eo
	g = v
	h = z
	i = c
	j = L
	goto a
ac:
	aT = d
	aU = em
	aV = p
	aW = en
	aX = v
	aY = z
	aZ = c
	a0 = L
	goto Z
B:
	eo = 757
	goto ab
aR:
	N = 0
	if 1073741823 < aN {
		ad = N
		ae = N
		af = N
		ag = b0
		ah = N
		ai = N
		aj = N
		ak = N
		al = N
		goto c
	}
	ek = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	el = 746
	t = 0
	if ek != 0 {
		ad = t
		ae = t
		af = t
		ag = el
		ah = t
		ai = t
		aj = t
		ak = t
		al = t
		goto c
	}
	eO = t
	eP = t
	eQ = t
	eR = K
	eS = el
	eT = t
	eU = t
	eV = t
	eW = t
	eX = t
	goto Y
aS:
	aO = b + 68
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	bc = fA
aT:
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if aa == 0 {
		goto aU
	}
	fB = m.G5
	if aa != fB {
		goto aV
	}
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if b7 != 0 {
		bc = b7
		goto aT
	}
	bd = 0
	B = bd
	bf = bd
	C = bd
aW:
	am = 0
	D = am
	o = am
	n = am
	l = am
	x = am
	y = am
C:
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bg, fE)
	a = m.M
	if au == 0 {
		goto aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cb {
		E = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cb + 1
	E = au
ad:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fJ = m.G32
	if fI == fJ {
		goto aY
	}
	an = 0
	av = E
	ci = -2147483647
	cj = aO
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ck = 0
	u = Fn261(m, av, cj, ci, ck)
	a = m.M
	if an == ck {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cl {
		goto D
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cm
	if cm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ae:
	if u == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fK = m.G27
	fL = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[4])))
	if cp != fK {
		goto a0
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bj&1 == 0 {
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if cr <= 1073741823 {
		goto a2
	}
	d = u
E:
	if D == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	cy = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	bl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[3])))
	fW = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bl, fW)
	a = m.M
	if ax == 0 {
		goto a3
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		F = ax
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cz + 1
	F = ax
af:
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f1 = m.G32
	if f0 == f1 {
		goto a4
	}
	ay = F
	cG = -2147483647
	ao = 0
	cH = aO
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cI = 0
	r = Fn261(m, ay, cH, cG, cI)
	a = m.M
	if ao == cI {
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	cN = 751
	if r == 0 {
		a1 = d
		a2 = cN
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G27
	f3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[4])))
	if cO != f2 {
		goto a6
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bo&1 == 0 {
		goto a7
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cQ <= 1073741823 {
		goto a8
	}
	p = r
H:
	if y == 0 {
		goto I
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	v = Fn450(m, d, p, 0)
	a = m.M
	if v != 0 {
		goto a9
	}
	e = d
	f = p
	q = 752
	g = x
	h = o
	i = n
	j = l
	goto a
aH:
	w = m.Env.PyObject_GetIter(m, K)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if w == 0 {
		goto aR
	}
	if 1073741823 < aN {
		goto ah
	}
	b1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	b2 = 0
	k = m.Env.PyList_New(m, b2)
	a = m.M
	if k != 0 {
		goto aS
	}
	b3 = b2
	b4 = w
	b5 = 747
	b6 = 0
	goto aI
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
ba:
	be = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b9 + 1
bb:
	fC = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	B = fC
	bf = aa
	C = be
	goto aW
aX:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bc
	}
	fF = m.G20
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cc, fG)
	a = m.M
	if fH == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cd = Fn278(m, bg)
	a = m.M
	if cd == 0 {
		goto y
	}
	E = cd
	goto ad
aY:
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf + 1
be:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	an = bi
	av = bh
	ci = 2
	cj = b + 64
	goto aZ
aj:
	if 1073741823 < bk {
		d = aP
		goto E
	}
	cv = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		d = aP
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = aP
	goto E
h:
	if aw != 0 {
		goto bf
	}
	aT = D
	aU = u
	aV = y
	aW = 750
	aX = x
	aY = o
	aZ = n
	a0 = l
	goto Z
a0:
	fR = m.G25
	if cp != fR {
		goto bg
	}
	fj = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fS = m.Env.PyFloat_FromDouble(m, base.F64_add(fj, fj))
	a = m.M
	aw = fS
	goto h
a1:
	if bj&-8 != 8 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj&2 != 0 {
		goto bi
	}
	cu = ct
bj:
	fM = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cu)<<1)
	a = m.M
	aw = fM
	goto h
a2:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	aP = u
	bk = cs
	goto aj
bh:
	fN = m.G27
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fQ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, u, cq)
	a = m.M
	aw = fQ
	goto h
bi:
	cu = 0 - ct
	goto bj
bg:
	fT = m.Env.PyNumber_Multiply(m, u, cq)
	a = m.M
	aw = fT
	goto h
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = aw
	bk = fU
	goto aj
a3:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bk
	}
	fX = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cA, fY)
	a = m.M
	if fZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cB = Fn278(m, bl)
	a = m.M
	if cB == 0 {
		goto aa
	}
	F = cB
	goto af
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
bl:
	cD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cD + 1
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	ay = bm
	cG = 2
	ao = bn
	cH = b + 64
	goto a5
J:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gi = m.G32
	if gh == gi {
		goto bn
	}
	aB = G
	c9 = -2147483647
	ap = 0
	da = aO
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	db = 0
	s = Fn261(m, aB, da, c9, db)
	a = m.M
	if ap == db {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	dg = 753
	if s == 0 {
		e = d
		f = p
		q = dg
		g = v
		h = o
		i = n
		j = l
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gj = m.G27
	gk = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[4])))
	if dh != gj {
		goto bp
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bu&1 == 0 {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if dj <= 1073741823 {
		goto br
	}
	z = s
L:
	if o == 0 {
		goto M
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dq = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[3])))
	gv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bx, gv)
	a = m.M
	if aD == 0 {
		goto bs
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dr {
		H = aD
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dr + 1
	H = aD
am:
	gz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gA = m.G32
	if gz == gA {
		goto bt
	}
	dy = -2147483647
	aE = H
	aq = 0
	dz = aO
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	dA = 0
	c = Fn261(m, aE, dz, dy, dA)
	a = m.M
	if aq == dA {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	if c == 0 {
		goto A
	}
	if n == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G27
	gD = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	if gB != gC {
		goto P
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA&1 == 0 {
		goto bv
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		L = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
	L = c
ao:
	if l == 0 {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G27
	if gL != gM {
		goto bw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ&1 == 0 {
		goto bx
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		A = c
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
	A = c
ap:
	gR = m.G26
	if A == gR {
		goto aq
	}
	gS = m.G14
	if A == gS {
		goto aq
	}
	gT = m.G5
	if A != gT {
		goto by
	}
aq:
	gU = m.G26
	dV = base.B2i32(A == gU)
bz:
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dY = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
	bD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[6])))
	gW = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bD, gW)
	a = m.M
	if aG == 0 {
		goto bA
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dZ {
		I = aG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ + 1
	I = aG
as:
	g0 = m.G14
	g1 = m.G26
	if dV != 0 {
		goto bB
	}
	ab = g0
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2 + 1
bD:
	g2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bE
	}
	d7 = -2147483643
	aH = I
	ar = 0
	d8 = b + 64 | 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	d9 = 0
	J = Fn261(m, aH, d8, d7, d9)
	a = m.M
	if ar == d9 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
au:
	if J == 0 {
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eg <= aS {
		goto av
	}
	if aS <= eg>>1 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(g4+aS<<2))) = J
bH:
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ei {
		D = d
		o = z
		n = c
		l = L
		x = v
		y = p
		goto C
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		D = d
		o = z
		n = c
		l = L
		x = v
		y = p
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	D = d
	o = z
	n = c
	l = L
	x = v
	y = p
	goto C
bI:
	if 1073741823 < bp {
		a1 = d
		a2 = cN
		goto g
	}
	c3 = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	c4 = 751
	if c3 != 0 {
		e = d
		f = y
		q = c4
		g = x
		h = o
		i = n
		j = l
		goto a
	}
	bG = d
	bH = r
	bI = y
	bJ = c4
	bK = x
	bL = o
	bM = n
	bN = l
	goto z
aw:
	if 1073741823 < bq {
		p = aQ
		goto H
	}
	cU = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		p = aQ
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	p = aQ
	goto H
i:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if az == 0 {
		goto bI
	}
	bq = bp
	aQ = az
	goto aw
a6:
	f9 = m.G25
	if cO != f9 {
		goto bJ
	}
	fk = *(*float64)(unsafe.Add(a, uint32(r)+8))
	ga = m.Env.PyFloat_FromDouble(m, base.F64_add(fk, fk))
	a = m.M
	az = ga
	goto i
a7:
	if bo&-8 != 8 {
		goto bK
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bo&2 != 0 {
		goto bL
	}
	cT = cS
bM:
	f4 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cT)<<1)
	a = m.M
	az = f4
	goto i
a8:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	bq = cR
	aQ = r
	goto aw
bK:
	f5 = m.G27
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, r, cP)
	a = m.M
	az = f8
	goto i
bL:
	cT = 0 - cS
	goto bM
bJ:
	gb = m.Env.PyNumber_Multiply(m, r, cP)
	a = m.M
	az = gb
	goto i
a9:
	if x == 0 {
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	cZ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[3])))
	gd = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gc, br, gd)
	a = m.M
	if aA == 0 {
		goto bN
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		G = aA
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
	G = aA
	goto J
bN:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto ax
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, c1, gf)
	a = m.M
	if gg != 0 {
		goto bO
	}
	e = d
	f = p
	q = 753
	g = v
	h = o
	i = n
	j = l
	goto a
ax:
	c2 = Fn278(m, br)
	a = m.M
	if c2 != 0 {
		G = c2
		goto J
	}
	e = d
	f = p
	q = 753
	g = v
	h = o
	i = n
	j = l
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c5 + 1
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c6 + 1
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c7 {
		goto ay
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c8
	if c8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	aB = bs
	c9 = 2
	ap = bt
	da = b + 64
	goto bo
j:
	if aF != 0 {
		L = aF
		goto ao
	}
	e = d
	f = p
	q = 755
	g = v
	h = z
	i = c
	j = l
	goto a
bR:
	gK = m.Env.PyLong_FromLong(m, int32(uint32(bB)>>1))
	a = m.M
	aF = gK
	goto j
bS:
	if 1073741823 < bv {
		e = d
		f = p
		q = dg
		g = v
		h = o
		i = n
		j = l
		goto a
	}
	dM = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dM
	dN = 753
	if dM == 0 {
		bG = d
		bH = s
		bI = p
		bJ = dN
		bK = v
		bL = o
		bM = n
		bN = l
		goto z
	}
	e = d
	f = p
	q = dN
	g = v
	h = o
	i = n
	j = l
	goto a
az:
	if 1073741823 < bw {
		z = aR
		goto L
	}
	dn = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dn
	if dn != 0 {
		z = aR
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = aR
	goto L
k:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC == 0 {
		goto bS
	}
	bw = bv
	aR = aC
	goto az
bp:
	gr = m.G25
	if dh != gr {
		goto bT
	}
	fl = *(*float64)(unsafe.Add(a, uint32(s)+8))
	gs = m.Env.PyFloat_FromDouble(m, base.F64_add(fl, fl))
	a = m.M
	aC = gs
	goto k
bq:
	if bu&-8 != 8 {
		goto bU
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bu&2 != 0 {
		goto bV
	}
	dm = dl
bW:
	gl = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dm)<<1)
	a = m.M
	aC = gl
	goto k
br:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	bw = dk
	aR = s
	goto az
bU:
	gm = m.G27
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gq = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, s, di)
	a = m.M
	aC = gq
	goto k
bV:
	dm = 0 - dl
	goto bW
bT:
	gt = m.Env.PyNumber_Multiply(m, s, di)
	a = m.M
	aC = gt
	goto k
bs:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bX
	}
	gw = m.G20
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, ds, gx)
	a = m.M
	if gy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dt = Fn278(m, bx)
	a = m.M
	if dt == 0 {
		goto A
	}
	H = dt
	goto am
bt:
	by = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = du + 1
bY:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dv + 1
bZ:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto aA
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	dy = 2
	aE = by
	aq = bz
	dz = b + 64
	goto bu
P:
	gJ = m.Env.PyNumber_Rshift(m, c, dH)
	a = m.M
	aF = gJ
	goto j
bv:
	dJ = bA & 2
	dK = int32(uint32(bA) >> 3)
	if dK == 1 {
		goto b0
	}
	if dK != 2 {
		goto b1
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fi = hi<<30 | hj
	if dJ != 0 {
		goto b2
	}
	bS = fi
b3:
	if bS < 0 {
		goto P
	}
	gE = m.Env.PyLong_FromLongLong(m, int64(uint64(bS)>>1))
	a = m.M
	aF = gE
	goto j
b0:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dJ != 0 {
		goto b4
	}
	bB = dL
b5:
	if 0 <= bB {
		goto bR
	}
	goto P
b1:
	gF = m.G27
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+48))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	aF = gI
	goto j
b2:
	bS = 0 - fi
	goto b3
b4:
	bB = 0 - dL
	goto b5
aB:
	if bC != 0 {
		A = bC
		goto ap
	}
	eo = 756
	goto ab
bw:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[5])))
	gQ = m.Env.PyNumber_And(m, c, gP)
	a = m.M
	bC = gQ
	goto aB
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dQ&2 == 0 {
		dT = dS
		goto b6
	}
	dT = 1073741824 - dS
b6:
	gN = m.Env.PyLong_FromLong(m, dT&1)
	a = m.M
	bC = gN
	goto aB
by:
	dU = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto bz
	}
	em = A
	en = 756
	goto ac
bA:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto b7
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, d0, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d1 = Fn278(m, bD)
	a = m.M
	if d1 == 0 {
		goto B
	}
	I = d1
	goto as
bB:
	ab = g1
	goto bC
bE:
	bE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
b8:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
b9:
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	d7 = 6
	aH = bE
	ar = bF
	d8 = b + 64
	goto bF
av:
	g5 = m.Env.PyList_Append(m, k, J)
	a = m.M
	if g5 != -1 {
		goto bH
	}
	em = J
	en = 757
	goto ac
f:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bf
	if a6 == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eI {
		goto T
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eJ
	if eJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	if C == 0 {
		goto U
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if B == 0 {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eM {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eN
	if eN != 0 {
		ad = e
		ae = f
		af = w
		ag = q
		ah = k
		ai = g
		aj = h
		ak = i
		al = j
		goto c
	}
	eO = e
	eP = f
	eQ = w
	eR = B
	eS = q
	eT = k
	eU = g
	eV = h
	eW = i
	eX = j
	goto Y
aN:
	g7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	er = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if er&67108864 == 0 {
		goto ca
	}
	g8 = Fn412(m, ac, O)
	a = m.M
	bR = g8
aD:
	if bR == 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	a3 = hg
aE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ew
	if a3 == ew {
		goto v
	}
	a4 = a3
	goto aO
ca:
	g9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	if -1 < ha {
		goto l
	}
	if -1 < er {
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if hb&1073741824 == 0 {
		goto l
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if hc&64 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if bO == 0 {
		goto cb
	}
	es = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if es < 1 {
		goto f
	}
	et = es
	bP = bO + 16
cc:
	hd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hd == O {
		a3 = aI
		goto aE
	}
	eu = et + -1
	if eu == 0 {
		goto f
	}
	et = eu
	bP = bP + 4
	goto cc
l:
	hf = m.Env.PyErr_GivenExceptionMatches(m, ac, O)
	a = m.M
	bR = hf
	goto aD
cb:
	bQ = ac
cd:
	if bQ == 0 {
		goto ce
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ev != O {
		bQ = ev
		goto cd
	}
	a3 = aI
	goto aE
ce:
	he = m.G23
	bR = base.B2i32(O == he)
	goto aD
aQ:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(eF <= 1073741823) {
		P = e
		Q = f
		R = w
		S = k
		T = k
		U = g
		V = h
		W = i
		X = j
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		P = e
		Q = f
		R = w
		S = k
		T = k
		U = g
		V = h
		W = i
		X = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	P = e
	Q = f
	R = w
	S = k
	T = k
	U = g
	V = h
	W = i
	X = j
	goto e
}
func Fn2248(m *base.Module) int32 {
	a := m.M
	var bs, b, an, c, N, bt, bu, bv, bw, bx, ao, F, by, bz, bA, bB int32
	var bC, bD, ap, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var aq, O, bQ, bR, bS, bT, bU, ar, P, bV, bW, bX, bY, bZ, as, Q int32
	var b0, b1, b2, b3, b4, at, G, b5, b6, b7, b8, b9, ca, au, R, cb int32
	var cc, cd, ce, cf, av, q, cg, ch, ci, cj, ck, cl, cm, aw, H, cn int32
	var co, cp, cq, cr, cs, ax, r, ct, cu, cv, cw, cx, cy, cz, ay, S int32
	var cA, cB, cC, cD, cE, az, T, cF, cG, cH, cI, cJ, aA, U, cK, cL int32
	var cM, cN, cO, aB, h, cP, cQ, cR, aC, cS, cT, cU, cV, aD, I, cW int32
	var cX, cY, cZ, c0, c1, aE, f, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var aF, i, db, dc, dd, de, df, dg, dh, di, aG, V, dj, dk, dl, dm int32
	var dn, aH, W, do, dp, dq, dr, ds, aI, X, dt, du, dv, dw, dx, aJ int32
	var J, dy, dz, dA, dB, dC, dD, aK, s, dE, dF, dG, dH, dI, dJ, dK int32
	var aL, t, dL, dM, dN, dO, dP, dQ, dR, aM, u, dS, dT, dU, dV, dW int32
	var dX, dY, aN, v, dZ, d0, d1, d2, d3, d4, d5, aO, w, d6, d7, d8 int32
	var d9, ea, eb, ec, aP, Y, ed, ee, ef, eg, eh, aQ, K, ei, ej, ek int32
	var el, em, en, aR, d, eo, ep, eq, er, es, et, eu, ev, aS, ew, ex int32
	var ey, ez, aT, x, eA, eB, eC, eD, eE, eF, eG, aU, Z, eH, eI, eJ int32
	var eK, eL, aV, L, eM, aW, eN, eO, eP, eQ, aX, aa, eR, eS, eT, eU int32
	var eV, aY, j, eW, eX, eY, eZ, e0, e1, e2, e3, aZ, y, e4, e5, e6 int32
	var e7, e8, e9, fa, a0, ab, fb, fc, fd, fe, ff, a1, ac, fg, fh, fi int32
	var fj, fk, a2, ad, fl, fm, fn, fo, fp, a3, g, fq, a4, fr, fs, ft int32
	var fu, fv, fw, fx, a5, z, fy, fz, fA, fB, fC, fD, fE, a6, ae, fF int32
	var fG, fH, fI, fJ, a7, A, fK, fL, fM, fN, fO, fP, fQ, a8, af, fR int32
	var fS, fT, fU, fV, a9, ag, fW, fX, fY, fZ, f0, ba, ah, f1, f2, f3 int32
	var f4, f5, bb, k, f6, f7, f8, f9, ga, gb, gc, gd, bc, ai, ge, gf int32
	var gg, gh, gi, bd, l, gj, gk, gl, gm, gn, gp, gq, gr, be, B, gs int32
	var gt, gu, gv, gw, gx, gy, bf, aj, gz, gA, gB, gC, gD, bg, n, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, bh, o, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, bi, p, gU, gV, gW, gX, gY, gZ, g0, g1, bj, C, g2, g3, g4 int32
	var g5, g6, g7, g8, bk, D, g9, ha, hb, hc, hd, he, hf, bl, E, hg int32
	var hh, hi, hj, hk, hl, hm, bm, bn, bo, al, bp, am, bq, br, ak int32
	bs = m.G0
	b = bs - 288
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	ao = Fn2267(m, b+236, b+240, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12]))) = ao
	if ao == 0 {
		goto a
	}
	F = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	ap = Fn2267(m, b+232, b+240, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))) = ap
	if ap == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bP
	aq = Fn2267(m, b+228, b+240, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = aq
	if aq == 0 {
		goto a
	}
	O = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	ar = Fn2267(m, b+224, b+240, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32]))) = ar
	if ar == 0 {
		goto a
	}
	P = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	as = Fn2267(m, b+220, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	at = Fn2267(m, b+216, b+240, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	au = Fn2267(m, b+212, b+240, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	av = Fn2267(m, b+208, b+240, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44]))) = av
	if av == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	aw = Fn2267(m, b+204, b+240, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))) = aw
	if aw == 0 {
		goto a
	}
	H = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	ax = Fn2267(m, b+200, b+240, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	ay = Fn2267(m, b+196, b+240, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	cD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	az = Fn2267(m, b+192, b+240, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60]))) = az
	if az == 0 {
		goto a
	}
	T = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	cI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[55])))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	aA = Fn2267(m, b+188, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62]))) = aA
	if aA == 0 {
		goto a
	}
	U = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	cN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	aB = Fn2267(m, b+184, b+240, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65]))) = aB
	if aB == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cR
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aC
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	aD = Fn2267(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69]))) = aD
	if aD == 0 {
		goto a
	}
	I = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	aE = Fn2267(m, b+176, b+240, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72]))) = aE
	if aE == 0 {
		goto a
	}
	f = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	aF = Fn2267(m, b+172, b+240, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	aG = Fn2267(m, b+168, b+240, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	aH = Fn2267(m, b+164, b+240, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88]))) = aH
	if aH == 0 {
		goto a
	}
	W = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	aI = Fn2267(m, b+160, b+240, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91]))) = aI
	if aI == 0 {
		goto a
	}
	X = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	dw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	dx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	aJ = Fn2267(m, b+156, b+240, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	aK = Fn2267(m, b+152, b+240, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99]))) = aK
	if aK == 0 {
		goto a
	}
	s = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	aL = Fn2267(m, b+148, b+240, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = aL
	if aL == 0 {
		goto a
	}
	t = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	aM = Fn2267(m, b+144, b+240, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	aN = Fn2267(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115]))) = aN
	if aN == 0 {
		goto a
	}
	v = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	aO = Fn2267(m, b+136, b+240, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	aP = Fn2267(m, b+132, b+240, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123]))) = aP
	if aP == 0 {
		goto a
	}
	Y = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	aQ = Fn2267(m, b+128, b+240, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[126]))) = aQ
	if aQ == 0 {
		goto a
	}
	K = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	aR = Fn2267(m, b+124, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131]))) = aR
	if aR == 0 {
		goto a
	}
	d = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	aT = Fn2267(m, b+120, b+240, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = aT
	if aT == 0 {
		goto a
	}
	x = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	aU = Fn2267(m, b+116, b+240, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141]))) = aU
	if aU == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	aV = Fn2267(m, b+112, b+240, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[143]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eM
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	eN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	eP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	aX = Fn2267(m, b+108, b+240, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	aY = Fn2267(m, b+104, b+240, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	aZ = Fn2267(m, b+100, b+240, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	a0 = Fn2267(m, b+96, b+240, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[157])))
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	a1 = Fn2267(m, b+92, b+240, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[158]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	a2 = Fn2267(m, b+88, b+240, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	a3 = Fn2267(m, b+84, b+240, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fq
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	a5 = Fn2267(m, b+80, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = a5
	if a5 == 0 {
		goto a
	}
	z = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	fE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	a6 = Fn2267(m, b+76, b+240, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170]))) = a6
	if a6 == 0 {
		goto a
	}
	ae = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	a7 = Fn2267(m, b+72, b+240, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174]))) = a7
	if a7 == 0 {
		goto a
	}
	A = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	a8 = Fn2267(m, b+68, b+240, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177]))) = a8
	if a8 == 0 {
		goto a
	}
	af = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[179])))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	a9 = Fn2267(m, b+64, b+240, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180]))) = a9
	if a9 == 0 {
		goto a
	}
	ag = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	ba = Fn2267(m, b+60, b+240, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[183]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[185])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[186])))
	bb = Fn2267(m, b+56, b+240, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[187]))) = bb
	if bb == 0 {
		goto a
	}
	k = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	bc = Fn2267(m, b+52, b+240, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))) = bc
	if bc == 0 {
		goto a
	}
	ai = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[193])))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	bd = Fn2267(m, b+48, b+240, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[194]))) = bd
	if bd == 0 {
		goto a
	}
	l = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	gq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	gr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	be = Fn2267(m, b+44, b+240, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197]))) = be
	if be == 0 {
		goto a
	}
	B = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199])))
	bf = Fn2267(m, b+40, b+240, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200]))) = bf
	if bf == 0 {
		goto a
	}
	aj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[9])))
	gC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[202])))
	gD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	bg = Fn2267(m, b+36, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[203]))) = bg
	if bg == 0 {
		goto a
	}
	n = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	gL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	bh = Fn2267(m, b+32, b+240, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	bi = Fn2267(m, b+28, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207]))) = bi
	if bi == 0 {
		goto a
	}
	p = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	bj = Fn2267(m, b+24, b+240, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	bk = Fn2267(m, b+20, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[217]))) = bk
	if bk == 0 {
		goto a
	}
	D = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	he = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219])))
	hf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[220])))
	bl = Fn2267(m, b+16, b+240, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	hl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	hm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	bm = Fn2267(m, b+12, b+240, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225]))) = bm
	if bm == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		ak = 0
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	al = 0
	if bo == al {
		br = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 288
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = br
	goto b
a:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		ak = an
		goto b
	}
	am = -1
	bq = bp + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		ak = am
		goto b
	}
	br = am
	goto c
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, eX, b, a3, a4, a5, bC, a6, bD, a7, bE, a8, bF, a9, bG, ba int32
	var eY, eZ, bH, e0, am, bI, bb, bJ, e1, an, bK, bc, bL, e2, ao, bM int32
	var bd, bN, e3, bO, e4, bP, be, e5, ap, e6, e7, e8, aq, bQ, bR, I int32
	var ar, bS, bT, as, bU, bV, bW, at, bX, bY, bZ, b0, au, b1, bf, bg int32
	var bh, bi, bj, b2, e9, av, b3, bk, fa, aw, b4, bl, fb, ax, b5, bm int32
	var fc, b6, fd, b7, d, u, e, z, v, b8, b9, ca, w, cb, cc, cd int32
	var ce, fe, cf, cg, ay, bn, ff, J, fg, ch, ci, cj, fh, fi, fj, az int32
	var ck, cl, aA, cm, cn, aB, co, cp, aC, cq, cr, cs, fk, fl, ct, cu int32
	var fm, fn, E, cv, cw, bo, fo, fp, c, cx, cy, cz, fq, fr, fs, ft int32
	var fu, aD, fv, cA, fw, cB, fx, cC, cD, fy, aE, fz, cE, fA, cF, fB int32
	var cG, cH, aF, fC, fD, aG, fE, fF, X, Y, cI, cJ, fG, cK, fH, fI int32
	var fJ, fK, cL, cM, cN, fL, fM, fN, fO, cO, cP, cQ, aH, fP, fQ, aI int32
	var fR, fS, Z, aa, cR, cS, cT, fT, bp, fU, ab, cU, cV, fV, fW, fX int32
	var cW, x, fY, cX, fZ, cY, f0, f1, y, cZ, c0, f2, f3, bq, br, c1 int32
	var c2, c3, c4, ac, c5, K, c6, c7, o, c8, c9, da, db, dc, f4, f5 int32
	var dd, de, aJ, df, f6, dg, bs, dh, di, ad, f7, f8, f9, ga, dj, dk int32
	var dl, gb, gc, gd, aK, dm, bt, dn, bu, do, dp, ae, af, dq, dr, p int32
	var ds, dt, du, ge, bv, A, ag, gf, gg, dv, dw, dx, dy, dz, g, f int32
	var gh, gi, gj, gk, dA, dB, gl, L, dC, gm, gn, B, dD, dE, dF, gp int32
	var gq, dG, gr, gs, gt, gu, dH, gv, gw, ah, dI, dJ, aL, dK, dL, dM int32
	var gx, dN, gy, dO, gz, gA, t, gB, gC, gD, gE, dP, dQ, dR, dS, gF int32
	var aM, gG, dT, gH, gI, F, dU, ai, dV, dW, dX, bw, dY, dZ, gJ, d0 int32
	var gK, gL, aN, d1, d2, gM, d3, gN, d4, gO, gP, bx, d5, d6, N, C int32
	var D, O, gQ, d7, gR, d8, gS, gT, d9, gU, ea, gV, eb, gW, gX, ec int32
	var gY, ed, gZ, ee, g0, g1, ef, eg, eh, ei, P, Q, R, S, ej, ek int32
	var el, em, en, eo, ep, g2, eq, er, g3, g4, g5, es, et, q, r, s int32
	var aO, by, bz, bA, eu, ev, ew, aP, aQ, aR, bB, ex, ey, aS, aT, aU int32
	var aV, aW, aX, G, ez, eA, h, i, j, k, l, n, eB, T, U, aj int32
	var ak, V, W, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aY, eM, eN int32
	var aZ, eO, eP, a0, eQ, eR, a1, eS, eT, a2, eU, eV, al int32
	var eW, g6, g7, g8 int64
	_, _, _, _, _, _, _ = e8, fg, fj, ga, gd, gu, g5
	H = 0
	eX = m.G0
	b = eX - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	a3 = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g8
	if l3 == H {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto i
	}
	if a4 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 86993
	fg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ch = J + 7696
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 1 {
		goto ay
	}
	ci = 5
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if l2 < 1 {
		goto aA
	}
	cj = J + 29060
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, J+106516, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aA == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aC == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	cs = m.G1
	Fn2266(m, cs+83657, 12, cs+777)
	a = m.M
	al = 0
d:
	m.G0 = b + 192
	return al
n:
	if U == 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto p
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eI {
		goto G
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eJ
	if eJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto H
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aY == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aZ == 0 {
		goto s
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto t
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a1 == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a2 == 0 {
		al = V
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eU {
		al = V
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV
	if eV != 0 {
		al = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	al = V
	goto d
a:
	eB = m.G1
	Fn2266(m, eB+83657, l, eB+777)
	a = m.M
	T = h
	U = i
	aj = j
	ak = k
	V = ca
	W = n
	goto n
aC:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[229])))
	c = m.Env.PyUnicode_Join(m, fp, E)
	a = m.M
	if c != 0 {
		goto aD
	}
	cx = 0
	aO = E
	by = 29
	bz = cx
	bA = cx
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if bA != 0 {
		aP = by
		aQ = bz
		aR = bA
		goto J
	}
	ew = 0
	aV = ew
	aW = ew
	aX = by
	G = bz
v:
	if G == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	h = aV
	i = c
	j = d
	k = e
	l = aX
	n = aW
	goto a
K:
	bo = 0
	h = bo
	i = bo
	j = d
	k = e
	l = 29
	n = bo
	goto a
L:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if E != 0 {
		goto aC
	}
	goto K
N:
	fn = m.Env.PyObject_VectorcallDict(m, ay, cf, int32(-2147483646), int32(0))
	a = m.M
	E = fn
	goto L
O:
	cu = *(*int32)(unsafe.Add(a, uint32(ay+ct)))
	if cu == 0 {
		goto N
	}
	fm = m.T0[cu].(func(*base.Module, int32, int32, int32, int32) int32)(m, ay, cf, -2147483646, 0)
	a = m.M
	E = fm
	goto L
aF:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+85)))
	if fk&8 == 0 {
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	ct = fl
	goto O
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
aH:
	ca = 0
	w = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if w == ca {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = z
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = e
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cf = b + 132
	cg = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[230])))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[231])))
	if bn != ff {
		goto aF
	}
	ct = 24
	goto O
A:
	I = 0
	switch l2 + -1 {
	case 0:
		bf = I
		bg = H
		bh = I
		bi = I
		goto P
	case 1:
		bY = H
		bZ = I
		b0 = I
		goto Q
	case 2:
		bV = H
		bW = I
		goto R
	case 3:
		bT = H
		goto S
	case 4:
		goto aM
	default:
		goto av
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aq == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
B:
	ba = 0
	eY = m.G1
	eZ = Fn2356(m, l3, l1+l2<<2, b+128, ba, b+160, l2, a4, eY+86993, ba)
	a = m.M
	if eZ < ba {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH != 0 {
		bb = bH
		goto aN
	}
	e0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[229])))
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	bb = am
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != 0 {
		bc = bJ
		goto aP
	}
	e1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[229])))
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	bc = an
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bL != 0 {
		bd = bL
		goto aR
	}
	e2 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[229])))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	bd = ao
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bN != 0 {
		be = bN
		goto aT
	}
	e3 = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < bO {
		goto aU
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = bO + 1
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	be = bP
aT:
	if l2 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e5 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 107136
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, ap+106516, b+96)
	a = m.M
	goto i
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	goto B
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	goto C
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	goto D
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bD + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	goto E
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bC + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	goto F
P:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	if bi != 0 {
		bk = bi
		goto a1
	}
	e9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[229])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	bk = av
a1:
	if bh != 0 {
		bl = bh
		goto a3
	}
	fa = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[229])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	bl = aw
a3:
	if bf != 0 {
		bm = bf
		goto a5
	}
	fb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[229])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	bm = ax
a5:
	if bg != 0 {
		d = bm
		u = bg
		e = bl
		z = bk
		goto e
	}
	fc = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < b6 {
		goto a7
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = b6 + 1
a7:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	d = bm
	u = b7
	e = bl
	z = bk
	goto e
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b1 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bf = bZ
	bg = bY
	bh = b0
	bi = au
	goto P
R:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bX + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bY = bV
	bZ = bW
	b0 = at
	goto Q
S:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	bV = bT
	bW = as
	goto R
aM:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	bT = ar
	goto S
aw:
	ch = J + 8377
	goto ax
ay:
	ci = 1
	goto az
aA:
	cj = J + 107136
	goto aB
f:
	aV = 0
	aW = aS
	aX = aT
	G = aU
	goto v
J:
	bB = 0
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ey
	if ey != 0 {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aV = 0
	aW = bB
	aX = aP
	G = aQ
	goto v
aD:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fq = m.G5
	if c != fq {
		goto bc
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+71388)
	a = m.M
	fu = m.G5
	q = 0
	r = fu
	s = 30
b:
	h = q
	i = r
	j = d
	k = e
	l = s
	n = 0
	goto a
bc:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD&28 != 4 {
		goto bd
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD&32 == 0 {
		goto be
	}
	if aD&64 != 0 {
		goto bf
	}
	cA = 28
bg:
	cB = c + cA
bh:
	fx = m.Env.Memchr(m, cB, int32(13), fv)
	a = m.M
	if fx == 0 {
		aE = aD
		goto U
	}
x:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	aG = 31
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	X = Fn2257(m, fF, b+132, -2147483647, aF)
	a = m.M
	if X == aF {
		q = aF
		r = c
		s = aG
		goto b
	}
	Y = 0
	Fn2299(m, X, Y, Y)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		q = Y
		r = c
		s = aG
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		q = Y
		r = c
		s = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	q = Y
	r = c
	s = aG
	goto b
V:
	q = et
	r = c
	s = 30
	goto b
W:
	fG = m.G5
	if u != fG {
		goto bi
	}
	cK = 0
	N = cK
	C = d
	D = e
	O = cK
bj:
	gQ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[233])))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if d8 == 0 {
		goto bk
	}
	gS = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, v, d7, z)
	a = m.M
	d9 = gS
bl:
	if 0 <= d9 {
		goto bm
	}
	h = N
	i = c
	j = C
	k = D
	l = 50
	n = O
	goto a
U:
	if aE&28 != 4 {
		goto bn
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE&32 == 0 {
		goto bo
	}
	if aE&64 != 0 {
		goto bp
	}
	cE = 28
bq:
	cF = c + cE
br:
	fB = m.Env.Memchr(m, cF, int32(10), fz)
	a = m.M
	if fB != 0 {
		goto x
	}
	goto W
bd:
	cC = 0
	cD = m.Env.PyUnicode_FindChar(m, c, int32(13), cC, int32(2147483647), int32(1))
	a = m.M
	if cD == -2 {
		et = cC
		goto V
	}
	if -1 < cD {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = fy
	goto U
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cB = fw
	goto bh
bf:
	cA = 20
	goto bg
bn:
	cG = 0
	cH = m.Env.PyUnicode_FindChar(m, c, int32(10), cG, int32(2147483647), int32(1))
	a = m.M
	if cH == -2 {
		et = cG
		goto V
	}
	if cH < 0 {
		goto W
	}
	goto x
bo:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fA
	goto br
bp:
	cE = 20
	goto bq
X:
	q = es
	r = c
	s = 38
	goto b
y:
	q = 0
	r = c
	s = 41
	goto b
Y:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	eo = 41
	ep = 0
	g2 = Fn2359(m)
	a = m.M
	if g2 != 0 {
		aS = ep
		aT = eo
		aU = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	eq = m.G1
	if A != 0 {
		goto bs
	}
	er = 29060
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eq + er
	g3 = m.G34
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eq+55638, b+80)
	a = m.M
	aS = ep
	aT = eo
	aU = A
	goto f
g:
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = P
	i = c
	j = d
	k = e
	l = Q
	n = R
	goto a
bi:
	fH = m.G26
	if e == fH {
		goto aa
	}
	fI = m.G14
	if e == fI {
		goto aa
	}
	fJ = m.G5
	if e != fJ {
		goto bu
	}
aa:
	fK = m.G26
	cN = base.B2i32(e == fK)
bv:
	if cN != 0 {
		goto bw
	}
	fL = m.G26
	if d == fL {
		goto ab
	}
	fM = m.G14
	if d == fM {
		goto ab
	}
	fN = m.G5
	if d != fN {
		goto bx
	}
ab:
	fO = m.G26
	cQ = base.B2i32(d == fO)
by:
	if cQ == 0 {
		goto bz
	}
bw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	aI = 39
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	Z = Fn2257(m, fS, b+132, -2147483647, aH)
	a = m.M
	if Z == aH {
		q = aH
		r = c
		s = aI
		goto b
	}
	aa = 0
	Fn2299(m, Z, aa, aa)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		q = aa
		r = c
		s = aI
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		q = aa
		r = c
		s = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	q = aa
	r = c
	s = aI
	goto b
bu:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cM < cL {
		es = cL
		goto X
	}
	cN = cM
	goto bv
bz:
	cT = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[235])))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[236])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if ab == 0 {
		goto bA
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		x = ab
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU + 1
	x = ab
ac:
	fY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[237])))
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cY == 0 {
		goto bB
	}
	f0 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, x, cX)
	a = m.M
	y = f0
bC:
	if y != 0 {
		goto bD
	}
	aP = 41
	aQ = 0
	aR = x
	goto J
bx:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cP < cO {
		es = cO
		goto X
	}
	cQ = cP
	goto by
bA:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bE
	}
	fV = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cV, fW)
	a = m.M
	if fX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cW = Fn2273(m, bp)
	a = m.M
	if cW == 0 {
		goto y
	}
	x = cW
	goto ac
bB:
	f1 = m.Env.PyObject_GetAttr(m, x, cX)
	a = m.M
	y = f1
	goto bC
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G32
	if f2 == f3 {
		goto bF
	}
	ac = y
	c5 = b + 132
	K = 0
	c6 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	c7 = 0
	o = Fn2257(m, ac, c5, c6, c7)
	a = m.M
	if K == c7 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto ae
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if o == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f4 = m.G13
	if dc == f4 {
		goto bH
	}
	f5 = m.G11
	if dc != f5 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dd != 2 {
		ad = dd
		goto af
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		dg = de
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dg = f6
bJ:
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dh <= 1073741823 {
		bu = bs
		do = dh
		dp = aJ
		goto ag
	}
	ae = bs
	af = aJ
ah:
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		g = ae
		f = af
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	if dr == 0 {
		dx = ae
		dy = af
		dz = o
		goto ai
	}
	g = ae
	f = af
h:
	gh = m.G26
	if g == gh {
		goto aj
	}
	gi = m.G14
	if g == gi {
		goto aj
	}
	gj = m.G5
	if g != gj {
		goto bK
	}
aj:
	gk = m.G26
	dB = base.B2i32(g == gk)
bL:
	if dB == 0 {
		goto bM
	}
	gl = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[238])))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	B = m.Env.PyObject_VectorcallMethod(m, gn, b+128, int32(-2147483645), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if B != 0 {
		goto bO
	}
	h = g
	i = c
	j = d
	k = e
	l = 44
	n = f
	goto a
bF:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	ac = bq
	c5 = b + 128
	K = br
	c6 = 2
	goto bG
ai:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	g = dx
	f = dy
	goto h
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ge = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	A = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if A != 0 {
		goto bS
	}
	el = 0
	goto Y
an:
	ds = 0
	P = ds
	Q = 41
	R = ds
	S = o
	goto g
bI:
	p = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if p != 0 {
		goto bR
	}
	goto an
ag:
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	ae = bu
	af = dp
	goto ah
bT:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
bU:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= dn {
		ae = bt
		af = aK
		goto ah
	}
	bu = bt
	do = dn
	dp = aK
	goto ag
af:
	if ad < 3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	f7 = m.G1
	f8 = m.G34
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+106600, b+48)
	a = m.M
	goto an
bH:
	di = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if di == 2 {
		goto bT
	}
	ad = di
	goto af
bV:
	dj = 0
	if ad < dj {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dk = m.G1
	if ad != 0 {
		goto bX
	}
	dl = 29060
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk + dl
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dk+55638, b+64)
	a = m.M
bW:
	P = 0
	Q = 41
	R = dj
	S = o
	goto g
bX:
	dl = 107136
	goto bY
bS:
	ag = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		el = 1
		goto Y
	}
	gf = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gg = Fn2357(m, gf)
	a = m.M
	if !(0 <= gg) {
		aO = ag
		by = 41
		bz = A
		bA = p
		goto aE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		g = ag
		f = A
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		g = ag
		f = A
		goto h
	}
	dx = ag
	dy = A
	dz = p
	goto ai
bK:
	dA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto bL
	}
	h = g
	i = c
	j = d
	k = e
	l = 42
	n = f
	goto a
bM:
	gx = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[240])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dO == 0 {
		goto bZ
	}
	gz = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	t = gz
b0:
	if t != 0 {
		goto b1
	}
	h = g
	i = c
	j = d
	k = e
	l = 46
	n = f
	goto a
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G33
	if dF == gp {
		goto b2
	}
	gq = m.G5
	if B != gq {
		dG = m.G1
		gr = *(*int32)(unsafe.Add(a, uint32(dF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
		gs = m.G16
		gt = *(*int32)(unsafe.Add(a, uint32(gs)))
		gu = m.Env.PyErr_Format(m, gt, dG+28825, b+32)
		a = m.M
		aV = g
		aW = f
		aX = 44
		G = B
		goto v
	}
b2:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	gv = m.G34
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ah = Fn2257(m, gw, b+132, -2147483647, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto ao
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	aL = 43
	if ah == 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dK = 0
	Fn2299(m, ah, dK, dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dL {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dM
	if dM != 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = aL
	n = f
	goto a
bZ:
	gA = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	t = gA
	goto b0
b1:
	gB = m.G26
	if t == gB {
		goto ap
	}
	gC = m.G14
	if t == gC {
		goto ap
	}
	gD = m.G5
	if t != gD {
		goto b3
	}
ap:
	gE = m.G26
	dQ = base.B2i32(t == gE)
b4:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dQ == 0 {
		goto b5
	}
	gG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[240])))
	if aM == 0 {
		goto b6
	}
	gH = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, dT)
	a = m.M
	F = gH
b7:
	if F != 0 {
		goto b8
	}
	h = g
	i = c
	j = d
	k = e
	l = 47
	n = f
	goto a
b3:
	dP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dP {
		dQ = dP
		goto b4
	}
	P = g
	Q = 46
	R = f
	S = t
	goto g
b5:
	gJ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[241])))
	if aM == 0 {
		goto b9
	}
	gK = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, d0)
	a = m.M
	aN = gK
ca:
	if aN != 0 {
		goto cb
	}
	h = g
	i = c
	j = d
	k = e
	l = 48
	n = f
	goto a
b6:
	gI = m.Env.PyObject_GetAttr(m, f, dT)
	a = m.M
	F = gI
	goto b7
b8:
	dU = 0
	ai = Fn2358(m, F, dU, dU)
	a = m.M
	if ai == 0 {
		P = g
		Q = 47
		R = f
		S = F
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto ar
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	dX = 0
	Fn2299(m, ai, dX, dX)
	a = m.M
	bw = 47
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = bw
	n = f
	goto a
b9:
	gL = m.Env.PyObject_GetAttr(m, f, d0)
	a = m.M
	aN = gL
	goto ca
cb:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	gM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[21])))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if d4 == 0 {
		goto cc
	}
	gO = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	bx = gO
cd:
	if bx != 0 {
		goto ce
	}
	h = g
	i = c
	j = d
	k = aN
	l = 49
	n = f
	goto a
cc:
	gP = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	bx = gP
	goto cd
ce:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	N = g
	C = bx
	D = aN
	O = f
	goto bj
bk:
	gT = m.Env.PyObject_SetAttr(m, v, d7, z)
	a = m.M
	d9 = gT
	goto bl
bm:
	gU = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[242])))
	gV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if eb == 0 {
		goto cf
	}
	gW = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, v, ea, D)
	a = m.M
	ec = gW
cg:
	if 0 <= ec {
		goto ch
	}
	h = N
	i = c
	j = C
	k = D
	l = 51
	n = O
	goto a
cf:
	gX = m.Env.PyObject_SetAttr(m, v, ea, D)
	a = m.M
	ec = gX
	goto cg
ch:
	gY = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[243])))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if ee == 0 {
		goto ci
	}
	g0 = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, v, ed, C)
	a = m.M
	ef = g0
cj:
	if 0 <= ef {
		goto ck
	}
	h = N
	i = c
	j = C
	k = D
	l = 52
	n = O
	goto a
ci:
	g1 = m.Env.PyObject_SetAttr(m, v, ed, C)
	a = m.M
	ef = g1
	goto cj
ck:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		T = N
		U = c
		aj = C
		ak = D
		V = eg
		W = O
		goto n
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	T = N
	U = c
	aj = C
	ak = D
	V = ei
	W = O
	goto n
bs:
	er = 107136
	goto bt
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, fe, b, c, ff, fg, bR, fh, fi, fj, N, bS, bT, fk, fl, q int32
	var bU, bV, bW, bX, bY, fm, fn, i, bZ, a9, b0, b1, b2, b3, fo, fp int32
	var b4, b5, aD, b6, fq, b7, ba, b8, b9, ag, fr, fs, ft, fu, bb, ca int32
	var cb, cc, fv, fw, fx, aE, cd, bc, ce, bd, cf, cg, ah, ai, ch, ci int32
	var n, cj, ck, fy, be, E, aj, cl, fz, fA, cm, cn, co, cp, cq, w int32
	var p, fB, ak, fC, fD, bf, fE, fF, fG, fH, cr, bg, fI, fJ, cs, t int32
	var fK, fL, fM, fN, fO, bh, ct, cu, cv, fP, aF, fQ, fR, cw, aG, cx int32
	var cy, fS, cz, cA, aH, cB, cC, fT, fU, cD, aI, cE, bi, fV, fW, cF int32
	var fX, aJ, fY, fZ, f0, cG, f1, f2, cH, f3, f4, f5, cI, aK, cJ, cK int32
	var f6, f7, F, bj, f8, f9, ga, aL, cL, cM, cN, gb, cO, cP, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, cQ, cR, al, cS, gn, gp, cT int32
	var cU, aM, gq, cV, d, bk, am, x, gr, gs, cW, gt, bl, cX, bm, cY int32
	var bn, cZ, bo, c0, c1, gu, gv, gw, c2, c3, c4, c5, c6, gx, c7, aN int32
	var aO, c8, c9, O, da, db, gy, gz, r, dc, dd, G, u, de, df, gA int32
	var gB, h, dg, bp, dh, di, dj, dk, gC, gD, dl, dm, aP, dn, gE, do int32
	var bq, dp, dq, an, gF, gG, gH, gI, br, dr, ds, gJ, gK, gL, aQ, dt int32
	var bs, du, bt, dv, dw, ao, ap, dx, dy, o, dz, dA, gM, bu, y, aq int32
	var dB, gN, gO, dC, dD, dE, dF, dG, ar, as, bv, dH, dI, bw, dJ, dK int32
	var bx, v, by, dL, gP, dM, bz, dN, gQ, dO, gR, dP, bA, gS, dQ, gT int32
	var gU, H, dR, dS, dT, dU, dV, dW, P, dX, dY, gV, gW, s, dZ, d0 int32
	var bB, d1, gX, gY, gZ, g0, d2, d3, d4, d5, d6, d7, bC, g1, g2, d8 int32
	var aR, at, d9, aS, ea, g3, g4, bD, eb, g5, ec, aT, ed, ee, ef, eg int32
	var eh, ei, g6, ej, ek, g7, g8, g9, el, em, en, au, eo, ha, hb, ep int32
	var eq, aU, hc, er, es, k, bE, z, hd, he, et, hf, bF, eu, bG, ev int32
	var bH, ew, bI, ex, ey, hg, hh, hi, ez, eA, hj, hk, eB, bJ, eC, eD int32
	var eE, bK, hl, aV, eF, eG, hm, bL, hn, Q, eH, eI, ho, eJ, eK, eL int32
	var hp, hq, hr, R, S, T, U, eM, aW, hs, ht, hu, bM, hv, hw, hx int32
	var hy, hz, hA, hB, V, eN, eO, hC, eP, bN, eQ, eR, eS, eT, hD, eU int32
	var eV, hE, W, X, Y, I, J, K, L, eW, Z, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, hF, e1, e2, hG, hH, hI, av, aw, ax, bO, aX, aY int32
	var aZ, a0, a1, a2, e3, e4, ay, az, aA, aB, aC, a3, a4, a5, a6, a7 int32
	var e5, e6, A, B, C, D, e7, e8, e9, fa, fb, fc, e, f, g, hJ int32
	var fd, j, l, a8, hK, bP, bQ int32
	_, _, _, _, _, _ = fu, fx, gI, gL, g9, hI
	af = 0
	fe = m.G0
	b = fe - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ff {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	default:
		bP = b
		bQ = af
	}
B:
	m.G0 = bP + 112
	return bQ
r:
	hK = *(*int32)(unsafe.Add(a, uint32(a8)+100))
	bP = a8
	bQ = hK
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	Fn2602(m, j)
	a = m.M
	a8 = l
	goto r
a:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hJ == 0 {
		j = e
		l = f
		goto b
	}
	fd = m.G1
	Fn2761(m)
	a = m.M
	Fn2591(m, fd+16804, g, fd+2886)
	a = m.M
	j = e
	l = f
	goto b
f:
	if A == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if D == 0 {
		e = l0
		f = b
		g = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		e = l0
		f = b
		g = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		e = l0
		f = b
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = l0
	f = b
	g = B
	goto a
C:
	e5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e5 {
		A = a4
		B = a5
		C = a6
		D = a7
		goto f
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6
	if e6 != 0 {
		A = a4
		B = a5
		C = a6
		D = a7
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	A = a4
	B = a5
	C = a6
	D = a7
	goto f
i:
	if ay == 0 {
		A = az
		B = aA
		C = aB
		D = aC
		goto f
	}
	a3 = ay
	a4 = az
	a5 = aA
	a6 = aB
	a7 = aC
	goto C
D:
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e3 {
		ay = aX
		az = aY
		aA = aZ
		aB = a1
		aC = a2
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e4
	if e4 != 0 {
		ay = aX
		az = aY
		aA = aZ
		aB = a1
		aC = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = aX
	az = aY
	aA = aZ
	aB = a1
	aC = a2
	goto i
g:
	bO = 0
	aX = av
	aY = bO
	aZ = aw
	a0 = ax
	a1 = bO
	a2 = bO
	goto D
E:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto F
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	hF = Fn2729(m)
	a = m.M
	if hF != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if E != 0 {
		goto aC
	}
	e2 = 29060
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	hG = m.G34
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, e1+55638, b+80)
	a = m.M
aB:
	A = E
	B = 1085
	C = 0
	D = 0
	goto f
G:
	av = 0
	aw = 1106
	ax = eX
	goto g
h:
	if ac == 0 {
		ay = Z
		az = aa
		aA = ab
		aB = ad
		aC = ae
		goto i
	}
	aX = Z
	aY = aa
	aZ = ab
	a0 = ac
	a1 = ad
	a2 = ae
	goto D
c:
	eW = 0
	Z = eW
	aa = eW
	ab = I
	ac = J
	ad = K
	ae = L
	goto h
d:
	I = W
	J = X
	K = 0
	L = Y
	goto c
j:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < eV {
		j = l0
		l = b
		goto b
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = eV + 1
	j = l0
	l = b
	goto b
k:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		j = l0
		l = b
		goto b
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = eT + 1
	j = l0
	l = b
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ht = m.G11
	hu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[244])))
	if hs != ht {
		goto aE
	}
	hv = Fn2803(m, aW, bM)
	a = m.M
	V = hv
I:
	if V != 0 {
		goto aF
	}
	e = l0
	f = b
	g = 1114
	goto a
e:
	eM = 0
	Z = R
	aa = eM
	ab = S
	ac = T
	ad = eM
	ae = U
	goto h
J:
	if el == 0 {
		goto H
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	en = m.Env.PyList_New(m, em)
	a = m.M
	if en != 0 {
		goto aG
	}
	e = l0
	f = b
	g = 1105
	goto a
u:
	x = bk
K:
	if am != 0 {
		goto aH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gr != gs {
		goto aI
	}
	if cW <= x {
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(gt+x<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cX < 1073741824 {
		bn = bl
		cZ = cX
		goto L
	}
	bo = bl
M:
	c7 = bo
	aN = x + 1
aJ:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c7
	if aO == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = da + 1
aK:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	r = m.Env.PyObject_VectorcallMethod(m, gz, b+104, int32(-2147483647), db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	G = 0
	u = 1122
	if r == G {
		W = u
		X = d
		Y = G
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = de + 1
aL:
	df = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	h = m.Env.PyObject_VectorcallMethod(m, gB, b+104, int32(-2147483646), int32(0))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto w
	}
	bp = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		di = bp
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh
aM:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if h == 0 {
		W = u
		X = d
		Y = G
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gC = m.G13
	if dk == gC {
		goto aN
	}
	gD = m.G11
	if dk != gD {
		goto aO
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dl != 2 {
		an = dl
		goto O
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dn {
		do = dm
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dn + 1
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = gE
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dp <= 1073741823 {
		bt = bq
		dv = dp
		dw = aP
		goto P
	}
	ao = bq
	ap = aP
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		ar = ao
		as = ap
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy == 0 {
		dE = h
		dF = ao
		dG = ap
		goto R
	}
	ar = ao
	as = ap
m:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	dH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
T:
	bx = 1123
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v == 0 {
		W = bx
		X = d
		Y = G
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		dM = by
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = gP
aQ:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dM
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dN {
		dO = bz
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dO = gQ
aR:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dO
	gR = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[248])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dQ == 0 {
		goto aS
	}
	gT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bA, dP)
	a = m.M
	H = gT
aT:
	if H == 0 {
		R = v
		S = bx
		T = d
		U = G
		goto e
	}
	dR = 0
	dS = m.Env.PySequence_Contains(m, H, v)
	a = m.M
	if dR <= dS {
		goto aU
	}
	Z = v
	aa = H
	ab = bx
	ac = d
	ad = 0
	ae = dR
	goto h
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cB + 1
aW:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[249])))
	cD = m.Env.PyObject_VectorcallMethod(m, fU, b+104, int32(-2147483647), cC)
	a = m.M
	Fn2567(m, aH)
	a = m.M
	if cD != 0 {
		goto aX
	}
	e = l0
	f = b
	g = 1088
	goto a
U:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		goto aY
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cy + 1
aY:
	if aG == 0 {
		j = l0
		l = b
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cz {
		j = l0
		l = b
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cA
	if cA != 0 {
		j = l0
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	j = l0
	l = b
	goto b
n:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[250])))
	cw = Fn2740(m, aF, fR)
	a = m.M
	if 0 <= cw {
		goto aZ
	}
	e = l0
	f = b
	g = 1086
	goto a
V:
	if cv != 0 {
		goto U
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = fP
	goto n
o:
	cs = 1086
	t = m.Env.PyObject_RichCompare(m, p, ak, int32(3))
	a = m.M
	if t == 0 {
		e = l0
		f = b
		g = cs
		goto a
	}
	fK = m.G26
	if t == fK {
		goto W
	}
	fL = m.G14
	if t == fL {
		goto W
	}
	fM = m.G5
	if t != fM {
		goto a0
	}
W:
	fN = m.G26
	bh = base.B2i32(t == fN)
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if bh < 0 {
		e = l0
		f = b
		g = cs
		goto a
	}
	cv = bh
	goto V
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	if l2 == bg {
		goto a2
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d = cr
	bk = fJ
	am = fI
	goto u
az:
	if l2 != 0 {
		goto k
	}
	e = l0
	f = b
	g = 1115
	goto a
ay:
	if l2 != 0 {
		goto j
	}
	e = l0
	f = b
	g = 1112
	goto a
ax:
	fg = m.G5
	if l2 == fg {
		goto a3
	}
	bR = 1074
	if l2 == 0 {
		e = l0
		f = b
		g = bR
		goto a
	}
	fh = m.G1
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.Env.PyErr_SetString(m, fj, fh+38801)
	a = m.M
	e = l0
	f = b
	g = bR
	goto a
a3:
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bS + 1
a4:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	q = m.Env.PyObject_VectorcallMethod(m, fl, b+104, int32(-2147483647), bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	bW = 1085
	if q == 0 {
		e = l0
		f = b
		g = bW
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bX + 1
a5:
	bY = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	i = m.Env.PyObject_VectorcallMethod(m, fn, b+104, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto x
	}
	a9 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		b1 = a9
		goto a6
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0
a6:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if i == 0 {
		e = l0
		f = b
		g = bW
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = m.G13
	if b3 == fo {
		goto a7
	}
	fp = m.G11
	if b3 != fp {
		goto a8
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b4 != 2 {
		ag = b4
		goto Z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		b7 = b5
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b6 + 1
	fq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = fq
a9:
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if b8 <= 1073741823 {
		bd = ba
		cf = aD
		cg = b8
		goto aa
	}
	ah = ba
	ai = aD
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		w = ah
		p = ai
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci == 0 {
		co = ah
		cp = ai
		cq = i
		goto ac
	}
	w = ah
	p = ai
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	fB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[251])))
	fC = m.G5
	if ak != fC {
		goto ba
	}
	fD = m.G5
	if p != fD {
		goto o
	}
	aF = w
	goto n
ac:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	w = co
	p = cp
	goto p
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	E = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if E != 0 {
		goto bc
	}
	eY = 0
	goto E
ae:
	av = 0
	aw = 1085
	ax = i
	goto g
a8:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n != 0 {
		goto bb
	}
	goto ae
aa:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cg + 1
	ah = bd
	ai = cf
	goto ab
bd:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cd + 1
be:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741824 <= ce {
		ah = bc
		ai = aE
		goto ab
	}
	bd = bc
	cf = aE
	cg = ce
	goto aa
Z:
	if ag < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fr = m.G1
	fs = m.G34
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+106600, b+48)
	a = m.M
	goto ae
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b9 == 2 {
		goto bd
	}
	ag = b9
	goto Z
bf:
	bb = 0
	ca = 1085
	if ag < bb {
		av = bb
		aw = ca
		ax = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	cb = m.G1
	if ag == 1 {
		goto bg
	}
	cc = 29060
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	fv = m.G34
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cb+55638, b+64)
	a = m.M
	av = bb
	aw = ca
	ax = i
	goto g
bg:
	cc = 107136
	goto bh
bc:
	aj = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aj == 0 {
		eY = 1
		goto E
	}
	cl = 0
	fz = m.T0[be].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fA = Fn2728(m, fz, 2)
	a = m.M
	if !(cl <= fA) {
		a3 = aj
		a4 = E
		a5 = 1085
		a6 = n
		a7 = cl
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		w = aj
		p = E
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		w = aj
		p = E
		goto p
	}
	co = aj
	cp = E
	cq = n
	goto ac
ba:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fE = m.G25
	if bf == fE {
		goto o
	}
	fF = m.G27
	if bf != fF {
		goto bi
	}
	if p == ak {
		aF = w
		goto n
	}
	goto o
bi:
	fG = m.G33
	if bf != fG {
		goto o
	}
	if p == ak {
		aF = w
		goto n
	}
	fH = m.Env.PyUnicode_Equal(m, p, ak)
	a = m.M
	cv = base.B2i32(fH == 0)
	goto V
a2:
	I = 1127
	J = cr
	K = 0
	L = bg
	goto c
a0:
	fO = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bh = fO
	goto a1
aZ:
	if cw == 0 {
		goto aV
	}
	goto U
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	Fn2712(m, l1, b+96, b+92, b+88)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cE + 1
bj:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[252])))
	cF = m.Env.PyObject_VectorcallMethod(m, fW, b+104, int32(-2147483647), bi)
	a = m.M
	Fn2567(m, aI)
	a = m.M
	if cF == bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cF
	fX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2567(m, fX)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2567(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2567(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	f0 = m.G1
	cG = 1098
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[251])))
	cH = Fn2740(m, f1, f2)
	a = m.M
	if cH < aJ {
		e = l0
		f = b
		g = cG
		goto a
	}
	if cH == 0 {
		goto af
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[253])))
	cI = Fn2740(m, f4, f5)
	a = m.M
	if cI < 0 {
		e = l0
		f = b
		g = cG
		goto a
	}
	if cI == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	cK = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[255])))
	F = m.Env.PyObject_VectorcallMethod(m, f7, b+104, int32(-2147483646), int32(0))
	a = m.M
	Fn2567(m, aK)
	a = m.M
	if F != 0 {
		goto bm
	}
	e = l0
	f = b
	g = 1102
	goto a
af:
	cR = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cR != 0 {
		goto bn
	}
	e = l0
	f = b
	g = 1120
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	gj = m.G26
	if F == gj {
		goto ag
	}
	gk = m.G14
	if F == gk {
		goto ag
	}
	gl = m.G5
	if F != gl {
		goto bo
	}
ag:
	gm = m.G26
	el = base.B2i32(F == gm)
	goto J
bk:
	bj = 0
	Fn2567(m, bj)
	a = m.M
	Fn2567(m, bj)
	a = m.M
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn2713(m, l1, f9)
	a = m.M
	if ga == bj {
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cL
	if aL == cL {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		goto bq
	}
	gc = m.G5
	*(*int32)(unsafe.Add(a, uint32(gc))) = cP + 1
bq:
	Fn2567(m, gb)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2714(m, l1, gd, ge, gf)
	a = m.M
	j = l0
	l = b
	goto b
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2714(m, l1, gg, gh, gi)
	a = m.M
	e = l0
	f = b
	g = 1093
	goto a
bo:
	cQ = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= cQ {
		el = cQ
		goto J
	}
	e = l0
	f = b
	g = 1103
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cR
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gn = m.G11
	if cS == gn {
		goto br
	}
	gp = m.G13
	if cS != gp {
		goto bs
	}
br:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		cU = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cT + 1
	cU = 0
bt:
	d = al
	bk = 0
	am = cU
	goto u
bs:
	aM = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aM == 0 {
		e = l0
		f = b
		g = 1121
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	if cV != 0 {
		d = aM
		bk = -1
		am = cV
		goto u
	}
	av = 0
	aw = 1121
	ax = aM
	goto g
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto ai
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	ei = 0
	g6 = Fn2729(m)
	a = m.M
	if g6 != 0 {
		I = u
		J = d
		K = y
		L = ei
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ef
	ej = m.G1
	if y != 0 {
		goto bu
	}
	ek = 29060
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej + ek
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, ej+55638, b+32)
	a = m.M
	I = u
	J = d
	K = y
	L = ei
	goto c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eb {
		ec = bD
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eb + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = g5
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bP = b
	bQ = ec
	goto B
bx:
	I = 1125
	J = d
	K = 0
	L = bC
	goto c
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		j = l0
		l = b
		goto b
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = c6 + 1
	j = l0
	l = b
	goto b
aH:
	c0 = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		c7 = c0
		aN = x
		goto aJ
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto l
	}
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn2615(m, c1, gv)
	a = m.M
	if gw != 0 {
		goto by
	}
	c2 = 0
	I = 1121
	J = d
	K = c2
	L = c2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cZ + 1
	bo = bn
	goto M
aI:
	if cW <= x {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cY {
		bo = bm
		goto M
	}
	bn = bm
	cZ = cY
	goto L
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
R:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	ar = dF
	as = dG
	goto m
aO:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		R = h
		S = u
		T = d
		U = G
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto ak
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	gM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(gM)+112))
	y = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y != 0 {
		goto bz
	}
	ef = 0
	goto ah
P:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dv + 1
	ao = bt
	ap = dw
	goto Q
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dt + 1
bB:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	du = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= du {
		ao = bs
		ap = aQ
		goto Q
	}
	bt = bs
	dv = du
	dw = aQ
	goto P
O:
	if an < 3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gF = m.G1
	gG = m.G34
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, gF+106600, b)
	a = m.M
	R = h
	S = u
	T = d
	U = G
	goto e
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dq == 2 {
		goto bA
	}
	an = dq
	goto O
bC:
	br = 0
	if an < br {
		R = h
		S = u
		T = d
		U = br
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	dr = m.G1
	if an == 1 {
		goto bD
	}
	ds = 29060
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	gJ = m.G34
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, dr+55638, b+16)
	a = m.M
	R = h
	S = u
	T = d
	U = br
	goto e
bD:
	ds = 107136
	goto bE
bz:
	aq = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aq == 0 {
		ef = 1
		goto ah
	}
	dB = 0
	gN = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gO = Fn2728(m, gN, 2)
	a = m.M
	if !(dB <= gO) {
		Z = dB
		aa = aq
		ab = u
		ac = d
		ad = y
		ae = o
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		ar = aq
		as = y
		goto m
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		ar = aq
		as = y
		goto m
	}
	dE = o
	dF = aq
	dG = y
	goto R
aS:
	gU = m.Env.PyObject_GetAttr(m, bA, dP)
	a = m.M
	H = gU
	goto aT
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto al
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	if dS != 1 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dX + 1
bF:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dY
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	s = m.Env.PyObject_VectorcallMethod(m, gW, b+104, int32(-2147483647), dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	bB = 1124
	if s == 0 {
		d1 = 0
		I = bB
		J = d
		K = d1
		L = d1
		goto c
	}
	gX = m.G26
	if s == gX {
		goto ao
	}
	gY = m.G14
	if s == gY {
		goto ao
	}
	gZ = m.G5
	if s != gZ {
		goto bG
	}
ao:
	g0 = m.G26
	d5 = base.B2i32(s == g0)
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	if d5 != 0 {
		goto z
	}
	bC = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d8 = m.Env.PySequence_Contains(m, g1, g2)
	a = m.M
	if d8 < bC {
		W = bB
		X = d
		Y = bC
		goto d
	}
	if d8 != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if d9 <= aS {
		goto aq
	}
	if aS <= d9>>1 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ea + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aS + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(g3+aS<<2))) = aR
	x = aN
	goto K
bG:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d2 <= d3 {
		d5 = d3
		goto bH
	}
	d4 = 0
	Z = d4
	aa = s
	ab = bB
	ac = d
	ad = d4
	ae = d2
	goto h
aq:
	g4 = m.Env.PyList_Append(m, at, aR)
	a = m.M
	if g4 != -1 {
		x = aN
		goto K
	}
	goto bx
bu:
	ek = 107136
	goto bv
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ha = m.G11
	if eo == ha {
		goto bJ
	}
	hb = m.G13
	if eo != hb {
		goto bK
	}
bJ:
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ep {
		eq = 0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ep + 1
	eq = 0
bL:
	es = 0
	k = au
	bE = eq
bM:
	z = es
ar:
	if bE != 0 {
		goto bN
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hd != he {
		goto bO
	}
	if et <= z {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(hf+z<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if eu < 1073741824 {
		bH = bF
		ew = eu
		goto as
	}
	bI = bF
at:
	eE = bI
	bK = z + 1
bP:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eE
	Fn2567(m, hl)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eF {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	eG = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hm
	bL = 0
	hn = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[258])))
	Q = m.Env.PyObject_VectorcallMethod(m, hn, b+104, int32(-2147483646), bL)
	a = m.M
	Fn2567(m, aV)
	a = m.M
	eH = 1107
	if Q == bL {
		W = eH
		X = k
		Y = bL
		goto d
	}
	eI = 0
	ho = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eJ = Fn2716(m, Q, ho)
	a = m.M
	if eJ < eI {
		R = Q
		S = eH
		T = k
		U = eI
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	if eJ == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	z = bK
	goto ar
bK:
	aU = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aU == 0 {
		e = l0
		f = b
		g = 1106
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hc)+112))
	if er == 0 {
		eX = aU
		goto G
	}
	es = -1
	k = aU
	bE = er
	goto bM
q:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hj == 0 {
		goto H
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = Fn2798(m, l0, hk, b+100)
	a = m.M
	if eB == 1 {
		goto bS
	}
	if eB == 0 {
		goto bT
	}
	e = l0
	f = b
	g = 1112
	goto a
bN:
	ex = m.T0[bE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ex != 0 {
		eE = ex
		bK = z
		goto bP
	}
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto q
	}
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn2615(m, ey, hh)
	a = m.M
	if hi == 0 {
		eX = k
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(bH))) = ew + 1
	bI = bH
	goto at
bO:
	if et <= z {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+16+z<<2)))
	ev = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ev {
		bI = bG
		goto at
	}
	bH = bG
	ew = ev
	goto as
bT:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eD
	if eD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto j
bS:
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a8 = b
	goto r
bR:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hr = Fn2724(m, hp, hq)
	a = m.M
	if hr != -1 {
		z = bK
		goto ar
	}
	W = 1110
	X = k
	Y = 0
	goto d
aE:
	hw = m.G5
	if bM == hw {
		hx = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		hy = Fn2804(m, aW, hx)
		a = m.M
		V = hy
		goto I
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	hB = m.Env.PyObject_VectorcallMethod(m, hA, b+104, int32(-2147483646), int32(0))
	a = m.M
	V = hB
	goto I
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eP = Fn2798(m, l0, hC, b+100)
	a = m.M
	if eP == 1 {
		goto bU
	}
	if eP != 0 {
		e = l0
		f = b
		g = 1115
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto k
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eR
	if eR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto k
bU:
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a8 = b
	goto r
aC:
	e2 = 107136
	goto aD
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eW, b, eX, aW, aX, bs, eY, eZ, z, ao, e0, e1, e2, ap, bt int32
	var aY, bu, aq, A, e3, aZ, B, e4, bv, a0, ar, e5, e6, e7, bw, bx int32
	var by, a1, bz, e8, C, d, e, bA, bB, e9, a2, fa, Z, bC, bD, fb int32
	var fc, fd, bE, q, fe, bF, ff, bG, fg, fh, k, bH, bI, fi, fj, J int32
	var K, bJ, bK, a3, a4, bL, bM, t, D, as, at, bN, L, bO, bP, au int32
	var bQ, bR, bS, fk, bT, bU, E, fl, bV, bW, bX, bY, c, bZ, fm, b0 int32
	var b1, F, a5, b2, b3, a6, fn, u, a7, fo, av, a8, b4, b5, b6, b7 int32
	var b8, aa, b9, ca, cb, fp, aw, cc, cd, ce, cf, ax, cg, ch, a9, ci int32
	var cj, ay, fq, ba, G, fr, ck, bb, cl, bc, cm, fs, H, f, g, cn int32
	var co, ft, bd, fu, ab, cp, cq, fv, fw, fx, cr, fy, fz, be, cs, ct int32
	var fA, fB, l, fC, cu, fD, cv, fE, fF, n, az, cw, fG, fH, aA, aB int32
	var cx, cy, cz, cA, N, ac, cB, cC, fI, fJ, fK, fL, ad, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, fM, fN, O, fO, fP, o, ae, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, fQ, cU, fR, cV, fS, cW, cX, aC, aD, cY, cZ int32
	var p, c0, aE, c1, c2, c3, c4, c5, c6, P, aF, c7, c8, c9, Q, R int32
	var S, T, fT, da, fU, fV, fW, db, fX, fY, fZ, f0, i, dc, dd, de int32
	var df, f1, f2, f3, f4, f5, bf, dg, dh, f6, bg, di, aG, dj, dk, dl int32
	var dm, af, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aH, dy, dz int32
	var dA, dB, dC, bh, dD, dE, bi, f7, f8, dF, f9, ga, gb, gc, U, dG int32
	var dH, dI, dJ, dK, dL, h, dM, dN, dO, dP, dQ, dR, dS, dT, gd, bj int32
	var ge, ag, dU, dV, gf, gg, gh, bk, v, dW, gi, gj, gk, gl, dX, gm int32
	var dY, gn, gp, V, gq, gr, aI, aJ, dZ, d0, d1, d2, ah, d3, W, d4 int32
	var bl, d5, d6, d7, d8, d9, ea, eb, j, X, w, aK, ec, ed, ee, aL int32
	var ef, eg, eh, ei, ej, aM, ek, el, em, ai, gs, I, x, gt, en, gu int32
	var gv, gw, gx, gy, bm, eo, ep, bn, gz, eq, bo, er, gA, gB, bp, gC int32
	var aN, es, aO, et, eu, gD, ev, gE, ew, aP, ex, ey, ez, eA, gF, eB int32
	var gG, eC, gH, gI, aj, eD, aQ, eE, eF, eG, eH, aR, eI, eJ, r, s int32
	var aS, eK, eL, ak, Y, aT, eM, eN, aU, eO, eP, eQ, bq, al, am, eR int32
	var eS, y, aV, eT, eU, eV, an int32
	var gJ int64
	_, _, _ = e2, e7, gk
	br = 0
	eW = m.G0
	b = eW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	eX = m.G1
	gJ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	if l3 == br {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto b
	}
	if aW == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 18622
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 107136
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+106516, b+16)
	a = m.M
b:
	eV = m.G1
	Fn3396(m, eV+18599, 198, eV+2957)
	a = m.M
	an = 0
h:
	m.G0 = b + 96
	return an
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[261])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[262])))
	fa = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a2, fa)
	a = m.M
	if Z == bA {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bC {
		q = Z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC + 1
	q = Z
aa:
	fe = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[263])))
	ff = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bG == 0 {
		goto aM
	}
	fg = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, q, bF)
	a = m.M
	k = fg
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ab
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G32
	if fi == fj {
		goto aO
	}
	t = 0
	D = k
	as = aq
	at = -2147483648
l:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	L = Fn3393(m, D, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == bN {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto ac
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	if L == bS {
		j = au
		goto a
	}
	fk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[264])))
	E = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if E == 0 {
		goto aP
	}
	fl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+136))
	if bV != 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		c = E
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bW + 1
	c = E
ad:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	fm = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[265])))
	F = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if F == bZ {
		goto aR
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+136))
	if b2 != 0 {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		u = F
		a7 = a5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b3 + 1
	u = F
	a7 = a5
ae:
	fo = m.G32
	if a7 == fo {
		goto aT
	}
	b8 = 0
	aa = u
	b9 = aq
	ca = -2147483648
aU:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	fp = Fn3393(m, aa, b9, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fp
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == cb {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto af
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ci {
		goto ah
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj
	if cj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	ba = fq
aV:
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	if G == 0 {
		goto aW
	}
	fr = m.G5
	if G != fr {
		goto aX
	}
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ck != 0 {
		ba = ck
		goto aV
	}
	bb = 0
	H = bb
	f = bb
	g = bb
aY:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[261])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[262])))
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bd, fu)
	a = m.M
	if ab == cn {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		l = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	l = ab
ai:
	fC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[266])))
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cv == 0 {
		goto a0
	}
	fE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l, cu)
	a = m.M
	n = fE
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto a2
	}
	if 1073741823 < az {
		goto aj
	}
	cw = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = m.G32
	if fG == fH {
		goto a3
	}
	N = 0
	ac = n
	cB = aq
	cC = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fI = m.G61
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	ad = Fn3393(m, ac, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if N == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if ad == cH {
		goto a5
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto al
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	cK = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[269])))
	O = Fn3390(m, fN, b+72, 1)
	a = m.M
	if O != 0 {
		goto a6
	}
	p = 204
c:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == c0 {
		P = p
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		P = p
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 == 0 {
		c5 = aE
		c6 = p
		goto am
	}
	P = p
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	c9 = m.G1
	Fn3396(m, c9+18599, P, c9+2957)
	a = m.M
	Fn3496(m, ay, b+92, b+88, b+84)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if da != 0 {
		goto a7
	}
	fU = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fU
an:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	if i == 0 {
		goto r
	}
	f1 = m.G26
	if i == f1 {
		goto aq
	}
	f2 = m.G14
	if i == f2 {
		goto aq
	}
	f3 = m.G5
	if i != f3 {
		goto a8
	}
aq:
	f4 = m.G26
	bf = base.B2i32(i == f4)
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if bf < 0 {
		goto r
	}
	if bf != 0 {
		goto ba
	}
	f6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3421(m, f6, Q, R, S)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
r:
	di = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aG == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	af = 0
	if f == af {
		j = af
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		j = af
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		j = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = af
a:
	X = j
	w = 0
as:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == ee {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto v
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	if X == eh {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto w
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ej
	if ej != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ek {
		goto x
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = el
	if el != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	ai = *(*int32)(unsafe.Add(a, uint32(A)+88))
	gs = m.G3
	if ai == em {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	if I != x {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aO = ai
bc:
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	gD = m.G14
	ev = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ev {
		goto bd
	}
	gE = m.G14
	*(*int32)(unsafe.Add(a, uint32(gE))) = ev + 1
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = C
	if aP == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	gF = m.G14
	if e == 0 {
		aj = gF
		goto B
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G14
	if 1073741823 < eB {
		aj = gG
		goto B
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	gH = m.G14
	if eC != 0 {
		aj = gH
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G14
	aj = gI
B:
	if w != 0 {
		al = aj
		am = w
		goto C
	}
	y = aj
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		an = y
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eT {
		an = y
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eU
	if eU != 0 {
		an = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	an = y
	goto h
be:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = by + 1
bf:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bz + 1
bg:
	e8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	d = a1
	e = e8
	goto Z
bh:
	if z == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
D:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	aq = b + 76
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = e3
bi:
	B = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if B == 0 {
		goto bj
	}
	e4 = m.G5
	if B != e4 {
		goto be
	}
bj:
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bv != 0 {
		aZ = bv
		goto bi
	}
	a0 = 0
	C = a0
	d = a0
	e = a0
	goto Z
X:
	if l2 != 1 {
		goto aK
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aY = ap
	goto D
Y:
	eY = m.G1
	eZ = Fn3498(m, l3, l1+l2<<2, b+72, b+68, l2, aW, eY+18622)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eZ < 0 {
		goto bh
	}
	if l2 != 0 {
		aY = z
		goto D
	}
	if z != 0 {
		aY = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 18622
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 107136
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+106516, b+48)
	a = m.M
	goto b
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	goto Y
C:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		y = al
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		y = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = al
	goto j
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	eQ = m.G1
	Fn3396(m, eQ+18599, ak, eQ+2957)
	a = m.M
	bq = 0
	if Y == bq {
		y = bq
		goto j
	}
	al = bq
	am = Y
	goto C
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		ak = r
		Y = s
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		ak = r
		Y = s
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eL
	if eL != 0 {
		ak = r
		Y = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ak = r
	Y = s
	goto g
at:
	j = 0
	goto a
aL:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto bm
	}
	fb = m.G20
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bD, fc)
	a = m.M
	if fd == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	bE = Fn3399(m, a2)
	a = m.M
	if bE == 0 {
		goto at
	}
	q = bE
	goto aa
aM:
	fh = m.Env.PyObject_GetAttr(m, q, bF)
	a = m.M
	k = fh
	goto aN
aO:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
bn:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a3 = 1
	a4 = b + 72
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = J
	D = K
	as = a4
	at = a3
	goto l
e:
	if d == 0 {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[261])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[270])))
	ge = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bj, ge)
	a = m.M
	if ag == dS {
		goto bp
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dU {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	v = ag
br:
	if h != 0 {
		goto bs
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 97834
	gi = m.G43
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dW+10539, b)
	a = m.M
	r = 207
	s = 0
	goto d
au:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	h = dK
	goto e
J:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if U != 0 {
		goto bt
	}
	X = 0
	w = o
	goto as
bu:
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+14034)
	a = m.M
	if f8 != 0 {
		goto aw
	}
	dF = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		U = dF
		goto J
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto aw
	}
	ga = m.G1
	gb = m.G24
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+53068)
	a = m.M
aw:
	U = 0
	goto J
am:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	P = c6
	goto f
a2:
	if 1073741823 < az {
		P = 203
		goto f
	}
	c3 = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	c4 = 203
	if c3 != 0 {
		P = c4
		goto f
	}
	c5 = l
	c6 = c4
	goto am
aP:
	fA = m.G4
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetObject(m, fB, bU)
	a = m.M
	j = au
	goto a
aQ:
	bX = 0
	bY = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, E, L, bT)
	a = m.M
	if bY == bX {
		X = au
		w = bX
		goto as
	}
	c = bY
	goto ad
o:
	be = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		j = be
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		j = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = be
	goto a
aR:
	fy = m.G4
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.Env.PyErr_SetObject(m, fz, b1)
	a = m.M
	goto o
aS:
	a6 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, F, L, b0)
	a = m.M
	if a6 == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	u = a6
	a7 = fn
	goto ae
aT:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
bv:
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto ax
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	b8 = av
	aa = a8
	b9 = b + 72
	ca = 1
	goto aU
aX:
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cl + 1
bx:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cm + 1
by:
	fs = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	f = fs
	g = bc
	goto aY
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ay
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cq, fw)
	a = m.M
	if fx != 0 {
		goto bz
	}
	p = 203
	goto c
ay:
	cr = Fn3399(m, bd)
	a = m.M
	if cr != 0 {
		l = cr
		goto ai
	}
	p = 203
	goto c
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
a0:
	fF = m.Env.PyObject_GetAttr(m, l, cu)
	a = m.M
	n = fF
	goto a1
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx + 1
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto az
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	N = aA
	ac = aB
	cB = b + 72
	cC = 3
	goto a4
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		p = aD
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	if cZ != 0 {
		p = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	p = aD
	goto c
a5:
	cW = 203
	cX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cX == 0 {
		p = cW
		goto c
	}
	aC = cX
	aD = cW
	goto aA
a6:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[268])))
	o = Fn3391(m, O, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		aC = O
		aD = 204
		goto aA
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	if ae == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto aB
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if g == cN {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[271])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if cV != 0 {
		goto bu
	}
	fS = m.Env.PyObject_Call(m, c, cU, int32(0))
	a = m.M
	U = fS
	goto J
ba:
	if Q == 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	if R == dr {
		goto P
	}
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	if S == du {
		goto Q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	if aH == dy {
		goto R
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bh = 0
	if f == bh {
		h = bh
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		h = bh
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	bi = 0
	if dE == bi {
		dK = bi
		dL = f
		goto au
	}
	h = bi
	goto e
a7:
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+14034)
	a = m.M
	if fW != 0 {
		goto aC
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		i = db
		goto an
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto aC
	}
	fY = m.G1
	fZ = m.G24
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+53068)
	a = m.M
aC:
	i = 0
	goto an
a8:
	f5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	bf = f5
	goto a9
bt:
	dI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dI {
		h = o
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ
	if dJ != 0 {
		h = o
		goto e
	}
	dK = o
	dL = U
	goto au
T:
	ak = 207
	Y = h
	goto g
bp:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	gf = m.G20
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, dV, gg)
	a = m.M
	if gh != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto T
aD:
	bk = Fn3399(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	if bk == 0 {
		goto T
	}
	v = bk
	goto br
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bs:
	gl = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[272])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dY == 0 {
		goto bD
	}
	gn = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, h, dX)
	a = m.M
	V = gn
bE:
	if V != 0 {
		goto bF
	}
	r = 207
	s = h
	goto d
bD:
	gp = m.Env.PyObject_GetAttr(m, h, dX)
	a = m.M
	V = gp
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G32
	if gq == gr {
		goto bG
	}
	ah = v
	d3 = -2147483646
	W = 0
	d4 = aq
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	bl = Fn3393(m, ah, d4, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	if W == 0 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto aE
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	if bl == eb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	al = bl
	am = h
	goto C
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ + 1
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ah = aJ
	d3 = 3
	W = aI
	d4 = b + 72
	goto bH
i:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = C
	if aQ == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto V
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto W
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	aR = 202
	if e == 0 {
		r = aR
		s = w
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		r = aR
		s = w
		goto d
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		r = aR
		s = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = aR
	s = w
	goto d
bb:
	gt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gt)+84))
	if en&67108864 == 0 {
		goto bK
	}
	gu = Fn3505(m, I, x)
	a = m.M
	bp = gu
aH:
	if bp == 0 {
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aN = gC
aI:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = es
	if aN == es {
		goto y
	}
	aO = aN
	goto bc
bK:
	gv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+84))
	if -1 < gw {
		goto k
	}
	if -1 < en {
		goto k
	}
	gx = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gx&1073741824 == 0 {
		goto k
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gy&64 == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bm == 0 {
		goto bL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if eo < 1 {
		goto i
	}
	ep = eo
	bn = bm + 16
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gz == x {
		aN = ai
		goto aI
	}
	eq = ep + -1
	if eq == 0 {
		goto i
	}
	ep = eq
	bn = bn + 4
	goto bM
k:
	gB = m.Env.PyErr_GivenExceptionMatches(m, I, x)
	a = m.M
	bp = gB
	goto aH
bL:
	bo = I
bN:
	if bo == 0 {
		goto bO
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if er != x {
		bo = er
		goto bN
	}
	aN = ai
	goto aI
bO:
	gA = m.G23
	bp = base.B2i32(x == gA)
	goto aH
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, fD, b, b4, ak, fE, bh, N, fF, b5, bi, b6, bj, b7, fG, O int32
	var d, e, b8, fH, b9, fI, A, fJ, fK, f, al, ca, cb, cc, fL, fM int32
	var cd, fN, fO, ce, fP, fQ, bk, cf, cg, ch, ci, bl, cj, ck, cl, cm int32
	var cn, aI, p, bm, co, fR, c, fS, P, fT, l, fU, fV, fW, am, bn int32
	var bo, cp, cq, bp, bq, cr, br, fX, bs, cs, fY, ct, bt, cu, bu, bv int32
	var cv, cw, bw, cx, fZ, g, aJ, f0, f1, cy, cz, cA, aK, f2, bx, Q int32
	var f3, cB, by, cC, bz, cD, f4, ab, q, r, cE, f5, f6, R, cF, f7 int32
	var f8, h, cG, cH, cI, cJ, cK, cL, cM, cN, aL, f9, bA, S, ga, cO int32
	var bB, cP, bC, cQ, gb, ac, s, t, cR, gc, gd, B, ge, gf, u, an int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aM int32
	var c7, c8, c9, aN, da, db, dc, aO, dd, de, df, aP, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, C, dp, gg, aQ, T, D, gh, dq, gi, gj, gk int32
	var gl, gm, bD, dr, bE, ds, gn, dt, bF, du, gp, gq, bG, aR, gr, bH int32
	var gs, ao, dv, dw, gt, gu, gv, dx, v, gw, dy, gx, dz, gy, gz, n int32
	var bI, dA, dB, dC, gA, bJ, gB, ap, dD, dE, gC, gD, gE, dF, ad, gF int32
	var gG, aq, ar, dG, dH, bK, dI, dJ, aS, E, U, aT, dK, aU, dL, dM int32
	var dN, dO, dP, dQ, bL, dR, dS, dT, gH, bM, gI, as, dU, dV, gJ, gK int32
	var gL, dW, ae, bN, gM, gN, at, dX, dY, aV, au, gO, dZ, d0, av, aw int32
	var w, x, y, d1, aW, d2, d3, d4, d5, d6, d7, bO, bP, bQ, bR, d8 int32
	var aX, aY, aZ, a0, a1, d9, ea, F, V, W, X, eb, a2, ec, ed, ee int32
	var a3, ef, eg, eh, ei, ej, ek, el, em, gP, af, Y, G, gQ, en, gR int32
	var gS, gT, gU, gV, bS, eo, bT, ep, gW, eq, bU, er, gX, gY, bV, a4 int32
	var gZ, bW, g0, ax, es, et, g1, g2, g3, eu, z, g4, ev, g5, ew, g6 int32
	var g7, o, bX, ex, ey, ez, g8, bY, g9, ay, eA, eB, ha, hb, hc, eC int32
	var ag, hd, he, az, aA, eD, eE, bZ, eF, eG, Z, a5, H, a6, eH, a7 int32
	var eI, eJ, eK, eL, eM, eN, b0, eO, eP, eQ, hf, b1, hg, aB, eR, eS int32
	var hh, hi, hj, eT, ah, b2, hk, hl, aC, eU, eV, a8, aD, hm, eW, eX int32
	var aE, aF, i, j, k, eY, a9, eZ, e0, e1, e2, e3, e4, I, J, aG int32
	var aH, e5, ba, e6, e7, e8, e9, fa, fb, bb, fc, fd, bc, fe, ff, bd int32
	var fg, fh, be, fi, fj, bf, fk, fl, bg, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, K, L, fw, fx, fy, ai, b3, aj, fz, fA, fB, fC int32
	aa = 0
	fD = m.G0
	b = fD - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	b4 = b + 4
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bh = fE
aN:
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	if N == 0 {
		goto aO
	}
	fF = m.G5
	if N != fF {
		goto aP
	}
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if b5 != 0 {
		bh = b5
		goto aN
	}
	bi = 0
	O = bi
	d = bi
	e = bi
aQ:
	b8 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	b9 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[274])))
	A = Fn4651(m, fI, b, 1)
	a = m.M
	if A == b9 {
		goto g
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[273])))
	f = Fn4652(m, A, fK)
	a = m.M
	if f == 0 {
		goto aR
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if al == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto ag
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[275])))
	if fM == cc {
		goto ah
	}
	cd = 133
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[276])))
	ce = Fn4919(m, f, fO)
	a = m.M
	if 0 <= ce {
		goto aS
	}
	aI = cd
	p = f
ai:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	co = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	if co == bm {
		c = b9
		goto aT
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)+4))
	c = fR
aT:
	fS = m.G3
	P = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = m.G12
	if c == P {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(fT)))
	if c == l {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	if -1 < fV {
		goto aj
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fW&64 == 0 {
		goto aj
	}
	if P == 0 {
		goto aU
	}
	am = 1
	if c == P {
		g = am
		goto a
	}
	if c == l {
		g = am
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bn != 0 {
		goto aV
	}
	bo = c
aW:
	if bo == 0 {
		goto aX
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cp != P {
		bo = cp
		goto aW
	}
	g = am
a:
	aJ = g
n:
	cy = aJ
aY:
	if cy != 0 {
		goto h
	}
	cz = 0
	I = cz
	J = cz
	aG = aI
	aH = p
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = O
	if ba == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bc == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
t:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if be == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bf == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	fs = m.G1
	Fn4659(m, fs+77575, aG, fs+1823)
	a = m.M
	ft = 0
	ai = ft
	b3 = ft
	aj = aH
ak:
	if aj == 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fz {
		goto z
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fA
	if fA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if ai == 0 {
		goto A
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fB {
		goto A
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fC
	if fC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	m.G0 = b + 32
	return b3
aP:
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b7 + 1
a0:
	fG = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	d = bj
	e = fG
	goto aQ
d:
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx <= 1073741823 {
		goto a1
	}
	ai = K
	b3 = fw
	aj = L
	goto ak
al:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = fu
	L = fv
	goto d
g:
	aI = 130
	p = 0
	goto ai
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto g
ah:
	if d == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if O == 0 {
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto C
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	bl = 0
	if e == bl {
		K = bl
		L = f
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		K = bl
		L = f
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	cl = 0
	if ck != 0 {
		K = cl
		L = f
		goto d
	}
	fu = cl
	fv = f
	goto al
aS:
	if ce != 0 {
		goto ah
	}
	fP = m.G12
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bk = 0
	Fn4693(m, fQ, bk, bk, bk)
	a = m.M
	aI = cd
	p = f
	goto ai
h:
	cA = m.G1
	Fn4659(m, cA+77575, aI, cA+1823)
	a = m.M
	Fn4920(m, ak, b+28, b+24, b+20)
	a = m.M
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bx = f2
a2:
	Q = *(*int32)(unsafe.Add(a, uint32(bx)))
	if Q == 0 {
		goto a3
	}
	f3 = m.G5
	if Q != f3 {
		goto a4
	}
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if cB != 0 {
		bx = cB
		goto a2
	}
	by = 0
	ab = by
	q = by
	r = by
a5:
	cE = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[277])))
	R = Fn4651(m, f6, b, 1)
	a = m.M
	if R != 0 {
		goto a6
	}
	cF = 0
	bO = 137
	bP = p
	bQ = cF
	bR = cF
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d8 == 0 {
		F = bO
		V = bP
		W = bQ
		X = bR
		goto D
	}
	aX = d8
	aY = bO
	aZ = bP
	a0 = bQ
	a1 = bR
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d9 {
		F = aY
		V = aZ
		W = a0
		X = a1
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ea
	if ea != 0 {
		F = aY
		V = aZ
		W = a0
		X = a1
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	F = aY
	V = aZ
	W = a0
	X = a1
D:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == eb {
		goto E
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ed
	if ed != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ee
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == ee {
		goto F
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
F:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if W == eh {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if X == 0 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	gP = m.G3
	af = 0
	if em != 0 {
		goto a9
	}
	i = af
	j = 0
	k = F
b:
	eY = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ab
	if a9 == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if r == 0 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e3 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e4
	if e4 != 0 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = i
	J = j
	aG = k
	aH = V
	goto i
aj:
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c, P)
	a = m.M
	if f0 != 0 {
		goto h
	}
	f1 = m.Env.PyErr_GivenExceptionMatches(m, c, l)
	a = m.M
	cy = f1
	goto aY
aU:
	ct = 1
	if c == l {
		g = ct
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bt == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if 1 <= cu {
		goto bb
	}
	aJ = 0
	goto n
aX:
	fX = m.G23
	if P == fX {
		g = am
		goto a
	}
	bs = c
bc:
	if bs == 0 {
		goto bd
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if cs != l {
		bs = cs
		goto bc
	}
	g = am
	goto a
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if !(1 <= cq) {
		aJ = 0
		goto n
	}
	bp = bn + 16
	bq = cq + -1
be:
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = base.B2i32(cr == P) | base.B2i32(cr == l)
	if br != 0 {
		g = br
		goto a
	}
	if bq != 0 {
		bp = bp + 4
		bq = bq + -1
		goto be
	}
	g = br
	goto a
bd:
	fY = m.G23
	aJ = base.B2i32(l == fY)
	goto n
ba:
	bw = c
bf:
	if bw == 0 {
		goto bg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if cx != l {
		bw = cx
		goto bf
	}
	g = ct
	goto a
bb:
	bu = bt + 16
	bv = cu + -1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(bu)))
	cw = base.B2i32(cv == l)
	if cv == l {
		g = cw
		goto a
	}
	if bv != 0 {
		bu = bu + 4
		bv = bv + -1
		goto bh
	}
	g = cw
	goto a
bg:
	fZ = m.G23
	g = base.B2i32(l == fZ)
	goto a
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
bi:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
bj:
	f4 = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	ab = Q
	q = bz
	r = f4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[273])))
	h = Fn4652(m, R, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		cG = 0
		aX = R
		aY = 137
		aZ = p
		a0 = cG
		a1 = cG
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cH + 1
bk:
	if p == 0 {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto am
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	bA = f9
bl:
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	if S == 0 {
		goto bm
	}
	ga = m.G5
	if S != ga {
		goto bn
	}
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cO != 0 {
		bA = cO
		goto bl
	}
	bB = 0
	ac = bB
	s = bB
	t = bB
bo:
	cR = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[279])))
	B = Fn4651(m, gd, b, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[278])))
	u = Fn4652(m, B, gf)
	a = m.M
	if u == 0 {
		goto bp
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	if an == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto ao
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	if s == cU {
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if ac == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if q == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if ab == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN == c9 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = db
	if db != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aO == dc {
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	df = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = O
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	if aP == dg {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if e == 0 {
		K = u
		L = h
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		K = u
		L = h
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm == 0 {
		fu = u
		fv = h
		goto al
	}
	K = u
	L = h
	goto d
bn:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cP + 1
bq:
	bC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cQ + 1
br:
	gb = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ac = S
	s = bC
	t = gb
	goto bo
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	dp = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	gg = m.G3
	aQ = 143
	if dp != 0 {
		goto bs
	}
	w = aQ
	x = 0
	y = C
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ac
	if aW == 0 {
		goto X
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	bO = w
	bP = h
	bQ = x
	bR = y
	goto a7
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
bs:
	T = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	D = *(*int32)(unsafe.Add(a, uint32(gg)))
	if T == D {
		goto aa
	}
	gh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if dq&67108864 == 0 {
		goto bt
	}
	gi = Fn4921(m, T, D)
	a = m.M
	bG = gi
ap:
	if bG == 0 {
		w = aQ
		x = 0
		y = C
		goto c
	}
aa:
	aR = m.G1
	Fn4659(m, aR+77575, 143, aR+1823)
	a = m.M
	Fn4920(m, aL, b+16, b+12, b+8)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[280])))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[281])))
	gs = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bH, gs)
	a = m.M
	if ao == 0 {
		goto bu
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		v = ao
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	v = ao
aq:
	gw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[282])))
	gx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dz == 0 {
		goto bv
	}
	gy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, v, dy)
	a = m.M
	n = gy
bw:
	bI = 147
	if n == 0 {
		w = bI
		x = v
		y = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	dC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[280])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[283])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if ap == 0 {
		goto bx
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		ad = ap
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
	ad = ap
as:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G32
	if gF == gG {
		goto by
	}
	aS = b4
	E = 0
	U = n
	aT = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	dK = 0
	aU = Fn4655(m, U, aS, aT, dK)
	a = m.M
	if E == dK {
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto ac
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	bL = 0
	if aU == bL {
		av = bI
		aw = bL
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
av:
	dT = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[280])))
	bM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[283])))
	gI = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bM, gI)
	a = m.M
	if as == 0 {
		goto bz
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		ae = as
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dU + 1
	ae = as
aw:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	gM = m.G6
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	at = Fn4655(m, gN, b+4, -2147483647, bN)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ax:
	aV = 148
	if at != 0 {
		goto bA
	}
	w = aV
	x = 0
	y = bN
	goto c
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto k
	}
	if -1 < dq {
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if gl&1073741824 == 0 {
		goto k
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if gm&64 == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bD == 0 {
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= dr {
		goto bC
	}
	w = aQ
	x = 0
	y = C
	goto c
k:
	gq = m.Env.PyErr_GivenExceptionMatches(m, T, D)
	a = m.M
	bG = gq
	goto ap
bB:
	bF = T
bD:
	if bF == 0 {
		goto bE
	}
	du = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if du == D {
		goto aa
	}
	bF = du
	goto bD
bC:
	bE = bD + 16
	ds = dr
bF:
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gn == D {
		goto aa
	}
	dt = ds + -1
	if dt != 0 {
		bE = bE + 4
		ds = dt
		goto bF
	}
	w = aQ
	x = 0
	y = C
	goto c
bE:
	gp = m.G23
	bG = base.B2i32(D == gp)
	goto ap
ay:
	w = 147
	x = 0
	y = C
	goto c
bu:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bG
	}
	gt = m.G20
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dw, gu)
	a = m.M
	if gv == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dx = Fn4666(m, bH)
	a = m.M
	if dx == 0 {
		goto ay
	}
	v = dx
	goto aq
bv:
	gz = m.Env.PyObject_GetAttr(m, v, dy)
	a = m.M
	n = gz
	goto bw
az:
	w = bI
	x = 0
	y = n
	goto c
bx:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bH
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dE, gD)
	a = m.M
	if gE == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dF = Fn4666(m, bJ)
	a = m.M
	if dF == 0 {
		goto az
	}
	ad = dF
	goto as
by:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dG + 1
bI:
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dH + 1
bJ:
	bK = 2
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		aS = b
		E = ar
		U = aq
		aT = bK
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		aS = b
		E = ar
		U = aq
		aT = bK
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = b
	E = ar
	U = aq
	aT = bK
	goto ab
e:
	w = av
	x = aw
	y = 0
	goto c
aA:
	av = 148
	aw = bL
	goto e
bz:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bK
	}
	gJ = m.G20
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, dV, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dW = Fn4666(m, bM)
	a = m.M
	if dW == 0 {
		goto aA
	}
	ae = dW
	goto aw
bA:
	au = 0
	gO = m.G5
	Fn4693(m, at, au, au, gO)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		av = aV
		aw = au
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		av = aV
		aw = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	av = aV
	aw = au
	goto e
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(em)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gP)))
	if Y == G {
		goto ad
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gQ)+84))
	if en&67108864 == 0 {
		goto bL
	}
	gR = Fn4921(m, Y, G)
	a = m.M
	bV = gR
aB:
	if bV == 0 {
		i = af
		j = 0
		k = F
		goto b
	}
ad:
	a4 = m.G1
	Fn4659(m, a4+77575, F, a4+1823)
	a = m.M
	Fn4920(m, aK, b+8, b+12, b+16)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[280])))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[281])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bW, g0)
	a = m.M
	if ax == 0 {
		goto bM
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		z = ax
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = es + 1
	z = ax
aC:
	g4 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[282])))
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if ew == 0 {
		goto bN
	}
	g6 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, z, ev)
	a = m.M
	o = g6
bO:
	bX = 150
	if o == 0 {
		i = af
		j = z
		k = bX
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	ez = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[280])))
	bY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[284])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bY, g9)
	a = m.M
	if ay == 0 {
		goto bP
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eA {
		ag = ay
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA + 1
	ag = ay
aE:
	hd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	he = m.G32
	if hd == he {
		goto bQ
	}
	Z = o
	a5 = b4
	H = 0
	a6 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	eH = 0
	a7 = Fn4655(m, Z, a5, a6, eH)
	a = m.M
	if H == eH {
		goto af
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto af
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto aF
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	b0 = 0
	if a7 == b0 {
		aE = b0
		aF = bX
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	eQ = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[280])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[284])))
	hg = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hf, b1, hg)
	a = m.M
	if aB == 0 {
		goto bR
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eR {
		ah = aB
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR + 1
	ah = aB
aI:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	hk = m.G6
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	aC = Fn4655(m, hl, b+4, -2147483647, b2)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	a8 = 151
	if aC != 0 {
		goto bS
	}
	i = b2
	j = 0
	k = a8
	goto b
bL:
	gS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+84))
	if -1 < gT {
		goto l
	}
	if -1 < en {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if gU&1073741824 == 0 {
		goto l
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gV&64 == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bS == 0 {
		goto bT
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= eo {
		goto bU
	}
	i = af
	j = 0
	k = F
	goto b
l:
	gY = m.Env.PyErr_GivenExceptionMatches(m, Y, G)
	a = m.M
	bV = gY
	goto aB
bT:
	bU = Y
bV:
	if bU == 0 {
		goto bW
	}
	er = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if er == G {
		goto ad
	}
	bU = er
	goto bV
bU:
	bT = bS + 16
	ep = eo
bX:
	gW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gW == G {
		goto ad
	}
	eq = ep + -1
	if eq != 0 {
		bT = bT + 4
		ep = eq
		goto bX
	}
	i = af
	j = 0
	k = F
	goto b
bW:
	gX = m.G23
	bV = base.B2i32(G == gX)
	goto aB
aK:
	i = af
	j = 0
	k = 150
	goto b
bM:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto bY
	}
	g1 = m.G20
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, et, g2)
	a = m.M
	if g3 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eu = Fn4666(m, bW)
	a = m.M
	if eu == 0 {
		goto aK
	}
	z = eu
	goto aC
bN:
	g7 = m.Env.PyObject_GetAttr(m, z, ev)
	a = m.M
	o = g7
	goto bO
aL:
	i = o
	j = 0
	k = bX
	goto b
bP:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bZ
	}
	ha = m.G20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, eB, hb)
	a = m.M
	if hc == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eC = Fn4666(m, bY)
	a = m.M
	if eC == 0 {
		goto aL
	}
	ag = eC
	goto aE
bQ:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eE + 1
b1:
	bZ = 2
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		Z = az
		a5 = b
		H = aA
		a6 = bZ
		goto ae
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		Z = az
		a5 = b
		H = aA
		a6 = bZ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Z = az
	a5 = b
	H = aA
	a6 = bZ
	goto ae
f:
	i = 0
	j = aE
	k = aF
	goto b
aM:
	aE = b0
	aF = 151
	goto f
bR:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto b2
	}
	hh = m.G20
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, eS, hi)
	a = m.M
	if hj == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eT = Fn4666(m, b1)
	a = m.M
	if eT == 0 {
		goto aM
	}
	ah = eT
	goto aI
bS:
	aD = 0
	hm = m.G5
	Fn4693(m, aC, aD, aD, hm)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eW {
		aE = aD
		aF = a8
		goto f
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX
	if eX != 0 {
		aE = aD
		aF = a8
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aE = aD
	aF = a8
	goto f
a1:
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = fx + 1
	ai = K
	b3 = fy
	aj = L
	goto ak
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, ci, gc, br, bs, cj, bt, ck, bu, gd, ge, cl, gf, cm, gg int32
	var cn, bv, gh, av, gi, gj, gk, aw, co, cp, ax, cq, bw, bx, cr, gl int32
	var cs, gm, ct, i, f, cu, gn, cv, gp, cw, gq, W, gr, cx, cy, cz int32
	var gs, gt, gu, ay, cA, cB, cC, gv, r, cD, gw, cE, gx, cF, gy, gz int32
	var x, gA, by, X, cG, cH, az, cI, cJ, g, cK, cL, cM, j, gB, bz int32
	var cN, gC, gD, aA, cO, gE, gF, cP, cQ, cR, cS, cT, aB, aC, gG, cU int32
	var aD, bA, cV, bB, aE, t, cW, c, E, y, F, o, G, p, H, gH int32
	var gI, cX, gJ, bC, cY, bD, cZ, bE, c0, bF, c1, c2, gK, gL, gM, c3 int32
	var c4, c5, c6, c7, c8, c9, da, z, aF, bG, db, dc, dd, gN, de, gO int32
	var df, gP, gQ, dg, dh, bH, di, dj, I, aG, dk, dl, dm, dn, do, dp int32
	var gR, gS, Y, bI, dq, dr, ds, gT, gU, gV, gW, gX, gY, gZ, g0, dt int32
	var du, g1, Z, aa, dv, dw, dx, g2, bJ, g3, ai, dy, dz, g4, g5, g6 int32
	var dA, J, dB, dC, dD, g7, bK, dE, g8, g9, d, h, ha, hb, hc, hd int32
	var dF, dG, dH, he, dI, hf, dJ, hg, hh, bL, bM, hi, dK, hj, dL, hk int32
	var dM, hl, dN, hm, e, bN, hn, ho, n, dO, dP, hp, dQ, hq, dR, hr int32
	var hs, bO, bP, dS, dT, dU, dV, dW, dX, ht, hu, bQ, aH, dY, dZ, d0 int32
	var d1, hv, d2, hw, d3, hx, hy, aj, d4, hz, hA, d5, d6, d7, aI, hB int32
	var d8, d9, bR, l, aJ, ea, A, q, B, k, hC, hD, eb, hE, bS, ec int32
	var bT, ed, ee, bU, bV, ef, eg, hF, hG, hH, eh, ei, ej, aK, s, ek int32
	var el, em, hI, bW, hJ, ak, en, eo, hK, hL, hM, ep, u, eq, hN, bX int32
	var hO, al, er, es, hP, hQ, hR, et, K, eu, ev, ew, ex, hS, hT, hU int32
	var hV, L, ey, ez, hW, hX, bY, bZ, eA, eB, eC, eD, am, ab, eE, eF int32
	var eG, C, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, hY, eS, hZ int32
	var eT, h0, h1, v, eU, eV, h2, h3, ac, eW, b0, eX, eY, eZ, aL, e0 int32
	var e1, e2, e3, e4, e5, e6, aM, aN, aO, aP, aQ, e7, e8, e9, an, ao int32
	var ap, aq, ar, fa, fb, aR, aS, N, aT, fc, fd, fe, aU, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, fr, ca, ad, ae, cb, af, cc, cd, ce int32
	var as, cf, cg, ch, ag, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, bg, bh, bi, fM, bj, bk, bl int32
	var bm, bn, bo, fN, fO, ah, O, P, Q, R, S, T, U, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, D, w, V, f3, f4 int32
	var bp, f5, f6, bq, f7, f8, at, au int32
	var h4, h5, h6, f9, ga int64
	var h7 float64
	_, _, _ = gk, gr, gu
	gb = m.G0
	b = gb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	h4 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h4
	if l3 == 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto n
	}
	if br == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 49564
	gr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aN
	}
	cx = W + 7696
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto aP
	}
	cy = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto aR
	}
	cz = W + 29060
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, W+106516, b)
	a = m.M
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	cC = m.G1
	Fn6255(m, cC+49538, 3016, cC+2714)
	a = m.M
	at = 0
	au = b
c:
	m.G0 = au + 80
	return at
U:
	if r != 0 {
		goto aT
	}
	cD = m.G1
	Fn6255(m, cD+49538, 3019, cD+2714)
	a = m.M
	D = 0
	w = b
	V = i
d:
	f3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f3 {
		goto V
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f4
	if f4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	bp = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if bp == 0 {
		goto p
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f5 {
		goto p
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f6
	if f6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if bq == 0 {
		at = D
		au = w
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f7 {
		at = D
		au = w
		goto c
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f8
	if f8 != 0 {
		at = D
		au = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	at = D
	au = w
	goto c
aU:
	gv = m.Env.PyObject_GetAttr(m, f, cv)
	a = m.M
	r = gv
	goto U
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
aV:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[287])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cw == 0 {
		goto aU
	}
	gq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, cv)
	a = m.M
	r = gq
	goto U
R:
	switch l2 + -1 {
	case 0:
		bw = 0
		goto W
	case 1:
		goto aW
	default:
		goto aM
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cp
	if cp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto b
S:
	bu = 0
	gd = m.G1
	ge = Fn6687(m, l3, l1+l2<<2, b+64, bu, b+56, l2, br, gd+49564, bu)
	a = m.M
	if ge < bu {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cl != 0 {
		bv = cl
		goto aX
	}
	gf = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < cm {
		goto aY
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = cm + 1
aY:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	bv = cn
aX:
	if l2 != 0 {
		i = bv
		goto e
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gh != 0 {
		i = bv
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 49564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 107136
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, av+106516, b+32)
	a = m.M
	goto n
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ck {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ck + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	goto S
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	goto T
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cr + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	if bw != 0 {
		i = bw
		goto e
	}
	gl = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < cs {
		goto a2
	}
	gm = m.G5
	*(*int32)(unsafe.Add(a, uint32(gm))) = cs + 1
a2:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	i = ct
	goto e
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cq + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bw = ax
	goto W
aN:
	cx = W + 8377
	goto aO
aP:
	cy = 1
	goto aQ
aR:
	cz = W + 107136
	goto aS
aT:
	gw = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[288])))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cF == 0 {
		goto a4
	}
	gy = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, f, cE)
	a = m.M
	x = gy
a5:
	if x != 0 {
		goto a6
	}
	fL = 3020
a7:
	bg = r
	bh = fL
	bi = 0
q:
	fM = 0
	bj = bg
	bk = fM
	bl = bh
	bm = fM
	bn = i
	bo = bi
r:
	fN = m.G1
	Fn6255(m, fN+49538, bl, fN+2714)
	a = m.M
	fO = 0
	ah = bj
	O = bk
	P = fO
	Q = bm
	R = fO
	S = bn
	T = 0
	U = bo
s:
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if x == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if R == 0 {
		D = P
		w = b
		V = S
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f1 {
		D = P
		w = b
		V = S
		goto d
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f2
	if f2 != 0 {
		D = P
		w = b
		V = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = P
	w = b
	V = S
	goto d
a4:
	gz = m.Env.PyObject_GetAttr(m, f, cE)
	a = m.M
	x = gz
	goto a5
a6:
	gA = m.G5
	if x == gA {
		goto Y
	}
	by = 0
	X = Fn6682(m, x, by, by)
	a = m.M
	if X != 0 {
		goto a8
	}
	bg = r
	bh = 3021
	bi = by
	goto q
Z:
	fK = m.G1
	Fn6255(m, fK+49538, fJ, fK+2714)
	a = m.M
	ah = fC
	O = fD
	P = 0
	Q = fE
	R = fF
	S = fG
	T = fH
	U = fI
	goto s
y:
	fs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fs {
		goto aa
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ft
	if ft != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	if ad == 0 {
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ag == 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if ae == 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto C
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	fC = ca
	fD = cg
	fE = ch
	fF = cb
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	goto Z
f:
	fr = 0
	ca = a5
	ad = a6
	ae = fr
	cb = a7
	af = fr
	cc = a8
	cd = a9
	ce = ba
	as = bb
	cf = bc
	cg = bd
	ch = be
	ag = bf
	goto y
g:
	a5 = aV
	a6 = aW
	a7 = aX
	a8 = aY
	a9 = aZ
	ba = a0
	bb = a1
	bc = a2
	bd = a3
	be = a4
	bf = 0
	goto f
D:
	aV = b1
	aW = 0
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	goto g
ab:
	ca = ff
	ad = fg
	ae = fh
	cb = fi
	af = 0
	cc = fj
	cd = fk
	ce = fl
	as = fm
	cf = fn
	cg = fo
	ch = fp
	ag = fq
	goto y
h:
	fc = 0
	if N == fc {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	aU = 0
	ff = g
	fg = aR
	fh = aS
	fi = aU
	fj = i
	fk = aU
	fl = fc
	fm = j
	fn = aT
	fo = aU
	fp = aU
	fq = t
	goto ab
F:
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fa {
		aR = an
		aS = ao
		N = ap
		aT = ar
		goto h
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fb
	if fb != 0 {
		aR = an
		aS = ao
		N = ap
		aT = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aR = an
	aS = ao
	N = ap
	aT = ar
	goto h
ac:
	an = aa
	ao = e8
	ap = I
	aq = c
	ar = e9
	goto F
ad:
	e8 = e7
	e9 = 3026
	goto ac
ae:
	e7 = 0
	goto ad
i:
	ha = m.G26
	if d == ha {
		goto af
	}
	hb = m.G14
	if d == hb {
		goto af
	}
	hc = m.G5
	if d != hc {
		goto a9
	}
af:
	hd = m.G26
	dH = base.B2i32(d == hd)
ba:
	if dH != 0 {
		goto bb
	}
	he = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[289])))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dJ == 0 {
		goto bc
	}
	hg = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, f, dI)
	a = m.M
	bL = hg
bd:
	bM = 0
	if bL == bM {
		goto be
	}
	dS = bM
	dT = bL
	dU = 0
	dV = i
bf:
	dW = 0
	ah = h
	O = dS
	P = dT
	Q = dU
	R = dW
	S = dV
	T = dW
	U = d
	goto s
G:
	cW = 0
	E = aA
	F = bB
	G = cW
	H = cW
	c = E
	y = F
	o = G
	p = H
H:
	if aE != 0 {
		goto bg
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gI = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gH != gI {
		goto bh
	}
	if cX <= y {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(gJ+y<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cY < 1073741824 {
		bE = bC
		c0 = cY
		goto ag
	}
	bF = bC
ah:
	I = bF
	aG = y + 1
bi:
	if o == 0 {
		goto I
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dm + 1
bj:
	if p == 0 {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = m.G27
	gS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[290])))
	if dp != gR {
		goto bk
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI&1 == 0 {
		goto bl
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		aa = Y
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq + 1
	aa = Y
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dx = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[291])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[292])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bJ, g3)
	a = m.M
	if ai == 0 {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		J = ai
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy + 1
	J = ai
ak:
	dB = m.Env.PyObject_IsInstance(m, I, J)
	a = m.M
	if dB == -1 {
		e7 = J
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if dB == 0 {
		E = aa
		F = aG
		G = I
		H = c
		c = E
		y = F
		o = G
		p = H
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g7 <= bK {
		goto bn
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(g8+bK<<2))) = c
	E = aa
	F = aG
	G = I
	H = c
	c = E
	y = F
	o = G
	p = H
	goto H
bp:
	bA = 0
	cV = Fn6682(m, x, 1, bA)
	a = m.M
	if cV == bA {
		goto bq
	}
	d = cV
	h = r
	goto i
Y:
	g = m.Env.PySequence_List(m, r)
	a = m.M
	if g != 0 {
		goto br
	}
	fL = 3022
	goto a7
a8:
	cG = 0
	cH = Fn6788(m, X, r)
	a = m.M
	if !(cG <= cH) {
		az = 0
		b1 = r
		b2 = az
		b3 = i
		b4 = az
		b5 = cG
		b6 = X
		b7 = 3021
		b8 = az
		b9 = az
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	if cH == 0 {
		goto bp
	}
	goto Y
br:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	cM = 0
	j = m.Env.PyList_New(m, cM)
	a = m.M
	if j == 0 {
		bg = g
		bh = 3023
		bi = cM
		goto q
	}
	gB = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[293])))
	cN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cN {
		aA = bz
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cN + 1
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[293])))
	aA = gD
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gE = m.G11
	if cO == gE {
		goto bt
	}
	gF = m.G13
	if cO != gF {
		goto bu
	}
bt:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		bB = cP
		aE = cP
		t = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ + 1
	cR = 0
	bB = cR
	aE = cR
	t = g
	goto G
bu:
	cS = 3025
	cT = 0
	aB = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aB == 0 {
		aC = 0
		aV = g
		aW = aA
		aX = aC
		aY = i
		aZ = aC
		a0 = cT
		a1 = j
		a2 = cS
		a3 = aC
		a4 = aC
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gG)+112))
	if cU != 0 {
		bB = -1
		aE = cU
		t = aB
		goto G
	}
	aD = 0
	a5 = g
	a6 = aA
	a7 = aD
	a8 = i
	a9 = aD
	ba = cT
	bb = j
	bc = cS
	bd = aD
	be = aD
	bf = aB
	goto f
bq:
	bg = r
	bh = 3030
	bi = bA
	goto q
bv:
	e8 = 0
	e9 = 3023
	goto ac
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	gN = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[288])))
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if df == 0 {
		goto bz
	}
	gP = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, f, de, z)
	a = m.M
	dg = gP
bA:
	dh = 0
	if dh <= dg {
		goto bB
	}
	bH = 0
	b1 = g
	b2 = bH
	b3 = i
	b4 = bH
	b5 = j
	b6 = z
	b7 = 3028
	b8 = dh
	b9 = bH
	goto D
bC:
	bG = 0
	db = 3025
	if p == bG {
		aR = c
		aS = bG
		N = o
		aT = db
		goto h
	}
	an = c
	ao = bG
	ap = o
	aq = p
	ar = db
	goto F
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if p == 0 {
		goto K
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto K
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if o == 0 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z != 0 {
		goto bw
	}
	aF = 0
	fC = g
	fD = aF
	fE = aF
	fF = aF
	fG = i
	fH = aF
	fI = j
	fJ = 3028
	goto Z
bg:
	c1 = m.T0[aE].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if c1 != 0 {
		I = c1
		aG = y
		goto bi
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto j
	}
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = Fn6292(m, c2, gL)
	a = m.M
	if gM == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
	bF = bE
	goto ah
bh:
	if cX <= y {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t+16+y<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		bF = bD
		goto ah
	}
	bE = bD
	c0 = cZ
	goto ag
bz:
	gQ = m.Env.PyObject_SetAttr(m, f, de, z)
	a = m.M
	dg = gQ
	goto bA
bB:
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		d = j
		h = g
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		d = j
		h = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = j
	h = g
	goto i
a:
	if Z != 0 {
		aa = Z
		goto ai
	}
	an = c
	ao = 0
	ap = I
	aq = c
	ar = 3025
	goto F
bD:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dr != 0 {
		goto bE
	}
	du = dt
bF:
	g1 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	Z = g1
	goto a
bk:
	gY = m.G25
	if dp != gY {
		goto bG
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gZ = m.Env.PyFloat_FromDouble(m, base.F64_add(h7, float64(1)))
	a = m.M
	Z = gZ
	goto a
bl:
	dr = bI & 2
	ds = int32(uint32(bI) >> 3)
	if ds == 1 {
		goto bD
	}
	if ds != 2 {
		goto bH
	}
	h5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	h6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f9 = h5<<30 | h6
	if dr != 0 {
		goto bI
	}
	ga = f9
bJ:
	gT = m.Env.PyLong_FromLongLong(m, ga+1)
	a = m.M
	Z = gT
	goto a
bH:
	gU = m.G27
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	Z = gX
	goto a
bI:
	ga = 0 - f9
	goto bJ
bG:
	g0 = m.Env.PyNumber_Add(m, c, Y)
	a = m.M
	Z = g0
	goto a
bE:
	du = 0 - dt
	goto bF
bm:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bK
	}
	g4 = m.G20
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dz, g5)
	a = m.M
	if g6 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dA = Fn6258(m, bJ)
	a = m.M
	if dA == 0 {
		goto ae
	}
	J = dA
	goto ak
bn:
	g9 = m.Env.PyList_Append(m, j, c)
	a = m.M
	if g9 == 0 {
		E = aa
		F = aG
		G = I
		H = c
		c = E
		y = F
		o = G
		p = H
		goto H
	}
	goto bv
k:
	bj = h
	bk = aO
	bl = aP
	bm = 0
	bn = aQ
	bo = d
	goto r
a9:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dF <= dG {
		dH = dG
		goto ba
	}
	aO = dF
	aP = 3031
	aQ = i
	goto k
l:
	bj = h
	bk = n
	bl = aM
	bm = aN
	bn = e
	bo = d
	goto r
bL:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bQ = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), bQ)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if aH != 0 {
		goto bN
	}
	aM = 3038
	aN = bQ
	goto l
bO:
	aM = 3037
	aN = bP
	goto l
bb:
	hi = m.G5
	if i != hi {
		e = i
		goto ar
	}
	dK = 0
	hj = m.G5
	dL = m.Env.PySet_New(m, dK)
	a = m.M
	if dL != 0 {
		goto bP
	}
	aO = dK
	aP = 3034
	aQ = hj
	goto k
bc:
	hh = m.Env.PyObject_GetAttr(m, f, dI)
	a = m.M
	bL = hh
	goto bd
be:
	aO = bM
	aP = 3032
	aQ = i
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[295])))
	n = Fn6235(m, ho, b+68, -2147483647, bN)
	a = m.M
	if n != 0 {
		goto bQ
	}
	aO = bN
	aP = 3035
	aQ = e
	goto k
bP:
	hk = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < dM {
		goto as
	}
	hl = m.G5
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dN
	if dN != 0 {
		goto as
	}
	hm = m.G5
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
as:
	e = dL
	goto ar
bQ:
	dO = 0
	dP = m.Env.PySequence_Contains(m, e, n)
	a = m.M
	if !(dO <= dP) {
		aM = 3036
		aN = dO
		goto l
	}
	if dP != 1 {
		goto bL
	}
	hp = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[289])))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dR == 0 {
		goto bR
	}
	hr = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, dQ)
	a = m.M
	bO = hr
bS:
	bP = 0
	if bO == bP {
		goto bO
	}
	dS = n
	dT = bO
	dU = bP
	dV = e
	goto bf
bR:
	hs = m.Env.PyObject_GetAttr(m, f, dQ)
	a = m.M
	bO = hs
	goto bS
bN:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
at:
	hv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[289])))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d3 == 0 {
		goto bT
	}
	hx = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, f, d2)
	a = m.M
	aj = hx
bU:
	if aj != 0 {
		goto bV
	}
	aM = 3039
	aN = bQ
	goto l
bT:
	hy = m.Env.PyObject_GetAttr(m, f, d2)
	a = m.M
	aj = hy
	goto bU
bV:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if d4 == hz {
		goto bW
	}
	hA = m.G13
	if d4 != hA {
		goto bX
	}
bW:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		bR = d5
		l = d
		aJ = d5
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
	d7 = 0
	bR = d7
	l = d
	aJ = d7
au:
	ea = 0
	A = bR
	q = ea
	B = ea
	k = aj
M:
	if aJ != 0 {
		goto bY
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hD = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hC != hD {
		goto bZ
	}
	if eb <= A {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(hE+A<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ec < 1073741824 {
		ee = ec
		bU = bS
		goto av
	}
	bV = bS
aw:
	aK = A + 1
	s = bV
b0:
	if B == 0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	em = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[291])))
	bW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[296])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hI, bW, hJ)
	a = m.M
	if ak == 0 {
		goto b1
	}
	en = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < en {
		u = ak
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = en + 1
	u = ak
ax:
	eq = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[291])))
	bX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[292])))
	hO = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bX, hO)
	a = m.M
	if al == 0 {
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		K = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er + 1
	K = al
ay:
	eu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+56))
	if ew == 0 {
		goto az
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex == 0 {
		goto az
	}
	hS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, h, s)
	a = m.M
	L = hS
aA:
	ey = 3041
	if L != 0 {
		goto b3
	}
	ez = 0
	ca = h
	ad = ez
	ae = u
	cb = q
	af = K
	cc = e
	cd = s
	ce = d
	as = l
	cf = ey
	cg = n
	ch = k
	ag = ez
	goto y
bX:
	aI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aI == 0 {
		bj = h
		bk = n
		bl = 3040
		bm = aj
		bn = e
		bo = d
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	if d8 != 0 {
		bR = -1
		l = aI
		aJ = d8
		goto au
	}
	d9 = 0
	b1 = h
	b2 = d9
	b3 = e
	b4 = d9
	b5 = d
	b6 = aI
	b7 = 3040
	b8 = n
	b9 = aj
	goto D
aB:
	aV = h
	aW = 0
	aX = q
	aY = e
	aZ = s
	a0 = d
	a1 = l
	a2 = 3041
	a3 = n
	a4 = k
	goto g
aC:
	e6 = 0
	ff = h
	fg = e6
	fh = u
	fi = q
	fj = e
	fk = s
	fl = d
	fm = l
	fn = 3041
	fo = n
	fp = k
	fq = e6
	goto ab
aD:
	a5 = h
	a6 = 0
	a7 = e4
	a8 = e
	a9 = s
	ba = d
	bb = l
	bc = e5
	bd = n
	be = k
	bf = eP
	goto f
b4:
	e4 = C
	e5 = eU
	goto aD
m:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto aE
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ej + 1
b5:
	ah = h
	O = n
	P = k
	Q = k
	R = q
	S = e
	T = B
	U = d
	goto s
bY:
	ef = m.T0[aJ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ef != 0 {
		aK = A
		s = ef
		goto b0
	}
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto m
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn6292(m, eg, hG)
	a = m.M
	if hH != 0 {
		goto b6
	}
	aV = h
	aW = 0
	aX = q
	aY = e
	aZ = B
	a0 = d
	a1 = l
	a2 = 3040
	a3 = n
	a4 = k
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(bU))) = ee + 1
	bV = bU
	goto aw
bZ:
	if eb <= A {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	ed = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ed {
		bV = bT
		goto aw
	}
	ee = ed
	bU = bT
	goto av
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
b1:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto b7
	}
	hK = m.G20
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, eo, hL)
	a = m.M
	if hM == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ep = Fn6258(m, bW)
	a = m.M
	if ep == 0 {
		goto aB
	}
	u = ep
	goto ax
b2:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b8
	}
	hP = m.G20
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, es, hQ)
	a = m.M
	if hR == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	et = Fn6258(m, bX)
	a = m.M
	if et == 0 {
		goto aC
	}
	K = et
	goto ay
az:
	if ev == 0 {
		goto b9
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	if hT != 0 {
		hU = Fn6259(m, h, s)
		a = m.M
		L = hU
		goto aA
	}
b9:
	hV = Fn6260(m, h, s)
	a = m.M
	L = hV
	goto aA
b3:
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hX = m.G32
	if hW == hX {
		goto ca
	}
	am = u
	ab = 0
	eE = -2147483646
	eF = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	eG = 0
	C = Fn6235(m, am, eF, eE, eG)
	a = m.M
	if ab == eG {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto aH
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	eP = 0
	if C != 0 {
		goto cc
	}
	e4 = q
	e5 = ey
	goto aD
ca:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eA {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eA + 1
cd:
	eB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eB + 1
ce:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aI
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	am = bY
	ab = bZ
	eE = 3
	eF = b + 64
	goto cb
cc:
	if q == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	hY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[297])))
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if eT == 0 {
		goto cf
	}
	h0 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, C, eS)
	a = m.M
	v = h0
cg:
	eU = 3042
	if v == 0 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ac = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto Q
	}
	b0 = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		eY = b0
		goto ci
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX
ci:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if ac == 0 {
		goto aJ
	}
	aL = Fn6818(m, k, ac, 1)
	a = m.M
	if aL != 0 {
		goto cj
	}
	a5 = h
	a6 = ac
	a7 = C
	a8 = e
	a9 = s
	ba = d
	bb = l
	bc = eU
	bd = n
	be = k
	bf = eP
	goto f
cf:
	h1 = m.Env.PyObject_GetAttr(m, C, eS)
	a = m.M
	v = h1
	goto cg
aJ:
	goto b4
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		A = aK
		q = C
		B = s
		k = aL
		goto M
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		A = aK
		q = C
		B = s
		k = aL
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = aK
	q = C
	B = s
	k = aL
	goto M
}
func Fn7131(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, i, cL, aP, cM, cN, cO, aQ, aR, P, Q, aS, aT, aU, aV, aW int32
	var aX, ag, cP, cQ, cR, cS, ah, aY, ai, aZ, cT, a0, aj, cU, ak, cV int32
	var a1, al, a2, a3, am, a4, a5, an, R, ao, ap, a6, cW, a7, a8, S int32
	var cX, T, cY, a9, d, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aq, dZ, d0, d1, d2, ar, d3, d4, ba, d5, d6, as int32
	var d7, U, bb, o, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, d8, at int32
	var I, B, d9, bm, au, bn, bo, C, bp, bq, br, bs, V, t, bt, ea int32
	var eb, D, bu, ec, ed, ee, bv, bw, bx, by, bz, ef, eg, g, E, j int32
	var bA, eh, ei, ej, bB, ek, el, em, en, eo, ep, bC, eq, er, bD, bE int32
	var bF, bG, es, et, u, eu, bH, ev, ew, ex, bI, bJ, bK, bL, F, bM int32
	var bN, ey, ez, eA, bO, bP, v, av, aw, l, p, n, bQ, bR, W, bS int32
	var bT, bU, c, b, eB, eC, eD, eE, eF, J, K, eG, X, bV, eH, Y int32
	var ax, L, ay, az, aA, eI, eJ, eK, eL, eM, bW, bX, aB, bY, eN, Z int32
	var bZ, q, aC, w, b0, k, b1, b2, aD, b3, b4, b5, b6, b7, b8, eO int32
	var eP, b9, ca, cb, G, f, H, aa, cc, cd, ce, cf, cg, ch, eQ, x int32
	var ab, ci, cj, eR, r, ck, eS, ac, aE, N, aF, aG, aH, eT, cl, cm int32
	var O, aI, eU, aJ, cn, co, cp, y, eV, eW, cq, aK, aL, eX, s, ad int32
	var aM, ae, cr, cs, aN, z, ct, cu, cv, cw, cx, eY, eZ, cy, e0, cz int32
	var cA, h, e1, e2, cB, A, e3, cC, cD, cE, cF, cG, e4, af, e5, cH int32
	var cI, e6, e7, cJ, aO int32
	var e8, e9, fa, fb, fc int64
	_, _, _, _ = cT, eu, eP, e3
	cK = m.G0
	i = cK - 240
	m.G0 = i
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[299])))
	if aP == 0 {
		goto G
	}
	if aP != l0 {
		goto H
	}
	aO = 0
r:
	m.G0 = i + 240
	return aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[299]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[300]))) = P
	Q = 0
	if P == Q {
		v = Q
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
J:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[301]))) = aU
	if aU == 0 {
		v = Q
		goto e
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[302]))) = aW
	if aW == 0 {
		v = Q
		goto e
	}
	aX = 0
	ag = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[299])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[301])))
	cR = m.Env.PyObject_SetAttrString(m, cP, ag+88284, cQ)
	a = m.M
	if cR < aX {
		v = aX
		goto e
	}
	cS = m.G7
	ah = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ah&-65536 == 51314688 {
		goto K
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = int32(uint32(ah) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(ah)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai + 65884
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 57881
	aZ = i + 32
	cT = m.Env.PyOS_snprintf(m, aZ, int32(200), ai+79303, i)
	a = m.M
	a0 = 1
	aj = 0
	cU = m.Env.PyErr_WarnEx(m, aj, aZ, a0)
	a = m.M
	if cU < aj {
		c = aj
		b = a0
		goto a
	}
K:
	ak = 0
	cV = m.G1
	a1 = m.Env.PyTuple_New(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[303]))) = a1
	if a1 == ak {
		v = ak
		goto e
	}
	al = 0
	a2 = m.G1
	a3 = m.Env.PyBytes_FromStringAndSize(m, a2+107136, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[304]))) = a3
	if a3 == al {
		v = al
		goto e
	}
	am = 0
	a4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, a4+107136, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[305]))) = a5
	if a5 == am {
		c = am
		b = 1
		goto a
	}
	an = 0
	R = an
	ao = an
	ap = an
L:
	a6 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+421168+R))))
	a7 = cW & 31
	a8 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, a6+421248+ao, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = S
	if S == a8 {
		T = S
		goto s
	}
	if uint32(ap) < 2 {
		T = S
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = cX
s:
	if T == 0 {
		goto M
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+970516+R+24))) = T
	a9 = ap + 1
	if a9 != 20 {
		R = R + 4
		ao = ao + a7
		ap = a9
		goto L
	}
	d = 0
	e = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[306])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = d
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[307])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = d
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[308])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = d
		b = e
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[309])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = d
		b = e
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[310])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = d
		b = e
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[311])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = d
		b = e
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[312])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = d
		b = e
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[313])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = d
		b = e
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[314])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = d
		b = e
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[315])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = d
		b = e
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[316])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = d
		b = e
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[317])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = d
		b = e
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[318])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = d
		b = e
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[319])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = d
		b = e
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[320])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = d
		b = e
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[321])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = d
		b = e
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[322])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = d
		b = e
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[323])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = d
		b = e
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[324])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = d
		b = e
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[325])))
	dW = m.Env.PyObject_Hash(m, dV)
	a = m.M
	if dW == -1 {
		c = d
		b = e
		goto a
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[326])))
	if dY == 0 {
		goto N
	}
	aq = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[299])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[315])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[312])))
	d2 = m.Env.PyObject_SetAttr(m, dZ, d0, d1)
	a = m.M
	if d2 < 0 {
		goto g
	}
N:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto g
	}
	d3 = m.G1
	d4 = m.Env.PyDict_GetItemString(m, ar, d3+65884)
	a = m.M
	if d4 != 0 {
		goto O
	}
	ba = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[299])))
	d6 = m.Env.PyDict_SetItemString(m, ar, ba+65884, d5)
	a = m.M
	if d6 < 0 {
		goto g
	}
O:
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[300])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[308])))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[320])))
	o = m.Env.PyImport_GetModule(m, bb)
	a = m.M
	if o == 0 {
		goto P
	}
	bc = m.Env.PyObject_HasAttrWithError(m, o, U)
	a = m.M
	if bc != 0 {
		goto Q
	}
	bd = 6
R:
	if bc == -1 {
		goto S
	}
	be = bd
T:
	switch be {
	default:
		t = o
	case 1, 2, 3, 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
X:
	bt = 1
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[308])))
	D = Fn7132(m, t, eb)
	a = m.M
	if D == 0 {
		av = bt
		aw = t
		goto j
	}
	bu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[300])))
	ed = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[309])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, D)
	a = m.M
	if ee < 0 {
		l = bt
		p = t
		n = D
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[308])))
	eg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[321])))
	g = Fn7133(m, ef, eg)
	a = m.M
	if g != 0 {
		goto Y
	}
	c = 1
	b = 4
a:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[299])))
	if eC == 0 {
		goto Z
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[300])))
	if c^1|base.B2i32(eE == 0) != 0 {
		goto c
	}
	eF = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[327])))
	if K == 0 {
		goto h
	}
	eG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[328])))
	if X < 1 {
		goto v
	}
	bV = X + -1
	eH = *(*int32)(unsafe.Add(a, uint32(K+bV<<3)+4))
	if eH < b {
		goto h
	}
	if X == 1 {
		goto v
	}
	Y = 0
	ax = bV
aa:
	L = int32(uint32(ax-Y)>>1) + Y
	ay = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+4))
	if b < ay {
		az = Y
		aA = L
		goto ab
	}
	if b <= ay {
		aB = L
		goto ac
	}
	az = L + 1
	aA = ax
ab:
	if az < aA {
		Y = az
		ax = aA
		goto aa
	}
	bW = L
	bX = ay
ad:
	aB = bW + base.B2i32(bX < b)
ac:
	if X <= aB {
		goto h
	}
	bY = K + aB<<3
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eN != b {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		h = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ + 1
	h = Z
b:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[300])))
	cB = 0
	A = m.Env.PyFrame_New(m, J, h, e2, cB)
	a = m.M
	if A == cB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	e3 = m.Env.PyTraceBack_Here(m, A)
	a = m.M
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if A == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto c
	}
	cG = A
af:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[299])))
	if af == 0 {
		goto d
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[299]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[299])))
	if e7 != 0 {
		goto ag
	}
	cJ = -1
ah:
	aO = cJ
	goto r
H:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+105081)
	a = m.M
	aO = -1
	goto r
g:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	W = 1
	if n == 0 {
		c = W
		b = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		c = W
		b = l
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		c = W
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = W
	b = l
	goto a
j:
	l = av
	p = aw
	n = 0
	goto f
e:
	c = v
	b = 1
	goto a
M:
	v = 0
	goto e
k:
	if V == 0 {
		goto g
	}
	t = V
	goto X
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	V = bs
	goto k
i:
	at = 0
	I = m.Env.PyFrozenDict_New(m, at)
	a = m.M
	if I == at {
		goto g
	}
	B = m.Env.PyList_New(m, int32(1))
	a = m.M
	if B == 0 {
		C = at
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(d9))) = U
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bm + 1
ai:
	au = m.Env.PyImport_ImportModuleLevelObject(m, bb, d7, I, B, int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		C = au
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		C = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = au
l:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		V = C
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		V = C
		goto k
	}
	br = I
	bs = C
	goto y
P:
	bl = 1
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		c = bl
		b = bl
		goto a
	}
	goto i
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
V:
	bf = 1
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		c = bf
		b = bf
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	bi = 1
	if bh != 0 {
		c = bi
		b = bi
		goto a
	}
	br = o
	bs = 0
	goto y
Q:
	bd = 0
	goto R
S:
	be = 5
	goto T
Y:
	E = 4
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		av = E
		aw = g
		goto j
	}
	bA = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[322])))
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[309])))
	ej = m.Env.PyDict_SetItem(m, j, eh, ei)
	a = m.M
	if ej < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bB = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[323])))
	el = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[325])))
	em = m.Env.PyDict_SetItem(m, j, ek, el)
	a = m.M
	if em < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G9
	ep = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[310])))
	if en != eo {
		goto aj
	}
	eq = m.Env.PyDict_SetItem(m, g, bC, j)
	a = m.M
	bD = eq
ak:
	if bD < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[308])))
	et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[303])))
	u = Fn7134(m, es, et, g)
	a = m.M
	if u == 0 {
		av = E
		aw = g
		goto j
	}
	eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bH = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[300])))
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[308])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if ex < 0 {
		l = E
		p = g
		n = u
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		goto g
	}
	bM = 0
	bN = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[300])))
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[318])))
	eA = m.Env.PyDict_SetItem(m, ey, ez, F)
	a = m.M
	if bM <= eA {
		goto al
	}
	l = 1
	p = F
	n = bM
	goto f
aj:
	er = m.Env.PyObject_SetItem(m, g, bC, j)
	a = m.M
	bD = er
	goto ak
al:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = aC
	if q == aC {
		goto am
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b0 + 1
an:
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if k == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
C:
	b2 = m.G1
	aD = m.Env.PyCode_NewEmpty(m, b2+2827, b2+65879, b)
	a = m.M
	if aD != 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if k == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 == 0 {
		cG = k
		goto af
	}
	goto c
v:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = 0
	bX = eM
	goto ad
Z:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI != 0 {
		goto d
	}
	eJ = m.G1
	eK = m.G3
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+65879)
	a = m.M
	goto d
m:
	aa = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = q
	if aa == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eQ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[327])))
	if x != 0 {
		goto ap
	}
	ab = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ab == 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[327]))) = ab
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[328]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
	h = f
	goto b
am:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2827, ca+65879, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	G = b9
	f = cb
	H = aC
	goto m
ao:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eO == k {
		G = k
		f = aD
		H = w
		goto m
	}
	eP = m.Env.PyException_SetTraceback(m, q, k)
	a = m.M
	G = k
	f = aD
	H = w
	goto m
ap:
	eR = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[328])))
	if r < 1 {
		goto F
	}
	ck = r + -1
	eS = *(*int32)(unsafe.Add(a, uint32(x+ck<<3)+4))
	if eS < b {
		y = r
		goto q
	}
	if r == 1 {
		goto F
	}
	ac = 0
	aE = ck
aq:
	N = int32(uint32(aE-ac)>>1) + ac
	aF = *(*int32)(unsafe.Add(a, uint32(x+N<<3)+4))
	if b < aF {
		aG = ac
		aH = N
		goto ar
	}
	if b <= aF {
		O = N
		goto as
	}
	aG = N + 1
	aH = aE
ar:
	if aG < aH {
		ac = aG
		aE = aH
		goto aq
	}
	cl = N
	cm = aF
at:
	O = cl + base.B2i32(cm < b)
as:
	if r <= O {
		y = O
		goto q
	}
	aI = x + O<<3
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if eU != b {
		y = O
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cn + 1
au:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < co {
		h = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	if cp != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	h = f
	goto b
q:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[329])))
	if r != eW {
		s = r
		ad = x
		goto av
	}
	cq = r + 64
	aK = m.Env.PyMem_Realloc(m, x, cq<<3)
	a = m.M
	if aK == 0 {
		h = f
		goto b
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[329]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[327]))) = aK
	eX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[328])))
	s = eX
	ad = aK
av:
	if s <= y {
		cy = s
		goto aw
	}
	aM = (s - y) & 3
	if aM == 0 {
		aN = s
		goto ax
	}
	ae = s<<3 + ad + -8
	cr = aM
ay:
	e8 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = e8
	cs = cr + -1
	if cs != 0 {
		ae = ae + -8
		cr = cs
		goto ay
	}
	aN = s - aM
ax:
	if 4294967292 < uint32(y-s) {
		goto az
	}
	z = aN<<3 + ad + -32
	ct = aN
aA:
	cu = z + 24
	e9 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z+32))) = e9
	cv = z + 16
	fa = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = z + 8
	fb = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = fb
	*(*int64)(unsafe.Add(a, uint32(cu))) = fa
	fc = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fc
	cx = ct + -4
	if y < cx {
		z = z + -32
		ct = cx
		goto aA
	}
az:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[328])))
	cy = eZ
aw:
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[328]))) = cy + 1
	cz = ad + y<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	h = f
	goto b
F:
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = 0
	cm = eT
	goto at
ag:
	cJ = 0
	goto ah
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fz, b, fA, c, fB, b7, fC, fD, fE, bj, b8, fF, fG, b9, fH, fI int32
	var fJ, l, fK, aj, fL, fM, bk, fN, fO, fP, ca, z, fQ, fR, fS, fT int32
	var fU, bl, cb, cc, cd, fV, ak, ce, cf, fW, j, fX, cg, bm, fY, ch int32
	var fZ, f0, p, aR, D, f1, ci, f2, cj, f3, f4, bn, ck, f5, f6, f7 int32
	var f8, bo, cl, q, cm, cn, co, f9, ga, cp, cq, cr, aS, cs, gb, ct int32
	var cu, gc, bp, aT, aU, aV, cv, i, aW, al, E, gd, ge, cw, gf, bq int32
	var cx, br, cy, cz, bs, bt, cA, cB, gg, gh, gi, cC, cD, cE, cF, gj int32
	var bu, gk, am, cG, cH, gl, gm, gn, cI, k, gp, gq, cJ, gr, gs, gt int32
	var bv, cK, v, bw, cL, gu, gv, cM, gw, gx, gy, O, cN, gz, gA, gB int32
	var cO, cP, cQ, gC, gD, gE, gF, gG, gH, an, ao, cR, cS, bx, by, cT int32
	var cU, F, P, aX, aY, gI, gJ, gK, gL, cV, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, h, bz, c4, gM, gN, c5, c6, a0, c7, gO, c8, bA, c9 int32
	var da, ap, gP, gQ, gR, gS, bB, db, dc, gT, gU, gV, a1, dd, bC, de int32
	var bD, df, dg, aq, ar, dh, di, r, dj, dk, gW, bE, G, as, dl, gX int32
	var gY, dm, dn, do, dp, dq, at, au, a2, dr, ds, a3, dt, du, Y, dv int32
	var dw, gZ, g0, a4, dx, dy, av, Z, dz, dA, g1, g2, bF, dB, dC, H int32
	var dD, g3, bG, g4, g5, dE, dF, bH, dG, g6, g7, dH, g8, g9, ha, n int32
	var hb, aw, hc, hd, bI, he, hf, hg, dI, A, hh, hi, hj, hk, hl, bJ int32
	var dJ, dK, dL, hm, ax, dM, dN, hn, dO, bK, ho, dP, hp, hq, s, hr int32
	var dQ, hs, dR, bL, ht, hu, bM, dS, hv, bN, bO, bP, hw, hx, hy, dT int32
	var dU, o, dV, dW, dX, hz, hA, hB, hC, dY, dZ, d0, d1, d2, d3, hD int32
	var bQ, hE, ay, d4, d5, hF, hG, hH, d6, w, hI, hJ, d7, hK, hL, hM int32
	var hN, hO, bR, bS, d8, d9, ea, eb, az, aa, ec, ed, hP, hQ, hR, hS int32
	var hT, hU, ee, a5, ef, eg, eh, ei, ej, ek, hV, el, bT, hW, em, hX int32
	var hY, t, hZ, en, h0, eo, bU, h1, h2, bV, ep, h3, h4, h5, h6, eq int32
	var er, x, es, et, h7, h8, h9, ia, eu, ev, ew, ex, ey, ez, ib, eA int32
	var ic, id, B, ie, ig, eB, ih, ii, ij, eC, ik, il, bW, bX, eD, eE int32
	var eF, eG, bY, eH, eI, aA, im, in, io, ip, a6, eJ, eK, eL, eM, iq int32
	var a7, eN, ir, is, it, iu, eO, iv, eP, iw, ix, u, eQ, eR, eS, iy int32
	var iz, a8, eT, bZ, eU, eV, eW, eX, eY, eZ, e0, e1, e2, Q, R, S int32
	var e3, e4, e5, e6, iA, e7, e8, iB, iC, iD, b0, b1, e9, aB, aC, fa int32
	var b2, b3, a9, ba, bb, fb, b4, b5, fc, ab, ac, ad, ae, fd, fe, ff int32
	var fg, fh, fi, fj, I, J, K, L, C, N, y, fk, fl, fm, fn, bc int32
	var bd, be, bf, bg, fo, fp, aD, aE, aF, aG, af, ag, ah, ai, fq, fr int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, fs, ft, T, U, V, W, X int32
	var fu, fv, d, f, e, g, b6, iE, fw, aQ, bh, bi, fx, fy int32
	_, _, _, _, _, _, _ = gt, gS, gV, hM, ij, it, iD
	fz = m.G0
	b = fz - 144
	m.G0 = b
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fA != 0 {
		fx = b
		fy = 0
		goto aB
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fB = m.G5
	if l2 == fB {
		goto aC
	}
	b7 = 153
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = b7
		goto a
	}
	fC = m.G1
	fD = m.G16
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+68209)
	a = m.M
	d = l0
	f = l1
	e = b
	g = b7
a:
	b6 = 0
	iE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if iE == b6 {
		aQ = d
		bh = e
		bi = b6
		goto s
	}
	fw = m.G1
	Fn8364(m)
	a = m.M
	Fn8161(m, fw+75398, g, fw+1010)
	a = m.M
	aQ = d
	bh = e
	bi = b6
s:
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = -1
	Fn8172(m, aQ)
	a = m.M
	fx = bh
	fy = bi
aB:
	m.G0 = fx + 144
	return fy
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = m.G9
	fG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[330])))
	if b8 == fF {
		goto aD
	}
	fH = m.G10
	if b8 != fH {
		goto aE
	}
aD:
	fI = Fn8371(m, bj, b9)
	a = m.M
	l = fI
aF:
	if l != 0 {
		goto aG
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
aE:
	fJ = m.Env.PyObject_GetItem(m, bj, b9)
	a = m.M
	l = fJ
	goto aF
aG:
	fK = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[331])))
	fL = m.G5
	if aj != fL {
		goto aH
	}
	fM = m.G5
	if l != fM {
		goto g
	}
	ak = 1
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ak == 0 {
		goto aI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fW)+52)) = 1
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto aJ
	}
	d = l0
	f = l1
	e = b
	g = 157
	goto a
i:
	if X == 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = T
	f = U
	e = V
	g = W
	goto a
t:
	fs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fs {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft
	if ft != 0 {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	T = aK
	U = aL
	V = aN
	W = aO
	X = aP
	goto i
j:
	if aH == 0 {
		T = l0
		U = l1
		V = b
		W = aI
		X = aJ
		goto i
	}
	aK = l0
	aL = l1
	aM = aH
	aN = b
	aO = aI
	aP = aJ
	goto t
k:
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aH = af
	aI = ag
	aJ = ai
	goto j
l:
	if aF == 0 {
		aH = aD
		aI = aE
		aJ = aG
		goto j
	}
	af = aD
	ag = aE
	ah = aF
	ai = aG
	goto k
H:
	fo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fo {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fp
	if fp != 0 {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aD = bc
	aE = be
	aF = bf
	aG = bg
	goto l
c:
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if y == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if J == 0 {
		aD = I
		aE = K
		aF = L
		aG = N
		goto l
	}
	bc = I
	bd = J
	be = K
	bf = L
	bg = N
	goto H
J:
	I = fe
	J = ff
	K = fg
	L = fh
	C = fi
	N = fj
	y = 0
	goto c
e:
	fd = 0
	fe = ab
	ff = fd
	fg = ac
	fh = fd
	fi = ad
	fj = ae
	goto J
v:
	fc = 0
	ab = fc
	ac = b4
	ad = b5
	ae = fc
	goto e
m:
	fb = 0
	I = a9
	J = fb
	K = D
	L = fb
	C = j
	N = ba
	y = bb
	goto c
w:
	a9 = 0
	ba = b2
	bb = b3
	goto m
f:
	fa = 0
	I = fa
	J = aB
	K = D
	L = fa
	C = j
	N = aC
	y = i
	goto c
x:
	e9 = 0
	I = e9
	J = e9
	K = D
	L = b0
	C = j
	N = b1
	y = i
	goto c
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	e6 = 0
	iA = Fn8372(m)
	a = m.M
	if iA != 0 {
		b0 = G
		b1 = e6
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e3
	e7 = m.G1
	if G != 0 {
		goto aK
	}
	e8 = 29060
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7 + e8
	iB = m.G34
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, e7+55638, b+80)
	a = m.M
	b0 = G
	b1 = e6
	goto x
d:
	af = 0
	ag = Q
	ah = R
	ai = S
	goto k
b:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		aQ = l0
		bh = b
		bi = e0
		goto s
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	aQ = l0
	bh = b
	bi = e2
	goto s
M:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
N:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	hz = m.G26
	if o == hz {
		goto P
	}
	hA = m.G14
	if o == hA {
		goto P
	}
	hB = m.G5
	if o != hB {
		goto aN
	}
P:
	hC = m.G26
	d0 = base.B2i32(o == hC)
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if d0 == 0 {
		goto n
	}
	d3 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[332])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[333])))
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bQ, hE)
	a = m.M
	if ay == 0 {
		goto aP
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		w = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4 + 1
	w = ay
R:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+36))
	if hJ != 0 {
		goto aQ
	}
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7 + 76261
	hK = m.G17
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, d7+67619, b+32)
	a = m.M
	aK = l0
	aL = l1
	aM = w
	aN = b
	aO = 161
	aP = 0
	goto t
aR:
	dT = 0
	dU = m.Env.PyObject_Call(m, s, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto N
	}
	ab = 0
	ac = 160
	ad = s
	ae = dT
	goto e
aS:
	hw = m.G1
	hx = m.G24
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.Env.PyErr_SetString(m, hy, hw+53068)
	a = m.M
	ab = 0
	ac = bL
	ad = s
	ae = bM
	goto e
y:
	ab = 0
	ac = bN
	ad = bO
	ae = bP
	goto e
aT:
	fV = m.Env.PyUnicode_Equal(m, l, aj)
	a = m.M
	ak = base.B2i32(fV != 0)
	goto h
g:
	ca = 155
	z = m.Env.PyObject_RichCompare(m, l, aj, int32(2))
	a = m.M
	if z == 0 {
		b4 = ca
		b5 = l
		goto v
	}
	fQ = m.G26
	if z == fQ {
		goto S
	}
	fR = m.G14
	if z == fR {
		goto S
	}
	fS = m.G5
	if z != fS {
		goto aU
	}
S:
	fT = m.G26
	bl = base.B2i32(z == fT)
aV:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cd = 0
	if cd <= bl {
		ak = bl
		goto h
	}
	bN = ca
	bO = l
	bP = cd
	goto y
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fN = m.G25
	if bk == fN {
		goto g
	}
	fO = m.G27
	if bk != fO {
		goto aW
	}
	if l != aj {
		goto g
	}
	ak = 1
	goto h
aW:
	fP = m.G33
	if bk != fP {
		goto g
	}
	if l != aj {
		goto aT
	}
	ak = 1
	goto h
aU:
	fU = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bl = fU
	goto aV
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g6 = m.G9
	g7 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[330])))
	if dG == g6 {
		goto aX
	}
	g8 = m.G10
	if dG != g8 {
		goto aY
	}
aX:
	g9 = Fn8371(m, bH, dH)
	a = m.M
	n = g9
aZ:
	if n != 0 {
		goto a0
	}
	d = l0
	f = l1
	e = b
	g = 159
	goto a
aJ:
	fX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[334])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if ch == 0 {
		goto a1
	}
	fZ = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bm, cg)
	a = m.M
	p = fZ
a2:
	aR = 0
	D = 157
	if p != 0 {
		goto a3
	}
	ab = aR
	ac = D
	ad = j
	ae = 0
	goto e
a1:
	f0 = m.Env.PyObject_GetAttr(m, bm, cg)
	a = m.M
	p = f0
	goto a2
a3:
	f1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[335])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(f2)+64))
	if cj == 0 {
		goto a4
	}
	f3 = m.G1
	f4 = m.Env.Py_EnterRecursiveCall(m, f3+14034)
	a = m.M
	if f4 == 0 {
		goto a5
	}
	a9 = aR
	ba = 0
	bb = p
	goto m
U:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f9 = m.G11
	if co == f9 {
		goto a6
	}
	ga = m.G13
	if co != ga {
		goto a7
	}
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp <= 1073741823 {
		goto a8
	}
	i = q
	aW = 0
	al = 0
z:
	E = aW
W:
	if al != 0 {
		goto a9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ge = m.G11
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gd != ge {
		goto ba
	}
	if cw <= E {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cx < 1073741824 {
		cz = cx
		bs = bq
		goto X
	}
	bt = bq
Y:
	h = bt
	bz = E + 1
bb:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gM = m.G13
	if c4 == gM {
		goto bc
	}
	gN = m.G11
	if c4 != gN {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 2 {
		ap = c5
		goto Z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		c8 = c6
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = gO
be:
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c9 <= 1073741823 {
		bD = bA
		df = a0
		dg = c9
		goto aa
	}
	aq = bA
	ar = a0
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		at = aq
		au = ar
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di == 0 {
		do = aq
		dp = h
		dq = ar
		goto ac
	}
	at = aq
	au = ar
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if a2 == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	if a3 == 0 {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dt {
		goto B
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = du
	if du != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv + 1
bf:
	dw = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a4 = m.Env.PyObject_VectorcallMethod(m, g0, b+112, int32(-2147483646), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	av = 0
	if a4 == av {
		b2 = av
		b3 = i
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz + 1
bg:
	dA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bF = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	if bF == 0 {
		aB = a4
		aC = av
		goto f
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto bh
	}
	I = bF
	J = a4
	K = D
	L = 0
	C = j
	N = av
	y = i
	goto c
a4:
	bo = 0
	cl = m.Env.PyObject_Call(m, p, ci, bo)
	a = m.M
	if cl == bo {
		b2 = bo
		b3 = p
		goto w
	}
	q = cl
	goto U
a5:
	bn = 0
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, p, ci, bn)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		q = ck
		goto U
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 != 0 {
		b2 = bn
		b3 = p
		goto w
	}
	f6 = m.G1
	f7 = m.G24
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.Env.PyErr_SetString(m, f8, f6+53068)
	a = m.M
	a9 = 0
	ba = bn
	bb = p
	goto m
af:
	if 1073741823 < bp {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	cv = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = aT
	aW = aU
	al = aV
	goto z
a7:
	aS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aS != 0 {
		goto bi
	}
	cs = 0
	fe = aR
	ff = q
	fg = D
	fh = cs
	fi = j
	fj = cs
	goto J
a8:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	cr = 0
	bp = cq
	aT = q
	aU = cr
	aV = cr
	goto af
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if ct == 0 {
		cu = 0
		I = aR
		J = q
		K = D
		L = cu
		C = j
		N = cu
		y = aS
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = gc
	aT = aS
	aU = -1
	aV = ct
	goto af
o:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	cF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[332])))
	bu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[333])))
	gk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bu, gk)
	a = m.M
	if am == 0 {
		goto bj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		k = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	k = am
ah:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+36))
	if gq != 0 {
		goto bk
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ + 76261
	gr = m.G17
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, cJ+67619, b+96)
	a = m.M
	Q = 158
	R = k
	S = 0
	goto d
a9:
	cA = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cA != 0 {
		h = cA
		bz = E
		goto bb
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto o
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn8195(m, cB, gh)
	a = m.M
	if gi != 0 {
		goto bl
	}
	cC = 0
	a9 = cC
	ba = cC
	bb = i
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
	bt = bs
	goto Y
ba:
	if cw <= E {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		bt = br
		goto Y
	}
	cz = cy
	bs = br
	goto X
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto ai
	}
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cH, gm)
	a = m.M
	if gn != 0 {
		goto bm
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
ai:
	cI = Fn8164(m, bu)
	a = m.M
	if cI != 0 {
		k = cI
		goto ah
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bk:
	bv = 0
	cK = 158
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bv {
		Q = cK
		R = k
		S = bv
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gu = m.G9
	gv = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[338])))
	if cL == gu {
		goto bn
	}
	gw = m.G10
	if cL != gw {
		goto bo
	}
bn:
	gx = Fn8371(m, bw, cM)
	a = m.M
	O = gx
bp:
	if O == 0 {
		af = v
		ag = cK
		ah = k
		ai = bv
		goto k
	}
	cN = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[338])))
	gB = m.Env.PyDict_SetItem(m, v, gA, O)
	a = m.M
	if cN <= gB {
		goto bq
	}
	bc = v
	bd = O
	be = 158
	bf = k
	bg = cN
	goto H
bo:
	gy = m.Env.PyObject_GetItem(m, bw, cM)
	a = m.M
	O = gy
	goto bp
bq:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cQ = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[339])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.Env.PyDict_SetItem(m, v, gD, gE)
	a = m.M
	if !(cQ <= gF) {
		af = v
		ag = 158
		ah = k
		ai = cQ
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gH = m.G32
	if gG == gH {
		goto br
	}
	F = 0
	P = k
	aX = -2147483645
	aY = b + 112 | 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	cV = 0
	aZ = Fn8154(m, P, aY, aX, cV)
	a = m.M
	if F == cV {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if aZ != 0 {
		goto bs
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
br:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR + 1
bt:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cS + 1
bu:
	bx = 4
	by = b + 112
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = ao
	P = an
	aX = bx
	aY = by
	goto C
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c2 {
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c3
	if c3 == 0 {
		eZ = aZ
		goto M
	}
	goto b
ac:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	at = do
	au = dq
	goto p
bd:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto bv
	}
	aB = h
	aC = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
	aq = bD
	ar = df
	goto ab
bw:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dd + 1
bx:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= de {
		aq = bC
		ar = a1
		goto ab
	}
	bD = bC
	df = a1
	dg = de
	goto aa
Z:
	if ap < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gP = m.G1
	gQ = m.G34
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+106600, b+48)
	a = m.M
	aB = h
	aC = 0
	goto f
bc:
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if da == 2 {
		goto bw
	}
	ap = da
	goto Z
by:
	bB = 0
	if ap < bB {
		aB = h
		aC = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	db = m.G1
	if ap == 1 {
		goto bz
	}
	dc = 29060
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db + dc
	gT = m.G34
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, db+55638, b+64)
	a = m.M
	aB = h
	aC = bB
	goto f
bz:
	dc = 107136
	goto bA
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	G = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if G == 0 {
		e3 = 0
		goto K
	}
	as = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		e3 = 1
		goto K
	}
	dl = 0
	gX = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gY = Fn8369(m, gX, 2)
	a = m.M
	if gY < dl {
		I = as
		J = dl
		K = D
		L = G
		C = j
		N = r
		y = i
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		at = as
		au = G
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		at = as
		au = G
		goto p
	}
	do = as
	dp = r
	dq = G
	goto ac
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if !(g3 <= bG) {
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG + 1
		g4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
		*(*int32)(unsafe.Add(a, uint32(g4+bG<<2))) = H
		E = bz
		goto W
	}
	g5 = m.Env.PyList_Append(m, j, H)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	if g5 == 0 {
		E = bz
		goto W
	}
	b0 = H
	b1 = av
	goto x
aY:
	ha = m.Env.PyObject_GetItem(m, bH, dH)
	a = m.M
	n = ha
	goto aZ
a0:
	hb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[341])))
	hc = m.G5
	if aw != hc {
		goto bB
	}
	hd = m.G5
	if n != hd {
		goto q
	}
	ax = 1
r:
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if ax == 0 {
		goto b
	}
	hn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[334])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dP == 0 {
		goto bC
	}
	hp = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, bK, dO)
	a = m.M
	s = hp
bD:
	if s != 0 {
		goto bE
	}
	d = l0
	f = l1
	e = b
	g = 160
	goto a
bF:
	hm = m.Env.PyUnicode_Equal(m, n, aw)
	a = m.M
	ax = base.B2i32(hm != 0)
	goto r
q:
	dI = 159
	A = m.Env.PyObject_RichCompare(m, n, aw, int32(2))
	a = m.M
	if A == 0 {
		b4 = dI
		b5 = n
		goto v
	}
	hh = m.G26
	if A == hh {
		goto ap
	}
	hi = m.G14
	if A == hi {
		goto ap
	}
	hj = m.G5
	if A != hj {
		goto bG
	}
ap:
	hk = m.G26
	bJ = base.B2i32(A == hk)
bH:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	dL = 0
	if dL <= bJ {
		ax = bJ
		goto r
	}
	bN = dI
	bO = n
	bP = dL
	goto y
bB:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	he = m.G25
	if bI == he {
		goto q
	}
	hf = m.G27
	if bI != hf {
		goto bI
	}
	if n != aw {
		goto q
	}
	ax = 1
	goto r
bI:
	hg = m.G33
	if bI != hg {
		goto q
	}
	if n != aw {
		goto bF
	}
	ax = 1
	goto r
bG:
	hl = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bJ = hl
	goto bH
bC:
	hq = m.Env.PyObject_GetAttr(m, bK, dO)
	a = m.M
	s = hq
	goto bD
bE:
	hr = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[342])))
	hs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dR == 0 {
		goto aR
	}
	bL = 160
	ht = m.G1
	hu = m.Env.Py_EnterRecursiveCall(m, ht+14034)
	a = m.M
	if hu != 0 {
		b4 = bL
		b5 = s
		goto v
	}
	bM = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, s, dQ, bM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto N
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto aS
	}
	bN = bL
	bO = s
	bP = bM
	goto y
aN:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto aO
	}
	Q = 160
	R = o
	S = dY
	goto d
n:
	hV = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[334])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if em == 0 {
		goto bJ
	}
	hX = m.T0[em].(func(*base.Module, int32, int32) int32)(m, bT, el)
	a = m.M
	t = hX
bK:
	if t != 0 {
		goto bL
	}
	d = l0
	f = l1
	e = b
	g = 162
	goto a
aP:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ar
	}
	hF = m.G20
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, d5, hG)
	a = m.M
	if hH != 0 {
		goto bM
	}
	d = l0
	f = l1
	e = b
	g = 161
	goto a
ar:
	d6 = Fn8164(m, bQ)
	a = m.M
	if d6 != 0 {
		w = d6
		goto R
	}
	d = l0
	f = l1
	e = b
	g = 161
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aQ:
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G32
	if hN == hO {
		goto bN
	}
	az = w
	aa = 0
	ec = b + 112 | 4
	ed = -2147483644
bO:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hU
	ee = 0
	a5 = Fn8154(m, az, ec, ed, ee)
	a = m.M
	if aa == ee {
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto E
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
as:
	if a5 != 0 {
		goto bP
	}
	d = l0
	f = l1
	e = b
	g = 161
	goto a
bN:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d9 + 1
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	az = bR
	aa = bS
	ec = b + 112
	ed = 5
	goto bO
bP:
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
bJ:
	hY = m.Env.PyObject_GetAttr(m, bT, el)
	a = m.M
	t = hY
	goto bK
bL:
	hZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[344])))
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+64))
	if eo == 0 {
		goto bS
	}
	bU = 162
	h1 = m.G1
	h2 = m.Env.Py_EnterRecursiveCall(m, h1+14034)
	a = m.M
	if h2 == 0 {
		goto bT
	}
	Q = bU
	R = t
	S = 0
	goto d
au:
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto av
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	h7 = m.G26
	if x == h7 {
		goto aw
	}
	h8 = m.G14
	if x == h8 {
		goto aw
	}
	h9 = m.G5
	if x != h9 {
		goto bU
	}
aw:
	ia = m.G26
	ew = base.B2i32(x == ia)
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if ew != 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	if ib != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = 1
	eA = 164
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[333])))
	B = Fn8153(m, id)
	a = m.M
	if B == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+36))
	if ig != 0 {
		goto bW
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB + 76261
	ih = m.G17
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, eB+67619, b)
	a = m.M
	eC = 0
	ab = eC
	ac = 164
	ad = B
	ae = eC
	goto e
bS:
	eq = 0
	er = m.Env.PyObject_Call(m, t, en, eq)
	a = m.M
	if er != 0 {
		x = er
		goto au
	}
	Q = 162
	R = t
	S = eq
	goto d
bT:
	bV = 0
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, t, en, bV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ep != 0 {
		x = ep
		goto au
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 != 0 {
		Q = bU
		R = t
		S = bV
		goto d
	}
	h4 = m.G1
	h5 = m.G24
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+53068)
	a = m.M
	Q = bU
	R = t
	S = bV
	goto d
bU:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eu <= ev {
		ew = ev
		goto bV
	}
	aK = l0
	aL = l1
	aM = x
	aN = b
	aO = 162
	aP = eu
	goto t
bW:
	ik = *(*int32)(unsafe.Add(a, uint32(B)+4))
	il = m.G32
	if ik == il {
		goto bX
	}
	bY = 0
	eH = b + 116
	eI = -2147483646
	aA = B
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ip
	a6 = Fn8154(m, aA, eH, eI, 0)
	a = m.M
	Fn8127(m, bY)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	if a6 == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eL {
		goto az
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM
	if eM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
az:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(iq)+32))
	if a7 != 0 {
		goto bZ
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eN + 44748
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, eN+67619, b+16)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 165
	goto a
bX:
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eE + 1
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	bY = bX
	eH = b + 112
	eI = 3
	aA = bW
	goto bY
bZ:
	iu = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[346])))
	iv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eP == 0 {
		goto b2
	}
	iw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, a7, eO)
	a = m.M
	u = iw
b3:
	eQ = 165
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b4:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	a8 = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		goto F
	}
	bZ = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		eV = bZ
		goto b5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eU {
		goto F
	}
	eV = eU
b5:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if a8 == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eX {
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eY
	if eY != 0 {
		goto b
	}
	eZ = a8
	goto M
b2:
	ix = m.Env.PyObject_GetAttr(m, a7, eO)
	a = m.M
	u = ix
	goto b3
aK:
	e8 = 107136
	goto aL
}
func Fn12256(m *base.Module, l0 int32) int32 {
	a := m.M
	var dq, d, dr, a1, ds, dt, du, a2, a3, al, aw, a4, a5, a6, a7, a8 int32
	var a9, ax, dv, dw, dx, dy, ay, ba, az, bb, dz, bc, aA, dA, bd, dB int32
	var be, bf, bg, bh, bi, bj, bk, aB, n, U, bl, bm, aC, dC, dD, I int32
	var am, C, dE, dF, bn, bo, dG, bp, bq, aD, V, dH, dI, aE, an, aF int32
	var aG, ao, ap, aH, aq, aI, aJ, dJ, dK, br, bs, ar, dL, as, bt, bu int32
	var dM, bv, bw, dN, J, bx, dO, by, dP, bz, dQ, bA, dR, bB, dS, bC int32
	var bD, bE, aK, at, dT, dU, dV, bF, W, dW, bG, dX, bH, dY, bI, dZ int32
	var d0, bJ, X, bK, bL, bM, bN, d1, d2, bO, d3, d4, d5, d6, aL, d7 int32
	var d8, d9, ea, aM, eb, ec, bP, ed, ee, v, aN, ef, eg, D, eh, Y int32
	var ei, ej, ek, K, bQ, bR, el, em, en, bS, bT, aO, eo, ep, eq, er int32
	var aP, es, et, s, bU, bV, au, bW, L, eu, ev, ew, bX, bY, N, ex int32
	var ey, ez, bZ, b0, b1, b2, aQ, eA, eB, b3, eC, E, b4, eD, b5, O int32
	var eE, eF, eG, b6, b7, b8, b9, Z, eH, eI, P, ca, eJ, eK, eL, cb int32
	var cc, cd, eM, eN, Q, aR, aS, eO, ce, eP, F, cf, R, cg, ch, ci int32
	var cj, ck, cl, eQ, eR, eS, cm, cn, h, co, t, eT, eU, eV, eW, cp int32
	var eX, eY, eZ, e0, cq, e1, e2, e3, e4, cr, e5, e6, e7, e8, cs, e9 int32
	var fa, fb, fc, ct, fd, fe, ff, fg, cu, fh, fi, fj, fk, cv, fl, fm int32
	var fn, fo, aT, fp, fq, fr, fs, aa, ft, fu, fv, fw, w, fx, ab, cw int32
	var fy, fz, fA, cx, cy, i, u, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, ac, gb, gc, gd, ge int32
	var x, gf, ad, cz, cA, gg, gh, gi, cB, cC, cD, gj, gk, ae, S, cE int32
	var cF, cG, cH, gl, gm, gn, cI, cJ, af, gp, gq, gr, gs, G, gt, cK int32
	var cL, gu, gv, gw, cM, cN, j, cO, y, gx, gy, gz, gA, cP, gB, gC int32
	var gD, gE, cQ, gF, gG, gH, gI, cR, gJ, gK, gL, gM, cS, gN, gO, gP int32
	var gQ, cT, gR, gS, gT, gU, aU, gV, gW, gX, gY, ag, gZ, g0, g1, g2 int32
	var z, g3, ah, cU, g4, g5, g6, cV, cW, k, A, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, ai, hz, hA, hB, hC, B, hD, aj, cX int32
	var cY, hE, hF, hG, cZ, c0, ak, hH, hI, hJ, hK, H, hL, c1, c2, hM int32
	var hN, hO, c3, c4, T, c5, c6, hP, hQ, hR, c7, c8, o, p, c9, da int32
	var q, r, db, dc, b, e, c, dd, de, df, dg, l, aV, aW, dh, di int32
	var hS, hT, hU, aX, aY, dj, dk, f, g, hV, dl, hW, hX, aZ, dm, av int32
	var hY, dn, do, hZ, h0, h1, h2, h3, h4, dp, a0 int32
	var h5, h6, h7 int64
	_, _, _, _, _, _, _ = dz, fx, gf, gt, g3, hD, hL
	dq = m.G0
	d = dq - 256
	m.G0 = d
	dr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[348])))
	if a1 == 0 {
		goto K
	}
	if a1 != l0 {
		goto L
	}
	a0 = 0
m:
	m.G0 = d + 256
	return a0
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
M:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[348]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[349]))) = al
	aw = 0
	if al != 0 {
		goto N
	}
	f = aw
	g = 1
b:
	hV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[348])))
	if dl == 0 {
		goto O
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[349])))
	if f^1|base.B2i32(hX == 0) != 0 {
		av = dl
		goto P
	}
	aZ = m.G1
	Fn12267(m, aZ+47723, g, aZ+3254)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[348])))
	if dm == 0 {
		goto f
	}
	av = dm
P:
	hY = m.G1
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[348]))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[348])))
	if h4 != 0 {
		goto Q
	}
	dp = -1
R:
	a0 = dp
	goto m
L:
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+104035)
	a = m.M
	a0 = -1
	goto m
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
S:
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[350]))) = a6
	if a6 == 0 {
		f = aw
		g = 1
		goto b
	}
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[351]))) = a8
	if a8 == 0 {
		f = aw
		g = 1
		goto b
	}
	a9 = 0
	ax = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[348])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[350])))
	dx = m.Env.PyObject_SetAttrString(m, dv, ax+88284, dw)
	a = m.M
	if !(a9 <= dx) {
		f = a9
		g = 1
		goto b
	}
	dy = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ay&-65536 == 51314688 {
		goto T
	}
	ba = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ay)>>(uint(ba)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 47728
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az + 57881
	bb = d + 48
	dz = m.Env.PyOS_snprintf(m, bb, int32(200), az+79303, d+ba)
	a = m.M
	bc = 1
	aA = 0
	dA = m.Env.PyErr_WarnEx(m, aA, bb, bc)
	a = m.M
	if dA < aA {
		f = aA
		g = bc
		goto b
	}
T:
	bd = 0
	dB = m.G1
	be = m.Env.PyTuple_New(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[352]))) = be
	if be == 0 {
		f = bd
		g = 1
		goto b
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, bg+107136, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[353]))) = bh
	if bh == 0 {
		f = bf
		g = 1
		goto b
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+107136, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[354]))) = bk
	if bk == 0 {
		f = bi
		g = 1
		goto b
	}
	aB = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aB, int32(1924))
	a = m.M
	if n == aB {
		f = aB
		g = 1
		goto b
	}
	U = n + 16
	bl = 0
	bm = bl
	aC = bl
U:
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+687360+aC))))
	I = bm
	am = dD | 65280
	C = aC + 1
V:
	if am&1 == 0 {
		goto W
	}
	dE = m.G1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+687360+C))))
	*(*uint8)(unsafe.Add(a, uint32(U+I))) = uint8(dF)
	bn = 1
	ao = I + bn
	ap = C + bn
X:
	if 1924 <= uint32(ao) {
		goto Y
	}
	if am&512 == 0 {
		bm = ao
		aC = ap
		goto U
	}
	I = ao
	am = int32(uint32(am) >> 1)
	C = ap
	goto V
Y:
	if ap != 1512 {
		goto Z
	}
	aH = 0
	aq = aH
	aI = aH
	aJ = aH
aa:
	dJ = m.G1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+686976+aq))))
	br = dK & 63
	bs = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aI, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	if ar == bs {
		as = ar
		goto n
	}
	if uint32(aJ) < 20 {
		as = ar
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	as = dL
n:
	if as != 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	f = 0
	g = 1
	goto b
W:
	bo = C + 2
	dG = m.G1
	bp = dG + 687360 + C
	bq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	aD = bq & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if bq <= -1 {
		goto ac
	}
	aE = bo
	an = V
	aF = aD
p:
	aG = an + 3
	if aG == 0 {
		goto ad
	}
	base.MemoryCopy(m, U+I, U+(I-(aF+an))+-3, aG)
ad:
	ao = aG + I
	ap = aE
	goto X
ac:
	if !(base.I32_extend8_s(V) < 0) {
		aE = bo
		an = V & 31
		aF = V<<2&384 + aD
		goto p
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+687360+C+2))))
	aE = C + 3
	an = dI
	aF = V<<7&16256 + aD
	goto p
Z:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+77807)
	a = m.M
	aX = 0
	aY = 1
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		f = aX
		g = aY
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		f = aX
		g = aY
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aX
	g = aY
	goto b
ae:
	dN = m.G1
	J = U + bv
	bx = m.Env.PyBytes_FromStringAndSize(m, J, int32(55))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[355]))) = bx
	if bx == 0 {
		goto h
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, J+55, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[356]))) = by
	if by == 0 {
		goto h
	}
	dP = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, J+241, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[357]))) = bz
	if bz == 0 {
		goto h
	}
	dQ = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, J+313, int32(332))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[358]))) = bA
	if bA == 0 {
		goto h
	}
	dR = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+645, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[359]))) = bB
	if bB == 0 {
		goto h
	}
	dS = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+817, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[360]))) = bC
	if bC == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aK = 120
af:
	at = 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT+1030580+aK)))
	dV = m.Env.PyObject_Hash(m, dU)
	a = m.M
	if dV == -1 {
		goto ag
	}
	bF = aK + 4
	if bF != 516 {
		aK = bF
		goto af
	}
	W = 0
	dW = m.G1
	bG = m.Env.PyLong_FromLong(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[361]))) = bG
	if bG == W {
		f = W
		g = at
		goto b
	}
	dX = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[362]))) = bH
	if bH == 0 {
		f = W
		g = at
		goto b
	}
	dY = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[363]))) = bI
	if bI == 0 {
		f = W
		g = at
		goto b
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto g
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	bJ = 1
	X = m.Env.PyTuple_Pack(m, bJ, d)
	a = m.M
	if X == 0 {
		goto ah
	}
	bK = m.G1
	bL = Fn12257(m, 0, bK+902688, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[364]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bO = bL
		goto ai
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[364])))
	bO = d2
ai:
	if bO != 0 {
		goto ak
	}
ah:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		l = bJ
		goto c
	}
ak:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto g
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[365])))
	if d6 == 0 {
		goto al
	}
	aL = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[348])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[366])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[367])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto g
	}
al:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto g
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aM, eb+47728)
	a = m.M
	if ec != 0 {
		goto am
	}
	bP = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[348])))
	ee = m.Env.PyDict_SetItemString(m, aM, bP+47728, ed)
	a = m.M
	if ee < 0 {
		goto g
	}
am:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[368]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[369]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[370]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[371]))) = v + 1031060
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[372]))) = v + 1031020
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[373]))) = v + 1030964
	ef = Fn12258(m)
	a = m.M
	if ef < 0 {
		goto g
	}
	eg = Fn12259(m)
	a = m.M
	if eg < 0 {
		goto g
	}
	D = 1
	eh = Fn12260(m)
	a = m.M
	if 0 <= eh {
		goto an
	}
	f = D
	g = 1
	goto b
ab:
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM+1030580+aq+120))) = as
	bv = aI + br
	bw = aJ + 1
	if bw != 93 {
		aq = aq + 4
		aI = bv
		aJ = bw
		goto aa
	}
	goto ae
h:
	aV = 0
	aW = 1
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		f = aV
		g = aW
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		f = aV
		g = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aV
	g = aW
	goto b
c:
	f = 1
	g = l
	goto b
g:
	l = 1
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		f = D
		g = b
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		f = D
		g = b
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		f = D
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	g = b
	goto b
e:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		l = q
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
ag:
	f = 0
	g = at
	goto b
an:
	Y = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h6
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ek
	K = Fn12261(m, d+48, 7)
	a = m.M
	if K == 0 {
		f = D
		g = 98
		goto b
	}
	bQ = 0
	bR = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[349])))
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[379])))
	en = m.Env.PyDict_SetItem(m, el, em, K)
	a = m.M
	if !(bQ <= en) {
		b = 98
		e = K
		c = bQ
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	aO = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[349])))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[380])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[381])))
	er = m.Env.PyDict_SetItem(m, eo, ep, eq)
	a = m.M
	if !(0 <= er) {
		f = D
		g = 103
		goto b
	}
	aP = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_rotl(h7, int64(32))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[382])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[383])))
	s = Fn12262(m, es, d+48, 2, et, 1)
	a = m.M
	if s == 0 {
		l = 105
		goto c
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[377])))
	au = 105
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[376])))
	L = Fn12263(m, s, bW)
	a = m.M
	if L == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[349])))
	ew = m.Env.PyDict_SetItem(m, ev, bW, L)
	a = m.M
	if ew < 0 {
		b = au
		e = s
		c = L
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = Fn12263(m, s, bV)
	a = m.M
	if N == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[349])))
	ez = m.Env.PyDict_SetItem(m, ey, bV, N)
	a = m.M
	if ez < 0 {
		b = au
		e = s
		c = N
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[384])))
	b3 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[385])))
	E = Fn12262(m, eB, d+48, b3, eC, b3)
	a = m.M
	if E == 0 {
		l = 106
		goto c
	}
	b4 = 106
	eD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[378])))
	O = Fn12263(m, E, b5)
	a = m.M
	if O == 0 {
		b = b4
		e = E
		c = 0
		goto a
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[349])))
	eG = m.Env.PyDict_SetItem(m, eF, b5, O)
	a = m.M
	if eG < 0 {
		b = b4
		e = E
		c = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	Z = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[386])))
	P = Fn12262(m, eI, Z, Z, Z, Z)
	a = m.M
	if P == 0 {
		l = 107
		goto c
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[349])))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[386])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, P)
	a = m.M
	if !(0 <= eL) {
		b = 107
		e = P
		c = Z
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cd = 109
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[378])))
	Q = Fn12264(m, eN)
	a = m.M
	if Q == 0 {
		l = cd
		goto c
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR
	aS = m.G26
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aS
	eO = m.G14
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eO
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	eP = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[387])))
	if F == ce {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
ap:
	R = m.Env.PyObject_Vectorcall(m, Q, d+48|4, int32(-2147483648), F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		l = cd
		goto c
	}
	ck = 0
	cl = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[349])))
	eR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[388])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, R)
	a = m.M
	if ck <= eS {
		goto aq
	}
	b = 109
	e = R
	c = ck
	goto a
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		l = o
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
ao:
	o = 109
	p = Q
	goto d
aq:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	h = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if h == 0 {
		l = 119
		goto c
	}
	co = 0
	t = 119
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[389])))
	eV = m.G14
	eW = m.Env.PyDict_SetItem(m, h, eU, eV)
	a = m.M
	if eW < co {
		b = t
		e = h
		c = co
		goto a
	}
	cp = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[390])))
	eZ = m.G26
	e0 = m.Env.PyDict_SetItem(m, h, eY, eZ)
	a = m.M
	if e0 < cp {
		b = t
		e = h
		c = cp
		goto a
	}
	cq = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[391])))
	e3 = m.G26
	e4 = m.Env.PyDict_SetItem(m, h, e2, e3)
	a = m.M
	if e4 < cq {
		b = t
		e = h
		c = cq
		goto a
	}
	cr = 0
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[392])))
	e7 = m.G26
	e8 = m.Env.PyDict_SetItem(m, h, e6, e7)
	a = m.M
	if e8 < cr {
		b = t
		e = h
		c = cr
		goto a
	}
	cs = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[393])))
	fb = m.G5
	fc = m.Env.PyDict_SetItem(m, h, fa, fb)
	a = m.M
	if fc < cs {
		b = t
		e = h
		c = cs
		goto a
	}
	ct = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[394])))
	ff = m.G5
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < ct {
		b = t
		e = h
		c = ct
		goto a
	}
	cu = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[395])))
	fj = m.G5
	fk = m.Env.PyDict_SetItem(m, h, fi, fj)
	a = m.M
	if fk < cu {
		b = t
		e = h
		c = cu
		goto a
	}
	cv = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[396])))
	fn = m.G5
	fo = m.Env.PyDict_SetItem(m, h, fm, fn)
	a = m.M
	if fo < cv {
		b = t
		e = h
		c = cv
		goto a
	}
	aT = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[397])))
	fr = m.G14
	fs = m.Env.PyDict_SetItem(m, h, fq, fr)
	a = m.M
	if fs < aT {
		b = t
		e = h
		c = aT
		goto a
	}
	aa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[374])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[398])))
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[349])))
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[399])))
	w = Fn12265(m, aa+902592, ft, fu, fv, fw)
	a = m.M
	if w == 0 {
		b = t
		e = h
		c = aT
		goto a
	}
	fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	if ab == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cw = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[349])))
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[374])))
	fA = m.Env.PyDict_SetItem(m, fy, fz, w)
	a = m.M
	if !(0 <= fA) {
		o = 119
		p = w
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		l = 184
		goto c
	}
	u = 184
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[389])))
	fD = m.G14
	fE = m.Env.PyDict_SetItem(m, i, fC, fD)
	a = m.M
	if fE < 0 {
		o = u
		p = i
		goto d
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[390])))
	fH = m.G26
	fI = m.Env.PyDict_SetItem(m, i, fG, fH)
	a = m.M
	if fI < 0 {
		o = u
		p = i
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[391])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, i, fK, fL)
	a = m.M
	if fM < 0 {
		o = u
		p = i
		goto d
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[392])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, i, fO, fP)
	a = m.M
	if fQ < 0 {
		o = u
		p = i
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[393])))
	fT = m.G5
	fU = m.Env.PyDict_SetItem(m, i, fS, fT)
	a = m.M
	if fU < 0 {
		o = u
		p = i
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[394])))
	fX = m.G5
	fY = m.Env.PyDict_SetItem(m, i, fW, fX)
	a = m.M
	if fY < 0 {
		o = u
		p = i
		goto d
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[395])))
	f1 = m.G5
	f2 = m.Env.PyDict_SetItem(m, i, f0, f1)
	a = m.M
	if f2 < 0 {
		o = u
		p = i
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[396])))
	f5 = m.G5
	f6 = m.Env.PyDict_SetItem(m, i, f4, f5)
	a = m.M
	if f6 < 0 {
		o = u
		p = i
		goto d
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[397])))
	f9 = m.G14
	ga = m.Env.PyDict_SetItem(m, i, f8, f9)
	a = m.M
	if ga < 0 {
		o = u
		p = i
		goto d
	}
	ac = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[400])))
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[398])))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[349])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[401])))
	x = Fn12265(m, ac+902608, gb, gc, gd, ge)
	a = m.M
	if x == 0 {
		o = u
		p = i
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	if ad == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	cz = 0
	cA = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[349])))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[400])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, x)
	a = m.M
	if !(cz <= gi) {
		b = 184
		e = x
		c = cz
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cD = 244
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[376])))
	ae = Fn12264(m, gk)
	a = m.M
	if ae == 0 {
		l = cD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	S = Fn12266(m, ae, d+52, -2147483648, 0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if S == 0 {
		l = cD
		goto c
	}
	cG = 0
	cH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[349])))
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[402])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, S)
	a = m.M
	if !(cG <= gn) {
		b = 244
		e = S
		c = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	af = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[403])))
	gq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[398])))
	gr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[349])))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[404])))
	G = Fn12265(m, af+902624, gp, gq, gr, gs)
	a = m.M
	if G == 0 {
		l = 247
		goto c
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = 0
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[349])))
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[403])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, G)
	a = m.M
	if !(cK <= gw) {
		b = 247
		e = G
		c = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = 277
		goto c
	}
	cO = 0
	y = 277
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[393])))
	gz = m.G5
	gA = m.Env.PyDict_SetItem(m, j, gy, gz)
	a = m.M
	if gA < cO {
		b = y
		e = j
		c = cO
		goto a
	}
	cP = 0
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[405])))
	gD = m.G5
	gE = m.Env.PyDict_SetItem(m, j, gC, gD)
	a = m.M
	if gE < cP {
		b = y
		e = j
		c = cP
		goto a
	}
	cQ = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[406])))
	gH = m.G5
	gI = m.Env.PyDict_SetItem(m, j, gG, gH)
	a = m.M
	if gI < cQ {
		b = y
		e = j
		c = cQ
		goto a
	}
	cR = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[407])))
	gL = m.G5
	gM = m.Env.PyDict_SetItem(m, j, gK, gL)
	a = m.M
	if gM < cR {
		b = y
		e = j
		c = cR
		goto a
	}
	cS = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[408])))
	gP = m.G5
	gQ = m.Env.PyDict_SetItem(m, j, gO, gP)
	a = m.M
	if gQ < cS {
		b = y
		e = j
		c = cS
		goto a
	}
	cT = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[409])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, j, gS, gT)
	a = m.M
	if gU < cT {
		b = y
		e = j
		c = cT
		goto a
	}
	aU = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[410])))
	gX = m.G5
	gY = m.Env.PyDict_SetItem(m, j, gW, gX)
	a = m.M
	if gY < aU {
		b = y
		e = j
		c = aU
		goto a
	}
	ag = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[375])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[398])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[349])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[411])))
	z = Fn12265(m, ag+902640, gZ, g0, g1, g2)
	a = m.M
	if z == 0 {
		b = y
		e = j
		c = aU
		goto a
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	if ah == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[349])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[375])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, z)
	a = m.M
	if !(0 <= g6) {
		q = 277
		r = z
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = 313
		goto c
	}
	A = 313
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[393])))
	g9 = m.G5
	ha = m.Env.PyDict_SetItem(m, k, g8, g9)
	a = m.M
	if ha < 0 {
		q = A
		r = k
		goto e
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[405])))
	hd = m.G5
	he = m.Env.PyDict_SetItem(m, k, hc, hd)
	a = m.M
	if he < 0 {
		q = A
		r = k
		goto e
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[406])))
	hh = m.G5
	hi = m.Env.PyDict_SetItem(m, k, hg, hh)
	a = m.M
	if hi < 0 {
		q = A
		r = k
		goto e
	}
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[407])))
	hl = m.G5
	hm = m.Env.PyDict_SetItem(m, k, hk, hl)
	a = m.M
	if hm < 0 {
		q = A
		r = k
		goto e
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[408])))
	hp = m.G5
	hq = m.Env.PyDict_SetItem(m, k, ho, hp)
	a = m.M
	if hq < 0 {
		q = A
		r = k
		goto e
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[409])))
	ht = m.G5
	hu = m.Env.PyDict_SetItem(m, k, hs, ht)
	a = m.M
	if hu < 0 {
		q = A
		r = k
		goto e
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[410])))
	hx = m.G5
	hy = m.Env.PyDict_SetItem(m, k, hw, hx)
	a = m.M
	if hy < 0 {
		q = A
		r = k
		goto e
	}
	ai = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[412])))
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[398])))
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[349])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[413])))
	B = Fn12265(m, ai+902656, hz, hA, hB, hC)
	a = m.M
	if B == 0 {
		q = A
		r = k
		goto e
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	cX = 0
	cY = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[349])))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[412])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, B)
	a = m.M
	if !(cX <= hG) {
		b = 313
		e = B
		c = cX
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto I
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ak = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[414])))
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[398])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[349])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[415])))
	H = Fn12265(m, ak+902672, hH, hI, hJ, hK)
	a = m.M
	if H == 0 {
		l = 389
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c1 = 0
	c2 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[349])))
	hN = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[414])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, H)
	a = m.M
	if !(c1 <= hO) {
		b = 389
		e = H
		c = c1
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto g
	}
	c5 = 0
	c6 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[349])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[416])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, T)
	a = m.M
	if !(c5 <= hR) {
		b = 1
		e = T
		c = c5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
O:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto f
	}
	h0 = m.G1
	h1 = m.G3
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+47723)
	a = m.M
	goto f
Q:
	dp = 0
	goto R
}
