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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 71835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 107829
	fw = m.G16
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+107209, b)
	a = m.M
b:
	fh = m.G1
	Fn277(m, fh+71831, 745, fh+2009)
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
	Fn277(m, eY+71831, ag, eY+2009)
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
	fp = Fn411(m, l3, l1+l2<<2, b+64, ba, b+60, l2, a8, fo+71835, ba)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 71835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 107829
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aK+107209, b+32)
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
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, ad, cA, ae, af, aE, ag, aF, ah, aG, ai, aH, aj, cB, cC int32
	var aI, cD, aJ, cE, aK, ak, aL, cF, H, aM, al, aN, cG, aO, cH, aP int32
	var am, cI, I, cJ, cK, cL, J, aQ, aR, o, K, aS, aT, L, aU, aV int32
	var aW, N, aX, an, ao, ap, aq, aY, cM, aZ, cN, a0, ar, cO, O, a1 int32
	var as, cP, a2, cQ, a3, P, d, Q, R, a4, a5, cR, cS, i, cT, cU int32
	var c, s, a6, a7, cV, cW, a8, cX, a9, cY, p, cZ, ba, bb, bc, c0 int32
	var c1, c2, S, bd, be, T, bf, bg, U, bh, bi, bj, c3, at, c4, bk int32
	var c5, c6, bl, bm, au, V, bn, k, bo, c7, av, c8, t, bp, bq, c9 int32
	var da, db, br, g, dc, dd, aw, ax, bs, bt, bu, bv, u, bw, q, bx int32
	var by, f, bz, bA, bB, bC, bD, de, df, v, w, bE, bF, ay, az, bG int32
	var bH, W, j, h, X, dg, dh, l, bI, e, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, di, n, bT, dj, dk, Y, bU, bV, bW, bX, bY, x int32
	var y, z, A, bZ, b0, b1, b2, b3, b4, b5, b6, dl, dm, b7, b8, b9 int32
	var ca, cb, cc, cd, B, C, ce, aA, aB, aC, aD, cf, D, cg, E, ch int32
	var ci, cj, ck, cl, cm, cn, r, F, co, cp, Z, cq, cr, aa, cs, ct int32
	var ab, cu, cv, ac, cw, cx, G int32
	var cy, dn, do int64
	_, _, _ = cL, cZ, c2
	cz = m.G0
	b = cz - 112
	m.G0 = b
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	ad = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	dn = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58866
	cZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	ba = p + 7868
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto Y
	}
	bb = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aa
	}
	bc = p + 29282
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, p+107209, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	bj = m.G1
	Fn2591(m, bj+58844, 173, bj+2886)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
j:
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		G = r
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		G = r
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		G = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = r
	goto c
C:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if E == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	r = cg
	F = ch
	goto j
p:
	cf = m.G1
	Fn2591(m, cf+58844, aB, cf+2886)
	a = m.M
	D = aA
	cg = 0
	E = aC
	ch = aD
	goto C
q:
	ce = 0
	aA = ce
	aB = 189
	aC = ce
	aD = k
	goto p
a:
	aA = B
	aB = C
	aC = f
	aD = k
	goto p
ac:
	B = e
	C = 195
	goto a
ad:
	cd = m.G1
	Fn2591(m, cd+58844, 187, cd+2886)
	a = m.M
	r = 0
	F = d
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cc = m.G1
	Fn2591(m, cc+58844, 187, cc+2886)
	a = m.M
	r = 0
	F = d
	goto j
d:
	bo = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[13])))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[14])))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c7, av, c8)
	a = m.M
	if t == 0 {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		g = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	g = t
F:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G32
	if dc == dd {
		goto ag
	}
	u = g
	bw = b + 84
	q = 0
	bx = -2147483648
ah:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	f = Fn2583(m, u, bw, bx)
	a = m.M
	if q == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if f == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
ai:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = m.G32
	if de == df {
		goto aj
	}
	W = b + 80 | 4
	j = c
	h = 0
	X = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[15])))
	if l == 0 {
		bQ = j
		bR = h
		goto ak
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bI + 1
al:
	e = m.Env.PyObject_Vectorcall(m, j, W, X, l)
	a = m.M
	if h == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if e != 0 {
		goto am
	}
	bP = 0
	bQ = bP
	bR = bP
ak:
	x = 0
	y = 190
	z = bQ
	A = bR
an:
	if z == 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		B = x
		C = y
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		B = x
		C = y
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		B = x
		C = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
	C = y
	goto a
J:
	if 1073741823 < au {
		k = V
		goto d
	}
	bn = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		k = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = V
	goto d
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto ap
	}
	k = d
	goto d
K:
	c4 = m.G5
	if at != 0 {
		goto aq
	}
	bk = 0
	aA = bk
	aB = 188
	aC = bk
	aD = c4
	goto p
ar:
	c3 = m.Env.PyObject_GetAttr(m, R, a8)
	a = m.M
	at = c3
	goto K
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
as:
	a5 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12])))
	i = Fn2580(m, cS, b+80, 1)
	a = m.M
	if i == 0 {
		goto ad
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[11])))
	c = Fn2581(m, i, cU)
	a = m.M
	if c == 0 {
		goto ae
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	cV = m.G5
	if d != cV {
		goto ao
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[16])))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto ar
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, R, a8)
	a = m.M
	at = cY
	goto K
w:
	o = 0
	switch l2 + -1 {
	case 0:
		an = o
		ao = o
		ap = o
		goto M
	case 1:
		aV = o
		aW = o
		goto N
	case 2:
		aT = o
		goto O
	case 3:
		goto at
	default:
		goto V
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
x:
	aj = 0
	cB = m.G1
	cC = Fn2694(m, l3, l1+l2<<2, b+80, aj, b+64, l2, ae, cB+58866, aj)
	a = m.M
	if cC < aj {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI != 0 {
		ak = aI
		goto au
	}
	cD = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto av
	}
	cE = m.G14
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
av:
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ak = aK
au:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL != 0 {
		al = aL
		goto aw
	}
	cF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[10])))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = H
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		am = aN
		goto ay
	}
	cG = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aO {
		goto az
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aO + 1
az:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	am = aP
ay:
	if l2 != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cI != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 58866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 107829
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, I+107209, b+32)
	a = m.M
	goto f
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	goto z
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto A
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if an != 0 {
		ar = an
		goto aF
	}
	cM = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aG
	}
	cN = m.G14
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aG:
	a0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	ar = a0
aF:
	if ap != 0 {
		as = ap
		goto aH
	}
	cO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[10])))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	as = O
aH:
	if ao != 0 {
		P = ar
		d = ao
		Q = as
		goto e
	}
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aJ
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aJ:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	P = ar
	d = a3
	Q = as
	goto e
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	an = N
	ao = aV
	ap = aW
	goto M
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = aT
	aW = L
	goto N
at:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aT = K
	goto O
W:
	ba = p + 8549
	goto X
Y:
	bb = 1
	goto Z
aa:
	bc = p + 107829
	goto ab
aq:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	au = c6
	V = at
	goto J
ap:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	au = bm
	V = d
	goto J
af:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	c9 = m.G20
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bq, da)
	a = m.M
	if db == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn2594(m, av)
	a = m.M
	if br == 0 {
		goto q
	}
	g = br
	goto F
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	u = aw
	bw = b + 80
	q = ax
	bx = 1
	goto ah
aj:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bF + 1
aR:
	ay = 2
	az = b + 80
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = az
	j = v
	h = w
	X = ay
	goto s
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aT:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b7 = m.Env.PyObject_VectorcallMethod(m, dm, b+80, int32(-2147483647), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if b7 == 0 {
		goto ac
	}
	D = e
	cg = b7
	E = f
	ch = k
	goto C
am:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	di = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[18])))
	if n == 0 {
		bY = e
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aW:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[19])))
	Y = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483646), n)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if Y != 0 {
		goto aS
	}
	bY = 0
aV:
	x = e
	y = 194
	z = bY
	A = 0
	goto an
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
	Fn2591(m, fd+17000, g, fd+2886)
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
	e2 = 29282
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	hG = m.G34
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, e1+56032, b+80)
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
	bM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[10])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[20])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[22])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[23])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[24])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[25])))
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
	m.Env.PyErr_SetString(m, fj, fh+38944)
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[20])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[22])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[26])))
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
	fu = m.Env.PyErr_Format(m, ft, fr+107293, b+48)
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
	cc = 29282
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	fv = m.G34
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cb+56032, b+64)
	a = m.M
	av = bb
	aw = ca
	ax = i
	goto g
bg:
	cc = 107829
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[27])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[26])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[28])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[30])))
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
	ek = 29282
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej + ek
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, ej+56032, b+32)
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
	gI = m.Env.PyErr_Format(m, gH, gF+107293, b)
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
	ds = 29282
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	gJ = m.G34
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, dr+56032, b+16)
	a = m.M
	R = h
	S = u
	T = d
	U = br
	goto e
bD:
	ds = 107829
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[31])))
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
	ek = 107829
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
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hm
	bL = 0
	hn = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[33])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[34])))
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
	e2 = 107829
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
	gJ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 18818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 107829
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+107209, b+16)
	a = m.M
b:
	eV = m.G1
	Fn3396(m, eV+18795, 198, eV+2957)
	a = m.M
	an = 0
h:
	m.G0 = b + 96
	return an
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[36])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[37])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[38])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[39])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[40])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[36])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[37])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[41])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[42])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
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
	Fn3396(m, c9+18795, P, c9+2957)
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
	eZ = Fn3498(m, l3, l1+l2<<2, b+72, b+68, l2, aW, eY+18818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 18818
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 107829
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+107209, b+48)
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
	Fn3396(m, eQ+18795, ak, eQ+2957)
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
	gd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[36])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 98527
	gi = m.G43
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dW+10711, b)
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
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+14230)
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
	m.Env.PyErr_SetString(m, gc, ga+53462)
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[46])))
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
	fW = m.Env.Py_EnterRecursiveCall(m, fV+14230)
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
	m.Env.PyErr_SetString(m, f0, fY+53462)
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
	dX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[47])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	b9 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[49])))
	A = Fn4651(m, fI, b, 1)
	a = m.M
	if A == b9 {
		goto g
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[48])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[50])))
	if fM == cc {
		goto ah
	}
	cd = 133
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[51])))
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
	Fn4659(m, fs+78235, aG, fs+1823)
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
	Fn4659(m, cA+78235, aI, cA+1823)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[52])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[48])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[54])))
	B = Fn4651(m, gd, b, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[53])))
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
	Fn4659(m, aR+78235, 143, aR+1823)
	a = m.M
	Fn4920(m, aL, b+16, b+12, b+8)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[55])))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[57])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[58])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[55])))
	bM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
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
	Fn4659(m, a4+78235, F, a4+1823)
	a = m.M
	Fn4920(m, aK, b+8, b+12, b+16)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[55])))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[57])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[55])))
	bY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[59])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[55])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[59])))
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
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, gQ, c, b, gR, gS, cN, gT, gU, gV, gW, cO, b3, gX, cP, gY int32
	var gZ, g, cQ, g0, g1, cR, cS, cT, bC, g2, cU, cV, g3, b4, bD, bE int32
	var bF, cW, cX, b5, g4, g5, cY, bG, cZ, g6, g7, g8, g9, c0, c1, c2 int32
	var c3, c4, ha, hb, v, aN, ai, C, aj, hc, hd, c5, he, b6, c6, b7 int32
	var c7, c8, b8, b9, c9, da, hf, hg, hh, ak, db, dc, dd, hi, ca, hj int32
	var aO, de, df, hk, hl, hm, dg, i, hn, dh, cb, ho, di, hp, hq, H int32
	var dj, dk, dl, hr, dm, cc, hs, dn, ht, hu, al, hv, hw, cd, ce, do int32
	var dp, dq, dr, am, ds, dt, aP, du, e, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, hx, hy, dE, dF, dG, dH, dI, bH, bI, hz, dJ, hA, cf, bJ int32
	var bK, bL, dK, aQ, aR, aS, aT, dL, dM, dN, d, dO, dP, an, cg, D int32
	var I, bM, w, J, hB, hC, dQ, hD, ch, dR, ci, dS, cj, dT, ck, dU int32
	var dV, hE, hF, hG, dW, dX, dY, dZ, hH, d0, E, bN, d1, d2, d3, hI int32
	var cl, hJ, aU, d4, d5, hK, hL, hM, d6, K, d7, hN, d8, d9, ea, hO int32
	var eb, cm, hP, ec, hQ, hR, x, hS, ed, hT, ee, hU, hV, f, ef, eg int32
	var eh, hW, hX, ei, ej, ek, bO, hY, el, cn, hZ, co, em, en, eo, ep int32
	var eq, h0, cp, h1, aV, er, es, h2, h3, h4, et, j, eu, h5, cq, h6 int32
	var aW, ev, ew, h7, h8, h9, ex, r, ey, ia, cr, ib, aX, ez, eA, ic int32
	var id, ie, eB, y, ig, ih, ii, ij, ik, il, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, im, eO, cs, in, eP, io, ip, h, iq, eQ int32
	var ir, eR, is, it, ao, eS, eT, eU, eV, eW, ct, eX, eY, bP, eZ, e0 int32
	var F, bQ, G, iu, iv, e1, iw, cu, e2, cv, e3, cw, e4, cx, e5, e6 int32
	var ix, iy, iz, z, L, ap, e7, e8, iA, e9, cy, iB, fa, iC, iD, k int32
	var cz, fb, bR, iE, iF, aY, fc, cA, fd, fe, ff, fg, fh, fi, cB, fj int32
	var fk, fl, fm, fn, fo, bS, fp, fq, aZ, a0, a1, fr, fs, aq, ft, fu int32
	var fv, iG, fw, iH, iI, A, iJ, fx, cC, iK, fy, iL, iM, B, iN, fz int32
	var iO, fA, iP, iQ, N, fB, fC, fD, iR, iS, cD, cE, fE, fF, fG, fH int32
	var ar, fI, bT, fJ, iT, iU, O, fK, fL, fM, fN, fO, fP, fQ, fR, l int32
	var n, o, fS, a2, a3, a4, a5, cF, fT, as, fU, fV, bU, fW, fX, fY int32
	var iV, cG, iW, a6, fZ, f0, iX, iY, iZ, f1, s, i0, f2, cH, i1, f3 int32
	var i2, i3, P, cI, bV, bW, bX, f4, i4, i5, cJ, cK, f5, f6, f7, f8 int32
	var f9, Q, at, ga, i6, i7, R, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, cL, bY, gl, gm, gn, gp, gq, gr, gs, gt, a7, a8, a9, ba, bb int32
	var gu, gv, gw, gx, gy, gz, gA, bc, bd, be, bf, bg, bh, bi, cM, gB int32
	var gC, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, gD, gE, S, T, U, V, W, X, Y, Z, aa int32
	var gF, gG, aE, aF, aG, aH, aI, aJ, aK, aL, bt, bu, bv, bw, bx, by int32
	var bz, bA, gH, gI, ab, ac, ad, ae, af, ag, ah, gJ, gK, gL, gM, gN int32
	var gO, p, t, q, u, i8, gP, bB, bZ, b0, i9, b1, b2 int32
	aM = 0
	gQ = m.G0
	c = gQ - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gR {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	default:
		b1 = c
		b2 = aM
	}
s:
	m.G0 = b1 + 16
	return b2
t:
	i9 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b0
	b2 = i9
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(bB)+56)) = -1
	Fn6268(m, bB)
	a = m.M
	b0 = bZ
	goto t
b:
	i8 = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if i8 == 0 {
		bB = p
		bZ = q
		goto h
	}
	Fn6696(m, 0)
	a = m.M
	gP = m.G1
	Fn6255(m, gP+16285, u, gP+2714)
	a = m.M
	bB = p
	bZ = q
	goto h
i:
	if ag == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if af == 0 {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gN {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gO
	if gO != 0 {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	p = ab
	t = ac
	q = ad
	u = ae
	goto b
w:
	gH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gH {
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		ag = bz
		ah = bA
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gI
	if gI != 0 {
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		ag = bz
		ah = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
	ag = bz
	ah = bA
	goto i
c:
	if aJ == 0 {
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		ag = aK
		ah = aL
		goto i
	}
	bt = aE
	bu = aF
	bv = aG
	bw = aH
	bx = aI
	by = aJ
	bz = aK
	bA = aL
	goto w
j:
	if X == 0 {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gF {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gG
	if gG != 0 {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aE = S
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = Y
	aK = Z
	aL = aa
	goto c
k:
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		S = au
		T = av
		U = aw
		V = ax
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		goto j
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		S = au
		T = av
		U = aw
		V = ax
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	S = au
	T = av
	U = aw
	V = ax
	W = az
	X = aA
	Y = aB
	Z = aC
	aa = aD
	goto j
l:
	if bn == 0 {
		S = bj
		T = bk
		U = bl
		V = bm
		W = bo
		X = bp
		Y = bq
		Z = br
		aa = bs
		goto j
	}
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
	az = bo
	aA = bp
	aB = bq
	aC = br
	aD = bs
	goto k
x:
	cM = 0
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		bj = l0
		bk = l1
		bl = c
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = cM
		bs = bi
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		bj = l0
		bk = l1
		bl = c
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = cM
		bs = bi
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bj = l0
	bk = l1
	bl = c
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = cM
	bs = bi
	goto l
G:
	gA = 0
	bc = gv
	bd = gw
	be = gx
	bf = gA
	bg = gy
	bh = gz
	bi = gA
	goto x
d:
	gu = 0
	bj = l0
	bk = l1
	bl = c
	bm = a7
	bn = a8
	bo = gu
	bp = a9
	bq = ba
	br = bb
	bs = gu
	goto l
H:
	gt = 0
	a7 = gq
	a8 = gr
	a9 = gs
	ba = gt
	bb = gt
	goto d
I:
	gq = gn
	gr = gp
	gs = 0
	goto H
J:
	gn = 2979
	gp = as
	goto I
aS:
	i4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i5 = m.G32
	if i4 == i5 {
		goto aT
	}
	f9 = c + 4
	Q = 0
	at = s
	ga = -2147483648
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i6
	i7 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[60])))
	if R == 0 {
		a7 = cI
		a8 = as
		a9 = Q
		ba = at
		bb = P
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gb + 1
aV:
	gc = m.Env.PyObject_Vectorcall(m, at, f9, ga, R)
	a = m.M
	if Q == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gf {
		goto K
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gg
	if gg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	gh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gh {
		goto L
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gi
	if gi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	gj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if gc != 0 {
		goto aW
	}
	cL = 0
	a7 = cI
	a8 = as
	a9 = cL
	ba = cL
	bb = cL
	goto d
m:
	f4 = 0
	a7 = bV
	a8 = bW
	a9 = f4
	ba = bX
	bb = f4
	goto d
N:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	if bU == 0 {
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fW {
		goto z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fX
	if fX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	fY = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[61])))
	cG = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[62])))
	iW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, iV, cG, iW)
	a = m.M
	if a6 == 0 {
		goto aX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fZ {
		s = a6
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fZ + 1
	s = a6
O:
	i0 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[63])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if f3 == 0 {
		goto aY
	}
	i2 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cH, f2)
	a = m.M
	P = i2
aZ:
	cI = 2979
	if P != 0 {
		goto aS
	}
	bV = cI
	bW = as
	bX = s
	goto m
e:
	cF = 0
	au = l0
	av = l1
	aw = c
	ax = a2
	ay = a3
	az = a4
	aA = cF
	aB = a5
	aC = cF
	aD = cF
	goto k
a:
	fS = 0
	aE = l0
	aF = l1
	aG = c
	aH = l
	aI = fS
	aJ = n
	aK = o
	aL = fS
	goto c
P:
	cg = dL
	D = dM
	I = dN
	bM = dO
	w = dP
Q:
	switch cg {
	case 0:
		goto a0
	default:
	}
	if bM != 0 {
		goto a1
	}
	F = D
	bQ = I
	G = w
a2:
	iu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iv = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if iu != iv {
		goto a3
	}
	if e1 <= G {
		z = F
		L = bQ
		ap = G
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(iw+G<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if e2 < 1073741824 {
		cw = cu
		e4 = e2
		goto R
	}
	cx = cu
S:
	fs = cx
	aq = F
	ft = bQ
	fu = 0
	fv = G + 1
a4:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fs
	Fn6160(m, iG)
	a = m.M
	fw = 2983
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[62])))
	A = Fn6228(m, iI)
	a = m.M
	if A == 0 {
		bV = fw
		bW = aq
		bX = d
		goto m
	}
	iJ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[64])))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fy == 0 {
		goto a5
	}
	iL = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, cC, fx)
	a = m.M
	B = iL
a6:
	if B != 0 {
		goto a7
	}
	fB = 0
a8:
	bc = A
	bd = 2984
	be = aq
	bf = 0
	bg = fB
	bh = d
	bi = 0
	goto x
f:
	dL = 0
	dM = aQ
	dN = aR
	d = aS
	dO = aM
	dP = aM
	an = aT
	goto P
o:
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	dd = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[61])))
	ca = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	hj = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hi, ca, hj)
	a = m.M
	if aO == 0 {
		goto a9
	}
	de = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < de {
		i = aO
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = de + 1
	i = aO
U:
	hn = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[66])))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if di == 0 {
		goto ba
	}
	hp = m.T0[di].(func(*base.Module, int32, int32) int32)(m, cb, dh)
	a = m.M
	H = hp
bb:
	dj = 0
	dk = 2980
	if H != 0 {
		goto bc
	}
	dl = 0
	bt = l0
	bu = l1
	bv = c
	bw = dk
	bx = dj
	by = i
	bz = dl
	bA = dl
	goto w
bd:
	c9 = m.T0[ai].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if c9 != 0 {
		fT = c9
		as = v
		fU = aN
		fV = ai
		goto N
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		ak = v
		goto o
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn6292(m, da, hg)
	a = m.M
	if hh != 0 {
		goto be
	}
	gn = 2978
	gp = v
	goto I
V:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if hc != hd {
		goto bf
	}
	if c5 <= aj {
		ak = C
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(he+aj<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if c6 < 1073741824 {
		c8 = c6
		b8 = b6
		goto W
	}
	b9 = b6
X:
	fT = b9
	as = C
	fU = aj + 1
	fV = 0
	goto N
p:
	if ai != 0 {
		goto bd
	}
	C = v
	aj = aN
	goto V
Y:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = aM
	aR = hb
	aS = c4
	aT = ha
	goto f
bg:
	dL = 1
	dM = cY
	dN = g9
	d = cZ
	dO = g6
	dP = g7
	an = g8
	goto P
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c3
	if l2 != 0 {
		c4 = c2
		goto Y
	}
	l = 2988
	n = c2
	o = c3
	goto a
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if l2 != 0 {
		c4 = c0
		goto Y
	}
	l = 2986
	n = c0
	o = c1
	goto a
aP:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	if l2 == bG {
		goto bh
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto bg
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	if l2 == b5 {
		goto bi
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = cX
	aN = g5
	ai = g4
	goto p
aN:
	gS = m.G5
	if l2 == gS {
		goto bj
	}
	cN = 2977
	if l2 == 0 {
		p = l0
		t = l1
		q = c
		u = cN
		goto b
	}
	gT = m.G1
	gU = m.G16
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+38944)
	a = m.M
	p = l0
	t = l1
	q = c
	u = cN
	goto b
bj:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[67])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto bk
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b3, cO)
	a = m.M
	g = gY
bl:
	if g != 0 {
		goto bm
	}
	p = l0
	t = l1
	q = c
	u = 2978
	goto b
bk:
	gZ = m.Env.PyObject_GetAttr(m, b3, cO)
	a = m.M
	g = gZ
	goto bl
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g0 = m.G11
	if cQ == g0 {
		goto bn
	}
	g1 = m.G13
	if cQ != g1 {
		goto bo
	}
bn:
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if cR <= 1073741823 {
		goto bp
	}
	C = g
	aj = 0
	goto V
Z:
	if 1073741823 < b4 {
		v = bD
		aN = bE
		ai = bF
		goto p
	}
	cW = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		v = bD
		aN = bE
		ai = bF
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = bD
	aN = bE
	ai = bF
	goto p
bo:
	bC = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bC != 0 {
		goto bq
	}
	cV = 0
br:
	gv = g
	gw = 2978
	gx = cV
	gy = 0
	gz = 0
	goto G
bp:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	cT = 0
	b4 = cS
	bD = g
	bE = cT
	bF = cT
	goto Z
bs:
	g3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = g3
	bD = bC
	bE = -1
	bF = cU
	goto Z
bq:
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if cU != 0 {
		goto bs
	}
	cV = bC
	goto br
bi:
	gq = 2979
	gr = cX
	gs = b5
	goto H
bh:
	a7 = 2983
	a8 = cY
	a9 = bG
	ba = cZ
	bb = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b8))) = c8 + 1
	b9 = b8
	goto X
bf:
	if c5 <= aj {
		ak = C
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C+aj<<2+16)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c7 {
		b9 = b7
		goto X
	}
	c8 = c7
	b8 = b7
	goto W
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	ak = v
	goto o
a9:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto aa
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, df, hl)
	a = m.M
	if hm != 0 {
		goto bt
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
aa:
	dg = Fn6258(m, ca)
	a = m.M
	if dg != 0 {
		i = dg
		goto U
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ba:
	hq = m.Env.PyObject_GetAttr(m, cb, dh)
	a = m.M
	H = hq
	goto bb
bc:
	hr = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[68])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dn == 0 {
		goto bu
	}
	ht = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, cc, dm)
	a = m.M
	al = ht
bv:
	if al != 0 {
		goto bw
	}
	bt = l0
	bu = l1
	bv = c
	bw = dk
	bx = dj
	by = i
	bz = 0
	bA = H
	goto w
bu:
	hu = m.Env.PyObject_GetAttr(m, cc, dm)
	a = m.M
	al = hu
	goto bv
bw:
	hv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hw = m.G32
	if hv == hw {
		goto bx
	}
	am = 0
	ds = c + 4
	dt = -2147483646
	aP = i
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	du = 0
	e = Fn6235(m, aP, ds, dt, du)
	a = m.M
	if am == du {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ad:
	if e != 0 {
		goto bz
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < do {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = do + 1
bA:
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dp {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dp + 1
bB:
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	am = ce
	ds = c
	dt = 3
	aP = cd
	goto by
bz:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hx = m.G11
	if dD == hx {
		goto bC
	}
	hy = m.G13
	if dD != hy {
		goto bD
	}
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if dE <= 1073741823 {
		goto bE
	}
	aQ = e
	aR = 0
	aS = e
	aT = 0
	goto f
af:
	if 1073741823 < cf {
		aQ = e
		aR = bJ
		aS = bK
		aT = bL
		goto f
	}
	dK = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		aQ = e
		aR = bJ
		aS = bK
		aT = bL
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = e
	aR = bJ
	aS = bK
	aT = bL
	goto f
bD:
	dH = 0
	dI = 2980
	bH = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if bH != 0 {
		goto bF
	}
	bI = 0
	au = l0
	av = l1
	aw = c
	ax = dI
	ay = e
	az = dH
	aA = bI
	aB = bI
	aC = bI
	aD = bI
	goto k
bE:
	dF = dE + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	dG = 0
	cf = dF
	bJ = dG
	bK = e
	bL = dG
	goto af
bF:
	hz = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hz)+112))
	if dJ == 0 {
		a2 = dI
		a3 = e
		a4 = dH
		a5 = bH
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = hA
	bJ = -1
	bK = bH
	bL = dJ
	goto af
ag:
	l = 2981
	n = d
	o = 0
	goto a
g:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fr
	cg = fr
	D = aZ
	I = a0
	w = a1
	goto Q
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bS == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b0 = c
	goto t
ah:
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	aZ = fm
	a0 = fn
	a1 = fo
	goto g
n:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iA = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[69])))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if fa == 0 {
		goto bH
	}
	iC = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, cy, e9)
	a = m.M
	k = iC
bI:
	cz = 2986
	if k != 0 {
		goto bJ
	}
	l = cz
	n = d
	o = 0
	goto a
a1:
	e5 = m.T0[bM].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if e5 != 0 {
		fs = e5
		aq = D
		ft = I
		fu = bM
		fv = w
		goto a4
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		z = D
		L = I
		ap = w
		goto n
	}
	ix = m.G15
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = Fn6292(m, e6, iy)
	a = m.M
	if iz != 0 {
		goto bK
	}
	bV = 2982
	bW = D
	bX = d
	goto m
a0:
	J = I
bL:
	if an != 0 {
		goto bM
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G11
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hB != hC {
		goto bN
	}
	if dQ <= J {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(hD+J<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dR < 1073741824 {
		cj = ch
		dT = dR
		goto aj
	}
	ck = ch
ak:
	d0 = ck
	E = J + 1
bO:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	if bN == 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	d3 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[61])))
	cl = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[70])))
	hJ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, hI, cl, hJ)
	a = m.M
	if aU == 0 {
		goto bP
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d4 {
		K = aU
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4 + 1
	K = aU
al:
	d7 = 0
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d8 = m.Env.PyObject_IsInstance(m, hN, K)
	a = m.M
	if d8 != -1 {
		goto bQ
	}
	a2 = 2981
	a3 = K
	a4 = d7
	a5 = d
	goto e
am:
	l = 2987
	n = d
	o = 0
	goto a
an:
	a2 = 2987
	a3 = j
	a4 = d7
	a5 = d
	goto e
ao:
	gv = r
	gw = 2987
	gx = j
	gy = 0
	gz = d
	goto G
r:
	im = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[71])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	in = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if eP == 0 {
		goto bR
	}
	io = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, cs, eO)
	a = m.M
	h = io
bS:
	if h == 0 {
		goto ap
	}
	iq = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[67])))
	ir = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if eR == 0 {
		goto bT
	}
	is = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, h, eQ)
	a = m.M
	ao = is
bU:
	if ao != 0 {
		goto bV
	}
	a2 = 2988
	a3 = h
	a4 = 0
	a5 = d
	goto e
bW:
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto aq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eK {
		goto ar
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eL
	if eL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto r
q:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		bB = l0
		bZ = c
		goto h
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = dZ + 1
	bB = l0
	bZ = c
	goto h
bM:
	dU = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dU != 0 {
		d0 = dU
		E = J
		goto bO
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto q
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn6292(m, dV, hF)
	a = m.M
	if hG != 0 {
		goto bX
	}
	l = 2980
	n = d
	o = 0
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dT + 1
	ck = cj
	goto ak
bN:
	if dQ <= J {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	dS = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dS {
		ck = ci
		goto ak
	}
	cj = ci
	dT = dS
	goto aj
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bP:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bY
	}
	hK = m.G20
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, d5, hL)
	a = m.M
	if hM == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	d6 = Fn6258(m, cl)
	a = m.M
	if d6 == 0 {
		goto ag
	}
	K = d6
	goto al
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	if d8 == 0 {
		goto bZ
	}
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[64])))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto b0
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, cm, eb)
	a = m.M
	x = hQ
b1:
	if x != 0 {
		goto b2
	}
	l = 2982
	n = d
	o = 0
	goto a
bZ:
	eq = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[61])))
	cp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[72])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cp, h1)
	a = m.M
	if aV == 0 {
		goto b3
	}
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		j = aV
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = er + 1
	j = aV
au:
	eu = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[61])))
	cq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[73])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, h5, cq, h6)
	a = m.M
	if aW == 0 {
		goto b4
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		r = aW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev + 1
	r = aW
av:
	ey = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[61])))
	cr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[74])))
	ib = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cr, ib)
	a = m.M
	if aX == 0 {
		goto b5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ez {
		y = aX
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez + 1
	y = aX
aw:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ih = m.Env.PyObject_IsInstance(m, ig, j)
	a = m.M
	if ih != 0 {
		goto ax
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ij = m.Env.PyObject_IsInstance(m, ii, r)
	a = m.M
	if ij != 0 {
		goto ax
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = m.Env.PyObject_IsInstance(m, ik, y)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aA
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	if il == 0 {
		J = E
		goto bL
	}
	goto r
b0:
	hR = m.Env.PyObject_GetAttr(m, cm, eb)
	a = m.M
	x = hR
	goto b1
b2:
	hS = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[67])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if ee == 0 {
		goto b6
	}
	hU = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, x, ed)
	a = m.M
	f = hU
b7:
	if f != 0 {
		goto b8
	}
	a2 = 2982
	a3 = x
	a4 = 0
	a5 = d
	goto e
b6:
	hV = m.Env.PyObject_GetAttr(m, x, ed)
	a = m.M
	f = hV
	goto b7
b8:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aB
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hW = m.G11
	if eh == hW {
		goto b9
	}
	hX = m.G13
	if eh != hX {
		goto ca
	}
b9:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if ei <= 1073741823 {
		goto cb
	}
	F = f
	bQ = E
	G = 0
	goto a2
aC:
	if 1073741823 < co {
		goto aD
	}
	ep = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	cg = 1
	D = em
	I = E
	bM = en
	w = eo
	goto Q
ca:
	bO = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if bO != 0 {
		goto cc
	}
	l = 2982
	n = d
	o = f
	goto a
cb:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	ek = 0
	co = ej
	em = f
	en = ek
	eo = ek
	goto aC
cc:
	hY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	if el == 0 {
		cn = 0
		au = l0
		av = l1
		aw = c
		ax = 2982
		ay = bO
		az = cn
		aA = cn
		aB = d
		aC = f
		aD = cn
		goto k
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)))
	co = hZ
	em = bO
	en = el
	eo = -1
	goto aC
b3:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cd
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, es, h3)
	a = m.M
	if h4 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	et = Fn6258(m, cp)
	a = m.M
	if et == 0 {
		goto am
	}
	j = et
	goto au
b4:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto ce
	}
	h7 = m.G20
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, ew, h8)
	a = m.M
	if h9 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ex = Fn6258(m, cq)
	a = m.M
	if ex == 0 {
		goto an
	}
	r = ex
	goto av
b5:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cf
	}
	ic = m.G20
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eA, id)
	a = m.M
	if ie == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eB = Fn6258(m, cr)
	a = m.M
	if eB == 0 {
		goto ao
	}
	y = eB
	goto aw
ax:
	goto bW
bR:
	ip = m.Env.PyObject_GetAttr(m, cs, eO)
	a = m.M
	h = ip
	goto bS
ap:
	l = 2988
	n = d
	o = 0
	goto a
bT:
	it = m.Env.PyObject_GetAttr(m, h, eQ)
	a = m.M
	ao = it
	goto bU
bV:
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eS {
		goto aE
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eT
	if eT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	eU = Fn6866(m, l0, ao, c+12)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	if eU == 1 {
		goto cg
	}
	if eU != 0 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eX {
		aZ = h
		a0 = E
		a1 = w
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = eY
	if eY == 0 {
		fl = ct
		fm = h
		fn = E
		fo = w
		goto ah
	}
	aZ = h
	a0 = E
	a1 = w
	goto g
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b0 = c
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(cw))) = e4 + 1
	cx = cw
	goto S
a3:
	if e1 <= G {
		z = F
		L = bQ
		ap = G
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F+G<<2+16)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e3 {
		cx = cv
		goto S
	}
	cw = cv
	e4 = e3
	goto R
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	z = D
	L = I
	ap = w
	goto n
bH:
	iD = m.Env.PyObject_GetAttr(m, cy, e9)
	a = m.M
	k = iD
	goto bI
bJ:
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fb + 1
ch:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aY = m.Env.PyObject_VectorcallMethod(m, iF, c, int32(-2147483647), bR)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fc {
		goto E
	}
	cA = fc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		fe = cA
		goto ci
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd
ci:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if aY == 0 {
		l = cz
		n = d
		o = bR
		goto a
	}
	fg = Fn6866(m, l0, aY, c+12)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fh {
		goto aG
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fi
	if fi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aG:
	if fg == 1 {
		goto bG
	}
	if fg != 0 {
		l = cz
		n = d
		o = bR
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fj {
		aZ = z
		a0 = L
		a1 = ap
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fk
	if fk != 0 {
		aZ = z
		a0 = L
		a1 = ap
		goto g
	}
	fl = cB
	fm = z
	fn = L
	fo = ap
	goto ah
a5:
	iM = m.Env.PyObject_GetAttr(m, cC, fx)
	a = m.M
	B = iM
	goto a6
cj:
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto aH
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	if fD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	iR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iS = m.G32
	if iR == iS {
		goto ck
	}
	ar = A
	fI = c + 4
	bT = 0
	fJ = -2147483648
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	iT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iT
	iU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[60])))
	if O == 0 {
		goto cm
	}
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fK + 1
cn:
	fL = m.Env.PyObject_Vectorcall(m, ar, fI, fJ, O)
	a = m.M
	Fn6160(m, bT)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fM {
		goto aI
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fN
	if fN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	if fL == 0 {
		bV = fw
		bW = aq
		bX = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	b1 = c
	b2 = fL
	goto s
a7:
	iN = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[63])))
	iO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if fA == 0 {
		goto co
	}
	iP = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, B, fz)
	a = m.M
	N = iP
cp:
	if N != 0 {
		goto cj
	}
	fB = B
	goto a8
co:
	iQ = m.Env.PyObject_GetAttr(m, B, fz)
	a = m.M
	N = iQ
	goto cp
ck:
	cD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fE + 1
cq:
	fF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fF + 1
cr:
	fG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	ar = cD
	fI = c
	bT = cE
	fJ = 1
	goto cl
cm:
	bc = ar
	bd = 2983
	be = aq
	bf = N
	bg = 0
	bh = d
	bi = bT
	goto x
aX:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cs
	}
	iX = m.G20
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, f0, iY)
	a = m.M
	if iZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	f1 = Fn6258(m, cG)
	a = m.M
	if f1 == 0 {
		goto J
	}
	s = f1
	goto O
aY:
	i3 = m.Env.PyObject_GetAttr(m, cH, f2)
	a = m.M
	P = i3
	goto aZ
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < f5 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = f5 + 1
ct:
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < f6 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f6 + 1
cu:
	f7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	f9 = c
	Q = cK
	at = cJ
	ga = 1
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fU
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gl {
		goto F
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gm
	if gm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b1 = c
	b2 = gc
	goto s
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
	gc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	h4 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 49958
	gr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aN
	}
	cx = W + 7868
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
	cz = W + 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, W+107209, b)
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
	Fn6255(m, cC+49932, 3016, cC+2714)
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
	Fn6255(m, cD+49932, 3019, cD+2714)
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
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[66])))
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
	ge = Fn6687(m, l3, l1+l2<<2, b+64, bu, b+56, l2, br, gd+49958, bu)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 49958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 107829
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, av+107209, b+32)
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
	cx = W + 8549
	goto aO
aP:
	cy = 1
	goto aQ
aR:
	cz = W + 107829
	goto aS
aT:
	gw = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[78])))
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
	Fn6255(m, fN+49932, bl, fN+2714)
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
	Fn6255(m, fK+49932, fJ, fK+2714)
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
	dI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[79])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[80])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[81])))
	cN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cN {
		aA = bz
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cN + 1
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[81])))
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
	de = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[78])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[82])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[83])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[79])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[61])))
	bW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[84])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[61])))
	bX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[70])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[69])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[85])))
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
func Fn8614(m *base.Module) int32 {
	a := m.M
	var bf, b, ai, c, L, bg, bh, bi, bj, aj, N, bk, bl, bm, bn, ak int32
	var z, bo, bp, bq, br, bs, al, A, bt, bu, bv, bw, bx, am, p, by int32
	var bz, bA, bB, bC, bD, bE, bF, an, l, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ao, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ap int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, B int32
	var cd, ce, cf, cg, ch, ar, C, ci, cj, ck, cl, cm, as, u, cn, co int32
	var cp, cq, cr, cs, at, s, ct, cu, cv, cw, cx, cy, cz, au, O, cA int32
	var cB, cC, cD, av, P, cE, cF, cG, cH, aw, f, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, Q, cW, cX, cY, cZ, ay int32
	var R, c0, c1, c2, c3, az, S, c4, c5, c6, c7, aA, T, c8, c9, da int32
	var db, aB, e, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, aC, d, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, af, d1, d2, d3, aD, v, d4, d5 int32
	var d6, d7, d8, d9, aE, q, ea, eb, ec, aF, aG, ed, ee, ef, aH, h int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, aI, i, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aJ, n, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, aK, j, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, aL, D, e0, e1, e2, e3, e4, aM, r, e5, e6, e7 int32
	var e8, e9, fa, fb, aN, w, fc, fd, fe, ff, fg, aO, t, fh, fi, fj int32
	var fk, fl, fm, fn, aP, x, fo, fp, fq, fr, fs, ft, aQ, U, fu, fv int32
	var fw, fx, aR, V, fy, fz, fA, fB, aS, W, fC, fD, fE, fF, aT, E int32
	var fG, fH, fI, fJ, fK, aU, X, fL, fM, fN, fO, aV, Y, fP, fQ, fR int32
	var fS, aW, Z, fT, fU, fV, fW, aX, o, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, aY, aa, f6, f7, f8, f9, aZ, F, ga, gb, gc, gd, ge, a0 int32
	var y, gf, gg, gh, gi, gj, gk, a1, G, gl, gm, gn, gp, gq, a2, H int32
	var gr, gs, gt, gu, gv, a3, I, gw, gx, gy, gz, gA, a4, J, gB, gC int32
	var gD, gE, gF, a5, ab, gG, gH, gI, gJ, a6, ac, gK, gL, gM, gN, a7 int32
	var ad, gO, gP, gQ, gR, a8, K, gS, gT, gU, gV, gW, a9, ba, bb, ag int32
	var bc, ah, bd, be, ae int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ int64
	bf = m.G0
	b = bf - 576
	m.G0 = b
	ai = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = ai
		goto b
	}
	L = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	gX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gX
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	aj = Fn8639(m, b+408, b+416, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91]))) = aj
	if aj == 0 {
		goto a
	}
	N = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	bl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	ak = Fn8639(m, b+400, b+416, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	gZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	al = Fn8639(m, b+392, b+416, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bu
	g0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	am = Fn8639(m, b+384, b+416, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bC
	g1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	an = Fn8639(m, b+376, b+416, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = an
	if an == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	g2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	ao = Fn8639(m, b+368, b+416, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))) = ao
	if ao == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g3
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g4
	ap = Fn8639(m, b+360, b+416, bZ, bY, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b9
	g5 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g5
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	aq = Fn8639(m, b+352, b+416, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ce
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g6
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	ar = Fn8639(m, b+344, b+416, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	as = Fn8639(m, b+336, b+416, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cp
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g8
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	at = Fn8639(m, b+328, b+416, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g9
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	au = Fn8639(m, b+320, b+416, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cA
	ha = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	av = Fn8639(m, b+312, b+416, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[168]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hb
	cF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	aw = Fn8639(m, b+304, b+416, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cS
	hc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hc
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	ax = Fn8639(m, b+296, b+416, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = ax
	if ax == 0 {
		goto a
	}
	Q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cW
	hd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hd
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	ay = Fn8639(m, b+288, b+416, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c0
	he = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	az = Fn8639(m, b+280, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	hf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	aA = Fn8639(m, b+272, b+416, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192]))) = aA
	if aA == 0 {
		goto a
	}
	T = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c8
	hg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hg
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[194])))
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195])))
	aB = Fn8639(m, b+264, b+416, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dp
	hh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	aC = Fn8639(m, b+256, b+416, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = af
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hi
	aD = Fn8639(m, b+248, b+416, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))) = aD
	if aD == 0 {
		goto a
	}
	v = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = d6
	hj = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	aE = Fn8639(m, b+240, b+416, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238]))) = aE
	if aE == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aG
	hk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	aH = Fn8639(m, b+232, b+416, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	hl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	aI = Fn8639(m, b+224, b+416, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256]))) = aI
	if aI == 0 {
		goto a
	}
	i = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eC
	hm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	aJ = Fn8639(m, b+216, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	hn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hn
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	ho = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	aK = Fn8639(m, b+208, b+416, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eU
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hp
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eW
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	aL = Fn8639(m, b+200, b+416, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268]))) = aL
	if aL == 0 {
		goto a
	}
	D = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e1
	hr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	aM = Fn8639(m, b+192, b+416, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	hs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e8
	ht = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	fa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	fb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	aN = Fn8639(m, b+184, b+416, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	hu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[281])))
	aO = Fn8639(m, b+176, b+416, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fk
	hw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	aP = Fn8639(m, b+168, b+416, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fq
	hx = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	aQ = Fn8639(m, b+160, b+416, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292]))) = aQ
	if aQ == 0 {
		goto a
	}
	U = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	hy = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hy
	fv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	fw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294])))
	fx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[295])))
	aR = Fn8639(m, b+152, b+416, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[296]))) = aR
	if aR == 0 {
		goto a
	}
	V = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fy
	hz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	fz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[298])))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[299])))
	aS = Fn8639(m, b+144, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[300]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	hA = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	fD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	fE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[302])))
	fF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[303])))
	aT = Fn8639(m, b+136, b+416, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[304]))) = aT
	if aT == 0 {
		goto a
	}
	E = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	hB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[307])))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308])))
	aU = Fn8639(m, b+128, b+416, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[309]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fL
	hC = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hC
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[311])))
	fO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[312])))
	aV = Fn8639(m, b+120, b+416, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[313]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fP
	hD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[316])))
	aW = Fn8639(m, b+112, b+416, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fT
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[319])))
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[320])))
	aX = Fn8639(m, b+104, b+416, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[321]))) = aX
	if aX == 0 {
		goto a
	}
	o = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f2
	hF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[327])))
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	aY = Fn8639(m, b+96, b+416, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f6
	hG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[332])))
	aZ = Fn8639(m, b+88, b+416, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333]))) = aZ
	if aZ == 0 {
		goto a
	}
	F = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gb
	hH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hH
	gc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[335])))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[336])))
	a0 = Fn8639(m, b+80, b+416, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[337]))) = a0
	if a0 == 0 {
		goto a
	}
	y = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gh
	hI = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	gi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[341])))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[342])))
	a1 = Fn8639(m, b+72, b+416, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[343]))) = a1
	if a1 == 0 {
		goto a
	}
	G = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gm
	hJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hJ
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[345])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[346])))
	a2 = Fn8639(m, b+64, b+416, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[347]))) = a2
	if a2 == 0 {
		goto a
	}
	H = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gs
	hK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	gt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[349])))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[346])))
	a3 = Fn8639(m, b+56, b+416, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[350]))) = a3
	if a3 == 0 {
		goto a
	}
	I = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gx
	hL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hL
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[352])))
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[346])))
	a4 = Fn8639(m, b+48, b+416, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[353]))) = a4
	if a4 == 0 {
		goto a
	}
	J = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gC
	hM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	gE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[355])))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	a5 = Fn8639(m, b+40, b+416, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[356]))) = a5
	if a5 == 0 {
		goto a
	}
	ab = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gG
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[88])))
	gI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[358])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[359])))
	a6 = Fn8639(m, b+32, b+416, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[360]))) = a6
	if a6 == 0 {
		goto a
	}
	ac = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gK
	hO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[362])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[363])))
	a7 = Fn8639(m, b+24, b+416, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[364]))) = a7
	if a7 == 0 {
		goto a
	}
	ad = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gO
	hP = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hP
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[366])))
	gR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[367])))
	a8 = Fn8639(m, b+16, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[368]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gT
	hQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	gU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[367])))
	a9 = Fn8639(m, b+8, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		ae = 0
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ag = 0
	if bb == ag {
		be = ag
		goto c
	}
	ae = ag
b:
	m.G0 = b + 576
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = be
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		ae = ai
		goto b
	}
	ah = -1
	bd = bc + ah
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		ae = ah
		goto b
	}
	be = ah
	goto c
}
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, bm, dY, ah, bn, aI, bo, aJ, bp, dZ, d0, aK, bq, aL, br int32
	var ai, d1, d2, d3, d4, d5, bs, aM, aN, bt, d6, bu, bv, aO, D, E int32
	var d7, d8, d9, ea, bw, h, i, bx, P, eb, aP, B, ec, by, aQ, bz int32
	var aR, bA, ed, aS, F, G, ee, bB, ef, bC, eg, eh, s, aT, aU, ei int32
	var bD, ej, bE, ek, el, C, bF, bG, bH, bI, bJ, bK, bL, aV, em, bM int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, aj, ey, bN, ez, bO int32
	var eA, eB, f, Q, R, eC, bP, eD, bQ, eE, eF, d, S, eG, bR, eH int32
	var eI, eJ, aW, eK, eL, eM, bS, eN, eO, eP, eQ, bT, eR, T, aX, eS int32
	var bU, aY, bV, bW, bX, bY, U, eT, bZ, aZ, a0, a1, eU, eV, a2, b0 int32
	var eW, a3, eX, eY, eZ, b1, e0, e1, e2, e3, e4, e5, b2, e6, e7, e8 int32
	var b3, e9, ak, a4, al, fa, fb, fc, a5, b4, fd, am, fe, b5, ff, fg int32
	var fh, fi, fj, b6, fk, fl, fm, fn, fo, fp, b7, fq, fr, b8, V, fs int32
	var b9, ca, ft, fu, w, cb, c, cc, cd, ce, cf, fv, fw, fx, fy, cg int32
	var ch, ci, an, cj, fz, ck, fA, cl, fB, fC, g, cm, fD, cn, co, fE int32
	var cp, fF, cq, fG, fH, e, a6, cr, W, fI, cs, fJ, fK, fL, a7, fM int32
	var fN, fO, ct, fP, fQ, fR, fS, cu, fT, X, a8, cv, a9, cw, fU, cx int32
	var cy, cz, Y, fV, cA, ba, bb, bc, fW, fX, bd, cB, fY, be, fZ, f0 int32
	var f1, cC, f2, f3, f4, f5, f6, f7, f8, cD, f9, cE, ga, gb, cF, gc int32
	var gd, cG, ge, gf, gg, gh, gi, gj, cH, gk, gl, gm, gn, gp, gq, bf int32
	var Z, gr, cI, cJ, gs, gt, x, cK, j, ao, cL, cM, cN, cO, cP, gu int32
	var aa, cQ, cR, cS, t, cT, ap, aq, cU, cV, cW, cX, cY, cZ, p, bg int32
	var gv, c0, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, ar, u, c1 int32
	var gH, gI, c2, gJ, gK, c3, c4, c5, c6, c7, H, bh, c8, c9, da, db int32
	var bi, gL, gM, I, dc, dd, de, as, df, dg, at, au, dh, av, aw, di int32
	var l, n, k, o, gN, bj, gO, gP, gQ, gR, dj, bk, gS, dk, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, ax, q, bl, g4, dl, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, ay, v, dm, hg, hh, dn, do int32
	var hi, hj, dp, dq, dr, ds, dt, ab, du, dv, dw, dx, dy, hk, hl, ac int32
	var dz, dA, J, dB, dC, az, y, ad, z, aA, dD, dE, aB, dF, dG, aC int32
	var dH, dI, dJ, dK, dL, dM, dN, A, r, aD, dO, dP, aE, dQ, dR, ae int32
	var aF, hm, hn, ho, aG, dS, dT, aH, dU, dV, dW, af, ag int32
	var hp int64
	var hq, hr, K, L, hs, ht, N, O float64
	_, _ = d3, ho
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	hp = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hp
	if l3 == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto l
	}
	if ah == 0 {
		goto F
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto G
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 59785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 29282
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+107209, b)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	dW = m.G1
	Fn11851(m, dW+59762, 1027, dW+1278)
	a = m.M
	af = 0
	ag = b
n:
	m.G0 = ag + 112
	return af
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dS {
		goto m
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dT
	if dT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 59785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 29282
	hm = m.G16
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, aF+107209, b+32)
	a = m.M
	goto l
aq:
	ae = D + 2
	goto h
ar:
	ae = D + 3
	goto h
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aP = eb
as:
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	if B == 0 {
		goto at
	}
	ec = m.G5
	if B != ec {
		goto au
	}
at:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto as
	}
	aQ = 0
	aS = aQ
	F = aQ
	G = aQ
av:
	ee = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[375])))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bC == 0 {
		goto aw
	}
	eg = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	s = eg
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aT = 1031
	aU = 0
	if s != 0 {
		goto ay
	}
	av = 0
	aw = aT
t:
	di = 0
	l = di
	n = av
	k = aw
	o = di
d:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11810(m, gN)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	Fn11810(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11810(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn11810(m, o)
	a = m.M
	Fn11810(m, l)
	a = m.M
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn12051(m, P, gQ)
	a = m.M
	if gR != 0 {
		goto az
	}
	y = 0
	ad = k
	z = aU
p:
	Fn12045(m, P, F, aS, G)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto u
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto v
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto v
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto w
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto x
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	dN = m.G1
	Fn11851(m, dN+59762, ad, dN+1278)
	a = m.M
	A = 0
	r = b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if aD == 0 {
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dP
	if dP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aE == 0 {
		af = A
		ag = r
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dQ {
		af = A
		ag = r
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dR
	if dR != 0 {
		af = A
		ag = r
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = A
	ag = r
	goto n
H:
	bs = (2 - l2) & 3
	if bs == 0 {
		aO = l2
		goto aA
	}
	aM = l2
	aN = b + 56 + l2<<2
	bt = bs
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d6 == 0 {
		ae = aM
		goto h
	}
	bu = aM + 1
	bv = bt + -1
	if bv != 0 {
		aM = bu
		aN = aN + 4
		bt = bv
		goto aB
	}
	aO = bu
aA:
	if uint32(l2+1) < 3 {
		goto o
	}
	D = aO
	E = b + 56 + aO<<2
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d7 == 0 {
		ae = D
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d8 != 0 {
		goto aD
	}
	ae = D + 1
	goto h
an:
	d4 = m.G1
	d5 = Fn12037(m, l3, bn, b+80, b+56, l2, ah, d4+59785)
	a = m.M
	if d5 < 0 {
		goto l
	}
	goto H
F:
	if l2 != 2 {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto o
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	dZ = m.G1
	d0 = Fn12037(m, l3, bn, b+80, b+56, l2, ah, dZ+59785)
	a = m.M
	if d0 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto H
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto G
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d9 == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ea == 0 {
		goto ar
	}
	bw = D + 4
	if bw != 2 {
		D = bw
		E = E + 16
		goto aC
	}
	goto o
au:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aJ:
	ed = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	aS = B
	F = aR
	G = ed
	goto av
aw:
	eh = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	s = eh
	goto ax
ay:
	ei = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[375])))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bE == 0 {
		goto aK
	}
	ek = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, h, bD)
	a = m.M
	C = ek
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		av = s
		aw = aT
		goto t
	}
	bF = 0
	bG = Fn12058(m, s, C)
	a = m.M
	if bF <= bG {
		goto aM
	}
	l = 0
	n = s
	k = aT
	o = bF
	goto d
aK:
	el = m.Env.PyObject_GetAttr(m, h, bD)
	a = m.M
	C = el
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if bG == bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	em = m.G33
	if aV != em {
		goto aO
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		p = i
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bM + 1
	p = i
K:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = m.G33
	if bg != gv {
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		u = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
	u = h
L:
	c1 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c4 = 25
	c5 = 31
	c6 = 2
	c7 = 7
	H = Fn12081(m, b+80, 4, gJ+gK+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bh = 1032
	if H != 0 {
		goto aQ
	}
	l = u
	n = 0
	k = bh
	o = p
	goto d
r:
	dh = 0
	l = dh
	n = dh
	k = at
	o = au
	goto d
aN:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[378])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto aR
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, h, bN)
	a = m.M
	f = eA
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	Q = 1033
	R = 0
	if f == R {
		at = Q
		au = R
		goto r
	}
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[378])))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto aT
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	d = eE
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d == 0 {
		at = Q
		au = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eG = m.G25
	if S != eG {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = m.G25
	if bR != eH {
		goto aW
	}
	hq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hr = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.G26
	if base.F64_le(hr, hq) == 0 {
		goto c
	}
	c = eI
a:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = m.G26
	if c == fv {
		goto O
	}
	fw = m.G14
	if c == fw {
		goto O
	}
	fx = m.G5
	if c != fx {
		goto aX
	}
O:
	fy = m.G26
	ci = base.B2i32(c == fy)
aY:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci == 0 {
		goto aZ
	}
	if 1073741823 < an {
		goto P
	}
	cj = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	fz = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[379])))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cl == 0 {
		goto a0
	}
	fB = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	g = fB
a1:
	if g != 0 {
		goto a2
	}
	cm = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = cm
	n = fD
	k = 1034
	o = cm
	goto d
aO:
	en = m.G27
	if aV != en {
		goto a3
	}
	eo = m.G27
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
	eq = m.T0[ep].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aj = eq
Q:
	if aj != 0 {
		p = aj
		goto K
	}
	av = 0
	aw = 1032
	goto t
a3:
	er = m.G25
	if aV == er {
		es = m.G25
		et = *(*int32)(unsafe.Add(a, uint32(es)+44))
		eu = m.T0[et].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aj = eu
		goto Q
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[380])))
	ex = m.Env.PyObject_Format(m, i, ew)
	a = m.M
	aj = ex
	goto Q
aR:
	eB = m.Env.PyObject_GetAttr(m, h, bN)
	a = m.M
	f = eB
	goto aS
aT:
	eF = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	d = eF
	goto aU
i:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cb + 1
	c = w
	goto a
R:
	fu = m.G14
	w = fu
	goto i
S:
	ft = m.G26
	if ca < 1 {
		w = ft
		goto i
	}
	goto R
A:
	fs = m.G26
	if V == 0 {
		w = fs
		goto i
	}
	if T&2 != 0 {
		goto a4
	}
	b9 = V
a5:
	ca = b9
	goto S
e:
	b8 = m.Env.PyObject_RichCompare(m, f, d, int32(1))
	a = m.M
	if b8 != 0 {
		c = b8
		goto a
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
a6:
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = fq - fr
	goto A
T:
	fo = m.G14
	fp = m.G26
	if b2 < 1 {
		goto a7
	}
	b7 = fo
a8:
	c = b7
	goto a
a9:
	fi = m.G38
	if S != fi {
		goto e
	}
	fj = m.G26
	if f == d {
		c = fj
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G38
	if b6 != fk {
		goto ba
	}
	fl = Fn12194(m, f, d)
	a = m.M
	c = fl
	goto a
bb:
	fg = m.G38
	if b3 != fg {
		goto e
	}
	fh = Fn12193(m, f, d)
	a = m.M
	c = fh
	goto a
c:
	ff = m.G14
	c = ff
	goto a
aV:
	eP = m.G27
	if S != eP {
		goto bc
	}
	eQ = m.G26
	if f == d {
		c = eQ
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G27
	if bT != eR {
		goto bd
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != aX {
		goto be
	}
	U = int32(uint32(T) >> 3)
bf:
	eT = m.G26
	if U == 0 {
		w = eT
		goto i
	}
	if U == 1 {
		goto a6
	}
	bZ = U<<2 + 8
	aZ = f + bZ
	a0 = U
	a1 = d + bZ
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eV = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = eU - eV
	if uint32(a0) < 2 {
		V = a2
		goto A
	}
	b0 = -4
	if a2 == 0 {
		aZ = aZ + b0
		a0 = a0 + -1
		a1 = a1 + b0
		goto bg
	}
	V = a2
	goto A
aW:
	eJ = m.G27
	if bR != eJ {
		goto e
	}
	K = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aW) {
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = m.G26
	if base.F64_le(K, base.F64_convert_i32_s(eK*(1-aW&3))) == 0 {
		goto c
	}
	c = eL
	goto a
bh:
	if uint64(base.I64_reinterpret_f64(K)<<1) < 18437736874454810624 {
		goto bi
	}
	eM = m.G26
	if base.F64_le(K, float64(0)) == 0 {
		goto c
	}
	c = eM
	goto a
bi:
	bS = aW & 3
	if base.F64_ge(K, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bS) {
		goto c
	}
	eN = m.G26
	if base.F64_lt(K, float64(1.073741824e+09)) == 0 {
		goto e
	}
	c = eN
	goto a
bj:
	eO = m.G26
	if bS == 0 {
		c = eO
		goto a
	}
	if base.F64_gt(K, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
bc:
	e2 = m.G33
	if S != e2 {
		goto bk
	}
	e3 = m.G26
	if f == d {
		c = e3
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = m.G33
	if e4 != e5 {
		goto e
	}
	b2 = m.Env.PyUnicode_Compare(m, f, d)
	a = m.M
	if b2 != -1 {
		goto T
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto T
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
bd:
	eW = m.G25
	if bT != eW {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a3) {
		goto bl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eY = m.G26
	if base.F64_ge(L, base.F64_convert_i32_s(eX*(1-a3&3))) == 0 {
		goto c
	}
	c = eY
	goto a
be:
	eS = m.G26
	bU = 3
	aY = T & bU
	bV = aX & bU
	if uint32(bV) < uint32(aY) {
		w = eS
		goto i
	}
	if uint32(aY) < uint32(bV) {
		goto R
	}
	bW = 3
	bX = int32(uint32(T) >> (uint(bW) % 32))
	bY = (bX - int32(uint32(aX)>>(uint(bW)%32))) * (1 - aY)
	if bY != 0 {
		ca = bY
		goto S
	}
	U = bX
	goto bf
bl:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bm
	}
	eZ = m.G26
	if base.F64_ge(L, float64(0)) == 0 {
		goto c
	}
	c = eZ
	goto a
bm:
	b1 = a3 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bn
	}
	e0 = m.G26
	if 1 < uint32(b1) {
		c = e0
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto e
bn:
	if b1 == 0 {
		goto c
	}
	e1 = m.G26
	if base.F64_gt(L, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	c = e1
	goto a
bk:
	e7 = m.G42
	if S != e7 {
		goto a9
	}
	e8 = m.G26
	if f == d {
		c = e8
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G42
	if b3 != e9 {
		goto bb
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak < a4 {
		goto bo
	}
	al = a4
bp:
	if al != 0 {
		goto bq
	}
	fa = m.G26
	if ak != 0 {
		goto c
	}
	c = fa
	goto a
bq:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a5 = fb - fc
	if al < 2 {
		am = a5
		goto U
	}
	if a5 != 0 {
		am = a5
		goto U
	}
	b4 = 16
	fd = m.Env.Memcmp(m, f+b4, d+b4, al)
	a = m.M
	am = fd
U:
	fe = m.G26
	if am != 0 {
		goto br
	}
	b5 = ak - a4
bs:
	if b5 < 1 {
		c = fe
		goto a
	}
	goto c
bo:
	al = ak
	goto bp
br:
	b5 = am
	goto bs
ba:
	fm = m.G42
	if b6 != fm {
		goto e
	}
	fn = Fn12195(m, f, d)
	a = m.M
	c = fn
	goto a
a7:
	b7 = fp
	goto a8
a4:
	b9 = 0 - V
	goto a5
aX:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aY
	}
	l = c
	n = cg
	k = Q
	o = 0
	goto d
j:
	cT = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	aq = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if ap == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if G == 0 {
		A = aq
		r = t
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cY {
		A = aq
		r = t
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		A = aq
		r = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = aq
	r = t
	goto q
V:
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	t = b
	goto j
a2:
	fE = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[379])))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cq == 0 {
		goto bt
	}
	fG = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, i, cp)
	a = m.M
	e = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	a6 = 1034
	cr = 0
	if e != 0 {
		goto bv
	}
	l = g
	n = 0
	k = a6
	o = cr
	goto d
aZ:
	if 1073741823 < an {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		t = b
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co == 0 {
		cS = c
		goto V
	}
	t = b
	goto j
a0:
	fC = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	g = fC
	goto a1
bt:
	fH = m.Env.PyObject_GetAttr(m, i, cp)
	a = m.M
	e = fH
	goto bu
bv:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fI = m.G25
	if W != fI {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G25
	if cs != fJ {
		goto by
	}
	hs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ht = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fK = m.G26
	if base.F64_ge(ht, hs) == 0 {
		goto g
	}
	j = fK
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ao = j
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		aa = ao
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP + 1
	gu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = gu
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		t = b
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		t = b
		goto j
	}
	cS = aa
	goto V
k:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		j = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cK + 1
	j = x
	goto b
Y:
	gt = m.G14
	x = gt
	goto k
Z:
	gs = m.G26
	if -1 < cJ {
		x = gs
		goto k
	}
	goto Y
D:
	gr = m.G26
	if Z == 0 {
		x = gr
		goto k
	}
	if X&2 != 0 {
		goto bB
	}
	cI = Z
bC:
	cJ = cI
	goto Z
f:
	bf = m.Env.PyObject_RichCompare(m, g, e, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	if bf == 0 {
		l = g
		n = e
		k = a6
		o = cr
		goto d
	}
	ao = bf
	goto bz
bD:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = gp - gq
	goto D
bE:
	f5 = m.G33
	if W != f5 {
		goto bF
	}
	f6 = m.G26
	if g == e {
		j = f6
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = m.G33
	if f7 != f8 {
		goto f
	}
	cD = m.Env.PyUnicode_Compare(m, g, e)
	a = m.M
	if cD != -1 {
		goto aa
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aa
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	l = g
	n = e
	k = a6
	o = cE
	goto d
g:
	f4 = m.G14
	j = f4
	goto b
bx:
	fR = m.G27
	if W != fR {
		goto bE
	}
	fS = m.G26
	if g == e {
		j = fS
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G27
	if cu != fT {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X != a8 {
		goto bH
	}
	Y = int32(uint32(X) >> 3)
bI:
	fV = m.G26
	if Y == 0 {
		x = fV
		goto k
	}
	if Y == 1 {
		goto bD
	}
	cA = Y<<2 + 8
	ba = g + cA
	bb = Y
	bc = e + cA
bJ:
	fW = *(*int32)(unsafe.Add(a, uint32(ba)))
	fX = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = fW - fX
	if uint32(bb) < 2 {
		Z = bd
		goto D
	}
	cB = -4
	if bd == 0 {
		ba = ba + cB
		bb = bb + -1
		bc = bc + cB
		goto bJ
	}
	Z = bd
	goto D
by:
	fL = m.G27
	if cs != fL {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a7) {
		goto bK
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fN = m.G26
	if base.F64_ge(N, base.F64_convert_i32_s(fM*(1-a7&3))) == 0 {
		goto g
	}
	j = fN
	goto b
bK:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto bL
	}
	fO = m.G26
	if base.F64_ge(N, float64(0)) == 0 {
		goto g
	}
	j = fO
	goto b
bL:
	ct = a7 & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto bM
	}
	fP = m.G26
	if 1 < uint32(ct) {
		j = fP
		goto b
	}
	if base.F64_lt(N, float64(1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bM:
	if ct == 0 {
		goto g
	}
	fQ = m.G26
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	j = fQ
	goto b
bG:
	fY = m.G25
	if cu != fY {
		goto f
	}
	O = *(*float64)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(be) {
		goto bN
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f0 = m.G26
	if base.F64_le(O, base.F64_convert_i32_s(fZ*(1-be&3))) == 0 {
		goto g
	}
	j = f0
	goto b
bH:
	cv = 3
	a9 = X & cv
	cw = a8 & cv
	if uint32(cw) < uint32(a9) {
		goto Y
	}
	fU = m.G26
	if uint32(a9) < uint32(cw) {
		x = fU
		goto k
	}
	cx = 3
	cy = int32(uint32(X) >> (uint(cx) % 32))
	cz = (cy - int32(uint32(a8)>>(uint(cx)%32))) * (1 - a9)
	if cz != 0 {
		cJ = cz
		goto Z
	}
	Y = cy
	goto bI
bN:
	if uint64(base.I64_reinterpret_f64(O)<<1) < 18437736874454810624 {
		goto bO
	}
	f1 = m.G26
	if base.F64_le(O, float64(0)) == 0 {
		goto g
	}
	j = f1
	goto b
bO:
	cC = be & 3
	if base.F64_ge(O, float64(0)) == 0 {
		goto bP
	}
	if 1 < uint32(cC) {
		goto g
	}
	f2 = m.G26
	if base.F64_lt(O, float64(1.073741824e+09)) != 0 {
		j = f2
		goto b
	}
	goto f
bP:
	f3 = m.G26
	if cC == 0 {
		j = f3
		goto b
	}
	if base.F64_gt(O, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bF:
	gc = m.G42
	if W != gc {
		goto bQ
	}
	gd = m.G26
	if g == e {
		j = gd
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G42
	if cG != ge {
		goto bR
	}
	gf = Fn12196(m, g, e)
	a = m.M
	j = gf
	goto b
aa:
	ga = m.G14
	gb = m.G26
	if -1 < cD {
		goto bS
	}
	cF = ga
bT:
	j = cF
	goto b
bS:
	cF = gb
	goto bT
bQ:
	gi = m.G38
	if W != gi {
		goto f
	}
	gj = m.G26
	if g == e {
		j = gj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gk = m.G38
	if cH != gk {
		goto bU
	}
	gl = Fn12198(m, g, e)
	a = m.M
	j = gl
	goto b
bR:
	gg = m.G38
	if cG != gg {
		goto f
	}
	gh = Fn12197(m, g, e)
	a = m.M
	j = gh
	goto b
bU:
	gm = m.G42
	if cH != gm {
		goto f
	}
	gn = Fn12199(m, g, e)
	a = m.M
	j = gn
	goto b
bB:
	cI = 0 - Z
	goto bC
aP:
	gw = m.G27
	if bg != gw {
		goto bV
	}
	gx = m.G27
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
	gz = m.T0[gy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ar = gz
ab:
	if ar != 0 {
		u = ar
		goto L
	}
	at = 1032
	au = p
	goto r
bV:
	gA = m.G25
	if bg == gA {
		gB = m.G25
		gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
		gD = m.T0[gC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ar = gD
		goto ab
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[380])))
	gG = m.Env.PyObject_Format(m, h, gF)
	a = m.M
	ar = gG
	goto ab
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	gL = m.G16
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	I = Fn11844(m, gM, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	if I == de {
		at = bh
		au = bi
		goto r
	}
	as = 0
	Fn11885(m, I, as, as, as)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	av = as
	aw = bh
	goto t
az:
	dj = m.G1
	Fn11851(m, dj+59762, k, dj+1278)
	a = m.M
	Fn12050(m, P, b+104, b+76, b+108)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G33
	if bk != gS {
		goto bW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		q = i
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
	q = i
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G33
	if bl != g4 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		v = h
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dl + 1
	v = h
ah:
	dm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	do = 1036
	hi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = 25
	dr = 31
	ds = 2
	dt = 7
	ab = Fn12081(m, b+80, 4, hi+hj+47, dp<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dp)>>(uint(ds)%32))&dt|(dn<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dn)>>(uint(ds)%32))&dt))
	a = m.M
	if ab != 0 {
		goto bY
	}
	y = q
	ad = do
	z = v
	goto p
bW:
	gT = m.G27
	if bk != gT {
		goto bZ
	}
	gU = m.G27
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ax = gW
ai:
	if ax != 0 {
		q = ax
		goto ag
	}
	y = 0
	ad = 1037
	z = aU
	goto p
bZ:
	gX = m.G25
	if bk == gX {
		gY = m.G25
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ax = g0
		goto ai
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[380])))
	g3 = m.Env.PyObject_Format(m, i, g2)
	a = m.M
	ax = g3
	goto ai
bX:
	g5 = m.G27
	if bl != g5 {
		goto b0
	}
	g6 = m.G27
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ay = g8
aj:
	if ay != 0 {
		v = ay
		goto ah
	}
	y = q
	ad = 1037
	z = aU
	goto p
b0:
	g9 = m.G25
	if bl == g9 {
		ha = m.G25
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ay = hc
		goto aj
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[380])))
	hf = m.Env.PyObject_Format(m, h, he)
	a = m.M
	ay = hf
	goto aj
bY:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	hk = m.G16
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	ac = Fn11844(m, hl, b+72, -2147483647)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	if ac == 0 {
		az = dy
		goto E
	}
	J = 0
	Fn11885(m, ac, J, J, J)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		az = J
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		az = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	az = J
E:
	y = az
	ad = do
	z = 0
	goto p
}
func Fn12308(m *base.Module, l0 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[382])))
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
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[382]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[383]))) = al
	aw = 0
	if al != 0 {
		goto N
	}
	f = aw
	g = 1
b:
	hV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[382])))
	if dl == 0 {
		goto O
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[383])))
	if f^1|base.B2i32(hX == 0) != 0 {
		av = dl
		goto P
	}
	aZ = m.G1
	Fn12319(m, aZ+48089, g, aZ+3254)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[382])))
	if dm == 0 {
		goto f
	}
	av = dm
P:
	hY = m.G1
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[382]))) = 0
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[382])))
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
	m.Env.PyErr_SetString(m, du, ds+104728)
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
	a6 = m.Env.PyImport_AddModuleRef(m, a5+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[384]))) = a6
	if a6 == 0 {
		f = aw
		g = 1
		goto b
	}
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[385]))) = a8
	if a8 == 0 {
		f = aw
		g = 1
		goto b
	}
	a9 = 0
	ax = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[382])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[384])))
	dx = m.Env.PyObject_SetAttrString(m, dv, ax+88977, dw)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 48094
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az + 58431
	bb = d + 48
	dz = m.Env.PyOS_snprintf(m, bb, int32(200), az+79963, d+ba)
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
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[386]))) = be
	if be == 0 {
		f = bd
		g = 1
		goto b
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, bg+107829, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[387]))) = bh
	if bh == 0 {
		f = bf
		g = 1
		goto b
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+107829, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[388]))) = bk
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
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+689392+aC))))
	I = bm
	am = dD | 65280
	C = aC + 1
V:
	if am&1 == 0 {
		goto W
	}
	dE = m.G1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+689392+C))))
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
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+689008+aq))))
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
	bp = dG + 689392 + C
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
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+689392+C+2))))
	aE = C + 3
	an = dI
	aF = V<<7&16256 + aD
	goto p
Z:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+78467)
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
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[389]))) = bx
	if bx == 0 {
		goto h
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, J+55, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[390]))) = by
	if by == 0 {
		goto h
	}
	dP = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, J+241, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[391]))) = bz
	if bz == 0 {
		goto h
	}
	dQ = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, J+313, int32(332))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[392]))) = bA
	if bA == 0 {
		goto h
	}
	dR = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+645, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[393]))) = bB
	if bB == 0 {
		goto h
	}
	dS = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+817, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[394]))) = bC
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT+1034596+aK)))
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
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[395]))) = bG
	if bG == W {
		f = W
		g = at
		goto b
	}
	dX = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[396]))) = bH
	if bH == 0 {
		f = W
		g = at
		goto b
	}
	dY = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[397]))) = bI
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
	bL = Fn12309(m, 0, bK+906160, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[398]))) = bL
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[398])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[399])))
	if d6 == 0 {
		goto al
	}
	aL = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[382])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[400])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[401])))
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
	ec = m.Env.PyDict_GetItemString(m, aM, eb+48094)
	a = m.M
	if ec != 0 {
		goto am
	}
	bP = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[382])))
	ee = m.Env.PyDict_SetItemString(m, aM, bP+48094, ed)
	a = m.M
	if ee < 0 {
		goto g
	}
am:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[402]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[403]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[404]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[405]))) = v + 1035076
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[406]))) = v + 1035036
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[407]))) = v + 1034980
	ef = Fn12310(m)
	a = m.M
	if ef < 0 {
		goto g
	}
	eg = Fn12311(m)
	a = m.M
	if eg < 0 {
		goto g
	}
	D = 1
	eh = Fn12312(m)
	a = m.M
	if 0 <= eh {
		goto an
	}
	f = D
	g = 1
	goto b
ab:
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM+1034596+aq+120))) = as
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
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h6
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ek
	K = Fn12313(m, d+48, 7)
	a = m.M
	if K == 0 {
		f = D
		g = 98
		goto b
	}
	bQ = 0
	bR = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[383])))
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[413])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[383])))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[414])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[415])))
	er = m.Env.PyDict_SetItem(m, eo, ep, eq)
	a = m.M
	if !(0 <= er) {
		f = D
		g = 103
		goto b
	}
	aP = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_rotl(h7, int64(32))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[416])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[417])))
	s = Fn12314(m, es, d+48, 2, et, 1)
	a = m.M
	if s == 0 {
		l = 105
		goto c
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[411])))
	au = 105
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[410])))
	L = Fn12315(m, s, bW)
	a = m.M
	if L == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[383])))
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
	N = Fn12315(m, s, bV)
	a = m.M
	if N == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[383])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[418])))
	b3 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[419])))
	E = Fn12314(m, eB, d+48, b3, eC, b3)
	a = m.M
	if E == 0 {
		l = 106
		goto c
	}
	b4 = 106
	eD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[412])))
	O = Fn12315(m, E, b5)
	a = m.M
	if O == 0 {
		b = b4
		e = E
		c = 0
		goto a
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[383])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[420])))
	P = Fn12314(m, eI, Z, Z, Z, Z)
	a = m.M
	if P == 0 {
		l = 107
		goto c
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[383])))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[420])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[412])))
	Q = Fn12316(m, eN)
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
	F = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[421])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[383])))
	eR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[422])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[423])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[424])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[425])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[426])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[427])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[428])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[429])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[430])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[431])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[408])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[432])))
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[383])))
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[433])))
	w = Fn12317(m, aa+906064, ft, fu, fv, fw)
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
	fy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[383])))
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[408])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[423])))
	fD = m.G14
	fE = m.Env.PyDict_SetItem(m, i, fC, fD)
	a = m.M
	if fE < 0 {
		o = u
		p = i
		goto d
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[424])))
	fH = m.G26
	fI = m.Env.PyDict_SetItem(m, i, fG, fH)
	a = m.M
	if fI < 0 {
		o = u
		p = i
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[425])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, i, fK, fL)
	a = m.M
	if fM < 0 {
		o = u
		p = i
		goto d
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[426])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, i, fO, fP)
	a = m.M
	if fQ < 0 {
		o = u
		p = i
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[427])))
	fT = m.G5
	fU = m.Env.PyDict_SetItem(m, i, fS, fT)
	a = m.M
	if fU < 0 {
		o = u
		p = i
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[428])))
	fX = m.G5
	fY = m.Env.PyDict_SetItem(m, i, fW, fX)
	a = m.M
	if fY < 0 {
		o = u
		p = i
		goto d
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[429])))
	f1 = m.G5
	f2 = m.Env.PyDict_SetItem(m, i, f0, f1)
	a = m.M
	if f2 < 0 {
		o = u
		p = i
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[430])))
	f5 = m.G5
	f6 = m.Env.PyDict_SetItem(m, i, f4, f5)
	a = m.M
	if f6 < 0 {
		o = u
		p = i
		goto d
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[431])))
	f9 = m.G14
	ga = m.Env.PyDict_SetItem(m, i, f8, f9)
	a = m.M
	if ga < 0 {
		o = u
		p = i
		goto d
	}
	ac = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[434])))
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[432])))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[383])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[435])))
	x = Fn12317(m, ac+906080, gb, gc, gd, ge)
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
	gg = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[383])))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[434])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[410])))
	ae = Fn12316(m, gk)
	a = m.M
	if ae == 0 {
		l = cD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	S = Fn12318(m, ae, d+52, -2147483648, 0)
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
	gl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[383])))
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[436])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[437])))
	gq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[432])))
	gr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[383])))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[438])))
	G = Fn12317(m, af+906096, gp, gq, gr, gs)
	a = m.M
	if G == 0 {
		l = 247
		goto c
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = 0
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[383])))
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[437])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[427])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[439])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[440])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[441])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[442])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[443])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[444])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[409])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[432])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[383])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[445])))
	z = Fn12317(m, ag+906112, gZ, g0, g1, g2)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[383])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[409])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[427])))
	g9 = m.G5
	ha = m.Env.PyDict_SetItem(m, k, g8, g9)
	a = m.M
	if ha < 0 {
		q = A
		r = k
		goto e
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[439])))
	hd = m.G5
	he = m.Env.PyDict_SetItem(m, k, hc, hd)
	a = m.M
	if he < 0 {
		q = A
		r = k
		goto e
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[440])))
	hh = m.G5
	hi = m.Env.PyDict_SetItem(m, k, hg, hh)
	a = m.M
	if hi < 0 {
		q = A
		r = k
		goto e
	}
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[441])))
	hl = m.G5
	hm = m.Env.PyDict_SetItem(m, k, hk, hl)
	a = m.M
	if hm < 0 {
		q = A
		r = k
		goto e
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[442])))
	hp = m.G5
	hq = m.Env.PyDict_SetItem(m, k, ho, hp)
	a = m.M
	if hq < 0 {
		q = A
		r = k
		goto e
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[443])))
	ht = m.G5
	hu = m.Env.PyDict_SetItem(m, k, hs, ht)
	a = m.M
	if hu < 0 {
		q = A
		r = k
		goto e
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[444])))
	hx = m.G5
	hy = m.Env.PyDict_SetItem(m, k, hw, hx)
	a = m.M
	if hy < 0 {
		q = A
		r = k
		goto e
	}
	ai = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[446])))
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[432])))
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[383])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[447])))
	B = Fn12317(m, ai+906128, hz, hA, hB, hC)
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
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[383])))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[446])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[448])))
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[432])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[383])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[449])))
	H = Fn12317(m, ak+906144, hH, hI, hJ, hK)
	a = m.M
	if H == 0 {
		l = 389
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c1 = 0
	c2 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[383])))
	hN = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[448])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[383])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[450])))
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
	m.Env.PyErr_SetString(m, h2, h0+48089)
	a = m.M
	goto f
Q:
	dp = 0
	goto R
}
