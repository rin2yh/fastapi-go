//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p77"
	"unsafe"
)

func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, eB, b, eC, a5, a6, bP, eD, eE, G, aP, eF, eG, eH, aQ, bQ int32
	var h, eI, bR, eJ, bS, eK, aR, eL, eM, eN, bT, bU, eO, H, eP, eQ int32
	var c, bV, bW, bX, eR, eS, bY, bZ, aS, b0, eT, b1, a7, b2, b3, al int32
	var eU, eV, eW, eX, a8, b4, b5, b6, eY, eZ, e0, aT, b7, a9, b8, b9 int32
	var ca, ba, am, an, cb, cc, l, cd, ce, e1, bb, y, ao, cf, e2, e3 int32
	var bc, cg, ch, ci, cj, ck, n, e, e4, e5, d, cl, e6, e7, cm, cn int32
	var aU, co, e8, cp, bd, cq, cr, ap, e9, fa, fb, fc, be, cs, ct, cu int32
	var fd, fe, ff, aV, cv, bf, cw, cx, cy, bg, aq, ar, cz, cA, o, cB int32
	var cC, fg, bh, I, as, cD, fh, fi, cE, cF, cG, cH, cI, p, q, cJ int32
	var cK, fj, cL, fk, cM, fl, fm, i, fn, v, fo, bi, cN, fp, bj, cO int32
	var fq, cP, cQ, bk, w, fr, fs, ft, fu, fv, aW, cR, cS, fw, at, bl int32
	var cT, bm, cU, cV, cW, cX, au, cY, bn, bo, bp, fx, fy, bq, cZ, fz int32
	var fA, av, c0, fB, fC, aw, c1, aX, c2, t, c3, c4, c5, br, c6, c7 int32
	var bs, c8, c9, da, db, fD, J, fE, fF, fG, k, dc, dd, de, fH, df int32
	var fI, dg, fJ, fK, j, aY, bt, fL, fM, fN, dh, di, fO, fP, bu, fQ int32
	var aZ, bv, dj, f, bw, fR, dk, dl, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, a0, f3, a1, bx, dm, g, f4, f5, r, f6, f7, s, f8 int32
	var f9, u, ga, dn, gb, do, gc, gd, K, ge, gf, z, dp, dq, T, gg int32
	var gh, gi, gj, gk, gl, dr, gm, gn, gp, gq, gr, gs, L, ds, U, V int32
	var W, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, by, bz, dM, dN, dO, dP, dQ, dR, dS, gt, dT, dU int32
	var gu, gv, gw, a2, bA, bB, ax, dV, dW, dX, dY, dZ, d0, d1, gx, d2 int32
	var d3, gy, gz, gA, d4, a3, d5, d6, d7, d8, d9, ea, eb, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, N, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ec, ed, ee, bL, bM, O, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, ef, eg, A, B, C, aI, ah, ai, aj, D, E, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, bN, aJ, aK, aL, aM, es, et, P, Q int32
	var R, S, eu, ev, ew, ex, x, F, a4, ey, ez, eA, aN, aO int32
	var gB int64
	var ak float64
	_, _, _, _, _, _, _, _ = eH, eN, eX, e0, fc, ff, gw, gA
	bO = 0
	eB = m.G0
	b = eB - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	eC = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(eC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gB
	if l3 == bO {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto b
	}
	if a5 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR + 11098
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 102944
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aR+102398, b+96)
	a = m.M
b:
	eA = m.G1
	Fn246(m, eA+11081, 106, eA+1928)
	a = m.M
	aN = b
	aO = 0
e:
	m.G0 = aN + 208
	return aO
C:
	if H == 0 {
		goto D
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	c = m.Env.PyNumber_Divmod(m, H, eQ)
	a = m.M
	if c == 0 {
		d4 = H
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G29
	if bX == eR {
		goto av
	}
	eS = m.G12
	if bX != eS {
		goto aw
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY != 2 {
		al = bY
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b0 {
		b1 = bZ
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b0 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = eT
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b2 <= 1073741823 {
		b9 = aS
		ca = b2
		ba = a7
		goto H
	}
	am = aS
	an = a7
I:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		n = am
		e = an
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc == 0 {
		ci = am
		cj = c
		ck = an
		goto J
	}
	n = am
	e = an
f:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	d = m.Env.PyNumber_Divmod(m, n, e5)
	a = m.M
	if d != 0 {
		goto ay
	}
	dV = 111
	dW = n
	dX = 0
az:
	dY = m.G1
	Fn246(m, dY+11081, dV, dY+1928)
	a = m.M
	aJ = dW
	aK = e
	aL = dX
	aM = 0
K:
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		P = b
		Q = aK
		R = aL
		S = aM
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		P = b
		Q = aK
		R = aL
		S = aM
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	P = b
	Q = aK
	R = aL
	S = aM
k:
	if Q == 0 {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto l
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	if R == 0 {
		x = P
		F = S
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		x = P
		F = S
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		x = P
		F = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	x = P
	F = S
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if a4 == 0 {
		aN = x
		aO = F
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ey {
		aN = x
		aO = F
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ez
	if ez != 0 {
		aN = x
		aO = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aN = x
	aO = F
	goto e
aA:
	eO = m.Env.PyObject_GetAttr(m, h, bR)
	a = m.M
	H = eO
	goto C
aB:
	if G == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
m:
	eI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[2])))
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bS == 0 {
		goto aA
	}
	eK = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, h, bR)
	a = m.M
	H = eK
	goto C
A:
	if l2 != 1 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	h = aQ
	goto m
B:
	eD = m.G1
	eE = Fn287(m, l3, l1+l2<<2, b+160, b+156, l2, a5, eD+11098)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eE < 0 {
		goto aB
	}
	if l2 != 0 {
		h = G
		goto m
	}
	if G != 0 {
		h = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP + 11098
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP + 102944
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aP+102398, b+128)
	a = m.M
	goto b
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	goto B
c:
	if D == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	er = m.G1
	Fn246(m, er+11081, aI, er+1928)
	a = m.M
	bN = 0
	if ah == bN {
		P = b
		Q = ai
		R = aj
		S = bN
		goto k
	}
	aJ = ah
	aK = ai
	aL = aj
	aM = bN
	goto K
s:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		A = az
		B = aA
		C = aB
		aI = aC
		ah = aD
		ai = aE
		aj = aF
		D = aG
		E = aH
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		A = az
		B = aA
		C = aB
		aI = aC
		ah = aD
		ai = aE
		aj = aF
		D = aG
		E = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	A = az
	B = aA
	C = aB
	aI = aC
	ah = aD
	ai = aE
	aj = aF
	D = aG
	E = aH
	goto c
t:
	O = 0
	ay = c
	az = O
	aA = bL
	aB = O
	aC = bM
	aD = O
	aE = O
	aF = O
	aG = O
	aH = O
	goto s
D:
	ee = m.G1
	Fn246(m, ee+11081, 110, ee+1928)
	a = m.M
	x = b
	F = 0
	goto g
d:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto L
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	if X == 0 {
		A = Y
		B = Z
		C = aa
		aI = ab
		ah = ac
		ai = ad
		aj = ae
		D = af
		E = ag
		goto c
	}
	ay = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
	aD = ac
	aE = ad
	aF = ae
	aG = af
	aH = ag
	goto s
u:
	bK = 0
	N = bC
	X = bD
	Y = bE
	Z = bK
	aa = bK
	ab = bF
	ac = bG
	ad = bH
	ae = bI
	af = bJ
	ag = bK
	goto d
M:
	eb = 0
	bC = d5
	bD = d6
	bE = eb
	bF = d7
	bG = d8
	bH = d9
	bI = ea
	bJ = eb
	goto u
E:
	a3 = 0
	d5 = d4
	d6 = a3
	d7 = 110
	d8 = a3
	d9 = a3
	ea = a3
	goto M
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	gx = Fn322(m)
	a = m.M
	if gx != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	d2 = m.G1
	if y != 0 {
		goto aF
	}
	d3 = 21592
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2 + d3
	gy = m.G35
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, d2+44210, b+80)
	a = m.M
aE:
	if y == 0 {
		goto D
	}
	d4 = y
	goto E
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	n = ci
	e = ck
	goto f
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	y = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto aI
	}
	dZ = 0
	goto N
Q:
	bL = 0
	bM = 110
	goto t
aw:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aH
	}
	goto Q
H:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ca + 1
	am = b9
	an = ba
	goto I
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b7 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b8 {
		am = aT
		an = a9
		goto I
	}
	b9 = aT
	ca = b8
	ba = a9
	goto H
G:
	if al < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	eU = m.G1
	eV = m.G35
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+102482, b+48)
	a = m.M
	goto Q
av:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 2 {
		goto aJ
	}
	al = b3
	goto G
aL:
	a8 = 0
	b4 = 110
	if al < a8 {
		bL = a8
		bM = b4
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	b5 = m.G1
	if al != 0 {
		goto aM
	}
	b6 = 21592
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5 + b6
	eY = m.G35
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, b5+44210, b+64)
	a = m.M
	bL = a8
	bM = b4
	goto t
aM:
	b6 = 102944
	goto aN
aI:
	ao = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ao == 0 {
		dZ = 1
		goto N
	}
	cf = 0
	e2 = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	e3 = Fn320(m, e2)
	a = m.M
	if !(cf <= e3) {
		bc = 0
		bC = y
		bD = bc
		bE = l
		bF = 110
		bG = cf
		bH = bc
		bI = bc
		bJ = ao
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		n = y
		e = ao
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		n = y
		e = ao
		goto f
	}
	ci = y
	cj = l
	ck = ao
	goto J
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G29
	if cl == e6 {
		goto aO
	}
	e7 = m.G12
	if cl != e7 {
		goto aP
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 2 {
		ap = cm
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < co {
		cp = cn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = e8
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cq <= 1073741823 {
		cx = cq
		cy = aU
		bg = bd
		goto S
	}
	aq = aU
	ar = bd
T:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		p = aq
		q = ar
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA == 0 {
		cG = d
		cH = aq
		cI = ar
		goto U
	}
	p = aq
	q = ar
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	fj = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[3])))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cM == 0 {
		goto aR
	}
	fl = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, h, cL)
	a = m.M
	i = fl
aS:
	if i != 0 {
		goto aT
	}
	dV = 112
	dW = q
	dX = p
	goto az
v:
	ax = 0
	ay = d
	az = ax
	aA = bA
	aB = ax
	aC = bB
	aD = n
	aE = e
	aF = ax
	aG = ax
	aH = ax
	goto s
W:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	gt = Fn322(m)
	a = m.M
	if gt != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if I != 0 {
		goto aV
	}
	dU = 21592
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	gu = m.G35
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, dT+44210, b+32)
	a = m.M
aU:
	a2 = 0
	A = a2
	B = 0
	C = a2
	aI = 111
	ah = n
	ai = e
	aj = a2
	D = I
	E = a2
	goto c
U:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	p = cH
	q = cI
	goto h
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	I = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if I != 0 {
		goto aY
	}
	dQ = 0
	goto W
Z:
	bA = 0
	bB = 111
	goto v
aP:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto aX
	}
	goto Z
S:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cx + 1
	aq = cy
	ar = bg
	goto T
aZ:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
a0:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cw {
		aq = aV
		ar = bf
		goto T
	}
	cx = cw
	cy = aV
	bg = bf
	goto S
R:
	if ap < 3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e9 = m.G1
	fa = m.G35
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+102482, b)
	a = m.M
	goto Z
aO:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr == 2 {
		goto aZ
	}
	ap = cr
	goto R
a1:
	be = 0
	cs = 111
	if ap < be {
		bA = be
		bB = cs
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	ct = m.G1
	if ap != 0 {
		goto a2
	}
	cu = 21592
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct + cu
	fd = m.G35
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ct+44210, b+16)
	a = m.M
	bA = be
	bB = cs
	goto v
a2:
	cu = 102944
	goto a3
aY:
	as = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if as == 0 {
		dQ = 1
		goto W
	}
	cD = 0
	fh = m.T0[bh].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fi = Fn320(m, fh)
	a = m.M
	if !(cD <= fi) {
		bC = as
		bD = 0
		bE = o
		bF = 111
		bG = n
		bH = e
		bI = cD
		bJ = I
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		p = I
		q = as
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		p = I
		q = as
		goto h
	}
	cG = o
	cH = I
	cI = as
	goto U
aR:
	fm = m.Env.PyObject_GetAttr(m, h, cL)
	a = m.M
	i = fm
	goto aS
aT:
	fn = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[4])))
	fo = m.G5
	if v == fo {
		goto aa
	}
	bi = 0
	if i == v {
		t = bi
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G22
	if cN != fp {
		goto a4
	}
	ak = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(bj) {
		goto a5
	}
	cO = 1
	fq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if base.F64_lt(ak, base.F64_convert_i32_s(fq*(cO-bj&3))) != 0 {
		t = cO
		goto a
	}
w:
	t = 0
a:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if t == 0 {
		goto a6
	}
	c5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[5])))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= c6 {
		J = br
		goto ac
	}
	c9 = c6
	da = br
	db = c5 + 860352
a7:
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	fD = *(*int32)(unsafe.Add(a, uint32(db)))
	J = fD
ac:
	fE = m.G5
	if J != fE {
		k = J
		goto a8
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[6])))
	k = fG
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
a9:
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fH = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[3])))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if dg == 0 {
		goto ba
	}
	fJ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, h, df)
	a = m.M
	j = fJ
bb:
	aY = 112
	bt = 0
	if j != 0 {
		goto bc
	}
	dL = 0
bd:
	by = dL
	bz = 0
ae:
	dM = by
	dN = 0
	dO = bz
be:
	dP = 0
	N = k
	X = dM
	Y = dN
	Z = dP
	aa = dP
	ab = aY
	ac = q
	ad = e
	ae = p
	af = dO
	ag = bt
	goto d
af:
	d5 = i
	d6 = c2
	d7 = 112
	d8 = q
	d9 = e
	ea = p
	goto M
i:
	t = int32(uint32(aX) >> 31)
	goto a
x:
	if aw == 0 {
		t = bi
		goto a
	}
	if at&2 != 0 {
		goto bf
	}
	c1 = aw
bg:
	aX = c1
	goto i
bh:
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aw = fB - fC
	goto x
j:
	c0 = 0
	if av < c0 {
		c2 = c0
		goto af
	}
	t = av
	goto a
aa:
	fz = m.Env.PyObject_RichCompare(m, i, v, int32(0))
	a = m.M
	fA = Fn293(m, fz)
	a = m.M
	av = fA
	goto j
a4:
	fw = m.G25
	if cN != fw {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if at != bl {
		goto bi
	}
	au = int32(uint32(at) >> 3)
bj:
	if au == 0 {
		t = bi
		goto a
	}
	if au == 1 {
		goto bh
	}
	cY = au<<2 + 8
	bn = au
	bo = i + cY
	bp = v + cY
bk:
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	fy = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = fx - fy
	if uint32(bn) < 2 {
		aw = bq
		goto x
	}
	cZ = -4
	if bq == 0 {
		bn = bn + -1
		bo = bo + cZ
		bp = bp + cZ
		goto bk
	}
	aw = bq
	goto x
a5:
	if uint64(base.I64_reinterpret_f64(ak)<<1) < 18437736874454810624 {
		goto bl
	}
	if base.F64_lt(ak, float64(0)) == 0 {
		goto w
	}
	t = 1
	goto a
bl:
	cP = bj & 3
	if base.F64_ge(ak, float64(0)) == 0 {
		goto bm
	}
	cQ = 1
	if uint32(cQ) < uint32(cP) {
		goto w
	}
	if base.F64_lt(ak, float64(1.073741824e+09)) != 0 {
		t = cQ
		goto a
	}
bn:
	bk = 0
	w = m.Env.PyObject_RichCompare(m, i, v, bk)
	a = m.M
	if w == bk {
		c2 = bk
		goto af
	}
	fr = m.G23
	if w == fr {
		goto ag
	}
	fs = m.G24
	if w == fs {
		goto ag
	}
	ft = m.G5
	if w != ft {
		goto bo
	}
ag:
	fu = m.G23
	aW = base.B2i32(w == fu)
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		av = aW
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		av = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	av = aW
	goto j
bm:
	if cP == 0 {
		t = 1
		goto a
	}
	if base.F64_gt(ak, float64(-1.073741824e+09)) != 0 {
		goto w
	}
	goto bn
bo:
	fv = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aW = fv
	goto bp
bi:
	cT = 3
	bm = at & cT
	cU = bl & cT
	if !(uint32(bm) <= uint32(cU)) {
		aX = -1
		goto i
	}
	if !(uint32(cU) <= uint32(bm)) {
		aX = 1
		goto i
	}
	cV = 3
	cW = int32(uint32(at) >> (uint(cV) % 32))
	cX = (cW - int32(uint32(bl)>>(uint(cV)%32))) * (1 - bm)
	if cX != 0 {
		aX = cX
		goto i
	}
	au = cW
	goto bj
bf:
	c1 = 0 - aw
	goto bg
a6:
	c7 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[7])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c8 {
		J = bs
		goto ac
	}
	c9 = c8
	da = bs
	db = c7 + 860340
	goto a7
ba:
	fK = m.Env.PyObject_GetAttr(m, h, df)
	a = m.M
	j = fK
	goto bb
bc:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fM = m.G25
	if fL != fM {
		goto bq
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if fN&2 != 0 {
		goto br
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if dh <= 1073741823 {
		goto bs
	}
	f = j
y:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fR = m.G11
	if bw != fR {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if dk <= 1073741823 {
		goto bu
	}
	g = f
z:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[8])))
	r = m.Env.PyObject_Format(m, p, f5)
	a = m.M
	if r == 0 {
		dK = g
		goto ah
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[8])))
	s = m.Env.PyObject_Format(m, q, f7)
	a = m.M
	if s != 0 {
		goto bv
	}
	by = g
	bz = r
	goto ae
ah:
	dL = dK
	goto bd
ai:
	if 1073741823 < bv {
		f = aZ
		goto y
	}
	dj = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		f = aZ
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = aZ
	goto y
aj:
	if bu == 0 {
		dK = j
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = bu
	bv = fQ
	goto ai
bq:
	fP = m.Env.PyNumber_Absolute(m, j)
	a = m.M
	bu = fP
	goto aj
br:
	fO = Fn321(m, j)
	a = m.M
	bu = fO
	goto aj
bs:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	aZ = j
	bv = di
	goto ai
ak:
	if 1073741823 < bx {
		g = a1
		goto z
	}
	dm = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		g = a1
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = a1
	goto z
bt:
	fS = m.G25
	if bw != fS {
		goto bw
	}
	fT = m.G25
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	fV = m.T0[fU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a0 = fV
al:
	if a0 != 0 {
		goto bx
	}
	by = 0
	bz = f
	goto ae
bu:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	a1 = f
	bx = dl
	goto ak
bw:
	fW = m.G22
	if bw == fW {
		fX = m.G22
		fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
		fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		a0 = fZ
		goto al
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[9])))
	f2 = m.Env.PyObject_Format(m, f, f1)
	a = m.M
	a0 = f2
	goto al
bx:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = a0
	bx = f3
	goto ak
bv:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[8])))
	u = m.Env.PyObject_Format(m, e, f9)
	a = m.M
	if u == 0 {
		dM = g
		dN = s
		dO = r
		goto be
	}
	ga = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[10])))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if do == 0 {
		goto by
	}
	gc = m.T0[do].(func(*base.Module, int32, int32) int32)(m, h, dn)
	a = m.M
	K = gc
bz:
	if K != 0 {
		goto bA
	}
	N = k
	X = g
	Y = s
	Z = u
	aa = 0
	ab = aY
	ac = q
	ad = e
	ae = p
	af = r
	ag = bt
	goto d
by:
	gd = m.Env.PyObject_GetAttr(m, h, dn)
	a = m.M
	K = gd
	goto bz
bA:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[11])))
	z = m.Env.PyObject_Format(m, K, gf)
	a = m.M
	if z == 0 {
		N = k
		X = g
		Y = s
		Z = u
		aa = 0
		ab = aY
		ac = q
		ad = e
		ae = p
		af = r
		ag = K
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	T = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	L = 7
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = 25
	V = 31
	W = 2
	dt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = Fn305(m, b+160, 12, gm+gn+gp+gq+gr+gs+L, ds<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(ds)>>(uint(W)%32))&L|(dr<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dr)>>(uint(W)%32))&L)|(dt<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dt)>>(uint(W)%32))&L)|(du<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(du)>>(uint(W)%32))&L)|(dv<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dv)>>(uint(W)%32))&L)|(dw<<(uint(U)%32)>>(uint(V)%32)+int32(uint32(dw)>>(uint(W)%32))&L))
	a = m.M
	if dx == 0 {
		N = k
		X = g
		Y = s
		Z = u
		aa = z
		ab = aY
		ac = q
		ad = e
		ae = p
		af = r
		ag = bt
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto ar
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	aJ = q
	aK = e
	aL = p
	aM = dx
	goto K
aV:
	dU = 102944
	goto aW
aF:
	d3 = 102944
	goto aG
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, dC, b, g, Q, aQ, aR, a4, dD, dE, a5, dF, a6, dG, a7, n int32
	var a8, dH, a9, dI, ba, o, bb, dJ, bc, dK, bd, r, be, dL, bf, dM int32
	var bg, t, bh, dN, bi, dO, bj, u, bk, dP, bl, dQ, bm, v, dR, aS int32
	var aT, aU, dS, dT, dU, dV, ae, dW, dX, dY, af, dZ, d0, d1, bn, s int32
	var d2, aV, d3, R, bo, bp, d4, d5, d6, bq, w, br, e, bs, bt, d7 int32
	var d8, d9, bu, ea, eb, ec, bv, ed, ee, ef, bw, eg, eh, ei, bx, ej int32
	var ek, el, by, em, en, eo, bz, ep, eq, er, bA, es, et, eu, aW, ev int32
	var ew, ex, ey, ez, eA, bB, aX, eB, eC, p, bC, bD, bE, bF, eD, eE int32
	var x, eF, eG, eH, bG, eI, bH, bI, bJ, ag, bK, bL, h, eJ, eK, eL int32
	var bM, eM, bN, bO, eN, eO, K, ah, bP, bQ, bR, bS, i, eP, bT, bU int32
	var eQ, bV, bW, eR, eS, ai, bX, bY, y, f, bZ, b0, eT, eU, eV, eW int32
	var b1, b2, eX, b3, eY, b4, eZ, e0, A, aY, e1, e2, b5, b6, b7, b8 int32
	var e3, e4, q, b9, ca, cb, cc, cd, e5, e6, L, ce, aZ, cf, cg, ch int32
	var ci, cj, ck, e7, e8, N, aj, cl, cm, cn, co, j, e9, fa, fb, fc int32
	var cp, cq, ak, cr, cs, k, fd, fe, ff, fg, ct, cu, fh, fi, O, al int32
	var cv, cw, cx, cy, cz, l, fj, fk, fl, fm, cA, cB, fn, fo, P, am int32
	var cC, cD, cE, cF, B, cG, c, d, cH, a0, a1, a2, cI, z, cJ, an int32
	var ao, S, ap, aq, ar, cK, cL, C, D, E, F, G, cM, cN, T, U int32
	var V, W, as, at, au, av, cO, cP, X, aw, Y, cQ, a3, Z, aa, ab int32
	var cR, cS, H, I, cT, cU, J, ax, cV, cW, ay, cX, cY, az, cZ, c0 int32
	var aA, c1, c2, aB, c3, c4, aC, c5, c6, aD, c7, c8, aE, c9, da, aF int32
	var db, dc, dd, de, df, dg, fp, fq, fr, fs, ft, aG, dh, di, aH, dj int32
	var dk, aI, dl, dm, aJ, dn, do, aK, dp, dq, aL, dr, ds, aM, dt, du int32
	var aN, dv, dw, aO, dx, dy, dz, dA, dB, ac int32
	var aP, fu, fv, fw, fx, fy int64
	_, _, _, _ = dV, dY, d1, ft
	ad = 0
	dC = m.G0
	b = dC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ad {
		ac = ad
		goto d
	}
	Q = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
	if l3 == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 64521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 102944
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, ae+102398, b+16)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aK == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dt {
		goto n
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = du
	if du != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aN == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aO == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	dB = m.G1
	Fn632(m, dB+64493, 214, dB+1605)
	a = m.M
	ac = ad
d:
	m.G0 = b + 192
	return ac
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
M:
	dg = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(df)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg + 64521
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, dg+94253, b+80)
	a = m.M
	goto c
an:
	bn = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	aV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[25])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aV, d3)
	a = m.M
	if R == 0 {
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		w = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	w = R
N:
	br = 229
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ap
	}
	bs = 0
	a0 = bs
	a1 = br
	a2 = bs
O:
	cI = 0
	an = a0
	ao = cI
	S = w
	ap = a1
	aq = a2
	ar = cI
P:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto Q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if aq == 0 {
		T = an
		U = ao
		V = ap
		W = ar
		goto q
	}
	C = an
	D = ao
	E = ap
	F = aq
	G = ar
f:
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cN
	if cN != 0 {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = C
	U = D
	V = E
	W = G
q:
	if T == 0 {
		X = U
		aw = V
		Y = W
		goto r
	}
	as = T
	at = U
	au = V
	av = W
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		X = at
		aw = au
		Y = av
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		X = at
		aw = au
		Y = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = at
	aw = au
	Y = av
r:
	cQ = m.G1
	Fn632(m, cQ+64493, aw, cQ+1605)
	a = m.M
	a3 = 0
	if Y == a3 {
		H = X
		I = a3
		goto s
	}
	Z = X
	aa = a3
	ab = Y
R:
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		H = Z
		I = aa
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		H = Z
		I = aa
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = Z
	I = aa
s:
	if H == 0 {
		J = I
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		J = I
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		J = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c7 {
		goto z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8
	if c8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dd {
		ac = J
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		ac = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = J
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 64521
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 102944
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+102398, b+48)
	a = m.M
	goto c
J:
	if l2 != 1 {
		goto am
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 64521
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aU+94253, b)
	a = m.M
	goto c
K:
	dD = m.G1
	dE = Fn760(m, l3, l1+l2<<2, b+96, g, b+144, l2, aQ, dD+64521, 1)
	a = m.M
	if dE < 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a5 != 0 {
		n = a5
		goto as
	}
	dF = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a6 {
		goto at
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	n = a7
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a8 != 0 {
		o = a8
		goto au
	}
	dH = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a9 {
		goto av
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a9 + 1
av:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	o = ba
au:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bb != 0 {
		r = bb
		goto aw
	}
	dJ = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bc {
		goto ax
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bc + 1
ax:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	r = bd
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if be != 0 {
		t = be
		goto ay
	}
	dL = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bf {
		goto az
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf + 1
az:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	t = bg
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bh != 0 {
		u = bh
		goto aA
	}
	dN = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bi {
		goto aB
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = bi + 1
aB:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	u = bj
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bk != 0 {
		v = bk
		goto aC
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto aD
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
aD:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	v = bm
aC:
	if l2 != 0 {
		goto aE
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR == 0 {
		goto ar
	}
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS != 0 {
		goto aF
	}
	df = b + 96 | 4
	goto M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto K
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aT != 0 {
		goto an
	}
	df = b + 96 | 8
	goto M
b:
	cJ = 0
	an = e
	ao = z
	S = w
	ap = br
	aq = cJ
	ar = cJ
	goto P
a:
	cH = m.G1
	Fn632(m, cH+64493, d, cH+1605)
	a = m.M
	Z = c
	aa = 0
	ab = p
	goto R
S:
	if bJ != 0 {
		goto aH
	}
	h = x
C:
	eJ = m.G5
	eK = m.G24
	eL = m.G23
	bM = base.B2i32(o == eL) | (base.B2i32(o == eK) | base.B2i32(o == eJ))
	if bM != 1 {
		goto aI
	}
	eM = m.G23
	bO = base.B2i32(o == eM)
aJ:
	if bO != 0 {
		goto aK
	}
	i = h
D:
	if bG == 0 {
		goto aL
	}
	eP = m.G23
	bU = base.B2i32(n == eP)
aM:
	if bU != 0 {
		goto T
	}
	if bM == 0 {
		goto aN
	}
	eQ = m.G23
	bW = base.B2i32(o == eQ)
aO:
	if bW != 0 {
		goto T
	}
	y = i
E:
	f = Fn770(m, y, aT, 1)
	a = m.M
	if f != 0 {
		goto aP
	}
	c = y
	d = 247
	goto a
U:
	bI = m.G1
	Fn632(m, bI+64493, 228, bI+1605)
	a = m.M
	J = 0
	goto g
ao:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aQ
	}
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bp, d5)
	a = m.M
	if d6 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bq = Fn635(m, aV)
	a = m.M
	if bq == 0 {
		goto U
	}
	w = bq
	goto N
ap:
	bt = 0
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[23])))
	d9 = m.Env.PyDict_SetItem(m, e, d8, aS)
	a = m.M
	if d9 < bt {
		z = bt
		goto b
	}
	bu = 0
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[26])))
	ec = m.Env.PyDict_SetItem(m, e, eb, n)
	a = m.M
	if ec < bu {
		z = bu
		goto b
	}
	bv = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[27])))
	ef = m.Env.PyDict_SetItem(m, e, ee, o)
	a = m.M
	if ef < bv {
		z = bv
		goto b
	}
	bw = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[28])))
	ei = m.Env.PyDict_SetItem(m, e, eh, aT)
	a = m.M
	if ei < bw {
		z = bw
		goto b
	}
	bx = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[29])))
	el = m.Env.PyDict_SetItem(m, e, ek, r)
	a = m.M
	if el < bx {
		z = bx
		goto b
	}
	by = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	eo = m.Env.PyDict_SetItem(m, e, en, t)
	a = m.M
	if eo < by {
		z = by
		goto b
	}
	bz = 0
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[31])))
	er = m.Env.PyDict_SetItem(m, e, eq, u)
	a = m.M
	if er < bz {
		z = bz
		goto b
	}
	bA = 0
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[32])))
	eu = m.Env.PyDict_SetItem(m, e, et, v)
	a = m.M
	if eu < bA {
		z = bA
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	ew = m.G33
	if aW == ew {
		goto V
	}
	if ev&536870912 != 0 {
		goto V
	}
	ex = m.G33
	ey = m.Env.PyType_IsSubtype(m, aW, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
V:
	ez = Fn768(m, e, g)
	a = m.M
	bB = ez
aS:
	aX = 0
	if aX <= bB {
		goto aT
	}
	a0 = aX
	a1 = 237
	a2 = e
	goto O
aR:
	eA = Fn769(m, e, g)
	a = m.M
	bB = eA
	goto aS
aT:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	p = Fn668(m, w, eC, e)
	a = m.M
	if p == 0 {
		a0 = aX
		a1 = 228
		a2 = e
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[34])))
	x = m.Env.PyNumber_Add(m, aS, eE)
	a = m.M
	if x == 0 {
		c = 0
		d = 240
		goto a
	}
	eF = m.G5
	eG = m.G24
	eH = m.G23
	bG = base.B2i32(n == eH) | (base.B2i32(n == eG) | base.B2i32(n == eF))
	if bG == 1 {
		eI = m.G23
		bJ = base.B2i32(n == eI)
		goto S
	}
	bH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bH {
		bJ = bH
		goto S
	}
	c = x
	d = 241
	goto a
aH:
	ag = Fn770(m, x, n, 1)
	a = m.M
	if ag == 0 {
		c = x
		d = 242
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		h = ag
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		h = ag
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = ag
	goto C
aI:
	bN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aJ
	}
	c = h
	d = 243
	goto a
aK:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[35])))
	K = m.Env.PyNumber_Add(m, eO, o)
	a = m.M
	if K == 0 {
		c = h
		d = 244
		goto a
	}
	ah = Fn770(m, h, K, 1)
	a = m.M
	if ah == 0 {
		as = K
		at = h
		au = 244
		av = p
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		i = ah
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		i = ah
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = ah
	goto D
aL:
	bT = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bT {
		bU = bT
		goto aM
	}
	c = i
	d = 245
	goto a
T:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[36])))
	ai = m.Env.PyNumber_InPlaceAdd(m, i, eS)
	a = m.M
	if ai != 0 {
		goto aU
	}
	c = i
	d = 246
	goto a
aN:
	bV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	c = i
	d = 245
	goto a
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		y = ai
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		y = ai
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = ai
	goto E
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	eT = m.G23
	if r == eT {
		goto aa
	}
	eU = m.G24
	if r == eU {
		goto aa
	}
	eV = m.G5
	if r != eV {
		goto aV
	}
aa:
	eW = m.G23
	b2 = base.B2i32(r == eW)
aW:
	if b2 != 0 {
		goto aX
	}
	j = f
h:
	e9 = m.G23
	if t == e9 {
		goto ab
	}
	fa = m.G24
	if t == fa {
		goto ab
	}
	fb = m.G5
	if t != fb {
		goto aY
	}
ab:
	fc = m.G23
	cq = base.B2i32(t == fc)
aZ:
	if cq != 0 {
		goto a0
	}
	k = j
F:
	fd = m.G23
	if u == fd {
		goto ac
	}
	fe = m.G24
	if u == fe {
		goto ac
	}
	ff = m.G5
	if u != ff {
		goto a1
	}
ac:
	fg = m.G23
	cu = base.B2i32(u == fg)
a2:
	if cu != 0 {
		goto a3
	}
	l = k
G:
	fj = m.G23
	if v == fj {
		goto ad
	}
	fk = m.G24
	if v == fk {
		goto ad
	}
	fl = m.G5
	if v != fl {
		goto a4
	}
ad:
	fm = m.G23
	cB = base.B2i32(v == fm)
a5:
	if cB != 0 {
		goto a6
	}
	B = l
H:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cG + 1
a7:
	Z = B
	aa = B
	ab = p
	goto R
aV:
	b1 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aW
	}
	c = f
	d = 248
	goto a
aX:
	eX = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[37])))
	eY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b4 == 0 {
		goto a8
	}
	eZ = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	A = eZ
a9:
	if A != 0 {
		goto ba
	}
	c = f
	d = 248
	goto a
a8:
	e0 = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	A = e0
	goto a9
ba:
	aY = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[29])))
	b5 = m.Env.PySequence_Contains(m, A, e2)
	a = m.M
	if !(aY <= b5) {
		C = aY
		D = f
		E = 248
		F = A
		G = p
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if b5 == 0 {
		goto af
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	q = m.Env.PyObject_VectorcallMethod(m, e4, b+96, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	cb = 248
	if q == 0 {
		c = f
		d = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cc + 1
bc:
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	L = m.Env.PyObject_VectorcallMethod(m, e6, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto I
	}
	aZ = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		cg = aZ
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf
bd:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if L == 0 {
		c = f
		d = cb
		goto a
	}
	ci = Fn771(m, L, r)
	a = m.M
	if 0 <= ci {
		goto be
	}
	C = 0
	D = f
	E = 248
	F = L
	G = p
	goto f
af:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[35])))
	N = m.Env.PyNumber_Add(m, e8, r)
	a = m.M
	if N != 0 {
		goto bf
	}
	c = f
	d = 249
	goto a
be:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	if ci != 0 {
		goto af
	}
	j = f
	goto h
bf:
	aj = Fn770(m, f, N, 1)
	a = m.M
	if aj == 0 {
		C = aY
		D = f
		E = 249
		F = N
		G = p
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = aj
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		j = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = aj
	goto h
aY:
	cp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto aZ
	}
	c = j
	d = 250
	goto a
a0:
	ak = Fn770(m, j, t, 1)
	a = m.M
	if ak == 0 {
		c = j
		d = 251
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		k = ak
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		k = ak
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ak
	goto F
a1:
	ct = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a2
	}
	c = k
	d = 252
	goto a
a3:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[40])))
	O = m.Env.PyNumber_Add(m, fi, u)
	a = m.M
	if O == 0 {
		c = k
		d = 253
		goto a
	}
	al = Fn770(m, k, O, 1)
	a = m.M
	if al == 0 {
		cv = 0
		an = cv
		ao = k
		S = O
		ap = 253
		aq = cv
		ar = p
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		l = al
		goto G
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		l = al
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = al
	goto G
a4:
	cA = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto a5
	}
	c = l
	d = 254
	goto a
a6:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[41])))
	P = m.Env.PyNumber_Add(m, fo, v)
	a = m.M
	if P == 0 {
		c = l
		d = 255
		goto a
	}
	am = Fn770(m, l, P, 1)
	a = m.M
	if am == 0 {
		C = 0
		D = l
		E = 255
		F = P
		G = p
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		B = am
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		B = am
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = am
	goto H
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, at, dH, au, av, aU, aw, aV, ax, aW, ay, aX, dI, dJ, aY int32
	var dK, aZ, dL, a0, Q, dM, az, dN, aA, dO, ac, a1, aB, aC, a2, aD int32
	var a3, aE, a4, dP, a5, dQ, a6, R, dR, a7, a8, dS, dT, dU, p, B int32
	var f, a9, ba, t, bb, dV, dW, d, bc, bd, be, bf, i, bg, dX, dY int32
	var dZ, d0, bh, bi, bj, bk, d1, aF, d2, S, bl, bm, d3, d4, d5, bn int32
	var s, d6, d7, aG, aH, bo, bp, bq, br, T, O, bs, bt, g, bu, bv int32
	var bw, bx, aI, by, bz, d8, d9, bA, bB, ad, bC, ea, bD, aJ, bE, bF int32
	var U, eb, ec, ed, ee, bG, bH, ef, eg, eh, ae, bI, aK, bJ, bK, bL int32
	var aL, V, W, bM, bN, j, bO, bP, ei, aM, u, C, bQ, ej, ek, bR int32
	var bS, bT, bU, bV, X, Y, bW, bX, bY, bZ, h, c, el, em, en, eo int32
	var b0, b1, b2, b3, b4, b5, b6, ep, eq, b7, af, b8, b9, ca, cb, cc int32
	var er, ag, es, et, eu, cd, ev, ce, cf, ew, ex, ey, ez, cg, ch, eA int32
	var ci, cj, eB, ck, eC, cl, eD, cm, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, aN, eO, cn, co, eP, cp, cq, eQ, eR, eS, cr, eT, cs, ct int32
	var eU, eV, cu, eW, eX, eY, cv, cw, eZ, cx, e0, cy, e1, cz, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, q, aO, e, fc, fd, fe, ff, cA int32
	var cB, aP, fg, cC, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ah int32
	var cD, r, fs, ft, v, aQ, fu, fv, fw, cE, fx, fy, cF, cG, cH, cI int32
	var cJ, Z, cK, cL, cM, cN, fz, fA, aa, cO, cP, ai, cQ, cR, cS, w int32
	var x, y, z, cT, cU, cV, cW, fB, cX, cY, fC, fD, fE, aj, cZ, D int32
	var E, F, G, H, P, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, k, l, n, o, dd, I, J, K, L, de, df, dg, dh, di int32
	var dj, N, A, dk, dl, ak, dm, dn, al, do, dp, am, dq, dr, an, ds int32
	var dt, aR, ao, fF, fG, fH, ap, du, dv, aq, dw, dx, ar, dy, dz, as int32
	var dA, dB, dC, ab int32
	var dD, fI, fJ int64
	var fK, fL, dE, aS, fM, dF, aT, fN float64
	_, _, _, _, _, _, _, _ = dR, dU, ee, eh, eM, fa, fE, fH
	dG = m.G0
	b = dG - 208
	m.G0 = b
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	at = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dH
	fI = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	if l3 == 0 {
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto p
	}
	if au == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 36042
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 21592
	dR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aq
	}
	a7 = R + 4913
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 3 {
		goto as
	}
	a8 = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, R+102398, b)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ar == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if as == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto s
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	dC = m.G1
	Fn956(m, dC+36023, 1001, dC+2608)
	a = m.M
	ab = 0
g:
	m.G0 = b + 208
	return ab
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ap == 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao + 36042
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao + 21592
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ao+102398, b+112)
	a = m.M
	goto p
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
au:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ba + 1
av:
	t = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	d = m.Env.PyObject_VectorcallMethod(m, dW, b+176, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if d != 0 {
		goto aw
	}
	be = m.G1
	Fn956(m, be+36023, 1012, be+2608)
	a = m.M
	N = f
	A = 0
h:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ak == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if al == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if am == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if an == 0 {
		ab = A
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		ab = A
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		ab = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ab = A
	goto g
E:
	switch l2 + -3 {
	case 0:
		aB = 0
		goto L
	case 1:
		goto ax
	default:
		goto ap
	}
F:
	dI = m.G1
	dJ = Fn1096(m, l3, l1+l2<<2, b+176, b+144, l2, au, dI+36042)
	a = m.M
	if dJ < 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aY != 0 {
		Q = aY
		goto ay
	}
	dK = m.G24
	aZ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aZ {
		goto az
	}
	dL = m.G24
	*(*int32)(unsafe.Add(a, uint32(dL))) = aZ + 1
az:
	a0 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	Q = a0
ay:
	if 2 < uint32(l2) {
		p = Q
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dM != 0 {
		goto aA
	}
	aR = l2
	goto t
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	goto F
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	goto G
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	goto H
ao:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	goto I
aA:
	az = l2 + 1
	if az == 3 {
		p = Q
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if dN == 0 {
		aR = az
		goto t
	}
	aA = l2 + 2
	if aA == 3 {
		p = Q
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b+144+aA<<2)))
	if dO == 0 {
		aR = aA
		goto t
	}
	p = Q
	goto d
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		p = aB
		goto d
	}
	dP = m.G24
	a5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a5 {
		goto aI
	}
	dQ = m.G24
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a5 + 1
aI:
	a6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	p = a6
	goto d
ax:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	aB = ac
	goto L
aq:
	a7 = R + 5666
	goto ar
as:
	a8 = 3
	goto at
aw:
	bf = 0
	i = m.Env.PySet_New(m, bf)
	a = m.M
	if i != 0 {
		goto aK
	}
	bg = 0
	w = 1013
	x = f
	y = bg
	z = bg
c:
	cT = m.G1
	Fn956(m, cT+36023, w, cT+2608)
	a = m.M
	I = x
	J = y
	K = z
	L = bf
x:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if J == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if K == 0 {
		N = I
		A = L
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		N = I
		A = L
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		N = I
		A = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	N = I
	A = L
	goto h
a:
	dd = m.G1
	Fn956(m, dd+36023, o, dd+2608)
	a = m.M
	I = k
	J = l
	K = n
	L = 0
	goto x
N:
	k = f
	l = i
	n = 0
	o = 1015
	goto a
O:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	k = c9
	l = da
	n = db
	o = dc
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		k = f
		l = i
		n = aI
		o = by
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	c6 = 0
	c7 = 1015
	if c5 != 0 {
		k = f
		l = i
		n = c6
		o = c7
		goto a
	}
	c8 = g
	c9 = f
	da = i
	db = c6
	dc = c7
	goto O
j:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	if D == 0 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c8 = D
	c9 = E
	da = F
	db = G
	dc = H
	goto O
Q:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto R
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	fB = Fn1105(m)
	a = m.M
	if fB != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cX = m.G1
	if u != 0 {
		goto aM
	}
	cY = 21592
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX + cY
	fC = m.G35
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, cX+44210, b+96)
	a = m.M
aL:
	aj = 0
	cZ = 1015
	if u == aj {
		k = f
		l = i
		n = aj
		o = cZ
		goto a
	}
	D = aj
	E = f
	F = i
	G = aj
	H = cZ
	P = u
	goto j
aK:
	dX = m.G23
	if d == dX {
		goto S
	}
	dY = m.G24
	if d == dY {
		goto S
	}
	dZ = m.G5
	if d != dZ {
		goto aO
	}
S:
	d0 = m.G23
	bj = base.B2i32(d == d0)
aP:
	if bj == 0 {
		h = f
		c = i
		goto aQ
	}
	bk = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[52])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aF, d2)
	a = m.M
	if S == 0 {
		goto aR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		s = S
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
	s = S
T:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d7 = m.G28
	if d6 == d7 {
		goto aS
	}
	T = s
	O = 0
	bs = b + 180
	bt = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	g = Fn966(m, T, bs, bt)
	a = m.M
	if O == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	aI = 0
	by = 1015
	if g == aI {
		k = f
		l = i
		n = aI
		o = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = m.G29
	if bz == d8 {
		goto aU
	}
	d9 = m.G12
	if bz != d9 {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bA != 2 {
		U = bA
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bC {
		bD = bB
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC + 1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = ea
aW:
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bE <= 1073741823 {
		bK = bE
		bL = ad
		aL = aJ
		goto W
	}
	V = ad
	W = aJ
X:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		X = V
		Y = W
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN == 0 {
		bT = g
		bU = V
		bV = W
		goto Y
	}
	X = V
	Y = W
k:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto Z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	h = X
	c = Y
aQ:
	el = m.G23
	if p == el {
		goto ab
	}
	em = m.G24
	if p == em {
		goto ab
	}
	en = m.G5
	if p != en {
		goto aX
	}
ab:
	eo = m.G23
	b4 = base.B2i32(p == eo)
aY:
	if b4 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aZ:
	b6 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	b7 = 0
	af = m.Env.PyObject_VectorcallMethod(m, eq, b+176, int32(-2147483646), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto ac
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if af != 0 {
		goto a0
	}
	k = h
	l = c
	n = b7
	o = 1017
	goto a
aO:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bh <= bi {
		bj = bi
		goto aP
	}
	k = f
	l = i
	n = bh
	o = 1014
	goto a
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	D = j
	E = f
	F = i
	G = bQ
	H = 1015
	P = u
	goto j
aR:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto a2
	}
	d3 = m.G17
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bm, d4)
	a = m.M
	if d5 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bn = Fn959(m, aF)
	a = m.M
	if bn == 0 {
		goto N
	}
	s = bn
	goto T
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bo {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bo + 1
a3:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto ae
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	T = aG
	O = aH
	bs = b + 176
	bt = 3
	goto aT
Y:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	X = bU
	Y = bV
	goto k
aV:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ei)+112))
	u = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u != 0 {
		goto a5
	}
	cU = 0
	goto Q
W:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
	V = bL
	W = aL
	goto X
a6:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bJ {
		V = ae
		W = aK
		goto X
	}
	bK = bJ
	bL = ae
	aL = aK
	goto W
V:
	if U < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eb = m.G1
	ec = m.G35
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+102482, b+64)
	a = m.M
	goto i
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF == 2 {
		goto a6
	}
	U = bF
	goto V
a8:
	if U < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bG = m.G1
	if U == 1 {
		goto a9
	}
	bH = 21592
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bH
	ef = m.G35
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, bG+44210, b+80)
	a = m.M
	goto i
a9:
	bH = 102944
	goto ba
a5:
	C = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if C == 0 {
		cU = 1
		goto Q
	}
	bQ = 0
	ej = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn1103(m, ej, 2)
	a = m.M
	if ek < bQ {
		goto a1
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		X = u
		Y = C
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		X = u
		Y = C
		goto k
	}
	bT = j
	bU = u
	bV = C
	goto Y
aX:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if b0 <= b1 {
		b4 = b1
		goto aY
	}
	k = h
	l = c
	n = b0
	o = 1016
	goto a
l:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G22
	if cc != er {
		goto bb
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G22
	if ag != es {
		goto bc
	}
	fK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	et = m.Env.PyFloat_FromDouble(m, base.F64_sub(fK, fL))
	a = m.M
	q = et
b:
	if q == 0 {
		goto e
	}
	e = q
m:
	fc = m.G23
	if e == fc {
		goto ag
	}
	fd = m.G24
	if e == fd {
		goto ag
	}
	fe = m.G5
	if e != fe {
		goto bd
	}
ag:
	ff = m.G23
	cB = base.B2i32(e == ff)
be:
	if cB == 0 {
		goto bf
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G11
	if aP != fg {
		goto bg
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		r = t
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
	r = t
ah:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[47])))
	v = m.Env.PyUnicode_Join(m, ft, e)
	a = m.M
	if v != 0 {
		goto bh
	}
	D = 0
	E = h
	F = c
	G = e
	H = 1023
	P = r
	goto j
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto l
e:
	w = 1019
	x = h
	y = c
	z = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	e = d
	goto m
bb:
	eN = m.G25
	if cc != eN {
		goto bi
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G25
	if aN != eO {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cn) {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(co) {
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = eP * (1 - co&3)
	if cp != 0 {
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cq {
		e = d
		goto m
	}
	aO = cq
	goto A
bc:
	eu = m.G25
	if ag != eu {
		goto bm
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cd) {
		goto bn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = ev * (1 - cd&3)
	if ce != 0 {
		goto bo
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if cf < 1073741824 {
		aO = cf
		goto A
	}
	e = d
	goto m
bm:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ey&1 == 0 {
		goto B
	}
	ez = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+48))
	if cg == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto B
	}
	eA = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	q = eA
	goto b
C:
	fM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ex = m.Env.PyFloat_FromDouble(m, base.F64_sub(fM, aS))
	a = m.M
	q = ex
	goto b
bo:
	aS = base.F64_convert_i32_s(ce)
	goto C
bn:
	dE = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dE, float64(-1)) != 0 {
		aS = dE
		goto C
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		aS = float64(-1)
		goto C
	}
	goto e
B:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if ci == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto n
	}
	eB = m.G42
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if eB != ck {
		q = ck
		goto b
	}
	eC = m.G42
	cl = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < cl {
		goto n
	}
	eD = m.G42
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = cm
	if cm != 0 {
		goto n
	}
	eE = m.G42
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 45
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 176
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, eJ+102789, b+32)
	a = m.M
	goto e
bi:
	fb = m.Env.PyNumber_Subtract(m, d, c)
	a = m.M
	q = fb
	goto b
D:
	cv = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if cv == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto o
	}
	eZ = m.G42
	cx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if eZ != cx {
		q = cx
		goto b
	}
	e0 = m.G42
	cy = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < cy {
		goto o
	}
	e1 = m.G42
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = cz
	if cz != 0 {
		goto o
	}
	e2 = m.G42
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 45
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 176
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+102789, b+48)
	a = m.M
	goto e
bj:
	eV = m.G22
	if aN != eV {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cu) {
		goto bp
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = base.F64_convert_i32_s(eW * (1 - cu&3))
aj:
	fN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eY = m.Env.PyFloat_FromDouble(m, base.F64_sub(aT, fN))
	a = m.M
	q = eY
	goto b
ai:
	eT = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(eT)+48))
	if cs == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto D
	}
	eU = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	q = eU
	goto b
bk:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eS&1 == 0 {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr < 1073741824 {
		aO = cr
		goto A
	}
	e = d
	goto m
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eR = m.Env.PyLong_FromSsize_t(m, eQ*(1-cn&3)-cp)
	a = m.M
	q = eR
	goto b
bp:
	dF = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dF, float64(-1)) != 0 {
		aT = dF
		goto aj
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX != 0 {
		goto e
	}
	aT = float64(-1)
	goto aj
bd:
	cA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto be
	}
	w = 1020
	x = h
	y = c
	z = e
	goto c
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD <= 1073741823 {
		goto bq
	}
	I = h
	J = c
	K = e
	L = h
	goto x
bg:
	fh = m.G25
	if aP != fh {
		goto br
	}
	fi = m.G25
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ah = fk
ak:
	if ah != 0 {
		r = ah
		goto ah
	}
	w = 1022
	x = h
	y = c
	z = e
	goto c
br:
	fl = m.G22
	if aP == fl {
		fm = m.G22
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		ah = fo
		goto ak
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[46])))
	fr = m.Env.PyObject_Format(m, t, fq)
	a = m.M
	ah = fr
	goto ak
bq:
	*(*int32)(unsafe.Add(a, uint32(h))) = cD + 1
	I = h
	J = c
	K = e
	L = h
	goto x
bh:
	aQ = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cF = 25
	cG = 31
	cH = 2
	cI = 7
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Z = Fn1123(m, b+176, 5, fx+fy+162, cE<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(cE)>>(uint(cH)%32))&cI|(cJ<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(cJ)>>(uint(cH)%32))&cI))
	a = m.M
	if Z == 0 {
		D = v
		E = h
		F = c
		G = e
		H = 1022
		P = r
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto al
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	fz = m.G35
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn966(m, fA, b+172, -2147483647)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto an
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	ai = 1021
	if aa == 0 {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	cQ = 0
	Fn993(m, aa, cQ, cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = ai
	x = h
	y = c
	z = e
	goto c
aM:
	cY = 102944
	goto aN
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dD, b, dE, ao, ap, a3, dF, dG, t, Y, dH, dI, dJ, Z, a4 int32
	var g, a5, a6, a7, dK, aq, dL, E, a8, aa, dM, dN, dO, a9, ba, bb int32
	var dP, dQ, dR, ar, bc, F, bd, be, bf, bg, bh, dS, as, dT, G, bi int32
	var bj, dU, dV, dW, at, H, bk, bl, bm, bn, bo, dX, dY, bp, bq, dZ int32
	var d0, ab, br, bs, c, bt, d1, au, d2, ac, bu, bv, d3, d4, d5, bw int32
	var bx, by, d6, av, d7, I, bz, bA, d8, d9, ea, bB, n, eb, ec, aw int32
	var ax, bC, bD, bE, bF, A, J, bG, bH, ed, bI, bJ, bK, bL, ay, K int32
	var u, ee, ef, ad, az, bM, bN, bO, bP, bQ, B, L, bR, k, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, eg, eh, ei, ej, b0, b1, b2, b3, b4, b5 int32
	var ek, b6, el, aA, em, N, b7, b8, en, eo, ep, aB, b9, ca, eq, aC int32
	var er, O, cb, cc, es, et, eu, cd, aD, ev, aE, ew, P, ce, cf, ex int32
	var ey, ez, cg, aF, ch, ci, aG, cj, ck, cl, eA, eB, cm, aH, s, eC int32
	var aI, v, eD, cn, aJ, co, aK, cp, eE, C, o, p, eF, cq, eG, cr int32
	var eH, eI, D, eJ, Q, eK, eL, eM, eN, cs, ae, ct, cu, cv, cw, cx int32
	var cy, cz, cA, eO, eP, cB, cC, w, cD, eQ, eR, cE, cF, cG, aL, cH int32
	var cI, aM, cJ, cK, aN, cL, cM, cN, cO, eS, eT, aO, aP, cP, cQ, cR int32
	var R, af, aQ, S, cS, cT, q, aR, eU, aS, eV, cU, eW, eX, cV, aT int32
	var eY, eZ, e0, e1, cW, aU, T, cX, cY, e2, e3, h, cZ, c0, c1, aV int32
	var U, V, e4, c2, c3, c4, c5, aW, e5, i, x, c6, c7, e6, ag, ah int32
	var aX, r, aY, c8, e7, c9, da, aZ, e8, W, a0, db, e9, dc, dd, fa int32
	var de, ai, aj, a1, df, fb, dg, dh, fc, di, fd, fe, ff, dj, dk, dl int32
	var dm, dn, do, dp, d, e, f, ak, dq, dr, ds, dt, y, z, al, du int32
	var dv, am, dw, dx, dy, l, j, dz, dA, an, dB, dC, X int32
	var fg int64
	_, _ = dJ, dO
	a2 = 0
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	dE = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	if l3 == a2 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto e
	}
	if ao == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 55038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 102944
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, aa+102398, b)
	a = m.M
e:
	bc = m.G1
	Fn1708(m, bc+55019, 379, bc+2326)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
b:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto y
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		X = j
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		X = j
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	X = j
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dy = m.G1
	Fn1708(m, dy+55019, z, dy+2326)
	a = m.M
	l = y
	j = 0
	goto b
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if d == 0 {
		y = e
		z = f
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		y = e
		z = f
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		y = e
		z = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = e
	z = f
	goto c
z:
	d = 0
	e = g
	f = 380
	goto a
g:
	y = g
	z = 380
	goto c
A:
	bd = m.Env.PyObject_IsInstance(m, g, F)
	a = m.M
	if bd == -1 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	if bd == bg {
		goto ak
	}
	c = g
m:
	bt = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[57])))
	d2 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, d1, au, d2)
	a = m.M
	if ac == 0 {
		goto al
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
an:
	by = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[56])))
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[58])))
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d6, av, d7)
	a = m.M
	if I == 0 {
		goto ao
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		n = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	n = I
C:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = m.G28
	if eb == ec {
		goto ap
	}
	A = 0
	J = n
	bG = b + 76
	bH = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	ed = Fn1714(m, J, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if A == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	ay = 383
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K != 0 {
		goto ar
	}
	d = 0
	e = c
	f = ay
	goto a
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto E
	}
	dP = m.G17
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bb, dQ)
	a = m.M
	if dR != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
au:
	if t == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
o:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	a7 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[59])))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dK, aq, dL)
	a = m.M
	if E == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = E
	goto A
w:
	if l2 != 1 {
		goto aj
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	g = Z
	goto o
x:
	dF = m.G1
	dG = Fn1806(m, l3, l1+l2<<2, b+72, b+56, l2, ao, dF+55038)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dG < 0 {
		goto au
	}
	if l2 != 0 {
		g = t
		goto o
	}
	if t != 0 {
		g = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 55038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 102944
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, Y+102398, b+32)
	a = m.M
	goto e
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto x
E:
	ar = Fn1720(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		F = ar
		goto A
	}
	goto g
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ak:
	bh = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
	dT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, as, dT)
	a = m.M
	if G == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = G
aB:
	bk = m.Env.PyObject_IsInstance(m, g, H)
	a = m.M
	if bk == -1 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	if bk == bn {
		goto aC
	}
	c = g
	goto m
az:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bj, dV)
	a = m.M
	if dW != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
G:
	at = Fn1720(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	if at == 0 {
		goto g
	}
	H = at
	goto aB
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	if !(0 <= dX) {
		c = g
		goto m
	}
	dY = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[61])))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if bq == 0 {
		goto aE
	}
	dZ = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	ab = dZ
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	if ab != 0 {
		goto aG
	}
	y = g
	z = 381
	goto c
aE:
	d0 = m.Env.PyObject_GetAttr(m, g, bp)
	a = m.M
	ab = d0
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = ab
	goto m
I:
	d = dp
	e = c
	f = 383
	goto a
p:
	dp = 0
	goto I
al:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto J
	}
	d3 = m.G17
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bv, d4)
	a = m.M
	if d5 != 0 {
		goto aH
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	dp = bw
	goto I
J:
	bx = Fn1720(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	if bx == 0 {
		goto p
	}
	goto an
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aI
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bA, d9)
	a = m.M
	if ea == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bB = Fn1720(m, av)
	a = m.M
	if bB == 0 {
		goto p
	}
	n = bB
	goto C
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	A = ax
	J = aw
	bG = b + 72
	bH = 2
	goto aq
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ef = m.G28
	if ee == ef {
		goto aL
	}
	bQ = b + 76
	B = 0
	L = u
	bR = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	k = Fn1714(m, L, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if B == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	if k == bZ {
		d = bW
		e = c
		f = ay
		goto a
	}
	eg = m.G23
	if k == eg {
		goto N
	}
	eh = m.G24
	if k == eh {
		goto N
	}
	ei = m.G5
	if k != ei {
		goto aN
	}
N:
	ej = m.G23
	b2 = base.B2i32(k == ej)
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ek = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[56])))
	if b2 == b5 {
		goto aP
	}
	el = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[62])))
	em = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aA, em)
	a = m.M
	if N == 0 {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	b9 = N
aS:
	ca = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[56])))
	aC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[63])))
	er = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aC, er)
	a = m.M
	if O == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	R = O
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aQ = Fn1714(m, R, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	S = 384
	if aQ == af {
		d = af
		e = c
		f = S
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	if q == 0 {
		d = af
		e = c
		f = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b9
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	eU = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[64])))
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cU == aR {
		goto aW
	}
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+10679)
	a = m.M
	if eX != 0 {
		goto d
	}
	cV = 0
	aT = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, aS, q, cV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT == cV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	T = aT
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[65])))
	h = m.Env.PyUnicode_Join(m, e3, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h != 0 {
		goto aZ
	}
	d = 0
	e = c
	f = S
	goto a
aL:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bQ = b + 72
	B = az
	L = ad
	bR = 2
	goto aM
aN:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b1 < b0 {
		d = b0
		e = c
		f = ay
		goto a
	}
	b2 = b1
	goto aO
S:
	y = c
	z = 384
	goto c
aP:
	ev = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[60])))
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aE, ew)
	a = m.M
	if P == 0 {
		goto a2
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ch = P
a4:
	ci = m.Env.PyObject_IsInstance(m, c, ch)
	a = m.M
	if ci == -1 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	if ci == cl {
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G11
	if eA != eB {
		goto a6
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	cN = c
a8:
	cO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[66])))
	eT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[67])))
	aO = m.Env.PyUnicode_Replace(m, cN, eS, eT, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aO == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cP {
		goto W
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ
	if cQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	l = c
	j = aO
	goto b
aQ:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b8, eo)
	a = m.M
	if ep != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
X:
	aB = Fn1720(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	if aB == 0 {
		goto S
	}
	b9 = aB
	goto aS
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto Y
	}
	es = m.G17
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cc, et)
	a = m.M
	if eu != 0 {
		goto ba
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	d = cd
	e = c
	f = 384
	goto a
Y:
	aD = Fn1720(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD != 0 {
		R = aD
		goto aV
	}
	d = 0
	e = c
	f = 384
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
V:
	d = 0
	e = c
	f = 388
	goto a
a5:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aI = eC
bb:
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	if v == 0 {
		goto bc
	}
	eD = m.G5
	if v != eD {
		goto bd
	}
bc:
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cn != 0 {
		aI = cn
		goto bb
	}
	aJ = 0
	C = aJ
	o = aJ
	p = aJ
be:
	eF = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[68])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cr == 0 {
		goto bf
	}
	eH = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	D = eH
bg:
	if D != 0 {
		goto bh
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, eJ)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1694(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	eL = m.G4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = Fn1707(m, s, eM)
	a = m.M
	if eN != 0 {
		goto bi
	}
	Fn1710(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 391
	goto a
a6:
	aH = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if aH != 0 {
		cN = aH
		goto a8
	}
	goto V
T:
	d = 0
	e = c
	f = 386
	goto a
a2:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto Z
	}
	ex = m.G17
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cf, ey)
	a = m.M
	if ez != 0 {
		goto bj
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	d = cg
	e = c
	f = 386
	goto a
Z:
	aF = Fn1720(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if aF == 0 {
		goto T
	}
	ch = aF
	goto a4
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bd:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = co + 1
bk:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cp + 1
bl:
	eE = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	C = v
	o = aK
	p = eE
	goto be
bf:
	eI = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	D = eI
	goto bg
bi:
	cA = m.G1
	Fn1708(m, cA+55019, 391, cA+2326)
	a = m.M
	Fn1709(m, s, b+64, b+60, b+68)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = m.G11
	if eO != eP {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		w = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
	w = c
aa:
	cD = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[66])))
	eR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[67])))
	cE = m.Env.PyUnicode_Replace(m, w, eQ, eR, int32(-1))
	a = m.M
	if cE != 0 {
		goto bn
	}
	Fn1710(m, s, o, C, p)
	a = m.M
	d = w
	e = c
	f = 394
	goto a
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = C
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ae == ct {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if o == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if p == 0 {
		l = c
		j = D
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		l = c
		j = D
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		l = c
		j = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = c
	j = D
	goto b
bm:
	cC = m.Env.PyObject_Str(m, c)
	a = m.M
	if cC != 0 {
		w = cC
		goto aa
	}
	Fn1710(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 394
	goto a
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn1710(m, s, o, C, p)
	a = m.M
	l = c
	j = cE
	goto b
d:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	d = do
	e = c
	f = S
	goto a
aW:
	cW = 0
	aU = m.Env.PyObject_Call(m, aS, q, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if aU == cW {
		d = aR
		e = c
		f = S
		goto a
	}
	T = aU
	goto aY
aX:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+42561)
	a = m.M
	goto d
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[69])))
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[70])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = 7
	c3 = e4 + c2
	c4 = c1<<25>>31 + int32(uint32(c1)>>2)&c2
	c5 = 4
	if c4 < c5 {
		goto bo
	}
	aW = c5
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(aV+166832+aW<<2)))
	i = m.Env.PyUnicode_New(m, c3, e5)
	a = m.M
	if i == 0 {
		goto d
	}
	x = aW >> 1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c6&32 == 0 {
		goto bq
	}
	if c6&64 != 0 {
		goto br
	}
	c7 = 28
bs:
	ag = i + c7
bt:
	ah = int32(base.Ui32(int32(2147483647)) >> (uint(x) % 32))
	if ah < c3 {
		goto h
	}
	aX = int32(1) << (uint(x) % 32)
	r = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if r == 0 {
		goto t
	}
	if ah < r {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aY&32 == 0 {
		goto bu
	}
	if aY&64 != 0 {
		goto bv
	}
	c8 = 28
bw:
	c9 = V + c8
bx:
	if int32(uint32(aY)>>2)&7 != aX {
		goto by
	}
	da = r << (uint(x) % 32)
	if da == 0 {
		goto t
	}
	base.MemoryCopy(m, ag, c9, da)
t:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		ai = r
		goto ag
	}
	if ah-W < r {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a0&32 == 0 {
		goto bz
	}
	if a0&64 != 0 {
		goto bA
	}
	db = 28
bB:
	dc = h + db
bC:
	if int32(uint32(a0)>>2)&7 == aX {
		goto bD
	}
	dd = 0
	fa = m.Env.PyUnicode_CopyCharacters(m, i, r, h, dd, W)
	a = m.M
	if dd <= fa {
		goto u
	}
v:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
bo:
	aW = c4
	goto bp
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ag = e6
	goto bt
br:
	c7 = 20
	goto bs
i:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	l = c
	j = i
	goto b
h:
	fd = m.G1
	fe = m.G32
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+45944)
	a = m.M
	goto v
bu:
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	c9 = e7
	goto bx
bv:
	c8 = 20
	goto bw
by:
	aZ = 0
	e8 = m.Env.PyUnicode_CopyCharacters(m, i, aZ, V, aZ, r)
	a = m.M
	if e8 < aZ {
		goto v
	}
	goto t
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aj == 0 {
		goto i
	}
	if ah-aj < ai {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if a1&32 == 0 {
		goto bE
	}
	if a1&64 != 0 {
		goto bF
	}
	df = 28
bG:
	dg = U + df
bH:
	if int32(uint32(a1)>>2)&7 == aX {
		goto bI
	}
	dh = 0
	fc = m.Env.PyUnicode_CopyCharacters(m, i, ai, U, dh, aj)
	a = m.M
	if fc < dh {
		goto v
	}
	goto i
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dc = e9
	goto bC
bA:
	db = 20
	goto bB
u:
	ai = W + r
	goto ag
bD:
	de = W << (uint(x) % 32)
	if de == 0 {
		goto u
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(r<<(uint(x)%32))), dc, de)
	goto u
bE:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+28))
	dg = fb
	goto bH
bF:
	df = 20
	goto bG
bI:
	di = aj << (uint(x) % 32)
	if di == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(ai<<(uint(x)%32))), dg, di)
	goto i
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dm, b, dn, aC, aD, be, aE, do, dp, y, ah, dq, dr, ds, ai int32
	var bf, J, bg, aj, bh, dt, bi, bj, L, du, ak, dv, dw, dx, bk, bl int32
	var aF, dy, bm, bn, bo, bp, bq, br, e, bs, dz, al, dA, bt, dB, bu int32
	var dC, dD, o, bv, am, bw, dE, bx, by, z, dF, dG, bz, bA, bB, bC int32
	var r, bD, bE, dH, N, dI, dJ, dK, dL, dM, d, bF, bG, bH, bI, f int32
	var O, bJ, bK, bL, aG, bM, bN, h, bO, dN, dO, bP, bQ, bR, an, ao int32
	var dP, bS, aH, g, ap, bT, i, p, j, dQ, dR, bU, dS, aI, bV, aJ int32
	var bW, bX, aK, aL, bY, bZ, dT, dU, dV, b0, b1, b2, b3, b4, b5, b6 int32
	var c, aq, b7, dW, dX, b8, b9, ar, ca, dY, cb, aM, cc, cd, P, dZ int32
	var d0, d1, d2, aN, ce, cf, d3, d4, d5, as, cg, aO, ch, ci, aP, cj int32
	var Q, R, ck, cl, l, cm, cn, d6, aQ, s, S, co, d7, d8, cp, cq int32
	var cr, cs, ct, n, k, cu, cv, cw, cx, d9, cy, q, aR, cz, cA, ea int32
	var aS, eb, ec, cB, cC, aT, cD, cE, cF, aU, ed, cG, cH, ee, ef, eg int32
	var A, B, cI, aV, aW, aX, aY, T, aZ, a0, a1, a2, a3, cJ, cK, U int32
	var V, W, X, Y, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, a4, a5, a6, a7, a8, a9, ba, bb, cY, cZ, c0, c1, c2, bc, Z int32
	var aa, ab, ac, ad, ae, K, af, c3, c4, at, au, av, aw, ax, ay, az int32
	var c5, c6, C, D, E, F, G, H, c7, c8, c9, da, db, dc, dd, de int32
	var t, u, v, df, I, w, x, dg, dh, di, dj, aA, dk, dl, ag int32
	var eh, aB int64
	_, _, _, _, _, _, _ = ds, du, dx, dF, d2, d5, eg
	bd = 0
	dm = m.G0
	b = dm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	dn = m.G1
	eh = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	if l3 == bd {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto c
	}
	if aC == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 83015
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 102944
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ak+102398, b+48)
	a = m.M
c:
	br = m.G1
	Fn1902(m, br+82941, 371, br+1577)
	a = m.M
	ag = 0
e:
	m.G0 = b + 128
	return ag
d:
	if w == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		ag = x
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		ag = x
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		ag = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ag = x
	goto e
a:
	df = m.G1
	Fn1902(m, df+82941, v, df+1577)
	a = m.M
	I = t
	w = u
	x = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		al = J
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bs + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = dz
X:
	dA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[72])))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bu == 0 {
		goto Y
	}
	dC = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, al, bt)
	a = m.M
	o = dC
Z:
	if o != 0 {
		goto aa
	}
	t = e
	u = 0
	v = 379
	goto a
y:
	aF = 0
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	bm = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, aj, aF)
	a = m.M
	if bm != 0 {
		e = bm
		goto x
	}
	bn = 371
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		t = bo
		u = aF
		v = bn
		goto a
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	u = aF
	v = bn
	goto a
ab:
	if y == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
k:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[74])))
	if bh < 1 {
		goto y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dt != 12 {
		goto y
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[74]))) = bj
	L = *(*int32)(unsafe.Add(a, uint32(bi+876036+bj<<2)+2688))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	du = m.Env.PyObject_Init(m, L, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	e = L
	goto x
u:
	if l2 != 1 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	J = ai
	goto k
v:
	aE = 0
	do = m.G1
	dp = Fn2040(m, l3, l1+l2<<2, b+112, aE, b+124, l2, aC, do+83015, aE)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dp < aE {
		goto ab
	}
	if l2 != 0 {
		J = y
		goto k
	}
	if y != 0 {
		J = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 83015
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 102944
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ah+102398, b+80)
	a = m.M
	goto c
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	goto v
Y:
	dD = m.Env.PyObject_GetAttr(m, al, bt)
	a = m.M
	o = dD
	goto Z
aa:
	bv = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[75])))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76])))
	if bw < 1 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if dE != 32 {
		goto z
	}
	bx = m.G1
	by = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[76]))) = by
	z = *(*int32)(unsafe.Add(a, uint32(bx+876036+by<<2)+2724))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(z))) = aB
	dF = m.Env.PyObject_Init(m, z, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	r = z
ae:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bE + 1
ag:
	dH = m.G2
	N = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	dL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	d = Fn2085(m, dI, dH+992, dJ, r, dK, dL, dM)
	a = m.M
	if d == 0 {
		O = r
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto ah
	}
	t = e
	u = d
	v = 380
	goto a
f:
	if F == 0 {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto m
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < db {
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dc
	if dc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		t = e
		u = G
		v = H
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		t = e
		u = G
		v = H
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		t = e
		u = G
		v = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = e
	u = G
	v = H
	goto a
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto f
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if af == 0 {
		C = Z
		D = aa
		E = ab
		F = ac
		G = ad
		H = ae
		goto f
	}
	at = Z
	au = aa
	av = ab
	aw = ac
	ax = ad
	ay = ae
	az = af
	goto C
E:
	bc = 0
	Z = bc
	aa = cY
	ab = bc
	ac = bc
	ad = cZ
	ae = c0
	K = c1
	af = c2
	goto g
p:
	Z = ba
	aa = a9
	ab = bb
	ac = a4
	ad = a5
	ae = a6
	K = a8
	af = a7
	goto g
F:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	a4 = cP
	a5 = cR
	a6 = cS
	a7 = cT
	a8 = cU
	a9 = cV
	ba = cW
	bb = cX
	goto p
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dN = m.G12
	if bO == dN {
		goto ai
	}
	dO = m.G29
	if bO != dO {
		goto aj
	}
ai:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		aH = bP
		g = d
		ap = bP
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
	bR = 0
	aH = bR
	g = d
	ap = bR
G:
	bT = 0
	i = bT
	p = aH
	j = bT
q:
	if ap != 0 {
		goto ak
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dR = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dQ != dR {
		goto al
	}
	if bU <= p {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dS+p<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bV < 1073741824 {
		bX = bV
		aK = aI
		goto H
	}
	aL = aI
I:
	c = aL
	aq = p + 1
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G29
	if b7 == dW {
		goto an
	}
	dX = m.G12
	if b7 != dX {
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b8 != 2 {
		P = b8
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		cb = b9
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = dY
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cc <= 1073741823 {
		ci = ar
		aP = aM
		cj = cc
		goto K
	}
	Q = ar
	R = aM
L:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		n = Q
		k = R
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl == 0 {
		cr = Q
		cs = R
		ct = c
		goto M
	}
	n = Q
	k = R
i:
	if j == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	d9 = m.G5
	if k == d9 {
		i = k
		p = aq
		j = n
		goto q
	}
	cy = 0
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto aq
	}
	aR = 0
	T = n
	aZ = k
	a0 = aR
	a1 = cy
	a2 = aR
	a3 = aR
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto O
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = a0
	V = aZ
	W = a1
	X = a2
	Y = a3
ar:
	cL = 380
	if V == 0 {
		a4 = U
		a5 = d
		a6 = cL
		a7 = f
		a8 = g
		a9 = W
		ba = X
		bb = Y
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		a4 = U
		a5 = d
		a6 = cL
		a7 = f
		a8 = g
		a9 = W
		ba = X
		bb = Y
		goto p
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	cO = 380
	if cN != 0 {
		Z = X
		aa = W
		ab = Y
		ac = U
		ad = d
		ae = cO
		K = g
		af = f
		goto g
	}
	cP = U
	cQ = V
	cR = d
	cS = cO
	cT = f
	cU = g
	cV = W
	cW = X
	cX = Y
	goto F
l:
	bJ = 379
	bK = m.G1
	Fn1902(m, bK+25973, bJ, bK+1577)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if bL <= 1073741823 {
		goto as
	}
	aG = 0
	cY = aG
	cZ = aG
	c0 = bJ
	c1 = o
	c2 = aG
	goto E
z:
	dG = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bz = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bz != 0 {
		r = bz
		goto ae
	}
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		O = bA
		goto l
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	O = bC
	goto l
as:
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	bN = 379
	h = 0
	if bM == h {
		cP = h
		cQ = O
		cR = h
		cS = bN
		cT = h
		cU = o
		cV = h
		cW = h
		cX = h
		goto F
	}
	Z = h
	aa = h
	ab = h
	ac = h
	ad = h
	ae = bN
	K = o
	af = h
	goto g
aj:
	an = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if an == 0 {
		ao = 0
		at = ao
		au = ao
		av = ao
		aw = ao
		ax = d
		ay = 380
		az = f
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	if bS != 0 {
		aH = -1
		g = an
		ap = bS
		goto G
	}
	cY = 0
	cZ = d
	c0 = 380
	c1 = an
	c2 = f
	goto E
P:
	if j == 0 {
		U = aV
		V = i
		W = aW
		X = aX
		Y = aY
		goto ar
	}
	T = j
	aZ = i
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	goto N
b:
	cI = 0
	aV = A
	aW = cI
	aX = cI
	aY = B
	goto P
at:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	aU = 0
	ed = Fn2047(m)
	a = m.M
	if ed == aU {
		goto au
	}
	A = aU
	B = s
	goto b
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if j == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if i == 0 {
		I = e
		w = d
		x = f
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		I = e
		w = d
		x = f
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		I = e
		w = d
		x = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = e
	w = d
	x = f
	goto d
ak:
	bY = m.T0[ap].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bY != 0 {
		c = bY
		aq = p
		goto am
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	dT = m.G30
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = Fn1927(m, bZ, dU)
	a = m.M
	if dV != 0 {
		goto av
	}
	b0 = 0
	A = b0
	B = b0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
	aL = aK
	goto I
al:
	if bU <= p {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bW {
		aL = aJ
		goto I
	}
	bX = bW
	aK = aJ
	goto H
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
S:
	goto at
M:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	n = cr
	k = cs
	goto i
ao:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aw
	}
	A = c
	B = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cj + 1
	Q = ci
	R = aP
	goto L
ax:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
ay:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= ch {
		Q = as
		R = aO
		goto L
	}
	ci = as
	aP = aO
	cj = ch
	goto K
J:
	if P < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dZ = m.G1
	d0 = m.G35
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+102482, b)
	a = m.M
	A = c
	B = 0
	goto b
an:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd == 2 {
		goto ax
	}
	P = cd
	goto J
az:
	aN = 0
	if P < aN {
		A = c
		B = aN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	ce = m.G1
	if P == 1 {
		goto aA
	}
	cf = 21592
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	d3 = m.G35
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ce+44210, b+16)
	a = m.M
	A = c
	B = aN
	goto b
aA:
	cf = 102944
	goto aB
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	s = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s == 0 {
		cD = 0
		goto S
	}
	S = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if S == 0 {
		cD = 1
		goto S
	}
	co = 0
	d7 = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	d8 = Fn2041(m, d7)
	a = m.M
	if !(co <= d8) {
		aV = co
		aW = l
		aX = S
		aY = s
		goto P
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		n = s
		k = S
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		n = s
		k = S
		goto i
	}
	cr = s
	cs = S
	ct = l
	goto M
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = k
	ea = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(ea <= aS) {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS + 1
		eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(eb+aS<<2))) = q
		i = k
		p = aq
		j = n
		goto q
	}
	ec = m.Env.PyList_Append(m, f, q)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aT = 0
	if ec == aT {
		i = k
		p = aq
		j = n
		goto q
	}
	T = n
	aZ = k
	a0 = q
	a1 = cy
	a2 = aT
	a3 = aT
	goto N
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if s != 0 {
		goto aE
	}
	cH = 21592
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	ee = m.G35
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, cG+44210, b+32)
	a = m.M
	A = aU
	B = s
	goto b
aE:
	cH = 102944
	goto aF
}
func Fn4117(m *base.Module) int32 {
	a := m.M
	var aY, b, aa, c, A, aZ, a0, a1, a2, a3, a4, ab, B, a5, a6, a7 int32
	var a8, a9, ba, ac, F, bb, bc, bd, be, bf, ad, p, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ae, q, bo, bp, bq, br, bs, bt, bu, bv, af, G int32
	var bw, bx, by, bz, bA, ag, r, bB, bC, bD, bE, bF, bG, bH, bI, ah int32
	var C, bJ, bK, bL, bM, bN, bO, ai, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, aj, D, bX, bY, bZ, b0, b1, b2, ak, H, b3, b4, b5, b6, b7 int32
	var al, u, b8, b9, ca, cb, cc, cd, ce, am, I, cf, cg, ch, ci, cj int32
	var an, J, ck, cl, cm, cn, co, ao, E, cp, cq, cr, cs, ct, cu, ap int32
	var K, cv, cw, cx, cy, cz, aq, v, cA, cB, cC, cD, cE, cF, cG, ar int32
	var l, cH, cI, cJ, cK, cL, cM, cN, cO, cP, as, w, cQ, cR, cS, cT int32
	var cU, cV, cW, at, n, cX, cY, cZ, c0, c1, c2, c3, c4, c5, au, L int32
	var c6, c7, c8, c9, da, av, N, db, dc, dd, de, df, aw, O, dg, dh int32
	var di, dj, dk, ax, o, dl, dm, dn, do, dp, dq, dr, ds, dt, ay, x int32
	var du, dv, dw, dx, dy, dz, dA, az, i, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, aA, d, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, aB, P, d0, d1, d2, d3, d4, aC, j, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, aD, y, ef, eg, eh, ei, ej, ek, el int32
	var aE, h, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aF, f, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aG, Q, eK, eL int32
	var eM, eN, eO, aH, g, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, aI, R, e1, e2, e3, e4, e5, aJ, S, e6, e7, e8, e9, fa, aK int32
	var T, fb, fc, fd, fe, ff, aL, U, fg, fh, fi, fj, fk, aM, V, fl int32
	var fm, fn, fo, fp, aN, k, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var aO, t, fA, fB, fC, fD, fE, fF, fG, fH, aP, e, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, W, fX, fY, fZ int32
	var f0, f1, aR, z, f2, f3, f4, f5, f6, f7, f8, aS, aT, aU, Y, aV int32
	var Z, aW, aX, X int32
	var f9 int64
	aY = m.G0
	b = aY - 224
	m.G0 = b
	aa = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		X = aa
		goto b
	}
	A = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	ab = Fn4132(m, b+172, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	ac = Fn4132(m, b+168, b+176, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	ad = Fn4132(m, b+164, b+176, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	ae = Fn4132(m, b+160, b+176, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))) = ae
	if ae == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	af = Fn4132(m, b+156, b+176, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108]))) = af
	if af == 0 {
		goto a
	}
	G = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	ag = Fn4132(m, b+152, b+176, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112]))) = ag
	if ag == 0 {
		goto a
	}
	r = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	ah = Fn4132(m, b+148, b+176, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118]))) = ah
	if ah == 0 {
		goto a
	}
	C = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	ai = Fn4132(m, b+144, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122]))) = ai
	if ai == 0 {
		goto a
	}
	s = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	aj = Fn4132(m, b+140, b+176, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126]))) = aj
	if aj == 0 {
		goto a
	}
	D = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	ak = Fn4132(m, b+136, b+176, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[85])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	al = Fn4132(m, b+132, b+176, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	am = Fn4132(m, b+128, b+176, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	an = Fn4132(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	ao = Fn4132(m, b+120, b+176, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148]))) = ao
	if ao == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	ap = Fn4132(m, b+116, b+176, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153]))) = ap
	if ap == 0 {
		goto a
	}
	K = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	aq = Fn4132(m, b+112, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156]))) = aq
	if aq == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	ar = Fn4132(m, b+108, b+176, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))) = ar
	if ar == 0 {
		goto a
	}
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	as = Fn4132(m, b+104, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163]))) = as
	if as == 0 {
		goto a
	}
	w = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	at = Fn4132(m, b+100, b+176, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166]))) = at
	if at == 0 {
		goto a
	}
	n = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	au = Fn4132(m, b+96, b+176, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169]))) = au
	if au == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	av = Fn4132(m, b+92, b+176, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172]))) = av
	if av == 0 {
		goto a
	}
	N = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	de = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	aw = Fn4132(m, b+88, b+176, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175]))) = aw
	if aw == 0 {
		goto a
	}
	O = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92])))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	ax = Fn4132(m, b+84, b+176, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	ay = Fn4132(m, b+80, b+176, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181]))) = ay
	if ay == 0 {
		goto a
	}
	x = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	az = Fn4132(m, b+76, b+176, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184]))) = az
	if az == 0 {
		goto a
	}
	i = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	aA = Fn4132(m, b+72, b+176, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	aB = Fn4132(m, b+68, b+176, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198]))) = aB
	if aB == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	aC = Fn4132(m, b+64, b+176, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	aD = Fn4132(m, b+60, b+176, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	aE = Fn4132(m, b+56, b+176, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	aF = Fn4132(m, b+52, b+176, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213]))) = aF
	if aF == 0 {
		goto a
	}
	f = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	aG = Fn4132(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = aG
	if aG == 0 {
		goto a
	}
	Q = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	aH = Fn4132(m, b+44, b+176, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222]))) = aH
	if aH == 0 {
		goto a
	}
	g = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eS
	f9 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f9
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	aI = Fn4132(m, b+40, b+176, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = aI
	if aI == 0 {
		goto a
	}
	R = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[85])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[228])))
	aJ = Fn4132(m, b+36, b+176, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229]))) = aJ
	if aJ == 0 {
		goto a
	}
	S = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220])))
	fa = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[221])))
	aK = Fn4132(m, b+32, b+176, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[85])))
	fe = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[228])))
	aL = Fn4132(m, b+28, b+176, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[233]))) = aL
	if aL == 0 {
		goto a
	}
	U = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[85])))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[235])))
	aM = Fn4132(m, b+24, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236]))) = aM
	if aM == 0 {
		goto a
	}
	V = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[220])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[221])))
	aN = Fn4132(m, b+20, b+176, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	aO = Fn4132(m, b+16, b+176, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	fH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	aP = Fn4132(m, b+12, b+176, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	aQ = Fn4132(m, b+8, b+176, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	aR = Fn4132(m, b+4, b+176, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[252]))) = aR
	if aR == 0 {
		goto a
	}
	z = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257])))
	aS = Fn4132(m, b, b+176, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258]))) = aS
	if aS == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		X = 0
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	Y = 0
	if aU == Y {
		aX = Y
		goto c
	}
	X = Y
b:
	m.G0 = b + 224
	return X
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = aX
	goto b
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		X = aa
		goto b
	}
	Z = -1
	aW = aV + Z
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		X = Z
		goto b
	}
	aX = Z
	goto c
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, av, dC, aw, ax, a6, ay, a7, az, a8, aA, a9, dD, dE, ba int32
	var dF, bb, dG, bc, I, dH, aB, dI, aC, dJ, V, bd, aD, aE, be, aF int32
	var bf, aG, bg, dK, bh, dL, bi, J, dM, bj, bk, dN, dO, dP, C, aH int32
	var bl, g, aI, u, dQ, dR, dS, bm, bn, bo, W, aJ, dT, dU, dV, bp int32
	var bq, dW, dX, f, br, bs, bt, bu, bv, bw, bx, by, dY, dZ, bz, h int32
	var bA, aK, bB, bC, bD, X, bE, bF, d0, aL, d1, K, bG, bH, d2, d3 int32
	var d4, aM, aN, L, aO, c, bI, bJ, d5, d6, d7, d8, bK, bL, bM, x int32
	var bN, d9, bO, ea, bP, eb, ec, i, N, aP, l, bQ, ed, aQ, ee, O int32
	var bR, bS, ef, eg, eh, aR, aS, P, e, Y, bT, bU, ei, ej, ek, el int32
	var bV, bW, bX, y, bY, em, bZ, en, b0, eo, ep, n, Q, aT, j, r int32
	var b1, b2, b3, b4, aU, eq, aV, z, er, b5, aW, b6, aX, b7, es, D int32
	var s, t, et, b8, eu, b9, ev, ew, d, ca, ex, cb, ey, cc, ez, eA int32
	var E, eB, eC, R, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, aY, cv, cw, cx, Z, cy, cz, cA, cB, A int32
	var eD, eE, eF, cC, cD, cE, aa, aZ, eG, eH, eI, cF, cG, eJ, eK, k int32
	var cH, cI, cJ, cK, eL, eM, ab, cL, a0, cM, cN, cO, cP, cQ, cR, F int32
	var ac, ad, eN, eO, ae, cS, cT, cU, cV, cW, cX, a1, B, cY, af, cZ int32
	var c0, c1, c2, S, c3, c4, c5, G, c6, o, p, q, H, T, ag, a2 int32
	var ah, c7, c8, c9, da, ai, db, dc, aj, dd, de, df, eP, ak, a3, al int32
	var a4, dg, v, w, dh, di, am, dj, dk, an, dl, dm, ao, dn, do, ap int32
	var dp, dq, a5, aq, eQ, eR, eS, ar, dr, ds, as, dt, du, at, dv, dw int32
	var au, dx, dy, dz, U int32
	var dA, eT, eU int64
	_, _, _, _ = dM, dP, eO, eS
	dB = m.G0
	b = dB - 128
	m.G0 = b
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	av = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	eT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	dM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ao
	}
	bj = J + 4913
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 3 {
		goto aq
	}
	bk = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, J+102398, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dz = m.G1
	Fn4131(m, dz+31057, 340, dz+1148)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 21592
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aq+102398, b+32)
	a = m.M
	goto j
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if u != 0 {
		goto as
	}
	dQ = m.G1
	dR = m.G6
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+42410)
	a = m.M
	bv = aI
	bw = 341
at:
	bx = 0
	H = bv
	T = bx
	ag = bx
	a2 = bw
M:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if H == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == 0 {
		goto r
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	df = m.G1
	Fn4131(m, df+31057, a2, df+1148)
	a = m.M
	if T != 0 {
		goto au
	}
	v = 0
	w = ag
i:
	if w == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dh {
		goto s
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = di
	if di != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap == 0 {
		U = v
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dp {
		U = v
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dq
	if dq != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = v
	goto h
H:
	switch l2 + -3 {
	case 0:
		aD = 0
		goto N
	case 1:
		goto av
	default:
		goto an
	}
I:
	dD = m.G1
	dE = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, aw, dD+31122)
	a = m.M
	if dE < 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba != 0 {
		I = ba
		goto aw
	}
	dF = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bb {
		goto ax
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = bb + 1
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	I = bc
aw:
	if 2 < uint32(l2) {
		C = I
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if dH != 0 {
		goto ay
	}
	a5 = l2
	goto n
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	goto J
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	goto K
am:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto L
ay:
	aB = l2 + 1
	if aB == 3 {
		C = I
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dI == 0 {
		a5 = aB
		goto n
	}
	aC = l2 + 2
	if aC == 3 {
		C = I
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dJ == 0 {
		a5 = aC
		goto n
	}
	C = I
	goto c
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aD != 0 {
		C = aD
		goto c
	}
	dK = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bh {
		goto aG
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	C = bi
	goto c
av:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aD = V
	goto N
ao:
	bj = J + 5666
	goto ap
aq:
	bk = 3
	goto ar
O:
	if 1073741823 < a4 {
		v = ak
		w = al
		goto i
	}
	dg = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		v = ak
		w = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	v = ak
	w = al
	goto i
aI:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483644), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto w
	}
	aK = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		bC = aK
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB
aK:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if h == X {
		H = bz
		T = X
		ag = X
		a2 = bu
		goto M
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[262])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[263])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aL, d1)
	a = m.M
	if K == bE {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = K
aN:
	aO = 342
	c = Fn4211(m, aH, L)
	a = m.M
	if c == 0 {
		G = aO
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d5 = m.G23
	if c == d5 {
		goto Q
	}
	d6 = m.G24
	if c == d6 {
		goto Q
	}
	d7 = m.G5
	if c != d7 {
		goto aO
	}
Q:
	d8 = m.G23
	bM = base.B2i32(c == d8)
aP:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM == 0 {
		goto aQ
	}
	if 1073741823 < x {
		goto R
	}
	bN = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	d9 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[264])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bP == 0 {
		goto aR
	}
	eb = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	i = eb
aS:
	if i == 0 {
		G = aO
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	l = i
e:
	bQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[262])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[265])))
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aQ, ee)
	a = m.M
	if O == 0 {
		goto aU
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	P = O
aW:
	e = Fn4211(m, aH, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	Y = 343
	if e == 0 {
		G = Y
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ei = m.G23
	if e == ei {
		goto T
	}
	ej = m.G24
	if e == ej {
		goto T
	}
	ek = m.G5
	if e != ek {
		goto aX
	}
T:
	el = m.G23
	bX = base.B2i32(e == el)
aY:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if bX == 0 {
		goto aZ
	}
	if 1073741823 < y {
		goto U
	}
	bY = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	em = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[266])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b0 == 0 {
		goto a0
	}
	eo = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	n = eo
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		G = Y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	if Q == 1073741823 {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q == 0 {
		aT = n
		goto V
	}
	j = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	r = Fn4210(m, l, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r != 0 {
		goto a2
	}
	o = j
	p = 0
	q = Y
a:
	H = o
	T = h
	ag = p
	a2 = q
	goto M
as:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = b + 68
	bo = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[267])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[268])))
	if aJ != dT {
		goto a4
	}
	bp = 24
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(W+bp)))
	if bq == 0 {
		goto W
	}
	dW = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, bn, -2147483646, 0)
	a = m.M
	f = dW
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	bu = 341
	if f != 0 {
		goto aI
	}
	bv = bt
	bw = bu
	goto at
W:
	dX = m.Env.PyObject_VectorcallDict(m, W, bn, int32(-2147483646), int32(0))
	a = m.M
	f = dX
	goto a6
a4:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dU&8 == 0 {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bp = dV
	goto a5
d:
	c6 = 0
	o = c6
	p = c6
	q = G
	goto a
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Y
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bH, d3)
	a = m.M
	if d4 != 0 {
		goto a7
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	o = aM
	p = aM
	q = 342
	goto a
Y:
	aN = Fn4137(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if aN != 0 {
		L = aN
		goto aN
	}
	G = 342
	goto d
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aO:
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bL < bK {
		o = c
		p = bK
		q = aO
		goto a
	}
	bM = bL
	goto aP
Z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	l = aP
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if N == 1073741823 {
		l = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		l = i
		goto e
	}
	aP = i
	goto Z
aQ:
	if x < 1073741824 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	l = c
	goto e
aR:
	ec = m.Env.PyObject_GetAttr(m, g, bO)
	a = m.M
	i = ec
	goto aS
a8:
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if x == 1073741823 {
		l = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		aP = c
		goto Z
	}
	l = c
	goto e
aU:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aa
	}
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bS, eg)
	a = m.M
	if eh != 0 {
		goto a9
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	o = aR
	p = aR
	q = 343
	goto a
aa:
	aS = Fn4137(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	if aS != 0 {
		P = aS
		goto aW
	}
	G = 343
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aX:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aY
	}
	o = 0
	p = bV
	q = Y
	goto a
V:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = aT
	goto f
aZ:
	if 1073741823 < y {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		j = e
		goto f
	}
	aT = e
	goto V
a0:
	ep = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	n = ep
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto ab
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	aV = eq
ba:
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if z == 0 {
		goto bb
	}
	er = m.G5
	if z != er {
		goto bc
	}
bb:
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if b5 != 0 {
		aV = b5
		goto ba
	}
	aW = 0
	D = aW
	s = aW
	t = aW
bd:
	et = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[269])))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b9 == 0 {
		goto be
	}
	ev = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, g, b8)
	a = m.M
	d = ev
bf:
	if d == 0 {
		goto bg
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
bh:
	ex = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[83])))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cc == 0 {
		goto bi
	}
	ez = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	E = ez
bj:
	if E == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	R = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if R == cj {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if s == cm {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct <= 1073741823 {
		goto bl
	}
	v = h
	w = r
	goto i
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b6 + 1
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7 + 1
bn:
	es = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	D = z
	s = aX
	t = es
	goto bd
be:
	ew = m.Env.PyObject_GetAttr(m, g, b8)
	a = m.M
	d = ew
	goto bf
bl:
	c5 = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	ak = h
	a3 = h
	al = r
	a4 = c5
	goto O
b:
	cB = m.G1
	Fn4131(m, cB+31057, 345, cB+1148)
	a = m.M
	Fn4174(m, aU, b+116, b+124, b+120)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto bo
	}
	eD = m.G1
	eE = m.G6
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+42410)
	a = m.M
	B = 347
A:
	cY = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = D
	if af == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	S = 0
	if t == S {
		o = S
		p = r
		q = B
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		o = S
		p = r
		q = B
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		o = S
		p = r
		q = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = S
	p = r
	q = B
	goto a
ah:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto b
bg:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto b
	}
	cA = Z
	goto ah
bi:
	eA = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	E = eA
	goto bj
bk:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto b
	}
	aY = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = aY
bq:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx == 0 {
		cA = d
		goto ah
	}
	goto b
bp:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv
	goto bq
bo:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cD = b + 68
	cE = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[267])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[268])))
	if aZ != eG {
		goto bs
	}
	cF = 24
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(aa+cF)))
	if cG == 0 {
		goto ai
	}
	eJ = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, cD, -2147483646, 0)
	a = m.M
	k = eJ
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	cJ = 347
	if k == 0 {
		B = cJ
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ab = m.Env.PyObject_VectorcallMethod(m, eM, b+64, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto D
	}
	a0 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		cN = a0
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM
bw:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if ab == 0 {
		B = cJ
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	cR = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if eN == F {
		goto al
	}
	eO = m.Env.PyException_SetTraceback(m, ad, F)
	a = m.M
al:
	ae = *(*int32)(unsafe.Add(a, uint32(cR)+88))
	*(*int32)(unsafe.Add(a, uint32(cR)+88)) = ad
	if ae == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if ac == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	B = 348
	goto A
ai:
	eK = m.Env.PyObject_VectorcallDict(m, aa, cD, int32(-2147483646), int32(0))
	a = m.M
	k = eK
	goto bu
bs:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+85)))
	if eH&8 == 0 {
		goto ai
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	cF = eI
	goto bt
au:
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	ak = 0
	a3 = T
	al = ag
	a4 = eP
	goto O
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, eq, b, bv, bw, aU, aV, bx, aW, by, aX, bz, er, es, y, et int32
	var bA, eu, bB, am, bC, an, bD, ao, bE, ev, ap, bF, aq, bG, bH, ar int32
	var bI, aY, aZ, O, bJ, ew, bK, ex, bL, bM, bN, as, bO, at, a0, au int32
	var ey, av, bP, P, ez, bQ, bR, eA, eB, eC, bS, bT, aw, bU, bV, ax int32
	var bW, bX, bY, ay, Q, az, z, R, S, a1, bZ, eD, T, eE, a2, l int32
	var eF, b0, a3, b1, a4, b2, eG, n, o, p, b3, eH, a5, eI, U, b4 int32
	var b5, eJ, eK, eL, b6, b7, eM, eN, eO, a6, eP, b8, eQ, b9, eR, ca int32
	var eS, eT, eU, eV, cb, eW, A, eX, cc, eY, cd, eZ, ce, cf, cg, ch int32
	var ci, cj, ck, c, cl, cm, e0, a7, e1, V, cn, co, e2, e3, e4, cp int32
	var a8, q, e5, cq, e6, cr, e7, e8, i, aA, cs, ct, cu, cv, e9, fa int32
	var aB, a9, cw, cx, cy, cz, W, cA, cB, cC, fb, aC, cD, cE, ba, cF int32
	var cG, f, cH, fc, fd, cI, cJ, aD, cK, fe, cL, bb, cM, cN, X, ff int32
	var fg, fh, fi, bc, cO, cP, fj, fk, fl, aE, cQ, bd, cR, cS, cT, be int32
	var Y, Z, cU, g, cV, cW, cX, cY, cZ, c0, c1, bf, fm, bg, r, aa int32
	var c2, c3, c4, bh, fn, c5, fo, fp, c6, c7, c8, c9, da, fq, fr, fs int32
	var db, dc, dd, de, df, dg, ab, e, d, bi, dh, ft, bj, fu, ac, di int32
	var dj, fv, fw, fx, dk, h, dl, dm, fy, fz, dn, do, dp, fA, bk, dq int32
	var fB, fC, fD, aF, bl, dr, ds, dt, du, ad, dv, dw, dx, fE, aG, dy int32
	var dz, bm, dA, dB, dC, dD, j, dE, dF, dG, dH, fF, bn, fG, ae, dI int32
	var dJ, fH, fI, fJ, dK, bo, s, dL, bp, fK, fL, B, dM, dN, fM, fN int32
	var fO, C, af, dO, dP, bq, br, dQ, dR, k, aH, t, aI, u, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, ag, d1, d2, bs, bt, d3, d4, D, E int32
	var F, G, H, I, J, K, L, aJ, d5, d6, ah, v, ai, aj, aK, aL int32
	var d7, d8, aM, d9, ea, eb, ec, ed, bu, aN, aO, aP, aQ, ee, ef, N int32
	var w, x, eg, eh, ei, ej, aR, ek, el, aS, em, en, aT, eo, ep, ak int32
	var fP, fQ int64
	_, _, _, _, _ = ez, eC, fi, fl, fs
	al = 0
	eq = m.G0
	b = eq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fQ
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == al {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU <= -1 {
		goto a
	}
	if aU == 0 {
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
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 30587
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21592
	ez = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto an
	}
	bQ = P + 4913
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	if l2 < 0 {
		goto ap
	}
	bR = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, P+102398, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	bY = m.G1
	Fn4841(m, bY+30580, 672, bY+890)
	a = m.M
	ak = 0
f:
	m.G0 = b + 128
	return ak
j:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ + 1
ar:
	eD = m.G5
	if z != eD {
		c = z
		goto b
	}
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	a2 = eE
as:
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	if l == 0 {
		goto at
	}
	eF = m.G5
	if l != eF {
		goto au
	}
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if b0 != 0 {
		a2 = b0
		goto as
	}
	a3 = 0
	n = a3
	o = a3
	p = a3
av:
	b3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[272])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[273])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if U == 0 {
		goto aw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		A = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	A = U
E:
	eX = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < cc {
		goto F
	}
	eY = m.G5
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = cd
	if cd != 0 {
		goto F
	}
	eZ = m.G5
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
F:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	if n == ce {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		c = A
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		c = A
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		c = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = A
b:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[272])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[274])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a7, e1)
	a = m.M
	if V == cl {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cn + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	q = V
az:
	e5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[275])))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cr == 0 {
		goto aA
	}
	e7 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, q, cq)
	a = m.M
	i = e7
aB:
	aA = 678
	if i != 0 {
		goto aC
	}
	cs = 0
	D = cs
	E = c
	F = cs
	G = aA
c:
	H = D
	I = E
	J = 0
	K = F
	L = G
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	ah = J
	v = H
	ai = I
	aj = K
	aK = L
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ed = m.G1
	Fn4841(m, ed+30580, aK, ed+890)
	a = m.M
	bu = 0
	if ah == bu {
		N = ai
		w = bu
		x = aj
		goto r
	}
	aN = ah
	aO = ai
	aP = bu
	aQ = aj
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	N = aO
	w = aP
	x = aQ
r:
	if x == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		ak = w
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eo {
		ak = w
		goto f
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ep
	if ep != 0 {
		ak = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = w
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	z = ay
	R = Q
	S = az
	goto j
aE:
	if y == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
A:
	switch l2 {
	case 0:
		goto aF
	case 1:
		aY = al
		aZ = 0
		goto H
	case 2:
		bH = al
		goto I
	case 3:
		goto aG
	default:
		goto am
	}
B:
	er = m.G1
	es = Fn4920(m, l3, l1+l2<<2, b+96, b+80, l2, aU, er+30587)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if es < 0 {
		goto aE
	}
	if y != 0 {
		am = y
		goto aH
	}
	et = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bA {
		goto aI
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = bA + 1
aI:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	am = bB
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		ao = bC
		goto aJ
	}
	an = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = an
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		z = am
		R = bE
		S = ao
		goto j
	}
	ev = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[276])))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bF {
		ay = am
		Q = ap
		az = ao
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + 1
	ay = am
	Q = ap
	az = ao
	goto g
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto C
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto D
J:
	if a0 != 0 {
		z = at
		R = a0
		S = au
		goto j
	}
	ey = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[276])))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		ay = at
		Q = av
		az = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
	ay = at
	Q = av
	az = au
	goto g
K:
	as = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = bM
	a0 = bN
	au = as
	goto J
aF:
	ew = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bK {
		goto aP
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bK + 1
aP:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = bL
	bN = 0
	goto K
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if aZ == 0 {
		bM = O
		bN = aY
		goto K
	}
	at = O
	a0 = aY
	au = aZ
	goto J
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aY = bH
	aZ = ar
	goto H
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bH = aq
	goto I
an:
	bQ = P + 5666
	goto ao
ap:
	bR = 0
	goto aq
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b1 + 1
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aU:
	eG = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = a4
	o = l
	p = eG
	goto av
aw:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aV
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b6 = Fn4865(m, a5)
	a = m.M
	if b6 != 0 {
		A = b6
		goto E
	}
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	eM = m.G18
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = Fn4840(m, T, eN)
	a = m.M
	if eO != 0 {
		goto aX
	}
	cb = 675
aY:
	Fn4843(m, T, n, o, p)
	a = m.M
	eW = m.G5
	D = b7
	E = eW
	F = 0
	G = cb
	goto c
aX:
	a6 = m.G1
	Fn4841(m, a6+30580, 675, a6+890)
	a = m.M
	Fn4842(m, T, b+124, b+120, b+116)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[277])))
	b8 = Fn4844(m, eP)
	a = m.M
	if b8 == 0 {
		cb = 677
		goto aY
	}
	eQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < b9 {
		goto L
	}
	eR = m.G5
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ca
	if ca != 0 {
		goto L
	}
	eS = m.G5
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
L:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4827(m, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4827(m, eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4827(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn4843(m, T, n, o, p)
	a = m.M
	c = b8
	goto b
M:
	D = d4
	E = c
	F = 0
	G = aA
	goto c
N:
	D = r
	E = c
	F = d3
	G = 678
	goto c
e:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	dh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[272])))
	bj = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[278])))
	fu = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bj, fu)
	a = m.M
	if ac == bi {
		goto aZ
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		h = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = di + 1
	h = ac
O:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dl + 1
a0:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dn = m.Env.PyObject_VectorcallMethod(m, fz, b+96, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		bk = dn
		goto a1
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = fA
a1:
	dq = 679
	if bk != 0 {
		goto a3
	}
	H = h
	I = c
	J = e
	K = d
	L = dq
	goto d
P:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ab = de
	e = df
	d = dg
	goto e
a4:
	db = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	dc = b + 116
	if db != 0 {
		ab = dc
		e = Y
		d = Z
		goto e
	}
	dd = f
	de = dc
	df = Y
	dg = Z
	goto P
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto Q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	r = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r == bf {
		c2 = bf
		goto a6
	}
	aa = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto a7
	}
	c2 = 1
a6:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	fn = Fn4944(m)
	a = m.M
	if fn == bh {
		goto a8
	}
	ah = bh
	v = r
	ai = c
	aj = 0
	aK = cV
	goto n
S:
	cZ = 0
	ah = cX
	v = cZ
	ai = c
	aj = cZ
	aK = cY
	goto n
T:
	cX = 0
	cY = cW
	goto S
ax:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto U
	}
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, co, e3)
	a = m.M
	if e4 != 0 {
		goto a9
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cX = cp
	cY = 678
	goto S
U:
	a8 = Fn4865(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	if a8 != 0 {
		q = a8
		goto az
	}
	cW = 678
	goto T
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aA:
	e8 = m.Env.PyObject_GetAttr(m, q, cq)
	a = m.M
	i = e8
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fa = m.G28
	if e9 == fa {
		goto ba
	}
	W = i
	cA = b + 96 | 4
	cB = cv
	cC = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	fb = Fn4847(m, W, cA, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f == 0 {
		d4 = ba
		goto M
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G29
	if cH == fc {
		goto bc
	}
	fd = m.G12
	if cH != fd {
		goto bd
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		X = cI
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		cL = cJ
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK + 1
	fe = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = fe
be:
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cM <= 1073741823 {
		cS = cM
		cT = aD
		be = bb
		goto Y
	}
	Y = aD
	Z = bb
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU <= 1073741823 {
		goto a4
	}
	ab = b + 116
	e = Y
	d = Z
	goto e
ba:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cx + 1
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	W = a9
	cA = b + 96
	cB = aB
	cC = 4
	goto bb
bd:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	cV = 678
	if g != 0 {
		goto a5
	}
	cW = cV
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
	Y = cT
	Z = be
	goto Z
bh:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ + 1
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cR {
		Y = aE
		Z = bd
		goto Z
	}
	cS = cR
	cT = aE
	be = bd
	goto Y
X:
	if X < 3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ff = m.G1
	fg = m.G35
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+102482, b+32)
	a = m.M
	D = ba
	E = c
	F = 0
	G = aA
	goto c
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bh
	}
	X = cN
	goto X
bj:
	bc = 0
	if X < bc {
		d4 = bc
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	cO = m.G1
	if X == 1 {
		goto bk
	}
	cP = 21592
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fj = m.G35
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, cO+44210, b+48)
	a = m.M
	D = bc
	E = c
	F = 0
	G = aA
	goto c
bk:
	cP = 102944
	goto bl
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c9 = m.G1
	if r != 0 {
		goto bm
	}
	da = 21592
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9 + da
	fq = m.G35
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, c9+44210, b+64)
	a = m.M
	d3 = 0
	goto N
a7:
	c5 = 0
	fo = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fp = Fn4943(m, fo, 2)
	a = m.M
	if fp < c5 {
		d3 = c5
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c6 <= 1073741823) {
		ab = b + 124
		e = r
		d = aa
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	c8 = b + 124
	if c7 == 0 {
		dd = g
		de = c8
		df = r
		dg = aa
		goto P
	}
	ab = c8
	e = r
	d = aa
	goto e
bm:
	da = 102944
	goto bn
ab:
	H = 0
	I = c
	J = e
	K = d
	L = 679
	goto d
aZ:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bo
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, dj, fw)
	a = m.M
	if fx == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dk = Fn4865(m, bj)
	a = m.M
	if dk == 0 {
		goto ab
	}
	h = dk
	goto O
a3:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G28
	if fB == fC {
		goto bp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ad = h
	dv = fD
	dw = b + 96 | 4
	dx = -2147483644
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	fE = Fn4847(m, ad, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fE
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j != 0 {
		goto br
	}
	H = 0
	I = c
	J = e
	K = d
	L = dq
	goto d
bp:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto ae
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	ad = bl
	dv = aF
	dw = b + 96
	dx = 5
	goto bq
br:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto af
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	dH = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[272])))
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[278])))
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bn, fG)
	a = m.M
	if ae == dG {
		goto bu
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	s = ae
bw:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bx:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	B = m.Env.PyObject_VectorcallMethod(m, fL, b+96, int32(-2147483647), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if B != 0 {
		goto by
	}
	H = bp
	I = c
	J = j
	K = d
	L = 680
	goto d
x:
	ah = j
	v = bs
	ai = c
	aj = d
	aK = bt
	goto n
bu:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ah
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dJ, fI)
	a = m.M
	if fJ != 0 {
		goto bz
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	bs = dK
	bt = 680
	goto x
ah:
	bo = Fn4865(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo != 0 {
		s = bo
		goto bw
	}
	bs = 0
	bt = 680
	goto x
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
by:
	fM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fN = m.G28
	if fM == fN {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	k = 0
	aH = b + 96 | 4
	t = fO
	aI = -2147483644
y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	u = Fn4847(m, t, aH, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if k == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dU {
		goto ai
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dV
	if dV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if u != 0 {
		goto bB
	}
	bs = dW
	bt = 680
	goto x
bA:
	C = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dO + 1
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	bq = 5
	br = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = af
	aH = br
	t = C
	aI = bq
	goto y
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	ag = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		H = 0
		I = c
		J = j
		K = u
		L = 681
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aN = j
	aO = c
	aP = ag
	aQ = u
	goto aD
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ec, b, bj, ed, Z, bk, aC, bl, aD, bm, ee, ef, aE, bn, aF, bo int32
	var aa, eg, eh, ei, ej, ek, bp, aG, aH, bq, el, br, bs, aI, A, B int32
	var em, en, eo, ep, bt, eq, c, v, bu, bv, er, es, K, bw, bx, by int32
	var bz, bA, bB, et, eu, L, bC, bD, bE, bF, ev, bG, ew, bH, ex, ey int32
	var n, ez, eA, eB, eC, bI, bJ, bK, bL, bM, bN, eD, eE, eF, eG, N int32
	var bO, bP, bQ, i, eH, aJ, y, eI, bR, aK, bS, aL, bT, eJ, ab, j int32
	var k, eK, bU, eL, bV, eM, eN, o, bW, eO, eP, O, bX, aM, bY, bZ int32
	var b0, b1, ac, b2, b3, b4, b5, b6, b7, w, aN, b8, C, b9, D, ca int32
	var s, d, cb, eQ, aO, eR, P, cc, cd, eS, eT, eU, ce, f, eV, eW int32
	var eX, eY, cf, eZ, cg, aP, ch, aQ, aR, ci, cj, aS, ck, e0, Q, cl int32
	var aT, aU, cm, e1, cn, aV, E, e2, e3, e4, ad, aW, co, aX, cp, e5 int32
	var cq, aY, cr, e6, cs, R, aZ, e7, ae, ct, cu, e8, e9, af, cv, cw int32
	var cx, cy, cz, cA, cB, a0, cC, fa, cD, fb, fc, fd, fe, cE, cF, F int32
	var ag, ah, ff, fg, ai, cG, cH, cI, cJ, cK, cL, a1, x, cM, cN, G int32
	var cO, H, cP, t, e, cQ, fh, a2, fi, S, cR, cS, fj, fk, fl, cT int32
	var g, fm, fn, fo, fp, cU, fq, cV, a3, cW, a4, a5, cX, cY, a6, cZ int32
	var fr, T, c0, a7, a8, c1, fs, c2, a9, I, ft, fu, fv, aj, ba, c3 int32
	var bb, c4, fw, c5, bc, c6, fx, c7, U, bd, fy, ak, c8, c9, fz, fA int32
	var al, da, db, dc, dd, de, df, be, dg, h, dh, fB, di, fC, dj, fD int32
	var fE, u, am, dk, fF, bf, fG, V, dl, dm, fH, fI, fJ, dn, z, do int32
	var dp, dq, dr, ds, fK, dt, fL, bg, du, dv, bh, dw, dx, dy, bi, dz int32
	var dA, dB, dC, an, dD, dE, dF, dG, fM, dH, fN, dI, fO, fP, fQ, fR int32
	var fS, ao, dJ, dK, ap, aq, ar, as, J, dL, dM, fT, fU, fV, fW, fX int32
	var fY, p, dN, at, dO, dP, dQ, dR, dS, dT, q, au, dU, dV, dW, dX int32
	var r, av, dY, dZ, W, aw, d0, d1, d2, l, ax, d3, d4, ay, d5, d6 int32
	var X, az, fZ, f0, f1, aA, d7, d8, aB, d9, ea, eb, Y int32
	var f2 int64
	_, _, _, _, _ = ei, e9, fg, fA, f1
	ec = m.G0
	b = ec - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bj = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	f2 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f2
	if l3 == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto l
	}
	if Z == 0 {
		goto R
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto S
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 35338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aa+102398, b)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d9 {
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ea
	if ea != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	eb = m.G1
	Fn4841(m, eb+35322, 725, eb+890)
	a = m.M
	Y = 0
n:
	m.G0 = b + 128
	return Y
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 35338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 21592
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, az+102398, b+32)
	a = m.M
	goto l
ay:
	X = A + 2
	goto e
az:
	X = A + 3
	goto e
o:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
aA:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if K != 0 {
		goto aB
	}
	q = 733
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		r = q
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		r = q
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		r = q
		goto d
	}
	dW = q
	dX = au
aC:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	r = dW
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		W = r
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		W = r
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		W = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	W = r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	d2 = m.G1
	Fn4841(m, d2+35322, W, d2+890)
	a = m.M
	l = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d3 {
		goto s
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d4
	if d4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		Y = l
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d5 {
		Y = l
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d6
	if d6 != 0 {
		Y = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Y = l
	goto n
U:
	bp = (2 - l2) & 3
	if bp == 0 {
		aI = l2
		goto aD
	}
	aG = l2
	aH = b + 80 + l2<<2
	bq = bp
aE:
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if el == 0 {
		X = aG
		goto e
	}
	br = aG + 1
	bs = bq + -1
	if bs != 0 {
		aG = br
		aH = aH + 4
		bq = bs
		goto aE
	}
	aI = br
aD:
	if uint32(l2+1) < 3 {
		goto o
	}
	A = aI
	B = b + 80 + aI<<2
aF:
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if em == 0 {
		X = A
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if en != 0 {
		goto aG
	}
	X = A + 1
	goto e
av:
	ej = m.G1
	ek = Fn4920(m, l3, bk, b+64, b+80, l2, Z, ej+35338)
	a = m.M
	if ek < 0 {
		goto l
	}
	goto U
R:
	if l2 != 2 {
		goto ax
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	goto o
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	ee = m.G1
	ef = Fn4920(m, l3, bk, b+64, b+80, l2, Z, ee+35338)
	a = m.M
	if ef < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto U
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto S
aG:
	eo = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eo == 0 {
		goto ay
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ep == 0 {
		goto az
	}
	bt = A + 4
	if bt != 2 {
		A = bt
		B = B + 16
		goto aF
	}
	goto o
aB:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aL:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if L == 0 {
		q = 734
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[284])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bH == 0 {
		goto aM
	}
	ex = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = ex
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto aO
	}
	r = 735
	goto d
aM:
	ey = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = ey
	goto aN
aO:
	ez = m.G23
	if n == ez {
		goto Y
	}
	eA = m.G24
	if n == eA {
		goto Y
	}
	eB = m.G5
	if n != eB {
		goto aP
	}
Y:
	eC = m.G23
	bJ = base.B2i32(n == eC)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto Z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	if bJ == bM {
		goto aR
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	eF = m.G55
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	N = Fn4847(m, eG, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	if N != 0 {
		goto aS
	}
	W = 736
	goto p
aP:
	bI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto aQ
	}
	q = 735
	goto c
aR:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aJ = eH
aT:
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto aU
	}
	eI = m.G5
	if y != eI {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bR != 0 {
		aJ = bR
		goto aT
	}
	aK = 0
	ab = aK
	j = aK
	k = aK
aW:
	eK = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[286])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bV == 0 {
		goto aX
	}
	eM = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	o = eM
aY:
	if o == 0 {
		goto aa
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	O = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto t
	}
	aM = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bZ = aM
a1:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if O == 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ab
	if ac == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		l = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		l = O
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		l = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = O
	goto a
aS:
	Fn4940(m, N, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(bO <= 1073741823) {
		r = 736
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	bQ = 736
	if bP == 0 {
		dW = bQ
		dX = N
		goto aC
	}
	r = bQ
	goto d
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bS + 1
a2:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bT + 1
a3:
	eJ = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ab = y
	j = aL
	k = eJ
	goto aW
aX:
	eN = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	o = eN
	goto aY
aa:
	w = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto a4
	}
	b8 = 0
	s = b8
	d = b8
w:
	cb = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[272])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[288])))
	eR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aO, eR)
	a = m.M
	if P == 0 {
		goto a5
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		f = P
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cc + 1
	f = P
ab:
	if d == f {
		ae = 1
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto y
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eX&64 == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+84))
	if -1 < cf {
		goto ac
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eZ&64 == 0 {
		goto ac
	}
	cg = 1
	if d == f {
		Q = cg
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aP == 0 {
		goto a6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if 1 <= ch {
		goto a7
	}
	cl = 0
a8:
	ae = cl
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if w == 0 {
		goto ae
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if e8 == s {
		goto ae
	}
	e9 = m.Env.PyException_SetTraceback(m, w, s)
	a = m.M
ae:
	af = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = w
	if af == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto B
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	if ae == cB {
		goto a9
	}
	a0 = m.G1
	Fn4841(m, a0+35322, 738, a0+890)
	a = m.M
	Fn4842(m, i, b+120, b+116, b+124)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[284])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cD == 0 {
		goto ba
	}
	fb = m.G23
	fc = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, fb)
	a = m.M
	cE = fc
bb:
	if 0 <= cE {
		goto bc
	}
	p = 740
b:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ab
	if at == 0 {
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = p
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		q = p
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = p
	goto c
a0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY
	goto a1
a4:
	C = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
bd:
	D = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		s = 0
		d = C
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		s = D
		d = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ca + 1
	s = D
	d = C
	goto w
a5:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto af
	}
	eS = m.G17
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU != 0 {
		goto be
	}
	p = 739
	goto b
af:
	ce = Fn4865(m, aO)
	a = m.M
	if ce != 0 {
		f = ce
		goto ab
	}
	p = 739
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
y:
	e7 = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ae = e7
	goto x
ac:
	if cf&67108864 == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aT {
		goto bf
	}
	aZ = 0
ag:
	ae = aZ
	goto x
f:
	cl = Q
	goto a8
a6:
	aS = d
bg:
	if aS == 0 {
		goto bh
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if ck != f {
		aS = ck
		goto bg
	}
	Q = cg
	goto f
a7:
	aQ = aP + 16
	aR = ch + -1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = base.B2i32(ci == f)
	if ci == f {
		Q = cj
		goto f
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto bi
	}
	Q = cj
	goto f
bh:
	e0 = m.G20
	Q = base.B2i32(f == e0)
	goto f
bf:
	aU = f + 16
	cm = aT
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d == e1 {
		goto bk
	}
	cn = cm + -1
	if cn != 0 {
		aU = aU + 4
		cm = cn
		goto bj
	}
	aV = 0
bl:
	E = *(*int32)(unsafe.Add(a, uint32(f+16+aV<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < e3 {
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if e4&64 == 0 {
		goto g
	}
	ad = 1
	if d == E {
		R = ad
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aW == 0 {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if co < 1 {
		goto g
	}
	aX = aW + 16
	cp = co
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e5 == E {
		R = ad
		goto h
	}
	cq = cp + -1
	if cq == 0 {
		goto g
	}
	aX = aX + 4
	cp = cq
	goto bn
bk:
	aZ = 1
	goto ag
h:
	aZ = R
	goto ag
bo:
	R = 0
	goto h
g:
	cs = aV + 1
	if cs != aT {
		aV = cs
		goto bl
	}
	goto bo
bm:
	aY = d
bp:
	if aY == 0 {
		goto bq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cr != E {
		aY = cr
		goto bp
	}
	R = ad
	goto h
bq:
	e6 = m.G20
	if E == e6 {
		R = ad
		goto h
	}
	goto g
a9:
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x != 0 {
		goto br
	}
	cN = 0
	t = cN
	e = cN
E:
	cQ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[272])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[289])))
	fi = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a2, fi)
	a = m.M
	if S == 0 {
		goto bs
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		g = S
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cR + 1
	g = S
ah:
	if e == g {
		ak = 1
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto G
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fo&64 == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+84))
	if -1 < cU {
		goto ai
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fq&64 == 0 {
		goto ai
	}
	cV = 1
	if e == g {
		T = cV
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto bt
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cW {
		goto bu
	}
	c0 = 0
bv:
	ak = c0
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if x == 0 {
		goto ak
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if fz == t {
		goto ak
	}
	fA = m.Env.PyException_SetTraceback(m, x, t)
	a = m.M
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = x
	if al == 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto I
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if t == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if ak != 0 {
		goto bw
	}
	p = 738
	goto b
ba:
	fd = m.G23
	fe = m.Env.PyObject_SetAttr(m, c, cC, fd)
	a = m.M
	cE = fe
	goto bb
bc:
	cF = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ff == F {
		goto al
	}
	fg = m.Env.PyException_SetTraceback(m, ah, F)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(cF)+88))
	*(*int32)(unsafe.Add(a, uint32(cF)+88)) = ah
	if ai == 0 {
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto K
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ag == 0 {
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto L
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	p = 741
	goto b
br:
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + 1
bx:
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		t = 0
		e = G
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		t = H
		e = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cP + 1
	t = H
	e = G
	goto E
bs:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto am
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto by
	}
	p = 742
	goto b
am:
	cT = Fn4865(m, a2)
	a = m.M
	if cT != 0 {
		g = cT
		goto ah
	}
	p = 742
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
G:
	fy = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ak = fy
	goto F
ai:
	if cU&67108864 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a7 {
		goto bz
	}
	bd = 0
an:
	ak = bd
	goto F
i:
	c0 = T
	goto bv
bt:
	a6 = e
bA:
	if a6 == 0 {
		goto bB
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cZ != g {
		a6 = cZ
		goto bA
	}
	T = cV
	goto i
bu:
	a4 = a3 + 16
	a5 = cW + -1
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(a4)))
	cY = base.B2i32(cX == g)
	if cX == g {
		T = cY
		goto i
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bC
	}
	T = cY
	goto i
bB:
	fr = m.G20
	T = base.B2i32(g == fr)
	goto i
bz:
	a8 = g + 16
	c1 = a7
bD:
	fs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e == fs {
		goto bE
	}
	c2 = c1 + -1
	if c2 != 0 {
		a8 = a8 + 4
		c1 = c2
		goto bD
	}
	a9 = 0
bF:
	I = *(*int32)(unsafe.Add(a, uint32(g+16+a9<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if -1 < fu {
		goto j
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if fv&64 == 0 {
		goto j
	}
	aj = 1
	if e == I {
		U = aj
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ba == 0 {
		goto bG
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if c3 < 1 {
		goto j
	}
	bb = ba + 16
	c4 = c3
bH:
	fw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fw == I {
		U = aj
		goto k
	}
	c5 = c4 + -1
	if c5 == 0 {
		goto j
	}
	bb = bb + 4
	c4 = c5
	goto bH
bE:
	bd = 1
	goto an
k:
	bd = U
	goto an
bI:
	U = 0
	goto k
j:
	c7 = a9 + 1
	if c7 != a7 {
		a9 = c7
		goto bF
	}
	goto bI
bG:
	bc = e
bJ:
	if bc == 0 {
		goto bK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if c6 != I {
		bc = c6
		goto bJ
	}
	U = aj
	goto k
bK:
	fx = m.G20
	if I == fx {
		U = aj
		goto k
	}
	goto j
bw:
	dg = m.G1
	Fn4841(m, dg+35322, 738, dg+890)
	a = m.M
	Fn4842(m, i, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dh + 1
bL:
	fB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[290])))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if dj == 0 {
		goto bM
	}
	fD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	u = fD
bN:
	am = 743
	if u != 0 {
		goto bO
	}
	dJ = am
	dK = 0
bP:
	ap = dJ
	aq = dK
	ar = 0
N:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	Fn4827(m, aq)
	a = m.M
	Fn4827(m, ar)
	a = m.M
	Fn4954(m, as, b+100, b+96, b+92)
	a = m.M
	Fn4842(m, as, b+112, b+108, b+104)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4843(m, as, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4918(m, as, fW, fX, fY)
	a = m.M
	p = ap
	goto b
bM:
	fE = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	u = fE
	goto bN
bO:
	dk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[272])))
	bf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[291])))
	fG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bf, fG)
	a = m.M
	if V == 0 {
		goto bQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		z = V
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dl + 1
	z = V
ap:
	do = m.Env.PySequence_Contains(m, z, u)
	a = m.M
	if do < 0 {
		ap = am
		aq = z
		ar = u
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto aq
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	if do != 1 {
		goto bR
	}
	fK = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < dt {
		goto bS
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = dt + 1
bS:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	du = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
at:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	bi = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		dA = bi
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz
bT:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ab
	if an == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	fM = m.G5
	if k == 0 {
		l = fM
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	fN = m.G5
	if 1073741823 < dH {
		l = fN
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	fO = m.G5
	if dI != 0 {
		l = fO
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fP = m.G5
	l = fP
	goto a
bQ:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto au
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dm, fI)
	a = m.M
	if fJ != 0 {
		goto bU
	}
	ap = am
	aq = 0
	ar = u
	goto N
au:
	dn = Fn4865(m, bf)
	a = m.M
	if dn != 0 {
		z = dn
		goto ap
	}
	ap = am
	aq = 0
	ar = u
	goto N
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bR:
	fQ = m.Env.PyThreadState_Get(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4918(m, fQ, fR, h, fS)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	dJ = 745
	dK = ao
	goto bP
}
func Fn7708(m *base.Module) int32 {
	a := m.M
	var aO, b, T, c, K, aP, aQ, aR, aS, U, v, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, V, y, a1, a2, a3, a4, a5, a6, a7, W, z, a8, a9 int32
	var ba, bb, bc, X, o, bd, be, bf, bg, bh, bi, Y, bj, bk, bl, bm int32
	var Z, L, bn, bo, bp, bq, br, aa, d, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ab, bK, bL, bM, bN int32
	var ac, ad, P, bO, bP, bQ, bR, ae, w, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, af, s, b0, b1, b2, b3, b4, b5, b6, b7, ag, l, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ah, g, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, ai, A, cv, cw, cx, cy, cz, cA, aj, B int32
	var cB, cC, cD, cE, cF, cG, ak, C, cH, cI, cJ, cK, cL, cM, al, D int32
	var cN, cO, cP, cQ, cR, cS, am, p, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, an, E, c3, c4, c5, c6, c7, c8, ao, h, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, ap, N, dl, dm, dn, do, dp, aq int32
	var e, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var ar, n, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, as, F int32
	var at, dR, dS, dT, dU, au, q, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, av, G, d5, d6, d7, d8, d9, ea, aw, t, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ax, r, ek, el, em, en, eo, ep, eq, er, es, et int32
	var ay, H, eu, ev, ew, ex, ey, ez, az, I, eA, eB, eC, eD, eE, eF int32
	var aA, x, eG, eH, eI, eJ, eK, eL, eM, eN, aB, i, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, aC, u, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, aD, J, e9, fa, fb, fc, fd, fe, aE, f, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, Q, fq, fr, fs, ft, aF, j, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, aG, k, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, aH, fP, fQ, fR, fS, aI, aJ, aK, R, aL int32
	var S, aM, aN, O int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	aO = m.G0
	b = aO - 240
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		O = T
		goto b
	}
	K = m.G1
	fT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[294])))
	aR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	U = Fn7742(m, b+140, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[297]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[294])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[303])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[304])))
	V = Fn7742(m, b+136, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[305]))) = V
	if V == 0 {
		goto a
	}
	y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[294])))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[307])))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[308])))
	W = Fn7742(m, b+132, b+144, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[309]))) = W
	if W == 0 {
		goto a
	}
	z = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[294])))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312])))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[313])))
	X = Fn7742(m, b+128, b+144, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[314]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304])))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Z = Fn7742(m, b+124, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[319]))) = Z
	if Z == 0 {
		goto a
	}
	L = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[294])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[317])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[322])))
	aa = Fn7742(m, b+120, b+144, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[323]))) = aa
	if aa == 0 {
		goto a
	}
	d = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bw
	fV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = by
	fW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_rotl(fW, int64(32))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	ac = Fn7742(m, b+116, b+144, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340]))) = ac
	if ac == 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	P = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[294])))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[338])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[342])))
	ae = Fn7742(m, b+112, b+144, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[343]))) = ae
	if ae == ad {
		goto a
	}
	w = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[294])))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[346])))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[347])))
	af = Fn7742(m, b+108, b+144, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[348]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fX
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[351])))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[352])))
	ag = Fn7742(m, b+104, b+144, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[353]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fY
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	ah = Fn7742(m, b+100, b+144, ch, cg, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358]))) = ah
	if ah == 0 {
		goto a
	}
	g = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fZ
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cn
	f0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = f0
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	ai = Fn7742(m, b+96, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365]))) = ai
	if ai == 0 {
		goto a
	}
	A = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[294])))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[368])))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[369])))
	aj = Fn7742(m, b+92, b+144, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[370]))) = aj
	if aj == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[294])))
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[368])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[372])))
	ak = Fn7742(m, b+88, b+144, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[373]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[294])))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[368])))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[375])))
	al = Fn7742(m, b+84, b+144, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[376]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[378])))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[379])))
	am = Fn7742(m, b+80, b+144, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[380]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[294])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[386])))
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[387])))
	an = Fn7742(m, b+76, b+144, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[294])))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[390])))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[391])))
	ao = Fn7742(m, b+72, b+144, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[392]))) = ao
	if ao == 0 {
		goto a
	}
	h = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	db = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	f1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = f1
	dc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	f2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = f2
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = de
	df = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	ap = Fn7742(m, b+68, b+144, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403]))) = ap
	if ap == 0 {
		goto a
	}
	N = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[294])))
	do = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	dp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[405])))
	aq = Fn7742(m, b+64, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[406]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	f3 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = f3
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	ar = Fn7742(m, b+60, b+144, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421]))) = ar
	if ar == 0 {
		goto a
	}
	n = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[422])))
	dP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[423])))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	as = Fn7742(m, b+56, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[425]))) = as
	if as == 0 {
		goto a
	}
	F = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[427])))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[428])))
	au = Fn7742(m, b+52, b+144, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[429]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[386])))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[431])))
	av = Fn7742(m, b+48, b+144, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[432]))) = av
	if av == 0 {
		goto a
	}
	G = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294])))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[390])))
	ea = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[434])))
	aw = Fn7742(m, b+44, b+144, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[435]))) = aw
	if aw == 0 {
		goto a
	}
	t = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[386])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[438])))
	ax = Fn7742(m, b+40, b+144, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[439]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	em = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[294])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[386])))
	et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[441])))
	ay = Fn7742(m, b+36, b+144, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[442]))) = ay
	if ay == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[294])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[386])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[444])))
	az = Fn7742(m, b+32, b+144, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[445]))) = az
	if az == 0 {
		goto a
	}
	I = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[294])))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[386])))
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[448])))
	aA = Fn7742(m, b+28, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[449]))) = aA
	if aA == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[294])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[452])))
	eN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[453])))
	aB = Fn7742(m, b+24, b+144, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[454]))) = aB
	if aB == 0 {
		goto a
	}
	i = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX
	f5 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = base.I64_rotl(f5, int64(32))
	eY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[386])))
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[459])))
	aC = Fn7742(m, b+20, b+144, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[460]))) = aC
	if aC == 0 {
		goto a
	}
	u = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	f6 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(f6, int64(32))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[294])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[464])))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[465])))
	aD = Fn7742(m, b+16, b+144, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[466]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[294])))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[468])))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[469])))
	aE = Fn7742(m, b+12, b+144, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[470]))) = aE
	if aE == 0 {
		goto a
	}
	f = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fp
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Q
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[479])))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[480])))
	aF = Fn7742(m, b+8, b+144, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[481]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[486])))
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[487])))
	aG = Fn7742(m, b+4, b+144, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[488]))) = aG
	if aG == 0 {
		goto a
	}
	k = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fO
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	fR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[493])))
	fS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[494])))
	aI = Fn7742(m, b, b+144, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[495]))) = aI
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		O = 0
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	R = 0
	if aK == R {
		aN = R
		goto c
	}
	O = R
b:
	m.G0 = b + 240
	return O
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = aN
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		O = T
		goto b
	}
	S = -1
	aM = aL + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		O = S
		goto b
	}
	aN = S
	goto c
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, b, bn, fd, az, cg, bo, ch, bp, ci, bq, cj, br, ck, bs, fe int32
	var ff, bt, cl, bu, cm, bv, cn, bw, co, aA, fg, fh, fi, bx, fj, fk int32
	var cp, cq, by, cr, bz, fl, cs, ct, bA, F, G, fm, fn, fo, fp, cu int32
	var cv, cw, fq, fr, fs, H, ft, bB, fu, L, cx, cy, fv, fw, fx, cz int32
	var r, fy, cA, fz, cB, fA, fB, s, w, cC, cD, fC, fD, bC, bD, cE int32
	var cF, cG, cH, N, I, cI, cJ, e, cK, cL, cM, cN, cO, fE, fF, cP int32
	var cQ, aB, cR, fG, cS, bE, cT, cU, O, fH, fI, fJ, fK, bF, cV, cW int32
	var cX, fL, fM, fN, aC, cY, bG, cZ, c0, c1, bH, P, Q, c2, c3, n int32
	var c4, c5, fO, bI, x, R, c6, fP, fQ, S, c7, c8, c9, da, db, f int32
	var d, dc, fR, fS, aD, dd, de, df, fT, fU, dg, dh, di, aE, fV, dj int32
	var dk, bJ, aF, l, dl, q, i, j, c, fW, fX, dm, fY, bK, dn, bL int32
	var do, bM, dp, bN, dq, dr, fZ, f0, f1, ds, dt, aG, du, dv, g, J int32
	var dw, f2, f3, dx, dy, aH, dz, f4, dA, bO, dB, dC, T, f5, f6, f7 int32
	var f8, bP, dD, dE, dF, f9, ga, gb, aI, dG, bQ, dH, bR, dI, dJ, U int32
	var V, dK, dL, bS, o, dM, dN, gc, bT, y, W, gd, ge, dO, dP, dQ int32
	var dR, dS, h, k, dT, dU, dV, dW, gf, gg, gh, gi, dX, dY, dZ, gj int32
	var gk, gl, d0, gm, gn, X, d1, d2, d3, d4, d5, d6, gp, gq, gr, gs int32
	var K, d7, d8, d9, bU, bV, ea, eb, ec, gt, ed, ee, gu, gv, gw, ef int32
	var aJ, aK, eg, eh, ei, ej, ek, el, bW, em, en, eo, gx, ep, eq, gy int32
	var gz, gA, Y, bX, bY, bZ, er, es, et, eu, ev, ew, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ex, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var Z, aU, ey, ez, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, eA, eB int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, eC, eD, aj, ak, al, am, an, ao, t, u, eE, eF, eG, eH int32
	var ca, cb, cc, eI, cd, ce, eJ, cf, ap, aq, ar, as, at, au, av, eK int32
	var eL, z, A, B, C, D, E, eM, eN, eO, eP, eQ, eR, eS, eT, v int32
	var p, be, eU, eV, bf, eW, eX, bg, eY, eZ, bh, e0, e1, aw, bi, gB int32
	var gC, gD, bj, e2, e3, bk, e4, e5, bl, e6, e7, bm, e8, e9, fa, ax int32
	var ay int32
	var fb, gE, gF int64
	_, _, _, _, _, _, _, _ = fi, fK, fN, f8, gb, gw, gA, gD
	fc = m.G0
	b = fc - 208
	m.G0 = b
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fb
	bn = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	gE = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto H
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA + 64604
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA + 21592
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aA+102398, b+96)
	a = m.M
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bl == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	fa = m.G1
	Fn8996(m, fa+64587, 307, fa+2734)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 208
	return ax
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bj == 0 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e2 {
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e3
	if e3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi + 64604
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 21592
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bi+102398, b+128)
	a = m.M
	goto c
ax:
	aw = G + 2
	goto a
ay:
	aw = G + 3
	goto a
f:
	cw = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ft = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[499])))
	bB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[500])))
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bB, fu)
	a = m.M
	if L == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		r = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
	r = L
L:
	fy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[501])))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cB == 0 {
		goto aA
	}
	fA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, r, cA)
	a = m.M
	s = fA
aB:
	if s != 0 {
		goto aC
	}
	w = 0
	a5 = w
	a6 = w
	a7 = w
	a8 = w
	a9 = r
	ba = 314
	bb = w
	bc = w
	bd = w
aD:
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eC {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eD
	if eD != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = ba
	ao = bb
	t = bc
	u = bd
g:
	if t == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ca = am
	cb = ak
	cc = al
	eI = an
	cd = aj
	ce = ao
aE:
	eJ = m.G1
	Fn8996(m, eJ+64587, eI, eJ+2734)
	a = m.M
	cf = 0
	if cd == cf {
		z = cf
		A = ca
		B = b
		C = cb
		D = cc
		E = ce
		goto s
	}
	ap = cf
	aq = ca
	ar = b
	as = cb
	at = cc
	au = cd
	av = ce
M:
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	if eL != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	D = at
	E = av
s:
	if E == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if D == 0 {
		v = z
		p = B
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		v = z
		p = B
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		v = z
		p = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = z
	p = B
h:
	be = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if be == 0 {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eU {
		goto w
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eV
	if eV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+196))
	if bf == 0 {
		goto x
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto x
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eX
	if eX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+200))
	if bg == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+204))
	if bh == 0 {
		ax = v
		ay = p
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e0 {
		ax = v
		ay = p
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e1
	if e1 != 0 {
		ax = v
		ay = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ax = v
	ay = p
	goto e
N:
	cp = 0
	cq = (cp - l2) & 3
	if cq == cp {
		bA = l2
		goto aF
	}
	by = b + 192 + l2<<2
	cr = cq
	bz = l2
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(by)))
	if fl == 0 {
		aw = bz
		goto a
	}
	cs = bz + 1
	ct = cr + -1
	if ct != 0 {
		by = by + 4
		cr = ct
		bz = cs
		goto aG
	}
	bA = cs
aF:
	if uint32(l2+-1) < 3 {
		goto f
	}
	F = b + 192 + bA<<2
	G = bA
aH:
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	if fm == 0 {
		aw = G
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if fn != 0 {
		goto aI
	}
	aw = G + 1
	goto a
au:
	bx = 0
	fj = m.G1
	fk = Fn9058(m, l3, cg, b+160, bx, b+192, l2, az, fj+64604, bx)
	a = m.M
	if fk < bx {
		goto c
	}
	goto N
H:
	if l2 != 4 {
		goto aw
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < co {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = co + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	goto f
I:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ck + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = 0
	fe = m.G1
	ff = Fn9058(m, l3, cg, b+160, bs, b+192, l2, az, fe+64604, bs)
	a = m.M
	if ff < bs {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto N
J:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	goto I
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ci {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ci + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	goto J
av:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	goto K
aI:
	fo = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if fo == 0 {
		goto ax
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if fp == 0 {
		goto ay
	}
	cu = 4
	cv = G + cu
	if cv != cu {
		F = F + 16
		G = cv
		goto aH
	}
	goto f
i:
	if ae == 0 {
		aj = aa
		ak = ab
		al = ac
		am = ad
		an = af
		ao = ag
		t = ah
		u = ai
		goto g
	}
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	goto aD
O:
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eA {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eB
	if eB != 0 {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	ae = aZ
	af = a0
	ag = a1
	ah = a2
	ai = a3
	goto i
z:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	if aU == 0 {
		aa = aL
		ab = aM
		ac = aN
		ad = aO
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		goto i
	}
	aV = aL
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
	a4 = aU
	goto O
A:
	ex = 0
	aL = b1
	aM = b2
	aN = b3
	aO = b4
	aP = b5
	aQ = b6
	aR = b7
	aS = ex
	aT = ex
	Z = b8
	aU = b9
	goto z
Q:
	b0 = 0
	b1 = er
	b2 = es
	b3 = b0
	b4 = et
	b5 = b0
	b6 = eu
	b7 = ev
	b8 = ew
	b9 = b0
	goto A
B:
	bZ = 0
	er = bX
	es = bZ
	et = bZ
	eu = bY
	ev = bZ
	ew = e
	goto Q
R:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	gx = Fn9094(m)
	a = m.M
	if gx != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = em
	ep = m.G1
	if x != 0 {
		goto aS
	}
	eq = 21592
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep + eq
	gy = m.G35
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, ep+44210, b+80)
	a = m.M
aR:
	Y = 0
	aj = 0
	ak = Y
	al = Y
	am = Y
	an = 314
	ao = Y
	t = x
	u = Y
	goto g
T:
	el = m.G1
	Fn8996(m, el+64587, ek, el+2734)
	a = m.M
	bW = 0
	ap = bW
	aq = aD
	ar = b
	as = bW
	at = bW
	au = f
	av = d
	goto M
C:
	dl = 0
	q = bJ
	i = dl
	j = dl
	c = aD
b:
	if aF != 0 {
		goto aU
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fX = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW != fX {
		goto aV
	}
	if dm <= q {
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fY+q<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dn < 1073741824 {
		bM = bK
		dp = dn
		goto U
	}
	bN = bK
V:
	g = bN
	J = q + 1
aW:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G29
	if dw == f2 {
		goto aX
	}
	f3 = m.G12
	if dw != f3 {
		goto aY
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dx != 2 {
		T = dx
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		dA = dy
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dA = f4
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dB <= 1073741823 {
		bR = bO
		dI = aH
		dJ = dB
		goto X
	}
	U = bO
	V = aH
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		h = U
		k = V
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL == 0 {
		dQ = g
		dR = U
		dS = V
		goto Z
	}
	h = U
	k = V
k:
	if i == 0 {
		goto D
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto D
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	if dU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	gf = m.G23
	if k == gf {
		goto aa
	}
	gg = m.G24
	if k == gg {
		goto aa
	}
	gh = m.G5
	if k != gh {
		goto a0
	}
aa:
	gi = m.G23
	dZ = base.B2i32(k == gi)
a1:
	if dZ == 0 {
		goto a2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+87)))
	if gk&16 == 0 {
		goto ab
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if d0 == 0 {
		goto ab
	}
	gm = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	X = gm
a3:
	if X != 0 {
		goto a4
	}
	bU = 0
	bV = 320
ac:
	eg = k
	eh = h
	ei = bU
	ej = bV
a5:
	b1 = f
	b2 = eg
	b3 = eh
	b4 = c
	b5 = ei
	b6 = ej
	b7 = d
	b8 = l
	b9 = 0
	goto A
F:
	dk = m.G1
	Fn8996(m, dk+64587, 314, dk+2734)
	a = m.M
	v = 0
	p = b
	goto h
az:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto a6
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cy, fw)
	a = m.M
	if fx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cz = Fn8999(m, bB)
	a = m.M
	if cz == 0 {
		goto F
	}
	r = cz
	goto L
aA:
	fB = m.Env.PyObject_GetAttr(m, r, cA)
	a = m.M
	s = fB
	goto aB
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	fC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fD = m.G28
	if fC == fD {
		goto a7
	}
	N = s
	I = 0
	cI = b + 164
	cJ = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	e = Fn8991(m, N, cI, cJ)
	a = m.M
	if I == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	if e == 0 {
		goto F
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fE = m.G29
	if cO == fE {
		goto a9
	}
	fF = m.G12
	if cO != fF {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 2 {
		O = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cR {
		cS = cQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cR + 1
	fG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = fG
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cT <= 1073741823 {
		c0 = cT
		c1 = aB
		bH = bE
		goto ag
	}
	P = aB
	Q = bE
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		f = P
		d = Q
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 == 0 {
		c9 = P
		da = e
		db = Q
		goto ai
	}
	f = P
	d = Q
l:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	aD = m.Env.PyObject_VectorcallMethod(m, fS, b+160, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if aD != 0 {
		goto bd
	}
	ek = 315
	goto T
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
be:
	cF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cF + 1
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	N = bC
	I = bD
	cI = b + 160
	cJ = 2
	goto a8
ai:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	f = c9
	d = db
	goto l
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	x = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if x != 0 {
		goto bh
	}
	em = 0
	goto R
am:
	bX = 0
	bY = 314
	goto B
ba:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bg
	}
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c0 + 1
	P = c1
	Q = bH
	goto ah
bi:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cY + 1
bj:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= cZ {
		P = aC
		Q = bG
		goto ah
	}
	c0 = cZ
	c1 = aC
	bH = bG
	goto ag
af:
	if O < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fH = m.G1
	fI = m.G35
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, fH+102482, b+48)
	a = m.M
	goto am
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 2 {
		goto bi
	}
	O = cU
	goto af
bk:
	bF = 0
	cV = 314
	if O < bF {
		bX = bF
		bY = cV
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	cW = m.G1
	if O == 1 {
		goto bl
	}
	cX = 21592
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW + cX
	fL = m.G35
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, cW+44210, b+64)
	a = m.M
	bX = bF
	bY = cV
	goto B
bl:
	cX = 102944
	goto bm
bh:
	R = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if R == 0 {
		em = 1
		goto R
	}
	c6 = 0
	fP = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fQ = Fn9093(m, fP, 2)
	a = m.M
	if !(c6 <= fQ) {
		S = 0
		aV = S
		aW = S
		aX = S
		aY = S
		aZ = n
		a0 = 314
		a1 = S
		a2 = x
		a3 = c6
		a4 = R
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		f = x
		d = R
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		f = x
		d = R
		goto l
	}
	c9 = x
	da = n
	db = R
	goto ai
bd:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G12
	if df == fT {
		goto bn
	}
	fU = m.G29
	if df != fU {
		goto bo
	}
bn:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		bJ = dg
		aF = dg
		l = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
	di = 0
	bJ = di
	aF = di
	l = d
	goto C
bo:
	aE = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aE == 0 {
		ek = 318
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+112))
	if dj != 0 {
		bJ = -1
		aF = dj
		l = aE
		goto C
	}
	er = f
	es = 0
	et = aD
	eu = 318
	ev = d
	ew = aE
	goto Q
m:
	b1 = f
	b2 = i
	b3 = j
	b4 = c
	b5 = aJ
	b6 = aK
	b7 = d
	b8 = l
	b9 = g
	goto A
an:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto ao
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	gt = Fn9094(m)
	a = m.M
	if gt != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ea
	ed = m.G1
	if y != 0 {
		goto bq
	}
	ee = 21592
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed + ee
	gu = m.G35
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ed+44210, b+32)
	a = m.M
bp:
	ef = 0
	aL = f
	aM = i
	aN = j
	aO = c
	aP = 0
	aQ = bS
	aR = d
	aS = y
	aT = ef
	Z = l
	aU = ef
	goto z
j:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto bs
	}
	ca = c
	cb = i
	cc = j
	eI = 323
	cd = f
	ce = d
	goto aE
aU:
	dq = m.T0[aF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dq != 0 {
		g = dq
		J = q
		goto aW
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto j
	}
	fZ = m.G30
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn9088(m, dr, f0)
	a = m.M
	if f1 != 0 {
		goto bt
	}
	eg = i
	eh = j
	ei = 0
	ej = 318
	goto a5
U:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dp + 1
	bN = bM
	goto V
aV:
	if dm <= q {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l+16+q<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < do {
		bN = bL
		goto V
	}
	bM = bL
	dp = do
	goto U
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bs:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = c
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = f
	ap = aG
	aq = c
	ar = b
	as = i
	at = j
	au = f
	av = d
	goto M
Z:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	h = dR
	k = dS
	goto k
aY:
	bS = 318
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bw
	}
	aJ = 0
	aK = bS
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
	U = bR
	V = dI
	goto Y
bx:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dG + 1
by:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= dH {
		U = bQ
		V = aI
		goto Y
	}
	bR = bQ
	dI = aI
	dJ = dH
	goto X
W:
	if T < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G35
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+102482, b)
	a = m.M
	aJ = 0
	aK = 318
	goto m
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC == 2 {
		goto bx
	}
	T = dC
	goto W
bz:
	bP = 0
	dD = 318
	if T < bP {
		aJ = bP
		aK = dD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	dE = m.G1
	if T == 1 {
		goto bA
	}
	dF = 21592
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE + dF
	f9 = m.G35
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dE+44210, b+16)
	a = m.M
	aJ = bP
	aK = dD
	goto m
bA:
	dF = 102944
	goto bB
bw:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	y = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y == 0 {
		ea = 0
		goto an
	}
	W = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if W == 0 {
		ea = 1
		goto an
	}
	gd = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ge = Fn9093(m, gd, 2)
	a = m.M
	if !(0 <= ge) {
		aL = f
		aM = i
		aN = j
		aO = c
		aP = W
		aQ = bS
		aR = d
		aS = y
		aT = o
		Z = l
		aU = 0
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		h = W
		k = y
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		h = W
		k = y
		goto k
	}
	dQ = o
	dR = W
	dS = y
	goto Z
a0:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto a1
	}
	bU = dX
	bV = 319
	goto ac
ar:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = J
	i = k
	j = h
	c = d9
	goto b
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d5 == 0 {
		goto as
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto as
	}
	gp = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	K = gp
at:
	if K != 0 {
		goto bC
	}
	bU = 0
	bV = 322
	goto ac
ab:
	gn = m.Env.PyObject_GetAttr(m, c, h)
	a = m.M
	X = gn
	goto a3
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d9 = X
	goto ar
as:
	if d4 == 0 {
		goto bD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if gq != 0 {
		gr = Fn9075(m, c, h)
		a = m.M
		K = gr
		goto at
	}
bD:
	gs = Fn9076(m, c, h)
	a = m.M
	K = gs
	goto at
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d9 = K
	goto ar
bq:
	ee = 102944
	goto br
aS:
	eq = 102944
	goto aT
}
func Fn10293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bB, eh, ar, bC, aN, bD, aO, bE, ei, ej, aP, bF, aQ, bG int32
	var as, ek, el, em, en, eo, bH, aR, aS, bI, ep, bJ, bK, aT, G, H int32
	var eq, er, es, et, bL, bM, l, c, eu, aU, ev, S, bN, bO, ew, ex int32
	var ey, bP, B, at, bQ, bR, bS, ez, aV, eA, T, bT, bU, eB, eC, eD int32
	var bV, C, au, bW, bX, e, bY, eE, aW, eF, U, bZ, b0, eG, eH, eI int32
	var b1, D, b2, eJ, eK, eL, b3, b4, b5, eM, aX, eN, V, b6, b7, eO int32
	var eP, eQ, b8, n, eR, eS, eT, b9, eU, eV, f, ca, cb, cc, eW, aY int32
	var eX, W, cd, ce, eY, eZ, e0, cf, o, e1, e2, e3, cg, e4, e5, i int32
	var ch, ci, cj, e6, e7, e8, ck, aZ, cl, z, cm, cn, co, e9, fa, fb int32
	var cp, cq, cr, a0, cs, ct, fc, a1, fd, X, cu, cv, fe, ff, fg, cw int32
	var p, fh, fi, fj, cx, fk, fl, E, cy, cz, cA, fm, fn, fo, cB, cC int32
	var cD, cE, a2, cF, cG, fp, a3, fq, Y, cH, cI, fr, fs, ft, cJ, q int32
	var fu, fv, fw, cK, fx, fy, F, cL, cM, cN, cO, fz, fA, fB, cP, cQ int32
	var cR, cS, a4, cT, cU, cV, a5, cW, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, fC, d, g, h, cX, fD, bf, fE, Z, cY, cZ, fF, fG, fH, c0 int32
	var j, bg, fI, c1, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, av int32
	var c2, k, bh, fU, c3, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var aw, r, ax, f6, f7, f8, f9, c4, ay, ga, gb, gc, c5, bi, bj, bk int32
	var c6, aa, I, J, K, c7, c8, c9, da, az, db, dc, dd, de, gd, ge int32
	var bl, bm, df, dg, dh, di, L, ab, dj, dk, ac, dl, dm, dn, do, dp int32
	var dq, dr, ad, aA, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, bn, bo, dF, dG, dH, bp, bq, br, bs, dI, s, t, u, v, w int32
	var x, dJ, aB, dK, bt, bu, dL, dM, dN, dO, dP, aC, aD, ae, aE, aF int32
	var aG, dQ, dR, N, O, P, Q, R, dS, dT, aH, af, ag, ah, dU, y int32
	var ai, bv, bw, bx, by, bz, bA, dV, dW, aj, ak, al, am, an, ao, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, A, aI, d7, d8, aJ, d9, ea int32
	var ap, aK, gf, gg, gh, aL, eb, ec, aM, ed, ee, ef, aq int32
	var gi int64
	_, _ = em, gh
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	gi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	if l3 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto d
	}
	if ar == 0 {
		goto x
	}
	bC = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto y
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 38415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 21592
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, as+102398, b)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	ef = m.G1
	Fn10242(m, ef+38382, 116, ef+1074)
	a = m.M
	aq = 0
f:
	m.G0 = b + 112
	return aq
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eb {
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ec
	if ec != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 38415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 21592
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aK+102398, b+32)
	a = m.M
	goto d
aC:
	ap = G + 2
	goto c
aD:
	ap = G + 3
	goto c
g:
	bM = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[505])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[506])))
	ev = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aU, ev)
	a = m.M
	if S == 0 {
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		B = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	B = S
z:
	at = m.Env.PyObject_HasAttrWithError(m, B, c)
	a = m.M
	if at != -1 {
		goto aF
	}
	bt = 122
	bu = B
A:
	dL = bt
	dM = bu
	dN = 0
	dO = 0
aG:
	dP = 0
	aC = dL
	aD = dP
	ae = dM
	aE = dN
	aF = dO
	aG = dP
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if aE == 0 {
		aH = aC
		af = aD
		ag = aF
		ah = aG
		goto k
	}
	N = aC
	O = aD
	P = aE
	Q = aF
	R = aG
l:
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aH = N
	af = O
	ag = Q
	ah = R
k:
	dU = m.G1
	Fn10242(m, dU+38382, aH, dU+1074)
	a = m.M
	y = 0
	if af == y {
		aj = y
		ak = y
		al = y
		am = ag
		an = ah
		ao = y
		goto aH
	}
	ai = af
	bv = y
	bw = ag
	bx = ah
	by = y
	bz = y
	bA = y
D:
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	aj = by
	ak = bv
	al = bz
	am = bw
	an = bx
	ao = bA
aH:
	if an == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if am == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	if ak == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		A = ao
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		A = ao
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		A = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	A = ao
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aI == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ == 0 {
		aq = A
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d9 {
		aq = A
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ea
	if ea != 0 {
		aq = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = A
	goto f
F:
	bH = (2 - l2) & 3
	if bH == 0 {
		aT = l2
		goto aI
	}
	aR = l2
	aS = b + 64 + l2<<2
	bI = bH
aJ:
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ep == 0 {
		ap = aR
		goto c
	}
	bJ = aR + 1
	bK = bI + -1
	if bK != 0 {
		aR = bJ
		aS = aS + 4
		bI = bK
		goto aJ
	}
	aT = bJ
aI:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aT
	H = b + 64 + aT<<2
aK:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if eq == 0 {
		ap = G
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if er != 0 {
		goto aL
	}
	ap = G + 1
	goto c
az:
	en = m.G1
	eo = Fn10285(m, l3, bC, b+80, b+64, l2, ar, en+38415)
	a = m.M
	if eo < 0 {
		goto d
	}
	goto F
x:
	if l2 != 2 {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	goto g
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	ei = m.G1
	ej = Fn10285(m, l3, bC, b+80, b+64, l2, ar, ei+38415)
	a = m.M
	if ej < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto y
aL:
	es = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if et == 0 {
		goto aD
	}
	bL = G + 4
	if bL != 2 {
		G = bL
		H = H + 16
		goto aK
	}
	goto g
i:
	dK = m.G1
	Fn10242(m, dK+38382, aB, dK+1074)
	a = m.M
	A = 0
	goto h
aE:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aQ
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bO, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bP = Fn10244(m, aU)
	a = m.M
	if bP != 0 {
		B = bP
		goto z
	}
aR:
	aB = 122
	goto i
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bS = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[505])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[507])))
	eA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aV, eA)
	a = m.M
	if T == 0 {
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		C = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bT + 1
	C = T
H:
	au = m.Env.PyObject_HasAttrWithError(m, C, c)
	a = m.M
	if au != -1 {
		goto aT
	}
	bt = 123
	bu = C
	goto A
aS:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto I
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bU, eC)
	a = m.M
	if eD != 0 {
		goto aU
	}
	aB = 123
	goto i
I:
	bV = Fn10244(m, aV)
	a = m.M
	if bV != 0 {
		C = bV
		goto H
	}
	aB = 123
	goto i
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		aB = 125
		goto i
	}
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[505])))
	aW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[508])))
	eF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aW, eF)
	a = m.M
	if U == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		D = U
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ + 1
	D = U
K:
	b2 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[508])))
	eL = m.Env.PyDict_SetItem(m, e, eK, D)
	a = m.M
	if b2 <= eL {
		goto aW
	}
	dL = 125
	dM = e
	dN = D
	dO = b2
	goto aG
L:
	bt = 125
	bu = e
	goto A
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eG = m.G17
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b0, eH)
	a = m.M
	if eI == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn10244(m, aW)
	a = m.M
	if b1 == 0 {
		goto L
	}
	D = b1
	goto K
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if at == 0 {
		goto N
	}
	if au == 0 {
		goto N
	}
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[505])))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[506])))
	eN = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aX, eN)
	a = m.M
	if V == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		n = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b6 + 1
	n = V
O:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b9 == 0 {
		goto P
	}
	eU = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, n, c)
	a = m.M
	f = eU
aZ:
	if f != 0 {
		goto a0
	}
	dz = 130
	dA = n
a1:
	dB = dz
	dC = dA
	dD = 0
a2:
	dE = 0
	aC = dB
	aD = e
	ae = dC
	aE = dD
	aF = dE
	aG = dE
	goto B
a:
	dJ = m.G1
	Fn10242(m, dJ+38382, v, dJ+1074)
	a = m.M
	ai = e
	bv = s
	bw = t
	bx = u
	by = w
	bz = x
	bA = 0
	goto D
r:
	dI = 0
	s = bp
	t = bq
	u = br
	v = bs
	w = dI
	x = dI
	goto a
Q:
	bp = 0
	bq = dF
	br = dG
	bs = dH
	goto r
s:
	dF = 0
	dG = bn
	dH = bo
	goto Q
R:
	bn = 0
	bo = 130
	goto s
S:
	dF = 0
	dG = f
	dH = 131
	goto Q
T:
	bn = 0
	bo = 139
	goto s
U:
	bn = 0
	bo = 142
	goto s
b:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[505])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[509])))
	fE = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bf, fE)
	a = m.M
	if Z == 0 {
		goto a3
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		j = Z
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY + 1
	j = Z
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fI = m.G11
	if bg != fI {
		goto a4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		k = l
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c1 + 1
	k = l
W:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G11
	if bh != fU {
		goto a5
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		r = c
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
	r = c
X:
	ax = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	ay = 7
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = 25
	bj = 31
	bk = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = Fn10286(m, b+80, ay, ga+gb+gc+58, c5<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c5)>>(uint(bk)%32))&ay|(c4<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c4)>>(uint(bk)%32))&ay)|(c6<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c6)>>(uint(bk)%32))&ay))
	a = m.M
	if aa != 0 {
		goto a6
	}
	I = r
	J = 147
	K = k
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if K == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	az = 0
	if I != 0 {
		goto a7
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + 1
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	d = fC
	g = bc
	h = bd
	goto b
N:
	if at == 0 {
		goto aa
	}
	if au != 0 {
		goto aa
	}
	ct = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[505])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[506])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if X == 0 {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		p = X
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	p = X
ab:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+87)))
	if fi&16 == 0 {
		goto ac
	}
	fj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cx == 0 {
		goto ac
	}
	fk = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, p, c)
	a = m.M
	E = fk
a9:
	if E != 0 {
		goto ba
	}
	dz = 139
	dA = p
	goto a1
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bb
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b8 = Fn10244(m, aX)
	a = m.M
	if b8 == 0 {
		goto R
	}
	n = b8
	goto O
P:
	eV = m.Env.PyObject_GetAttr(m, n, c)
	a = m.M
	f = eV
	goto aZ
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cc = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[505])))
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[507])))
	eX = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aY, eX)
	a = m.M
	if W == 0 {
		goto bc
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		o = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
	o = W
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+87)))
	if e2&16 == 0 {
		goto af
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cg == 0 {
		goto af
	}
	e4 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	i = e4
bd:
	if i != 0 {
		goto be
	}
	N = 131
	O = e
	P = o
	Q = 0
	R = f
	goto l
bc:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bf
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, ce, eZ)
	a = m.M
	if e0 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cf = Fn10244(m, aY)
	a = m.M
	if cf == 0 {
		goto S
	}
	o = cf
	goto ae
af:
	e5 = m.Env.PyObject_GetAttr(m, o, c)
	a = m.M
	i = e5
	goto bd
be:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto ag
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	if f != i {
		goto bg
	}
	cj = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[514])))
	e8 = m.Env.PyDict_SetItem(m, e, e7, f)
	a = m.M
	if cj <= e8 {
		goto bh
	}
	bp = cj
	bq = i
	br = f
	bs = 133
	goto r
bg:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z != 0 {
		goto bi
	}
	bp = 0
	bq = i
	br = f
	bs = 136
	goto r
bh:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[515])))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= cl {
		d = aZ
		g = i
		h = f
		goto b
	}
	ba = aZ
	bb = cl
	bc = i
	bd = f
	be = ck + 951528
	goto u
bi:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cn + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	co = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[516])))
	fb = m.Env.PyDict_SetItem(m, e, fa, z)
	a = m.M
	if !(co <= fb) {
		aC = 136
		aD = e
		ae = z
		aE = co
		aF = i
		aG = f
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	cr = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[517])))
	cs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cs {
		d = a0
		g = i
		h = f
		goto b
	}
	ba = a0
	bb = cs
	bc = i
	bd = f
	be = cr + 951532
	goto u
v:
	ba = a6
	bb = a7
	bc = a8
	bd = 0
	be = a9
	goto u
aa:
	if au == 0 {
		goto ai
	}
	if at != 0 {
		goto ai
	}
	cG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[505])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[507])))
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a3, fq)
	a = m.M
	if Y == 0 {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		q = Y
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH + 1
	q = Y
aj:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&16 == 0 {
		goto ak
	}
	fw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cK == 0 {
		goto ak
	}
	fx = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	F = fx
bm:
	if F != 0 {
		goto bn
	}
	cL = 0
	N = 142
	O = e
	P = q
	Q = cL
	R = cL
	goto l
a8:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cv, ff)
	a = m.M
	if fg == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn10244(m, a1)
	a = m.M
	if cw == 0 {
		goto T
	}
	p = cw
	goto ab
ac:
	fl = m.Env.PyObject_GetAttr(m, p, c)
	a = m.M
	E = fl
	goto a9
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	cA = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[514])))
	fo = m.Env.PyDict_SetItem(m, e, fn, E)
	a = m.M
	if !(cA <= fo) {
		N = 139
		O = e
		P = E
		Q = cA
		R = 0
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	cD = 0
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[515])))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if !(cF < 1073741824) {
		d = a2
		g = cD
		h = 0
		goto b
	}
	a6 = a2
	a7 = cF
	a8 = cD
	a9 = cE + 951528
	goto v
ai:
	cU = 0
	cV = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[518])))
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cW <= 1073741823 {
		goto bp
	}
	d = a5
	g = cU
	h = 0
	goto b
bl:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bq
	}
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cI, fs)
	a = m.M
	if ft == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cJ = Fn10244(m, a3)
	a = m.M
	if cJ == 0 {
		goto U
	}
	q = cJ
	goto aj
ak:
	fy = m.Env.PyObject_GetAttr(m, q, c)
	a = m.M
	F = fy
	goto bm
bn:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	cO = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[514])))
	fB = m.Env.PyDict_SetItem(m, e, fA, F)
	a = m.M
	if !(cO <= fB) {
		dB = 142
		dC = F
		dD = cO
		goto a2
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	cR = 0
	cS = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[515])))
	cT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if !(cT < 1073741824) {
		d = a4
		g = cR
		h = 0
		goto b
	}
	a6 = a4
	a7 = cT
	a8 = cR
	a9 = cS + 951528
	goto v
bp:
	a6 = a5
	a7 = cW
	a8 = cU
	a9 = cV + 951640
	goto v
ap:
	dy = 0
	s = d
	t = g
	u = h
	v = 147
	w = dy
	x = dy
	goto a
a3:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto br
	}
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	c0 = Fn10244(m, bf)
	a = m.M
	if c0 == 0 {
		goto ap
	}
	j = c0
	goto V
aq:
	s = d
	t = g
	u = h
	v = dx
	w = ac
	x = ad
	goto a
bs:
	dx = 154
	goto aq
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if dv <= 1073741823 {
		goto bt
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
a6:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G28
	if gd == ge {
		goto bu
	}
	L = 0
	ab = j
	dj = b + 76
	dk = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ac = Fn10238(m, ab, dj, dk)
	a = m.M
	if L == 0 {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	dr = 0
	if ac != 0 {
		goto bw
	}
	s = d
	t = g
	u = h
	v = 147
	w = 0
	x = dr
	goto a
a4:
	fJ = m.G25
	if bg != fJ {
		goto bx
	}
	fK = m.G25
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fM = m.T0[fL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	av = fM
av:
	if av != 0 {
		k = av
		goto W
	}
	c2 = 0
	I = c2
	J = 148
	K = c2
	goto Y
bx:
	fN = m.G22
	if bg == fN {
		fO = m.G22
		fP = *(*int32)(unsafe.Add(a, uint32(fO)+44))
		fQ = m.T0[fP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		av = fQ
		goto av
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[519])))
	fT = m.Env.PyObject_Format(m, l, fS)
	a = m.M
	av = fT
	goto av
a5:
	fV = m.G25
	if bh != fV {
		goto by
	}
	fW = m.G25
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+44))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aw = fY
aw:
	if aw != 0 {
		r = aw
		goto X
	}
	I = 0
	J = 148
	K = k
	goto Y
by:
	fZ = m.G22
	if bh == fZ {
		f0 = m.G22
		f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
		f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aw = f2
		goto aw
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[519])))
	f5 = m.Env.PyObject_Format(m, c, f4)
	a = m.M
	aw = f5
	goto aw
bu:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = df + 1
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dg + 1
bA:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	L = bm
	ab = bl
	dj = b + 72
	dk = 2
	goto bv
bw:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		s = d
		t = g
		u = h
		v = 152
		w = ac
		x = dr
		goto a
	}
	aA = Fn10287(m, ac, e, ad)
	a = m.M
	if aA == 0 {
		dx = 153
		goto aq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto ay
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	du = Fn10288(m, ad, l)
	a = m.M
	if du == 0 {
		goto bs
	}
	ai = e
	bv = d
	bw = g
	bx = h
	by = ac
	bz = ad
	bA = du
	goto D
bt:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		s = d
		t = g
		u = h
		v = J
		w = az
		x = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
}
