//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p72"
	"unsafe"
)

func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, eU, b, bT, bl, bm, bU, bn, bV, bo, eV, eW, bW, eX, bX, eY int32
	var bY, aK, eZ, bp, e0, bq, bZ, br, b0, e1, b1, e2, b2, aL, e3, e4 int32
	var e5, T, u, f, b3, j, b4, A, b5, e6, b6, e7, b7, e8, e9, U int32
	var b8, b9, bs, k, ca, cb, cc, cd, ce, cf, fa, fb, cg, ch, ci, aM int32
	var aN, fc, cj, aO, fd, bt, aP, aQ, aR, ck, aS, c, aq, fe, ff, fg int32
	var cl, B, l, fh, fi, cm, fj, bu, cn, bv, co, cp, bw, bx, cq, cr int32
	var fk, fl, fm, aT, cs, ct, fn, cu, aU, fo, fp, fq, cv, p, fr, cw int32
	var by, aV, fs, ft, fu, cx, C, cy, fv, fw, cz, fx, fy, cA, cB, cC int32
	var cD, cE, ar, cF, cG, cH, cI, cJ, fz, fA, as, cK, cL, aW, cM, cN int32
	var cO, aj, d, bz, cP, cQ, cR, fB, fC, q, cS, cT, cU, g, fD, fE int32
	var fF, fG, cV, cW, cX, cY, cZ, c0, c1, c2, fH, v, aX, fI, fJ, fK int32
	var c3, r, fL, aY, fM, fN, fO, c4, D, fP, fQ, c5, fR, fS, c6, c7 int32
	var c8, c9, da, at, db, dc, dd, de, bA, fT, fU, au, df, dg, av, dh int32
	var di, fV, dj, fW, dk, fX, fY, h, bB, fZ, aw, f0, f1, bC, f2, f3 int32
	var f4, w, dl, f5, f6, f7, f8, f9, bD, dm, dn, do, ga, ax, dp, dq int32
	var gb, dr, aZ, gc, gd, ge, ds, E, dt, gf, gg, gh, du, ay, dv, dw int32
	var bE, gi, gj, az, dx, dy, a0, aA, dz, dA, dB, a1, gk, a2, dC, gl int32
	var gm, dD, dE, gn, dF, gp, dG, gq, gr, e, x, gs, dH, gt, dI, gu int32
	var gv, i, a3, dJ, dK, dL, dM, gw, dN, gx, dO, gy, gz, V, dP, dQ int32
	var dR, dS, bF, gA, aB, dT, aC, dU, dV, gB, n, dW, dX, dY, dZ, gC int32
	var gD, d0, d1, d2, gE, bG, a4, d3, F, s, d4, d5, d6, d7, gF, d8 int32
	var bH, gG, gH, W, X, Y, bI, d9, gI, gJ, gK, gL, ea, eb, a5, ec int32
	var ed, ee, ef, gM, gN, gO, gP, gQ, ak, Z, aa, G, ab, ac, ad, eg int32
	var eh, aD, H, I, J, K, ei, y, z, bJ, ej, ek, el, em, L, N int32
	var O, t, P, Q, R, en, eo, bK, bL, bM, bN, bO, bP, a6, a7, a8 int32
	var a9, ba, bb, ep, eq, aE, aF, aG, aH, ae, er, es, al, am, an, ao int32
	var et, eu, bc, bd, af, ev, ew, ex, bQ, bR, ey, ez, eA, eB, ag, ah int32
	var ai, ap, eC, eD, eE, eF, S, o, be, eG, eH, bf, eI, eJ, bg, eK int32
	var eL, eM, bh, gR, gS, gT, bi, eN, eO, bj, eP, eQ, bk, eR, eS, eT int32
	var aI, aJ int32
	var gU, gV int64
	_, _, _ = e5, gQ, gT
	bS = 0
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gV
	if l3 == bS {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto o
	}
	if bl == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 35851
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 21106
	e3 = m.G13
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aL+104387, b+16)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bj == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bk == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
q:
	eT = m.G1
	Fn702(m, eT+35823, 237, eT+1578)
	a = m.M
	aI = 0
	aJ = b
i:
	m.G0 = aJ + 112
	return aI
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh + 35851
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh + 21106
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bh+104387, b+48)
	a = m.M
	goto o
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b3 = 0
	j = m.Env.PyList_New(m, b3)
	a = m.M
	if j != 0 {
		goto ax
	}
	b4 = m.G1
	Fn702(m, b4+35823, 245, b4+1578)
	a = m.M
	S = 0
	o = b
k:
	be = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if be == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if bf == 0 {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eI {
		goto s
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eJ
	if eJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if bg == 0 {
		aI = S
		aJ = o
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eK {
		aI = S
		aJ = o
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eL
	if eL != 0 {
		aI = S
		aJ = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = S
	aJ = o
	goto i
C:
	if l2 != 2 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = bZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	e1 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < b1 {
		goto aA
	}
	e2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(e2))) = b1 + 1
aA:
	b2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	T = b2
	goto j
D:
	bo = 0
	eV = m.G1
	eW = Fn785(m, l3, l1+l2<<2, b+96, bo, b+72, l2, bl, eV+35851, bo)
	a = m.M
	if eW < bo {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		aK = bW
		goto aB
	}
	eX = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bX {
		goto aC
	}
	eY = m.G11
	*(*int32)(unsafe.Add(a, uint32(eY))) = bX + 1
aC:
	bY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	aK = bY
aB:
	if 1 < uint32(l2) {
		T = aK
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if eZ == 0 {
		eM = l2
		goto F
	}
	bp = l2 + 1
	if bp == 2 {
		T = aK
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b+72+bp<<2)))
	if e0 == 0 {
		eM = bp
		goto F
	}
	T = aK
	goto j
E:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	goto D
av:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bU + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto E
ax:
	A = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if A != 0 {
		goto aF
	}
	bQ = b3
	bR = 246
G:
	ey = m.G1
	Fn702(m, ey+35823, bR, ey+1578)
	a = m.M
	ez = bQ
	eA = b
	eB = j
aG:
	ag = 0
	ah = ez
	ai = eA
	ap = eB
t:
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if ah == 0 {
		S = ag
		o = ai
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		S = ag
		o = ai
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		S = ag
		o = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = ag
	o = ai
	goto k
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	e6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[2])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b7 == 0 {
		goto aI
	}
	e8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, u, b6)
	a = m.M
	U = e8
aJ:
	b8 = 246
	b9 = 0
	if U != 0 {
		goto aK
	}
	bs = 0
	Z = bs
	aa = bs
	G = A
	ab = bs
	ac = b8
	ad = b9
g:
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	aD = 0
	if ab == aD {
		bK = aD
		bL = Z
		bM = aa
		bN = ac
		bO = ad
		bP = aD
		goto aL
	}
	L = Z
	N = aa
	O = aD
	t = ab
	P = ac
	Q = ad
	R = aD
c:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto J
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bK = O
	bL = L
	bM = N
	bN = P
	bO = Q
	bP = R
aL:
	if bL == 0 {
		aE = bK
		aF = bM
		aG = bN
		aH = bO
		ae = bP
		goto u
	}
	a6 = bK
	a7 = bL
	a8 = bM
	a9 = bN
	ba = bO
	bb = bP
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ep {
		aE = a6
		aF = a8
		aG = a9
		aH = ba
		ae = bb
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eq
	if eq != 0 {
		aE = a6
		aF = a8
		aG = a9
		aH = ba
		ae = bb
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aE = a6
	aF = a8
	aG = a9
	aH = ba
	ae = bb
u:
	if ae == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if aE == 0 {
		bc = aF
		bd = aG
		af = aH
		goto w
	}
	al = aE
	am = aF
	an = aG
	ao = aH
x:
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		bc = am
		bd = an
		af = ao
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		bc = am
		bd = an
		af = ao
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bc = am
	bd = an
	af = ao
w:
	if af == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ev {
		goto y
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ew
	if ew != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	ex = m.G1
	Fn702(m, ex+35823, bd, ex+1578)
	a = m.M
	ez = bc
	eA = b
	eB = j
	goto aG
aI:
	e9 = m.Env.PyObject_GetAttr(m, u, b6)
	a = m.M
	U = e9
	goto aJ
K:
	em = 0
	L = ej
	N = d
	O = em
	t = c
	P = ek
	Q = em
	R = el
	goto c
a:
	bJ = 0
	L = bJ
	N = d
	O = bJ
	t = c
	P = y
	Q = bJ
	R = z
	goto c
b:
	ei = 0
	L = ei
	N = d
	O = ei
	t = H
	P = I
	Q = J
	R = K
	goto c
aK:
	k = m.Env.PyNumber_Add(m, A, U)
	a = m.M
	if k == 0 {
		ca = 0
		Z = ca
		aa = ca
		G = A
		ab = U
		ac = b8
		ad = b9
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G37
	if cf == fa {
		goto aN
	}
	fb = m.G32
	if cf != fb {
		goto aO
	}
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if cg <= 1073741823 {
		goto aP
	}
	aS = 0
	c = k
	aq = 0
z:
	fe = m.G5
	ff = m.G11
	fg = m.G12
	cl = base.B2i32(T == fg)
	B = aS
	l = 0
N:
	if aq != 0 {
		goto aQ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G37
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fh != fi {
		goto aR
	}
	if cm <= B {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fj+B<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cn < 1073741824 {
		cp = cn
		bw = bu
		goto O
	}
	bx = bu
P:
	d = bx
	bz = B + 1
aS:
	if l == 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	q = m.Env.PyObject_VectorcallMethod(m, fC, b+96, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto Q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	cU = 247
	g = 0
	if q == g {
		W = c
		X = cU
		Y = g
		goto d
	}
	fD = m.G12
	if q == fD {
		goto R
	}
	fE = m.G11
	if q == fE {
		goto R
	}
	fF = m.G5
	if q != fF {
		goto aU
	}
R:
	fG = m.G12
	cX = base.B2i32(q == fG)
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto S
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if cX != 0 {
		goto aW
	}
	if cl|(base.B2i32(T == ff)|base.B2i32(T == fe)) != 0 {
		c2 = cl
		goto T
	}
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto T
	}
	y = 249
	z = c0
	goto a
U:
	if 1073741823 < bt {
		aS = aP
		c = aQ
		aq = aR
		goto z
	}
	ck = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		aS = aP
		c = aQ
		aq = aR
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = aP
	c = aQ
	aq = aR
	goto z
aO:
	aM = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aM != 0 {
		goto aX
	}
	aN = 0
	a6 = aN
	a7 = k
	a8 = aN
	a9 = 246
	ba = aN
	bb = aN
	goto aM
aP:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	ci = 0
	bt = ch
	aP = ci
	aQ = k
	aR = ci
	goto U
aX:
	fc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	if cj == 0 {
		aO = 0
		L = k
		N = aO
		O = aO
		t = aM
		P = 246
		Q = aO
		R = aO
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = fd
	aP = -1
	aQ = aM
	aR = cj
	goto U
e:
	Z = ak
	aa = d
	G = x
	ab = e
	ac = a3
	ad = 0
	goto g
V:
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	gN = m.G1
	gO = m.G13
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, gN+52717, b)
	a = m.M
	ak = i
	goto e
W:
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		ag = a5
		ah = d
		ai = b
		ap = j
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		ag = a5
		ah = d
		ai = b
		ap = j
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ag = a5
	ah = d
	ai = b
	ap = j
	goto t
aY:
	ea = 0
	eb = m.Env.PyObject_Call(m, e, s, ea)
	a = m.M
	if eb != 0 {
		a5 = eb
		goto W
	}
	H = e
	I = 257
	J = s
	K = ea
	goto b
aZ:
	bI = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, e, s, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		a5 = d9
		goto W
	}
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		H = e
		I = bH
		J = s
		K = bI
		goto b
	}
	gJ = m.G1
	gK = m.G18
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+40250)
	a = m.M
	H = e
	I = bH
	J = s
	K = bI
	goto b
d:
	H = W
	I = X
	J = Y
	K = 0
	goto b
a0:
	gw = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[4])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dO == 0 {
		goto a1
	}
	gy = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, d, dN)
	a = m.M
	V = gy
a2:
	if V == 0 {
		ak = i
		goto e
	}
	dP = m.Env.PyObject_Size(m, V)
	a = m.M
	if dP == -1 {
		Z = i
		aa = d
		G = x
		ab = e
		ac = a3
		ad = V
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	if bF == 0 {
		goto V
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if gA == 0 {
		goto V
	}
	aB = m.Env.PyLong_FromSsize_t(m, dP)
	a = m.M
	if aB == 0 {
		ak = i
		goto e
	}
	dT = m.G5
	aC = m.Env.PySlice_New(m, aB, dT, dT)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dU {
		goto Z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dV
	if dV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	if aC == 0 {
		ak = i
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	n = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, i, aC)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if n == 0 {
		ak = i
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gD = m.G32
	if gC != gD {
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d0 <= 1073741823 {
		goto a4
	}
	F = n
B:
	s = m.Env.PyNumber_Add(m, x, F)
	a = m.M
	if s == 0 {
		ak = F
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d4 {
		goto ac
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ad
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	if d8 == 0 {
		goto aY
	}
	bH = 257
	gG = m.G1
	gH = m.Env.Py_EnterRecursiveCall(m, gG+8445)
	a = m.M
	if gH == 0 {
		goto aZ
	}
	W = e
	X = bH
	Y = s
	goto d
ae:
	dM = 0
	Z = dM
	aa = d
	G = dJ
	ab = dK
	ac = dL
	ad = dM
	goto g
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	gn = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[5])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dG == 0 {
		goto a5
	}
	gq = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, f, dF)
	a = m.M
	e = gq
a6:
	if e != 0 {
		goto a7
	}
	bQ = d
	bR = 257
	goto G
a8:
	H = c
	I = 254
	J = g
	K = 0
	goto b
l:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	fn = m.G1
	cu = 256
	aU = m.Env.PyObject_Repr(m, f)
	a = m.M
	if aU == 0 {
		aj = cu
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[6])))
	fp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fq = m.G25
	if fp == fq {
		p = aU
		goto a9
	}
	cv = Fn829(m, aU, fo)
	a = m.M
	if cv == 0 {
		aj = cu
		goto f
	}
	p = cv
a9:
	fr = m.G1
	cw = 0
	by = 256
	aV = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aV != 0 {
		goto ba
	}
	al = p
	am = l
	an = by
	ao = cw
	goto x
aQ:
	cq = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cq != 0 {
		d = cq
		bz = B
		goto aS
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto l
	}
	fk = m.G27
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn724(m, cr, fl)
	a = m.M
	if fm != 0 {
		goto bb
	}
	aT = 0
	L = aT
	N = l
	O = aT
	t = c
	P = 246
	Q = aT
	R = aT
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cp + 1
	bx = bw
	goto P
aR:
	if cm <= B {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16+B<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < co {
		bx = bv
		goto P
	}
	cp = co
	bw = bv
	goto O
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
f:
	bQ = l
	bR = aj
	goto G
ba:
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[6])))
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fu = m.G25
	if ft == fu {
		C = aV
		goto ah
	}
	cx = Fn829(m, aV, fs)
	a = m.M
	if cx != 0 {
		C = cx
		goto ah
	}
	al = p
	am = l
	an = by
	ao = cw
	goto x
ah:
	cy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	fx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cB = 25
	cC = 31
	cD = 2
	cE = 7
	ar = Fn841(m, b+96, 4, fx+fy+28, cA<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cA)>>(uint(cD)%32))&cE|(cz<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cz)>>(uint(cD)%32))&cE))
	a = m.M
	if ar == 0 {
		al = p
		am = l
		an = by
		ao = C
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	as = Fn701(m, fA, b+92, -2147483647, cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ak:
	aW = 256
	if as == 0 {
		aj = aW
		goto f
	}
	cM = 0
	Fn735(m, as, cM, cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		aj = aW
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		aj = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aj = aW
	goto f
aU:
	cV = 0
	cW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cW < cV {
		ej = q
		ek = cU
		el = cV
		goto K
	}
	cX = cW
	goto aV
T:
	if c2 != 0 {
		goto bc
	}
	fH = m.G1
	v = 250
	aX = m.Env.PyObject_Repr(m, f)
	a = m.M
	if aX == 0 {
		W = c
		X = v
		Y = g
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fK = m.G25
	if fJ == fK {
		r = aX
		goto bd
	}
	c3 = Fn829(m, aX, fI)
	a = m.M
	if c3 == 0 {
		W = c
		X = v
		Y = g
		goto d
	}
	r = c3
bd:
	fL = m.G1
	aY = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aY == 0 {
		H = c
		I = v
		J = g
		K = r
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[6])))
	fN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fO = m.G25
	if fN == fO {
		D = aY
		goto be
	}
	c4 = Fn829(m, aY, fM)
	a = m.M
	if c4 == 0 {
		H = c
		I = v
		J = g
		K = r
		goto b
	}
	D = c4
be:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	fR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c7 = 25
	c8 = 31
	c9 = 2
	da = 7
	at = Fn841(m, b+96, 3, fR+fS+26, c6<<(uint(c7)%32)>>(uint(c8)%32)+int32(uint32(c6)>>(uint(c9)%32))&da|(c5<<(uint(c7)%32)>>(uint(c8)%32)+int32(uint32(c5)>>(uint(c9)%32))&da))
	a = m.M
	if at != 0 {
		goto bf
	}
	L = 0
	N = d
	O = D
	t = c
	P = v
	Q = g
	R = r
	goto c
bc:
	fV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[10])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dk == 0 {
		goto bg
	}
	fX = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, d, dj)
	a = m.M
	h = fX
bh:
	bB = 251
	if h == 0 {
		W = c
		X = bB
		Y = g
		goto d
	}
	fZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[11])))
	f0 = m.G5
	if aw != f0 {
		goto bi
	}
	f1 = m.G5
	if h != f1 {
		goto m
	}
	ax = 1
n:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	if ax == 0 {
		goto bj
	}
	gb = m.G1
	dr = 252
	aZ = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aZ == 0 {
		W = c
		X = dr
		Y = g
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[6])))
	gd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ge = m.G25
	if gd == ge {
		E = aZ
		goto bk
	}
	ds = Fn829(m, aZ, gc)
	a = m.M
	if ds == 0 {
		W = c
		X = dr
		Y = g
		goto d
	}
	E = ds
bk:
	dt = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	gh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	du = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ay = Fn841(m, b+96, 3, gh+33, du<<25>>31+int32(uint32(du)>>2)&7)
	a = m.M
	if ay != 0 {
		goto bl
	}
	dJ = E
	dK = c
	dL = 252
	goto ae
bf:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fT = m.G26
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	au = Fn701(m, fU, b+92, -2147483647, bA)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if au == 0 {
		y = v
		z = bA
		goto a
	}
	av = 0
	Fn735(m, au, av, av)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		y = v
		z = av
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		y = v
		z = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	y = v
	z = av
	goto a
bg:
	fY = m.Env.PyObject_GetAttr(m, d, dj)
	a = m.M
	h = fY
	goto bh
bm:
	ga = m.Env.PyUnicode_Equal(m, h, aw)
	a = m.M
	ax = base.B2i32(ga != 0)
	goto n
m:
	w = m.Env.PyObject_RichCompare(m, h, aw, int32(2))
	a = m.M
	if w != 0 {
		goto bn
	}
	dl = 0
	L = h
	N = d
	O = dl
	t = c
	P = bB
	Q = g
	R = dl
	goto c
bi:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f2 = m.G23
	if bC == f2 {
		goto m
	}
	f3 = m.G24
	if bC != f3 {
		goto bo
	}
	if h != aw {
		goto m
	}
	ax = 1
	goto n
bo:
	f4 = m.G25
	if bC != f4 {
		goto m
	}
	if h != aw {
		goto bm
	}
	ax = 1
	goto n
bn:
	f5 = m.G12
	if w == f5 {
		goto ap
	}
	f6 = m.G11
	if w == f6 {
		goto ap
	}
	f7 = m.G5
	if w != f7 {
		goto bp
	}
ap:
	f8 = m.G12
	bD = base.B2i32(w == f8)
bq:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	do = 0
	if bD < do {
		ej = h
		ek = bB
		el = do
		goto K
	}
	ax = bD
	goto n
bp:
	f9 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bD = f9
	goto bq
bj:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gk = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[11])))
	if dB <= a1 {
		goto ar
	}
	if a1 <= dB>>1 {
		goto ar
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a1 + 1
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gl+a1<<2))) = a2
	B = bz
	l = d
	goto N
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	az = Fn701(m, gj, b+92, -2147483647, bE)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	a0 = 252
	if az == 0 {
		y = a0
		z = bE
		goto a
	}
	aA = 0
	Fn735(m, az, aA, aA)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dz {
		y = a0
		z = aA
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dA
	if dA != 0 {
		y = a0
		z = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	y = a0
	z = aA
	goto a
ar:
	gm = m.Env.PyList_Append(m, j, a2)
	a = m.M
	if gm != -1 {
		B = bz
		l = d
		goto N
	}
	goto a8
a5:
	gr = m.Env.PyObject_GetAttr(m, f, dF)
	a = m.M
	e = gr
	goto a6
a7:
	x = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if x == 0 {
		H = e
		I = 257
		J = g
		K = 0
		goto b
	}
	gs = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[4])))
	gt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dI == 0 {
		goto bs
	}
	gu = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, f, dH)
	a = m.M
	i = gu
bt:
	a3 = 257
	if i != 0 {
		goto a0
	}
	dJ = x
	dK = e
	dL = a3
	goto ae
bs:
	gv = m.Env.PyObject_GetAttr(m, f, dH)
	a = m.M
	i = gv
	goto bt
a1:
	gz = m.Env.PyObject_GetAttr(m, d, dN)
	a = m.M
	V = gz
	goto a2
au:
	if 1073741823 < bG {
		F = a4
		goto B
	}
	d3 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		F = a4
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = a4
	goto B
a3:
	d2 = m.Env.PySequence_Tuple(m, n)
	a = m.M
	if d2 != 0 {
		goto bu
	}
	Z = 0
	aa = d
	G = x
	ab = e
	ac = a3
	ad = n
	goto g
a4:
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	bG = d1
	a4 = n
	goto au
bu:
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = gE
	a4 = d2
	goto au
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, eb, b, aE, aF, aG, be, ec, ed, bf, ee, bg, ef, bh, h, eg int32
	var ac, d, bi, aH, bj, aI, aJ, eh, aK, ei, ej, ek, el, ad, em, en int32
	var eo, ae, ep, eq, er, bk, bl, es, aL, et, K, bm, bn, eu, ev, ew int32
	var ex, ey, bo, f, ez, bp, eA, bq, eB, eC, i, af, br, eD, eE, aM int32
	var aN, bs, bt, bu, bv, bw, C, L, bx, by, bz, bA, bB, bC, eF, eG int32
	var eH, aO, ag, bD, D, bE, eI, aP, eJ, N, bF, bG, eK, eL, eM, bH int32
	var j, eN, eO, aQ, aR, bI, bJ, bK, bL, bM, O, bN, E, s, bO, bP int32
	var bQ, bR, eP, bS, eQ, eR, P, Q, bT, bU, aS, aT, bV, bW, ah, p int32
	var t, ai, bX, bY, bZ, b0, b1, b2, b3, u, b4, eS, aU, eT, R, b5 int32
	var b6, eU, eV, eW, b7, k, eX, eY, aV, aW, b8, b9, ca, cb, v, F int32
	var cc, cd, eZ, e0, w, ce, e, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, e1, e2, cr, e3, aX, e4, S, cs, ct, e5, e6, e7, cu int32
	var l, e8, e9, aY, aZ, cv, cw, cx, cy, cz, T, G, cA, c, cB, cC int32
	var cD, cE, cF, fa, a0, fb, U, cG, cH, fc, fd, fe, cI, q, cJ, aj int32
	var cK, cL, ff, a1, fg, V, cM, cN, fh, fi, fj, cO, g, fk, cP, fl int32
	var cQ, fm, fn, H, fo, fp, a2, a3, cR, cS, cT, cU, I, cV, W, cW int32
	var ak, cX, cY, cZ, c0, c1, c2, c3, c4, n, r, c5, fq, a4, fr, X int32
	var c6, c7, fs, ft, fu, c8, c9, da, db, fv, o, fw, fx, a5, a6, dc int32
	var dd, de, df, J, dg, x, dh, fy, y, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, Y, a7, a8, a9, ba, dt, du, al, am, an, ao, dv int32
	var dw, ap, aq, ar, dx, dy, dz, z, A, B, dA, dB, dC, dD, as, Z int32
	var dE, dF, dG, dH, bb, dI, dJ, dK, dL, aa, at, dM, dN, au, dO, dP int32
	var av, dQ, dR, aw, dS, dT, ax, dU, dV, ay, dW, dX, bc, dY, fz, fA int32
	var fB, fC, fD, az, dZ, d0, aA, d1, d2, aB, d3, d4, aC, d5, d6, aD int32
	var d7, d8, d9, ab int32
	var ea, fE, fF, fG int64
	_, _, _, _ = el, eo, er, fD
	bd = 0
	eb = m.G0
	b = eb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	aE = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fG
	if l3 == bd {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 104795
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ad+104387, b+16)
	a = m.M
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto h
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto i
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d5 {
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6
	if d6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d8
	if d8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
k:
	d9 = m.G1
	Fn1782(m, d9+55471, 230, d9+798)
	a = m.M
	ab = 0
d:
	m.G0 = b + 160
	return ab
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto c
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto c
l:
	dY = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(bc)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	fB = m.G13
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, dY+91793, b+80)
	a = m.M
	goto b
H:
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		ab = aa
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		ab = aa
		goto d
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = aa
	goto d
J:
	aa = 0
	at = dL
	goto H
K:
	dK = m.G1
	Fn1782(m, dK+55471, dI, dK+798)
	a = m.M
	dL = dJ
	goto J
q:
	dI = 252
	dJ = bb
	goto K
r:
	dI = 254
	dJ = D
	goto K
L:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	if Z == 0 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dH
	if dH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	aa = dD
	at = D
	goto H
N:
	dD = 0
	as = dB
	Z = dC
	goto L
a:
	dA = m.G1
	Fn1782(m, dA+55471, A, dA+798)
	a = m.M
	dB = z
	dC = B
	goto N
O:
	z = dy
	A = dz
	B = 0
	goto a
P:
	dy = u
	dz = 257
	goto O
t:
	z = e
	A = 261
	B = 0
	goto a
Q:
	z = e
	A = 262
	B = c
	goto a
u:
	z = e
	A = 263
	B = c
	goto a
e:
	dx = m.G1
	Fn1782(m, dx+55471, ap, dx+798)
	a = m.M
	dB = aq
	dC = ar
	goto N
R:
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		ap = al
		aq = am
		ar = ao
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dw
	if dw != 0 {
		ap = al
		aq = am
		ar = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ap = al
	aq = am
	ar = ao
	goto e
S:
	if Y == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	if a9 == 0 {
		ap = a7
		aq = a8
		ar = ba
		goto e
	}
	al = a7
	am = a8
	an = a9
	ao = ba
	goto R
w:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = m.G22
	if fw == fx {
		goto aA
	}
	J = o
	dg = b + 128 | 4
	x = 0
	dh = -2147483648
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	fy = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[18])))
	if y == 0 {
		dr = J
		ds = x
		goto aC
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = di + 1
aD:
	dj = m.Env.PyObject_Vectorcall(m, J, dg, dh, y)
	a = m.M
	if x == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto x
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto T
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if dj != 0 {
		dD = dj
		as = n
		Z = r
		goto L
	}
	dq = 0
	dr = dq
	ds = dq
aC:
	Y = dr
	a7 = 264
	a8 = n
	a9 = ds
	ba = r
	goto S
aE:
	if 1073741823 < af {
		goto V
	}
	da = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	db = m.G1
	Fn1782(m, db+55471, 252, db+798)
	a = m.M
	fv = m.G5
	dL = fv
	goto J
f:
	bE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[19])))
	aP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aP, eJ)
	a = m.M
	if N == 0 {
		goto aF
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		j = N
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
	j = N
W:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = m.G22
	if eN == eO {
		goto aG
	}
	bM = -2147483646
	O = j
	bN = b + 132
	E = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	s = Fn1776(m, O, bN, bM)
	a = m.M
	if E == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if s == 0 {
		goto r
	}
	eP = m.G5
	if d == eP {
		u = s
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bS + 1
aI:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G22
	if eQ == eR {
		goto aJ
	}
	ah = b + 132
	p = 0
	t = d
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bX = Fn1776(m, t, ah, ai)
	a = m.M
	if p == 0 {
		goto A
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto A
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto Z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if bX != 0 {
		goto aK
	}
	dy = s
	dz = 256
	goto O
aa:
	if 1073741823 < aO {
		D = ag
		goto f
	}
	bD = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		D = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = ag
	goto f
aL:
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[19])))
	aL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	et = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aL, et)
	a = m.M
	if K == 0 {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		f = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bm + 1
	f = K
ab:
	ez = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[22])))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bq == 0 {
		goto aN
	}
	eB = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, f, bp)
	a = m.M
	i = eB
aO:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto aE
	}
	if 1073741823 < af {
		goto ac
	}
	br = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eE = m.G22
	if eD == eE {
		goto aP
	}
	bw = b + 132
	C = 0
	L = i
	bx = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	by = Fn1776(m, L, bw, bx)
	a = m.M
	if C == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto ad
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	eF = m.G5
	if by == 0 {
		bb = eF
		goto q
	}
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aO = eH
	ag = by
	goto aa
aR:
	bk = aI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	aO = bk
	ag = h
	goto aa
aS:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 104795
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ae+104387, b+48)
	a = m.M
	goto b
F:
	if l2 != 1 {
		goto az
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 55621
	ei = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ei
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aK+91793, b)
	a = m.M
	goto b
G:
	ec = m.G1
	ed = Fn1884(m, l3, l1+l2<<2, b+128, b+96, l2, aF, ec+55621)
	a = m.M
	if ed < 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf != 0 {
		h = bf
		goto aT
	}
	ee = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bg {
		goto aU
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bg + 1
aU:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	h = bh
aT:
	if l2 != 0 {
		goto aV
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg == 0 {
		goto aS
	}
aV:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		goto aW
	}
	bc = b + 128 | 4
	goto l
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < be {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = be + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	goto G
aW:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d == 0 {
		bc = b + 128 | 8
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		bc = b + 128 | 12
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aH {
		aI = aH
		goto aY
	}
	bj = aH + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	aI = bj
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eh = m.G5
	if h == eh {
		goto aL
	}
	if aI <= 1073741823 {
		goto aR
	}
	D = h
	goto f
aM:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aZ
	}
	eu = m.G17
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.G5
	ex = m.Env.PyErr_GivenExceptionMatches(m, bn, ev)
	a = m.M
	if ex == 0 {
		bb = ew
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ey = m.G5
	bo = Fn1785(m, aL)
	a = m.M
	if bo == 0 {
		bb = ey
		goto q
	}
	f = bo
	goto ab
aN:
	eC = m.Env.PyObject_GetAttr(m, f, bp)
	a = m.M
	i = eC
	goto aO
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto ae
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	bw = b + 128
	C = aN
	L = aM
	bx = 2
	goto aQ
aF:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto a2
	}
	eK = m.G17
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bG, eL)
	a = m.M
	if eM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bH = Fn1785(m, aP)
	a = m.M
	if bH == 0 {
		goto r
	}
	j = bH
	goto W
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bJ + 1
a4:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto af
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	bM = 3
	O = aQ
	bN = b + 128
	E = aR
	goto aH
Y:
	b4 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[19])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[23])))
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aU, eT)
	a = m.M
	if R == 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		k = R
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b5 + 1
	k = R
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eY = m.G22
	if eX == eY {
		goto a6
	}
	v = 0
	F = k
	cc = b + 132
	cd = -2147483647
a7:
	eZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[24])))
	if w == 0 {
		cm = v
		cn = F
		goto a8
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ce + 1
a9:
	e = m.Env.PyObject_Vectorcall(m, F, cc, cd, w)
	a = m.M
	if v == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto ah
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto ai
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if e != 0 {
		goto ba
	}
	cl = 0
	cm = cl
	cn = cl
a8:
	Y = cm
	a7 = 257
	a8 = u
	a9 = cn
	ba = 0
	goto S
aJ:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT + 1
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
bc:
	aS = 2
	aT = b + 128
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		ah = aT
		p = Q
		t = P
		ai = aS
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		ah = aT
		p = Q
		t = P
		ai = aS
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = aT
	p = Q
	t = P
	ai = aS
	goto z
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aj
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	u = bX
	goto Y
a5:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bd
	}
	eU = m.G17
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b6, eV)
	a = m.M
	if eW == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	b7 = Fn1785(m, aU)
	a = m.M
	if b7 == 0 {
		goto P
	}
	k = b7
	goto ag
a6:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b8 + 1
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b9 + 1
bf:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto ak
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	v = aW
	F = aV
	cc = b + 128
	cd = 2
	goto a7
ba:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	cq = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+64))
	if e2 == cq {
		goto bg
	}
	n = e
	r = cq
g:
	c5 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[25])))
	fr = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fq, a4, fr)
	a = m.M
	if X == 0 {
		goto bh
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		o = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c6 + 1
	o = X
	goto w
bi:
	if 1073741823 < aj {
		goto am
	}
	c9 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	z = e
	A = 262
	B = c
	goto a
bg:
	cr = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[19])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aX, e4)
	a = m.M
	if S == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		l = S
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cs + 1
	l = S
an:
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e9 = m.G22
	if e8 == e9 {
		goto bk
	}
	cz = -2147483646
	T = l
	G = 0
	cA = b + 132
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	c = Fn1776(m, T, cA, cz)
	a = m.M
	if G == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	if c == 0 {
		goto t
	}
	cF = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[19])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a0, fb)
	a = m.M
	if U == 0 {
		goto bm
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		q = U
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cG + 1
	q = U
ap:
	cJ = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cJ == -1 {
		goto bi
	}
	if 1073741823 < aj {
		goto aq
	}
	cK = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if cJ != 0 {
		goto bn
	}
	n = e
	r = c
	goto g
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bo
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, ct, e6)
	a = m.M
	if e7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cu = Fn1785(m, aX)
	a = m.M
	if cu == 0 {
		goto t
	}
	l = cu
	goto an
bk:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cv + 1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cz = 3
	T = aY
	G = aZ
	cA = b + 128
	goto bl
bm:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto br
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cH, fd)
	a = m.M
	if fe == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cI = Fn1785(m, a0)
	a = m.M
	if cI == 0 {
		goto Q
	}
	q = cI
	goto ap
bn:
	cL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[19])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
	fg = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ff, a1, fg)
	a = m.M
	if V == 0 {
		goto bs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		g = V
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cM + 1
	g = V
as:
	fk = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[28])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cQ == 0 {
		goto bt
	}
	fm = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	H = fm
bu:
	if H != 0 {
		goto bv
	}
	al = 263
	am = e
	an = g
	ao = c
	goto R
bs:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bw
	}
	fh = m.G17
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cN, fi)
	a = m.M
	if fj == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cO = Fn1785(m, a1)
	a = m.M
	if cO == 0 {
		goto u
	}
	g = cO
	goto as
bt:
	fn = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	H = fn
	goto bu
bv:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G22
	if fo == fp {
		goto bx
	}
	I = 0
	cV = b + 132
	W = g
	cW = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	ak = Fn1776(m, W, cV, cW)
	a = m.M
	if I == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto at
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto au
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	if ak == 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		n = ak
		r = c
		goto g
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		n = ak
		r = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = ak
	r = c
	goto g
bx:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cR + 1
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cS + 1
bA:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto av
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	I = a3
	cV = b + 128
	W = a2
	cW = 2
	goto by
bh:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto aw
	}
	fs = m.G17
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_GivenExceptionMatches(m, c7, ft)
	a = m.M
	if fu != 0 {
		goto bB
	}
	z = n
	A = 264
	B = r
	goto a
aw:
	c8 = Fn1785(m, a4)
	a = m.M
	if c8 != 0 {
		o = c8
		goto w
	}
	z = n
	A = 264
	B = r
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dc {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dc + 1
bC:
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
bD:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = a5
	dg = b + 128
	x = a6
	dh = 1
	goto aB
}
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, e7, c, e8, bv, bw, b9, e9, fa, G, be, fb, fc, fd, bf, ca int32
	var g, fe, cb, ff, cc, fg, bg, fh, fi, fj, cd, ce, fk, s, fl, fm int32
	var fn, fo, cf, cg, ap, ch, ci, cj, fp, bh, fq, ck, fr, fs, bx, ft int32
	var cl, fu, fv, H, f, aD, cm, cn, co, fw, by, fx, aE, cp, cq, fy int32
	var fz, fA, cr, B, fB, fC, bz, bA, cs, ct, cu, cv, aq, aF, cw, cx int32
	var e, cy, cz, cA, cB, cC, aG, b, cD, fD, cE, fE, cF, fF, fG, ar int32
	var cG, cH, fH, fI, cI, fJ, cJ, fK, fL, x, cK, bi, cL, fM, fN, cM int32
	var cN, fO, cO, fP, cP, fQ, fR, I, cQ, cR, cS, fS, cT, fT, cU, fU int32
	var fV, J, cV, bB, t, cW, cX, u, fW, cY, fX, cZ, fY, fZ, K, c0 int32
	var f0, c1, c2, c3, c4, bj, c5, f1, f2, c6, c7, h, c8, bk, f3, f4 int32
	var c9, da, d, f5, f6, f7, f8, db, dc, bC, v, dd, f9, ga, de, df int32
	var dg, bl, dh, gb, di, j, bD, bm, C, r, gc, gd, dj, ge, bE, dk int32
	var bF, dl, bG, dm, bH, dn, do, gf, gg, gh, dp, dq, dr, ds, dt, bn int32
	var du, gi, gj, dv, dw, dx, y, bo, dy, dz, gk, dA, gl, dB, gm, gn int32
	var L, gp, dC, dD, gq, gr, gs, gt, gu, D, dE, bp, dF, gv, gw, dG int32
	var dH, dI, w, gx, dJ, gy, dK, gz, gA, N, dL, gB, dM, dN, dO, bq int32
	var dP, gC, gD, dQ, dR, dS, gE, bI, gF, aH, dT, dU, gG, gH, gI, dV int32
	var i, dW, gJ, bJ, gK, aI, dX, dY, gL, gM, gN, dZ, k, aJ, d0, z int32
	var d1, gO, d2, gP, gQ, bK, d3, gR, gS, gT, gU, d4, d5, aK, d6, d7 int32
	var d8, d9, gV, gW, bL, bM, ea, eb, ec, ed, ee, as, aL, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, br, eu, ev, aM int32
	var aN, aO, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aP, O, P, E, Q int32
	var R, S, T, U, V, W, X, ew, ex, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ey, ez, eA, eB, eC, bs, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, eD, eE, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, eF, eG, ah, aZ, ai, bt, a0, a1 int32
	var a2, a3, a4, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, l, n int32
	var o, p, q, eS, a5, a6, a7, a8, a9, ba, bb, eT, eU, aj, ak, al int32
	var am, an, ao, eV, eW, eX, eY, eZ, e0, e1, e2, b7, e3, F, A, bu int32
	var e4, e5, e6, bc, bd int32
	var gX int64
	_, _ = fd, fj
	b8 = 0
	e7 = m.G0
	c = e7 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	e8 = m.G1
	gX = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gX
	if l3 == b8 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto c
	}
	if bv == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 54789
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg + 104795
	fh = m.G13
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, bg+104387, c)
	a = m.M
c:
	e6 = m.G1
	Fn3507(m, e6+54742, 239, e6+1196)
	a = m.M
	bc = 0
	bd = c
g:
	m.G0 = bd + 80
	return bc
F:
	if s != 0 {
		goto az
	}
	b7 = 242
G:
	e3 = m.G1
	Fn3507(m, e3+54742, b7, e3+1196)
	a = m.M
	F = 0
	A = c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if bu == 0 {
		bc = F
		bd = A
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e4 {
		bc = F
		bd = A
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = e5
	if e5 != 0 {
		bc = F
		bd = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bc = F
	bd = A
	goto g
aA:
	fk = m.Env.PyObject_GetAttr(m, g, cb)
	a = m.M
	s = fk
	goto F
aB:
	if G == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
q:
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[30])))
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cc == 0 {
		goto aA
	}
	fg = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, g, cb)
	a = m.M
	s = fg
	goto F
D:
	if l2 != 1 {
		goto ay
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ca {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	g = bf
	goto q
E:
	e9 = m.G1
	fa = Fn3589(m, l3, l1+l2<<2, c+64, c+60, l2, bv, e9+54789)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fa < 0 {
		goto aB
	}
	if l2 != 0 {
		g = G
		goto q
	}
	if G != 0 {
		g = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be + 54789
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = be + 104795
	fb = m.G13
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, be+104387, c+32)
	a = m.M
	goto c
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bw
	goto E
az:
	fl = m.G12
	if s == fl {
		goto H
	}
	fm = m.G11
	if s == fm {
		goto H
	}
	fn = m.G5
	if s != fn {
		goto aE
	}
H:
	fo = m.G12
	ch = base.B2i32(s == fo)
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto I
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if ch != 0 {
		goto aG
	}
	fq = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[31])))
	if bh == 0 {
		goto aH
	}
	fr = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, ck)
	a = m.M
	bx = fr
aI:
	if bx != 0 {
		F = bx
		A = c
		goto d
	}
	b7 = 253
	goto G
h:
	if ao == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if al == 0 {
		F = aj
		A = ak
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e1 {
		F = aj
		A = ak
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e2
	if e2 != 0 {
		F = aj
		A = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	F = aj
	A = ak
	goto d
u:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = a9
	ao = ba
	goto h
a:
	eS = m.G1
	Fn3507(m, eS+54742, l, eS+1196)
	a = m.M
	a5 = 0
	a6 = c
	a7 = n
	a8 = o
	a9 = p
	ba = q
	bb = f
	goto u
J:
	eR = 0
	l = eO
	n = eR
	o = eR
	p = eP
	q = eQ
	goto a
K:
	eN = 0
	eO = 257
	eP = eN
	eQ = eN
	goto J
i:
	if ai == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	eL = m.G1
	Fn3507(m, eL+54742, bt, eL+1196)
	a = m.M
	eM = 0
	if a4 != 0 {
		a5 = eM
		a6 = aZ
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		goto u
	}
	aj = eM
	ak = aZ
	al = a0
	am = a1
	an = a2
	ao = a3
	goto h
e:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = Y
	aZ = c
	ai = Z
	bt = aa
	a0 = ac
	a1 = ad
	a2 = ae
	a3 = af
	a4 = ag
	goto i
j:
	if aT == 0 {
		ah = aQ
		aZ = c
		ai = aR
		bt = aS
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aX
		a4 = aY
		goto i
	}
	Y = aQ
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto e
k:
	eD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eD {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eE
	if eE != 0 {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aQ = at
	aR = av
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
	aX = aB
	aY = aC
	goto j
L:
	bs = 0
	at = bs
	au = eA
	av = bs
	aw = eB
	ax = eC
	ay = bs
	az = bs
	aA = b
	aB = e
	aC = f
	goto k
M:
	eA = ey
	eB = ez
	eC = 0
	goto L
N:
	b6 = 0
	Y = b6
	Z = b6
	aa = 266
	ab = u
	ac = b6
	ad = t
	ae = b
	af = e
	ag = f
	goto e
O:
	if bX == 0 {
		aQ = bW
		aR = bY
		aS = bZ
		aT = b0
		aU = b1
		aV = b2
		aW = b3
		aX = b4
		aY = b5
		goto j
	}
	at = bW
	au = bX
	av = bY
	aw = bZ
	ax = b0
	ay = b1
	az = b2
	aA = b3
	aB = b4
	aC = b5
	goto k
b:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bW = O
	bX = P
	bY = Q
	bZ = R
	b0 = S
	b1 = T
	b2 = U
	b3 = V
	b4 = W
	b5 = X
	goto O
Q:
	aP = 0
	if bO == aP {
		bW = aP
		bX = bN
		bY = aP
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		goto O
	}
	O = aP
	P = bN
	E = bO
	Q = aP
	R = bP
	S = bQ
	T = bR
	U = bS
	V = bT
	W = bU
	X = bV
	goto b
aE:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cf <= cg {
		ch = cg
		goto aF
	}
	ap = 0
	bN = ap
	bO = s
	bP = 242
	bQ = cf
	bR = ap
	bS = ap
	bT = ap
	bU = ap
	bV = ap
	goto Q
aG:
	ft = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[30])))
	if bh == 0 {
		goto aJ
	}
	fu = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, cl)
	a = m.M
	H = fu
aK:
	if H != 0 {
		goto aL
	}
	b7 = 255
	goto G
aH:
	fs = m.Env.PyObject_GetAttr(m, g, ck)
	a = m.M
	bx = fs
	goto aI
aJ:
	fv = m.Env.PyObject_GetAttr(m, g, cl)
	a = m.M
	H = fv
	goto aK
aL:
	f = Fn3584(m, H, -1, 1)
	a = m.M
	if f != 0 {
		goto aM
	}
	aD = 0
	en = H
	eo = 255
	ep = aD
	eq = aD
	er = aD
	es = aD
	et = aD
aN:
	br = 0
	O = br
	P = br
	E = en
	Q = br
	R = eo
	S = br
	T = ep
	U = eq
	V = er
	W = es
	X = et
	goto b
f:
	Fn3489(m, aO)
	a = m.M
	bN = aM
	bO = aN
	bP = 278
	bQ = v
	bR = d
	bS = h
	bT = b
	bU = e
	bV = f
	goto Q
R:
	ev = 0
	aM = ev
	aN = bC
	aO = ev
	goto f
S:
	eu = 0
	Y = eu
	Z = eu
	aa = 286
	ab = w
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
aM:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[32])))
	by = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[33])))
	fx = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, fw, by, fx)
	a = m.M
	if aE == 0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cp {
		B = aE
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cp + 1
	B = aE
U:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G22
	if fB == fC {
		goto aP
	}
	aq = 0
	aF = B
	cw = c + 68
	cx = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aq
	e = Fn3506(m, aF, cw, cx)
	a = m.M
	if aq == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if e != 0 {
		goto aR
	}
	cC = 0
	eO = 257
	eP = cC
	eQ = cC
	goto J
aO:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aS
	}
	fy = m.G17
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cq, fz)
	a = m.M
	if fA == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cr = Fn3509(m, by)
	a = m.M
	if cr == 0 {
		goto K
	}
	B = cr
	goto U
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cs + 1
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ct {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ct + 1
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	aq = bA
	aF = bz
	cw = c + 64
	cx = 2
	goto aQ
aR:
	aG = 0
	b = m.Env.PyList_New(m, aG)
	a = m.M
	if b == 0 {
		cD = 0
		l = 259
		n = cD
		o = aG
		p = cD
		q = e
		goto a
	}
	fD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[34])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cF == 0 {
		goto aV
	}
	fF = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, g, cE)
	a = m.M
	ar = fF
aW:
	if ar != 0 {
		goto aX
	}
	l = 262
	n = 0
	o = aG
	p = b
	q = e
	goto a
aV:
	fG = m.Env.PyObject_GetAttr(m, g, cE)
	a = m.M
	ar = fG
	goto aW
aX:
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	fH = m.G5
	if ar == fH {
		goto l
	}
	fI = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[34])))
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cJ == 0 {
		goto aY
	}
	fK = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, g, cI)
	a = m.M
	x = fK
aZ:
	if x != 0 {
		goto a0
	}
	l = 263
	n = 0
	o = aG
	p = b
	q = e
	goto a
l:
	fO = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[30])))
	fP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cP == 0 {
		goto a1
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, g, cO)
	a = m.M
	I = fQ
a2:
	if I != 0 {
		goto a3
	}
	l = 264
	n = 0
	o = aG
	p = b
	q = e
	goto a
aY:
	fL = m.Env.PyObject_GetAttr(m, g, cI)
	a = m.M
	x = fL
	goto aZ
a0:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cK <= bi {
		goto Y
	}
	if bi <= cK>>1 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fM+bi<<2))) = x
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto l
Y:
	fN = m.Env.PyList_Append(m, b, x)
	a = m.M
	if fN != -1 {
		goto a5
	}
	ey = x
	ez = 263
	goto M
a1:
	fR = m.Env.PyObject_GetAttr(m, g, cO)
	a = m.M
	I = fR
	goto a2
a3:
	cQ = m.Env.PyObject_Size(m, I)
	a = m.M
	if cQ == -1 {
		ey = I
		ez = 264
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	if cQ < 2 {
		h = 0
		goto m
	}
	fS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[30])))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cU == 0 {
		goto a6
	}
	fU = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, g, cT)
	a = m.M
	J = fU
a7:
	if J != 0 {
		goto a8
	}
	cV = 0
	l = 265
	n = cV
	o = cV
	p = b
	q = e
	goto a
m:
	c8 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[35])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[36])))
	f4 = m.Env.PyObject_GetOptionalAttr(m, f, f3, c+64)
	a = m.M
	if f4 != 0 {
		goto a9
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c9 {
		d = bk
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9 + 1
	d = bk
aa:
	f5 = m.G12
	if d == f5 {
		goto ab
	}
	f6 = m.G11
	if d == f6 {
		goto ab
	}
	f7 = m.G5
	if d != f7 {
		goto ba
	}
ab:
	f8 = m.G12
	dc = base.B2i32(d == f8)
bb:
	if dc == 0 {
		goto n
	}
	bC = 0
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bC {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G37
	if dd == f9 {
		goto bc
	}
	ga = m.G32
	if dd != ga {
		goto bd
	}
bc:
	de = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		j = d
		bD = de
		bm = de
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	dg = 0
	j = d
	bD = dg
	bm = dg
ac:
	C = bD
	r = 0
y:
	if bm != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G37
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gc != gd {
		goto bf
	}
	if dj <= C {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ge+C<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dk < 1073741824 {
		bG = bE
		dm = dk
		goto ad
	}
	bH = bE
ae:
	y = bH
	bo = C + 1
bg:
	if r == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	gk = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[37])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if dB == 0 {
		goto bh
	}
	gm = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, y, dA)
	a = m.M
	L = gm
bi:
	if L != 0 {
		goto bj
	}
	aM = j
	aN = 0
	aO = y
	goto f
a6:
	fV = m.Env.PyObject_GetAttr(m, g, cT)
	a = m.M
	J = fV
	goto a7
a8:
	bB = 0
	t = Fn3584(m, J, bB, bB)
	a = m.M
	if t == 0 {
		eA = J
		eB = 265
		eC = bB
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		l = 266
		n = 0
		o = t
		p = b
		q = e
		goto a
	}
	fW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[37])))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cZ == 0 {
		goto bk
	}
	fY = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, t, cY)
	a = m.M
	K = fY
bl:
	if K == 0 {
		goto N
	}
	c0 = 0
	f0 = m.Env.PyDict_SetItem(m, u, K, t)
	a = m.M
	if c0 <= f0 {
		goto bm
	}
	c1 = 0
	at = c1
	au = K
	av = c0
	aw = 266
	ax = u
	ay = c1
	az = t
	aA = b
	aB = e
	aC = f
	goto k
bk:
	fZ = m.Env.PyObject_GetAttr(m, t, cY)
	a = m.M
	K = fZ
	goto bl
bm:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c4 <= bj {
		goto ah
	}
	if bj <= c4>>1 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c5 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+bj<<2))) = u
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		h = t
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		h = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto m
ah:
	f2 = m.Env.PyList_Append(m, b, u)
	a = m.M
	if f2 == -1 {
		goto N
	}
	goto bo
a9:
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if da != 0 {
		d = da
		goto aa
	}
	l = 271
	n = 0
	o = h
	p = b
	q = e
	goto a
ba:
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= db {
		dc = db
		goto bb
	}
	l = 272
	n = d
	o = h
	p = b
	q = e
	goto a
n:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[38])))
	gs = m.Env.PyObject_HasAttrWithError(m, f, gr)
	a = m.M
	switch gs + 1 {
	case 0:
		l = 282
		n = d
		o = h
		p = b
		q = e
		goto a
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[39])))
	D = Fn3506(m, gu, c+68, -2147483647)
	a = m.M
	if D != 0 {
		goto bp
	}
	l = 283
	n = d
	o = h
	p = b
	q = e
	goto a
bd:
	bl = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bl == 0 {
		goto R
	}
	dh = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if di == dh {
		aM = bl
		aN = bC
		aO = dh
		goto f
	}
	j = bl
	bD = -1
	bm = di
	goto ac
o:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if r == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dt <= bn {
		goto aj
	}
	if bn <= dt>>1 {
		goto aj
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn + 1
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+bn<<2))) = v
br:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto n
be:
	dn = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dn != 0 {
		y = dn
		bo = C
		goto bg
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto o
	}
	gf = m.G27
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn3530(m, do, gg)
	a = m.M
	if gh != 0 {
		goto bs
	}
	aM = j
	aN = 0
	aO = r
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
	bH = bG
	goto ae
bf:
	if dj <= C {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		bH = bF
		goto ae
	}
	bG = bF
	dm = dl
	goto ad
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aj:
	gj = m.Env.PyList_Append(m, b, v)
	a = m.M
	if gj != -1 {
		goto br
	}
	dv = 0
	Y = dv
	Z = dv
	aa = 278
	ab = v
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bh:
	gn = m.Env.PyObject_GetAttr(m, y, dA)
	a = m.M
	L = gn
	goto bi
bj:
	gp = m.Env.PyDict_SetItem(m, v, L, y)
	a = m.M
	if gp != 0 {
		aM = j
		aN = L
		aO = y
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		C = bo
		r = y
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		C = bo
		r = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = bo
	r = y
	goto y
p:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto bt
	}
	l = 286
	n = d
	o = h
	p = b
	q = e
	goto a
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dE <= bp {
		goto ak
	}
	if bp <= dE>>1 {
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp + 1
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gv+bp<<2))) = D
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto p
ak:
	gw = m.Env.PyList_Append(m, b, D)
	a = m.M
	if gw != -1 {
		goto bv
	}
	dG = 0
	Y = dG
	Z = dG
	aa = 283
	ab = D
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bt:
	gx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[37])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dK == 0 {
		goto bw
	}
	gz = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, f, dJ)
	a = m.M
	N = gz
bx:
	if N == 0 {
		goto S
	}
	dL = 0
	gB = m.Env.PyDict_SetItem(m, w, N, f)
	a = m.M
	if dL <= gB {
		goto by
	}
	at = 0
	au = N
	av = dL
	aw = 286
	ax = w
	ay = d
	az = h
	aA = b
	aB = e
	aC = f
	goto k
bw:
	gA = m.Env.PyObject_GetAttr(m, f, dJ)
	a = m.M
	N = gA
	goto bx
by:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO <= bq {
		goto am
	}
	if bq <= dO>>1 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dP + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC+bq<<2))) = w
bA:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dS = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[32])))
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[40])))
	gF = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bI, gF)
	a = m.M
	if aH == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		i = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT + 1
	i = aH
ao:
	dW = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[32])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[41])))
	gK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bJ, gK)
	a = m.M
	if aI == 0 {
		goto bC
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		k = aI
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX + 1
	k = aI
ap:
	aJ = 288
	d0 = 0
	z = m.Env.PySequence_Tuple(m, b)
	a = m.M
	if z != 0 {
		goto bD
	}
	d1 = 0
	O = d1
	P = d0
	E = i
	Q = k
	R = aJ
	S = d1
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
am:
	gD = m.Env.PyList_Append(m, b, w)
	a = m.M
	if gD == -1 {
		goto S
	}
	goto bA
aq:
	en = i
	eo = 288
	ep = d
	eq = h
	er = b
	es = e
	et = f
	goto aN
B:
	l = 288
	n = d
	o = h
	p = b
	q = e
	goto a
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bE
	}
	gG = m.G17
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, dU, gH)
	a = m.M
	if gI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dV = Fn3509(m, bI)
	a = m.M
	if dV == 0 {
		goto B
	}
	i = dV
	goto ao
bC:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bF
	}
	gL = m.G17
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dY, gM)
	a = m.M
	if gN == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dZ = Fn3509(m, bJ)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	k = dZ
	goto ap
bD:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	if d2 == 0 {
		goto bG
	}
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+8445)
	a = m.M
	if gQ == 0 {
		goto bH
	}
	O = z
	P = d0
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	gV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gW = m.G22
	if gV == gW {
		goto bI
	}
	ee = c + 68
	as = 0
	aL = i
	ef = -2147483646
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = as
	eg = Fn3506(m, aL, ee, ef)
	a = m.M
	if as == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	ej = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	if eg != 0 {
		a5 = eg
		a6 = c
		a7 = d
		a8 = h
		a9 = b
		ba = e
		bb = f
		goto u
	}
	goto B
bG:
	d4 = 0
	d5 = m.Env.PyObject_Call(m, k, z, d4)
	a = m.M
	if d5 != 0 {
		aK = d5
		goto ar
	}
	O = z
	P = d4
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bH:
	bK = 0
	d3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, k, z, bK)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		aK = d3
		goto ar
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		O = z
		P = bK
		E = i
		Q = k
		R = aJ
		S = 0
		T = d
		U = h
		V = b
		W = e
		X = f
		goto b
	}
	gS = m.G1
	gT = m.G18
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+40250)
	a = m.M
	O = z
	P = bK
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eb + 1
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	ee = c + 64
	as = bM
	aL = bL
	ef = 3
	goto bJ
}
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, ee, b, ef, bf, bg, bQ, eg, eh, N, aL, ei, ej, ek, aM, bR int32
	var r, bS, el, bh, em, ai, bT, aN, en, eo, ep, bU, bV, bW, eq, er int32
	var es, bX, u, et, eu, bi, bj, bY, bZ, b0, b1, ae, aj, b2, b3, f int32
	var b4, b5, b6, b7, ev, ew, ex, ey, b8, b9, bk, ca, cb, O, cc, cd int32
	var d, ez, ce, eA, cf, eB, eC, aO, cg, eD, eE, bl, ch, eF, eG, aP int32
	var eH, ci, eI, cj, eJ, c, ck, eK, bm, eL, ak, cl, cm, eM, eN, eO int32
	var cn, v, eP, co, eQ, cp, eR, eS, y, cq, cr, cs, eT, eU, w, ct int32
	var eV, eW, eX, eY, eZ, bn, cu, cv, bo, cw, cx, af, e0, cy, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, aQ, fc, cz, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, aR, i, fo, cA, fp, cB, fq, fr, g int32
	var cC, al, cD, cE, cF, cG, bp, fs, cH, cI, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, aS, fE, bq, aT, cJ, o, fF, fG, br, j, bs int32
	var fH, cK, cL, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, aU, fT int32
	var bt, aV, cM, s, cN, fU, fV, cO, fW, fX, fY, aW, cP, bu, bv, bw int32
	var cQ, aX, cR, cS, cT, cU, cV, cW, k, fZ, cX, f0, cY, f1, f2, h int32
	var bx, by, f3, cZ, c0, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var aY, c1, c2, c3, c4, gf, aZ, bz, c5, p, gg, gh, bA, l, bB, gi int32
	var c6, c7, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, a0, gv, bC int32
	var a1, c8, t, c9, gw, gx, da, gy, gz, gA, a2, db, bD, bE, bF, dc int32
	var a3, dd, de, df, dg, dh, di, dj, dk, e, dl, gB, bG, gC, am, dm int32
	var dn, gD, gE, gF, do, q, dp, gG, bH, gH, an, dq, dr, gI, gJ, gK int32
	var ds, x, gL, gM, bI, bJ, dt, du, dv, dw, ag, ao, dx, dy, ap, dz int32
	var dA, dB, dC, gN, gO, bK, bL, dD, dE, dF, dG, aq, dH, ah, dI, n int32
	var dJ, dK, dL, dM, dN, dO, bM, gP, dP, dQ, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, a4, g1, a5, bN, dR, z, a6, dS, dT, A, B int32
	var C, D, E, dU, dV, ar, as, at, au, av, aw, F, G, H, I, J int32
	var K, dW, dX, ax, ay, az, aA, aB, bO, a7, a8, a9, ba, bb, bc, dY int32
	var dZ, aC, aD, aE, aF, aG, P, Q, R, S, T, d0, d1, aH, aI, bd int32
	var aJ, d2, d3, U, V, W, d4, X, Y, Z, aa, d5, d6, ab, ac, ad int32
	var d7, d8, d9, ea, L, be, eb, ec, ed, aK int32
	var g2 int64
	_, _ = ek, ep
	bP = 0
	ee = m.G0
	b = ee - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	ef = m.G1
	g2 = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g2
	if l3 == bP {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 45613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 104795
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aN+104387, b)
	a = m.M
b:
	ed = m.G1
	Fn4018(m, ed+45583, 115, ed+1372)
	a = m.M
	aK = 0
i:
	m.G0 = b + 96
	return aK
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == 0 {
		aK = L
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eb {
		aK = L
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ec
	if ec != 0 {
		aK = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aK = L
	goto i
j:
	if ab == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	if ad == 0 {
		L = ac
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d9 {
		L = ac
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ea
	if ea != 0 {
		L = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = ac
	goto d
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		ab = X
		ac = Z
		ad = aa
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		ab = X
		ac = Z
		ad = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ab = X
	ac = Z
	ad = aa
	goto j
a:
	d4 = m.G1
	Fn4018(m, d4+45583, U, d4+1372)
	a = m.M
	X = V
	Y = d
	Z = 0
	aa = W
	goto e
F:
	U = 123
	V = c
	W = 0
	goto a
k:
	d2 = m.G1
	Fn4018(m, d2+45583, bd, d2+1372)
	a = m.M
	d3 = 0
	if aI != 0 {
		X = aH
		Y = aI
		Z = d3
		aa = aJ
		goto e
	}
	ab = aH
	ac = d3
	ad = aJ
	goto j
f:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		aH = Q
		aI = R
		bd = S
		aJ = T
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		aH = Q
		aI = R
		bd = S
		aJ = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aH = Q
	aI = R
	bd = S
	aJ = T
	goto k
l:
	if aC == 0 {
		aH = aD
		aI = aE
		bd = aF
		aJ = aG
		goto k
	}
	P = aC
	Q = aD
	R = aE
	S = aF
	T = aG
	goto f
G:
	dY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dY {
		aC = a7
		aD = a8
		aE = ba
		aF = bb
		aG = bc
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dZ
	if dZ != 0 {
		aC = a7
		aD = a8
		aE = ba
		aF = bb
		aG = bc
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aC = a7
	aD = a8
	aE = ba
	aF = bb
	aG = bc
	goto l
m:
	bO = 0
	if az == bO {
		aC = ax
		aD = ay
		aE = aA
		aF = aB
		aG = bO
		goto l
	}
	a7 = ax
	a8 = ay
	a9 = az
	ba = aA
	bb = aB
	bc = bO
	goto G
c:
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		ax = F
		ay = H
		az = I
		aA = J
		aB = K
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		ax = F
		ay = H
		az = I
		aA = J
		aB = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ax = F
	ay = H
	az = I
	aA = J
	aB = K
	goto m
n:
	if as == 0 {
		ax = ar
		ay = at
		az = au
		aA = av
		aB = aw
		goto m
	}
	F = ar
	G = as
	H = at
	I = au
	J = av
	K = aw
	goto c
H:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb != 0 {
		goto aw
	}
	if 1073741823 < O {
		goto I
	}
	cc = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		d = r
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
	d = r
J:
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[45])))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cf == 0 {
		goto ax
	}
	eB = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, r, ce)
	a = m.M
	aO = eB
ay:
	if aO != 0 {
		goto az
	}
	cg = 0
	U = 119
	V = cg
	W = cg
	goto a
q:
	ca = m.G1
	Fn4018(m, ca+45583, 117, ca+1372)
	a = m.M
	L = 0
	goto d
r:
	et = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eu = m.G22
	if et == eu {
		goto aA
	}
	ae = 0
	aj = u
	b2 = b + 68
	b3 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	f = Fn4015(m, aj, b2, b3)
	a = m.M
	if ae == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if f == 0 {
		goto q
	}
	ev = m.G12
	if f == ev {
		goto L
	}
	ew = m.G11
	if f == ew {
		goto L
	}
	ex = m.G5
	if f != ex {
		goto aC
	}
L:
	ey = m.G12
	cb = base.B2i32(f == ey)
	goto H
aD:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aE
	}
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bW, er)
	a = m.M
	if es == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bX = Fn4020(m, bh)
	a = m.M
	if bX == 0 {
		goto q
	}
	u = bX
	goto r
aF:
	if N == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
t:
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	bh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[44])))
	em = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, el, bh, em)
	a = m.M
	if ai == 0 {
		goto aD
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bT {
		u = ai
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bT + 1
	u = ai
	goto r
D:
	if l2 != 1 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	r = aM
	goto t
E:
	eg = m.G1
	eh = Fn4064(m, l3, l1+l2<<2, b+64, b+52, l2, bf, eg+45613)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eh < 0 {
		goto aF
	}
	if l2 != 0 {
		r = N
		goto t
	}
	if N != 0 {
		r = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 45613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 104795
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, aL+104387, b+32)
	a = m.M
	goto b
au:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bQ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	goto E
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bY {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bY + 1
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bZ + 1
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	ae = bj
	aj = bi
	b2 = b + 64
	b3 = 2
	goto aB
aC:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b8 <= b9 {
		cb = b9
		goto H
	}
	bk = 0
	ar = bk
	as = f
	at = bk
	au = bk
	av = b8
	aw = 117
	goto n
aw:
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	if O == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	d = f
	goto J
ax:
	eC = m.Env.PyObject_GetAttr(m, r, ce)
	a = m.M
	aO = eC
	goto ay
az:
	eD = m.G5
	if aO != eD {
		c = aO
		goto v
	}
	eE = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[46])))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		aP = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[46])))
	aP = eG
aK:
	eH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ci {
		c = aP
		goto v
	}
	eI = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = cj
	if cj != 0 {
		c = aP
		goto v
	}
	eJ = m.G5
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	c = aP
v:
	ck = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[43])))
	bm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[47])))
	eL = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eK, bm, eL)
	a = m.M
	if ak == 0 {
		goto aL
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		v = ak
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl + 1
	v = ak
N:
	eP = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[48])))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cp == 0 {
		goto aM
	}
	eR = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, v, co)
	a = m.M
	y = eR
aN:
	if y != 0 {
		goto aO
	}
	cD = 0
	cE = v
	cF = 123
aP:
	cG = 0
	A = cD
	B = cE
	C = cG
	D = cG
	E = cF
g:
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dU {
		ar = A
		as = C
		at = c
		au = D
		av = d
		aw = E
		goto n
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dV
	if dV != 0 {
		ar = A
		as = C
		at = c
		au = D
		av = d
		aw = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ar = A
	as = C
	at = c
	au = D
	av = d
	aw = E
	goto n
aL:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aQ
	}
	eM = m.G17
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cm, eN)
	a = m.M
	if eO == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cn = Fn4020(m, bm)
	a = m.M
	if cn == 0 {
		goto F
	}
	v = cn
	goto N
aM:
	eS = m.Env.PyObject_GetAttr(m, v, co)
	a = m.M
	y = eS
	goto aN
h:
	dl = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	bG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[49])))
	gC = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bG, gC)
	a = m.M
	if am == 0 {
		goto aR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		q = am
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dm + 1
	q = am
O:
	dp = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[43])))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[50])))
	gH = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bH, gH)
	a = m.M
	if an == 0 {
		goto aS
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		x = an
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	x = an
P:
	gL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gM = m.G22
	if gL == gM {
		goto aT
	}
	ag = 0
	ao = x
	dx = b + 60
	dy = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ap = Fn4015(m, ao, dx, dy)
	a = m.M
	if ag == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	dB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	if ap != 0 {
		goto aV
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
R:
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	e = dj
	goto h
o:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	l = Fn4015(m, gh, b+68, -2147483647)
	a = m.M
	if l == bA {
		F = p
		G = k
		H = c
		I = bA
		J = d
		K = bx
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = m.G25
	if bB != gi {
		goto aW
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c6 <= 1073741823 {
		goto aX
	}
	t = l
x:
	c9 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	da = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = 2
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = 25
	bE = 31
	bF = 7
	dc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a3 = Fn4066(m, b+64, 5, gy+gz+gA+a2, db<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(db)>>(uint(a2)%32))&bF|(da<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(da)>>(uint(a2)%32))&bF)|(dc<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(dc)>>(uint(a2)%32))&bF))
	a = m.M
	if a3 != 0 {
		goto aY
	}
	F = p
	G = k
	H = c
	I = t
	J = d
	K = bx
	goto c
S:
	if 1073741823 < bz {
		p = aZ
		goto o
	}
	c5 = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	if c5 != 0 {
		p = aZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aZ
	goto o
aZ:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = aY
	bz = gf
	goto S
T:
	A = c1
	B = c2
	C = c3
	D = 0
	E = c4
	goto g
y:
	fZ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[54])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cY == 0 {
		goto a0
	}
	f1 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	h = f1
a1:
	bx = 124
	if h != 0 {
		goto a2
	}
	F = bo
	G = k
	H = c
	I = 0
	J = d
	K = bx
	goto c
a3:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fs = m.G25
	if bp != fs {
		goto a4
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto a5
	}
	o = g
z:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	j = Fn4015(m, fG, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto a6
	}
	c1 = o
	c2 = i
	c3 = br
	c4 = al
	goto T
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cs = 123
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[55])))
	w = m.Env.PyObject_RichCompare(m, y, eU, int32(5))
	a = m.M
	if w == 0 {
		ct = 0
		F = ct
		G = y
		H = c
		I = ct
		J = d
		K = cs
		goto c
	}
	eV = m.G12
	if w == eV {
		goto V
	}
	eW = m.G11
	if w == eW {
		goto V
	}
	eX = m.G5
	if w != eX {
		goto a7
	}
V:
	eY = m.G12
	bn = base.B2i32(w == eY)
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bo = 0
	if bo <= bn {
		goto a9
	}
	F = bo
	G = y
	H = c
	I = 0
	J = d
	K = cs
	goto c
a7:
	eZ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bn = eZ
	goto a8
a9:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn == 0 {
		goto ba
	}
	e0 = m.G25
	if af != e0 {
		goto bb
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		k = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
	k = c
	goto y
ba:
	fc = m.G25
	if af != fc {
		goto bc
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		i = c
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
	i = c
Y:
	fo = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[56])))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cB == 0 {
		goto bd
	}
	fq = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	g = fq
be:
	cC = 0
	al = 126
	if g != 0 {
		goto a3
	}
	cD = cC
	cE = i
	cF = al
	goto aP
bb:
	e1 = m.G24
	if af != e1 {
		goto bf
	}
	e2 = m.G24
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+44))
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aQ = e4
Z:
	if aQ != 0 {
		k = aQ
		goto y
	}
	U = 124
	V = c
	W = 0
	goto a
bf:
	e5 = m.G23
	if af == e5 {
		e6 = m.G23
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
		e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aQ = e8
		goto Z
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[57])))
	fb = m.Env.PyObject_Format(m, c, fa)
	a = m.M
	aQ = fb
	goto Z
bc:
	fd = m.G24
	if af != fd {
		goto bg
	}
	fe = m.G24
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aR = fg
aa:
	if aR != 0 {
		i = aR
		goto Y
	}
	U = 126
	V = c
	W = 0
	goto a
bg:
	fh = m.G23
	if af == fh {
		fi = m.G23
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aR = fk
		goto aa
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[57])))
	fn = m.Env.PyObject_Format(m, c, fm)
	a = m.M
	aR = fn
	goto aa
bd:
	fr = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	g = fr
	goto be
ab:
	if 1073741823 < bq {
		o = aT
		goto z
	}
	cJ = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		o = aT
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = aT
	goto z
a4:
	ft = m.G24
	if bp != ft {
		goto bh
	}
	fu = m.G24
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aS = fw
ac:
	if aS != 0 {
		goto bi
	}
	A = cC
	B = i
	C = 0
	D = g
	E = al
	goto g
a5:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	bq = cI
	aT = g
	goto ab
bh:
	fx = m.G23
	if bp == fx {
		fy = m.G23
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aS = fA
		goto ac
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[57])))
	fD = m.Env.PyObject_Format(m, g, fC)
	a = m.M
	aS = fD
	goto ac
bi:
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = fE
	aT = aS
	goto ab
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fH = m.G25
	if bs != fH {
		goto bj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK <= 1073741823 {
		goto bk
	}
	s = j
A:
	cN = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = 2
	cP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bu = 25
	bv = 31
	bw = 7
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = Fn4066(m, b+64, 5, fW+fX+fY+aW, cP<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cP)>>(uint(aW)%32))&bw|(cO<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cO)>>(uint(aW)%32))&bw)|(cQ<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cQ)>>(uint(aW)%32))&bw))
	a = m.M
	if aX != 0 {
		goto bl
	}
	A = o
	B = i
	C = s
	D = 0
	E = al
	goto g
ad:
	if 1073741823 < bt {
		s = aV
		goto A
	}
	cM = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		s = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = aV
	goto A
bj:
	fI = m.G24
	if bs != fI {
		goto bm
	}
	fJ = m.G24
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aU = fL
ae:
	if aU != 0 {
		goto bn
	}
	A = o
	B = i
	C = br
	D = j
	E = al
	goto g
bk:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	bt = cL
	aV = j
	goto ad
bm:
	fM = m.G23
	if bs == fM {
		fN = m.G23
		fO = *(*int32)(unsafe.Add(a, uint32(fN)+44))
		fP = m.T0[fO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aU = fP
		goto ae
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[57])))
	fS = m.Env.PyObject_Format(m, j, fR)
	a = m.M
	aU = fS
	goto ae
bn:
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = fT
	aV = aU
	goto ad
bl:
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		e = aX
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		e = aX
		goto h
	}
	dj = aX
	dk = s
	goto R
a0:
	f2 = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	h = f2
	goto a1
a2:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f3 = m.G25
	if by != f3 {
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cZ <= 1073741823 {
		goto bp
	}
	p = h
	goto o
bo:
	f4 = m.G24
	if by != f4 {
		goto bq
	}
	f5 = m.G24
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aY = f7
ah:
	if aY != 0 {
		goto aZ
	}
	c1 = 0
	c2 = h
	c3 = k
	c4 = 124
	goto T
bp:
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	aZ = h
	bz = c0
	goto S
bq:
	f8 = m.G23
	if by == f8 {
		f9 = m.G23
		ga = *(*int32)(unsafe.Add(a, uint32(f9)+44))
		gb = m.T0[ga].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aY = gb
		goto ah
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[57])))
	ge = m.Env.PyObject_Format(m, h, gd)
	a = m.M
	aY = ge
	goto ah
ai:
	if 1073741823 < bC {
		t = a1
		goto x
	}
	c8 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		t = a1
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = a1
	goto x
aW:
	gj = m.G24
	if bB != gj {
		goto br
	}
	gk = m.G24
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
	gm = m.T0[gl].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a0 = gm
aj:
	if a0 != 0 {
		goto bs
	}
	A = p
	B = l
	C = k
	D = 0
	E = 124
	goto g
aX:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	bC = c7
	a1 = l
	goto ai
br:
	gn = m.G23
	if bB == gn {
		gp = m.G23
		gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
		gr = m.T0[gq].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a0 = gr
		goto aj
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[57])))
	gu = m.Env.PyObject_Format(m, l, gt)
	a = m.M
	a0 = gu
	goto aj
bs:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = gv
	a1 = a0
	goto ai
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	dh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dh {
		e = a3
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = di
	if di != 0 {
		e = a3
		goto h
	}
	dj = a3
	dk = t
	goto R
aR:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto am
	}
	gD = m.G17
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dn, gE)
	a = m.M
	if gF != 0 {
		goto bt
	}
	U = 128
	V = c
	W = e
	goto a
am:
	do = Fn4020(m, bG)
	a = m.M
	if do != 0 {
		q = do
		goto O
	}
	U = 128
	V = c
	W = e
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aS:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto an
	}
	gI = m.G17
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, dr, gJ)
	a = m.M
	if gK != 0 {
		goto bu
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
an:
	ds = Fn4020(m, bH)
	a = m.M
	if ds != 0 {
		x = ds
		goto P
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dt {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dt + 1
bv:
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < du {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = du + 1
bw:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	ag = bJ
	ao = bI
	dx = b + 56
	dy = 2
	goto aU
aV:
	gN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gO = m.G22
	if gN == gO {
		goto bx
	}
	aq = q
	dH = b + 60
	ah = 0
	dI = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	n = Fn4015(m, aq, dH, dI)
	a = m.M
	if ah == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	if n != 0 {
		goto bz
	}
	U = 128
	V = c
	W = e
	goto a
bx:
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dD + 1
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dE + 1
bB:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	aq = bK
	dH = b + 56
	ah = bL
	dI = 2
	goto by
bz:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gP = m.G25
	if bM != gP {
		goto bC
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if dP <= 1073741823 {
		goto bD
	}
	z = n
C:
	a6 = m.Env.PyUnicode_Concat(m, e, z)
	a = m.M
	if a6 != 0 {
		goto bE
	}
	P = z
	Q = c
	R = d
	S = 128
	T = e
	goto f
as:
	if 1073741823 < bN {
		z = a5
		goto C
	}
	dR = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	if dR != 0 {
		z = a5
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = a5
	goto C
bC:
	gQ = m.G24
	if bM != gQ {
		goto bF
	}
	gR = m.G24
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+44))
	gT = m.T0[gS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	a4 = gT
at:
	if a4 != 0 {
		goto bG
	}
	a7 = 0
	a8 = c
	a9 = n
	ba = d
	bb = 128
	bc = e
	goto G
bD:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	a5 = n
	bN = dQ
	goto as
bF:
	gU = m.G23
	if bM == gU {
		gV = m.G23
		gW = *(*int32)(unsafe.Add(a, uint32(gV)+44))
		gX = m.T0[gW].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		a4 = gX
		goto at
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[57])))
	g0 = m.Env.PyObject_Format(m, n, gZ)
	a = m.M
	a4 = g0
	goto at
bG:
	g1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = a4
	bN = g1
	goto as
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		X = c
		Y = d
		Z = a6
		aa = e
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		X = c
		Y = d
		Z = a6
		aa = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	X = c
	Y = d
	Z = a6
	aa = e
	goto e
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, eW, b, eX, a8, a9, bX, eY, eZ, s, aC, e0, e1, e2, aD, bY int32
	var i, e3, aE, e4, e5, e6, bZ, b0, b1, aF, b2, e7, b3, b4, t, e8 int32
	var e9, b5, b6, b7, b8, b9, ca, cb, cc, fa, fb, fc, fd, fe, ff, fg int32
	var j, cd, aG, ce, fh, cf, cg, u, fi, fj, ch, ci, cj, ck, fk, fl int32
	var E, fm, fn, W, cl, cm, ba, bb, cn, co, v, cp, fo, X, fp, fq int32
	var fr, fs, ft, c, cq, cr, cs, ct, cu, fu, fv, cv, cw, aH, cx, fw int32
	var bc, aI, cy, fx, cz, bd, cA, Y, aJ, cB, be, cC, cD, cE, Z, fy int32
	var fz, fA, fB, bf, cF, cG, cH, fC, fD, fE, aK, cI, aL, cJ, bg, cK int32
	var cL, cM, bh, cN, aa, ab, ac, cO, cP, e, cQ, cR, fF, fG, aM, w int32
	var cS, fH, F, fI, ad, fJ, fK, cT, cU, cV, cW, cX, cY, l, n, o int32
	var cZ, fL, bi, fM, ae, c0, c1, fN, fO, fP, c2, g, c3, fQ, bj, fR int32
	var af, c4, c5, fS, fT, fU, c6, k, c7, c8, ag, fV, fW, bk, bl, c9 int32
	var da, db, dc, G, ah, dd, de, ai, df, dg, dh, di, dj, dk, fX, fY int32
	var bm, bn, dl, dm, dn, do, H, dp, aj, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, bo, aN, bp, dA, dB, fZ, f0, f1, f2, f3, dC, aO, aP int32
	var aQ, aR, x, dD, f4, ak, f5, f6, f7, f8, f9, d, dE, dF, dG, ga int32
	var gb, dH, dI, aS, dJ, gc, bq, aT, dK, gd, dL, br, dM, al, aU, dN int32
	var dO, dP, dQ, am, ge, gf, gg, gh, bs, dR, dS, dT, gi, gj, gk, aV int32
	var dU, aW, dV, bt, dW, dX, dY, bu, dZ, an, ao, ap, d0, d1, f, d2 int32
	var d3, gl, d4, gm, aX, I, gn, J, gp, aq, gq, gr, d5, d6, d7, d8 int32
	var d9, ea, y, z, A, eb, gs, bv, gt, ar, ec, ed, gu, gv, gw, ee int32
	var p, gx, gy, bw, bx, ef, eg, eh, ei, as, ej, K, ek, gz, el, em int32
	var en, eo, ep, h, eq, er, es, et, eu, ev, by, bz, bA, ew, ex, gA int32
	var gB, gC, gD, gE, L, N, O, ey, at, bB, bC, bD, bE, ez, eA, bF int32
	var bG, bH, bI, bJ, aY, aZ, a0, a1, a2, eB, eC, au, av, aw, ax, a3 int32
	var a4, a5, a6, eD, eE, P, Q, R, q, bK, ay, bL, bM, bN, bO, bP int32
	var eF, eG, bQ, bR, az, bS, eH, aA, eI, eJ, eK, eL, eM, bT, S, T int32
	var U, V, eN, eO, B, C, D, eP, eQ, eR, eS, r, a7, eT, eU, eV int32
	var aB int32
	var gF, bU, bV int64
	_, _, _, _, _, _, _, _, _, _, _ = e2, e6, e8, fe, fi, fB, fE, f3, gh, gk, gE
	bW = 0
	eW = m.G0
	b = eW - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	eX = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gF
	if l3 == bW {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE + 51994
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE + 104795
	e4 = m.G13
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aE+104387, b+112)
	a = m.M
b:
	eV = m.G1
	Fn4675(m, eV+51949, 259, eV+1805)
	a = m.M
	aB = 0
h:
	m.G0 = b + 208
	return aB
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a7 == 0 {
		aB = r
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		aB = r
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		aB = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aB = r
	goto h
i:
	if B == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if D == 0 {
		r = C
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		r = C
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		r = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = C
	goto d
j:
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		B = T
		C = U
		D = V
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	if eO != 0 {
		B = T
		C = U
		D = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = T
	C = U
	D = V
	goto i
F:
	if aA == 0 {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		goto n
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eJ
	if eJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	eM = m.G1
	Fn4675(m, eM+51949, eH, eM+1805)
	a = m.M
	bT = 0
	if bQ == bT {
		B = bR
		C = bT
		D = bS
		goto i
	}
	S = bQ
	T = bR
	U = bT
	V = bS
	goto j
p:
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eF {
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eG
	if eG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	bQ = bK
	bR = bN
	az = bL
	bS = bP
	eH = bM
	aA = bO
	goto F
e:
	q = 0
	if P == q {
		bQ = q
		bR = q
		az = q
		bS = q
		eH = Q
		aA = R
		goto F
	}
	bK = q
	ay = P
	bL = q
	bM = Q
	bN = q
	bO = R
	bP = q
	goto p
H:
	eD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eD {
		P = a4
		Q = a5
		R = a6
		goto e
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eE
	if eE != 0 {
		P = a4
		Q = a5
		R = a6
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	Q = a5
	R = a6
	goto e
k:
	if au == 0 {
		P = av
		Q = aw
		R = ax
		goto e
	}
	a3 = au
	a4 = av
	a5 = aw
	a6 = ax
	goto H
I:
	eB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eB {
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto k
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eC
	if eC != 0 {
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto k
J:
	if bF == 0 {
		au = bG
		av = bH
		aw = bI
		ax = bJ
		goto k
	}
	aY = bF
	aZ = bG
	a0 = bH
	a1 = bI
	a2 = bJ
	goto I
q:
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	bF = bE
	bG = 0
	bH = bB
	bI = bD
	bJ = bC
	goto J
c:
	ey = 0
	at = L
	bB = ey
	bC = ey
	bD = N
	bE = O
	goto q
r:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	gA = Fn4685(m)
	a = m.M
	if gA != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	gB = m.G1
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+41674, b+96)
	a = m.M
au:
	bF = I
	bG = by
	bH = 0
	bI = 272
	bJ = 0
	goto J
M:
	ev = m.G1
	Fn4675(m, ev+51949, et, ev+1805)
	a = m.M
	S = er
	T = es
	U = 0
	V = eu
	goto j
s:
	er = y
	es = z
	et = 273
	eu = A
	goto M
a:
	eq = m.G1
	Fn4675(m, eq+51949, h, eq+1805)
	a = m.M
	r = 0
	goto d
f:
	eb = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[59])))
	bv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[60])))
	gt = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bv, gt)
	a = m.M
	if ar == 0 {
		goto av
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		p = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec + 1
	p = ar
N:
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gy = m.G22
	if gx == gy {
		goto aw
	}
	as = p
	ej = b + 176 | 4
	K = 0
	ek = -2147483644
ax:
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	el = Fn4668(m, as, ej, ek)
	a = m.M
	if K == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto O
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if el == 0 {
		goto s
	}
	S = y
	T = z
	U = el
	V = A
	goto j
P:
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	y = d7
	z = d8
	A = ea
	goto f
ay:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	gl = m.G1
	d4 = 0
	gm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(gm)+112))
	I = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if I != 0 {
		goto az
	}
	by = d4
	bz = gl + 21106
	bA = 0
	goto r
R:
	L = d
	N = 272
	O = 0
	goto c
aA:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ay
	}
	goto R
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		y = an
		z = ao
		A = ap
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	if d1 == 0 {
		d7 = an
		d8 = ao
		d9 = d
		ea = ap
		goto P
	}
	y = an
	z = ao
	A = ap
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dZ + 1
	an = dX
	ao = dY
	ap = bu
	goto u
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU + 1
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dV + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= dW {
		an = aV
		ao = aW
		ap = bt
		goto u
	}
	dX = aV
	dY = aW
	bu = bt
	dZ = dW
	goto S
T:
	if am < 4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	ge = m.G1
	gf = m.G26
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+104471, b+64)
	a = m.M
	goto R
aF:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dQ == 3 {
		goto aB
	}
	am = dQ
	goto T
v:
	aU = 272
	dN = m.G1
	Fn4675(m, dN+27374, aU, dN+1805)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		h = aU
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dP
	if dP != 0 {
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	h = aU
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dD + 1
aG:
	f4 = m.G2
	ak = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[62])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	d = Fn4820(m, f5, f4+2482, f6, x, f7, f8, f9)
	a = m.M
	if d == 0 {
		al = x
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G32
	if dG == ga {
		goto aF
	}
	gb = m.G37
	if dG != gb {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH != 3 {
		am = dH
		goto T
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dJ {
		bq = dI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dJ + 1
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = gc
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		dL = bq
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dK + 1
	gd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gd
aI:
	br = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(br)))
	if dM <= 1073741823 {
		dX = aS
		dY = aT
		bu = br
		dZ = dM
		goto S
	}
	an = aS
	ao = aT
	ap = br
	goto u
aJ:
	b9 = m.Env.PyObject_Size(m, i)
	a = m.M
	if b9 == 4 {
		goto aK
	}
	if b9 != -1 {
		goto aL
	}
	h = 274
	goto a
aM:
	b1 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[66])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[67])))
	if b2 < 1 {
		goto W
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if e7 != 28 {
		goto W
	}
	b3 = m.G1
	b4 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[67]))) = b4
	t = *(*int32)(unsafe.Add(a, uint32(b3+829108+b4<<2)+3304))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(t))) = bU
	e8 = m.Env.PyObject_Init(m, t, aF)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	x = t
	goto U
aN:
	if s == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
w:
	e3 = m.Env.PyObject_Size(m, i)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = 271
		goto a
	default:
		goto aJ
	case 4:
		goto aM
	}
D:
	if l2 != 1 {
		goto at
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	i = aD
	goto w
E:
	eY = m.G1
	eZ = Fn4803(m, l3, l1+l2<<2, b+176, b+172, l2, a8, eY+51994)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		i = s
		goto w
	}
	if s != 0 {
		i = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC + 51994
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC + 104795
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aC+104387, b+144)
	a = m.M
	goto b
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bX + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	goto E
W:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	b5 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, aF, 0)
	a = m.M
	if b5 != 0 {
		x = b5
		goto U
	}
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		al = b6
		goto v
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	al = b8
	goto v
l:
	a3 = aP
	a4 = aQ
	a5 = aR
	a6 = 0
	goto H
x:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	fZ = Fn4685(m)
	a = m.M
	if fZ != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	f0 = m.G1
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+41674, b+48)
	a = m.M
aQ:
	dC = 275
	aO = 0
	if w == aO {
		P = aN
		Q = dC
		R = aO
		goto e
	}
	at = w
	bB = aN
	bC = aO
	bD = dC
	bE = aO
	goto q
g:
	cZ = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[59])))
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[60])))
	fM = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fL, bi, fM)
	a = m.M
	if ae == 0 {
		goto aR
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c0 {
		g = ae
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c0 + 1
	g = ae
Y:
	c3 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[59])))
	bj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if af == 0 {
		goto aS
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c4 {
		k = af
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c4 + 1
	k = af
Z:
	c7 = 0
	c8 = 276
	ag = Fn4798(m, i, 3, c7)
	a = m.M
	if ag != 0 {
		goto aT
	}
	bK = l
	ay = g
	bL = k
	bM = c8
	bN = o
	bO = c7
	bP = n
	goto p
aa:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	l = cW
	n = cX
	o = cY
	goto g
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	w = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w != 0 {
		goto aV
	}
	cS = 0
	bo = fF + 21106
	aN = cS
	bp = cS
	goto x
ac:
	aP = c
	aQ = 0
	aR = 275
	goto l
aW:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aU
	}
	goto ac
y:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		l = aa
		n = ab
		o = ac
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP == 0 {
		cV = c
		cW = aa
		cX = ab
		cY = ac
		goto aa
	}
	l = aa
	n = ab
	o = ac
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cM + 1
	aa = cL
	ab = bh
	ac = cN
	goto y
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI + 1
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ + 1
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= cK {
		aa = aK
		ab = bg
		ac = aL
		goto y
	}
	cL = aK
	cM = cK
	bh = bg
	cN = aL
	goto ad
ae:
	if Z < 4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	fy = m.G1
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+104471, b+16)
	a = m.M
	goto ac
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 3 {
		goto aX
	}
	Z = cE
	goto ae
z:
	aJ = 275
	cB = m.G1
	Fn4675(m, cB+27374, aJ, cB+1805)
	a = m.M
	be = 0
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		L = j
		N = aJ
		O = be
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		L = j
		N = aJ
		O = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = j
	N = aJ
	O = be
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
a2:
	fo = m.G2
	X = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[63])))
	fs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[64])))
	ft = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	c = Fn4820(m, fp, fo+2481, fq, v, fr, fs, ft)
	a = m.M
	if c == 0 {
		Y = v
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto ah
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = m.G32
	if cu == fu {
		goto a1
	}
	fv = m.G37
	if cu != fv {
		goto aW
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != 3 {
		Z = cv
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cx {
		bc = cw
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cx + 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = fw
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		cz = bc
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = fx
a4:
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cA <= 1073741823 {
		cL = aH
		cM = cA
		bh = bd
		cN = aI
		goto ad
	}
	aa = aH
	ab = bd
	ac = aI
	goto y
aL:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[70])))
	E = Fn4662(m, fl)
	a = m.M
	if E != 0 {
		goto a5
	}
	h = 278
	goto a
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if cb == 0 {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc != 0 {
		goto a7
	}
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	fb = m.G1
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+52717, b)
	a = m.M
	h = 275
	goto a
a7:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[71])))
	j = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, i, fg)
	a = m.M
	if j == 0 {
		h = 275
		goto a
	}
	cd = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[72])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	if ce < 1 {
		goto a8
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if fh == 28 {
		cf = m.G1
		cg = ce + -1
		*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[73]))) = cg
		u = *(*int32)(unsafe.Add(a, uint32(cf+829108+cg<<2)+3340))
		*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
		bV = 0
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = bV
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = bV
		*(*int64)(unsafe.Add(a, uint32(u))) = bV
		fi = m.Env.PyObject_Init(m, u, aG)
		a = m.M
		m.Env.PyObject_GC_Track(m, u)
		a = m.M
		v = u
		goto af
	}
a8:
	fj = *(*int32)(unsafe.Add(a, uint32(aG)+152))
	ch = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, aG, 0)
	a = m.M
	if ch != 0 {
		v = ch
		goto af
	}
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		Y = ci
		goto z
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	Y = ck
	goto z
a5:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[74])))
	W = Fn4714(m, E, fn)
	a = m.M
	if W == 0 {
		aP = E
		aQ = 0
		aR = 278
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	ba = 0
	Fn4713(m, W, ba, ba, ba)
	a = m.M
	bb = 278
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		h = bb
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		h = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = bb
	goto a
a0:
	bf = 0
	cF = 275
	if Z < bf {
		aP = c
		aQ = bf
		aR = cF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	cG = m.G1
	if Z == 1 {
		goto a9
	}
	cH = 21106
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, cG+41674, b+32)
	a = m.M
	aP = c
	aQ = bf
	aR = cF
	goto l
a9:
	cH = 104795
	goto ba
aV:
	fH = m.G1
	F = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if F == 0 {
		bo = fH + 104795
		aN = 0
		bp = 1
		goto x
	}
	fI = m.G1
	ad = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ad == 0 {
		bo = fI + 21106
		aN = F
		bp = 2
		goto x
	}
	fJ = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	fK = Fn4827(m, fJ, 3)
	a = m.M
	if !(0 <= fK) {
		at = w
		bB = F
		bC = e
		bD = 275
		bE = ad
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		l = w
		n = ad
		o = F
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		l = w
		n = ad
		o = F
		goto g
	}
	cV = e
	cW = w
	cX = ad
	cY = F
	goto aa
A:
	er = l
	es = o
	et = 276
	eu = n
	goto M
aR:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bb
	}
	fN = m.G17
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, c1, fO)
	a = m.M
	if fP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c2 = Fn4680(m, bi)
	a = m.M
	if c2 == 0 {
		goto A
	}
	g = c2
	goto Y
aj:
	dz = 0
	bK = l
	ay = g
	bL = dz
	bM = dy
	bN = o
	bO = dz
	bP = n
	goto p
ak:
	dy = 276
	goto aj
aS:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bc
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, c5, fT)
	a = m.M
	if fU == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	c6 = Fn4680(m, bj)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	k = c6
	goto Z
aT:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fW = m.G22
	if fV == fW {
		goto bd
	}
	G = 0
	ah = k
	dd = b + 180
	de = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	ai = Fn4668(m, ah, dd, de)
	a = m.M
	if G == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if ai == 0 {
		dy = c8
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = m.G22
	if fX == fY {
		goto bf
	}
	H = 0
	dp = b + 176 | 4
	aj = g
	dq = -2147483644
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	dr = Fn4668(m, aj, dp, dq)
	a = m.M
	if H == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto an
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto ao
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if dr == 0 {
		goto A
	}
	S = l
	T = o
	U = dr
	V = n
	goto j
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c9 + 1
bh:
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < da {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = da + 1
bi:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto ap
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	G = bl
	ah = bk
	dd = b + 176
	de = 2
	goto be
bf:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dl + 1
bj:
	dm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dm + 1
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	H = bn
	dp = b + 176
	aj = bm
	dq = 5
	goto bg
aE:
	bs = 0
	dR = 272
	if am < bs {
		L = d
		N = dR
		O = bs
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	dS = m.G1
	if am == 1 {
		goto bl
	}
	dT = 21106
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS + dT
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dS+41674, b+80)
	a = m.M
	L = d
	N = dR
	O = bs
	goto c
bl:
	dT = 104795
	goto bm
az:
	gn = m.G1
	J = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if J == 0 {
		by = d4
		bz = gn + 104795
		bA = 1
		goto r
	}
	gp = m.G1
	aq = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aq == 0 {
		by = J
		bz = gp + 21106
		bA = 2
		goto r
	}
	gq = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	gr = Fn4827(m, gq, 3)
	a = m.M
	if !(0 <= gr) {
		aY = I
		aZ = J
		a0 = aq
		a1 = 272
		a2 = f
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		y = I
		z = J
		A = aq
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		y = I
		z = J
		A = aq
		goto f
	}
	d7 = I
	d8 = J
	d9 = f
	ea = aq
	goto P
av:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bn
	}
	gu = m.G17
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, ed, gv)
	a = m.M
	if gw == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	ee = Fn4680(m, bv)
	a = m.M
	if ee == 0 {
		goto s
	}
	p = ee
	goto N
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ef {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ef + 1
bo:
	eg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eg + 1
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	as = bw
	ej = b + 176
	K = bx
	ek = 5
	goto ax
}
func Fn5294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dX, b, c, a2, a3, dY, aB, dZ, U, a4, a5, d0, d1, d2, a6, s int32
	var d3, a7, d4, a8, d5, d6, t, a9, ba, bb, d7, d8, aC, aD, bc, bd int32
	var be, bf, J, V, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, d9, ea int32
	var eb, ec, ed, bp, ee, bq, ef, eg, f, br, eh, ei, ej, ek, bs, bt int32
	var bu, bv, bw, bx, el, aE, em, W, by, bz, en, eo, ep, bA, u, eq int32
	var bB, er, bC, es, et, j, bD, bE, eu, bF, ev, bG, ew, ex, K, bH int32
	var bI, bJ, bK, bL, ey, ez, aF, aG, bM, bN, bO, bP, X, L, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, ar, b0, b1, b2, b3, eA, eB, eC int32
	var eD, aH, eE, eF, eG, eH, b4, eI, b5, eJ, eK, aI, as, b6, b7, b8 int32
	var eL, aJ, eM, Y, b9, ca, eN, eO, eP, cb, v, eQ, cc, eR, cd, eS int32
	var eT, w, ce, cf, eU, eV, aK, aL, cg, ch, ci, cj, Z, N, ck, cl int32
	var cm, e, cn, co, cp, cq, O, cr, cs, ct, cu, eW, eX, eY, eZ, P int32
	var cv, e0, e1, e2, e3, e4, e5, e6, cw, cx, cy, cz, cA, cB, aM, cC int32
	var e7, cD, aa, at, cE, cF, ab, cG, e8, e9, fa, fb, cH, fc, aN, fd int32
	var ac, cI, cJ, fe, ff, fg, cK, x, fh, fi, aO, aP, cL, cM, cN, cO int32
	var Q, cP, cQ, C, fj, D, cR, k, cS, cT, cU, cV, cW, cX, fk, fl int32
	var fm, fn, cY, cZ, fo, c0, c1, c2, c3, fp, fq, ad, c4, l, c5, fr int32
	var aQ, fs, ae, c6, c7, ft, fu, fv, c8, n, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aR, aS int32
	var c9, da, db, dc, dd, R, af, de, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, df, ag, dg, dh, di, dj, dk, f0, aT, f1, ah, dl, dm, f2 int32
	var f3, f4, dn, y, f5, do, f6, dp, f7, f8, z, dq, dr, f9, ga, aU int32
	var aV, ds, dt, du, dv, dw, ai, S, dx, dy, dz, dA, dB, dC, dD, aW int32
	var au, aj, av, aw, ax, T, dE, dF, dG, dH, dI, dJ, A, B, gb, gc int32
	var gd, ge, aX, ak, aY, aZ, dK, dL, a0, ay, az, aA, a1, dM, dN, g int32
	var h, i, o, p, q, r, dO, al, am, an, ao, ap, dP, dQ, E, F int32
	var G, H, dR, dS, dT, dU, aq, I, dV, dW int32
	_, _, _, _, _, _ = eb, eC, eY, e2, fa, ge
	dX = m.G0
	b = dX - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2 + 1
an:
	a3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aB, dZ)
	a = m.M
	if U == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		s = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a4 + 1
	s = U
x:
	d3 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if a8 == 0 {
		goto ap
	}
	d5 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, s, a7)
	a = m.M
	t = d5
aq:
	if t != 0 {
		goto ar
	}
	a9 = 0
	bH = 2029
	bI = s
	bJ = a9
	bK = a9
as:
	bL = 0
	aW = bH
	au = l1
	aj = bI
	av = bJ
	aw = bK
	ax = bL
	T = bL
y:
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if T == 0 {
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto i
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	dI = m.G1
	Fn5078(m, dI+58608, aW, dI+1639)
	a = m.M
	dJ = 0
	if av != 0 {
		al = dJ
		am = au
		an = av
		ao = aw
		ap = ax
		goto j
	}
	E = dJ
	F = au
	G = aw
	H = ax
k:
	if G == 0 {
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto l
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if H == 0 {
		aq = E
		I = F
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		aq = E
		I = F
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		aq = E
		I = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aq = E
	I = F
g:
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		goto A
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dW
	if dW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	m.G0 = b + 160
	return aq
j:
	dP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dP {
		E = al
		F = am
		G = ao
		H = ap
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dQ
	if dQ != 0 {
		E = al
		F = am
		G = ao
		H = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = al
	F = am
	G = ao
	H = ap
	goto k
b:
	dO = m.G1
	Fn5078(m, dO+58608, p, dO+1639)
	a = m.M
	al = 0
	am = o
	an = d
	ao = q
	ap = r
	goto j
a:
	o = g
	p = h
	q = 0
	r = i
	goto b
B:
	a1 = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		g = ay
		h = az
		i = a1
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dN
	if dN != 0 {
		g = ay
		h = az
		i = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	g = ay
	h = az
	i = a1
	goto a
C:
	g = l1
	h = 2032
	i = br
	goto a
D:
	g = l1
	h = 2038
	i = 0
	goto a
m:
	o = e
	p = 2042
	q = 0
	r = a0
	goto b
E:
	o = e
	p = 2046
	q = l
	r = O
	goto b
n:
	dK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dL
	if dL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	o = aZ
	p = aX
	q = aY
	r = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	gb = m.G1
	gc = m.G14
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+50000, b+64)
	a = m.M
	aX = B
	ak = n
	aY = l
	aZ = e
	goto n
o:
	o = e
	p = 2060
	q = l
	r = ag
	goto b
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b2 != 0 {
		goto at
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 56530
	eA = m.G14
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, b3+50000, b+16)
	a = m.M
	g = l1
	h = 2034
	i = 0
	goto a
au:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ez = m.G22
	if ey == ez {
		goto av
	}
	X = j
	L = 0
	bQ = b + 100
	bR = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bS = 0
	bT = Fn5063(m, X, bQ, bR, bS)
	a = m.M
	if L == bS {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if bT != 0 {
		goto ax
	}
	g = l1
	h = 2032
	i = 0
	goto a
I:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if bu == 0 {
		goto d
	}
	bx = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[75])))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	em = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, el, aE, em)
	a = m.M
	if W == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		u = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
	u = W
K:
	eq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	er = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bC == 0 {
		goto az
	}
	es = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, u, bB)
	a = m.M
	j = es
aA:
	if j != 0 {
		goto aB
	}
	aX = 2032
	ak = u
	aY = 0
	aZ = l1
	goto n
q:
	bt = m.G1
	Fn5078(m, bt+58608, 2029, bt+1639)
	a = m.M
	aq = 0
	I = l1
	goto g
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	d0 = m.G17
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, a5, d1)
	a = m.M
	if d2 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn5081(m, aB)
	a = m.M
	if a6 == 0 {
		goto q
	}
	s = a6
	goto x
ap:
	d6 = m.Env.PyObject_GetAttr(m, s, a7)
	a = m.M
	t = d6
	goto aq
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = m.G22
	if d7 == d8 {
		goto aD
	}
	J = 0
	V = t
	bg = b + 100
	bh = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bi = 0
	d = Fn5063(m, V, bg, bh, bi)
	a = m.M
	if J == bi {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	if d == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bn != 0 {
		goto aF
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 37407
	d9 = m.G14
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, bo+50000, b)
	a = m.M
	g = l1
	h = 2031
	i = 0
	goto a
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto N
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	J = aD
	V = aC
	bg = b + 96
	bh = 2
	goto aE
aF:
	ec = m.G5
	if bn != ec {
		goto d
	}
	ed = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[80])))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bq == 0 {
		goto aI
	}
	ef = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	f = ef
aJ:
	br = 0
	if f != 0 {
		goto aK
	}
	g = l1
	h = 2031
	i = br
	goto a
aI:
	eg = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	f = eg
	goto aJ
aK:
	eh = m.G12
	if f == eh {
		goto O
	}
	ei = m.G11
	if f == ei {
		goto O
	}
	ej = m.G5
	if f != ej {
		goto aL
	}
O:
	ek = m.G12
	bu = base.B2i32(f == ek)
	goto I
aL:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bs {
		bu = bs
		goto I
	}
	ay = l1
	az = 2031
	aA = f
	goto B
ay:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aM
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bz, eo)
	a = m.M
	if ep == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bA = Fn5081(m, aE)
	a = m.M
	if bA == 0 {
		goto C
	}
	u = bA
	goto K
az:
	et = m.Env.PyObject_GetAttr(m, u, bB)
	a = m.M
	j = et
	goto aA
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[80])))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bG == 0 {
		goto aN
	}
	ew = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	K = ew
aO:
	if K != 0 {
		goto au
	}
	bH = 2032
	bI = j
	bJ = d
	bK = 0
	goto as
aN:
	ex = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	K = ex
	goto aO
av:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aP:
	bN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	X = aF
	L = aG
	bQ = b + 96
	bR = 2
	goto aw
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	if ar == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
at:
	eD = m.G5
	if b2 != eD {
		goto e
	}
	aH = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[81])))
	eG = m.Env.PyObject_HasAttrWithError(m, d, eF)
	a = m.M
	switch eG + 1 {
	case 0:
		o = l1
		p = 2034
		q = aH
		r = aH
		goto b
	case 1:
		goto e
	default:
	}
	eH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[81])))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if b5 == 0 {
		goto aR
	}
	eJ = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	aI = eJ
aS:
	if aI != 0 {
		goto aT
	}
	g = l1
	h = 2035
	i = aH
	goto a
e:
	b8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aJ, eM)
	a = m.M
	if Y == 0 {
		goto aU
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		v = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
	v = Y
R:
	eQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[82])))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cd == 0 {
		goto aV
	}
	eS = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, v, cc)
	a = m.M
	w = eS
aW:
	if w != 0 {
		goto aX
	}
	aX = 2038
	ak = v
	aY = 0
	aZ = l1
	goto n
aR:
	eK = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	aI = eK
	goto aS
aT:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	if as == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
aU:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aY
	}
	eN = m.G17
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, ca, eO)
	a = m.M
	if eP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cb = Fn5081(m, aJ)
	a = m.M
	if cb == 0 {
		goto D
	}
	v = cb
	goto R
aV:
	eT = m.Env.PyObject_GetAttr(m, v, cc)
	a = m.M
	w = eT
	goto aW
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eV = m.G22
	if eU == eV {
		goto aZ
	}
	Z = w
	N = 0
	ck = b + 100
	cl = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	cm = 0
	e = Fn5063(m, Z, ck, cl, cm)
	a = m.M
	if N == cm {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	O = 0
	if e != 0 {
		goto a1
	}
	g = l1
	h = 2038
	i = O
	goto a
aZ:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cg + 1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch + 1
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	Z = aK
	N = aL
	ck = b + 96
	cl = 2
	goto a0
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
V:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != 0 {
		goto a4
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu + 21037
	eW = m.G14
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, cu+50000, b+32)
	a = m.M
W:
	o = e
	p = 2039
	q = 0
	r = O
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if at == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab != 0 {
		goto a5
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 29189
	e8 = m.G14
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+50000, b+48)
	a = m.M
	o = e
	p = 2041
	q = 0
	r = O
	goto b
a4:
	eZ = m.G5
	if ct == eZ {
		goto a6
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 0 {
		goto a7
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv + 168
	e0 = m.G14
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cv+50000, b+80)
	a = m.M
	goto W
X:
	if cB == 0 {
		goto a8
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cC {
		aa = aM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cC + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = e7
	goto f
a6:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		aa = cy
		goto f
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	aa = cA
	goto f
a7:
	e3 = m.G12
	if P == e3 {
		goto Y
	}
	e4 = m.G11
	if P == e4 {
		goto Y
	}
	e5 = m.G5
	if P != e5 {
		goto a9
	}
Y:
	e6 = m.G12
	cB = base.B2i32(P == e6)
	goto X
a9:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if cw <= cx {
		cB = cx
		goto X
	}
	o = e
	p = 2039
	q = cw
	r = 0
	goto b
a8:
	cD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if cD != 0 {
		aa = cD
		goto f
	}
	goto W
a5:
	fb = m.G5
	if ab != fb {
		goto ba
	}
	cH = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[75])))
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[83])))
	fd = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aN, fd)
	a = m.M
	if ac == 0 {
		goto bb
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		x = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cI + 1
	x = ac
Z:
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fi = m.G22
	if fh == fi {
		goto bc
	}
	Q = x
	cP = b + 100
	cQ = -2147483648
	C = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[84])))
	if D == 0 {
		goto be
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cR + 1
bf:
	k = m.Env.PyObject_Vectorcall(m, Q, cP, cQ, D)
	a = m.M
	if C == 0 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if k != 0 {
		goto bg
	}
	a0 = 0
	goto m
h:
	c5 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[75])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[85])))
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fr, aQ, fs)
	a = m.M
	if ae == 0 {
		goto bh
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c6 {
		n = ae
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6 + 1
	n = ae
ac:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fx != 0 {
		goto bi
	}
	A = fw + 49132
	B = 2048
	goto c
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	fp = m.G12
	fq = m.G11
	if c1 != 0 {
		goto bj
	}
	ad = fp
bk:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		l = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4 + 1
	l = ad
	goto h
be:
	c0 = 0
	aW = 2042
	au = e
	aj = Q
	av = d
	aw = c0
	ax = c0
	T = C
	goto y
ba:
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cZ {
		l = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = fo
	goto h
bb:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bl
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cJ, ff)
	a = m.M
	if fg == 0 {
		a0 = O
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cK = Fn5081(m, aN)
	a = m.M
	if cK == 0 {
		a0 = O
		goto m
	}
	x = cK
	goto Z
bc:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cL + 1
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cM {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cM + 1
bn:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	Q = aO
	cP = b + 96
	cQ = 1
	C = aP
	goto bd
bg:
	fk = m.G12
	if k == fk {
		goto ag
	}
	fl = m.G11
	if k == fl {
		goto ag
	}
	fm = m.G5
	if k != fm {
		goto bo
	}
ag:
	fn = m.G12
	c1 = base.B2i32(k == fn)
	goto ad
bo:
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cY {
		c1 = cY
		goto ad
	}
	ay = e
	az = 2042
	aA = k
	goto B
bj:
	ad = fq
	goto bk
bh:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bp
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, c7, fu)
	a = m.M
	if fv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c8 = Fn5081(m, aQ)
	a = m.M
	if c8 == 0 {
		goto E
	}
	n = c8
	goto ac
bi:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fz == 0 {
		A = fy + 21037
		B = 2049
		goto c
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fB == 0 {
		A = fA + 44991
		B = 2051
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if fD == 0 {
		A = fC + 51707
		B = 2052
		goto c
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fF == 0 {
		A = fE + 29576
		B = 2053
		goto c
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fH == 0 {
		A = fG + 37407
		B = 2054
		goto c
	}
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fJ == 0 {
		A = fI + 56530
		B = 2055
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fL == 0 {
		A = fK + 19363
		B = 2056
		goto c
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fN == 0 {
		A = fM + 59913
		B = 2057
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = m.G22
	if fO == fP {
		goto bq
	}
	dd = b + 96 | 4
	R = 0
	af = n
	de = -2147483636
br:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fS
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fZ
	df = 0
	ag = Fn5063(m, af, dd, de, df)
	a = m.M
	if R == df {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	if ag != 0 {
		goto bs
	}
	o = e
	p = 2046
	q = l
	r = 0
	goto b
bq:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
bt:
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = da + 1
bu:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	dd = b + 96
	R = aS
	af = aR
	de = 13
	goto br
bs:
	dk = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[75])))
	aT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[76])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, aT, f1)
	a = m.M
	if ah == 0 {
		goto bv
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dl {
		y = ah
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dl + 1
	y = ah
aj:
	f5 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[86])))
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dp == 0 {
		goto bw
	}
	f7 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, y, do)
	a = m.M
	z = f7
bx:
	if z != 0 {
		goto by
	}
	aW = 2060
	au = e
	aj = y
	av = d
	aw = l
	ax = ag
	T = 0
	goto y
bv:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bz
	}
	f2 = m.G17
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dm, f3)
	a = m.M
	if f4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dn = Fn5081(m, aT)
	a = m.M
	if dn == 0 {
		goto o
	}
	y = dn
	goto aj
bw:
	f8 = m.Env.PyObject_GetAttr(m, y, do)
	a = m.M
	z = f8
	goto bx
by:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ga = m.G22
	if f9 == ga {
		goto bA
	}
	dw = b + 100
	ai = z
	S = 0
	dx = -2147483646
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	dy = 0
	dz = Fn5063(m, ai, dw, dx, dy)
	a = m.M
	if S == dy {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	if dz == 0 {
		goto o
	}
	al = dz
	am = e
	an = d
	ao = l
	ap = ag
	goto j
bA:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ds + 1
bC:
	dt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto am
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	dw = b + 96
	ai = aU
	S = aV
	dx = 3
	goto bB
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bC, es, ap, bD, aR, bE, aS, bF, et, eu, aT, bG, aU, bH int32
	var aq, ev, ew, ex, ey, ez, bI, aV, aW, bJ, eA, bK, bL, aX, E, F int32
	var eB, eC, eD, eE, bM, aY, e, bN, l, bO, eF, aZ, bP, eG, eH, Z int32
	var bQ, eI, eJ, bR, eK, eL, eM, h, aa, bS, eN, eO, bT, bU, bV, bW int32
	var bX, ar, as, eP, bY, a0, eQ, a1, at, au, av, bZ, aw, f, ab, ax int32
	var ay, az, aA, aB, d, aC, s, p, i, z, g, eR, eS, b0, eT, a2 int32
	var b1, a3, b2, a4, b3, a5, b4, b5, eU, eV, eW, a6, b6, b7, n, b8 int32
	var b9, eX, eY, eZ, ca, e0, e1, e2, e3, e4, e5, e6, e7, e8, cb, cc int32
	var G, cd, e9, fa, fb, ce, cf, cg, ch, aD, ci, cj, ck, cl, cm, c int32
	var ac, cn, co, cp, fc, fd, cq, fe, ff, fg, v, cr, cs, ct, fh, cu int32
	var fi, cv, fj, fk, q, fl, fm, fn, fo, cw, cx, cy, cz, cA, cB, fp int32
	var fq, A, cC, cD, cE, cF, fr, fs, cG, cH, cI, o, r, cJ, cK, ft int32
	var fu, cL, fv, fw, fx, H, a7, fy, fz, t, cM, cN, cO, cP, cQ, cR int32
	var fA, fB, j, cS, a8, cT, cU, cV, cW, cX, a9, cY, fC, fD, cZ, c0 int32
	var c1, fE, fF, c2, fG, fH, fI, I, fJ, fK, u, c3, c4, c5, c6, fL int32
	var fM, fN, fO, c7, c8, c9, da, db, fP, fQ, J, dc, dd, fR, fS, fT int32
	var de, df, dg, aE, dh, fU, fV, di, fW, fX, dj, fY, fZ, f0, w, dk int32
	var f1, f2, dl, f3, f4, f5, k, dm, dn, f6, ad, f7, f8, ba, f9, ga int32
	var gb, do, x, gc, gd, ge, gf, gg, bb, dp, dq, dr, gh, ae, ds, dt int32
	var du, gi, gj, K, bc, dv, dw, dx, gk, gl, gm, gn, gp, gq, gr, gs int32
	var dy, dz, gt, L, af, dA, dB, bd, be, N, O, bf, bg, bh, bi, bj int32
	var bk, bl, dC, dD, dE, dF, dG, dH, P, ag, ah, ai, aj, ak, al, am int32
	var dI, dJ, Q, dK, bm, bn, bo, bp, bq, br, bs, bt, bu, B, C, aF int32
	var aG, aH, aI, aJ, aK, R, aL, D, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bv, bw, bx, by, bz, bA, bB, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var S, T, U, V, W, X, Y, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, y, aM, eg, eh, aN, ei, ej, an, aO, gu, gv int32
	var gw, aP, ek, el, aQ, em, en, eo, ao int32
	var gx, gy, gz, ep, eq int64
	var gA float64
	_, _ = ex, gw
	er = m.G0
	b = er - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	gx = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gx
	if l3 == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto e
	}
	if ap == 0 {
		goto I
	}
	bD = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 68598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21106
	ev = m.G13
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aq+104387, b)
	a = m.M
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto n
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	eo = m.G1
	Fn5516(m, eo+68558, 2004, eo+2659)
	a = m.M
	ao = 0
g:
	m.G0 = b + 80
	return ao
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 68598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 21106
	gu = m.G13
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, aO+104387, b+32)
	a = m.M
	goto e
ax:
	an = E + 2
	goto b
ay:
	an = E + 3
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bN = 0
	l = m.Env.PyList_New(m, bN)
	a = m.M
	if l != 0 {
		goto az
	}
	bO = m.G1
	Fn5516(m, bO+68558, 2013, bO+2659)
	a = m.M
	y = bN
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN == 0 {
		ao = y
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		ao = y
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		ao = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ao = y
	goto g
K:
	bI = (2 - l2) & 3
	if bI == 0 {
		aX = l2
		goto aA
	}
	aV = l2
	aW = b + 72 + l2<<2
	bJ = bI
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eA == 0 {
		an = aV
		goto b
	}
	bK = aV + 1
	bL = bJ + -1
	if bL != 0 {
		aV = bK
		aW = aW + 4
		bJ = bL
		goto aB
	}
	aX = bK
aA:
	if uint32(l2+1) < 3 {
		goto h
	}
	E = aX
	F = b + 72 + aX<<2
aC:
	eB = *(*int32)(unsafe.Add(a, uint32(F)))
	if eB == 0 {
		an = E
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if eC != 0 {
		goto aD
	}
	an = E + 1
	goto b
au:
	ey = m.G1
	ez = Fn5653(m, l3, bD, b+56, b+72, l2, ap, ey+68598)
	a = m.M
	if ez < 0 {
		goto e
	}
	goto K
I:
	if l2 != 2 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	goto h
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bF + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	et = m.G1
	eu = Fn5653(m, l3, bD, b+56, b+72, l2, ap, et+68598)
	a = m.M
	if eu < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
av:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto J
aD:
	eD = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if eD == 0 {
		goto ax
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if eE == 0 {
		goto ay
	}
	bM = E + 4
	if bM != 2 {
		E = bM
		F = F + 16
		goto aC
	}
	goto h
az:
	eF = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[89])))
	bP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bP {
		Z = aZ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP + 1
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[89])))
	Z = eH
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eI = m.G10
	eJ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[90])))
	if bQ == eI {
		goto aJ
	}
	eK = m.G38
	if bQ != eK {
		goto aK
	}
aJ:
	eL = Fn5674(m, aY, bR)
	a = m.M
	h = eL
aL:
	if h != 0 {
		goto aM
	}
	aa = 0
	dU = 2016
	dV = aa
	dW = aa
	dX = Z
	dY = aa
	dZ = aa
	d0 = aa
aN:
	d1 = m.G1
	Fn5516(m, d1+68558, dU, d1+2659)
	a = m.M
	S = dV
	T = dW
	U = 0
	V = dX
	W = dY
	X = dZ
	Y = d0
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if V == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if T == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if Y == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	if S == 0 {
		y = U
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ee {
		y = U
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ef
	if ef != 0 {
		y = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	y = U
	goto i
aK:
	eM = m.Env.PyObject_GetItem(m, aY, bR)
	a = m.M
	h = eM
	goto aL
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eN = m.G37
	if bS == eN {
		goto aO
	}
	eO = m.G32
	if bS != eO {
		goto aP
	}
aO:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT <= 1073741823 {
		goto aQ
	}
	aw = 0
	f = h
	ab = 0
u:
	ax = 0
	ay = ax
	az = ax
	aA = ax
	aB = aw
	d = Z
	aC = ax
v:
	s = ay
	p = az
	i = aA
	z = aB
	g = aC
aR:
	if ab != 0 {
		goto aS
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = m.G37
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR != eS {
		goto aT
	}
	if b0 <= z {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(eT+z<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b1 < 1073741824 {
		a4 = a2
		b3 = b1
		goto N
	}
	a5 = a2
O:
	c = a5
	ac = z + 1
aU:
	if s == 0 {
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G10
	fd = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[91])))
	if cp == fc {
		goto aV
	}
	fe = m.G38
	if cp != fe {
		goto aW
	}
aV:
	ff = Fn5674(m, c, cq)
	a = m.M
	v = ff
aX:
	cr = 0
	if v != 0 {
		goto aY
	}
	bj = p
	bk = g
	bl = 2017
P:
	dC = 0
	dD = dC
	dE = bj
	dF = bk
	dG = bl
	dH = dC
aZ:
	bn = cr
	bo = dD
	bp = 0
	bq = dE
	br = dF
	bs = i
	bt = dG
	bu = dH
Q:
	B = bn
	C = bo
	aF = bp
	aG = bq
	aH = d
	aI = c
	aJ = br
	aK = bs
	R = f
	aL = bt
	D = bu
x:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if B == 0 {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto z
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	bv = aF
	bw = aG
	bx = aH
	by = aI
	bz = aJ
	bA = aK
	bB = aL
S:
	dT = m.G1
	Fn5516(m, dT+68558, bB, dT+2659)
	a = m.M
	S = bv
	T = bw
	U = 0
	V = bx
	W = by
	X = bz
	Y = bA
	goto L
T:
	bm = 0
	bn = cr
	bo = bm
	bp = bm
	bq = v
	br = g
	bs = i
	bt = dK
	bu = bm
	goto Q
k:
	dI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dI {
		goto U
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dJ
	if dJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	Q = 0
	if al == Q {
		bv = Q
		bw = ag
		bx = ah
		by = ai
		bz = aj
		bA = ak
		bB = am
		goto S
	}
	B = Q
	C = Q
	aF = Q
	aG = ag
	aH = ah
	aI = ai
	aJ = aj
	aK = ak
	R = al
	aL = am
	D = Q
	goto x
V:
	if 1073741823 < a1 {
		aw = at
		f = au
		ab = av
		goto u
	}
	bZ = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		aw = at
		f = au
		ab = av
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aw = at
	f = au
	ab = av
	goto u
aP:
	bW = 2016
	bX = 0
	ar = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ar != 0 {
		goto a0
	}
	as = 0
	P = h
	ag = as
	ah = Z
	ai = bX
	aj = as
	ak = as
	al = as
	am = bW
	goto k
aQ:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	bV = 0
	a1 = bU
	at = bV
	au = h
	av = bV
	goto V
a0:
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	if bY == 0 {
		a0 = 0
		P = h
		ag = a0
		ah = Z
		ai = bX
		aj = a0
		ak = a0
		al = ar
		am = bW
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = eQ
	at = -1
	au = ar
	av = bY
	goto V
B:
	bn = bf
	bo = bg
	bp = 0
	bq = o
	br = r
	bs = j
	bt = bh
	bu = bi
	goto Q
a:
	bf = N
	bg = 0
	bh = O
	bi = a9
	goto B
W:
	N = 0
	O = cY
	goto a
a1:
	P = bd
	ag = o
	ah = d
	ai = c
	aj = r
	ak = j
	al = f
	am = be
	goto k
C:
	goto a1
a2:
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G24
	gj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[92])))
	if du != gi {
		goto a3
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc&1 == 0 {
		goto a4
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dv {
		af = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dv + 1
	af = K
X:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		ay = c
		az = o
		aA = j
		aB = ac
		d = af
		aC = r
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		ay = c
		az = o
		aA = j
		aB = ac
		d = af
		aC = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ay = c
	az = o
	aA = j
	aB = ac
	d = af
	aC = r
	goto v
Y:
	B = ci
	C = cj
	aF = 0
	aG = p
	aH = d
	aI = s
	aJ = g
	aK = i
	R = ck
	aL = cl
	D = cm
	goto x
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto a5
	}
	bv = 0
	bw = p
	bx = d
	by = s
	bz = g
	bA = i
	bB = 2033
	goto S
aS:
	b4 = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b4 != 0 {
		c = b4
		ac = z
		goto aU
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto j
	}
	eU = m.G27
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = Fn5540(m, b5, eV)
	a = m.M
	if eW != 0 {
		goto a6
	}
	a6 = 0
	ci = a6
	cj = a6
	ck = f
	cl = 2016
	cm = a6
	goto Y
N:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
	a5 = a4
	goto O
aT:
	if b0 <= z {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+16+z<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		a5 = a3
		goto O
	}
	a4 = a3
	b3 = b2
	goto N
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a5:
	b8 = 0
	b9 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93])))
	eY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	eZ = m.Env.PyDict_SetItem(m, n, eX, eY)
	a = m.M
	if !(b8 <= eZ) {
		ca = 0
		ci = b8
		cj = ca
		ck = n
		cl = 2033
		cm = ca
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e0 == 0 {
		goto aa
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[95])))
	e3 = m.Env.PyDict_SetItem(m, n, e2, l)
	a = m.M
	if 0 <= e3 {
		goto aa
	}
	aD = 2035
D:
	dU = aD
	dV = n
	dW = p
	dX = d
	dY = s
	dZ = g
	d0 = i
	goto aN
aa:
	e4 = m.G5
	if d == e4 {
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5&1 != 0 {
		goto ab
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[96])))
	e8 = m.Env.PyDict_SetItem(m, n, e7, d)
	a = m.M
	if !(0 <= e8) {
		aD = 2037
		goto D
	}
ab:
	cb = 2038
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cc == -1 {
		aD = cb
		goto D
	}
	G = m.Env.PyLong_FromSsize_t(m, cc)
	a = m.M
	if G == 0 {
		aD = cb
		goto D
	}
	cd = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[97])))
	fb = m.Env.PyDict_SetItem(m, n, fa, G)
	a = m.M
	if !(cd <= fb) {
		ce = 0
		B = cd
		C = ce
		aF = n
		aG = p
		aH = d
		aI = s
		aJ = g
		aK = i
		R = G
		aL = 2038
		D = ce
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ch + 1
a7:
	S = n
	T = p
	U = n
	V = d
	W = s
	X = g
	Y = i
	goto L
aW:
	fg = m.Env.PyObject_GetItem(m, c, cq)
	a = m.M
	v = fg
	goto aX
aY:
	if p == 0 {
		goto E
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	fh = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[98])))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cv == 0 {
		goto a8
	}
	fj = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, e, cu)
	a = m.M
	q = fj
a9:
	if q != 0 {
		goto ba
	}
	dK = 2018
	goto T
a8:
	fk = m.Env.PyObject_GetAttr(m, e, cu)
	a = m.M
	q = fk
	goto a9
ba:
	fl = m.G12
	if q == fl {
		goto ad
	}
	fm = m.G11
	if q == fm {
		goto ad
	}
	fn = m.G5
	if q != fn {
		goto bb
	}
ad:
	fo = m.G12
	cx = base.B2i32(q == fo)
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if cx != 0 {
		goto bd
	}
	o = v
	r = g
af:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
be:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = m.G10
	fu = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[99])))
	if cK == ft {
		goto bf
	}
	fv = m.G38
	if cK != fv {
		goto bg
	}
bf:
	fw = Fn5674(m, c, cL)
	a = m.M
	H = fw
bh:
	a7 = 2023
	if H != 0 {
		goto bi
	}
	dD = 0
	dE = o
	dF = r
	dG = a7
	dH = e
	goto aZ
bb:
	cw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bc
	}
	P = q
	ag = v
	ah = d
	ai = c
	aj = g
	ak = i
	al = f
	am = 2018
	goto k
bd:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bj:
	cB = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	A = m.Env.PyObject_VectorcallMethod(m, fq, b+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if A == 0 {
		dK = 2019
		goto T
	}
	if g == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+87)))
	if fs&16 == 0 {
		o = v
		r = A
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cG + 1
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	o = A
	r = A
	goto af
bg:
	fx = m.Env.PyObject_GetItem(m, c, cL)
	a = m.M
	H = fx
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	t = m.Env.PyObject_VectorcallMethod(m, fz, b+56, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if t == 0 {
		bj = o
		bk = r
		bl = a7
		goto P
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ + 1
bl:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	j = m.Env.PyObject_VectorcallMethod(m, fB, b+56, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto G
	}
	a8 = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		cU = a8
		goto bm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto G
	}
	cU = cT
bm:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if j == 0 {
		bj = o
		bk = r
		bl = a7
		goto P
	}
	if i == 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	a9 = 0
	cY = 2024
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[104])))
	cZ = m.Env.PySequence_Contains(m, j, fD)
	a = m.M
	if cZ < a9 {
		goto W
	}
	if cZ != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = m.G10
	fF = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[99])))
	if c1 == fE {
		goto bo
	}
	fG = m.G38
	if c1 != fG {
		goto bp
	}
bo:
	fH = Fn5674(m, c, c2)
	a = m.M
	I = fH
bq:
	if I != 0 {
		goto br
	}
	bf = 0
	bg = e
	bh = cY
	bi = a9
	goto B
c:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dg <= aE {
		goto ak
	}
	if aE <= dg>>1 {
		goto ak
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aE + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aE<<2))) = j
bt:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = m.G10
	fX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[99])))
	if di == fW {
		goto bu
	}
	fY = m.G38
	if di != fY {
		goto bv
	}
bu:
	fZ = Fn5674(m, c, dj)
	a = m.M
	w = fZ
bw:
	if w != 0 {
		goto bx
	}
	N = 0
	O = 2028
	goto a
bp:
	fI = m.Env.PyObject_GetItem(m, c, c2)
	a = m.M
	I = fI
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	u = m.Env.PyObject_VectorcallMethod(m, fK, b+56, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	if u == 0 {
		goto W
	}
	fL = m.G12
	if u == fL {
		goto an
	}
	fM = m.G11
	if u == fM {
		goto an
	}
	fN = m.G5
	if u != fN {
		goto by
	}
an:
	fO = m.G12
	c8 = base.B2i32(u == fO)
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	if c8 == 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = db + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = m.Env.PyObject_VectorcallMethod(m, fQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto ap
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if J != 0 {
		goto bB
	}
	N = 0
	O = 2025
	goto a
by:
	c7 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bz
	}
	bd = u
	be = 2024
	goto C
bB:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[104])))
	fT = m.Env.PyObject_SetItem(m, j, fS, J)
	a = m.M
	if !(0 <= fT) {
		bd = J
		be = 2025
		goto C
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
ak:
	fV = m.Env.PyList_Append(m, l, j)
	a = m.M
	if fV != -1 {
		goto bt
	}
	N = 0
	O = 2026
	goto a
bv:
	f0 = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	w = f0
	goto bw
bx:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f1 = m.G10
	f2 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[93])))
	if dk == f1 {
		goto bC
	}
	f3 = m.G38
	if dk != f3 {
		goto bD
	}
bC:
	f4 = Fn5674(m, w, dl)
	a = m.M
	k = f4
bE:
	if k != 0 {
		goto bF
	}
	bd = w
	be = 2028
	goto C
bD:
	f5 = m.Env.PyObject_GetItem(m, w, dl)
	a = m.M
	k = f5
	goto bE
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	f6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[107])))
	f7 = m.G5
	if ad != f7 {
		goto bG
	}
	f8 = m.G5
	if k != f8 {
		goto l
	}
	ae = 0
m:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if ae == 0 {
		s = c
		p = o
		i = j
		z = ac
		g = r
		goto aR
	}
	goto a2
bH:
	gh = m.Env.PyUnicode_Equal(m, k, ad)
	a = m.M
	ae = base.B2i32(gh == 0)
	goto m
l:
	do = 2028
	x = m.Env.PyObject_RichCompare(m, k, ad, int32(3))
	a = m.M
	if x == 0 {
		N = k
		O = do
		goto a
	}
	gc = m.G12
	if x == gc {
		goto as
	}
	gd = m.G11
	if x == gd {
		goto as
	}
	ge = m.G5
	if x != ge {
		goto bI
	}
as:
	gf = m.G12
	bb = base.B2i32(x == gf)
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	dr = 0
	if dr <= bb {
		ae = bb
		goto m
	}
	bf = k
	bg = dr
	bh = do
	bi = 0
	goto B
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f9 = m.G23
	if ba == f9 {
		goto l
	}
	ga = m.G24
	if ba != ga {
		goto bK
	}
	if k != ad {
		goto l
	}
	ae = 0
	goto m
bK:
	gb = m.G25
	if ba != gb {
		goto l
	}
	if k != ad {
		goto bH
	}
	ae = 0
	goto m
bI:
	gg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bb = gg
	goto bJ
d:
	if L != 0 {
		af = L
		goto X
	}
	N = 0
	O = 2031
	goto a
bL:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dw != 0 {
		goto bM
	}
	dz = dy
bN:
	gt = m.Env.PyLong_FromLong(m, dz+1)
	a = m.M
	L = gt
	goto d
a3:
	gq = m.G23
	if du != gq {
		goto bO
	}
	gA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gA, float64(1)))
	a = m.M
	L = gr
	goto d
a4:
	dw = bc & 2
	dx = int32(uint32(bc) >> 3)
	if dx == 1 {
		goto bL
	}
	if dx != 2 {
		goto bP
	}
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ep = gy<<30 | gz
	if dw != 0 {
		goto bQ
	}
	eq = ep
bR:
	gk = m.Env.PyLong_FromLongLong(m, eq+1)
	a = m.M
	L = gk
	goto d
bP:
	gl = m.G24
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	L = gp
	goto d
bQ:
	eq = 0 - ep
	goto bR
bO:
	gs = m.Env.PyNumber_InPlaceAdd(m, d, K)
	a = m.M
	L = gs
	goto d
bM:
	dz = 0 - dy
	goto bN
}
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, en, b, bs, as, bt, aL, bu, aM, bv, aN, bw, eo, ep, aO, bx int32
	var aP, by, aQ, bz, at, eq, er, es, et, eu, bA, bB, aR, aS, ev, aT int32
	var aU, E, F, ew, ex, ey, ez, bC, G, W, d, bD, l, bE, eA, aV int32
	var bF, eB, eC, au, bG, eD, eE, bH, bI, av, X, eF, bJ, aw, h, bK int32
	var aW, aX, ax, ay, az, c, aA, j, f, D, i, eG, eH, bL, eI, aY int32
	var bM, aZ, bN, a0, bO, a1, bP, bQ, eJ, eK, eL, bR, bS, g, bT, bU int32
	var eM, eN, eO, bV, bW, bX, eP, bY, eQ, eR, eS, eT, eU, bZ, eV, eW int32
	var eX, eY, eZ, e0, e1, b0, b1, b2, b3, e2, e3, b4, q, b5, b6, e4 int32
	var e5, e6, e7, b7, b8, b9, ca, H, cb, e8, e9, fa, a2, cc, cd, ce int32
	var fb, fc, fd, Y, cf, cg, e, Z, ch, ci, cj, fe, ff, n, ck, cl int32
	var a3, cm, cn, co, cp, fg, fh, cq, fi, fj, fk, I, cr, fl, fm, r int32
	var cs, ct, cu, cv, cw, cx, fn, fo, k, cy, a4, cz, cA, cB, cC, cD int32
	var aa, aB, fp, fq, cE, cF, cG, fr, fs, cH, ft, fu, fv, J, cI, fw int32
	var fx, s, cJ, cK, cL, cM, fy, fz, fA, fB, cN, cO, cP, cQ, cR, cS int32
	var fC, fD, K, cT, cU, cV, cW, fE, fF, fG, cX, cY, cZ, aC, c0, fH int32
	var c1, c2, c3, fI, c4, fJ, fK, c5, fL, fM, fN, t, a5, c6, fO, fP int32
	var c7, fQ, fR, fS, o, c8, c9, fT, ab, fU, fV, a6, fW, fX, fY, u int32
	var fZ, f0, f1, f2, f3, a7, da, db, dc, f4, ac, dd, de, df, f5, f6 int32
	var L, a8, dg, dh, di, f7, f8, f9, ga, gb, gc, gd, ge, dj, dk, gf int32
	var N, ad, dl, dm, dn, do, dp, dq, dr, ds, dt, O, ae, af, ag, ah int32
	var ai, aj, ak, a9, ba, bb, bc, bd, be, bf, bg, du, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, al, am, an, aD, dv, dw, dx, dy, dz, dA int32
	var ao, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, v, w, x, y, z, A, B, dT, P, Q, R, S, T int32
	var U, V, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var C, p, aE, d8, d9, aF, ea, eb, aG, ec, ed, ap, aH, gg, gh, gi int32
	var aI, ee, ef, aJ, eg, eh, aK, ei, ej, ek, aq, ar int32
	var gj, gk, gl, gm, el, em int64
	var gn float64
	_, _ = es, gi
	br = 0
	en = m.G0
	b = en - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bs = m.G1
	gj = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gk
	if l3 == br {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto H
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 61570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 21106
	eq = m.G13
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, at+104387, b)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aJ == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
p:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
q:
	ek = m.G1
	Fn5516(m, ek+61530, 2116, ek+2659)
	a = m.M
	aq = 0
	ar = b
i:
	m.G0 = ar + 96
	return aq
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == 0 {
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto h
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ef
	if ef != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 61570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21106
	gg = m.G13
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aH+104387, b+32)
	a = m.M
	goto g
ax:
	ap = F + 2
	goto c
ay:
	ap = F + 3
	goto c
az:
	ap = l2 + aS
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = 0
	l = m.Env.PyList_New(m, bD)
	a = m.M
	if l != 0 {
		goto aA
	}
	bE = m.G1
	Fn5516(m, bE+61530, 2127, bE+2659)
	a = m.M
	C = bD
	p = b
k:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if aE == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if aF == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if aG == 0 {
		aq = C
		ar = p
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		aq = C
		ar = p
		goto i
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		aq = C
		ar = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	aq = C
	ar = p
	goto i
K:
	bA = 3
	bB = l2 & bA
	if bB == bA {
		aU = l2
		goto aB
	}
	aR = b + 80 + l2<<2
	aS = 0
aC:
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ev == 0 {
		goto az
	}
	aT = aS + 1
	if bB^aT != 3 {
		aR = aR + 4
		aS = aT
		goto aC
	}
	aU = l2 + aT
aB:
	if uint32(l2) < 3 {
		goto j
	}
	E = b + 80 + aU<<2
	F = aU
aD:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if ew == 0 {
		ap = F
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ex != 0 {
		goto aE
	}
	ap = F + 1
	goto c
au:
	et = m.G1
	eu = Fn5653(m, l3, bt, b+64, b+80, l2, as, et+61570)
	a = m.M
	if eu < 0 {
		goto g
	}
	goto K
H:
	if l2 != 3 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = by + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	goto j
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	eo = m.G1
	ep = Fn5653(m, l3, bt, b+64, b+80, l2, as, eo+61570)
	a = m.M
	if ep < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto K
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	goto I
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	goto J
aE:
	ey = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ey == 0 {
		goto ax
	}
	ez = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ez == 0 {
		goto ay
	}
	bC = F + 4
	if bC != 3 {
		E = E + 16
		F = bC
		goto aD
	}
	goto j
aA:
	eA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[89])))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		au = aV
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[89])))
	au = eC
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eD = m.G37
	if bG == eD {
		goto aM
	}
	eE = m.G32
	if bG != eE {
		goto aN
	}
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		bI = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bH + 1
	bI = 0
aO:
	h = W
	bK = 0
	aW = bI
aP:
	aX = 0
	ax = aX
	ay = aX
	az = bK
	c = au
	aA = aX
t:
	j = ax
	f = ay
	D = az
	i = aA
aQ:
	if aW != 0 {
		goto aR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eH = m.G37
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eG != eH {
		goto aS
	}
	if bL <= D {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eI+D<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bM < 1073741824 {
		a0 = aY
		bO = bM
		goto L
	}
	a1 = aY
M:
	e = a1
	Z = D + 1
aT:
	if j == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto N
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	a3 = 0
	if n != 0 {
		goto aV
	}
	ae = h
	af = c
	ag = e
	ah = i
	ai = f
	aj = 2131
	ak = a3
m:
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	be = aj
	bf = ak
	bg = 0
O:
	du = 0
	bh = du
	bi = du
	bj = a9
	bk = ba
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
P:
	al = bh
	am = 0
	an = bi
	aD = bj
	dv = bk
	dw = bl
	dx = bm
	dy = bn
	dz = bo
	dA = bp
	ao = bq
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if am == 0 {
		goto v
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if ao == 0 {
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto y
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	dL = dA
	dM = dv
	dN = dw
	dO = dx
	dP = dy
	dQ = dz
aX:
	dR = m.G1
	Fn5516(m, dR+61530, dQ, dR+2659)
	a = m.M
	dS = 0
	P = dS
	Q = dS
	R = dL
	S = dM
	T = dN
	U = dO
	V = dP
R:
	dU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if S == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dW {
		goto z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dX
	if dX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dY {
		goto A
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ
	if dZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	if P == 0 {
		C = Q
		p = b
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		C = Q
		p = b
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		C = Q
		p = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = Q
	p = b
	goto k
a:
	dT = m.G1
	Fn5516(m, dT+61530, w, dT+2659)
	a = m.M
	P = v
	Q = 0
	R = x
	S = y
	T = z
	U = A
	V = B
	goto R
aN:
	av = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if av == 0 {
		X = 0
		v = X
		w = 2130
		x = X
		y = au
		z = X
		A = X
		B = X
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eF)+112))
	if bJ != 0 {
		h = av
		bK = -1
		aW = bJ
		goto aP
	}
	aw = 0
	ae = av
	af = au
	ag = aw
	ah = aw
	ai = aw
	aj = 2130
	ak = aw
	goto m
T:
	ae = h
	af = c
	ag = e
	ah = n
	ai = f
	aj = cr
	ak = a3
	goto m
b:
	ae = h
	af = c
	ag = e
	ah = n
	ai = k
	aj = O
	ak = aa
	goto m
U:
	dt = 0
	al = dt
	am = dp
	an = dt
	aD = h
	dv = c
	dw = e
	dx = n
	dy = k
	dz = dq
	dA = dr
	ao = ds
	goto aW
aY:
	bh = 0
	bi = o
	bj = h
	bk = c
	bl = e
	bm = n
	bn = k
	bo = a5
	bp = dn
	bq = do
	goto P
V:
	goto aY
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = m.G24
	f6 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[92])))
	if df != f5 {
		goto a0
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8&1 == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		ad = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dg + 1
	ad = L
W:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		ax = e
		ay = k
		az = Z
		c = ad
		aA = n
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		ax = e
		ay = k
		az = Z
		c = ad
		aA = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = e
	ay = k
	az = Z
	c = ad
	aA = n
	goto t
a2:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eP == 0 {
		goto X
	}
	bY = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[95])))
	eS = m.Env.PyDict_SetItem(m, g, eR, l)
	a = m.M
	if bY <= eS {
		goto X
	}
	v = bY
	w = 2146
	x = g
	y = c
	z = j
	A = i
	B = f
	goto a
Y:
	ae = bV
	af = c
	ag = j
	ah = i
	ai = f
	aj = bW
	ak = bX
	goto m
l:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto a3
	}
	dL = 0
	dM = c
	dN = j
	dO = i
	dP = f
	dQ = 2144
	goto aX
aR:
	bP = m.T0[aW].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bP != 0 {
		e = bP
		Z = D
		goto aT
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto l
	}
	eJ = m.G27
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = Fn5540(m, bQ, eK)
	a = m.M
	if eL != 0 {
		goto a4
	}
	bV = h
	bW = 2130
	bX = 0
	goto Y
L:
	*(*int32)(unsafe.Add(a, uint32(a0))) = bO + 1
	a1 = a0
	goto M
aS:
	if bL <= D {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+16+D<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bN {
		a1 = aZ
		goto M
	}
	a0 = aZ
	bO = bN
	goto L
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a3:
	bT = 0
	bU = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[94])))
	eO = m.Env.PyDict_SetItem(m, g, eM, eN)
	a = m.M
	if bT <= eO {
		goto a2
	}
	bV = g
	bW = 2144
	bX = bT
	goto Y
X:
	eT = m.G5
	if c == eT {
		goto aa
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eU&1 != 0 {
		goto aa
	}
	bZ = 0
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[96])))
	eX = m.Env.PyDict_SetItem(m, g, eW, c)
	a = m.M
	if !(bZ <= eX) {
		v = bZ
		w = 2148
		x = g
		y = c
		z = j
		A = i
		B = f
		goto a
	}
aa:
	eY = m.G12
	if G == eY {
		goto ab
	}
	eZ = m.G11
	if G == eZ {
		goto ab
	}
	e0 = m.G5
	if G != e0 {
		goto a5
	}
ab:
	e1 = m.G12
	b2 = base.B2i32(G == e1)
a6:
	if b2 == 0 {
		goto a7
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b4 = 0
	q = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto ac
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if q != 0 {
		goto a9
	}
	v = b4
	w = 2151
	x = g
	y = c
	z = j
	A = i
	B = f
	goto a
a5:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if b0 <= b1 {
		b2 = b1
		goto a6
	}
	v = b0
	w = 2150
	x = g
	y = c
	z = j
	A = i
	B = f
	goto a
ad:
	v = q
	w = cg
	x = g
	y = c
	z = j
	A = i
	B = f
	goto a
d:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
ba:
	P = Y
	Q = g
	R = g
	S = c
	T = j
	U = i
	V = f
	goto R
ae:
	if ce != 0 {
		goto bb
	}
	Y = q
	goto d
a7:
	b8 = 2155
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ca != -1 {
		goto bc
	}
	v = b9
	w = b8
	x = g
	y = c
	z = j
	A = i
	B = f
	goto a
a9:
	e4 = m.G12
	if q == e4 {
		goto af
	}
	e5 = m.G11
	if q == e5 {
		goto af
	}
	e6 = m.G5
	if q != e6 {
		goto bd
	}
af:
	e7 = m.G12
	ce = base.B2i32(q == e7)
	goto ae
bd:
	b7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= b7 {
		ce = b7
		goto ae
	}
	cg = 2152
	goto ad
bc:
	H = m.Env.PyLong_FromSsize_t(m, ca)
	a = m.M
	if H == 0 {
		v = b9
		w = b8
		x = g
		y = c
		z = j
		A = i
		B = f
		goto a
	}
	cb = 0
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[97])))
	fa = m.Env.PyDict_SetItem(m, g, e9, H)
	a = m.M
	if !(cb <= fa) {
		a9 = H
		ba = c
		bb = j
		bc = i
		bd = f
		be = 2155
		bf = g
		bg = cb
		goto O
	}
	a2 = 0
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		Y = a2
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		Y = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = a2
	goto d
bb:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[111])))
	fd = m.Env.PyDict_SetItem(m, g, fc, q)
	a = m.M
	if !(fd < 0) {
		Y = q
		goto d
	}
	cg = 2153
	goto ad
aV:
	if i == 0 {
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto E
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
be:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = m.G10
	fh = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[99])))
	if cp == fg {
		goto bf
	}
	fi = m.G38
	if cp != fi {
		goto bg
	}
bf:
	fj = Fn5674(m, e, cq)
	a = m.M
	I = fj
bh:
	cr = 2133
	if I != 0 {
		goto bi
	}
	a9 = h
	ba = c
	bb = e
	bc = n
	bd = f
	be = cr
	bf = a3
	bg = d
	goto O
bg:
	fk = m.Env.PyObject_GetItem(m, e, cq)
	a = m.M
	I = fk
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	if r == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
bj:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	k = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto F
	}
	a4 = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		cA = a4
		goto bk
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz
bk:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if k == 0 {
		goto T
	}
	if f == 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aa = 0
	aB = 2134
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[104])))
	cE = m.Env.PySequence_Contains(m, k, fq)
	a = m.M
	if cE < aa {
		O = aB
		goto b
	}
	if cE != 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
bl:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fr = m.G10
	fs = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[99])))
	if cG == fr {
		goto bm
	}
	ft = m.G38
	if cG != ft {
		goto bn
	}
bm:
	fu = Fn5674(m, e, cH)
	a = m.M
	J = fu
bo:
	if J != 0 {
		goto bp
	}
	cI = 0
	bh = d
	bi = cI
	bj = h
	bk = c
	bl = e
	bm = n
	bn = k
	bo = aB
	bp = aa
	bq = cI
	goto P
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G10
	fK = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[99])))
	if c4 == fJ {
		goto bq
	}
	fL = m.G38
	if c4 != fL {
		goto br
	}
bq:
	fM = Fn5674(m, e, c5)
	a = m.M
	t = fM
bs:
	a5 = 2138
	if t == 0 {
		O = a5
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fO = m.G10
	fP = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[93])))
	if c6 == fO {
		goto bt
	}
	fQ = m.G38
	if c6 != fQ {
		goto bu
	}
bt:
	fR = Fn5674(m, t, c7)
	a = m.M
	o = fR
bv:
	if o != 0 {
		goto bw
	}
	dp = t
	dq = a5
	dr = aa
	ds = 0
	goto U
aj:
	fI = m.Env.PyList_Append(m, l, k)
	a = m.M
	if fI != -1 {
		goto ai
	}
	O = 2136
	goto b
ak:
	dp = c1
	dq = c2
	dr = 0
	ds = c3
	goto U
e:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cZ <= aC {
		goto aj
	}
	if aC <= cZ>>1 {
		goto aj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aC + 1
	fH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+aC<<2))) = k
	goto ai
bn:
	fv = m.Env.PyObject_GetItem(m, e, cH)
	a = m.M
	J = fv
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, fx, b+64, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if s == 0 {
		O = aB
		goto b
	}
	fy = m.G12
	if s == fy {
		goto an
	}
	fz = m.G11
	if s == fz {
		goto an
	}
	fA = m.G5
	if s != fA {
		goto by
	}
an:
	fB = m.G12
	cP = base.B2i32(s == fB)
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto ao
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	if cP == 0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cS + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	cV = 2135
	if K == 0 {
		O = cV
		goto b
	}
	cW = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[104])))
	fG = m.Env.PyObject_SetItem(m, k, fF, K)
	a = m.M
	if fG < cW {
		c1 = K
		c2 = cV
		c3 = cW
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cY
	if cY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
by:
	cN = 0
	cO = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cO < cN {
		c1 = s
		c2 = aB
		c3 = cN
		goto ak
	}
	cP = cO
	goto bz
br:
	fN = m.Env.PyObject_GetItem(m, e, c5)
	a = m.M
	t = fN
	goto bs
bu:
	fS = m.Env.PyObject_GetItem(m, t, c7)
	a = m.M
	o = fS
	goto bv
bw:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	fT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[107])))
	fU = m.G5
	if ab != fU {
		goto bB
	}
	fV = m.G5
	if o != fV {
		goto n
	}
	ac = 0
o:
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto ar
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	if ac == 0 {
		j = e
		f = k
		D = Z
		i = n
		goto aQ
	}
	goto aZ
bC:
	f4 = m.Env.PyUnicode_Equal(m, o, ab)
	a = m.M
	ac = base.B2i32(f4 == 0)
	goto o
n:
	u = m.Env.PyObject_RichCompare(m, o, ab, int32(3))
	a = m.M
	if u != 0 {
		goto bD
	}
	dn = aa
	do = 0
	goto V
bB:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fW = m.G23
	if a6 == fW {
		goto n
	}
	fX = m.G24
	if a6 != fX {
		goto bE
	}
	if o != ab {
		goto n
	}
	ac = 0
	goto o
bE:
	fY = m.G25
	if a6 != fY {
		goto n
	}
	if o != ab {
		goto bC
	}
	ac = 0
	goto o
bD:
	fZ = m.G12
	if u == fZ {
		goto as
	}
	f0 = m.G11
	if u == f0 {
		goto as
	}
	f1 = m.G5
	if u != f1 {
		goto bF
	}
as:
	f2 = m.G12
	a7 = base.B2i32(u == f2)
bG:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	dc = 0
	if dc <= a7 {
		ac = a7
		goto o
	}
	dn = 0
	do = dc
	goto V
bF:
	f3 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	a7 = f3
	goto bG
f:
	if N != 0 {
		ad = N
		goto W
	}
	O = 2142
	goto b
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dh != 0 {
		goto bI
	}
	dk = dj
bJ:
	gf = m.Env.PyLong_FromLong(m, dk+1)
	a = m.M
	N = gf
	goto f
a0:
	gc = m.G23
	if df != gc {
		goto bK
	}
	gn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gd = m.Env.PyFloat_FromDouble(m, base.F64_add(gn, float64(1)))
	a = m.M
	N = gd
	goto f
a1:
	dh = a8 & 2
	di = int32(uint32(a8) >> 3)
	if di == 1 {
		goto bH
	}
	if di != 2 {
		goto bL
	}
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	el = gl<<30 | gm
	if dh != 0 {
		goto bM
	}
	em = el
bN:
	f7 = m.Env.PyLong_FromLongLong(m, em+1)
	a = m.M
	N = f7
	goto f
bL:
	f8 = m.G24
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+48))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	N = gb
	goto f
bM:
	em = 0 - el
	goto bN
bK:
	ge = m.Env.PyNumber_InPlaceAdd(m, c, L)
	a = m.M
	N = ge
	goto f
bI:
	dk = 0 - dj
	goto bJ
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, V, ei, aM, aN, bt, aO, bu, aP, bv, aQ, bw, aR, bx, aS int32
	var by, aT, bz, aU, bA, ej, ek, bB, el, bC, em, bD, s, bE, en, bF int32
	var eo, bG, t, bH, ep, bI, eq, bJ, u, er, aV, es, aW, et, aX, eu int32
	var aY, ev, I, ak, bK, bL, al, bM, bN, bO, am, bP, aZ, a0, a1, a2 int32
	var bQ, a3, bR, a4, bS, a5, bT, a6, bU, ew, bV, ex, bW, a7, ey, bX int32
	var ez, bY, a8, eA, bZ, eB, b0, W, eC, b1, b2, eD, eE, eF, i, e int32
	var j, a9, eG, eH, eI, eJ, b3, eK, eL, b4, eM, J, b5, eN, eO, d int32
	var X, b6, b7, ba, eP, eQ, b8, eR, K, b9, eS, eT, c, Y, ca, cb int32
	var cc, eU, eV, Z, aa, cd, ce, bb, bc, cf, cg, an, n, ao, v, ch int32
	var f, ci, cj, ck, cl, eW, eX, eY, eZ, cm, cn, e0, co, e1, bd, e2 int32
	var ab, cp, cq, e3, e4, e5, cr, e6, be, e7, ac, cs, ct, e8, e9, fa int32
	var cu, k, fb, fc, bf, bg, cv, cw, cx, cy, L, cz, w, cA, fd, x int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bh, g, cM, fe, ff int32
	var ad, ae, cN, cO, bi, bj, cP, cQ, o, y, ap, aq, p, cR, cS, cT int32
	var cU, cV, bk, fg, fh, fi, fj, cW, cX, cY, cZ, c0, l, c1, af, h int32
	var fk, fl, bl, bm, c2, c3, c4, c5, z, c6, c7, N, fm, A, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, ar, dk, dl, dm, dn, bn int32
	var bo, bp, bq, br, bs, O, P, Q, R, S, T, do, dp, as, B, C int32
	var D, E, dq, dr, ds, dt, du, dv, dw, dx, dy, F, G, H, dz, dA int32
	var at, dB, dC, dD, ag, q, r, ah, dE, dF, dG, dH, dI, dJ, U, au int32
	var dK, dL, av, dM, dN, aw, dO, dP, ax, dQ, dR, ay, dS, dT, az, dU int32
	var dV, aA, dW, dX, aB, dY, dZ, ai, aC, fn, fo, fp, aD, d0, d1, aE int32
	var d2, d3, aF, d4, d5, aG, d6, d7, aH, d8, d9, aI, ea, eb, aJ, ec int32
	var ed, aK, ee, ef, eg, aj int32
	var aL, fq, fr, fs, ft int64
	_, _, _ = eC, eF, fp
	eh = m.G0
	b = eh - 144
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	V = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	if l3 == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto h
	}
	if aM == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 31902
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 21106
	eC = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto aw
	}
	b1 = W + 4536
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 5 {
		goto ay
	}
	b2 = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, W+104387, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d4 {
		goto j
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d5
	if d5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	eg = m.G1
	Fn6248(m, eg+31868, 22, eg+1761)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 31902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 21106
	fn = m.G13
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aC+104387, b+32)
	a = m.M
	goto h
a:
	a9 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	b4 = 1
	eM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	J = Fn6240(m, eL, b+96, b4, eM, b4)
	a = m.M
	if J != 0 {
		goto aA
	}
	b5 = m.G1
	Fn6248(m, b5+31868, 37, b5+1761)
	a = m.M
	U = 0
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == 0 {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA == 0 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB == 0 {
		aj = U
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		aj = U
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		aj = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aj = U
	goto f
M:
	I = 0
	switch l2 + -5 {
	case 0:
		aZ = I
		a0 = I
		a1 = I
		goto W
	case 1:
		bN = I
		bO = I
		goto X
	case 2:
		bL = I
		goto Y
	case 3:
		goto aB
	default:
		goto av
	}
N:
	ej = m.G1
	ek = Fn6352(m, l3, l1+l2<<2, b+96, b+64, l2, aM, ej+31902)
	a = m.M
	if ek < 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB != 0 {
		s = bB
		goto aC
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto aD
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
aD:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	s = bD
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		t = bE
		goto aE
	}
	en = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bF {
		goto aF
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bF + 1
aF:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	t = bG
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bH != 0 {
		u = bH
		goto aG
	}
	ep = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aH
	}
	eq = m.G12
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aH:
	bJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	u = bJ
aG:
	if 4 < uint32(l2) {
		i = s
		e = t
		j = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if er != 0 {
		goto aI
	}
	ai = l2
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
T:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto S
U:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto T
au:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto U
aI:
	aV = l2 + 1
	if aV == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+64+aV<<2)))
	if es == 0 {
		ai = aV
		goto c
	}
	aW = l2 + 2
	if aW == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if et == 0 {
		ai = aW
		goto c
	}
	aX = l2 + 3
	if aX == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+64+aX<<2)))
	if eu == 0 {
		ai = aX
		goto c
	}
	aY = l2 + 4
	if aY == 5 {
		i = s
		e = t
		j = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+aY<<2)))
	if ev == 0 {
		ai = aY
		goto c
	}
	i = s
	e = t
	j = u
	goto a
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	if aZ != 0 {
		a7 = aZ
		goto aW
	}
	ew = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bV {
		goto aX
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bV + 1
aX:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	a7 = bW
aW:
	if a0 != 0 {
		a8 = a0
		goto aY
	}
	ey = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bX {
		goto aZ
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bX + 1
aZ:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	a8 = bY
aY:
	if a1 != 0 {
		i = a7
		e = a8
		j = a1
		goto a
	}
	eA = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bZ {
		goto a0
	}
	eB = m.G12
	*(*int32)(unsafe.Add(a, uint32(eB))) = bZ + 1
a0:
	b0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	i = a7
	e = a8
	j = b0
	goto a
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	aZ = am
	a0 = bN
	a1 = bO
	goto W
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	bN = al
	bO = bL
	goto X
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bK + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	bL = ak
	goto Y
aw:
	b1 = W + 5039
	goto ax
ay:
	b2 = 5
	goto az
aA:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	d = Fn6241(m, J, eO)
	a = m.M
	if d != 0 {
		goto a4
	}
	dA = 37
	at = J
a5:
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	dD = m.G1
	Fn6248(m, dD+31868, dA, dD+1761)
	a = m.M
	ag = 0
	if d == ag {
		U = ag
		goto V
	}
	q = ag
	r = ag
	ah = ag
g:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if q == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	U = ah
	goto V
a4:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto ab
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	ba = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[121])))
	b8 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	K = Fn6240(m, eQ, b+96, b8, eR, b8)
	a = m.M
	if K != 0 {
		goto a6
	}
	b9 = 0
	F = b9
	G = 38
	H = b9
b:
	dz = m.G1
	Fn6248(m, dz+31868, G, dz+1761)
	a = m.M
	q = F
	r = H
	ah = 0
	goto g
a6:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[120])))
	c = Fn6241(m, K, eT)
	a = m.M
	if c == 0 {
		dA = 38
		at = K
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto ac
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G22
	if eU == eV {
		goto a8
	}
	an = b + 100
	n = 0
	ao = -2147483648
	v = c
A:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	f = Fn6243(m, v, an, ao)
	a = m.M
	if n == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if f != 0 {
		goto a9
	}
	F = c
	G = 40
	H = 0
	goto b
a8:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce + 1
bb:
	bb = 1
	bc = b + 96
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		an = bc
		n = aa
		ao = bb
		v = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bc
	n = aa
	ao = bb
	v = Z
	goto A
a9:
	eW = m.G12
	if f == eW {
		goto ae
	}
	eX = m.G11
	if f == eX {
		goto ae
	}
	eY = m.G5
	if f != eY {
		goto bc
	}
ae:
	eZ = m.G12
	cn = base.B2i32(f == eZ)
bd:
	e0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[123])))
	if cn == 0 {
		goto be
	}
	e1 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[126])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, co, bd, e2)
	a = m.M
	if ab == 0 {
		goto bf
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		g = ab
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	g = ab
af:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bg:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G22
	if fe == ff {
		goto bh
	}
	o = 0
	y = d
	ap = b + 100
	aq = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = Fn6243(m, y, ap, aq)
	a = m.M
	if o == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cV = 0
	if p != 0 {
		goto bi
	}
	bk = 0
	O = 45
	P = bk
	Q = cV
	R = bk
	S = g
	T = bk
E:
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < do {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dp
	if dp != 0 {
		as = O
		B = P
		C = Q
		D = R
		E = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	as = O
	B = P
	C = Q
	D = R
	E = T
F:
	if C == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if B == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	dy = m.G1
	Fn6248(m, dy+31868, as, dy+1761)
	a = m.M
	q = c
	r = f
	ah = 0
	goto g
bc:
	cm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto bd
	}
	F = c
	G = 41
	H = f
	goto b
ah:
	if br == 0 {
		as = bn
		B = bo
		C = bp
		D = bq
		E = bs
		goto F
	}
	O = bn
	P = bo
	Q = bp
	R = bq
	S = br
	T = bs
	goto E
be:
	e6 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[124])))
	e7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, co, be, e7)
	a = m.M
	if ac == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		k = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs + 1
	k = ac
ai:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fc = m.G22
	if fb == fc {
		goto bk
	}
	L = k
	cz = b + 96 | 4
	w = 0
	cA = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fd = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[125])))
	if x == 0 {
		cK = L
		cL = w
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cB + 1
bn:
	cC = m.Env.PyObject_Vectorcall(m, L, cz, cA, x)
	a = m.M
	if w == 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if cC != 0 {
		q = c
		r = f
		ah = cC
		goto g
	}
	cJ = 0
	cK = cJ
	cL = cJ
bm:
	bh = 0
	bn = 53
	bo = cK
	bp = bh
	bq = bh
	br = cL
	bs = bh
	goto ah
bf:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto al
	}
	e3 = m.G17
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cq, e4)
	a = m.M
	if e5 != 0 {
		goto bo
	}
	F = c
	G = 42
	H = f
	goto b
al:
	cr = Fn6251(m, bd)
	a = m.M
	if cr != 0 {
		g = cr
		goto af
	}
	F = c
	G = 42
	H = f
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto am
	}
	e8 = m.G17
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, ct, e9)
	a = m.M
	if fa != 0 {
		goto bp
	}
	F = c
	G = 53
	H = f
	goto b
am:
	cu = Fn6251(m, be)
	a = m.M
	if cu != 0 {
		k = cu
		goto ai
	}
	F = c
	G = 53
	H = f
	goto b
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bk:
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cv + 1
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto an
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	L = bf
	cz = b + 96
	w = bg
	cA = 3
	goto bl
bh:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN + 1
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
bt:
	bi = 3
	bj = b + 96
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		o = ae
		y = ad
		ap = bj
		aq = bi
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = ae
	y = ad
	ap = bj
	aq = bi
	goto C
bi:
	fg = m.G12
	if e == fg {
		goto ao
	}
	fh = m.G11
	if e == fh {
		goto ao
	}
	fi = m.G5
	if e != fi {
		goto bu
	}
ao:
	fj = m.G12
	cZ = base.B2i32(e == fj)
bv:
	if cZ == 0 {
		goto bw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
	h = e
d:
	fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fl = m.G22
	if fk == fl {
		goto bx
	}
	z = 0
	c6 = -2147483641
	c7 = b + 96 | 4
	N = g
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	fm = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[125])))
	if A != 0 {
		goto bz
	}
	dk = z
	dl = h
	dm = N
	dn = p
bA:
	bn = 42
	bo = 0
	bp = dk
	bq = dl
	br = dm
	bs = dn
	goto ah
bu:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cW <= cX {
		cZ = cX
		goto bv
	}
	cY = 0
	O = 49
	P = cY
	Q = cY
	R = cW
	S = g
	T = p
	goto E
bw:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c1 = 0
		O = 49
		P = c1
		Q = cV
		R = c1
		S = g
		T = p
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	if af == 1073741823 {
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = l
	goto d
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c3 + 1
bC:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto ap
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	z = bm
	c6 = 8
	c7 = b + 96
	N = bl
	goto by
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c8 + 1
bD:
	c9 = m.Env.PyObject_Vectorcall(m, N, c7, c6, A)
	a = m.M
	if z == 0 {
		goto L
	}
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto L
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ar
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if c9 != 0 {
		q = c
		r = f
		ah = c9
		goto g
	}
	ar = 0
	dk = ar
	dl = ar
	dm = ar
	dn = ar
	goto bA
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, eZ, b, j, e0, br, aN, aO, aP, bs, e1, e2, e3, aQ, bt, bu int32
	var e4, bv, e5, bw, r, bx, e6, by, e7, bz, s, bA, e8, bB, e9, bC int32
	var t, bD, fa, bE, fb, bF, u, bG, fc, bH, fd, bI, v, bJ, fe, bK int32
	var ff, bL, w, bM, fg, bN, fh, bO, x, bP, fi, bQ, fj, bR, y, bS int32
	var fk, bT, fl, bU, z, bV, fm, bW, fn, bX, A, bY, fo, bZ, fp, b0 int32
	var B, b1, fq, b2, fr, b3, C, b4, fs, b5, ft, b6, D, b7, fu, b8 int32
	var fv, b9, E, ca, fw, cb, fx, cc, F, cd, fy, ce, fz, cf, G, cg int32
	var fA, ch, fB, ci, H, cj, fC, ck, fD, cl, I, cm, fE, cn, fF, co int32
	var J, cp, fG, cq, fH, cr, K, cs, fI, ct, fJ, cu, L, cv, fK, cw int32
	var fL, cx, N, cy, fM, cz, fN, cA, O, cB, fO, cC, fP, aR, cD, aS int32
	var cE, aT, cF, aU, cG, fQ, cH, fR, cI, P, cJ, fS, cK, fT, cL, Q int32
	var cM, fU, cN, fV, cO, R, cP, fW, cQ, fX, cR, S, cS, fY, cT, fZ int32
	var cU, T, cV, f0, cW, f1, cX, U, cY, f2, cZ, f3, c0, V, c1, f4 int32
	var c2, f5, c3, W, c4, f6, c5, f7, c6, X, c7, f8, c8, f9, c9, Y int32
	var da, ga, db, gb, dc, Z, dd, gc, de, gd, df, aa, dg, ge, dh, gf int32
	var di, ab, dj, gg, dk, gh, dl, ac, dm, gi, dn, gj, do, ad, dp, gk int32
	var dq, gl, dr, ae, ds, gm, dt, gn, du, af, dv, gp, dw, gq, dx, ag int32
	var dy, gr, dz, gs, dA, ah, dB, gt, dC, gu, dD, ai, dE, gv, dF, gw int32
	var dG, aj, dH, gx, dI, gy, dJ, ak, dK, gz, dL, gA, dM, al, dN, gB int32
	var dO, gC, l, gD, dP, dQ, gE, gF, gG, aV, aW, am, dR, dS, dT, dU int32
	var dV, dW, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, dX, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, dY, gH, gI, bl, gJ, n, dZ, d0, gK, gL, gM, d1, i, g int32
	var c, d2, d3, gN, gO, gP, d4, gQ, gR, gS, d5, gT, gU, gV, d6, gW int32
	var gX, gY, d7, gZ, g0, g1, d8, g2, g3, g4, d9, g5, g6, g7, ea, g8 int32
	var g9, ha, eb, hb, hc, hd, ec, he, hf, hg, ed, hh, hi, hj, ee, hk int32
	var hl, hm, ef, hn, ho, hp, eg, hq, hr, hs, eh, ht, hu, hv, ei, hw int32
	var hx, hy, ej, hz, hA, hB, ek, hC, hD, hE, el, hF, hG, hH, em, hI int32
	var hJ, hK, en, hL, hM, hN, eo, hO, hP, hQ, ep, hR, hS, hT, eq, hU int32
	var hV, hW, er, hX, hY, hZ, bm, bn, es, et, eu, ev, ew, ex, o, bo int32
	var h, ey, ez, eA, eB, eC, eD, h0, h1, aK, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, h2, bp, aL, eM, d, e, f, eN, eO, eP, eQ, eR, eS, eT int32
	var k, bq, aM, eU, eV, eW, eX, eY, p int32
	_ = gG
	q = 0
	eZ = m.G0
	b = eZ - 256
	m.G0 = b
	base.MemoryFill(m, b+144, q, int32(100))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == q {
		p = q
		goto c
	}
	e0 = m.G1
	base.MemoryCopy(m, b+32, e0+767440, int32(104))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < aN {
		aV = aN
		goto m
	}
	if aO == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56344
	gD = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gD
	if -1 < l2 {
		goto A
	}
	dP = l + 5039
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dP
	if -1 < l2 {
		goto C
	}
	dQ = l + 21106
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dQ
	gE = m.G13
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, l+104387, b)
	a = m.M
	aV = 0
m:
	aW = aV
E:
	am = *(*int32)(unsafe.Add(a, uint32(b+144+aW)))
	if am == 0 {
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
e:
	dT = aW + 4
	if dT != 100 {
		aW = dT
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	dW = m.G1
	Fn8287(m, dW+56325, 221, dW+1665)
	a = m.M
	p = q
c:
	m.G0 = b + 256
	return p
f:
	dY = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gI = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[127])))
	bl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[128])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bl, gJ)
	a = m.M
	if n == 0 {
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dZ {
		i = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ + 1
	i = n
p:
	g = 303
	c = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if c != 0 {
		goto G
	}
	d2 = 0
	d = d2
	e = d2
	f = g
a:
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eS
	if eS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	eT = m.G1
	Fn8287(m, eT+56325, f, eT+1665)
	a = m.M
	k = 0
b:
	bq = 0
H:
	aM = *(*int32)(unsafe.Add(a, uint32(b+144+bq)))
	if aM == 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eU {
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	if eV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	eW = bq + 4
	if eW != 100 {
		bq = eW
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		p = k
		goto c
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = k
	goto c
d:
	dX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dX
	aX = an
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	ba = aA
	bb = aB
	bc = aC
	bd = aD
	be = aE
	bf = aF
	bg = aG
	bh = aH
	bi = aI
	bj = aJ
	bk = dX
	goto f
l:
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto z
	}
n:
	e1 = m.G1
	e2 = Fn8405(m, l3, l1+l2<<2, b+32, j, b+144, l2, aO, e1+56344, 1)
	a = m.M
	if e2 < 0 {
		aV = aN
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if e3 != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bt {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bt + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
K:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu != 0 {
		r = bu
		goto M
	}
	e4 = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bv {
		goto N
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bv + 1
N:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	r = bw
M:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		s = bx
		goto O
	}
	e6 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < by {
		goto P
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = by + 1
P:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	s = bz
O:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		t = bA
		goto Q
	}
	e8 = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bB {
		goto R
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bB + 1
R:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	t = bC
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bD != 0 {
		u = bD
		goto S
	}
	fa = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bE {
		goto T
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = bE + 1
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	u = bF
S:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bG != 0 {
		v = bG
		goto U
	}
	fc = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bH {
		goto V
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = bH + 1
V:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	v = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != 0 {
		w = bJ
		goto W
	}
	fe = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bK {
		goto X
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bK + 1
X:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	w = bL
W:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bM != 0 {
		x = bM
		goto Y
	}
	fg = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bN {
		goto Z
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bN + 1
Z:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	x = bO
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bP != 0 {
		y = bP
		goto aa
	}
	fi = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bQ {
		goto ab
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bQ + 1
ab:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	y = bR
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bS != 0 {
		z = bS
		goto ac
	}
	fk = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bT {
		goto ad
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = bT + 1
ad:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bU
	z = bU
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bV != 0 {
		A = bV
		goto ae
	}
	fm = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bW {
		goto af
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bW + 1
af:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bX
	A = bX
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bY != 0 {
		B = bY
		goto ag
	}
	fo = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bZ {
		goto ah
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bZ + 1
ah:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0
	B = b0
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b1 != 0 {
		C = b1
		goto ai
	}
	fq = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < b2 {
		goto aj
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = b2 + 1
aj:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	C = b3
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b4 != 0 {
		D = b4
		goto ak
	}
	fs = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < b5 {
		goto al
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = b5 + 1
al:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	D = b6
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 != 0 {
		E = b7
		goto am
	}
	fu = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < b8 {
		goto an
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = b8 + 1
an:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b9
	E = b9
am:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ca != 0 {
		F = ca
		goto ao
	}
	fw = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < cb {
		goto ap
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = cb + 1
ap:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	F = cc
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cd != 0 {
		G = cd
		goto aq
	}
	fy = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ce {
		goto ar
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = ce + 1
ar:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	G = cf
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		H = cg
		goto as
	}
	fA = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ch {
		goto at
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = ch + 1
at:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ci
	H = ci
as:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cj != 0 {
		I = cj
		goto au
	}
	fC = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < ck {
		goto av
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = ck + 1
av:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cl
	I = cl
au:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		J = cm
		goto aw
	}
	fE = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < cn {
		goto ax
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = cn + 1
ax:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = co
	J = co
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cp != 0 {
		K = cp
		goto ay
	}
	fG = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cq {
		goto az
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cq + 1
az:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cr
	K = cr
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		L = cs
		goto aA
	}
	fI = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ct {
		goto aB
	}
	fJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ct + 1
aB:
	cu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cu
	L = cu
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cv != 0 {
		N = cv
		goto aC
	}
	fK = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cw {
		goto aD
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cw + 1
aD:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cx
	N = cx
aC:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		O = cy
		goto aE
	}
	fM = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cz {
		goto aF
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cz + 1
aF:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	O = cA
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cB != 0 {
		aX = s
		aY = r
		aZ = t
		a0 = u
		a1 = v
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		ba = E
		bb = F
		bc = G
		bd = H
		be = I
		bf = J
		bg = K
		bh = L
		bi = N
		bj = O
		bk = cB
		goto f
	}
	fO = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cC {
		an = s
		ao = r
		ap = t
		aq = u
		ar = v
		as = w
		at = x
		au = y
		av = z
		aw = A
		ax = B
		ay = C
		az = D
		aA = E
		aB = F
		aC = G
		aD = H
		aE = I
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = O
		goto d
	}
	fP = m.G12
	*(*int32)(unsafe.Add(a, uint32(fP))) = cC + 1
	an = s
	ao = r
	ap = t
	aq = u
	ar = v
	as = w
	at = x
	au = y
	av = z
	aw = A
	ax = B
	ay = C
	az = D
	aA = E
	aB = F
	aC = G
	aD = H
	aE = I
	aF = J
	aG = K
	aH = L
	aI = N
	aJ = O
	goto d
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cG != 0 {
		P = cG
		goto aH
	}
	fQ = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cH {
		goto aI
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cH + 1
aI:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	P = cI
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cJ != 0 {
		Q = cJ
		goto aJ
	}
	fS = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cK {
		goto aK
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cK + 1
aK:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	Q = cL
aJ:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cM != 0 {
		R = cM
		goto aL
	}
	fU = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cN {
		goto aM
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = cN + 1
aM:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	R = cO
aL:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cP != 0 {
		S = cP
		goto aN
	}
	fW = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < cQ {
		goto aO
	}
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(fX))) = cQ + 1
aO:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	S = cR
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cS != 0 {
		T = cS
		goto aP
	}
	fY = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < cT {
		goto aQ
	}
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cT + 1
aQ:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	T = cU
aP:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cV != 0 {
		U = cV
		goto aR
	}
	f0 = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < cW {
		goto aS
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = cW + 1
aS:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	U = cX
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cY != 0 {
		V = cY
		goto aT
	}
	f2 = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < cZ {
		goto aU
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = cZ + 1
aU:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	V = c0
aT:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c1 != 0 {
		W = c1
		goto aV
	}
	f4 = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < c2 {
		goto aW
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = c2 + 1
aW:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c3
	W = c3
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c4 != 0 {
		X = c4
		goto aX
	}
	f6 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < c5 {
		goto aY
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = c5 + 1
aY:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c6
	X = c6
aX:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c7 != 0 {
		Y = c7
		goto aZ
	}
	f8 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < c8 {
		goto a0
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = c8 + 1
a0:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	Y = c9
aZ:
	da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if da != 0 {
		Z = da
		goto a1
	}
	ga = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < db {
		goto a2
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = db + 1
a2:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	Z = dc
a1:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dd != 0 {
		aa = dd
		goto a3
	}
	gc = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < de {
		goto a4
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = de + 1
a4:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	aa = df
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dg != 0 {
		ab = dg
		goto a5
	}
	ge = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < dh {
		goto a6
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = dh + 1
a6:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = di
	ab = di
a5:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dj != 0 {
		ac = dj
		goto a7
	}
	gg = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < dk {
		goto a8
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = dk + 1
a8:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dl
	ac = dl
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dm != 0 {
		ad = dm
		goto a9
	}
	gi = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < dn {
		goto ba
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = dn + 1
ba:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = do
	ad = do
a9:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dp != 0 {
		ae = dp
		goto bb
	}
	gk = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < dq {
		goto bc
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = dq + 1
bc:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dr
	ae = dr
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ds != 0 {
		af = ds
		goto bd
	}
	gm = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dt {
		goto be
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dt + 1
be:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	af = du
bd:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dv != 0 {
		ag = dv
		goto bf
	}
	gp = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < dw {
		goto bg
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = dw + 1
bg:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dx
	ag = dx
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dy != 0 {
		ah = dy
		goto bh
	}
	gr = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dz {
		goto bi
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = dz + 1
bi:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dA
	ah = dA
bh:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dB != 0 {
		ai = dB
		goto bj
	}
	gt = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < dC {
		goto bk
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = dC + 1
bk:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dD
	ai = dD
bj:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dE != 0 {
		aj = dE
		goto bl
	}
	gv = m.G12
	dF = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < dF {
		goto bm
	}
	gw = m.G12
	*(*int32)(unsafe.Add(a, uint32(gw))) = dF + 1
bm:
	dG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	aj = dG
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dH != 0 {
		ak = dH
		goto bn
	}
	gx = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < dI {
		goto bo
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = dI + 1
bo:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dJ
	ak = dJ
bn:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dK != 0 {
		al = dK
		goto bp
	}
	gz = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < dL {
		goto bq
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = dL + 1
bq:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dM
	al = dM
bp:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN != 0 {
		aX = Q
		aY = P
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		a7 = Z
		a8 = aa
		a9 = ab
		ba = ac
		bb = ad
		bc = ae
		bd = af
		be = ag
		bf = ah
		bg = ai
		bh = aj
		bi = ak
		bj = al
		bk = dN
		goto f
	}
	gB = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < dO {
		an = Q
		ao = P
		ap = R
		aq = S
		ar = T
		as = U
		at = V
		au = W
		av = X
		aw = Y
		ax = Z
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = ak
		aJ = al
		goto d
	}
	gC = m.G12
	*(*int32)(unsafe.Add(a, uint32(gC))) = dO + 1
	an = Q
	ao = P
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = W
	av = X
	aw = Y
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = ak
	aJ = al
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cF + 1
	aU = aT
	goto j
I:
	aS = *(*int32)(unsafe.Add(a, uint32(br)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cE {
		aU = aS
		goto j
	}
	aT = aS
	cF = cE
	goto r
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cD < 1073741824 {
		aT = aR
		cF = cD
		goto r
	}
	aU = aR
	goto j
A:
	dP = l + 4536
	goto B
C:
	dQ = l + 104795
	goto D
s:
	if 1073741823 < bp {
		k = aL
		goto b
	}
	eM = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eM
	if eM != 0 {
		k = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = aL
	goto b
br:
	eL = m.G1
	Fn8287(m, eL+56325, 329, eL+1665)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = h2
	aL = 0
	goto s
k:
	eK = m.G1
	Fn8287(m, eK+56325, 301, eK+1665)
	a = m.M
	k = 0
	goto b
F:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bs
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, d0, gL)
	a = m.M
	if gM == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	d1 = Fn8290(m, bl)
	a = m.M
	if d1 == 0 {
		goto k
	}
	i = d1
	goto p
G:
	d3 = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[129])))
	gP = m.Env.PyDict_SetItem(m, c, gO, aY)
	a = m.M
	if !(d3 <= gP) {
		d = d3
		e = c
		f = g
		goto a
	}
	d4 = 0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[130])))
	gS = m.Env.PyDict_SetItem(m, c, gR, aX)
	a = m.M
	if !(d4 <= gS) {
		d = d4
		e = c
		f = g
		goto a
	}
	d5 = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[131])))
	gV = m.Env.PyDict_SetItem(m, c, gU, aZ)
	a = m.M
	if !(d5 <= gV) {
		d = d5
		e = c
		f = g
		goto a
	}
	d6 = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[132])))
	gY = m.Env.PyDict_SetItem(m, c, gX, a0)
	a = m.M
	if !(d6 <= gY) {
		d = d6
		e = c
		f = g
		goto a
	}
	d7 = 0
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[133])))
	g1 = m.Env.PyDict_SetItem(m, c, g0, a1)
	a = m.M
	if !(d7 <= g1) {
		d = d7
		e = c
		f = g
		goto a
	}
	d8 = 0
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[134])))
	g4 = m.Env.PyDict_SetItem(m, c, g3, a2)
	a = m.M
	if !(d8 <= g4) {
		d = d8
		e = c
		f = g
		goto a
	}
	d9 = 0
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[135])))
	g7 = m.Env.PyDict_SetItem(m, c, g6, a3)
	a = m.M
	if !(d9 <= g7) {
		d = d9
		e = c
		f = g
		goto a
	}
	ea = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[136])))
	ha = m.Env.PyDict_SetItem(m, c, g9, a4)
	a = m.M
	if !(ea <= ha) {
		d = ea
		e = c
		f = g
		goto a
	}
	eb = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[137])))
	hd = m.Env.PyDict_SetItem(m, c, hc, a5)
	a = m.M
	if !(eb <= hd) {
		d = eb
		e = c
		f = g
		goto a
	}
	ec = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[138])))
	hg = m.Env.PyDict_SetItem(m, c, hf, a6)
	a = m.M
	if !(ec <= hg) {
		d = ec
		e = c
		f = g
		goto a
	}
	ed = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[139])))
	hj = m.Env.PyDict_SetItem(m, c, hi, a7)
	a = m.M
	if !(ed <= hj) {
		d = ed
		e = c
		f = g
		goto a
	}
	ee = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[140])))
	hm = m.Env.PyDict_SetItem(m, c, hl, a8)
	a = m.M
	if !(ee <= hm) {
		d = ee
		e = c
		f = g
		goto a
	}
	ef = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[141])))
	hp = m.Env.PyDict_SetItem(m, c, ho, a9)
	a = m.M
	if !(ef <= hp) {
		d = ef
		e = c
		f = g
		goto a
	}
	eg = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[142])))
	hs = m.Env.PyDict_SetItem(m, c, hr, ba)
	a = m.M
	if !(eg <= hs) {
		d = eg
		e = c
		f = g
		goto a
	}
	eh = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[143])))
	hv = m.Env.PyDict_SetItem(m, c, hu, bb)
	a = m.M
	if !(eh <= hv) {
		d = eh
		e = c
		f = g
		goto a
	}
	ei = 0
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[144])))
	hy = m.Env.PyDict_SetItem(m, c, hx, bc)
	a = m.M
	if !(ei <= hy) {
		d = ei
		e = c
		f = g
		goto a
	}
	ej = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[145])))
	hB = m.Env.PyDict_SetItem(m, c, hA, bd)
	a = m.M
	if !(ej <= hB) {
		d = ej
		e = c
		f = g
		goto a
	}
	ek = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[146])))
	hE = m.Env.PyDict_SetItem(m, c, hD, be)
	a = m.M
	if !(ek <= hE) {
		d = ek
		e = c
		f = g
		goto a
	}
	el = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[147])))
	hH = m.Env.PyDict_SetItem(m, c, hG, bf)
	a = m.M
	if !(el <= hH) {
		d = el
		e = c
		f = g
		goto a
	}
	em = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[148])))
	hK = m.Env.PyDict_SetItem(m, c, hJ, bg)
	a = m.M
	if !(em <= hK) {
		d = em
		e = c
		f = g
		goto a
	}
	en = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[149])))
	hN = m.Env.PyDict_SetItem(m, c, hM, bh)
	a = m.M
	if !(en <= hN) {
		d = en
		e = c
		f = g
		goto a
	}
	eo = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[150])))
	hQ = m.Env.PyDict_SetItem(m, c, hP, bi)
	a = m.M
	if !(eo <= hQ) {
		d = eo
		e = c
		f = g
		goto a
	}
	ep = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[151])))
	hT = m.Env.PyDict_SetItem(m, c, hS, bj)
	a = m.M
	if !(ep <= hT) {
		d = ep
		e = c
		f = g
		goto a
	}
	eq = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[152])))
	hW = m.Env.PyDict_SetItem(m, c, hV, bk)
	a = m.M
	if !(eq <= hW) {
		d = eq
		e = c
		f = g
		goto a
	}
	er = 0
	hX = Fn8446(m, c, j)
	a = m.M
	if !(er <= hX) {
		d = c
		e = er
		f = 327
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G22
	if hY == hZ {
		goto bt
	}
	ew = b + 36
	ex = -2147483647
	o = i
	bo = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	h = Fn8274(m, o, ew, ex, c)
	a = m.M
	Fn8256(m, bo)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto t
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if h == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eC {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eC + 1
bv:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eD
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aK = m.Env.PyObject_VectorcallMethod(m, h1, b+32, int32(-2147483647), eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto v
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aK == 0 {
		goto br
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	eI = *(*int32)(unsafe.Add(a, uint32(h)))
	if eI <= 1073741823 {
		goto bw
	}
	k = h
	goto b
bt:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < es {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = es + 1
bx:
	et = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < et {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = et + 1
by:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto x
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ew = b + 32
	ex = 2
	o = bm
	bo = bn
	goto bu
bw:
	eJ = eI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	bp = eJ
	aL = h
	goto s
}
func Fn9050(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G12
	if a == o {
		goto b
	}
	p = m.G11
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G12
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bE, eX, aE, bF, aV, bG, aW, bH, eY, eZ, aX, bI, aY, bJ int32
	var aF, e0, e1, e2, e3, e4, bK, aZ, a0, bL, e5, bM, bN, a1, ag, ah int32
	var e6, e7, e8, e9, bO, bP, d, an, fa, a2, fb, ao, bQ, bR, fc, fd int32
	var fe, bS, F, ff, fg, a3, a4, bT, bU, bV, bW, ai, bX, ap, bY, fh int32
	var z, bZ, b0, b1, b2, b3, fi, fj, b4, b5, aG, b6, fk, b7, b8, b9 int32
	var ca, k, a5, c, G, fl, fm, cb, fn, a6, cc, a7, cd, a8, ce, a9 int32
	var cf, cg, fo, fp, fq, ch, ci, cj, aH, ck, fr, cl, cm, P, fs, ft int32
	var cn, co, cp, cq, Q, cr, fu, aq, fv, fw, fx, fy, fz, e, cs, ct int32
	var cu, fA, ba, fB, ar, cv, as, cw, cx, cy, cz, cA, cB, cC, fC, fD int32
	var fE, cD, f, fF, cE, fG, cF, fH, fI, g, H, R, cG, fJ, bb, fK int32
	var at, cH, cI, fL, fM, fN, cJ, A, fO, fP, cK, cL, au, I, cM, cN int32
	var cO, cP, fQ, fR, fS, fT, i, aI, cQ, cR, cS, cT, fU, cU, fV, cV int32
	var fW, fX, l, bc, fY, cW, fZ, cX, f0, f1, B, aJ, f2, cY, f3, cZ int32
	var f4, f5, C, bd, f6, c0, f7, c1, f8, f9, J, c2, ga, c3, gb, c4 int32
	var gc, gd, L, ge, c5, gf, c6, gg, gh, S, gi, gj, be, bf, c7, c8 int32
	var c9, da, db, aj, T, dc, gk, U, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var D, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aK, dL, dM, dN, dO int32
	var dP, dQ, h, aL, dR, dS, gl, dT, gm, dU, gn, gp, K, bg, dV, dW int32
	var dX, dY, dZ, gq, gr, gs, gt, j, d0, d1, gu, gv, d2, aM, d3, gw int32
	var d4, gx, gy, gz, d5, aN, d6, d7, d8, d9, ea, bh, bi, bj, bk, bl int32
	var av, bm, bn, bo, eb, ec, N, bp, bq, br, bs, bt, bu, bv, aw, bw int32
	var bx, by, bz, bA, ed, ee, n, o, p, q, r, s, t, u, v, w int32
	var x, y, ef, eg, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, ak, al, am, eB, bB, bC, bD, eC, eD, eE, eF, eG, ax int32
	var ay, az, aO, aA, eH, eI, eJ, eK, eL, eM, O, E, aP, eN, eO, aQ int32
	var eP, eQ, aB, aR, gA, gB, gC, aS, eR, eS, aT, eT, eU, eV, aC, aD int32
	var gD, aU int64
	_, _, _ = e2, fs, gC
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bE = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	gD = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto e
	}
	if aE == 0 {
		goto D
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 62944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 21106
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aF+104387, b)
	a = m.M
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	eV = m.G1
	Fn9234(m, eV+62925, 954, eV+2736)
	a = m.M
	aC = 0
	aD = b
g:
	m.G0 = aD + 112
	return aC
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto f
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 62944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 21106
	gA = m.G13
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, aR+104387, b+32)
	a = m.M
	goto e
av:
	aB = ag + 2
	goto b
aw:
	aB = ag + 3
	goto b
h:
	bP = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fa = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[156])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[157])))
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a2, fb)
	a = m.M
	if ao == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		F = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
	F = ao
F:
	ff = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = m.G22
	if ff == fg {
		goto ay
	}
	ai = 0
	bX = -2147483647
	ap = F
	bY = b + 68
az:
	fh = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	z = Fn9244(m, ap, bY, bX)
	a = m.M
	if ai == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	if z == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fi = m.G37
	if b3 == fi {
		goto aA
	}
	fj = m.G32
	if b3 != fj {
		goto aB
	}
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		b5 = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b4 + 1
	b5 = 0
aC:
	ca = 0
	k = an
	a5 = b5
aD:
	c = 0
	G = ca
n:
	if a5 != 0 {
		goto aE
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fm = m.G37
	cb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl != fm {
		goto aF
	}
	if cb <= G {
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fn+G<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cc < 1073741824 {
		a8 = a6
		ce = cc
		goto H
	}
	a9 = a6
I:
	h = a9
	aL = G + 1
aG:
	if c == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	gl = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[158])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dU == 0 {
		goto aH
	}
	gn = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, h, dT)
	a = m.M
	K = gn
aI:
	bg = 961
	dV = 0
	if K != 0 {
		goto aJ
	}
	bh = k
	bi = h
	bj = bg
	bk = dV
J:
	bl = 0
	av = bh
	bm = bi
	bn = bj
	bo = bk
K:
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	N = 0
	bp = N
	bq = N
	br = N
	bs = bl
	bt = bm
	bu = 0
	bv = bn
	aw = bo
	bw = N
	bx = N
	by = N
	bz = N
	bA = N
aK:
	if aw == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if bs == 0 {
		V = bp
		W = bq
		X = br
		Y = bt
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		ad = by
		ae = bz
		af = bA
		goto q
	}
	n = bp
	o = bq
	p = br
	q = bs
	r = bt
	s = bu
	t = bv
	u = bw
	v = bx
	w = by
	x = bz
	y = bA
a:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = n
	W = o
	X = p
	Y = r
	Z = s
	aa = t
	ab = u
	ac = v
	ad = w
	ae = x
	af = y
q:
	if ab == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ep {
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eq
	if eq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto w
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if V == 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ex = V
	ey = Y
	ez = Z
	eA = aa
aL:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	ak = ey
	al = ez
	am = eA
c:
	eB = m.G1
	Fn9234(m, eB+62925, am, eB+2736)
	a = m.M
	eD = b
	eE = ak
	eF = z
	eG = al
aM:
	ax = 0
	ay = eD
	az = eE
	aO = eF
	aA = eG
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if az == 0 {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eJ {
		goto y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eK
	if eK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	if aA == 0 {
		O = ax
		E = ay
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eL {
		O = ax
		E = ay
		goto j
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eM
	if eM != 0 {
		O = ax
		E = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	O = ax
	E = ay
j:
	aP = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if aP == 0 {
		goto z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if aQ == 0 {
		aC = O
		aD = E
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eP {
		aC = O
		aD = E
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eQ
	if eQ != 0 {
		aC = O
		aD = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aC = O
	aD = E
	goto g
N:
	bK = (2 - l2) & 3
	if bK == 0 {
		a1 = l2
		goto aO
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bL = bK
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if e5 == 0 {
		aB = aZ
		goto b
	}
	bM = aZ + 1
	bN = bL + -1
	if bN != 0 {
		aZ = bM
		a0 = a0 + 4
		bL = bN
		goto aP
	}
	a1 = bM
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	ag = a1
	ah = b + 56 + a1<<2
aQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if e6 == 0 {
		aB = ag
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if e7 != 0 {
		goto aR
	}
	aB = ag + 1
	goto b
as:
	e3 = m.G1
	e4 = Fn9374(m, l3, bF, b+64, b+56, l2, aE, e3+62944)
	a = m.M
	if e4 < 0 {
		goto e
	}
	goto N
D:
	if l2 != 2 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eY = m.G1
	eZ = Fn9374(m, l3, bF, b+64, b+56, l2, aE, eY+62944)
	a = m.M
	if eZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto N
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto E
aR:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if e8 == 0 {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if e9 == 0 {
		goto aw
	}
	bO = ag + 4
	if bO != 2 {
		ag = bO
		ah = ah + 16
		goto aQ
	}
	goto h
A:
	eC = m.G1
	Fn9234(m, eC+62925, bB, eC+2736)
	a = m.M
	eD = b
	eE = bC
	eF = z
	eG = bD
	goto aM
m:
	b9 = m.G1
	Fn9234(m, b9+62925, 959, b9+2736)
	a = m.M
	O = 0
	E = b
	goto j
ax:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aW
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bR, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bS = Fn9237(m, a2)
	a = m.M
	if bS == 0 {
		goto m
	}
	F = bS
	goto F
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ai = a4
	bX = 2
	ap = a3
	bY = b + 64
	goto az
aB:
	aG = m.Env.PyObject_GetIter(m, an)
	a = m.M
	if aG == 0 {
		b6 = 0
		bB = 960
		bC = b6
		bD = b6
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if b7 != 0 {
		ca = -1
		k = aG
		a5 = b7
		goto aD
	}
	b8 = 0
	bh = aG
	bi = b8
	bj = 960
	bk = b8
	goto J
i:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto P
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	cj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[159])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[160])))
	if ck < 1 {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fr != 32 {
		goto Q
	}
	cl = m.G1
	cm = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[160]))) = cm
	P = *(*int32)(unsafe.Add(a, uint32(cl+879124+cm<<2)+2248))
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(P))) = aU
	fs = m.Env.PyObject_Init(m, P, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	Q = P
aZ:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cr + 1
a0:
	fu = m.G2
	aq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[162])))
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[164])))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[165])))
	e = Fn9427(m, fv, fu+5060, fw, Q, fx, fy, fz)
	a = m.M
	if e == 0 {
		as = Q
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	cu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[156])))
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[166])))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fA, ba, fB)
	a = m.M
	if ar == 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		f = ar
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cv + 1
	f = ar
S:
	fF = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[167])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cF == 0 {
		goto a2
	}
	fH = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	g = fH
a3:
	H = 0
	if g != 0 {
		goto a4
	}
	R = 0
	n = H
	o = R
	p = R
	q = f
	r = c
	s = e
	t = 965
	u = R
	v = R
	w = R
	x = R
	y = R
	goto a
aE:
	cf = m.T0[a5].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cf != 0 {
		h = cf
		aL = G
		goto aG
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto i
	}
	fo = m.G27
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn9259(m, cg, fp)
	a = m.M
	if fq != 0 {
		goto a5
	}
	bh = k
	bi = c
	bj = 960
	bk = 0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ce + 1
	a9 = a8
	goto I
aF:
	if cb <= G {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k+16+G<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		a9 = a7
		goto I
	}
	a8 = a7
	ce = cd
	goto H
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
a1:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto T
	}
	fC = m.G17
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cC, fD)
	a = m.M
	if fE != 0 {
		goto a6
	}
	bB = 964
	bC = c
	bD = e
	goto A
B:
	cw = 962
	cx = m.G1
	Fn9234(m, cx+28037, cw, cx+2736)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		ak = c
		al = 0
		am = cw
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	cA = 962
	cB = 0
	if cz != 0 {
		ak = c
		al = cB
		am = cA
		goto c
	}
	ex = as
	ey = c
	ez = cB
	eA = cA
	goto aL
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cn = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cn != 0 {
		Q = cn
		goto aZ
	}
	co = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cp {
		as = co
		goto B
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp + 1
	as = cq
	goto B
T:
	cD = Fn9237(m, ba)
	a = m.M
	if cD != 0 {
		f = cD
		goto S
	}
	bB = 964
	bC = c
	bD = e
	goto A
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a2:
	fI = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	g = fI
	goto a3
a4:
	cG = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[156])))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[168])))
	fK = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bb, fK)
	a = m.M
	if at == 0 {
		goto a7
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		A = at
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cH + 1
	A = at
U:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = m.G32
	if fO != fP {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		I = e
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	I = e
V:
	cM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	if cO == 0 {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cP == 0 {
		goto W
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, A, I)
	a = m.M
	i = fQ
X:
	if i != 0 {
		goto a9
	}
	aI = 0
	n = H
	o = I
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = aI
	w = aI
	x = aI
	y = aI
	goto a
Y:
	dQ = 0
	n = H
	o = dQ
	p = dQ
	q = f
	r = c
	s = e
	t = dL
	u = g
	v = dM
	w = dN
	x = dO
	y = dP
	goto a
Z:
	aK = 0
	dL = 966
	dM = aK
	dN = aK
	dO = aK
	dP = aK
	goto Y
a7:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ba
	}
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cI, fM)
	a = m.M
	if fN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cJ = Fn9237(m, bb)
	a = m.M
	if cJ == 0 {
		goto Z
	}
	A = cJ
	goto U
a8:
	cL = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if cL != 0 {
		I = cL
		goto V
	}
	au = 0
	n = H
	o = au
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = au
	w = au
	x = au
	y = au
	goto a
W:
	if cN == 0 {
		goto bb
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if fR != 0 {
		fS = Fn9238(m, A, I)
		a = m.M
		i = fS
		goto X
	}
bb:
	fT = Fn9239(m, A, I)
	a = m.M
	i = fT
	goto X
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	fU = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[169])))
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cV == 0 {
		goto bc
	}
	fW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, cU)
	a = m.M
	l = fW
bd:
	if l != 0 {
		goto be
	}
	bc = 0
	dL = 967
	dM = bc
	dN = bc
	dO = bc
	dP = i
	goto Y
bc:
	fX = m.Env.PyObject_GetAttr(m, d, cU)
	a = m.M
	l = fX
	goto bd
be:
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[170])))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cX == 0 {
		goto bf
	}
	f0 = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, cW)
	a = m.M
	B = f0
bg:
	if B != 0 {
		goto bh
	}
	aJ = 0
	n = H
	o = l
	p = aJ
	q = f
	r = c
	s = e
	t = 968
	u = g
	v = aJ
	w = aJ
	x = aJ
	y = i
	goto a
bf:
	f1 = m.Env.PyObject_GetAttr(m, d, cW)
	a = m.M
	B = f1
	goto bg
bh:
	f2 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[171])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cZ == 0 {
		goto bi
	}
	f4 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	C = f4
bj:
	if C != 0 {
		goto bk
	}
	bd = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 969
	u = g
	v = bd
	w = bd
	x = bd
	y = i
	goto a
bi:
	f5 = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	C = f5
	goto bj
bk:
	f6 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[172])))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if c1 == 0 {
		goto bl
	}
	f8 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	J = f8
bm:
	if J != 0 {
		goto bn
	}
	c2 = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 970
	u = g
	v = c2
	w = c2
	x = C
	y = i
	goto a
bl:
	f9 = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	J = f9
	goto bm
bn:
	ga = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[173])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c4 == 0 {
		goto bo
	}
	gc = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	L = gc
bp:
	if L != 0 {
		goto bq
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 971
	u = g
	v = 0
	w = J
	x = C
	y = i
	goto a
bo:
	gd = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	L = gd
	goto bp
bq:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[174])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto br
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	S = gg
bs:
	if S != 0 {
		goto bt
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 972
	u = g
	v = L
	w = J
	x = C
	y = i
	goto a
br:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	S = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G22
	if gi == gj {
		goto bu
	}
	db = -2147483648
	aj = f
	T = 0
	dc = b + 64 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	gk = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[175])))
	if U != 0 {
		goto bw
	}
	dB = S
	dC = l
	dD = B
	dE = aj
	dF = T
	dG = g
	dH = L
	dI = J
	dJ = C
	dK = i
bx:
	bp = dB
	bq = dC
	br = dD
	bs = dE
	bt = c
	bu = e
	bv = 964
	aw = dF
	bw = dG
	bx = dH
	by = dI
	bz = dJ
	bA = dK
	goto aK
bu:
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	db = 1
	aj = be
	T = bf
	dc = b + 64
	goto bv
bw:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bA:
	de = m.Env.PyObject_Vectorcall(m, aj, dc, db, U)
	a = m.M
	if T == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto af
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	if de != 0 {
		ax = de
		ay = b
		az = c
		aO = z
		aA = e
		goto aN
	}
	D = 0
	dB = D
	dC = D
	dD = D
	dE = D
	dF = D
	dG = D
	dH = D
	dI = D
	dJ = D
	dK = D
	goto bx
aH:
	gp = m.Env.PyObject_GetAttr(m, h, dT)
	a = m.M
	K = gp
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	if dY == 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto an
	}
	gq = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, K)
	a = m.M
	j = gq
ao:
	if j != 0 {
		goto bB
	}
	bl = K
	av = k
	bm = h
	bn = bg
	bo = dV
	goto K
an:
	if dX == 0 {
		goto bC
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	if gr != 0 {
		gs = Fn9238(m, z, K)
		a = m.M
		j = gs
		goto ao
	}
bC:
	gt = Fn9239(m, z, K)
	a = m.M
	j = gt
	goto ao
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	gu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gv = m.G37
	if gu != gv {
		goto bD
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d2 <= aM {
		goto aq
	}
	if aM <= d2>>1 {
		goto aq
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM + 1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aM<<2))) = h
d:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d9 {
		c = h
		G = aL
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		c = h
		G = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = h
	G = aL
	goto n
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ar:
	bl = d6
	av = k
	bm = h
	bn = bg
	bo = j
	goto K
bD:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d5 = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483646), d5)
	a = m.M
	if aN != 0 {
		goto bF
	}
	d6 = d5
	goto ar
aq:
	d4 = 0
	gx = m.Env.PyList_Append(m, j, h)
	a = m.M
	if gx < d4 {
		d6 = d4
		goto ar
	}
	goto d
	goto d
}
