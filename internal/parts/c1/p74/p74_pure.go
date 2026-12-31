//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p73"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 71905
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 107899
	fw = m.G16
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+107279, b)
	a = m.M
b:
	fh = m.G1
	Fn277(m, fh+71901, 745, fh+2009)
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
	Fn277(m, eY+71901, ag, eY+2009)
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
	fp = Fn411(m, l3, l1+l2<<2, b+64, ba, b+60, l2, a8, fo+71905, ba)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 71905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 107899
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aK+107279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 87756
	fg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ch = J + 7868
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
	cj = J + 29282
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, J+107279, b)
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
	Fn2266(m, cs+84387, 12, cs+777)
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
	Fn2266(m, eB+84387, l, eB+777)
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
	eZ = Fn2356(m, l3, l1+l2<<2, b+128, ba, b+160, l2, a4, eY+87756, ba)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 107899
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, ap+107279, b+96)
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
	ch = J + 8549
	goto ax
ay:
	ci = 1
	goto az
aA:
	cj = J + 107899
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
	m.Env.PyErr_SetString(m, ft, fr+72008)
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
	er = 29282
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eq + er
	g3 = m.G34
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eq+56102, b+80)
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
	ga = m.Env.PyErr_Format(m, f9, f7+107363, b+48)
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
	dl = 29282
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk + dl
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dk+56102, b+64)
	a = m.M
bW:
	P = 0
	Q = 41
	R = dj
	S = o
	goto g
bX:
	dl = 107899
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
		gs = m.G16
		gt = *(*int32)(unsafe.Add(a, uint32(gs)))
		gu = m.Env.PyErr_Format(m, gt, dG+29047, b+32)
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
	er = 107899
	goto bt
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, d1, c, d2, aF, aG, a4, aH, d3, d4, ac, at, d5, d6, d7, au int32
	var a5, b, d8, a6, d9, a7, ea, av, eb, ec, ed, a8, a9, ee, K, ba int32
	var bb, ef, eg, d, bc, aI, bd, be, bf, eh, bg, ei, bh, ej, ek, L int32
	var bi, el, em, en, eo, bj, bk, bl, bm, bn, ep, bo, eq, bp, er, es int32
	var e, al, et, bq, eu, ev, aJ, br, ew, aK, bs, aL, S, ex, ey, ez int32
	var eA, eB, aw, bt, bu, eC, bv, eD, ax, aM, bw, bx, by, bz, bA, am int32
	var bB, aN, aO, aP, eE, eF, aQ, bC, eG, aR, bD, eH, aS, bE, aT, T int32
	var eI, eJ, eK, eL, eM, ay, bF, bG, eN, eO, eP, eQ, eR, bH, eS, eT int32
	var eU, eV, eW, bI, eX, eY, eZ, e0, U, e1, e2, e3, e4, e5, az, bJ int32
	var bK, aU, aV, Y, e6, e7, aW, f, bL, bM, bN, e8, aX, e9, an, bO int32
	var bP, fa, fb, fc, bQ, g, fd, bR, fe, bS, ff, fg, P, E, fh, bT int32
	var fi, bU, fj, fk, h, fl, bV, fm, bW, fn, fo, i, I, fp, bX, fq int32
	var bY, fr, fs, j, N, ft, bZ, fu, b0, fv, fw, A, Q, fx, b1, fy int32
	var b2, fz, fA, C, V, fB, b3, fC, b4, fD, fE, D, Z, fF, b5, fG int32
	var b6, fH, fI, F, ad, fJ, b7, fK, b8, fL, fM, J, aj, fN, b9, fO int32
	var ca, fP, fQ, W, cb, aY, fR, cc, fS, cd, fT, fU, O, aA, ce, cf int32
	var fV, cg, fW, ch, fX, fY, R, ci, cj, ck, cl, cm, cn, fZ, co, f0 int32
	var cp, f1, f2, X, aZ, f3, cq, f4, cr, f5, f6, aa, cs, f7, ct, f8 int32
	var cu, f9, ga, ae, gb, gc, a0, a1, cv, cw, cx, cy, cz, ak, af, cA int32
	var gd, ag, cB, ah, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, ge, da, gf, db, gg, gh, dc, dd, de, gi int32
	var df, gj, dg, gk, gl, dh, gm, di, gn, dj, gp, gq, a2, dk, G, k int32
	var l, B, n, o, p, q, r, s, t, u, v, w, x, y, z, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, ao int32
	var aB, aC, dR, dS, dT, dU, H, dV, aD, dW, dX, ai, ab, aE, dY, dZ int32
	var d0, ap, aq int32
	var gr int64
	var gs, gt, ar, as float64
	_, _ = d7, ed
	a3 = 0
	d1 = m.G0
	c = d1 - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a3
	d2 = m.G1
	gr = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gr
	if l3 == a3 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto f
	}
	if aF == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 56619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av + 107899
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, av+107279, c)
	a = m.M
f:
	d0 = m.G1
	Fn3811(m, d0+56590, 1117, d0+1634)
	a = m.M
	ap = 0
	aq = c
i:
	m.G0 = aq + 128
	return ap
F:
	if K == 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
an:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bb
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	d = m.Env.PyObject_VectorcallMethod(m, eg, c+64, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto j
	}
	aI = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		be = aI
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto j
	}
	be = bd
ao:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if d == 0 {
		goto G
	}
	eh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[246])))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bh == 0 {
		goto ap
	}
	ej = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	L = ej
aq:
	bi = 1132
	if L == 0 {
		H = bi
		goto c
	}
	el = m.G26
	if L == el {
		goto H
	}
	em = m.G14
	if L == em {
		goto H
	}
	en = m.G5
	if L != en {
		goto ar
	}
H:
	eo = m.G26
	bl = base.B2i32(L == eo)
as:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	if bl == 0 {
		goto at
	}
	ep = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[247])))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bp == 0 {
		goto au
	}
	er = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	e = er
av:
	if e == 0 {
		H = bi
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G25
	if al != et {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G25
	if bq != eu {
		goto ax
	}
	gs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(gs, gt) != 0 {
		goto d
	}
	f = 1
a:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if f == 0 {
		goto K
	}
at:
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[248])))
	aX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[249])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aX, e9)
	a = m.M
	if an == 0 {
		goto ay
	}
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		g = an
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bO + 1
	g = an
L:
	fd = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[250])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if bS == 0 {
		goto az
	}
	ff = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, b, bR)
	a = m.M
	P = ff
aA:
	E = 0
	if P != 0 {
		goto aB
	}
	dk = 1134
aC:
	G = 0
	k = G
	l = E
	B = g
	n = dk
	o = G
	p = G
	q = G
	r = G
	s = G
	t = G
	u = G
	v = G
	w = G
	x = G
	y = G
	z = G
b:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if z == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if P == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto n
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if w == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto v
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto w
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto x
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l == 0 {
		H = n
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		H = n
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		H = n
		goto c
	}
	dT = l
	dU = n
aD:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	H = dU
c:
	dV = m.G1
	Fn3811(m, dV+56590, H, dV+1634)
	a = m.M
	aD = 0
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		ai = aD
		ab = c
		goto y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		ai = aD
		ab = c
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ai = aD
	ab = c
y:
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	if aE == 0 {
		ap = ai
		aq = ab
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dY {
		ap = ai
		aq = ab
		goto i
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		ap = ai
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ap = ai
	aq = ab
	goto i
aF:
	ee = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	K = ee
	goto F
aG:
	if ac == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
z:
	d8 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[251])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if a7 == 0 {
		goto aF
	}
	ea = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	K = ea
	goto F
D:
	if l2 != 1 {
		goto am
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	b = au
	goto z
E:
	aH = 0
	d3 = m.G1
	d4 = Fn3972(m, l3, l1+l2<<2, c+64, aH, c+60, l2, aF, d3+56619, aH)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d4 < aH {
		goto aG
	}
	if l2 != 0 {
		b = ac
		goto z
	}
	if ac != 0 {
		b = ac
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at + 56619
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at + 107899
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, at+107279, c+32)
	a = m.M
	goto f
al:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	goto E
N:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		H = aC
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		H = aC
		goto c
	}
	dT = aB
	dU = aC
	goto aD
h:
	aB = ao
	aC = 1132
	goto N
G:
	bk = m.G1
	Fn3811(m, bk+56590, 1131, bk+1634)
	a = m.M
	ai = 0
	ab = c
	goto y
ap:
	ek = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	L = ek
	goto aq
ar:
	bj = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto as
	}
	ao = L
	goto h
aJ:
	k = R
	l = ae
	B = ak
	n = 1133
	o = h
	p = i
	q = aa
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = af
	goto b
K:
	gm = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[246])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if dj == 0 {
		goto aK
	}
	gp = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, b, di)
	a = m.M
	a2 = gp
aL:
	if a2 != 0 {
		aD = a2
		goto aE
	}
	H = 1150
	goto c
au:
	es = m.Env.PyObject_GetAttr(m, b, bo)
	a = m.M
	e = es
	goto av
A:
	f = base.B2i32(aW != 0)
	goto a
d:
	f = 0
	goto a
aM:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = e6 - e7
	goto A
e:
	if Y < 0 {
		ao = e
		goto h
	}
	f = Y
	goto a
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	Y = aV
	goto e
g:
	U = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if U == 0 {
		ao = e
		goto h
	}
	e1 = m.G26
	if U == e1 {
		goto O
	}
	e2 = m.G14
	if U == e2 {
		goto O
	}
	e3 = m.G5
	if U != e3 {
		goto aN
	}
O:
	e4 = m.G26
	az = base.B2i32(U == e4)
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		Y = az
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		Y = az
		goto e
	}
	aU = U
	aV = az
	goto B
aw:
	eC = m.G27
	if al != eC {
		goto aP
	}
	if e == d {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G27
	if bv != eD {
		goto aQ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax != aM {
		goto aR
	}
	am = int32(uint32(ax) >> 3)
aS:
	if am != 0 {
		goto aT
	}
	f = 0
	goto a
ax:
	ev = m.G27
	if bq != ev {
		goto g
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto aU
	}
	br = 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(ar, base.F64_convert_i32_s(ew*(br-aJ&3))) != 0 {
		goto d
	}
	f = br
	goto a
aU:
	aK = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ar)<<1) {
		f = aK
		goto a
	}
	bs = aJ & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto aV
	}
	aL = 1
	if uint32(aL) < uint32(bs) {
		f = aL
		goto a
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		f = aL
		goto a
	}
aW:
	S = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if S == 0 {
		ao = e
		goto h
	}
	ex = m.G26
	if S == ex {
		goto P
	}
	ey = m.G14
	if S == ey {
		goto P
	}
	ez = m.G5
	if S != ez {
		goto aX
	}
P:
	eA = m.G26
	aw = base.B2i32(S == eA)
aY:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		Y = aw
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu == 0 {
		aU = S
		aV = aw
		goto B
	}
	Y = aw
	goto e
aV:
	if bs == 0 {
		f = aK
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		f = aK
		goto a
	}
	goto aW
aX:
	eB = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	aw = eB
	goto aY
aP:
	eN = m.G33
	if al != eN {
		goto aZ
	}
	if e == d {
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G33
	if eO != eP {
		goto g
	}
	eQ = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	f = base.B2i32(eQ == 0)
	goto a
aQ:
	eG = m.G25
	if bv != eG {
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aR) {
		goto a0
	}
	bD = 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(as, base.F64_convert_i32_s(eH*(bD-aR&3))) != 0 {
		f = bD
		goto a
	}
	goto d
aR:
	bw = 3
	bx = ax & bw
	if bx != aM&bw {
		f = 1
		goto a
	}
	by = 1
	bz = 3
	bA = int32(uint32(ax) >> (uint(bz) % 32))
	if base.B2i32(bA-int32(uint32(aM)>>(uint(bz)%32)) != 0)&base.B2i32(bx != by) != 0 {
		f = by
		goto a
	}
	am = bA
	goto aS
aT:
	if am == 1 {
		goto aM
	}
	bB = am<<2 + 8
	aN = am
	aO = e + bB
	aP = d + bB
a1:
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = eE - eF
	if uint32(aN) < 2 {
		aW = aQ
		goto A
	}
	bC = -4
	if aQ == 0 {
		aN = aN + -1
		aO = aO + bC
		aP = aP + bC
		goto a1
	}
	aW = aQ
	goto A
a0:
	aS = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(as)<<1) {
		f = aS
		goto a
	}
	bE = aR & 3
	if base.F64_ge(as, float64(0)) == 0 {
		goto a2
	}
	aT = 1
	if uint32(aT) < uint32(bE) {
		f = aT
		goto a
	}
	if base.F64_lt(as, float64(1.073741824e+09)) != 0 {
		f = aT
		goto a
	}
a3:
	T = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if T == 0 {
		ao = e
		goto h
	}
	eI = m.G26
	if T == eI {
		goto Q
	}
	eJ = m.G14
	if T == eJ {
		goto Q
	}
	eK = m.G5
	if T != eK {
		goto a4
	}
Q:
	eL = m.G26
	ay = base.B2i32(T == eL)
a5:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		Y = ay
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG == 0 {
		aU = T
		aV = ay
		goto B
	}
	Y = ay
	goto e
a2:
	if bE == 0 {
		f = aS
		goto a
	}
	if base.F64_gt(as, float64(-1.073741824e+09)) != 0 {
		f = aS
		goto a
	}
	goto a3
a4:
	eM = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	ay = eM
	goto a5
aZ:
	eR = m.G42
	if al != eR {
		goto a6
	}
	if e == d {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G42
	if bH != eS {
		goto a7
	}
	eT = Fn3983(m, e, d)
	a = m.M
	f = eT
	goto a
a6:
	eW = m.G38
	if al != eW {
		goto g
	}
	if e == d {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eX = m.G38
	if bI != eX {
		goto a8
	}
	eY = Fn3985(m, e, d)
	a = m.M
	f = eY
	goto a
a7:
	eU = m.G38
	if bH != eU {
		goto g
	}
	eV = Fn3984(m, e, d)
	a = m.M
	f = eV
	goto a
a8:
	eZ = m.G42
	if bI != eZ {
		goto g
	}
	e0 = Fn3986(m, e, d)
	a = m.M
	f = e0
	goto a
aN:
	e5 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	az = e5
	goto aO
ay:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bP, fb)
	a = m.M
	if fc != 0 {
		goto a9
	}
	H = 1133
	goto c
R:
	bQ = Fn3814(m, aX)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto L
	}
	H = 1133
	goto c
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
az:
	fg = m.Env.PyObject_GetAttr(m, b, bR)
	a = m.M
	P = fg
	goto aA
aB:
	fh = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[252])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bU == 0 {
		goto ba
	}
	fj = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, b, bT)
	a = m.M
	h = fj
bb:
	if h != 0 {
		goto bc
	}
	dk = 1135
	goto aC
ba:
	fk = m.Env.PyObject_GetAttr(m, b, bT)
	a = m.M
	h = fk
	goto bb
bc:
	fl = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[253])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bW == 0 {
		goto bd
	}
	fn = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	i = fn
be:
	if i != 0 {
		goto bf
	}
	I = 0
	k = I
	l = E
	B = g
	n = 1136
	o = h
	p = I
	q = I
	r = I
	s = I
	t = I
	u = I
	v = I
	w = I
	x = I
	y = I
	z = I
	goto b
bd:
	fo = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	i = fo
	goto be
bf:
	fp = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[254])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bY == 0 {
		goto bg
	}
	fr = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, b, bX)
	a = m.M
	j = fr
bh:
	if j != 0 {
		goto bi
	}
	N = 0
	k = N
	l = E
	B = g
	n = 1137
	o = h
	p = i
	q = N
	r = N
	s = N
	t = N
	u = N
	v = N
	w = N
	x = N
	y = N
	z = N
	goto b
bg:
	fs = m.Env.PyObject_GetAttr(m, b, bX)
	a = m.M
	j = fs
	goto bh
bi:
	ft = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[255])))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if b0 == 0 {
		goto bj
	}
	fv = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, b, bZ)
	a = m.M
	A = fv
bk:
	if A != 0 {
		goto bl
	}
	Q = 0
	k = Q
	l = E
	B = g
	n = 1138
	o = h
	p = i
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = j
	z = Q
	goto b
bj:
	fw = m.Env.PyObject_GetAttr(m, b, bZ)
	a = m.M
	A = fw
	goto bk
bl:
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[256])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b2 == 0 {
		goto bm
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	C = fz
bn:
	if C != 0 {
		goto bo
	}
	V = 0
	k = V
	l = E
	B = g
	n = 1139
	o = h
	p = i
	q = V
	r = V
	s = V
	t = V
	u = V
	v = V
	w = V
	x = A
	y = j
	z = V
	goto b
bm:
	fA = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	C = fA
	goto bn
bo:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[257])))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto bp
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	D = fD
bq:
	if D != 0 {
		goto br
	}
	Z = 0
	k = Z
	l = E
	B = g
	n = 1140
	o = h
	p = i
	q = Z
	r = Z
	s = Z
	t = Z
	u = Z
	v = Z
	w = C
	x = A
	y = j
	z = Z
	goto b
bp:
	fE = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	D = fE
	goto bq
br:
	fF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[258])))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if b6 == 0 {
		goto bs
	}
	fH = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	F = fH
bt:
	if F != 0 {
		goto bu
	}
	ad = 0
	k = ad
	l = E
	B = g
	n = 1141
	o = h
	p = i
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = D
	w = C
	x = A
	y = j
	z = ad
	goto b
bs:
	fI = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	F = fI
	goto bt
bu:
	fJ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[259])))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if b8 == 0 {
		goto bv
	}
	fL = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	J = fL
bw:
	if J != 0 {
		goto bx
	}
	aj = 0
	k = aj
	l = E
	B = g
	n = 1142
	o = h
	p = i
	q = aj
	r = aj
	s = aj
	t = aj
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aj
	goto b
bv:
	fM = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	J = fM
	goto bw
bx:
	fN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[260])))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ca == 0 {
		goto by
	}
	fP = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	W = fP
bz:
	cb = 1143
	if W != 0 {
		goto bA
	}
	aY = 0
	cj = cb
	ck = aY
	cl = aY
	cm = aY
bB:
	cn = 0
	k = cn
	l = E
	B = g
	n = cj
	o = h
	p = i
	q = ck
	r = cl
	s = cm
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = cn
	goto b
by:
	fQ = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	W = fQ
	goto bz
bC:
	fZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[261])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cp == 0 {
		goto bD
	}
	f1 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	X = f1
bE:
	if X != 0 {
		goto bF
	}
	aZ = 0
	k = R
	l = E
	B = g
	n = 1145
	o = h
	p = i
	q = aZ
	r = aZ
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aZ
	goto b
bA:
	fR = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[259])))
	fS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cd == 0 {
		goto bG
	}
	fT = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, W, cc)
	a = m.M
	O = fT
bH:
	if O != 0 {
		goto bI
	}
	aA = 0
	k = W
	l = E
	B = g
	n = cb
	o = h
	p = i
	q = aA
	r = aA
	s = aA
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aA
	goto b
bG:
	fU = m.Env.PyObject_GetAttr(m, W, cc)
	a = m.M
	O = fU
	goto bH
bI:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	fV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[262])))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if ch == 0 {
		goto bJ
	}
	fX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, b, cg)
	a = m.M
	R = fX
bK:
	if R != 0 {
		goto bC
	}
	ci = 0
	cj = 1144
	ck = ci
	cl = ci
	cm = O
	goto bB
bJ:
	fY = m.Env.PyObject_GetAttr(m, b, cg)
	a = m.M
	R = fY
	goto bK
bD:
	f2 = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	X = f2
	goto bE
bF:
	f3 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[263])))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cr == 0 {
		goto bL
	}
	f5 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, cq)
	a = m.M
	aa = f5
bM:
	if aa != 0 {
		goto bN
	}
	cs = 0
	k = R
	l = E
	B = g
	n = 1146
	o = h
	p = i
	q = cs
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = cs
	goto b
bL:
	f6 = m.Env.PyObject_GetAttr(m, b, cq)
	a = m.M
	aa = f6
	goto bM
bN:
	f7 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[264])))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cu == 0 {
		goto bO
	}
	f9 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, b, ct)
	a = m.M
	ae = f9
bP:
	if ae != 0 {
		goto bQ
	}
	k = R
	l = E
	B = g
	n = 1147
	o = h
	p = i
	q = aa
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = 0
	goto b
bO:
	ga = m.Env.PyObject_GetAttr(m, b, ct)
	a = m.M
	ae = ga
	goto bP
bQ:
	gb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gc = m.G32
	if gb == gc {
		goto bR
	}
	cz = c + 64 | 4
	ak = g
	af = 0
	cA = -2147483648
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	gd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[265])))
	if ag == 0 {
		goto aJ
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB + 1
bT:
	ah = m.Env.PyObject_Vectorcall(m, ak, cz, cA, ag)
	a = m.M
	if af == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	if ah != 0 {
		goto bU
	}
	H = 1133
	goto c
bR:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cv + 1
bV:
	cw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cw + 1
bW:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	cz = c + 64
	ak = a0
	af = a1
	cA = 1
	goto bS
bU:
	ge = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[246])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if db == 0 {
		goto bX
	}
	gg = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, b, da, ah)
	a = m.M
	dc = gg
bY:
	if 0 <= dc {
		goto bZ
	}
	aB = ah
	aC = 1133
	goto N
bX:
	gh = m.Env.PyObject_SetAttr(m, b, da, ah)
	a = m.M
	dc = gh
	goto bY
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	gi = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[247])))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dg == 0 {
		goto b0
	}
	gk = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, b, df, d)
	a = m.M
	dh = gk
b1:
	if 0 <= dh {
		goto K
	}
	H = 1149
	goto c
b0:
	gl = m.Env.PyObject_SetAttr(m, b, df, d)
	a = m.M
	dh = gl
	goto b1
aK:
	gq = m.Env.PyObject_GetAttr(m, b, di)
	a = m.M
	a2 = gq
	goto aL
}
func Fn4146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, fb, b, d, aV, fc, fd, aW, bN, fe, ff, fg, fh, bO, aX, fi int32
	var bP, fj, fk, o, bQ, fl, fm, bR, bS, bT, aY, bU, aj, fn, bV, fo int32
	var aZ, ak, al, am, bW, an, ao, ap, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, a0, a1, a2, c, X, a3, a4, a5, aq, k, x, s, l, Y, fp int32
	var fq, b6, fr, a6, b7, a7, b8, b9, a8, a9, ba, ar, ca, as, cb, cc int32
	var cd, ce, fs, bb, ft, Z, cf, cg, fu, fv, fw, ch, fx, fy, fz, ci int32
	var bc, y, fA, cj, bd, fB, ck, fC, fD, D, z, fE, fF, P, aa, cl int32
	var cm, be, bf, cn, co, at, u, au, E, cp, fG, F, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, bg, fH, G, cA, cB, H, fI, cC, cD, fJ int32
	var fK, cE, A, fL, cF, cG, I, cH, cI, cJ, av, fM, J, cK, fN, Q int32
	var ab, cL, cM, bh, bi, cN, cO, aw, B, K, ax, cP, ac, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, fO, bj, L, fP, cZ, bk, c0, bl, c1, fQ int32
	var ay, az, aA, c2, bm, c3, fR, v, fS, fT, R, S, c4, c5, bn, bo int32
	var c6, c7, C, aB, N, aC, c8, e, c9, da, db, dc, dd, fU, bp, fV int32
	var fW, fX, fY, fZ, f0, de, df, f1, dg, dh, di, dj, f2, f3, f4, f5 int32
	var dk, f6, f7, aD, f8, f9, ga, gb, gc, gd, ge, n, gf, gg, gh, gi int32
	var gj, gk, gl, bq, gm, gn, gp, gq, gr, dl, br, dm, gs, gt, gu, f int32
	var gv, dn, gw, gx, gy, gz, gA, gB, gC, gD, do, bs, dp, gE, dq, dr int32
	var gF, ds, dt, ad, du, dv, gG, dw, gH, dx, dy, T, gI, gJ, aE, dz int32
	var dA, dB, j, bt, dC, dD, bu, dE, dF, aF, dG, dH, aG, dI, dJ, aH int32
	var dK, dL, aI, dM, dN, dO, gK, gL, gM, U, gN, dP, gO, gP, gQ, dQ int32
	var gR, gS, gT, gU, p, dR, dS, dT, dU, gV, gW, gX, gY, gZ, bv, dV int32
	var dW, g0, g1, g2, g3, bw, dX, aJ, dY, dZ, d0, d1, ae, aK, d2, d3 int32
	var aL, d4, d5, d6, aM, d7, d8, d9, aN, ea, eb, ec, aO, ed, ee, ef int32
	var eg, eh, ei, ej, g4, ek, g5, el, g6, g7, g8, em, g9, ha, hb, hc int32
	var w, en, eo, ep, eq, bx, hd, he, by, er, es, et, eu, ev, ew, hf int32
	var O, ex, bz, bA, g, h, i, aP, ey, ez, eA, eB, eC, eD, af, aQ int32
	var eE, eF, aR, eG, eH, hg, eI, eJ, hh, q, hi, r, hj, hk, hl, hm int32
	var eK, hn, eL, bB, eM, bC, bD, eN, eO, bE, eP, ho, ag, eQ, bF, bG int32
	var eR, hp, eS, bH, V, hq, hr, hs, aS, bI, eT, bJ, eU, ht, eV, bK int32
	var eW, hu, eX, ah, bL, hv, bM, aT, eY, eZ, aU, e0, e1, e2, hw, hx int32
	var W, ai, e3, e4, hy, hz, e5, e6, e7, e8, hA, e9 int32
	var fa int64
	_, _ = gk, gr
	t = 0
	fb = m.G0
	b = fb - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aV = b + 48
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fc {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		e9 = t
	}
aD:
	m.G0 = b + 80
	return e9
V:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e9 = hA
	goto aD
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4062(m, l0)
	a = m.M
	goto V
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hg == 0 {
		goto k
	}
	eI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	if eJ != 0 {
		goto aE
	}
	q = 0
aF:
	hi = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(hi)))
	if q == r {
		goto aG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if -1 < hk {
		goto o
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if hl&64 == 0 {
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < eK {
		goto W
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if hn&64 == 0 {
		goto W
	}
	eL = 1
	if q == r {
		ag = eL
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bB == 0 {
		goto aH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 1 <= eM {
		goto aI
	}
	eQ = 0
aJ:
	bM = eQ
X:
	if bM == 0 {
		goto c
	}
aG:
	Fn4148(m, eI, b+44, b+76, b+72)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 49557
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	W = m.Env.PyObject_CallFunction(m, hx, e2+29282, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		goto aK
	}
	if ai == 0 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e3 {
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e4
	if e4 == 0 {
		e7 = ai
		goto Y
	}
c:
	e8 = m.G1
	Fn4052(m, e8+95387, af, e8+2928)
	a = m.M
	goto k
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto s
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if g == 0 {
		af = h
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eC {
		af = h
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	if eD != 0 {
		af = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = h
	goto f
t:
	g = bz
	h = bA
	i = 0
	goto a
u:
	aq = a0
	k = a1
	x = a2
	s = a3
	l = a4
	Y = a5
v:
	switch aq {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	Fn4034(m, s)
	a = m.M
	Fn4034(m, Y)
	a = m.M
	Fn4034(m, k)
	a = m.M
	if l == 0 {
		O = k
		goto d
	}
	g4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[266])))
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = *(*int32)(unsafe.Add(a, uint32(g5)+64))
	if el != 0 {
		goto aN
	}
	g6 = m.Env.PyObject_Call(m, l, ek, int32(0))
	a = m.M
	w = g6
w:
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if w == 0 {
		goto aa
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		O = w
		goto d
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		O = w
		goto d
	}
	bx = w
aO:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	O = bx
d:
	aq = 0
	k = O
	goto v
aC:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = fa
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = fa
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l2 == bZ {
		goto aP
	}
	a0 = 2
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
aB:
	fd = m.G5
	if l2 == fd {
		goto aQ
	}
	aW = 0
	bN = 64
	if l2 == aW {
		bz = aW
		bA = bN
		goto t
	}
	fe = m.G1
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+68829)
	a = m.M
	bz = aW
	bA = bN
	goto t
aQ:
	fh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[267])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bP == 0 {
		goto aR
	}
	fj = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aX, bO)
	a = m.M
	o = fj
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aT
	}
	af = 65
	goto f
aR:
	fk = m.Env.PyObject_GetAttr(m, aX, bO)
	a = m.M
	o = fk
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G11
	if bQ == fl {
		goto aU
	}
	fm = m.G13
	if bQ != fm {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR <= 1073741823 {
		goto aW
	}
	an = 0
	ao = o
	ap = 0
x:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	a0 = bX
	a1 = t
	a2 = an
	c = ao
	X = ap
	a3 = t
	a4 = t
	a5 = t
	goto u
ab:
	if 1073741823 < aZ {
		an = ak
		ao = al
		ap = am
		goto x
	}
	bW = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		an = ak
		ao = al
		ap = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = ak
	ao = al
	ap = am
	goto x
aV:
	aY = 0
	bU = 65
	aj = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aj == aY {
		bz = aY
		bA = bU
		goto t
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fn)+112))
	if bV == 0 {
		g = aY
		h = bU
		i = aj
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = fo
	ak = -1
	al = aj
	am = bV
	goto ab
aW:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	bT = 0
	aZ = bS
	ak = bT
	al = o
	am = bT
	goto ab
aP:
	a0 = 1
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
ac:
	g = ex
	h = 66
	i = c
	goto a
aa:
	ex = 0
	goto ac
aX:
	aq = 2
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
l:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		goto k
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = ew + 1
	goto k
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
y:
	by = 0
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		g = by
		h = z
		i = c
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		g = by
		h = z
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = by
	h = z
	i = c
	goto a
aZ:
	hd = m.G4
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetObject(m, he, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto y
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	dO = m.G1
	Fn4052(m, dO+94630, 67, dO+2928)
	a = m.M
	Fn4148(m, l1, b+64, b+56, b+60)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gM
	U = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	if U == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	if dP != 0 {
		goto a0
	}
	gO = m.Env.PyObject_Call(m, l, U, int32(0))
	a = m.M
	p = gO
C:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if p == 0 {
		goto B
	}
	gV = m.G26
	if p == gV {
		goto ag
	}
	gW = m.G14
	if p == gW {
		goto ag
	}
	gX = m.G5
	if p != gX {
		goto a1
	}
ag:
	gY = m.G26
	bv = base.B2i32(p == gY)
a2:
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if bv < 0 {
		goto B
	}
	if bv != 0 {
		goto a3
	}
	g0 = m.Env.PyThreadState_Get(m)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4078(m, g0, g1, g2, g3)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
B:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = Y
	if aJ == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	ae = 0
	aK = 66
	if k == ae {
		g = ae
		h = aK
		i = c
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		g = ae
		h = aK
		i = c
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		g = ae
		h = aK
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = ae
	h = aK
	i = c
	goto a
aL:
	if X != 0 {
		goto a4
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fp != fq {
		goto a5
	}
	if b6 <= x {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fr+x<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b7 < 1073741824 {
		b9 = b7
		a8 = a6
		goto ai
	}
	a9 = a6
aj:
	ar = x + 1
	ca = a9
a6:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	if as == 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cb {
		goto F
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cc
	if cc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[268])))
	bb = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[269])))
	ft = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bb, ft)
	a = m.M
	if Z == cd {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	y = Z
a9:
	fA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[270])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ck == 0 {
		goto ba
	}
	fC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, bd, cj)
	a = m.M
	D = fC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	z = 66
	if D != 0 {
		goto bc
	}
	g = 0
	h = z
	i = c
	goto a
a7:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ak
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, ch, fy)
	a = m.M
	if fz != 0 {
		goto bd
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	ex = ci
	goto ac
be:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto l
	}
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn4083(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto aY
	}
	g = 0
	h = 65
	i = c
	goto a
a4:
	ba = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	if ba == 0 {
		goto be
	}
	ar = x
	ca = ba
	goto a6
ai:
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
	a9 = a8
	goto aj
a5:
	if b6 <= x {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+x<<2+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b8 {
		a9 = a7
		goto aj
	}
	b9 = b8
	a8 = a7
	goto ai
ak:
	bc = Fn4054(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	if bc == 0 {
		goto aa
	}
	y = bc
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ba:
	fD = m.Env.PyObject_GetAttr(m, bd, cj)
	a = m.M
	D = fD
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fF = m.G32
	if fE == fF {
		goto bf
	}
	at = aV
	u = 0
	au = -2147483648
	E = y
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	cp = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[272])))
	if F == 0 {
		g = u
		h = z
		i = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cq + 1
bg:
	cr = m.Env.PyObject_Vectorcall(m, E, at, au, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if u == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto am
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	if cr == bg {
		g = bg
		h = z
		i = c
		goto a
	}
	fH = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[273])))
	H = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if H == 0 {
		goto bh
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fI)+136))
	if cC != 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		A = H
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
	A = H
ao:
	fL = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[274])))
	I = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if I == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = I
	cK = cH
bl:
	fN = m.G32
	if cK == fN {
		goto bm
	}
	aw = -2147483648
	B = 0
	K = J
	ax = aV
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	ac = Fn4045(m, K, ax, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if B == cP {
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto ap
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if ac == cU {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto aq
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fO
bn:
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	if L == 0 {
		goto bo
	}
	fP = m.G5
	if L != fP {
		goto bp
	}
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cZ != 0 {
		bj = cZ
		goto bn
	}
	bk = 0
	ay = bk
	az = bk
	aA = bk
bq:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		v = bm
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = fR
br:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G32
	if fS == fT {
		goto bs
	}
	C = c2
	aB = aV
	N = v
	aC = -2147483648
K:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	e = Fn4045(m, N, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if C == c8 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if e == dd {
		goto bt
	}
	fU = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[275])))
	if bp != fV {
		goto bu
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fW == 0 {
		goto bv
	}
	fX = m.G1
	fY = m.G6
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetString(m, fZ, fX+4460)
	a = m.M
	j = -1
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if j == 1 {
		goto bw
	}
	if j != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto aX
bf:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	be = 1
	bf = b + 44
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	at = bf
	u = aa
	au = be
	E = P
	goto G
bj:
	av = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, I, G, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	if av == 0 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	J = av
	cK = fM
	goto bl
bz:
	g = 0
	h = z
	i = c
	goto a
bi:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, H, G, cA)
	a = m.M
	if cE == 0 {
		goto bz
	}
	A = cE
	goto ao
bh:
	fJ = m.G4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetObject(m, fK, cB)
	a = m.M
	g = 0
	h = z
	i = c
	goto a
bm:
	Q = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL + 1
bA:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bh = 1
	bi = b + 44
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aw = bh
	B = ab
	K = Q
	ax = bi
	goto I
bp:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c0 + 1
bC:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bD:
	fQ = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	ay = fQ
	az = bl
	aA = L
	goto bq
bs:
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c4 + 1
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c5 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bn = 1
	bo = b + 44
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = R
	aB = bo
	N = S
	aC = bn
	goto K
h:
	aq = 1
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
bt:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto h
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto h
av:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = dB
	goto b
bG:
	gI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gJ = Fn4082(m, gI, b+68)
	a = m.M
	if gJ != 0 {
		goto bH
	}
	aE = 0
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = aE
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = aE
		goto b
	}
	dB = aE
	goto av
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	j = 1
	goto b
bu:
	di = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	if di == 0 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto aw
	}
	f2 = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	n = f2
M:
	if n != 0 {
		goto bJ
	}
	Fn4147(m, e)
	a = m.M
	j = -1
	goto b
bv:
	f0 = m.G5
	de = Fn4067(m, e, f0, b+68)
	a = m.M
	if de != 1 {
		j = de
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+40))
	if dg == 0 {
		T = e
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	if dh == 0 {
		T = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dh
	T = e
	goto e
bL:
	gG = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	dw = m.T0[gG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	if dw == 0 {
		goto bG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gH)+40))
	if dx == 0 {
		T = f
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if dy == 0 {
		T = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dy
	T = f
	goto e
N:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		j = ad
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv == 0 {
		dB = ad
		goto av
	}
	j = ad
	goto b
bM:
	gE = m.G5
	dq = Fn4067(m, f, gE, b+68)
	a = m.M
	if dq != 1 {
		ad = dq
		goto N
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dr + 1
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gF)+40))
	if ds == 0 {
		goto ax
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if dt == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dt
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	ad = 1
	goto N
ay:
	gB = m.G1
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+68956)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		j = -1
		goto b
	}
	bs = -1
	dp = do + bs
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		j = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = bs
	goto b
O:
	gv = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[275])))
	if dn != gw {
		goto bL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if gx == 0 {
		goto bM
	}
	gy = m.G1
	gz = m.G6
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.Env.PyErr_SetString(m, gA, gy+4460)
	a = m.M
	ad = -1
	goto N
bJ:
	gl = m.Env.PyIter_Check(m, n)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gl != 0 {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gm
	gn = m.G1
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+107628, b+16)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		j = -1
		goto b
	}
	br = -1
	dm = dl + br
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		j = br
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = br
	goto b
bP:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gg
	gh = m.G1
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+49952, b+32)
	a = m.M
	j = -1
	goto b
aw:
	f3 = m.G59
	if bp != f3 {
		goto az
	}
	f4 = m.Env.PyGen_GetCode(m, e)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+25)))
	if f5&1 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= dk {
		f = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dk + 1
	f = e
	goto O
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[276])))
	aD = m.Env.PyObject_VectorcallMethod(m, f7, b+44, int32(-2147483647), int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto M
	}
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_ExceptionMatches(m, f9)
	a = m.M
	if ga == 0 {
		n = aD
		goto M
	}
	gb = m.G1
	gc = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[276])))
	ge = m.Env.PyObject_HasAttr(m, e, gd)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, gc)
	a = m.M
	if ge == 0 {
		goto bP
	}
	n = aD
	goto M
bO:
	gs = m.G60
	gt = m.G1
	if bq == gs {
		goto ay
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[275])))
	if bq == gu {
		goto ay
	}
	f = n
	goto O
bH:
	aE = -1
	goto bI
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto V
a3:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == d6 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == d9 {
		goto S
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = Y
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if aO == ed {
		goto T
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	if s == 0 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if k == 0 {
		O = k
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		O = k
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		O = k
		goto d
	}
	bx = k
	goto aO
a0:
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+14230)
	a = m.M
	if gQ != 0 {
		p = 0
		goto C
	}
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, l, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto C
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto bQ
	}
	gS = m.G1
	gT = m.G24
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+53532)
	a = m.M
bQ:
	p = 0
	goto C
a1:
	gZ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = gZ
	goto a2
aN:
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+14230)
	a = m.M
	if g8 != 0 {
		w = 0
		goto w
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, l, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		w = em
		goto w
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto bR
	}
	ha = m.G1
	hb = m.G24
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+53532)
	a = m.M
bR:
	w = 0
	goto w
aE:
	hh = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	q = hh
	goto aF
o:
	hv = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	bM = hv
	goto X
W:
	if eK&67108864 == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= bF {
		goto bS
	}
	bL = 0
aA:
	bM = bL
	goto X
g:
	eQ = ag
	goto aJ
aH:
	bE = q
bT:
	if bE == 0 {
		goto bU
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if eP != r {
		bE = eP
		goto bT
	}
	ag = eL
	goto g
aI:
	bC = bB + 16
	bD = eM + -1
bV:
	eN = *(*int32)(unsafe.Add(a, uint32(bC)))
	eO = base.B2i32(eN == r)
	if eN == r {
		ag = eO
		goto g
	}
	if bD != 0 {
		bC = bC + 4
		bD = bD + -1
		goto bV
	}
	ag = eO
	goto g
bU:
	ho = m.G23
	ag = base.B2i32(r == ho)
	goto g
bS:
	bG = r + 16
	eR = bF
bW:
	hp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if q == hp {
		goto bX
	}
	eS = eR + -1
	if eS != 0 {
		bG = bG + 4
		eR = eS
		goto bW
	}
	bH = 0
bY:
	V = *(*int32)(unsafe.Add(a, uint32(r+16+bH<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if -1 < hr {
		goto i
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hs&64 == 0 {
		goto i
	}
	aS = 1
	if q == V {
		ah = aS
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bI == 0 {
		goto bZ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eT < 1 {
		goto i
	}
	bJ = bI + 16
	eU = eT
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ht == V {
		ah = aS
		goto j
	}
	eV = eU + -1
	if eV == 0 {
		goto i
	}
	bJ = bJ + 4
	eU = eV
	goto b0
bX:
	bL = 1
	goto aA
j:
	bL = ah
	goto aA
b1:
	ah = 0
	goto j
i:
	eX = bH + 1
	if eX != bF {
		bH = eX
		goto bY
	}
	goto b1
bZ:
	bK = q
b2:
	if bK == 0 {
		goto b3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if eW != V {
		bK = eW
		goto b2
	}
	ah = aS
	goto j
b3:
	hu = m.G23
	if V == hu {
		ah = aS
		goto j
	}
	goto i
Y:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	goto c
aK:
	m.Env.PyException_SetCause(m, W, ai)
	a = m.M
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetObject(m, hz, W)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto c
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto c
	}
	e7 = W
	goto Y
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, eH, b, c, eI, eJ, bk, eK, eL, eM, eN, bl, aN, eO, bm, eP int32
	var eQ, aO, bn, eR, bo, bp, bq, C, eS, br, bs, aP, bt, bu, eT, bv int32
	var bw, bx, D, by, bz, bA, ah, eU, bB, E, eV, ai, aj, bC, bD, bE int32
	var bF, I, Z, bG, bH, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, eW int32
	var ak, bR, bS, eX, bT, bU, K, eY, aQ, t, eZ, bV, al, bW, aR, bX int32
	var e0, bY, aS, bZ, b0, e1, L, e2, am, b1, b2, e3, b3, b4, b5, b6 int32
	var e4, e5, b7, aT, b8, b9, l, u, i, j, aa, v, e6, ca, aU, e7 int32
	var cb, e8, e9, fa, fb, cc, fc, fd, fe, cd, ce, ff, fg, fh, cf, aV int32
	var fi, cg, fj, fk, fl, fm, ch, ci, cj, ck, cl, cm, cn, co, fn, fo int32
	var cp, cq, an, N, cr, cs, aW, aX, aY, O, fp, ct, fq, fr, fs, cu int32
	var ft, fu, fv, fw, w, cv, cw, cx, cy, cz, cA, cB, fx, cC, cD, aZ int32
	var a0, a1, a2, a3, a4, ao, ap, fy, cE, n, k, P, x, ab, y, F int32
	var G, H, fz, fA, fB, fC, fD, a5, cF, cG, cH, fE, a6, Q, o, R int32
	var p, cI, aq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ar, cY, cZ, c0, c1, c2, c3, c4, S, h, fF, c5, fG, c6 int32
	var fH, fI, fJ, c7, fK, fL, fM, fN, z, c8, c9, da, db, dc, dd, de int32
	var fO, as, df, dg, fP, fQ, dh, di, at, a7, a8, dj, au, T, fR, dk int32
	var dl, a9, fS, dm, fT, fU, fV, ba, dn, do, fW, dp, fX, fY, g, U int32
	var av, dq, dr, ds, aw, dt, du, dv, ax, dw, dx, dy, q, bb, fZ, dz int32
	var dA, dB, bc, dC, ac, dD, bd, dE, dF, f0, be, f1, ad, dG, dH, f2 int32
	var f3, f4, bf, bg, A, f5, f6, ay, az, dI, dJ, dK, dL, dM, ae, V int32
	var dN, dO, W, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bh, dY, dZ, d0 int32
	var d1, f7, aA, d2, d3, d4, r, s, d5, f8, d6, d7, bi, f9, d8, ga int32
	var gb, d9, ea, B, eb, ec, ed, ee, ef, eg, aB, eh, ei, aC, ej, ek int32
	var aD, aE, el, em, en, eo, ep, eq, er, es, X, aF, aG, gc, gd, aH int32
	var et, eu, ev, ew, aI, ex, ey, d, e, aJ, ez, eA, af, ag, aK, eB int32
	var eC, aL, eD, eE, ge, eF, gf, aM, Y int32
	var eG, bj int64
	_ = gd
	f = 0
	eH = m.G0
	b = eH - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eI {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	default:
		Y = f
	}
d:
	m.G0 = b + 64
	return Y
U:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = L
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	Y = aM
	goto d
e:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = gf
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4178(m, l0)
	a = m.M
	goto e
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto m
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	ge = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if ge == 0 {
		goto i
	}
	eF = m.G1
	Fn4311(m)
	a = m.M
	Fn4167(m, eF+11540, ag, eF+843)
	a = m.M
	goto i
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		af = d
		ag = e
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		af = d
		ag = e
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		af = d
		ag = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	af = d
	ag = e
	goto f
V:
	Fn4304(m, g, b+52, b+36, b+40)
	a = m.M
	f8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[277])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if d8 == 0 {
		goto aA
	}
	ga = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, bi, d6, d7)
	a = m.M
	d9 = ga
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = d5
	if -1 < d9 {
		goto aC
	}
	if B == 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto o
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = 78
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		d = g
		e = aD
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		d = g
		e = aD
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		d = g
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = g
	e = aD
	goto a
j:
	d4 = 0
	r = d4
	s = d4
	d5 = dz
	goto V
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
k:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		goto i
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = d1 + 1
	goto i
W:
	f5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aE
	}
	dM = b + 4
	ae = A
	V = 0
	dN = -2147483648
aF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = Fn4163(m, ae, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if V == dO {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = 80
	if W == dT {
		d = T
		e = dU
		goto a
	}
	dV = Fn4308(m, l0, W, b+60)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if dV == 1 {
		goto aD
	}
	if dV != 0 {
		d = T
		e = dU
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
v:
	d = bg
	e = 80
	goto a
az:
	if l2 != 0 {
		goto k
	}
	bg = l1
	goto v
aG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[278])))
	be = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[279])))
	f1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f0, be, f1)
	a = m.M
	if ad == dE {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	A = ad
	goto W
b:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == U {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == ds {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if q == bb {
		goto aJ
	}
	fZ = m.G5
	if q != fZ {
		goto aK
	}
aJ:
	dz = 0
	if q == dz {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto j
aL:
	fX = m.G4
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetObject(m, fY, bq)
	a = m.M
	goto b
Z:
	if 0 <= dp {
		goto aG
	}
	d = T
	e = 78
	goto a
aM:
	fW = m.Env.PyObject_SetAttr(m, a9, dk, dl)
	a = m.M
	dp = fW
	goto Z
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dn {
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = do
	if do != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto b
aN:
	fU = m.G4
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetObject(m, fV, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto g
aa:
	fR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[277])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dm == 0 {
		goto aM
	}
	fT = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, a9, dk, dl)
	a = m.M
	dp = fT
	goto Z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	T = au
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < a8 {
		au = at
		goto l
	}
	dj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj
	if dj != 0 {
		au = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	au = at
	goto l
ay:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fP
	if l2 == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dh < 1073741824 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	au = l1
	goto l
h:
	if h == 0 {
		T = S
		goto aa
	}
	fF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[280])))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fG)+64))
	if c6 != 0 {
		goto aP
	}
	fH = m.Env.PyObject_Call(m, h, c5, int32(0))
	a = m.M
	z = fH
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if z == da {
		goto b
	}
	db = Fn4308(m, l0, z, b+60)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	if db == 1 {
		goto aQ
	}
	if db != 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(de)))
	at = S
	a7 = de
	a8 = fO
	goto ab
aR:
	if F == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	if G == cR {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if H == cU {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ab
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	if ar == cY {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if x == 0 {
		S = n
		h = P
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		S = n
		h = P
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		S = n
		h = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	S = n
	h = P
	goto h
c:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = R
	if aq == 0 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if p == 0 {
		goto F
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if o == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
G:
	fz = m.G26
	if k == fz {
		goto af
	}
	fA = m.G14
	if k == fA {
		goto af
	}
	fB = m.G5
	if k != fB {
		goto aS
	}
af:
	fC = m.G26
	a5 = base.B2i32(k == fC)
aT:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	if a5 < cH {
		Q = n
		o = x
		R = ab
		p = y
		goto c
	}
	if a5 != 0 {
		goto aR
	}
	fE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, fE, F, G, H)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	Q = n
	o = x
	R = ab
	p = y
	goto c
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bj
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bj
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	fy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fy
	if l2 == a0 {
		Q = l1
		o = ao
		R = ap
		p = a3
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		n = l1
		k = l2
		P = a2
		x = ao
		ab = ap
		y = a3
		F = a4
		G = aZ
		H = a1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE + 1
	n = l1
	k = l2
	P = a2
	x = ao
	ab = ap
	y = a3
	F = a4
	G = aZ
	H = a1
	goto G
aw:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eG
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if l2 != 0 {
		goto aU
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn4310(m, aa, b+20, b+16, b+12)
	a = m.M
	Fn4304(m, aa, b+32, b+28, b+24)
	a = m.M
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[277])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cb == v {
		goto aV
	}
	e8 = m.G26
	e9 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, aU, ca, e8)
	a = m.M
	cc = e9
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4309(m, aa, fc, fd, fe)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 <= cc {
		goto aX
	}
	Fn4151(m, cd)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	ff = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4151(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4151(m, fg)
	a = m.M
	cq = 76
aY:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	N = aa
	cr = cq
aZ:
	cs = m.G1
	Fn4167(m, cs+11520, cr, cs+843)
	a = m.M
	Fn4304(m, N, b+44, b+56, b+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if O == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fp)+64))
	if ct != 0 {
		goto a0
	}
	fq = m.Env.PyObject_Call(m, u, O, int32(0))
	a = m.M
	w = fq
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	if w == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	cz = Fn4308(m, l0, w, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if cz == 1 {
		goto a1
	}
	if cz != 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	n = N
	k = fx
	P = cC
	x = i
	ab = j
	y = l
	F = aW
	G = aX
	H = aY
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = eY
a2:
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if t == 0 {
		goto a3
	}
	eZ = m.G5
	if t != eZ {
		goto a4
	}
a3:
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bV != 0 {
		aQ = bV
		goto a2
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	bY = al
	aS = al
	bZ = al
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		L = K
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = e1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	e3 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[281])))
	if b3 == 0 {
		goto a7
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[281]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+947124+b5<<2+712)))
	m.Env.X_Py_NewReference(m, b6)
	a = m.M
	aM = b6
	goto U
av:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if l2 == bT {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bU {
		K = l2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU + 1
	K = l2
	goto H
au:
	eJ = m.G5
	if l2 == eJ {
		goto a8
	}
	bk = 64
	if l2 == 0 {
		d = l1
		e = bk
		goto a
	}
	eK = m.G1
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+39036)
	a = m.M
	d = l1
	e = bk
	goto a
a8:
	eN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[277])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bm == 0 {
		goto a9
	}
	eP = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aN, bl)
	a = m.M
	aO = eP
ba:
	if aO != 0 {
		goto bb
	}
	af = l1
	ag = 70
	goto f
a9:
	eQ = m.Env.PyObject_GetAttr(m, aN, bl)
	a = m.M
	aO = eQ
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	eR = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[282])))
	C = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if C == bn {
		goto aL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eS)+136))
	if br != 0 {
		goto bc
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	bt = C
be:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	eT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[283])))
	D = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if D == bu {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+136))
	if bz != 0 {
		goto bf
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bA + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	bB = by
	E = D
bh:
	eV = m.G32
	if bB == eV {
		goto bi
	}
	I = 0
	Z = E
	bG = b + 4
	bH = -2147483648
bj:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = Fn4163(m, Z, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I == bI {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if J == bN {
		goto g
	}
	bO = Fn4308(m, l0, J, b+60)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto am
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if bO == 1 {
		goto bk
	}
	if bO != 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = eW
	goto H
bc:
	aP = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, C, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto b
	}
	bt = aP
	goto be
bf:
	ah = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, D, bv, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	if ah == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bB = eU
	E = ah
	goto bh
bi:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
bl:
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto an
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	I = ai
	Z = aj
	bG = b
	bH = 1
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bW + 1
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
bo:
	e0 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	bY = t
	aS = e0
	bZ = aR
	goto a5
a7:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[284])))
	b7 = m.Env.X_PyObject_GC_New(m, e5)
	a = m.M
	if b7 != 0 {
		aM = b7
		goto U
	}
	aT = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		Y = aT
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		Y = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	Y = aT
	goto d
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4196(m, aa, cd, fn, fo)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = 74
	goto aY
aU:
	fh = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[277])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cg == 0 {
		goto bp
	}
	fj = m.G26
	fk = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, aV, cf, fj)
	a = m.M
	ch = fk
bq:
	if 0 <= ch {
		goto br
	}
	N = l1
	cr = 76
	goto aZ
aV:
	fa = m.G26
	fb = m.Env.PyObject_SetAttr(m, aU, ca, fa)
	a = m.M
	cc = fb
	goto aW
bp:
	fl = m.G26
	fm = m.Env.PyObject_SetAttr(m, aV, cf, fl)
	a = m.M
	ch = fm
	goto bq
br:
	if l == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	if i == cm {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = l1
	h = u
	goto h
a0:
	fr = m.G1
	fs = m.Env.Py_EnterRecursiveCall(m, fr+14230)
	a = m.M
	if fs != 0 {
		goto ao
	}
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, u, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cu != 0 {
		w = cu
		goto ah
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft != 0 {
		goto ao
	}
	fu = m.G1
	fv = m.G24
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m.Env.PyErr_SetString(m, fw, fu+53532)
	a = m.M
ao:
	w = 0
	goto ah
a1:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
aS:
	fD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a5 = fD
	goto aT
aP:
	fI = m.G1
	fJ = m.Env.Py_EnterRecursiveCall(m, fI+14230)
	a = m.M
	if fJ != 0 {
		goto ap
	}
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, h, c5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c7 != 0 {
		z = c7
		goto ac
	}
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		goto ap
	}
	fL = m.G1
	fM = m.G24
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+53532)
	a = m.M
ap:
	z = 0
	goto ac
aQ:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
aO:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = di
	at = l1
	a7 = l2
	a8 = di
	goto ab
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dC + 1
bs:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ac != 0 {
		goto bt
	}
	bd = 0
aq:
	r = bd
	s = bc
	d5 = q
	goto V
bt:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		bd = ac
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD + 1
	bd = ac
	goto aq
aH:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ar
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dH, f3)
	a = m.M
	if f4 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bg = T
	goto v
ar:
	bf = Fn4170(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	if bf != 0 {
		A = bf
		goto W
	}
	bg = T
	goto v
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI + 1
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dJ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dM = b
	ae = az
	V = ay
	dN = 1
	goto aF
aA:
	gb = m.Env.PyObject_SetAttr(m, bi, d6, d7)
	a = m.M
	d9 = gb
	goto aB
aC:
	if B == 0 {
		goto P
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto P
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 0 {
		goto at
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if gc == X {
		goto at
	}
	gd = m.Env.PyException_SetTraceback(m, aG, X)
	a = m.M
at:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aG
	if aH == 0 {
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	if aF == 0 {
		goto T
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		goto T
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew
	if ew != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
T:
	aI = 72
	if X == 0 {
		d = g
		e = aI
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		d = g
		e = aI
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		d = g
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = g
	e = aI
	goto a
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
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	b9 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[286])))
	A = Fn4651(m, fI, b, 1)
	a = m.M
	if A == b9 {
		goto g
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[285])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[287])))
	if fM == cc {
		goto ah
	}
	cd = 133
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[288])))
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
	Fn4659(m, fs+78305, aG, fs+1823)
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
	Fn4659(m, cA+78305, aI, cA+1823)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[289])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[285])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[291])))
	B = Fn4651(m, gd, b, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[290])))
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
	Fn4659(m, aR+78305, 143, aR+1823)
	a = m.M
	Fn4920(m, aL, b+16, b+12, b+8)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[292])))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[293])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[294])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[292])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[295])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[292])))
	bM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[295])))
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
	Fn4659(m, a4+78305, F, a4+1823)
	a = m.M
	Fn4920(m, aK, b+8, b+12, b+16)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[292])))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[293])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[294])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[292])))
	bY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[296])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[292])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[296])))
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
func Fn6164(m *base.Module) int32 {
	a := m.M
	var b1, b, J, b2, ag, K, b3, b4, ah, ai, b5, aj, ak, b6, al, w int32
	var b7, b8, b9, am, o, ca, cb, cc, cd, an, L, ce, cf, ao, N, cg int32
	var ch, ap, p, ci, cj, ck, cl, cm, aq, ar, cn, as, at, co, au, O int32
	var cp, cq, av, P, cr, cs, aw, Q, ct, cu, ax, l, cv, cw, cx, cy int32
	var cz, cA, ay, R, cB, cC, az, x, cD, cE, cF, aA, k, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, aB, q, cP, cQ, cR, cS, cT, aC, aD, cU int32
	var aE, y, cV, cW, cX, aF, z, cY, cZ, c0, aG, A, c1, c2, c3, aH int32
	var aI, c4, aJ, aK, S, c5, c6, aL, B, c7, c8, c9, aM, C, da, db int32
	var dc, aN, d, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aO, g, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aP, T, dQ, dR int32
	var aQ, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var aR, i, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var aS, aT, ek, aU, c, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aV int32
	var s, eL, eM, eN, eO, aW, U, eP, eQ, aX, V, eR, eS, aY, D, eT int32
	var eU, eV, aZ, W, eW, eX, a0, t, eY, eZ, e0, e1, a1, X, e2, e3 int32
	var a2, u, e4, e5, e6, e7, a3, a4, e8, a5, a6, e9, a7, a8, fa, a9 int32
	var Y, fb, fc, ba, E, fd, fe, ff, bb, bc, fg, bd, be, fh, bf, bg int32
	var fi, bh, v, fj, fk, fl, fm, bi, bj, fn, bk, bl, fo, bm, bn, fp int32
	var bo, bp, fq, bq, Z, fr, fs, br, F, ft, fu, fv, bs, bt, fw, bu int32
	var aa, fx, fy, bv, fz, bw, fA, bx, fB, by, fC, bz, bA, fD, bB, r int32
	var fE, fF, fG, fH, fI, bC, bD, fJ, bE, n, fK, fL, fM, fN, fO, fP int32
	var bF, G, fQ, fR, fS, bG, ab, fT, fU, bH, ac, fV, fW, bI, f, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, bJ, ad, gk, gl, bK, j, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, bL, e, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, bM, bN, bO, bP, gY, bQ, H, gZ, g0, g1, bR, ae, g2 int32
	var g3, bS, bT, g4, bU, bV, g5, bW, I, g6, g7, g8, bX, g9, ha, bY int32
	var af, hb, bZ, b0 int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	b1 = m.G0
	b = b1 - 112
	m.G0 = b
	J = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	hc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hc
	ag = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[302]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[304]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[306]))) = al
	if al == 0 {
		goto a
	}
	w = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[310]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	hd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	an = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316]))) = an
	if an == 0 {
		goto a
	}
	L = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[319]))) = ao
	if ao == 0 {
		goto a
	}
	N = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[321]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	aq = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	as = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[328]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[330]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[333]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[334]))) = aw
	if aw == 0 {
		goto a
	}
	Q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[337]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	ay = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[343]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[345]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348]))) = aA
	if aA == 0 {
		goto a
	}
	k = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	he = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = he
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aB = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	aC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[353]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[354]))) = aE
	if aE == 0 {
		goto a
	}
	y = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[358]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	aG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[359]))) = aG
	if aG == 0 {
		goto a
	}
	A = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	aH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[361]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[362])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, aJ, aJ, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[363]))) = aK
	if aK == 0 {
		goto a
	}
	S = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[365]))) = aL
	if aL == 0 {
		goto a
	}
	B = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[368]))) = aM
	if aM == 0 {
		goto a
	}
	C = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	aN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[370]))) = aN
	if aN == 0 {
		goto a
	}
	d = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	hf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	aO = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[392]))) = aO
	if aO == 0 {
		goto a
	}
	g = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	hg = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hg
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	aP = m.Env.PyTuple_FromArray(m, b, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[400]))) = aQ
	if aQ == 0 {
		goto a
	}
	h = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	aR = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[404]))) = aR
	if aR == 0 {
		goto a
	}
	i = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	aS = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[405]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	aU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[407]))) = aU
	if aU == 0 {
		goto a
	}
	c = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	hh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	aV = m.Env.PyTuple_FromArray(m, b, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[410]))) = aV
	if aV == 0 {
		goto a
	}
	s = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eO
	aW = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[412]))) = aW
	if aW == 0 {
		goto a
	}
	U = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	aX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[414]))) = aX
	if aX == 0 {
		goto a
	}
	V = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	aY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[417]))) = aY
	if aY == 0 {
		goto a
	}
	D = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	aZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[418]))) = aZ
	if aZ == 0 {
		goto a
	}
	W = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	a0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[419]))) = a0
	if a0 == 0 {
		goto a
	}
	t = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e1
	a1 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[421]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	a2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[423]))) = a2
	if a2 == 0 {
		goto a
	}
	u = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	a3 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[424]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[425]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[427]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	a9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[429]))) = a9
	if a9 == 0 {
		goto a
	}
	Y = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	ba = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[430]))) = ba
	if ba == 0 {
		goto a
	}
	E = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	bb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[432]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[434]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[436]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[438]))) = bh
	if bh == 0 {
		goto a
	}
	v = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm
	bi = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[443]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[444]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[445]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[446]))) = bo
	if bo == 0 {
		goto a
	}
	bp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	bq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[448]))) = bq
	if bq == 0 {
		goto a
	}
	Z = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	br = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[450]))) = br
	if br == 0 {
		goto a
	}
	F = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	bs = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[452]))) = bs
	if bs == 0 {
		goto a
	}
	bt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	bu = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[453]))) = bu
	if bu == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	bv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[454]))) = bv
	if bv == 0 {
		goto a
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fz
	bw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[456]))) = bx
	if bx == 0 {
		goto a
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	by = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[458]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[459]))) = bB
	if bB == 0 {
		goto a
	}
	r = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	bC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[463]))) = bC
	if bC == 0 {
		goto a
	}
	bD = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	bE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[464]))) = bE
	if bE == 0 {
		goto a
	}
	n = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fP
	bF = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[466]))) = bF
	if bF == 0 {
		goto a
	}
	G = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	bG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[467]))) = bG
	if bG == 0 {
		goto a
	}
	ab = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[468]))) = bH
	if bH == 0 {
		goto a
	}
	ac = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[469]))) = bI
	if bI == 0 {
		goto a
	}
	f = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = hi
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gj
	bJ = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[470]))) = bJ
	if bJ == 0 {
		goto a
	}
	ad = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	bK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[471]))) = bK
	if bK == 0 {
		goto a
	}
	j = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	bL = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[473]))) = bL
	if bL == 0 {
		goto a
	}
	e = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	hj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hj
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gX
	bM = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[474]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hk
	bO = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[476]))) = bO
	if bO == 0 {
		goto a
	}
	bP = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	bQ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[478]))) = bQ
	if bQ == 0 {
		goto a
	}
	H = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g1
	bR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[481]))) = bR
	if bR == 0 {
		goto a
	}
	ae = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	bS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[482]))) = bS
	if bS == 0 {
		goto a
	}
	bT = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	bU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[484]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g5
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[486]))) = bW
	if bW == 0 {
		goto a
	}
	I = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g8
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[487]))) = bX
	if bX == 0 {
		goto a
	}
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = g9
	ha = m.G1
	bY = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[488]))) = bY
	if bY == 0 {
		goto a
	}
	af = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	hl = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	bZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[491]))) = bZ
	if bZ != 0 {
		b0 = 0
		goto b
	}
a:
	b0 = -1
b:
	m.G0 = b + 112
	return b0
}
func Fn8110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ad, a1, ax, a2, ay, a3, dN, dO, az, a4, aA, a5 int32
	var ae, dP, dQ, dR, dS, dT, a6, aB, aC, a7, dU, a8, a9, aD, L, N int32
	var dV, dW, dX, dY, ba, f, g, af, dZ, bb, d0, d1, d2, aE, bc, d3 int32
	var d4, bd, d5, be, bf, bg, bh, E, bi, bj, d6, d7, aF, aG, bk, bl int32
	var d8, ag, ah, V, aH, aI, bm, bn, aJ, h, bo, bp, aK, i, j, d9 int32
	var ea, eb, ec, ed, aL, bq, ee, br, aM, bs, ef, bt, bu, eg, aN, eh int32
	var aO, bv, ei, aP, ej, ek, aQ, bw, aR, bx, by, el, ai, bz, bA, bB int32
	var bC, bD, bE, k, em, en, bF, aS, bG, aT, bH, bI, bJ, bK, eo, bL int32
	var e, bM, bN, bO, n, bP, bQ, O, bR, bS, bT, bU, bV, ep, eq, er int32
	var es, t, et, eu, bW, bX, bY, ev, ew, bZ, b0, ex, aU, ey, W, b1 int32
	var b2, ez, eA, eB, b3, o, b4, b5, b6, b7, eC, eD, eE, eF, F, b8 int32
	var eG, eH, aj, aV, b9, ca, cb, cc, cd, ce, X, cf, eI, ak, cg, ch int32
	var ci, cj, ck, cl, al, cm, cn, l, co, cp, cq, cr, cs, eJ, eK, eL int32
	var eM, u, eN, eO, ct, cu, cv, cw, cx, cy, cz, eP, eQ, eR, eS, v int32
	var eT, eU, cA, cB, cC, cD, cE, cF, cG, eV, eW, eX, eY, d, w, cH int32
	var cI, cJ, cK, eZ, e0, e1, e2, c, cL, e3, am, e4, e5, e6, cM, e7 int32
	var cN, cO, e8, e9, fa, fb, cP, cQ, fc, cR, cS, fd, cT, fe, cU, ff int32
	var cV, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, aW, fq, cW, fr, cX int32
	var cY, cZ, fs, c0, c1, ft, fu, c2, fv, c3, c4, fw, fx, c5, fy, c6 int32
	var c7, c8, fz, fA, c9, da, fB, db, fC, dc, fD, dd, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, p, an, fO, de, fP, ao, aX, ap, df, q int32
	var dg, dh, di, fQ, dj, dk, P, Q, R, r, s, x, y, z, A, B int32
	var dl, dm, G, H, I, J, K, aq, dn, do, Y, Z, C, aa, D, ar int32
	var dp, dq, dr, ds, dt, du, dv, S, T, U, dw, dx, dy, dz, as, dA int32
	var dB, at, dC, dD, ab, au, fR, fS, fT, av, dE, dF, aw, dG, dH, dI int32
	var ac int32
	var fU int64
	var fV, fW, dJ, aY, fX, dK, aZ, fY float64
	_, _, _, _, _ = dR, d2, fo, fM, fT
	dL = m.G0
	b = dL - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	fU = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fU
	if l3 == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
		goto L
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto M
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 64154
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 29282
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ae+107279, b+48)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	dI = m.G1
	Fn8042(m, dI+64140, 103, dI+1882)
	a = m.M
	ac = 0
i:
	m.G0 = b + 144
	return ac
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 64154
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 29282
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, au+107279, b+80)
	a = m.M
	goto g
az:
	ab = L + 2
	goto e
aA:
	ab = L + 3
	goto e
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	dZ = m.G5
	if g != dZ {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21364
	d0 = m.G4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, bb+107539, b)
	a = m.M
	aE = 0
	G = af
	H = aE
	I = aE
	J = 104
	K = aE
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aq == 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		Y = G
		Z = H
		C = I
		aa = J
		D = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = G
	Z = H
	C = I
	aa = J
	D = K
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	dv = m.G1
	Fn8042(m, dv+64140, aa, dv+1882)
	a = m.M
	S = Y
	T = 0
	U = Z
N:
	if S == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = T
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		ac = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		ac = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = T
	goto i
O:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto aC
	}
	aB = l2
	aC = b + 104 + l2<<2
	a7 = a6
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dU == 0 {
		ab = aB
		goto e
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto aD
	}
	aD = a8
aC:
	if uint32(l2+1) < 3 {
		goto j
	}
	L = aD
	N = b + 104 + aD<<2
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if dV == 0 {
		ab = L
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dW != 0 {
		goto aF
	}
	ab = L + 1
	goto e
aw:
	dS = m.G1
	dT = Fn8089(m, l3, a1, b+112, b+104, l2, ad, dS+64154)
	a = m.M
	if dT < 0 {
		goto g
	}
	goto O
L:
	if l2 != 2 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto j
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	dN = m.G1
	dO = Fn8089(m, l3, a1, b+112, b+104, l2, ad, dN+64154)
	a = m.M
	if dO < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto M
aF:
	dX = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dX == 0 {
		goto az
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dY == 0 {
		goto aA
	}
	ba = L + 4
	if ba != 2 {
		L = ba
		N = N + 16
		goto aE
	}
	goto j
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G9
	d4 = m.G1
	if bc == d3 {
		goto aK
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[494])))
	d5 = m.G10
	if bc != d5 {
		goto aL
	}
aK:
	be = m.Env.PyDict_Size(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aM
	}
	V = g
	aH = be
	aI = 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V != 0 {
		h = V
		bo = aH
		bp = aI
		goto Q
	}
	bm = 104
	bn = 0
aN:
	aJ = 0
	Y = aJ
	Z = aJ
	C = aJ
	aa = bm
	D = bn
	goto k
Q:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	i = aK
	j = aK
l:
	if bp == 0 {
		goto aO
	}
	d9 = m.Env.PyDict_Size(m, h)
	a = m.M
	if bo == d9 {
		goto aP
	}
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+49510)
	a = m.M
	ai = -1
y:
	bz = 0
	switch ai + 1 {
	case 0:
		x = i
		y = j
		z = bz
		A = 104
		B = bz
		goto f
	case 1:
		goto z
	default:
	}
R:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if i == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == bO {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	bR = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if O <= bR {
		goto aQ
	}
	r = O
	s = 106
a:
	x = e
	y = n
	z = r
	A = s
	B = 0
f:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		G = x
		H = y
		I = z
		J = A
		K = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = x
	H = y
	I = z
	J = A
	K = B
	goto r
S:
	h = E
	bo = 0
	bp = bh
	goto Q
aL:
	if bd == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bh = 0
	E = m.Env.PyObject_VectorcallMethod(m, bd, b+112, int32(-2147483647), bh)
	a = m.M
	if E != 0 {
		goto aS
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bm = 104
	bn = bi
	goto aN
aM:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + bg
	V = g
	aH = be
	aI = bg
	goto P
m:
	V = ag
	aH = ah
	aI = 0
	goto P
aR:
	d8 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	ag = d8
	ah = 0
	goto m
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = m.G13
	if bj == d6 {
		goto S
	}
	d7 = m.G11
	if bj == d7 {
		goto S
	}
	aF = m.Env.PyObject_GetIter(m, E)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		ag = aF
		ah = aG
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		ag = aF
		ah = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ag = aF
	ah = aG
	goto m
T:
	r = O
	s = 110
	goto a
aT:
	x = e
	y = n
	z = P
	A = Q
	B = R
	goto f
n:
	em = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en&4 == 0 {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bF != 2 {
		goto aV
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aW:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto U
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	goto R
z:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		S = i
		T = bC
		U = j
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	S = i
	T = bE
	U = j
	goto N
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G13
	if bu != eg {
		goto aY
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eh <= aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(h+16+aN<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bv < 1073741824 {
		aR = aO
		bx = bv
		goto W
	}
	k = aO
	goto n
aP:
	ed = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if ed == 0 {
		ai = 0
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		br = aL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = ee
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		bt = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bt = ef
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	ai = 1
	goto y
a1:
	by = m.Env.PyIter_Next(m, h)
	a = m.M
	if by != 0 {
		k = by
		goto n
	}
	el = Fn8111(m)
	a = m.M
	ai = el
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
	k = aR
	goto n
aY:
	ei = m.G11
	if bu != ei {
		goto a1
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ej <= aP {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP + 1
	ek = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ek+aP<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= bw {
		k = aQ
		goto n
	}
	aR = aQ
	bx = bw
	goto W
aU:
	eo = Fn8113(m, k, b+132, b+128)
	a = m.M
	if eo == 0 {
		goto R
	}
	bL = 0
	x = i
	y = j
	z = bL
	A = 104
	B = bL
	goto f
aV:
	bK = 0
	if bF < bK {
		goto a2
	}
	Fn8112(m, k)
	a = m.M
a2:
	x = i
	y = j
	z = bK
	A = 104
	B = 0
	goto f
aQ:
	if bR != 1 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(bS)+56))
	if bU == 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if bV == 0 {
		goto X
	}
	ep = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	t = ep
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	if t != 0 {
		goto a3
	}
	r = O
	s = 107
	goto a
c:
	goto aT
Z:
	i = e
	j = n
	goto l
C:
	l = 0
	co = m.Env.PySequence_Contains(m, f, e)
	a = m.M
	if l <= co {
		goto a4
	}
	r = l
	s = 112
	goto a
X:
	if bT == 0 {
		goto a5
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if eq != 0 {
		er = Fn8114(m, f, e)
		a = m.M
		t = er
		goto Y
	}
a5:
	es = Fn8115(m, f, e)
	a = m.M
	t = es
	goto Y
a3:
	et = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto aa
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	if eu&536870912 == bY {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+87)))
	if ew&32 == 0 {
		goto C
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[495])))
	aU = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[496])))
	ey = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aU, ey)
	a = m.M
	if W == bZ {
		goto a6
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		o = W
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	o = W
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if b6 == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto ac
	}
	eC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	F = eC
ad:
	b8 = 110
	if F == 0 {
		P = O
		Q = b8
		R = o
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eH = m.G32
	if eG == eH {
		goto a7
	}
	cd = 0
	ce = -2147483646
	X = o
	cf = b + 116
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	eI = Fn8069(m, X, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eI
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto a9
	}
	r = 0
	s = b8
	goto a
a6:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ba
	}
	ez = m.G20
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b2, eA)
	a = m.M
	if eB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b3 = Fn8044(m, aU)
	a = m.M
	if b3 == 0 {
		goto T
	}
	o = b3
	goto ab
ac:
	if b5 == 0 {
		goto bb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if eD != 0 {
		eE = Fn8114(m, f, e)
		a = m.M
		F = eE
		goto ad
	}
bb:
	eF = Fn8115(m, f, e)
	a = m.M
	F = eF
	goto ad
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9 + 1
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cd = aj
	ce = 3
	X = aV
	cf = b + 112
	goto a8
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto Z
a4:
	if co != 1 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cr == 0 {
		goto ai
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto ai
	}
	eJ = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	u = eJ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	if u != 0 {
		goto be
	}
	r = l
	s = 113
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	di = 0
	fQ = m.Env.PyObject_SetItem(m, f, e, q)
	a = m.M
	if di <= fQ {
		goto bf
	}
	x = e
	y = n
	z = q
	A = w
	B = di
	goto f
al:
	if 1073741823 < aX {
		q = ap
		goto d
	}
	df = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		q = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = ap
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	aX = ao
	ap = d
	goto al
E:
	de = 0
	fP = m.Env.PyObject_SetItem(m, f, e, n)
	a = m.M
	if de <= fP {
		i = e
		j = n
		goto l
	}
	r = de
	s = 118
	goto a
ai:
	if cq == 0 {
		goto bg
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if eK != 0 {
		eL = Fn8114(m, f, e)
		a = m.M
		u = eL
		goto aj
	}
bg:
	eM = Fn8115(m, f, e)
	a = m.M
	u = eM
	goto aj
be:
	eN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	if eO&33554432 == cv {
		goto E
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == 0 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto an
	}
	eP = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	v = eP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	if v != 0 {
		goto bh
	}
	r = l
	s = 114
	goto a
an:
	if cx == 0 {
		goto bi
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if eQ != 0 {
		eR = Fn8114(m, g, e)
		a = m.M
		v = eR
		goto ao
	}
bi:
	eS = Fn8115(m, g, e)
	a = m.M
	v = eS
	goto ao
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	if eU&33554432 == cC {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto aq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto aq
	}
	eV = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	d = eV
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	w = 116
	if d == 0 {
		r = l
		s = w
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cJ == 0 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto as
	}
	eZ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	c = eZ
at:
	if c == 0 {
		r = l
		s = w
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = m.G25
	if cL != e3 {
		goto bj
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = m.G25
	if am != e4 {
		goto bk
	}
	fV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e5 = m.Env.PyFloat_FromDouble(m, base.F64_add(fV, fW))
	a = m.M
	p = e5
b:
	if p == 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	an = p
G:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = fO
	ap = an
	goto al
aq:
	if cE == 0 {
		goto bl
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eW != 0 {
		eX = Fn8114(m, f, e)
		a = m.M
		d = eX
		goto ar
	}
bl:
	eY = Fn8115(m, f, e)
	a = m.M
	d = eY
	goto ar
as:
	if cI == 0 {
		goto bm
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if e0 != 0 {
		e1 = Fn8114(m, g, e)
		a = m.M
		c = e1
		goto at
	}
bm:
	e2 = Fn8115(m, g, e)
	a = m.M
	c = e2
	goto at
bj:
	fp = m.G27
	if cL != fp {
		goto bn
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G27
	if aW != fq {
		goto bo
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cW) {
		goto bp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = fr * (1 - cW&3)
	if cX != 0 {
		goto bq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY < 1073741824 {
		c8 = cY
		goto au
	}
	an = c
	goto G
bk:
	e6 = m.G27
	if am != e6 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bs
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = e7 * (1 - cM&3)
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO <= 1073741823 {
		goto bu
	}
	q = d
	goto d
br:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if fa&1 == 0 {
		goto H
	}
	fb = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	if cP == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto H
	}
	fc = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fc
	goto b
I:
	fX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e9 = m.Env.PyFloat_FromDouble(m, base.F64_add(aY, fX))
	a = m.M
	p = e9
	goto b
bt:
	aY = base.F64_convert_i32_s(cN)
	goto I
bs:
	dJ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dJ, float64(-1)) != 0 {
		aY = dJ
		goto I
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aY = float64(-1)
	goto I
bu:
	ao = cO + 1
	goto F
H:
	cR = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if cR == 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		goto o
	}
	fd = m.G39
	cT = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fd != cT {
		p = cT
		goto b
	}
	fe = m.G39
	cU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < cU {
		goto o
	}
	ff = m.G39
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = cV
	if cV != 0 {
		goto o
	}
	fg = m.G39
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	fm = m.G16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+107679, b+16)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
bn:
	fN = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	p = fN
	goto b
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	if c9 == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == 0 {
		goto p
	}
	fB = m.G39
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fB != db {
		p = db
		goto b
	}
	fC = m.G39
	dc = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dc {
		goto p
	}
	fD = m.G39
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = dd
	if dd != 0 {
		goto p
	}
	fE = m.G39
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+107679, b+32)
	a = m.M
	P = l
	Q = w
	R = c
	goto c
K:
	fY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_add(aZ, fY))
	a = m.M
	p = fA
	goto b
bv:
	aZ = base.F64_convert_i32_s(c6)
	goto K
bw:
	dK = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dK, float64(-1)) != 0 {
		aZ = dK
		goto K
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		P = l
		Q = w
		R = c
		goto c
	}
	aZ = float64(-1)
	goto K
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
	an = c
	goto G
bo:
	fx = m.G25
	if aW != fx {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto bw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = fy * (1 - c5&3)
	if c6 != 0 {
		goto bv
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c7 {
		an = c
		goto G
	}
	c8 = c7
	goto au
av:
	fv = m.G27
	c3 = *(*int32)(unsafe.Add(a, uint32(fv)+48))
	if c3 == 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		goto J
	}
	fw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fw
	goto b
bp:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fu&1 == 0 {
		goto av
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c2 <= 1073741823 {
		goto bx
	}
	q = d
	goto d
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cZ) {
		goto av
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = fs * (1 - cZ&3)
	if c0 != 0 {
		goto by
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1 <= 1073741823 {
		goto bz
	}
	q = d
	goto d
by:
	ft = m.Env.PyLong_FromSsize_t(m, c0+cX)
	a = m.M
	p = ft
	goto b
bz:
	ao = c1 + 1
	goto F
bx:
	ao = c2 + 1
	goto F
bf:
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		i = e
		j = n
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		i = e
		j = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto Z
}
func Fn10335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, eK, b, bO, aM, bP, bb, bQ, bc, bR, bd, bS, be, eL, eM, bf int32
	var bT, bg, bU, bh, bV, aN, eN, eO, eP, bi, eQ, eR, bW, bX, bj, bk int32
	var eS, bl, bm, N, O, eT, eU, eV, eW, bY, aO, P, c, ag, bZ, b0 int32
	var eX, b1, b2, eY, eZ, b3, d, b4, b5, e0, Q, b6, b7, e1, e2, b8 int32
	var h, b9, ca, e3, ah, cb, e4, ai, e5, bn, B, e6, cc, bo, cd, bp int32
	var ce, e7, C, D, E, cf, e8, e9, R, bq, cg, ch, ci, fa, fb, fc int32
	var fd, fe, ff, fg, fh, cj, ck, fi, F, fj, cl, fk, cm, fl, fm, S int32
	var fn, fo, cn, co, cp, aj, cq, br, fp, bs, cr, ak, fq, i, cs, ct int32
	var cu, cv, fr, fs, cw, cx, bt, ft, fu, aP, bu, cy, G, fv, cz, fw int32
	var cA, fx, cB, cC, cD, cE, cF, cG, cH, fy, fz, fA, fB, fC, aQ, fD int32
	var bv, fE, fF, fG, bw, cI, fH, T, bx, s, U, cJ, cK, by, fI, fJ int32
	var cL, bz, cM, cN, fK, cO, fL, cP, fM, fN, bA, cQ, fO, cR, fP, cS int32
	var fQ, fR, cT, fS, fT, bB, al, fU, fV, j, cU, fW, fX, V, cV, H int32
	var t, cW, cX, fY, bC, fZ, cY, f0, f1, f2, f3, I, cZ, c0, c1, f4 int32
	var f5, W, am, c2, c3, bD, bE, c4, c5, J, aR, an, aS, c6, ao, c7 int32
	var c8, c9, da, db, X, dc, dd, aT, Y, Z, aa, de, aU, aV, aW, aX int32
	var aY, ap, aq, ar, as, at, au, f6, aZ, df, f7, dg, f8, f9, u, dh int32
	var bF, ga, di, av, gb, aw, dj, dk, dl, dm, gc, gd, ge, gf, gg, dn int32
	var do, dp, dq, dr, ax, ay, e, k, K, L, gh, gi, gj, gk, ds, dt int32
	var du, az, f, dv, gl, dw, bG, gm, gn, gp, gq, aA, bH, dx, dy, gr int32
	var dz, gs, gt, gu, gv, gw, dA, gx, dB, gy, aB, dC, gz, dD, aC, dE int32
	var dF, dG, g, gA, dH, gB, gC, gD, gE, aD, bI, dI, dJ, gF, dK, gG int32
	var gH, gI, gJ, gK, dL, gL, dM, gM, aE, dN, gN, dO, aF, dP, dQ, dR int32
	var dS, dT, gO, gP, gQ, gR, gS, dU, gT, gU, aG, dV, dW, dX, l, bJ int32
	var dY, gV, bK, dZ, gW, bL, d0, v, w, x, y, z, A, d1, d2, d3 int32
	var d4, d5, d6, d7, bM, ab, ac, ad, ae, n, o, af, p, q, r, a0 int32
	var d8, d9, a1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var a2, aH, a3, aI, aJ, en, eo, ep, eq, er, es, et, eu, a4, ev, ew int32
	var a5, ex, ey, a6, ez, eA, aK, a7, gX, gY, gZ, a8, eB, eC, a9, eD int32
	var eE, ba, eF, eG, eH, aL int32
	var g0, g1, g2, g3, eI, eJ int64
	var g4 float64
	_, _, _, _, _ = eP, fC, gg, gS, gZ
	bN = 0
	eK = m.G0
	b = eK - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bO = m.G1
	g0 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g1
	if l3 == bN {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto g
	}
	if aM == 0 {
		goto K
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 8691
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 29282
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aN+107279, b+48)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ba == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	eH = m.G1
	Fn10121(m, eH+8664, 977, eH+1036)
	a = m.M
	aL = 0
i:
	m.G0 = b + 160
	return aL
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 == 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 8691
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 29282
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+107279, b+80)
	a = m.M
	goto g
au:
	aK = O + 2
	goto b
av:
	aK = O + 3
	goto b
aw:
	aK = l2 + bk
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
ay:
	eX = m.G5
	if aO == eX {
		goto az
	}
	e = c
	k = aO
	K = 0
	L = 0
aA:
	gh = m.G26
	if e == gh {
		goto N
	}
	gi = m.G14
	if e == gi {
		goto N
	}
	gj = m.G5
	if e != gj {
		goto aB
	}
N:
	gk = m.G26
	du = base.B2i32(e == gk)
aC:
	if du != 0 {
		goto aD
	}
	l = e
c:
	bJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	if bJ != 0 {
		goto aE
	}
	v = l
	w = k
	x = K
	y = L
	z = 0
	A = 995
a:
	d1 = v
	d2 = w
	d3 = x
	d4 = y
	d5 = z
	d6 = A
	d7 = 0
aF:
	bM = 0
	ab = d1
	ac = d2
	ad = d3
	ae = d4
	n = d5
	o = bM
	af = d6
	p = d7
	q = bM
	r = bM
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = m.G1
	Fn10121(m, em+8664, af, em+1036)
	a = m.M
	a2 = ab
	aH = 0
	a3 = ac
	aI = ad
	aJ = ae
aG:
	if aI == 0 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aJ == 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto O
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = es
	if es != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	et = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < et {
		goto P
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eu
	if eu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 == 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto D
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 == 0 {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ex {
		goto E
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ey
	if ey != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a6 == 0 {
		aL = aH
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aL = aH
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aL = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aL = aH
	goto i
Q:
	bW = 3
	bX = l2 & bW
	if bX == bW {
		bm = l2
		goto aH
	}
	bj = b + 128 + l2<<2
	bk = 0
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if eS == 0 {
		goto aw
	}
	bl = bk + 1
	if bX^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aI
	}
	bm = l2 + bl
aH:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 128 + bm<<2
	O = bm
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if eT == 0 {
		aK = O
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if eU != 0 {
		goto aK
	}
	aK = O + 1
	goto b
ar:
	bi = 0
	eQ = m.G1
	eR = Fn10222(m, l3, bP, b+112, bi, b+128, l2, aM, eQ+8691, bi)
	a = m.M
	if eR < bi {
		goto g
	}
	goto Q
K:
	if l2 != 3 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto j
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bS + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = 0
	eL = m.G1
	eM = Fn10222(m, l3, bP, b+112, be, b+128, l2, aM, eL+8691, be)
	a = m.M
	if eM < be {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Q
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	goto L
as:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	goto M
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if eV == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if eW == 0 {
		goto av
	}
	bY = O + 4
	if bY != 3 {
		N = N + 16
		O = bY
		goto aJ
	}
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
aR:
	b2 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b3 = 0
	d = m.Env.PyObject_VectorcallMethod(m, eZ, b+112, int32(-2147483646), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = m.G5
	if d == 0 {
		Q = 0
		ab = c
		ac = e0
		ad = Q
		ae = b3
		n = Q
		o = Q
		af = 979
		p = Q
		q = Q
		r = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aS:
	b7 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b8 = 0
	h = m.Env.PyObject_VectorcallMethod(m, e2, b+112, int32(-2147483646), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e3 = m.G5
	if h == 0 {
		v = c
		w = e3
		x = d
		y = 0
		z = b8
		A = 980
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	cb = Fn10275(m, d, h)
	a = m.M
	e4 = m.G5
	if !(ah <= cb) {
		v = c
		w = e4
		x = d
		y = h
		z = ah
		A = 981
		goto a
	}
	if cb == 0 {
		goto aT
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bn = e5
aU:
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	if B == 0 {
		goto aV
	}
	e6 = m.G5
	if B != e6 {
		goto aW
	}
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cc != 0 {
		bn = cc
		goto aU
	}
	bo = 0
	C = bo
	D = bo
	E = bo
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G27
	e9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[502])))
	if cf != e8 {
		goto aY
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq&1 == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cg + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	aj = R
a1:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if br == 0 {
		goto T
	}
	fp = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if fp == 0 {
		goto T
	}
	bs = 0
	cr = m.G5
	ak = m.Env.PySlice_New(m, aj, cr, cr)
	a = m.M
	if ak == bs {
		aQ = bs
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(br)+4))
	i = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i == 0 {
		aQ = bs
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	fr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fs = m.G27
	if fr != fs {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if cw <= 1073741823 {
		goto a3
	}
	G = i
F:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fv = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < cz {
		goto W
	}
	fw = m.G5
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	if cA != 0 {
		goto W
	}
	fx = m.G5
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
W:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	if D == cB {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if E == 0 {
		u = G
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		u = G
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		u = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
l:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if bF == 0 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if ga == 0 {
		goto X
	}
	di = m.G5
	av = m.Env.PySlice_New(m, di, d, di)
	a = m.M
	if av == 0 {
		goto Y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aw = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	if aw == 0 {
		do = ah
		goto aa
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		ax = aw
		ay = u
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm == 0 {
		dp = aw
		dq = u
		dr = c
		goto ab
	}
	ax = aw
	ay = u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	e = ax
	k = ay
	K = d
	L = h
	goto aA
ab:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	ax = dp
	ay = dq
	goto m
k:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10088(m, fD)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	Fn10088(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn10119(m, ai, fF)
	a = m.M
	if fG != 0 {
		goto a4
	}
	Y = 983
	Z = 0
	aa = bv
e:
	de = 0
	aU = de
	aV = Y
	aW = de
	aX = Z
	aY = aa
I:
	ap = 0
	aq = aU
	ar = aV
	as = aW
	at = aX
	au = aY
a5:
	Fn10120(m, ai, D, C, E)
	a = m.M
	f6 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		ab = c
		ac = f6
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f7 = m.G5
	if 1073741823 < df {
		ab = c
		ac = f7
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	f8 = m.G5
	if dg != 0 {
		ab = c
		ac = f8
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	f9 = m.G5
	ab = c
	ac = f9
	ad = d
	ae = h
	n = ap
	o = aq
	af = ar
	p = as
	q = at
	r = au
	goto d
ac:
	aQ = 0
	goto k
aT:
	fj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[503])))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cm == 0 {
		goto a6
	}
	fl = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, P, cl)
	a = m.M
	S = fl
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	fn = m.G5
	if S != 0 {
		goto a8
	}
	v = c
	w = fn
	x = d
	y = h
	z = ah
	A = 991
	goto a
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cd + 1
a9:
	bp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
ba:
	e7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bp
	E = e7
	goto aX
f:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		aj = F
		goto a1
	}
	goto ac
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ch != 0 {
		goto bc
	}
	ck = cj
bd:
	fi = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	F = fi
	goto f
aY:
	ff = m.G25
	if cf != ff {
		goto be
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fg = m.Env.PyFloat_FromDouble(m, base.F64_add(g4, float64(1)))
	a = m.M
	F = fg
	goto f
aZ:
	ch = bq & 2
	ci = int32(uint32(bq) >> 3)
	if ci == 1 {
		goto bb
	}
	if ci != 2 {
		goto bf
	}
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eI = g2<<30 | g3
	if ch != 0 {
		goto bg
	}
	eJ = eI
bh:
	fa = m.Env.PyLong_FromLongLong(m, eJ+1)
	a = m.M
	F = fa
	goto f
bf:
	fb = m.G27
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	F = fe
	goto f
bg:
	eJ = 0 - eI
	goto bh
be:
	fh = m.Env.PyNumber_Add(m, d, R)
	a = m.M
	F = fh
	goto f
bc:
	ck = 0 - cj
	goto bd
a6:
	fm = m.Env.PyObject_GetAttr(m, P, cl)
	a = m.M
	S = fm
	goto a7
a8:
	fo = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(cn <= 1073741823) {
		ax = c
		ay = S
		goto m
	}
	co = m.G5
	cp = cn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		ax = c
		ay = S
		goto m
	}
	dp = c
	dq = S
	dr = co
	goto ab
T:
	fy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+72199, b+32)
	a = m.M
	goto ac
ad:
	if 1073741823 < bu {
		G = aP
		goto F
	}
	cy = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		G = aP
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = aP
	goto F
a2:
	bt = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	if bt != 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = ft
	goto k
a3:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	aP = i
	bu = cx
	goto ad
bi:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = bt
	bu = fu
	goto ad
a4:
	bw = m.G1
	Fn10121(m, bw+8664, 983, bw+1036)
	a = m.M
	Fn10223(m, ai, b+156, b+152, b+148)
	a = m.M
	cI = 0
	fH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[502])))
	T = Fn10245(m, d, fH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	bx = 985
	if T == 0 {
		Y = bx
		Z = cI
		aa = 0
		goto e
	}
	s = 0
	U = Fn10231(m, c, s, s, b+144, s, s, s, s)
	a = m.M
	if U == s {
		Y = bx
		Z = s
		aa = T
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[504])))
	cL = Fn10259(m, U, fJ)
	a = m.M
	if !(by <= cL) {
		bz = 0
		ap = U
		aq = bz
		ar = bx
		as = bz
		at = bz
		au = by
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if cL == 0 {
		goto bj
	}
	fK = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[503])))
	fL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cP == 0 {
		goto bk
	}
	fM = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, P, cO)
	a = m.M
	bA = fM
bl:
	if bA != 0 {
		goto bm
	}
	cQ = 0
	Y = 986
	Z = cQ
	aa = cQ
	goto e
bj:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	al = 988
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[505])))
	j = Fn10102(m, fV)
	a = m.M
	if j == bB {
		aT = bB
		goto n
	}
	cU = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[502])))
	V = Fn10245(m, d, fX, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	if V != 0 {
		goto bn
	}
	cV = 0
	aU = cV
	aV = al
	aW = j
	aX = cV
	aY = cU
	goto I
bk:
	fN = m.Env.PyObject_GetAttr(m, P, cO)
	a = m.M
	bA = fN
	goto bl
bm:
	fO = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cR {
		goto ag
	}
	fP = m.G5
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = cS
	if cS != 0 {
		goto ag
	}
	fQ = m.G5
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10088(m, fR)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10088(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn10088(m, fT)
	a = m.M
	Fn10120(m, ai, D, C, E)
	a = m.M
	u = bA
	goto l
n:
	Y = al
	Z = 0
	aa = aT
	goto e
bn:
	H = 0
	t = Fn10231(m, c, H, H, b+140, H, H, H, H)
	a = m.M
	if t == 0 {
		aU = 0
		aV = al
		aW = j
		aX = V
		aY = H
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[506])))
	fZ = m.G5
	if bC == fZ {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	f1 = m.G33
	if cY == f1 {
		goto ai
	}
	if f0&268435456 == 0 {
		goto ai
	}
bo:
	f2 = m.Env.PyNumber_Remainder(m, bC, t)
	a = m.M
	I = f2
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	if I != 0 {
		goto bq
	}
	cZ = 0
	aU = t
	aV = al
	aW = j
	aX = cZ
	aY = cZ
	goto I
ai:
	f3 = m.Env.PyUnicode_Format(m, bC, t)
	a = m.M
	I = f3
	goto bp
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f5 = m.G32
	if f4 == f5 {
		goto br
	}
	J = j
	aR = -2147483647
	an = 0
	aS = b + 116
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	c6 = 0
	ao = Fn10105(m, J, aS, aR, c6)
	a = m.M
	Fn10088(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if ao == 0 {
		aT = c9
		goto n
	}
	X = 0
	Fn10158(m, ao, X, X, X)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		aT = X
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		aT = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = al
	Z = 0
	aa = X
	goto e
br:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c2 + 1
bs:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c3 + 1
bt:
	bD = 2
	bE = b + 112
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = am
	aR = bD
	an = W
	aS = bE
	goto J
aa:
	v = c
	w = u
	x = d
	y = h
	z = do
	A = 989
	goto a
Y:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dn
	do = dn
	goto aa
X:
	gc = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gc
	gd = m.G1
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+72199, b+16)
	a = m.M
	goto Y
aB:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ds <= dt {
		du = dt
		goto aC
	}
	v = e
	w = k
	x = K
	y = L
	z = ds
	A = 992
	goto a
am:
	v = e
	w = k
	x = K
	y = L
	z = az
	A = dv
	goto a
an:
	d1 = e
	d2 = k
	d3 = K
	d4 = L
	d5 = 0
	d6 = dv
	d7 = d0
	goto aF
aD:
	az = 0
	f = Fn10336(m, e, az, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dv = 992
	if f == az {
		goto am
	}
	gl = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[507])))
	if f == dw {
		goto ao
	}
	bG = 0
	gm = m.G5
	if f == gm {
		aC = bG
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gp = m.G33
	if gn != gp {
		goto bu
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gq != 1 {
		aC = bG
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = aA & 32
	dx = int32(uint32(aA)>>2) & 7
	if dx == 1 {
		goto bv
	}
	if dx != 2 {
		goto bw
	}
	if bH == 0 {
		goto bx
	}
	if aA&64 != 0 {
		goto by
	}
	dy = 28
bz:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(f+dy))))
	aB = gr
p:
	if aB == 91 {
		goto ao
	}
	aC = bG
o:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if aC != 0 {
		goto bA
	}
	l = e
	goto c
ao:
	aC = 1
	goto o
bu:
	dC = 0
	gz = m.Env.PyObject_RichCompare(m, f, dw, int32(2))
	a = m.M
	dD = Fn10241(m, gz)
	a = m.M
	if dC <= dD {
		aC = dD
		goto o
	}
	d0 = dC
	goto an
bw:
	if bH == 0 {
		goto bB
	}
	if aA&64 != 0 {
		goto bC
	}
	dA = 28
bD:
	dB = f + dA
bE:
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = gy
	goto p
bx:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
	aB = gw
	goto p
bv:
	if bH == 0 {
		goto bF
	}
	if aA&64 != 0 {
		goto bG
	}
	dz = 28
bH:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f+dz))))
	aB = gs
	goto p
by:
	dy = 20
	goto bz
bF:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	aB = gu
	goto p
bG:
	dz = 20
	goto bH
bB:
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dB = gx
	goto bE
bC:
	dA = 20
	goto bD
bA:
	dG = 1
	g = Fn10336(m, e, -1, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g == 0 {
		goto am
	}
	gA = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[501])))
	if g == dH {
		aF = dG
		goto q
	}
	gB = m.G5
	if g == gB {
		aF = 0
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G33
	if gC != gD {
		goto bI
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto bJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = aD & 32
	dI = int32(uint32(aD)>>2) & 7
	if dI == 1 {
		goto bK
	}
	if dI != 2 {
		goto bL
	}
	if bI == 0 {
		goto bM
	}
	if aD&64 != 0 {
		goto bN
	}
	dJ = 28
bO:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+dJ))))
	aE = gF
r:
	if aE == 93 {
		aF = 1
		goto q
	}
bJ:
	aF = 0
q:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if aF != 0 {
		goto bP
	}
	l = e
	goto c
bI:
	dN = 0
	gN = m.Env.PyObject_RichCompare(m, g, dH, int32(2))
	a = m.M
	dO = Fn10241(m, gN)
	a = m.M
	if dO < dN {
		d0 = dN
		goto an
	}
	aF = dO
	goto q
bL:
	if bI == 0 {
		goto bQ
	}
	if aD&64 != 0 {
		goto bR
	}
	dL = 28
bS:
	dM = g + dL
bT:
	gM = *(*int32)(unsafe.Add(a, uint32(dM)))
	aE = gM
	goto r
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aE = gK
	goto r
bK:
	if bI == 0 {
		goto bU
	}
	if aD&64 != 0 {
		goto bV
	}
	dK = 28
bW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+dK))))
	aE = gG
	goto r
bN:
	dJ = 20
	goto bO
bU:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aE = gI
	goto r
bV:
	dK = 20
	goto bW
bQ:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = gL
	goto bT
bR:
	dL = 20
	goto bS
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dS == 0 {
		goto bX
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT != 0 {
		goto bY
	}
bX:
	gO = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	gP = m.G1
	gQ = m.G16
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+72199, b)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	dV = dU
bZ:
	v = e
	w = k
	x = K
	y = L
	z = dV
	A = 993
	goto a
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		l = aG
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		l = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aG
	goto c
bY:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[508])))
	aG = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, e, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	if aG != 0 {
		goto b0
	}
	dV = az
	goto bZ
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		bK = bJ
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dY + 1
	gV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bK = gV
b1:
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = l
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		bL = bK
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = gW
b2:
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a2 = l
	aH = bL
	a3 = k
	aI = K
	aJ = L
	goto aG
}
