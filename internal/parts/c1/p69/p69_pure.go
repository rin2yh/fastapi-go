//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p68"
	"unsafe"
)

func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 62697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 99017
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aM+98397, b)
	a = m.M
b:
	fh = m.G1
	Fn508(m, fh+62693, 745, fh+2099)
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
	Fn508(m, eY+62693, ag, eY+2099)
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
	fp = Fn641(m, l3, l1+l2<<2, b+64, ba, b+60, l2, a8, fo+62697, ba)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 62697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 99017
	fq = m.G26
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aK+98397, b+32)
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
	g6 = m.G37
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
	u = Fn492(m, av, cj, ci, ck)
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
	fK = m.G11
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
	r = Fn492(m, ay, cH, cG, cI)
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
	f2 = m.G11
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
	v = Fn680(m, d, p, 0)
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
	fF = m.G8
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cc, fG)
	a = m.M
	if fH == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cd = Fn509(m, bg)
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
	fR = m.G12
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
	fN = m.G11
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
	fX = m.G8
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cA, fY)
	a = m.M
	if fZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cB = Fn509(m, bl)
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
	s = Fn492(m, aB, da, c9, db)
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
	gj = m.G11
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
	c = Fn492(m, aE, dz, dy, dA)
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
	gC = m.G11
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
	gM = m.G11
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
	gR = m.G33
	if A == gR {
		goto aq
	}
	gS = m.G34
	if A == gS {
		goto aq
	}
	gT = m.G5
	if A != gT {
		goto by
	}
aq:
	gU = m.G33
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
	g0 = m.G34
	g1 = m.G33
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
	J = Fn492(m, aH, d8, d7, d9)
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
	f9 = m.G12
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
	f5 = m.G11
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
	ge = m.G8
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
	c2 = Fn509(m, br)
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
	gr = m.G12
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
	gm = m.G11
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
	gw = m.G8
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, ds, gx)
	a = m.M
	if gy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dt = Fn509(m, bx)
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
	gF = m.G11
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
	gX = m.G8
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, d0, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d1 = Fn509(m, bD)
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
	g8 = Fn642(m, ac, O)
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
	he = m.G30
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
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, av, bh, aK, bi, aL, bj, dT, dU, aM, bk, aN, bl int32
	var aw, dV, dW, dX, dY, dZ, bm, aO, aP, bn, d0, bo, bp, aQ, I, J int32
	var d1, d2, d3, d4, bq, d5, br, bs, j, d6, bt, d7, d8, t, bu, d9 int32
	var aR, ea, V, bv, bw, eb, ec, ed, bx, y, by, bz, bA, bB, bC, bD int32
	var bE, ee, aS, ef, W, bF, bG, eg, eh, ei, bH, ej, bI, ek, bJ, el int32
	var em, u, bK, en, aT, eo, X, bL, bM, ep, eq, er, bN, z, bO, bP int32
	var bQ, bR, bS, bT, bU, es, aU, et, Y, bV, bW, eu, ev, ew, bX, ex int32
	var bY, ey, bZ, ez, eA, v, b0, eB, aV, eC, Z, b1, b2, eD, eE, eF int32
	var b3, A, b4, b5, b6, b7, b8, b9, ca, eG, aW, eH, aa, cb, cc, eI int32
	var eJ, eK, cd, ce, cf, cg, k, eL, ch, eM, ci, eN, eO, g, cj, ck int32
	var cl, cm, eP, eQ, d, cn, aX, co, cp, cq, cr, eR, aY, eS, ab, cs int32
	var ct, eT, eU, eV, cu, l, eW, cv, eX, cw, eY, eZ, h, cx, cy, cz int32
	var e0, e1, cA, c, cB, aZ, cC, cD, cE, ac, e2, cF, e3, e4, a0, e5 int32
	var cG, cH, n, e6, e7, e8, e9, fa, ax, cI, cJ, fb, cK, fc, ad, a1 int32
	var cL, a2, cM, cN, cO, cP, ae, cQ, a3, a4, a5, fd, fe, a6, cR, ff int32
	var a7, fg, cS, cT, o, fh, fi, fj, fk, fl, ay, cU, cV, fm, fn, fo int32
	var cW, fp, fq, cX, fr, fs, ft, fu, fv, cY, fw, fx, fy, fz, cZ, p int32
	var fA, fB, fC, fD, fE, az, c0, c1, a8, a9, w, fF, fG, af, c2, aA int32
	var B, c3, fH, ba, fI, ag, c4, c5, fJ, fK, fL, c6, q, fM, c7, fN int32
	var c8, fO, fP, ah, c9, da, fQ, fR, x, fS, db, fT, dc, fU, fV, ai int32
	var dd, de, df, dg, aj, ak, al, dh, aB, aC, aD, aE, di, dj, r, fW int32
	var dk, fX, dl, fY, fZ, am, dm, dn, do, s, f0, dp, f1, dq, f2, f3 int32
	var an, dr, ds, dt, bb, bc, bd, C, K, L, N, du, dv, be, O, P int32
	var Q, R, dw, dx, dy, dz, dA, dB, D, E, S, dC, bf, ao, ap, aq int32
	var ar, dD, dE, F, G, H, dF, dG, i, dH, f, e, aF, dI, dJ, aG int32
	var dK, dL, as, aH, f4, f5, f6, aI, dM, dN, aJ, dO, dP, dQ, at, au int32
	var f7 int64
	var f8, f9, T, U float64
	_, _ = dX, f6
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	f7 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto m
	}
	if av == 0 {
		goto B
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 39538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 26280
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aw+98397, b)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	dQ = m.G1
	Fn1768(m, dQ+39516, 398, dQ+1169)
	a = m.M
	at = 0
	au = b
o:
	m.G0 = au + 80
	return at
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 39538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 26280
	f4 = m.G26
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aH+98397, b+32)
	a = m.M
	goto m
al:
	as = I + 2
	goto h
am:
	as = I + 3
	goto h
p:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[9])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bt == 0 {
		goto an
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	t = d7
ao:
	if t != 0 {
		goto ap
	}
	i = 399
c:
	dH = m.G1
	Fn1768(m, dH+39516, i, dH+1169)
	a = m.M
	f = 0
	e = b
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aF == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aG == 0 {
		at = f
		au = e
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dK {
		at = f
		au = e
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dL
	if dL != 0 {
		at = f
		au = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	at = f
	au = e
	goto o
D:
	bm = (2 - l2) & 3
	if bm == 0 {
		aQ = l2
		goto aq
	}
	aO = l2
	aP = b + 72 + l2<<2
	bn = bm
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d0 == 0 {
		as = aO
		goto h
	}
	bo = aO + 1
	bp = bn + -1
	if bp != 0 {
		aO = bo
		aP = aP + 4
		bn = bp
		goto ar
	}
	aQ = bo
aq:
	if uint32(l2+1) < 3 {
		goto p
	}
	I = aQ
	J = b + 72 + aQ<<2
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d1 == 0 {
		as = I
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if d2 != 0 {
		goto at
	}
	as = I + 1
	goto h
ai:
	dY = m.G1
	dZ = Fn1815(m, l3, bh, b+56, b+72, l2, av, dY+39538)
	a = m.M
	if dZ < 0 {
		goto m
	}
	goto D
B:
	if l2 != 2 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto p
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	dT = m.G1
	dU = Fn1815(m, l3, bh, b+56, b+72, l2, av, dT+39538)
	a = m.M
	if dU < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto D
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if d3 == 0 {
		goto al
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if d4 == 0 {
		goto am
	}
	bq = I + 4
	if bq != 2 {
		I = bq
		J = J + 16
		goto as
	}
	goto p
an:
	d8 = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	t = d8
	goto ao
ap:
	bu = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	aR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[11])))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aR, ea)
	a = m.M
	if V == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		y = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
	y = V
E:
	by = 0
	bz = Fn1816(m, t, y)
	a = m.M
	if by <= bz {
		goto az
	}
	C = t
	K = y
	L = by
	N = 399
q:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	be = 0
	if K == be {
		D = be
		E = L
		S = N
		goto i
	}
	O = be
	P = K
	Q = L
	R = N
u:
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		D = O
		E = Q
		S = R
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		D = O
		E = Q
		S = R
		goto i
	}
	dy = O
	dz = P
	dA = Q
	dB = R
aA:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	D = dy
	E = dA
	S = dB
i:
	dC = m.G1
	Fn1768(m, dC+39516, S, dC+1169)
	a = m.M
	bf = 0
	if E == bf {
		F = bf
		G = D
		H = b
		goto v
	}
	ao = bf
	ap = D
	aq = b
	ar = E
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		F = ao
		G = ap
		H = aq
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		F = ao
		G = ap
		H = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	F = ao
	G = ap
	H = aq
v:
	if G == 0 {
		f = F
		e = H
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		f = F
		e = H
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		f = F
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = F
	e = H
	goto b
w:
	C = bb
	K = bc
	L = 0
	N = bd
	goto q
H:
	bb = t
	bc = 0
	bd = 399
	goto w
ay:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	eb = m.G8
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bw, ec)
	a = m.M
	if ed == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn1770(m, aR)
	a = m.M
	if bx == 0 {
		goto H
	}
	y = bx
	goto E
az:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bz == 0 {
		goto aC
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	ef = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aS, ef)
	a = m.M
	if W == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		s = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	s = W
K:
	f0 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[13])))
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if dq == 0 {
		goto aE
	}
	f2 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	an = f2
aF:
	if an != 0 {
		goto aG
	}
	dr = 0
	O = dr
	P = s
	Q = dr
	R = 400
	goto u
aC:
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[9])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bJ == 0 {
		goto aH
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	u = el
aI:
	if u != 0 {
		goto aJ
	}
	i = 401
	goto c
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	eg = m.G8
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei != 0 {
		goto aK
	}
	i = 400
	goto c
L:
	bH = Fn1770(m, aS)
	a = m.M
	if bH != 0 {
		s = bH
		goto K
	}
	i = 400
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	em = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	u = em
	goto aI
aJ:
	bK = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[10])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[14])))
	eo = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, en, aT, eo)
	a = m.M
	if X == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		z = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	z = X
M:
	bO = 0
	bP = Fn1816(m, u, z)
	a = m.M
	if bO <= bP {
		goto aM
	}
	C = u
	K = z
	L = bO
	N = 401
	goto q
N:
	bb = u
	bc = 0
	bd = 401
	goto w
aL:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aN
	}
	ep = m.G8
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bM, eq)
	a = m.M
	if er == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bN = Fn1770(m, aT)
	a = m.M
	if bN == 0 {
		goto N
	}
	z = bN
	goto M
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bP == 0 {
		goto aO
	}
	bU = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[10])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[12])))
	et = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, es, aU, et)
	a = m.M
	if Y == 0 {
		goto aP
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		r = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 1
	r = Y
Q:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[15])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dl == 0 {
		goto aQ
	}
	fY = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	am = fY
aR:
	if am != 0 {
		goto aS
	}
	dm = 0
	O = dm
	P = r
	Q = dm
	R = 402
	goto u
aO:
	ex = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[9])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bZ == 0 {
		goto aT
	}
	ez = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	v = ez
aU:
	if v != 0 {
		goto aV
	}
	i = 403
	goto c
aP:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	eu = m.G8
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bW, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	i = 402
	goto c
R:
	bX = Fn1770(m, aU)
	a = m.M
	if bX != 0 {
		r = bX
		goto Q
	}
	i = 402
	goto c
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aT:
	eA = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	v = eA
	goto aU
aV:
	b0 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	aV = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	eC = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aV, eC)
	a = m.M
	if Z == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		A = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1 + 1
	A = Z
S:
	b4 = 0
	b5 = Fn1816(m, v, A)
	a = m.M
	if b4 <= b5 {
		goto aY
	}
	C = v
	K = A
	L = b4
	N = 403
	goto q
T:
	bb = v
	bc = 0
	bd = 403
	goto w
aX:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aZ
	}
	eD = m.G8
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b2, eE)
	a = m.M
	if eF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b3 = Fn1770(m, aV)
	a = m.M
	if b3 == 0 {
		goto T
	}
	A = b3
	goto S
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if b5 == 0 {
		goto a0
	}
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[10])))
	aW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aW, eH)
	a = m.M
	if aa == 0 {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb + 1
	k = aa
W:
	eL = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[13])))
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if ci == 0 {
		goto a2
	}
	eN = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, k, ch)
	a = m.M
	g = eN
a3:
	if g != 0 {
		goto a4
	}
	cj = 0
	aB = cj
	aC = k
	aD = cj
	aE = 404
a5:
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dj
	if dj != 0 {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dy = aB
	dz = aC
	dA = aD
	dB = aE
	goto aA
a0:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		f = ce
		e = b
		goto b
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	f = cg
	e = b
	goto b
a1:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto X
	}
	eI = m.G8
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cc, eJ)
	a = m.M
	if eK != 0 {
		goto a6
	}
	i = 404
	goto c
X:
	cd = Fn1770(m, aW)
	a = m.M
	if cd != 0 {
		k = cd
		goto W
	}
	i = 404
	goto c
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	eO = m.Env.PyObject_GetAttr(m, k, ch)
	a = m.M
	g = eO
	goto a3
a4:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	aX = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		cp = aX
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto x
	}
	cp = co
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 404
		goto c
	}
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10])))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	eS = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aY, eS)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		l = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	l = ab
Z:
	eW = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[15])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cw == 0 {
		goto ba
	}
	eY = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	h = eY
bb:
	if h != 0 {
		goto bc
	}
	C = l
	K = 0
	L = d
	N = 405
	goto q
j:
	dh = m.G1
	Fn1768(m, dh+39516, al, dh+1169)
	a = m.M
	ao = 0
	ap = ak
	aq = b
	ar = d
	goto G
aa:
	ak = 0
	al = 405
	goto j
a9:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bd
	}
	eT = m.G8
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cu = Fn1770(m, aY)
	a = m.M
	if cu == 0 {
		goto aa
	}
	l = cu
	goto Z
ba:
	eZ = m.Env.PyObject_GetAttr(m, l, cv)
	a = m.M
	h = eZ
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cA = 0
	c = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto y
	}
	aZ = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		cD = aZ
		goto bf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC
bf:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		ak = cA
		al = 405
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = m.G12
	if ac != e2 {
		goto bg
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G12
	if cF != e3 {
		goto bh
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(f8, f9) == 0 {
		goto a
	}
d:
	c3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[10])))
	ba = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[12])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if ag == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		q = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	q = ag
ac:
	fM = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13])))
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if c8 == 0 {
		goto bj
	}
	fO = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, q, c7)
	a = m.M
	ah = fO
bk:
	if ah != 0 {
		goto bl
	}
	O = c
	P = q
	Q = d
	R = 407
	goto u
k:
	ak = c
	al = 406
	goto j
l:
	ao = aj
	ap = c
	aq = b
	ar = d
	goto G
ad:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	aj = df
	goto l
a:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[12])))
	x = Fn1763(m, fR)
	a = m.M
	if x != 0 {
		goto bm
	}
	ak = c
	al = 409
	goto j
e:
	if B == 0 {
		goto a
	}
	goto d
r:
	B = int32(uint32(aA) >> 31)
	goto e
z:
	if af == 0 {
		goto a
	}
	if ad&2 != 0 {
		goto bn
	}
	c2 = af
bo:
	aA = c2
	goto r
bp:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = fF - fG
	goto z
f:
	if w < 0 {
		goto k
	}
	B = w
	goto e
A:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a8
	goto f
g:
	cZ = 0
	p = m.Env.PyObject_RichCompare(m, d, c, cZ)
	a = m.M
	if p == cZ {
		goto k
	}
	fA = m.G33
	if p == fA {
		goto ae
	}
	fB = m.G34
	if p == fB {
		goto ae
	}
	fC = m.G5
	if p != fC {
		goto bq
	}
ae:
	fD = m.G33
	az = base.B2i32(p == fD)
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		w = az
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		w = az
		goto f
	}
	a8 = az
	a9 = p
	goto A
bg:
	fb = m.G11
	if ac != fb {
		goto bs
	}
	if d == c {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G11
	if cK != fc {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != a1 {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto a
	}
	if ae == 1 {
		goto bp
	}
	cQ = ae<<2 + 8
	a3 = d + cQ
	a4 = c + cQ
	a5 = ae
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = fd - fe
	if uint32(a5) < 2 {
		af = a6
		goto z
	}
	cR = -4
	if a6 == 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		a5 = a5 + -1
		goto bw
	}
	af = a6
	goto z
bh:
	e4 = m.G11
	if cF != e4 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto bx
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(T, base.F64_convert_i32_s(e5*(1-a0&3))) == 0 {
		goto a
	}
	goto d
bx:
	if uint64(base.I64_reinterpret_f64(T)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_lt(T, float64(0)) == 0 {
		goto a
	}
	goto d
by:
	cG = a0 & 3
	if base.F64_ge(T, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cG) {
		goto a
	}
	if base.F64_lt(T, float64(1.073741824e+09)) != 0 {
		goto d
	}
bA:
	cH = 0
	n = m.Env.PyObject_RichCompare(m, d, c, cH)
	a = m.M
	if n == cH {
		goto k
	}
	e6 = m.G33
	if n == e6 {
		goto af
	}
	e7 = m.G34
	if n == e7 {
		goto af
	}
	e8 = m.G5
	if n != e8 {
		goto bB
	}
af:
	e9 = m.G33
	ax = base.B2i32(n == e9)
bC:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ax
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ == 0 {
		a8 = ax
		a9 = n
		goto A
	}
	w = ax
	goto f
bz:
	if cG == 0 {
		goto d
	}
	if base.F64_gt(T, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	fa = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = fa
	goto bC
bs:
	fm = m.G15
	if ac != fm {
		goto bD
	}
	if d == c {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G15
	if fn != fo {
		goto g
	}
	cW = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if cW != -1 {
		goto bE
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto k
	}
bE:
	B = int32(uint32(cW) >> 31)
	goto e
bt:
	ff = m.G12
	if cK != ff {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a7) {
		goto bF
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(U, base.F64_convert_i32_s(fg*(1-a7&3))) != 0 {
		goto d
	}
	goto a
bu:
	cL = 3
	a2 = ad & cL
	cM = a1 & cL
	if !(uint32(a2) <= uint32(cM)) {
		aA = -1
		goto r
	}
	if !(uint32(cM) <= uint32(a2)) {
		aA = 1
		goto r
	}
	cN = 3
	cO = int32(uint32(ad) >> (uint(cN) % 32))
	cP = (cO - int32(uint32(a1)>>(uint(cN)%32))) * (1 - a2)
	if cP != 0 {
		aA = cP
		goto r
	}
	ae = cO
	goto bv
bF:
	if uint64(base.I64_reinterpret_f64(U)<<1) < 18437736874454810624 {
		goto bG
	}
	if base.F64_gt(U, float64(0)) == 0 {
		goto a
	}
	goto d
bG:
	cS = a7 & 3
	if base.F64_ge(U, float64(0)) == 0 {
		goto bH
	}
	if 1 < uint32(cS) {
		goto d
	}
	if base.F64_lt(U, float64(1.073741824e+09)) != 0 {
		goto a
	}
bI:
	cT = 0
	o = m.Env.PyObject_RichCompare(m, d, c, cT)
	a = m.M
	if o == cT {
		goto k
	}
	fh = m.G33
	if o == fh {
		goto ag
	}
	fi = m.G34
	if o == fi {
		goto ag
	}
	fj = m.G5
	if o != fj {
		goto bJ
	}
ag:
	fk = m.G33
	ay = base.B2i32(o == fk)
bK:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		w = ay
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV == 0 {
		a8 = ay
		a9 = o
		goto A
	}
	w = ay
	goto f
bH:
	if cS == 0 {
		goto a
	}
	if base.F64_gt(U, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bI
bJ:
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ay = fl
	goto bK
bD:
	fq = m.G17
	if ac != fq {
		goto bL
	}
	if d == c {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = m.G17
	if cX != fr {
		goto bM
	}
	fs = Fn1864(m, d, c)
	a = m.M
	B = fs
	goto e
bL:
	fv = m.G25
	if ac != fv {
		goto g
	}
	if d == c {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G25
	if cY != fw {
		goto bN
	}
	fx = Fn1866(m, d, c)
	a = m.M
	B = fx
	goto e
bM:
	ft = m.G25
	if cX != ft {
		goto g
	}
	fu = Fn1865(m, d, c)
	a = m.M
	B = fu
	goto e
bN:
	fy = m.G17
	if cY != fy {
		goto g
	}
	fz = Fn1867(m, d, c)
	a = m.M
	B = fz
	goto e
bq:
	fE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	az = fE
	goto br
bn:
	c2 = 0 - af
	goto bo
ah:
	ak = c
	al = 407
	goto j
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bO
	}
	fJ = m.G8
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c5, fK)
	a = m.M
	if fL == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c6 = Fn1770(m, ba)
	a = m.M
	if c6 == 0 {
		goto ah
	}
	q = c6
	goto ac
bj:
	fP = m.Env.PyObject_GetAttr(m, q, c7)
	a = m.M
	ah = fP
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		aj = ah
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da == 0 {
		df = ah
		dg = q
		goto ad
	}
	aj = ah
	goto l
bm:
	fS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[15])))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dc == 0 {
		goto bP
	}
	fU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, x, db)
	a = m.M
	ai = fU
bQ:
	if ai != 0 {
		goto bR
	}
	aB = c
	aC = x
	aD = d
	aE = 409
	goto a5
bP:
	fV = m.Env.PyObject_GetAttr(m, x, db)
	a = m.M
	ai = fV
	goto bQ
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		aj = ai
		goto l
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		aj = ai
		goto l
	}
	df = ai
	dg = x
	goto ad
aQ:
	fZ = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	am = fZ
	goto aR
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		f = am
		e = b
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		f = am
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = am
	e = b
	goto b
aE:
	f3 = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	an = f3
	goto aF
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		f = an
		e = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		f = an
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = an
	e = b
	goto b
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g6 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 77850
	fg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ch = J + 7019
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
	cj = J + 26280
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	fh = m.G26
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, J+98397, b)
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
	Fn2491(m, cs+74843, 12, cs+843)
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
	Fn2491(m, eB+74843, l, eB+843)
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
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[21])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[22])))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[23])))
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
	eZ = Fn2580(m, l3, l1+l2<<2, b+128, ba, b+160, l2, a4, eY+77850, ba)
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
	am = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[21])))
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
	an = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 99017
	e6 = m.G26
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, ap+98397, b+96)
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
	av = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[21])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[21])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[21])))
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
	ch = J + 7679
	goto ax
ay:
	ci = 1
	goto az
aA:
	cj = J + 99017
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
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+62800)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	aG = 31
	fE = m.G39
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	X = Fn2482(m, fF, b+132, -2147483647, aF)
	a = m.M
	if X == aF {
		q = aF
		r = c
		s = aG
		goto b
	}
	Y = 0
	Fn2524(m, X, Y, Y)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[25])))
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
	g2 = Fn2583(m)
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
	er = 26280
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eq + er
	g3 = m.G39
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eq+49410, b+80)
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
	fH = m.G33
	if e == fH {
		goto aa
	}
	fI = m.G34
	if e == fI {
		goto aa
	}
	fJ = m.G5
	if e != fJ {
		goto bu
	}
aa:
	fK = m.G33
	cN = base.B2i32(e == fK)
bv:
	if cN != 0 {
		goto bw
	}
	fL = m.G33
	if d == fL {
		goto ab
	}
	fM = m.G34
	if d == fM {
		goto ab
	}
	fN = m.G5
	if d != fN {
		goto bx
	}
ab:
	fO = m.G33
	cQ = base.B2i32(d == fO)
by:
	if cQ == 0 {
		goto bz
	}
bw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	aI = 39
	fR = m.G26
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	Z = Fn2482(m, fS, b+132, -2147483647, aH)
	a = m.M
	if Z == aH {
		q = aH
		r = c
		s = aI
		goto b
	}
	aa = 0
	Fn2524(m, Z, aa, aa)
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
	fT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[29])))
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
	fV = m.G8
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cV, fW)
	a = m.M
	if fX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cW = Fn2498(m, bp)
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
	o = Fn2482(m, ac, c5, c6, c7)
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
	f4 = m.G16
	if dc == f4 {
		goto bH
	}
	f5 = m.G22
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
	gh = m.G33
	if g == gh {
		goto aj
	}
	gi = m.G34
	if g == gi {
		goto aj
	}
	gj = m.G5
	if g != gj {
		goto bK
	}
aj:
	gk = m.G33
	dB = base.B2i32(g == gk)
bL:
	if dB == 0 {
		goto bM
	}
	gl = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[30])))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[31])))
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
	f8 = m.G39
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+98481, b+48)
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
	dl = 26280
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk + dl
	gb = m.G39
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dk+49410, b+64)
	a = m.M
bW:
	P = 0
	Q = 41
	R = dj
	S = o
	goto g
bX:
	dl = 99017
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
	gg = Fn2581(m, gf)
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
	dN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[32])))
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
	gp = m.G15
	if dF == gp {
		goto b2
	}
	gq = m.G5
	if B != gq {
		dG = m.G1
		gr = *(*int32)(unsafe.Add(a, uint32(dF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
		gs = m.G26
		gt = *(*int32)(unsafe.Add(a, uint32(gs)))
		gu = m.Env.PyErr_Format(m, gt, dG+26051, b+32)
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
	gv = m.G39
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ah = Fn2482(m, gw, b+132, -2147483647, dH)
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
	Fn2524(m, ah, dK, dK)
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
	gB = m.G33
	if t == gB {
		goto ap
	}
	gC = m.G34
	if t == gC {
		goto ap
	}
	gD = m.G5
	if t != gD {
		goto b3
	}
ap:
	gE = m.G33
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
	dT = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[32])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[33])))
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
	ai = Fn2582(m, F, dU, dU)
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
	Fn2524(m, ai, dX, dX)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[34])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[35])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[36])))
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
	er = 99017
	goto bt
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2825(m, j)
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
	Fn2983(m)
	a = m.M
	Fn2814(m, fd+14995, g, fd+3024)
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
	hF = Fn2951(m)
	a = m.M
	if hF != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if E != 0 {
		goto aC
	}
	e2 = 26280
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	hG = m.G39
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, e1+49410, b+80)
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
	ht = m.G22
	hu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[37])))
	if hs != ht {
		goto aE
	}
	hv = Fn3025(m, aW, bM)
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
	gs = m.G22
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[38])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[40])))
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
	gC = m.G16
	if dk == gC {
		goto aN
	}
	gD = m.G22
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
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[41])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[42])))
	cD = m.Env.PyObject_VectorcallMethod(m, fU, b+104, int32(-2147483647), cC)
	a = m.M
	Fn2790(m, aH)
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[43])))
	cw = Fn2962(m, aF, fR)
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
	fK = m.G33
	if t == fK {
		goto W
	}
	fL = m.G34
	if t == fL {
		goto W
	}
	fM = m.G5
	if t != fM {
		goto a0
	}
W:
	fN = m.G33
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
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.Env.PyErr_SetString(m, fj, fh+35711)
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[38])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[40])))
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
	fo = m.G16
	if b3 == fo {
		goto a7
	}
	fp = m.G22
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
	ak = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[44])))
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
	fs = m.G39
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+98481, b+48)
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
	cc = 26280
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	fv = m.G39
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cb+49410, b+64)
	a = m.M
	av = bb
	aw = ca
	ax = i
	goto g
bg:
	cc = 99017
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
	fA = Fn2950(m, fz, 2)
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
	fE = m.G12
	if bf == fE {
		goto o
	}
	fF = m.G11
	if bf != fF {
		goto bi
	}
	if p == ak {
		aF = w
		goto n
	}
	goto o
bi:
	fG = m.G15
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
	Fn2934(m, l1, b+96, b+92, b+88)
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[45])))
	cF = m.Env.PyObject_VectorcallMethod(m, fW, b+104, int32(-2147483647), bi)
	a = m.M
	Fn2790(m, aI)
	a = m.M
	if cF == bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cF
	fX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2790(m, fX)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2790(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2790(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	f0 = m.G1
	cG = 1098
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[44])))
	cH = Fn2962(m, f1, f2)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[46])))
	cI = Fn2962(m, f4, f5)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	F = m.Env.PyObject_VectorcallMethod(m, f7, b+104, int32(-2147483646), int32(0))
	a = m.M
	Fn2790(m, aK)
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
	gj = m.G33
	if F == gj {
		goto ag
	}
	gk = m.G34
	if F == gk {
		goto ag
	}
	gl = m.G5
	if F != gl {
		goto bo
	}
ag:
	gm = m.G33
	el = base.B2i32(F == gm)
	goto J
bk:
	bj = 0
	Fn2790(m, bj)
	a = m.M
	Fn2790(m, bj)
	a = m.M
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn2935(m, l1, f9)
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
	Fn2790(m, gb)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2936(m, l1, gd, ge, gf)
	a = m.M
	j = l0
	l = b
	goto b
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2936(m, l1, gg, gh, gi)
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
	gn = m.G22
	if cS == gn {
		goto br
	}
	gp = m.G16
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
	g6 = Fn2951(m)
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
	ek = 26280
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej + ek
	g7 = m.G39
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, ej+49410, b+32)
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
	gu = m.G37
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn2838(m, c1, gv)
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
	gG = m.G39
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, gF+98481, b)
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
	ds = 26280
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	gJ = m.G39
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, dr+49410, b+16)
	a = m.M
	R = h
	S = u
	T = d
	U = br
	goto e
bD:
	ds = 99017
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
	gO = Fn2950(m, gN, 2)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[49])))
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
	gX = m.G33
	if s == gX {
		goto ao
	}
	gY = m.G34
	if s == gY {
		goto ao
	}
	gZ = m.G5
	if s != gZ {
		goto bG
	}
ao:
	g0 = m.G33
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
	ek = 99017
	goto bv
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ha = m.G22
	if eo == ha {
		goto bJ
	}
	hb = m.G16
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
	he = m.G22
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
	Fn2790(m, hl)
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
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hm
	bL = 0
	hn = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[51])))
	Q = m.Env.PyObject_VectorcallMethod(m, hn, b+104, int32(-2147483646), bL)
	a = m.M
	Fn2790(m, aV)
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
	eJ = Fn2938(m, Q, ho)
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
	eB = Fn3020(m, l0, hk, b+100)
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
	hg = m.G37
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn2838(m, ey, hh)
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
	Fn2836(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a8 = b
	goto r
bR:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hr = Fn2946(m, hp, hq)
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
		hy = Fn3026(m, aW, hx)
		a = m.M
		V = hy
		goto I
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[52])))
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
	eP = Fn3020(m, l0, hC, b+100)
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
	Fn2836(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a8 = b
	goto r
aC:
	e2 = 99017
	goto aD
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e3, b, aR, bE, aS, aT, bF, aU, bG, aV, bH, e4, e5, e6, aW int32
	var bI, bJ, e7, ac, bK, ad, bL, e8, bM, e9, bN, ae, fa, aX, fb, aY int32
	var bO, bP, aZ, bQ, a0, bR, a1, bS, fc, af, bT, fd, bU, fe, bV, J int32
	var ff, bW, bX, fg, fh, fi, q, ag, bY, K, B, n, fj, a2, u, fk int32
	var bZ, a3, b0, a4, b1, fl, g, ah, h, fm, fn, fo, fp, b2, b3, b4 int32
	var fq, ai, fr, aj, fs, ft, i, b5, b6, fu, fv, L, b7, a5, b8, b9 int32
	var ca, cb, a6, fw, fx, f, cc, cd, fy, fz, r, ce, fA, fB, a7, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ak, a8, a9, cn, v, co, cp, al, cq int32
	var cr, cs, ct, cu, cv, am, C, an, cw, cx, k, s, cy, ao, cz, cA int32
	var cB, cC, cD, ap, cE, cF, t, ba, cG, D, cH, E, cI, o, c, cJ int32
	var fC, bb, fD, N, cK, cL, fE, fF, fG, cM, d, fH, fI, fJ, fK, cN int32
	var fL, cO, bc, cP, bd, be, cQ, cR, bf, cS, fM, O, cT, bg, bh, cU int32
	var fN, cV, bi, F, fO, fP, fQ, aq, bj, cW, bk, cX, fR, cY, bl, cZ int32
	var fS, c0, P, bm, fT, ar, c1, c2, fU, fV, as, c3, c4, c5, c6, c7 int32
	var c8, at, c9, e, da, db, fW, bn, fX, Q, dc, dd, fY, fZ, f0, de int32
	var l, df, f1, f2, w, dg, f3, f4, G, dh, di, dj, dk, dl, dm, f5 int32
	var f6, bo, bp, dn, do, dp, dq, H, dr, ds, x, f7, y, dt, bq, du int32
	var dv, dw, dx, dy, dz, dA, dB, br, dC, dD, dE, z, au, f8, dF, f9 int32
	var ga, bs, dG, dH, bt, dI, dJ, bu, dK, dL, dM, dN, dO, av, dP, dQ int32
	var dR, dS, dT, dU, dV, aw, bv, bw, bx, by, bz, R, S, T, U, V int32
	var W, X, ax, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, p, bA int32
	var gb, d7, d8, bB, d9, Y, ea, bC, eb, Z, aa, ec, ed, ee, ef, ay int32
	var eg, eh, ei, ej, ek, el, I, az, aA, gc, gd, aB, em, en, eo, ep int32
	var eq, er, A, es, aC, et, eu, ev, ew, ex, ey, aD, ez, eA, aE, eB int32
	var eC, aF, eD, eE, eF, j, aG, eG, eH, aH, eI, eJ, aI, eK, eL, aJ int32
	var eM, eN, aK, eO, eP, eQ, aL, ge, gf, gg, aM, eR, eS, aN, eT, eU int32
	var aO, eV, eW, aP, eX, eY, aQ, eZ, e0, e1, ab int32
	var e2, gh, gi, gj int64
	_, _, _, _, _ = ff, fi, fV, gd, gg
	bD = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	aR = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bD {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto k
	}
	if aS == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 26280
	ff = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	bW = J + 7019
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	if l2 < 2 {
		goto aM
	}
	bX = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	fg = m.G26
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, J+98397, b)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	e1 = m.G1
	Fn3770(m, e1+56114, 173, e1+3699)
	a = m.M
	ab = 0
h:
	m.G0 = b + 144
	return ab
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aM == 0 {
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto g
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 26280
	ge = m.G26
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, aL+98397, b+32)
	a = m.M
	goto k
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(n)+92))
	a2 = fj
aO:
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	if u == 0 {
		goto aP
	}
	fk = m.G5
	if u != fk {
		goto aQ
	}
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bZ != 0 {
		a2 = bZ
		goto aO
	}
	a3 = 0
	g = a3
	ah = a3
	h = a3
aR:
	fm = m.G33
	if q == fm {
		goto ae
	}
	fn = m.G34
	if q == fn {
		goto ae
	}
	fo = m.G5
	if q != fo {
		goto aS
	}
ae:
	fp = m.G33
	b4 = base.B2i32(q == fp)
aT:
	fq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[56])))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if b4 == 0 {
		goto aU
	}
	if aj == 0 {
		goto aV
	}
	fs = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	i = fs
aW:
	b5 = 183
	if i != 0 {
		goto aX
	}
	k = 0
	s = b5
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ao == cy {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	if k == cB {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	if t != 0 {
		goto aY
	}
	cG = 0
	o = cG
	c = cG
s:
	cJ = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[58])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if N == 0 {
		goto aZ
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		d = N
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cK + 1
	d = N
af:
	if c == d {
		ar = 1
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto u
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fJ&64 == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < cN {
		goto ag
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fL&64 == 0 {
		goto ag
	}
	cO = 1
	if c == d {
		O = cO
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bc == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= cP {
		goto a1
	}
	cT = 0
a2:
	ar = cT
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	if t == 0 {
		goto ai
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fU == o {
		goto ai
	}
	fV = m.Env.PyException_SetTraceback(m, t, o)
	a = m.M
ai:
	as = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = t
	if as == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if ar == at {
		A = s
		goto c
	}
	c9 = m.G1
	Fn3770(m, c9+56114, s, c9+3699)
	a = m.M
	Fn3884(m, n, b+136, b+140, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a3:
	db = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[59])))
	fX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bn, fX)
	a = m.M
	if Q == 0 {
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		l = Q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc + 1
	l = Q
aj:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
a5:
	f1 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[60])))
	if w == 0 {
		dl = e
		goto a6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dg + 1
a7:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[61])))
	G = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), w)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if G != 0 {
		goto a8
	}
	dl = 0
a6:
	dm = 0
	bv = l
	bw = dm
	bx = 190
	by = dm
	bz = dl
am:
	R = bv
	S = 0
	T = bw
	U = bx
	V = by
	W = bz
a9:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if V == ax {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d6)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = bA
	if p == bA {
		goto ba
	}
	gb = m.G5
	if p != gb {
		goto bb
	}
ba:
	if p == 0 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto D
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	eb = 0
	Z = eb
	aa = eb
	ec = bA
bc:
	Fn3884(m, X, b+128, b+124, b+120)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ef = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ec
	if ay == 0 {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto F
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if Z == 0 {
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto ao
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if gc == I {
		goto ao
	}
	gd = m.Env.PyException_SetTraceback(m, aA, I)
	a = m.M
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = aA
	if aB == 0 {
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto H
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	if az == 0 {
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	if I == 0 {
		A = U
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eq {
		A = U
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = er
	if er != 0 {
		A = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = U
c:
	es = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ah
	if aC == 0 {
		goto J
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aD == 0 {
		goto M
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto M
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aE == 0 {
		goto N
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eB {
		goto N
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eC
	if eC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aF == 0 {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	eF = m.G1
	Fn3770(m, eF+56114, A, eF+3699)
	a = m.M
	j = 0
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto P
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto Q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto R
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto R
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eL
	if eL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eM {
		goto S
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eN
	if eN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		ab = j
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		ab = j
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		ab = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ab = j
	goto h
Z:
	switch l2 + -2 {
	case 0:
		bP = 1
		goto ap
	case 1:
		goto bd
	default:
		goto aJ
	}
aa:
	e4 = m.G1
	e5 = Fn3867(m, l3, l1+l2<<2, b+64, b+96, l2, aS, e4+56144)
	a = m.M
	if e5 < 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e6 != 0 {
		goto be
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		ad = bJ
		goto bg
	}
	e7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[62])))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = ac
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		ae = bL
		goto bi
	}
	e8 = m.G34
	bM = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bM {
		goto bj
	}
	e9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(e9))) = bM + 1
bj:
	bN = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	ae = bN
bi:
	if 1 < uint32(l2) {
		q = ae
		ag = ad
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fa == 0 {
		eQ = l2
		goto ad
	}
	aX = l2 + 1
	if aX == 2 {
		q = ae
		ag = ad
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if fb == 0 {
		eQ = aX
		goto ad
	}
	q = ae
	ag = ad
	goto i
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto aa
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto ab
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto ac
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	if bP == 0 {
		goto bp
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
bp:
	fc = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[62])))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bT + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	fd = m.G34
	bU = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bU {
		goto bs
	}
	fe = m.G34
	*(*int32)(unsafe.Add(a, uint32(fe))) = bU + 1
bs:
	bV = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	q = bV
	ag = af
	goto i
bd:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	bP = 0
	goto ap
aK:
	bW = J + 7679
	goto aL
aM:
	bX = 2
	goto aN
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 + 1
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
bv:
	fl = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	g = a4
	ah = u
	h = fl
	goto aR
aq:
	aw = 0
	bv = aw
	bw = aw
	bx = 189
	by = aw
	bz = aw
	goto am
ar:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = dV
	goto a
aS:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aT
	}
	k = b2
	s = 182
	goto b
j:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto as
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	k = am
	s = an
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ah
	if al == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if h == 0 {
		j = v
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		j = v
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		j = v
		goto a
	}
	dV = v
	goto ar
bw:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 == 0 {
		am = a6
		C = L
		an = cb
		goto j
	}
	cn = a6
	v = a9
	co = L
	goto at
aU:
	if aj == 0 {
		goto bx
	}
	fw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	f = fw
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	cc = 185
	if f != 0 {
		goto bz
	}
	k = 0
	s = cc
	goto b
aV:
	ft = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	i = ft
	goto aW
aX:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b6 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	L = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7 < 1073741824 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
V:
	if L != 0 {
		goto bC
	}
	k = 0
	s = b5
	goto b
bB:
	a5 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b9 = a5
bE:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto V
bD:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8
	goto bE
bC:
	cb = 183
	a6 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a6 != 0 {
		goto bw
	}
	am = 0
	C = L
	an = cb
	goto j
bx:
	fx = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	f = fx
	goto by
bz:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
bF:
	fy = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	fz = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r == 0 {
		goto bG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bH:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[65])))
	a7 = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto au
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		goto av
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto aw
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a7 == 0 {
		k = cj
		s = cc
		goto b
	}
	cm = 0
	ak = m.Env.PyList_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if ak != 0 {
		goto bI
	}
	k = cm
	s = 186
	goto b
bG:
	am = f
	C = f
	an = 185
	goto j
bI:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if a8 != 0 {
		cn = ak
		v = a8
		co = a7
		goto at
	}
	am = 0
	C = ak
	an = 185
	goto j
aY:
	D = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cH + 1
bJ:
	E = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	if E == 0 {
		o = 0
		c = D
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cI {
		o = E
		c = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cI + 1
	o = E
	c = D
	goto s
aZ:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ax
	}
	fE = m.G8
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cL, fF)
	a = m.M
	if fG != 0 {
		goto bK
	}
	A = 188
	goto c
ax:
	cM = Fn3773(m, bb)
	a = m.M
	if cM != 0 {
		d = cM
		goto af
	}
	A = 188
	goto c
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
u:
	fT = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ar = fT
	goto t
ag:
	if cN&67108864 == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= bg {
		goto bL
	}
	bm = 0
ay:
	ar = bm
	goto t
d:
	cT = O
	goto a2
a0:
	bf = c
bM:
	if bf == 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cS != d {
		bf = cS
		goto bM
	}
	O = cO
	goto d
a1:
	bd = bc + 16
	be = cP + -1
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = base.B2i32(cQ == d)
	if cQ == d {
		O = cR
		goto d
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bO
	}
	O = cR
	goto d
bN:
	fM = m.G30
	O = base.B2i32(d == fM)
	goto d
bL:
	bh = d + 16
	cU = bg
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c == fN {
		goto bQ
	}
	cV = cU + -1
	if cV != 0 {
		bh = bh + 4
		cU = cV
		goto bP
	}
	bi = 0
bR:
	F = *(*int32)(unsafe.Add(a, uint32(d+16+bi<<2)))
	fO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if fQ&64 == 0 {
		goto e
	}
	aq = 1
	if c == F {
		P = aq
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bj == 0 {
		goto bS
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if cW < 1 {
		goto e
	}
	bk = bj + 16
	cX = cW
bT:
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fR == F {
		P = aq
		goto f
	}
	cY = cX + -1
	if cY == 0 {
		goto e
	}
	bk = bk + 4
	cX = cY
	goto bT
bQ:
	bm = 1
	goto ay
f:
	bm = P
	goto ay
bU:
	P = 0
	goto f
e:
	c0 = bi + 1
	if c0 != bg {
		bi = c0
		goto bR
	}
	goto bU
bS:
	bl = c
bV:
	if bl == 0 {
		goto bW
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if cZ != F {
		bl = cZ
		goto bV
	}
	P = aq
	goto f
bW:
	fS = m.G30
	if F == fS {
		P = aq
		goto f
	}
	goto e
a4:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bX
	}
	fY = m.G8
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dd, fZ)
	a = m.M
	if f0 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	de = Fn3773(m, bn)
	a = m.M
	if de == 0 {
		goto aq
	}
	l = de
	goto aj
a8:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f6 = m.G32
	if f5 == f6 {
		goto bY
	}
	H = l
	dr = b + 68
	ds = -2147483648
	x = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	f7 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[66])))
	if y == 0 {
		dC = H
		dD = G
		dE = x
		goto b0
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
b1:
	bq = m.Env.PyObject_Vectorcall(m, H, dr, ds, y)
	a = m.M
	if x == 0 {
		goto W
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto W
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto aA
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	if bq != 0 {
		goto b2
	}
	br = 0
	dC = br
	dD = br
	dE = br
b0:
	bv = dC
	bw = dD
	bx = 189
	by = dE
	bz = 0
	goto am
bY:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dn + 1
b3:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
b4:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto aC
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	H = bo
	dr = b + 64
	ds = 1
	x = bp
	goto bZ
b2:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		au = 0
		R = au
		S = bq
		T = au
		U = 189
		V = au
		W = au
		goto a9
	}
	f8 = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < dF {
		goto b5
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = dF + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bq
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ga
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		goto aG
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ah
	if av == 0 {
		goto X
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto Y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if h == 0 {
		j = z
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dT {
		j = z
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU != 0 {
		j = z
		goto a
	}
	dV = z
	goto ar
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
b6:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if Y != 0 {
		goto b7
	}
	bC = 0
aH:
	Z = bC
	aa = bB
	ec = p
	goto bc
b7:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		bC = Y
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ea + 1
	bC = Y
	goto aH
}
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4014(m, l0)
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
	hi = m.G37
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
	Fn4099(m, eI, b+44, b+76, b+72)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 43988
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	W = m.Env.PyObject_CallFunction(m, hx, e2+26280, b)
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
	Fn4004(m, e8+85870, af, e8+3083)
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
	Fn3986(m, s)
	a = m.M
	Fn3986(m, Y)
	a = m.M
	Fn3986(m, k)
	a = m.M
	if l == 0 {
		O = k
		goto d
	}
	g4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[67])))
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
	ff = m.G26
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+60006)
	a = m.M
	bz = aW
	bA = bN
	goto t
aQ:
	fh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[68])))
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
	fl = m.G22
	if bQ == fl {
		goto aU
	}
	fm = m.G16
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
	Fn4004(m, dO+85193, 67, dO+3083)
	a = m.M
	Fn4099(m, l1, b+64, b+56, b+60)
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
	gV = m.G33
	if p == gV {
		goto ag
	}
	gW = m.G34
	if p == gW {
		goto ag
	}
	gX = m.G5
	if p != gX {
		goto a1
	}
ag:
	gY = m.G33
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
	Fn4030(m, g0, g1, g2, g3)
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
	fq = m.G22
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
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[69])))
	bb = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[70])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[71])))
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
	fx = m.G8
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
	fu = m.G37
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn4035(m, cg, fv)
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
	bc = Fn4006(m, bb)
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
	fG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[73])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[74])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[75])))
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
	ac = Fn3997(m, K, ax, aw)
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
	e = Fn3997(m, N, aB, aC)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[76])))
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
	m.Env.PyErr_SetString(m, fZ, fX+4693)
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
	gJ = Fn4034(m, gI, b+68)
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
	Fn4098(m, e)
	a = m.M
	j = -1
	goto b
bv:
	f0 = m.G5
	de = Fn4019(m, e, f0, b+68)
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
	dq = Fn4019(m, f, gE, b+68)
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
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+60133)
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[76])))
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
	m.Env.PyErr_SetString(m, gA, gy+4693)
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
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+98746, b+16)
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
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+44266, b+32)
	a = m.M
	j = -1
	goto b
aw:
	f3 = m.G61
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[77])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[77])))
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
	gs = m.G62
	gt = m.G1
	if bq == gs {
		goto ay
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[76])))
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
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+12836)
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
	gT = m.G28
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+47128)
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
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+12836)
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
	hb = m.G28
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+47128)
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
	ho = m.G30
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
	hu = m.G30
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
func Fn4265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4129(m, l0)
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
	Fn4261(m)
	a = m.M
	Fn4118(m, eF+10451, ag, eF+924)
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
	Fn4254(m, g, b+52, b+36, b+40)
	a = m.M
	f8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[78])))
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
	W = Fn4114(m, ae, dM, dN)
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
	dV = Fn4258(m, l0, W, b+60)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[79])))
	be = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[80])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[78])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[81])))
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
	db = Fn4258(m, l0, z, b+60)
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
	fz = m.G33
	if k == fz {
		goto af
	}
	fA = m.G34
	if k == fA {
		goto af
	}
	fB = m.G5
	if k != fB {
		goto aS
	}
af:
	fC = m.G33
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
	Fn4147(m, fE, F, G, H)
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
	Fn4102(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	Fn4102(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn4102(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn4260(m, aa, b+20, b+16, b+12)
	a = m.M
	Fn4254(m, aa, b+32, b+28, b+24)
	a = m.M
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[78])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cb == v {
		goto aV
	}
	e8 = m.G33
	e9 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, aU, ca, e8)
	a = m.M
	cc = e9
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4259(m, aa, fc, fd, fe)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 <= cc {
		goto aX
	}
	Fn4102(m, cd)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	ff = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4102(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4102(m, fg)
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
	Fn4118(m, cs+10431, cr, cs+924)
	a = m.M
	Fn4254(m, N, b+44, b+56, b+48)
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
	cz = Fn4258(m, l0, w, b+60)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[82])))
	if b3 == 0 {
		goto a7
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[82]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+911108+b5<<2+712)))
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
	eL = m.G26
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+35803)
	a = m.M
	d = l1
	e = bk
	goto a
a8:
	eN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[83])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[84])))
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
	J = Fn4114(m, Z, bG, bH)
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
	bO = Fn4258(m, l0, J, b+60)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[85])))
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
	Fn4147(m, aa, cd, fn, fo)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = 74
	goto aY
aU:
	fh = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[78])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cg == 0 {
		goto bp
	}
	fj = m.G33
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
	fa = m.G33
	fb = m.Env.PyObject_SetAttr(m, aU, ca, fa)
	a = m.M
	cc = fb
	goto aW
bp:
	fl = m.G33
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
	fs = m.Env.Py_EnterRecursiveCall(m, fr+12836)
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
	fv = m.G28
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m.Env.PyErr_SetString(m, fw, fu+47128)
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
	fJ = m.Env.Py_EnterRecursiveCall(m, fI+12836)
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
	fM = m.G28
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+47128)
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
	f2 = m.G8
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
	bf = Fn4121(m, be)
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
func Fn4865(m *base.Module, l0 int32, l1 int32) int32 {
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
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	b9 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[87])))
	A = Fn4599(m, fI, b, 1)
	a = m.M
	if A == b9 {
		goto g
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[86])))
	f = Fn4600(m, A, fK)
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[88])))
	if fM == cc {
		goto ah
	}
	cd = 133
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[89])))
	ce = Fn4866(m, f, fO)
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
	fT = m.G42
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
	Fn4607(m, fs+68780, aG, fs+1913)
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
	fP = m.G42
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bk = 0
	Fn4641(m, fQ, bk, bk, bk)
	a = m.M
	aI = cd
	p = f
	goto ai
h:
	cA = m.G1
	Fn4607(m, cA+68780, aI, cA+1913)
	a = m.M
	Fn4867(m, ak, b+28, b+24, b+20)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[90])))
	R = Fn4599(m, f6, b, 1)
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
	fX = m.G30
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
	fY = m.G30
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
	fZ = m.G30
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[86])))
	h = Fn4600(m, R, f8)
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
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[92])))
	B = Fn4599(m, gd, b, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[91])))
	u = Fn4600(m, B, gf)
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
	gi = Fn4868(m, T, D)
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
	Fn4607(m, aR+68780, 143, aR+1913)
	a = m.M
	Fn4867(m, aL, b+16, b+12, b+8)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[93])))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[94])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[95])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[93])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[96])))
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
	aU = Fn4603(m, U, aS, aT, dK)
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
	gH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[93])))
	bM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[96])))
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
	at = Fn4603(m, gN, b+4, -2147483647, bN)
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
	gp = m.G30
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
	gt = m.G8
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dw, gu)
	a = m.M
	if gv == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dx = Fn4614(m, bH)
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
	gC = m.G8
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dE, gD)
	a = m.M
	if gE == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dF = Fn4614(m, bJ)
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
	gJ = m.G8
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, dV, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dW = Fn4614(m, bM)
	a = m.M
	if dW == 0 {
		goto aA
	}
	ae = dW
	goto aw
bA:
	au = 0
	gO = m.G5
	Fn4641(m, at, au, au, gO)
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
	gR = Fn4868(m, Y, G)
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
	Fn4607(m, a4+68780, F, a4+1913)
	a = m.M
	Fn4867(m, aK, b+8, b+12, b+16)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[93])))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[94])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[95])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[93])))
	bY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[97])))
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
	a7 = Fn4603(m, Z, a5, a6, eH)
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
	hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[93])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[97])))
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
	aC = Fn4603(m, hl, b+4, -2147483647, b2)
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
	gX = m.G30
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
	g1 = m.G8
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, et, g2)
	a = m.M
	if g3 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eu = Fn4614(m, bW)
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
	ha = m.G8
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, eB, hb)
	a = m.M
	if hc == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eC = Fn4614(m, bY)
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
	hh = m.G8
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, eS, hi)
	a = m.M
	if hj == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eT = Fn4614(m, b1)
	a = m.M
	if eT == 0 {
		goto aM
	}
	ah = eT
	goto aI
bS:
	aD = 0
	hm = m.G5
	Fn4641(m, aC, aD, aD, hm)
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
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g0 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 7821
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 26280
	eN = m.G26
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aN+98397, b+48)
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
	Fn9099(m, eH+7794, 977, eH+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 7821
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 26280
	gX = m.G26
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98397, b+80)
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
	gh = m.G33
	if e == gh {
		goto N
	}
	gi = m.G34
	if e == gi {
		goto N
	}
	gj = m.G5
	if e != gj {
		goto aB
	}
N:
	gk = m.G33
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
	Fn9099(m, em+7794, af, em+1117)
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
	eR = Fn9199(m, l3, bP, b+112, bi, b+128, l2, aM, eQ+7821, bi)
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
	eM = Fn9199(m, l3, bP, b+112, be, b+128, l2, aM, eL+7821, be)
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
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[101])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[101])))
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
	cb = Fn9252(m, d, h)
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
	e8 = m.G11
	e9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[103])))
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
	fs = m.G11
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
	Fn9066(m, fD)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	Fn9066(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	fE = m.G39
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn9097(m, ai, fF)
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
	Fn9098(m, ai, D, C, E)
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
	cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[104])))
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
	ff = m.G12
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
	fb = m.G11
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
	fA = m.G26
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+62991, b+32)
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
	Fn9099(m, bw+7794, 983, bw+1117)
	a = m.M
	Fn9200(m, ai, b+156, b+152, b+148)
	a = m.M
	cI = 0
	fH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	T = Fn9222(m, d, fH, cI)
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
	U = Fn9208(m, c, s, s, b+144, s, s, s, s)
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[105])))
	cL = Fn9236(m, U, fJ)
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
	cO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[104])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[106])))
	j = Fn9080(m, fV)
	a = m.M
	if j == bB {
		aT = bB
		goto n
	}
	cU = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[103])))
	V = Fn9222(m, d, fX, cU)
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
	Fn9066(m, fR)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9066(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9066(m, fT)
	a = m.M
	Fn9098(m, ai, D, C, E)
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
	t = Fn9208(m, c, H, H, b+140, H, H, H, H)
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
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[107])))
	fZ = m.G5
	if bC == fZ {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	f1 = m.G15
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
	ao = Fn9083(m, J, aS, aR, c6)
	a = m.M
	Fn9066(m, an)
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
	Fn9136(m, ao, X, X, X)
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
	ge = m.G26
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+62991, b+16)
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
	f = Fn9313(m, e, az, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dv = 992
	if f == az {
		goto am
	}
	gl = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[108])))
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
	gp = m.G15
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
	dD = Fn9218(m, gz)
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
	g = Fn9313(m, e, -1, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g == 0 {
		goto am
	}
	gA = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[102])))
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
	gD = m.G15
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
	dO = Fn9218(m, gN)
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
	gQ = m.G26
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+62991, b)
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[109])))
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
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, eu, b, ev, aU, aV, bg, aW, ew, ex, B, am, ey, ez, eA, an int32
	var bh, c, o, bi, eB, aX, eC, V, bj, ao, eD, eE, eF, bk, bl, bm int32
	var eG, eH, eI, bn, aY, bo, C, eJ, bp, eK, bq, eL, eM, h, aZ, ap int32
	var br, bs, eN, bt, eO, bu, eP, eQ, aq, eR, bv, eS, bw, eT, eU, O int32
	var eV, eW, a0, a1, bx, by, bz, bA, W, P, bB, bC, eX, eY, bD, eZ int32
	var bE, bF, a2, bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, bP, e0, bQ int32
	var e1, bR, e2, e3, X, as, a3, e4, bS, e5, bT, e6, e7, at, v, e8 int32
	var bU, e9, bV, fa, fb, D, fc, bW, fd, bX, fe, ff, Q, fg, fh, E int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, fi, b8, fj, b9, fk, fl int32
	var ca, au, cb, cc, Y, fm, a4, F, fn, cd, a5, ce, a6, cf, fo, G int32
	var f, g, fp, cg, fq, ch, fr, fs, d, av, ci, cj, ft, a7, fu, Z int32
	var ck, cl, fv, fw, fx, cm, p, fy, cn, fz, co, fA, fB, w, cp, cq int32
	var cr, fC, a8, fD, aa, cs, ct, fE, fF, fG, cu, q, fH, cv, fI, cw int32
	var fJ, fK, R, cx, cy, cz, cA, fL, fM, ab, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, aw, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ac, ad int32
	var ae, cU, ax, cV, cW, cX, ay, az, aA, cY, cZ, H, I, aB, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, fN, aC, J, x, fO, c8, fP, fQ, fR, fS int32
	var fT, a9, c9, ba, da, fU, db, bb, dc, fV, fW, bc, dd, e, de, fX int32
	var df, fY, dg, fZ, f0, r, aD, dh, di, f1, bd, f2, af, dj, dk, f3 int32
	var f4, f5, dl, s, f6, dm, f7, dn, f8, f9, K, do, dp, dq, dr, ds int32
	var dt, du, dv, ga, gb, gc, ag, dw, dx, aE, dy, dz, dA, dB, dC, aF int32
	var dD, dE, dF, aG, dG, dH, dI, dJ, dK, dL, dM, gd, dN, ge, dO, gf int32
	var gg, i, dP, gh, gi, gj, gk, aH, dQ, dR, dS, dT, dU, be, gl, gm int32
	var ah, dV, dW, dX, dY, dZ, d0, d1, aI, aJ, aK, d2, d3, d4, d5, aL int32
	var S, d6, d7, gn, gp, gq, gr, gs, gt, T, y, d8, aM, d9, ea, eb int32
	var ec, ai, ed, ee, t, u, aN, aO, aP, j, k, l, n, aQ, ef, eg int32
	var eh, ei, z, L, A, aj, aR, ej, ek, el, em, en, eo, aS, ep, eq int32
	var er, U, N, aT, es, et, ak, al int32
	var gu int64
	_, _ = eA, eF
	bf = 0
	eu = m.G0
	b = eu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	ev = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	if l3 == bf {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto d
	}
	if aU == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 12583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 99017
	eD = m.G26
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ao+98397, b)
	a = m.M
d:
	bo = m.G1
	Fn9099(m, bo+12556, 1060, bo+1117)
	a = m.M
	ak = 0
	al = b
f:
	m.G0 = al + 128
	return ak
k:
	aT = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if aT == 0 {
		ak = U
		al = N
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		ak = U
		al = N
		goto f
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		ak = U
		al = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = U
	al = N
	goto f
e:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if aR == 0 {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto l
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < el {
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	if em != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(L)+116))
	if aS == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	er = m.G1
	Fn9099(m, er+12556, aj, er+1117)
	a = m.M
	U = 0
	N = L
	goto k
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	if l == 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = j
	L = b
	A = k
	aj = n
	goto e
g:
	j = aN
	k = aO
	l = 0
	n = aP
	goto b
a:
	aN = 0
	aO = t
	aP = u
	goto g
K:
	eJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[111])))
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bq == 0 {
		goto az
	}
	eL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, C, bp)
	a = m.M
	h = eL
aA:
	aZ = 1062
	ap = 0
	if h == ap {
		t = ap
		u = aZ
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	eN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[112])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bu == 0 {
		goto aB
	}
	eP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	aq = eP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	if aq == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eR = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[113])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bw == 0 {
		goto aD
	}
	eT = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	O = eT
aE:
	if O == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eW = m.G32
	if eV == eW {
		goto aF
	}
	W = h
	P = 0
	bB = b + 64 | 4
	bC = -2147483644
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bD = 0
	eZ = Fn9083(m, W, bB, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eZ
	if P == bD {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar != 0 {
		goto aH
	}
	bM = 0
	z = bM
	L = b
	A = bM
	aj = 1062
	goto e
aI:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto P
	}
	eG = m.G8
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, bm, eH)
	a = m.M
	if eI != 0 {
		goto aJ
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	t = bn
	u = 1062
	goto a
aK:
	if B == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bi = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[115])))
	aX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[116])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if V == o {
		goto aI
	}
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	C = V
	goto K
I:
	if l2 != 1 {
		goto ay
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	c = an
	goto r
J:
	aW = 0
	ew = m.G1
	ex = Fn9199(m, l3, l1+l2<<2, b+64, aW, b+60, l2, aU, ew+12583, aW)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ex < aW {
		goto aK
	}
	if l2 != 0 {
		c = B
		goto r
	}
	if B != 0 {
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 12583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 99017
	ey = m.G26
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, am+98397, b+32)
	a = m.M
	goto d
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto J
P:
	aY = Fn9102(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	if aY != 0 {
		C = aY
		goto K
	}
	t = 0
	u = 1062
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
az:
	eM = m.Env.PyObject_GetAttr(m, C, bp)
	a = m.M
	h = eM
	goto aA
aB:
	eQ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	aq = eQ
	goto aC
aD:
	eU = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	O = eU
	goto aE
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
aO:
	by = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = by + 1
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	W = a0
	P = a1
	bB = b + 64
	bC = 5
	goto aG
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aQ:
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[112])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bR == 0 {
		goto aR
	}
	e2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	X = e2
aS:
	as = 1064
	a3 = 0
	if X != 0 {
		goto aT
	}
	j = c
	k = 0
	l = a3
	n = as
	goto b
aR:
	e3 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	X = e3
	goto aS
aT:
	e4 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[113])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if bT == 0 {
		goto aU
	}
	e6 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	at = e6
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	if at != 0 {
		goto aW
	}
	j = c
	k = X
	l = a3
	n = as
	goto b
aU:
	e7 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	at = e7
	goto aV
aW:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v == 0 {
		j = c
		k = X
		l = a3
		n = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = X
	e8 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[117])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bV == 0 {
		goto aX
	}
	fa = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	D = fa
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto S
	}
	fc = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[118])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bX == 0 {
		goto aZ
	}
	fe = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	Q = fe
a0:
	if Q == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	b7 = 1063
	if E != 0 {
		goto a1
	}
	aN = b4
	aO = 0
	aP = b7
	goto g
aX:
	fb = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	D = fb
	goto aY
S:
	j = c
	k = 0
	l = v
	n = as
	goto b
aZ:
	ff = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	Q = ff
	goto a0
a1:
	fi = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[120])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if b9 == 0 {
		goto a2
	}
	fk = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, E)
	a = m.M
	ca = fk
a3:
	au = 0
	if ca < au {
		j = au
		k = au
		l = au
		n = b7
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto X
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a4 = fm
a4:
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	if F == 0 {
		goto a5
	}
	fn = m.G5
	if F != fn {
		goto a6
	}
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cd != 0 {
		a4 = cd
		goto a4
	}
	a5 = 0
	G = a5
	f = a5
	g = a5
a7:
	fp = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[120])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if ch == 0 {
		goto a8
	}
	fr = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	d = fr
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	av = 0
	if d == av {
		ac = av
		ad = av
		ae = av
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
ba:
	cj = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[115])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[121])))
	fu = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a7, fu)
	a = m.M
	if Z == 0 {
		goto bb
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		p = Z
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
	p = Z
Y:
	fy = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[122])))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if co == 0 {
		goto bc
	}
	fA = m.T0[co].(func(*base.Module, int32, int32) int32)(m, p, cn)
	a = m.M
	w = fA
bd:
	if w != 0 {
		goto be
	}
	ac = p
	ad = 0
	ae = d
s:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == cU {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	if ac == cX {
		H = ad
		I = ae
		goto u
	}
	ay = ac
	az = ad
	aA = ae
bf:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cY {
		H = az
		I = aA
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cZ
	if cZ != 0 {
		H = az
		I = aA
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = az
	I = aA
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	if H == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	fN = m.G74
	aC = 1067
	if c7 == 0 {
		y = aC
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	x = *(*int32)(unsafe.Add(a, uint32(fN)))
	if J == x {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if c8&67108864 == 0 {
		goto bg
	}
	fP = Fn9110(m, J, x)
	a = m.M
	bc = fP
Z:
	if bc == 0 {
		y = aC
		goto h
	}
y:
	dd = m.G1
	Fn9099(m, dd+12556, 1067, dd+1117)
	a = m.M
	Fn9200(m, Y, b+124, b+120, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bh:
	fX = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[123])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dg == 0 {
		goto bi
	}
	fZ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	r = fZ
bj:
	aD = 1069
	if r != 0 {
		goto bk
	}
	dh = 0
	aI = dh
	aJ = dh
	aK = aD
z:
	d2 = aI
	d3 = aJ
	d4 = aK
	d5 = 0
bl:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	Fn9066(m, d5)
	a = m.M
	Fn9066(m, d3)
	a = m.M
	Fn9066(m, d2)
	a = m.M
	Fn9209(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn9200(m, aL, b+112, b+108, b+104)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9098(m, aL, gn, gp, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9112(m, aL, gr, gs, gt)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	y = d4
h:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = G
	if aM == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ai = 0
	if g == ai {
		t = ai
		u = y
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		t = ai
		u = y
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		t = ai
		u = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = ai
	u = y
	goto a
a2:
	fl = m.Env.PyObject_SetAttr(m, c, b8, E)
	a = m.M
	ca = fl
	goto a3
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ce + 1
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	f = a6
	g = fo
	goto a7
a8:
	fs = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	d = fs
	goto a9
ab:
	aI = 0
	aJ = r
	aK = aD
	goto z
c:
	gd = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[124])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dO == 0 {
		goto bo
	}
	gf = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	i = gf
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	dP = 1072
	if i != 0 {
		goto bq
	}
	t = 0
	u = dP
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ad:
	ac = 0
	ad = cT
	ae = d
	goto s
ae:
	cT = 0
	goto ad
bb:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto br
	}
	fv = m.G8
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cl, fw)
	a = m.M
	if fx == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cm = Fn9102(m, a7)
	a = m.M
	if cm == 0 {
		goto ae
	}
	p = cm
	goto Y
bc:
	fB = m.Env.PyObject_GetAttr(m, p, cn)
	a = m.M
	w = fB
	goto bd
be:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cr = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[115])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[121])))
	fD = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a8, fD)
	a = m.M
	if aa == 0 {
		goto bs
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		q = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
	q = aa
ag:
	fH = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[125])))
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cw == 0 {
		goto bt
	}
	fJ = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, q, cv)
	a = m.M
	R = fJ
bu:
	if R != 0 {
		goto bv
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	ay = q
	az = w
	aA = d
	goto bf
ah:
	cT = w
	goto ad
bs:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	fE = m.G8
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, ct, fF)
	a = m.M
	if fG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn9102(m, a8)
	a = m.M
	if cu == 0 {
		goto ah
	}
	q = cu
	goto ag
bt:
	fK = m.Env.PyObject_GetAttr(m, q, cv)
	a = m.M
	R = fK
	goto bu
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cA = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if ab == aw {
		ac = aw
		ad = aw
		ae = cH
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if f == cM {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if G == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS == 0 {
		goto ac
	}
	goto c
bg:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+84))
	if -1 < fR {
		goto i
	}
	if -1 < c8 {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fS&1073741824 == 0 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fT&64 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a9 == 0 {
		goto bx
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c9 < 1 {
		y = aC
		goto h
	}
	ba = a9 + 16
	da = c9
by:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fU == x {
		goto y
	}
	db = da + -1
	if db == 0 {
		y = aC
		goto h
	}
	ba = ba + 4
	da = db
	goto by
i:
	fW = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bc = fW
	goto Z
bx:
	bb = J
bz:
	if bb == 0 {
		goto bA
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dc != x {
		bb = dc
		goto bz
	}
	goto y
bA:
	fV = m.G30
	bc = base.B2i32(x == fV)
	goto Z
bi:
	f0 = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	r = f0
	goto bj
bk:
	di = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[115])))
	bd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[123])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bd, f2)
	a = m.M
	if af == 0 {
		goto bB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		s = af
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dj + 1
	s = af
ao:
	f6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[127])))
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if dn == 0 {
		goto bC
	}
	f8 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, s, dm)
	a = m.M
	K = f8
bD:
	if K == 0 {
		aI = s
		aJ = r
		aK = aD
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dq = 0
	dr = Fn9235(m, r, K)
	a = m.M
	if dr < dq {
		d2 = dq
		d3 = r
		d4 = aD
		d5 = K
		goto bl
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto aq
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if dr == 0 {
		goto bE
	}
	ga = m.Env.PyThreadState_Get(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9112(m, ga, gb, e, gc)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	aI = ag
	aJ = ag
	aK = 1070
	goto z
bB:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bF
	}
	f3 = m.G8
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, dk, f4)
	a = m.M
	if f5 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dl = Fn9102(m, bd)
	a = m.M
	if dl == 0 {
		goto ab
	}
	s = dl
	goto ao
bC:
	f9 = m.Env.PyObject_GetAttr(m, s, dm)
	a = m.M
	K = f9
	goto bD
bE:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto E
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == dC {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = G
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	if aG == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if g == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto c
	}
	goto ac
bo:
	gg = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	i = gg
	goto bp
bq:
	gh = m.G33
	if i == gh {
		goto au
	}
	gi = m.G34
	if i == gi {
		goto au
	}
	gj = m.G5
	if i != gj {
		goto bG
	}
au:
	gk = m.G33
	dR = base.B2i32(i == gk)
bH:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if dR == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
bI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483647), be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ah != 0 {
		goto bJ
	}
	t = be
	u = 1073
	goto a
bG:
	aH = 0
	dQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dQ < aH {
		j = aH
		k = aH
		l = aH
		n = dP
		goto b
	}
	dR = dQ
	goto bH
j:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		U = dZ
		N = b
		goto k
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	U = d1
	N = b
	goto k
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY
	if dY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto j
}
