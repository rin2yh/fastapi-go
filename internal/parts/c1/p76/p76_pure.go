//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p75"
	"unsafe"
)

func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, bq, et, ao, br, aU, bs, aV, eu, ev, aW, ew, ex, ey, ez int32
	var ap, eA, eB, eC, aX, eD, eE, eF, aq, eG, eH, eI, bt, bu, eJ, eK int32
	var eL, eM, eN, ar, bv, bw, as, bx, by, bz, bA, p, eO, aY, eP, Y int32
	var bB, bC, eQ, eR, eS, bD, q, eT, bE, eU, bF, eV, eW, d, bG, aZ int32
	var bH, bI, bJ, eX, a0, eY, Z, bK, bL, eZ, e0, e1, bM, r, e2, bN int32
	var e3, bO, e4, e5, e, at, bP, bQ, bR, e6, a1, e7, aa, bS, bT, e8 int32
	var e9, fa, bU, s, fb, bV, fc, bW, fd, fe, n, bX, bY, ff, bZ, fg int32
	var b0, fh, fi, O, fj, fk, a2, a3, b1, b2, b3, b4, ab, b5, P, b6 int32
	var fl, fm, b7, E, b8, b9, ca, cb, cc, cd, ac, a4, ce, fn, a5, fo int32
	var ad, cf, cg, fp, fq, fr, ch, t, fs, ci, ft, cj, fu, fv, o, ck int32
	var cl, fw, cm, fx, cn, fy, fz, a6, co, fA, fB, fC, fD, a7, cp, a8 int32
	var cq, cr, Q, cs, fE, fF, a9, ba, ct, cu, cv, cw, ae, cx, R, cy int32
	var cz, bb, cA, cB, cC, cD, cE, cF, cG, S, cH, fG, fH, fI, bc, bd int32
	var cI, cJ, cK, cL, cM, T, cN, af, cO, c, cP, cQ, cR, cS, cT, cU int32
	var fJ, cV, fK, cW, fL, fM, j, fN, fO, fP, fQ, cX, cY, cZ, c0, c1 int32
	var c2, fR, be, fS, ag, c3, c4, fT, fU, fV, c5, u, fW, c6, fX, c7 int32
	var fY, fZ, f, c8, c9, da, db, f0, bf, f1, ah, dc, dd, f2, f3, f4 int32
	var de, v, f5, df, f6, dg, f7, f8, g, U, dh, di, f9, dj, ga, dk int32
	var gb, gc, bg, dl, gd, ge, gf, gg, bh, dm, bi, dn, do, V, gh, gi int32
	var gj, bj, bk, dp, dq, dr, ds, W, dt, ai, du, dv, k, dw, dx, dy int32
	var dz, dA, dB, gk, gl, dC, au, dD, gm, gn, gp, gq, av, dE, dF, dG int32
	var dH, gr, dI, gs, dJ, gt, gu, h, gv, gw, dK, aw, dL, gx, gy, gz int32
	var gA, ax, dM, dN, dO, dP, dQ, gB, F, dR, gC, gD, dS, dT, dU, dV int32
	var dW, bl, bm, bn, G, H, C, I, dX, dY, ay, az, aj, aA, aB, aC int32
	var dZ, d0, X, J, K, d1, d2, w, d3, bo, d4, d5, d6, d7, d8, d9 int32
	var aD, aE, aF, aG, ea, x, y, z, i, A, l, B, eb, ec, ed, ee int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ef, eg, L, ak, N, aR int32
	var eh, ei, ej, ek, el, bp, al, am, em, en, D, aS, eo, ep, aT, eq int32
	var er, an int32
	var gE int64
	_, _, _, _ = ez, eC, eI, eN
	es = m.G0
	b = es - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	if l3 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 76205
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 107542
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ap+106922, b+16)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bz = m.G1
	Fn2266(m, bz+76103, 225, bz+777)
	a = m.M
	an = 0
g:
	m.G0 = b + 112
	return an
aA:
	bA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[4])))
	eP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aY, eP)
	a = m.M
	if Y == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
A:
	eT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[5])))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bF == 0 {
		goto aC
	}
	eV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	d = eV
aD:
	bG = 242
	if d != 0 {
		goto aE
	}
	aZ = 0
	az = aZ
	aj = q
	aA = aZ
	aB = aZ
	aC = bG
B:
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	X = 0
	if aB == X {
		aH = az
		aI = X
		aJ = aA
		aK = X
		aL = aC
		goto D
	}
	x = az
	y = X
	z = X
	i = X
	A = aA
	l = aB
	B = aC
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if i == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aH = x
	aI = y
	aJ = A
	aK = z
	aL = B
D:
	if aH == 0 {
		L = aI
		ak = aJ
		N = aK
		aR = aL
		goto o
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aN
	ak = aO
	N = aP
	aR = aQ
o:
	if L == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	el = m.G1
	Fn2266(m, el+76103, aR, el+777)
	a = m.M
	bp = 0
	if ak == bp {
		D = bp
		goto h
	}
	al = bp
	am = ak
F:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		D = al
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		D = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	D = al
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		an = D
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eq {
		an = D
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = er
	if er != 0 {
		an = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	an = D
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != 0 {
		goto aA
	}
	bu = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 76205
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bu+97034, b+48)
	a = m.M
	goto c
ax:
	aX = 0
	eD = m.G1
	eE = Fn2356(m, l3, br, b+96, aX, b+88, l2, ao, eD+76205, aX)
	a = m.M
	if eE < aX {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 76205
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 107542
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+106922, b+64)
	a = m.M
	goto c
z:
	if l2 != 1 {
		goto az
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 76205
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, aW+97034, b)
	a = m.M
	goto c
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = 0
	eu = m.G1
	ev = Fn2356(m, l3, br, b+96, aV, b+88, l2, ao, eu+76205, aV)
	a = m.M
	if ev < aV {
		goto c
	}
	goto G
i:
	ea = 0
	x = aD
	y = aE
	z = aF
	i = ea
	A = ea
	l = d
	B = aG
	goto b
H:
	aD = 0
	aE = d7
	aF = d8
	aG = d9
	goto i
I:
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = 243
	goto H
J:
	d5 = 0
	aD = e
	aE = d5
	aF = d5
	aG = 244
	goto i
K:
	d4 = 0
	x = e
	y = d4
	z = d4
	i = E
	A = ac
	l = d
	B = 245
	goto b
s:
	x = e
	y = o
	z = bo
	i = E
	A = 0
	l = d
	B = 245
	goto b
a:
	d3 = m.G1
	Fn2266(m, d3+76103, w, d3+777)
	a = m.M
	al = 0
	am = c
	goto F
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		w = K
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d2
	if d2 != 0 {
		w = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto a
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if cZ == 0 {
		goto j
	}
	c2 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[3])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[4])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if ag == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
N:
	fW = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[6])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c7 == 0 {
		goto aI
	}
	fY = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, u, c6)
	a = m.M
	f = fY
aJ:
	if f != 0 {
		goto aK
	}
	c8 = 0
	aM = u
	aN = c8
	aO = c
	aP = c8
	aQ = 249
	goto aF
t:
	cY = m.G1
	Fn2266(m, cY+76103, 242, cY+777)
	a = m.M
	D = 0
	goto h
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aL
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, bC, eR)
	a = m.M
	if eS == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bD = Fn2273(m, aY)
	a = m.M
	if bD == 0 {
		goto t
	}
	q = bD
	goto A
aC:
	eW = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	d = eW
	goto aD
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bJ = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a0, eY)
	a = m.M
	if Z == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		r = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bK + 1
	r = Z
P:
	e2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[7])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bO == 0 {
		goto aN
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	e = e4
aO:
	if e != 0 {
		goto aP
	}
	at = 0
	x = at
	y = at
	z = at
	i = r
	A = at
	l = d
	B = 243
	goto b
aM:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aQ
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bL, e0)
	a = m.M
	if e1 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bM = Fn2273(m, a0)
	a = m.M
	if bM == 0 {
		goto I
	}
	r = bM
	goto P
aN:
	e5 = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	e = e5
	goto aO
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bR = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
R:
	fb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[8])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bW == 0 {
		goto aS
	}
	fd = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, s, bV)
	a = m.M
	n = fd
aT:
	if n != 0 {
		goto aU
	}
	aD = e
	aE = s
	aF = 0
	aG = 244
	goto i
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aV
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bT, e9)
	a = m.M
	if fa == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bU = Fn2273(m, a1)
	a = m.M
	if bU == 0 {
		goto J
	}
	s = bU
	goto R
aS:
	fe = m.Env.PyObject_GetAttr(m, s, bV)
	a = m.M
	n = fe
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[9])))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aW
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	O = fh
aX:
	if O != 0 {
		goto aY
	}
	aD = e
	aE = 0
	aF = n
	aG = 244
	goto i
aW:
	fi = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	O = fi
	goto aX
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fk = m.G32
	if fj == fk {
		goto aZ
	}
	ab = n
	b5 = b + 100
	P = 0
	b6 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	b7 = 0
	E = Fn2257(m, ab, b5, b6, b7)
	a = m.M
	if P == b7 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ac = 0
	if E != 0 {
		goto a1
	}
	a4 = 0
	x = e
	y = a4
	z = a4
	i = a4
	A = ac
	l = d
	B = 244
	goto b
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b2 + 1
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ab = a2
	b5 = b + 96
	P = a3
	b6 = 3
	goto a0
a1:
	ce = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if ad == 0 {
		goto a4
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		t = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	t = ad
W:
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[8])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cj == 0 {
		goto a5
	}
	fu = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	o = fu
a6:
	if o != 0 {
		goto a7
	}
	x = e
	y = 0
	z = t
	i = E
	A = ac
	l = d
	B = 245
	goto b
a4:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a8
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cg, fq)
	a = m.M
	if fr == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	ch = Fn2273(m, a5)
	a = m.M
	if ch == 0 {
		goto K
	}
	t = ch
	goto W
a5:
	fv = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	o = fv
	goto a6
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[11])))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if cn == 0 {
		goto a9
	}
	fy = m.G1
	fz = m.Env.Py_EnterRecursiveCall(m, fy+14230)
	a = m.M
	if fz == 0 {
		goto ba
	}
	x = e
	y = o
	z = 0
	i = E
	A = ac
	l = d
	B = 245
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto bb
	}
	x = e
	y = 0
	z = a8
	i = E
	A = ac
	l = d
	B = 243
	goto b
a9:
	a7 = 0
	cp = m.Env.PyObject_Call(m, o, cm, a7)
	a = m.M
	if cp == a7 {
		bo = a7
		goto s
	}
	a8 = cp
	goto Y
ba:
	a6 = 0
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, o, cm, a6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		a8 = co
		goto Y
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA != 0 {
		bo = a6
		goto s
	}
	fB = m.G1
	fC = m.G24
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+53211)
	a = m.M
	bo = a6
	goto s
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = m.G32
	if fE == fF {
		goto bc
	}
	ae = e
	cx = b + 100
	R = 0
	cy = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	cz = 0
	bb = Fn2257(m, ae, cx, cy, cz)
	a = m.M
	if R == cz {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	if bb != 0 {
		goto be
	}
	cG = 0
	d7 = cG
	d8 = cG
	d9 = 243
	goto H
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	ae = a9
	cx = b + 96
	R = ba
	cy = 2
	goto bd
be:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		cH = 0
		az = cH
		aj = bb
		aA = cH
		aB = d
		aC = bG
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bb
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G32
	if fH == fI {
		goto bh
	}
	cM = -2147483647
	T = 0
	cN = b + 100
	af = d
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	cO = 0
	c = Fn2257(m, af, cN, cM, cO)
	a = m.M
	if T == cO {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if c == 0 {
		goto t
	}
	fJ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[12])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cW == 0 {
		goto bj
	}
	fL = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, p, cV)
	a = m.M
	j = fL
bk:
	if j != 0 {
		goto bl
	}
	w = 247
	goto a
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cM = 2
	T = bd
	cN = b + 96
	af = bc
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, p, cV)
	a = m.M
	j = fM
	goto bk
bl:
	fN = m.G26
	if j == fN {
		goto ag
	}
	fO = m.G14
	if j == fO {
		goto ag
	}
	fP = m.G5
	if j != fP {
		goto bo
	}
ag:
	fQ = m.G26
	cZ = base.B2i32(j == fQ)
	goto L
bo:
	cX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cX {
		cZ = cX
		goto L
	}
	J = j
	K = 247
	goto e
d:
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	ay = 0
	if H == ay {
		aH = G
		aI = ay
		aJ = c
		aK = ay
		aL = I
		goto D
	}
	az = G
	aj = H
	aA = c
	aB = ay
	aC = I
	goto B
x:
	G = 0
	H = bl
	C = bm
	I = bn
	goto d
ai:
	bl = 0
	bm = f
	bn = 249
	goto x
j:
	gr = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[12])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dJ == 0 {
		goto bp
	}
	gt = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, p, dI)
	a = m.M
	h = gt
bq:
	if h != 0 {
		goto br
	}
	w = 250
	goto a
aH:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aj
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c4, fU)
	a = m.M
	if fV != 0 {
		goto bs
	}
	w = 249
	goto a
aj:
	c5 = Fn2273(m, be)
	a = m.M
	if c5 != 0 {
		u = c5
		goto N
	}
	w = 249
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aI:
	fZ = m.Env.PyObject_GetAttr(m, u, c6)
	a = m.M
	f = fZ
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	db = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bf, f1)
	a = m.M
	if ah == 0 {
		goto bt
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		v = ah
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	v = ah
al:
	f5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[13])))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dg == 0 {
		goto bu
	}
	f7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, v, df)
	a = m.M
	g = f7
bv:
	U = 249
	if g != 0 {
		goto bw
	}
	G = v
	H = 0
	C = f
	I = U
	goto d
bt:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dd, f3)
	a = m.M
	if f4 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	de = Fn2273(m, bf)
	a = m.M
	if de == 0 {
		goto ai
	}
	v = de
	goto al
bu:
	f8 = m.Env.PyObject_GetAttr(m, v, df)
	a = m.M
	g = f8
	goto bv
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	f9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[14])))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ga)+64))
	if dk == 0 {
		goto by
	}
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+14230)
	a = m.M
	if gc != 0 {
		bl = g
		bm = f
		bn = U
		goto x
	}
	bg = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, g, dj, bg)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		bi = dl
		goto an
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		G = bg
		H = g
		C = f
		I = U
		goto d
	}
	ge = m.G1
	gf = m.G24
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+53211)
	a = m.M
	G = bg
	H = g
	C = f
	I = U
	goto d
an:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bz
	}
	G = bi
	H = 0
	C = f
	I = U
	goto d
by:
	bh = 0
	dm = m.Env.PyObject_Call(m, g, dj, bh)
	a = m.M
	if dm == bh {
		G = bh
		H = g
		C = f
		I = U
		goto d
	}
	bi = dm
	goto an
bz:
	gh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bi
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G32
	if gi == gj {
		goto bA
	}
	W = 0
	dt = b + 100
	ai = f
	du = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	dv = 0
	k = Fn2257(m, ai, dt, du, dv)
	a = m.M
	if W == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	if k != 0 {
		goto bC
	}
	w = 249
	goto a
bA:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
bD:
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq + 1
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	W = bk
	dt = b + 96
	ai = bj
	du = 2
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = m.G11
	if gk != gl {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dC <= au {
		goto as
	}
	if au <= dC>>1 {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gm+au<<2))) = k
k:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dH
	if dH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
bF:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gq, b+96, int32(-2147483646), int32(0))
	a = m.M
	if av != 0 {
		goto bH
	}
	J = k
	K = 248
	goto e
as:
	gn = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= gn {
		goto k
	}
	J = k
	K = 248
	goto e
bH:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto k
bp:
	gu = m.Env.PyObject_GetAttr(m, p, dI)
	a = m.M
	h = gu
	goto bq
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G11
	if gv != gw {
		goto bI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK <= aw {
		goto at
	}
	if aw <= dK>>1 {
		goto at
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+aw<<2))) = h
l:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	gB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[16])))
	if F == 0 {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dR + 1
bM:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[17])))
	dS = m.Env.PyObject_VectorcallMethod(m, gD, b+96, int32(-2147483647), F)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if dS != 0 {
		al = dS
		am = c
		goto F
	}
	w = 251
	goto a
bI:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+96, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto bN
	}
	J = h
	K = 250
	goto e
at:
	gy = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= gy {
		goto l
	}
	J = h
	K = 250
	goto e
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bL:
	bl = 0
	bm = c
	bn = 251
	goto x
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, z, A, G, B, aC, aD, i, s, aE, aF, aG, t int32
	var H, c, aH, I, aI, J, aJ, u, aK, aL, aM, K, L, aN, k, N int32
	var O, aO, aP, P, aQ, Q, aR, aS, e, l, R, v, S, aT, T, U int32
	var f, aU, aV, V, W, X, Y, j, Z, aW, n, aX, aY, aZ, a0, a1 int32
	var d, aa, ab, ac, ad, a2, a3, ae, o, af, ag, ah, ai, aj, C, D int32
	var w, ak, g, a4, al, a5, am, a6, a7, an, x, ao, ap, aq, ar, a8 int32
	var as, a9, at, ba, bb, E, au, av, h, aw, p, y, ax, ay, az, q int32
	var bc, r int64
	_, _, _ = aG, aM, aU
	F = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aB = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+106922, b)
	a = m.M
b:
	az = m.G1
	Fn2266(m, az+25248, 372, az+777)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
j:
	if k != 0 {
		goto t
	}
	h = 374
a:
	aw = m.G1
	Fn2266(m, aw+25248, h, aw+777)
	a = m.M
	p = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	k = aN
	goto j
w:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto v
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	k = aJ
	goto j
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	c = t
	goto e
i:
	B = 0
	aC = m.G1
	aD = Fn2356(m, l3, l1+l2<<2, b+64, B, b+76, l2, z, aC+25320, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106922, b+32)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aO = m.G5
	if k != aO {
		goto d
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto z
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aR
A:
	l = 375
	if e == 0 {
		h = l
		goto a
	}
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	if S < 1 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aT != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))) = U
	f = *(*int32)(unsafe.Add(a, uint32(T+927364+U<<2)+1704))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aU = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
B:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	aW = m.G2
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	d = Fn2387(m, aX, aW+1109, aY, j, aZ, a0, a1)
	a = m.M
	if d == 0 {
		o = j
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G13
	if a2 != a3 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 1073741823 {
		goto E
	}
	g = d
g:
	a4 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if am == 0 {
		goto F
	}
	a6 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = a6
G:
	if 0 <= an {
		goto H
	}
	x = g
I:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		h = l
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap == 0 {
		av = x
		goto o
	}
	h = l
	goto a
o:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = l
	goto a
J:
	if 1073741823 < C {
		h = l
		goto a
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		h = l
		goto a
	}
	av = d
	goto o
d:
	a8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[19])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if at == 0 {
		goto K
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	E = ba
L:
	if E != 0 {
		p = E
		goto u
	}
	h = 377
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aS
	goto A
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	if 1073741823 < D {
		g = w
		goto g
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto g
D:
	aj = m.Env.PySequence_Tuple(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto J
	}
	D = C
	w = aj
	goto p
E:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	D = ai
	w = d
	goto p
f:
	af = m.G1
	Fn2266(m, af+34888, 375, af+777)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	x = e
	goto I
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		j = V
		goto B
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto f
F:
	a7 = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = a7
	goto G
K:
	bb = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	E = bb
	goto L
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fu, b, bQ, aq, bR, a4, bS, a5, bT, a6, bU, a7, fv, fw, a8 int32
	var bV, a9, bW, ba, bX, ar, fx, fy, fz, bb, fA, fB, bY, bZ, bc, bd int32
	var fC, be, bf, K, L, fD, fE, fF, fG, b0, fH, N, b1, z, fI, fJ int32
	var b2, c, b3, b4, b5, fK, fL, fM, T, fN, fO, b6, b7, A, b8, fP int32
	var fQ, fR, b9, ca, cb, fS, fT, cc, fU, fV, fW, f, cd, fX, ce, fY int32
	var cf, fZ, f0, O, U, f1, f2, as, cg, ch, ci, cj, ck, cl, cm, cn int32
	var f3, co, f4, cp, f5, f6, P, cq, cr, f7, e, cs, f8, f9, ga, ct int32
	var cu, gb, cv, gc, cw, gd, ge, g, bg, at, cx, gf, gg, cy, cz, cA int32
	var au, gh, cB, gi, bh, av, aw, ax, cC, ay, j, V, cD, cE, h, q int32
	var i, gj, gk, cF, gl, bi, cG, bj, cH, bk, cI, bl, cJ, cK, gm, gn int32
	var gp, bm, cL, cM, cN, cO, cP, cQ, cR, gq, gr, gs, cS, cT, d, az int32
	var cU, gt, gu, cV, cW, aA, cX, gv, cY, bn, cZ, c0, W, gw, gx, gy int32
	var gz, bo, c1, c2, gA, gB, gC, aB, c3, bp, c4, c5, c6, bq, X, Y int32
	var c7, c8, k, c9, da, db, gD, br, B, Z, dc, gE, gF, dd, de, df int32
	var dg, dh, r, s, di, dj, dk, dl, dm, gG, bs, gH, aa, dn, do, gI int32
	var gJ, gK, dp, t, gL, dq, gM, dr, gN, gO, u, bt, ds, dt, gP, gQ int32
	var bu, bv, du, dv, dw, dx, ab, dy, Q, dz, dA, l, dB, dC, dD, dE int32
	var aC, dF, dG, gR, gS, v, dH, bw, dI, dJ, dK, dL, gT, bx, gU, ac int32
	var dM, dN, gV, gW, gX, dO, w, gY, dP, gZ, dQ, g0, g1, x, dR, dS int32
	var g2, g3, by, bz, dT, dU, dV, dW, R, dX, ad, dY, dZ, S, d0, d1 int32
	var d2, d3, d4, d5, g4, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, aD, ae, af, ag, ah, ai, em, en, eo, ep, g5 int32
	var eq, er, g6, g7, g8, es, aE, aF, aG, aH, aI, aJ, aK, aj, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, aL, eC, eD, eE, eF, ak, eG, eH, eI int32
	var eJ, eK, eL, eM, bA, bB, bC, bD, bE, bF, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, aM, bG, bH, bI, aN, bJ, bK, bL, bM, bN, bO int32
	var eY, eZ, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e0, e1, C, D, E int32
	var F, G, H, I, J, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, n, o, p, fe, al, am, y, ff, fg, aX, fh, fi, aY, fj, fk int32
	var aZ, fl, fm, an, a0, g9, ha, hb, a1, fn, fo, a2, fp, fq, a3, fr int32
	var fs, ft, ao, ap int32
	var hc, hd int64
	_, _, _, _, _ = fz, gz, gC, g8, hb
	bP = 0
	fu = m.G0
	b = fu - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bQ = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hd
	if l3 == bP {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto J
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29282
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ar+106922, b+48)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto l
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fq
	if fq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 == 0 {
		goto m
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto m
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	ft = m.G1
	Fn2266(m, ft+65084, 444, ft+777)
	a = m.M
	ao = 0
	ap = b
g:
	m.G0 = ap + 144
	return ao
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0 + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0 + 29282
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, a0+106922, b+80)
	a = m.M
	goto e
aF:
	an = L + 2
	goto b
aG:
	an = L + 3
	goto b
aH:
	an = l2 + bd
	goto b
h:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
aI:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fH
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	b2 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483646), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if c != 0 {
		goto aJ
	}
	n = b2
	o = b
	p = 446
a:
	fe = m.G1
	Fn2266(m, fe+65084, p, fe+777)
	a = m.M
	al = 0
	am = n
	y = o
aK:
	if am == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if aX == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if aY == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if aZ == 0 {
		ao = al
		ap = y
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		ao = al
		ap = y
		goto g
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		ao = al
		ap = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ao = al
	ap = y
	goto g
N:
	bY = 3
	bZ = l2 & bY
	if bZ == bY {
		bf = l2
		goto aL
	}
	bc = b + 128 + l2<<2
	bd = 0
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fC == 0 {
		goto aH
	}
	be = bd + 1
	if bZ^be != 3 {
		bc = bc + 4
		bd = be
		goto aM
	}
	bf = l2 + be
aL:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 128 + bf<<2
	L = bf
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if fD == 0 {
		an = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fE != 0 {
		goto aO
	}
	an = L + 1
	goto b
aC:
	bb = 0
	fA = m.G1
	fB = Fn2356(m, l3, bR, b+112, bb, b+128, l2, aq, fA+65172, bb)
	a = m.M
	if fB < bb {
		goto e
	}
	goto N
J:
	if l2 != 3 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto h
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = 0
	fv = m.G1
	fw = Fn2356(m, l3, bR, b+112, a7, b+128, l2, aq, fv+65172, a7)
	a = m.M
	if fw < a7 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto N
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto K
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a4
	goto L
aO:
	fF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fF == 0 {
		goto aF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fG == 0 {
		goto aG
	}
	b0 = L + 4
	if b0 != 3 {
		K = K + 16
		L = b0
		goto aN
	}
	goto h
aJ:
	b5 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[31])))
	fM = m.Env.PyObject_SetItem(m, z, fL, c)
	a = m.M
	if b5 <= fM {
		goto aV
	}
	bC = b5
	bD = c
	bE = 0
	bF = 446
O:
	eN = 0
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
aW:
	eS = eN
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = 0
aX:
	aM = 0
	bG = eS
	bH = aM
	bI = eT
	aN = eU
	bJ = eV
	bK = aM
	bL = eW
	bM = aM
	bN = aM
	bO = eX
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto P
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	if eZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	if bJ == 0 {
		C = bG
		D = bH
		E = bI
		F = bK
		G = bL
		H = bM
		I = bN
		J = bO
		goto q
	}
	aO = bG
	aP = bH
	aQ = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	aV = bN
	aW = bO
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e1
	if e1 != 0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aO
	D = aP
	E = aQ
	F = aS
	G = aT
	H = aU
	I = aV
	J = aW
q:
	if C == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto s
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto t
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if D == 0 {
		n = E
		o = b
		p = G
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		n = E
		o = b
		p = G
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		n = E
		o = b
		p = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	o = b
	p = G
	goto a
aV:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	if T == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G33
	if fN != fO {
		goto a0
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		A = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	A = c
Q:
	b8 = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[32])))
	fR = m.Env.PyObject_SetItem(m, z, fQ, A)
	a = m.M
	if b8 <= fR {
		goto a1
	}
	bC = c
	bD = A
	bE = b8
	bF = 447
	goto O
a0:
	b7 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b7 != 0 {
		A = b7
		goto Q
	}
	n = c
	o = b
	p = 447
	goto a
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = m.G9
	fT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[33])))
	if cb == fS {
		goto a2
	}
	fU = m.G10
	if cb != fU {
		goto a3
	}
a2:
	fV = Fn2392(m, z, cc)
	a = m.M
	f = fV
a4:
	if f == 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
a5:
	fX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[34])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cf == 0 {
		goto a6
	}
	fZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	O = fZ
a7:
	if O != 0 {
		goto a8
	}
	U = 0
	aO = f
	aP = U
	aQ = c
	aR = f
	aS = U
	aT = 448
	aU = U
	aV = U
	aW = U
	goto aZ
a3:
	fW = m.Env.PyObject_GetItem(m, z, cc)
	a = m.M
	f = fW
	goto a4
S:
	n = c
	o = b
	p = 448
	goto a
a6:
	f0 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	O = f0
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	as = m.Env.PyObject_VectorcallMethod(m, f2, b+112, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if as == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	f3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[36])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cp == 0 {
		goto a9
	}
	f5 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	P = f5
ba:
	if P != 0 {
		goto bb
	}
	n = c
	o = b
	p = 449
	goto a
a9:
	f6 = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	P = f6
	goto ba
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	f7 = m.G5
	e = m.Env.PyDict_New(m)
	a = m.M
	if P != f7 {
		goto bc
	}
	if e != 0 {
		goto bd
	}
	n = c
	o = b
	p = 450
	goto a
x:
	bC = c
	bD = e
	bE = bA
	bF = bB
	goto O
Y:
	if ak == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	bG = eE
	bH = eF
	bI = c
	aN = e
	bJ = eG
	bK = eH
	bL = eI
	bM = eJ
	bN = eK
	bO = j
	goto aY
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eE = eu
	eF = ev
	ak = ex
	eG = ey
	eH = ez
	eI = eA
	eJ = eB
	eK = ew
	goto Y
z:
	aj = 0
	et = 455
	if i == aj {
		eE = aH
		eF = aj
		ak = h
		eG = aI
		eH = aJ
		eI = et
		eJ = aK
		eK = aj
		goto Y
	}
	eu = aH
	ev = aj
	ew = aj
	ex = h
	ey = aI
	ez = aJ
	eA = et
	eB = aK
	aL = i
	goto Z
i:
	aH = aE
	aI = 0
	aJ = aF
	aK = aG
	goto z
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	g5 = Fn2359(m)
	a = m.M
	if g5 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	eq = m.G1
	if B != 0 {
		goto bf
	}
	er = 29282
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq + er
	g6 = m.G34
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eq+55781, b+32)
	a = m.M
be:
	es = 0
	aH = es
	aI = B
	aJ = 0
	aK = es
	goto z
c:
	em = 0
	eu = ae
	ev = af
	ew = ag
	ex = s
	ey = ah
	ez = em
	eA = ai
	eB = em
	aL = r
	goto Z
ad:
	aD = 0
	ae = aD
	af = aD
	ag = aD
	ah = aD
	ai = 453
	goto c
ae:
	ae = ei
	af = 0
	ag = ej
	ah = ek
	ai = el
	goto c
af:
	ei = ef
	ej = eg
	ek = 0
	el = eh
	goto ae
ag:
	ee = 0
	ei = ee
	ej = aC
	ek = ee
	el = bt
	goto ae
ah:
	ef = v
	eg = aC
	eh = 454
	goto af
d:
	ea = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < eb {
		ed = ea
		goto bh
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = eb + 1
	ed = ec
bh:
	al = ed
	am = c
	y = b
	goto aK
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
bc:
	if e != 0 {
		goto bi
	}
	n = c
	o = b
	p = 453
	goto a
bd:
	cs = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[36])))
	ga = m.Env.PyObject_SetItem(m, z, f9, e)
	a = m.M
	if !(cs <= ga) {
		bA = cs
		bB = 450
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		goto ai
	}
	goto d
bi:
	gb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[36])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cw == 0 {
		goto bj
	}
	gd = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	g = gd
bk:
	bg = 455
	at = 0
	if g == at {
		bA = at
		bB = bg
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G11
	if cx == gf {
		goto bl
	}
	gg = m.G13
	if cx != gg {
		goto bm
	}
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy <= 1073741823 {
		goto bn
	}
	ay = 0
	j = g
	V = 0
A:
	cD = b + 116
	cE = 0
	h = cE
	q = ay
	i = cE
B:
	if V != 0 {
		goto bo
	}
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gj != gk {
		goto bp
	}
	if cF <= q {
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gl+q<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG < 1073741824 {
		bk = bi
		cI = cG
		goto aj
	}
	bl = bi
ak:
	d = bl
	az = q + 1
bq:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G13
	if cU == gt {
		goto br
	}
	gu = m.G11
	if cU != gu {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != 2 {
		W = cV
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		cY = cW
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX + 1
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gv
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cZ <= 1073741823 {
		c5 = cZ
		c6 = aA
		bq = bn
		goto am
	}
	X = aA
	Y = bn
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		r = X
		s = Y
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 == 0 {
		df = d
		dg = X
		dh = Y
		goto ao
	}
	r = X
	s = Y
k:
	if i == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dm = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[37])))
	gH = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bs, gH)
	a = m.M
	if aa == 0 {
		goto bu
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		t = aa
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn + 1
	t = aa
ap:
	gL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[38])))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dr == 0 {
		goto bv
	}
	gN = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, t, dq)
	a = m.M
	u = gN
bw:
	bt = 453
	if u != 0 {
		goto bx
	}
	ef = 0
	eg = t
	eh = bt
	goto af
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	g = ge
	goto bk
aq:
	if 1073741823 < bh {
		ay = av
		j = aw
		V = ax
		goto A
	}
	cC = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		ay = av
		j = aw
		V = ax
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = av
	j = aw
	V = ax
	goto A
bm:
	au = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if au != 0 {
		goto by
	}
	eN = g
	eO = c
	eP = e
	eQ = at
	eR = bg
	goto aW
bn:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	cA = 0
	bh = cz
	av = cA
	aw = g
	ax = cA
	goto aq
by:
	gh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cB == 0 {
		eS = g
		eT = c
		eU = e
		eV = at
		eW = bg
		eX = au
		goto aX
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = gi
	av = -1
	aw = au
	ax = cB
	goto aq
j:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	if i == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cR = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[36])))
	gs = m.Env.PyObject_SetItem(m, z, gr, e)
	a = m.M
	if cR <= gs {
		goto bz
	}
	bA = cR
	bB = 453
	goto x
bo:
	cJ = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cJ != 0 {
		d = cJ
		az = q
		goto bq
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto j
	}
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = Fn2288(m, cK, gn)
	a = m.M
	if gp != 0 {
		goto bA
	}
	bm = 0
	aE = bm
	aF = bm
	aG = bm
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI + 1
	bl = bk
	goto ak
bp:
	if cF <= q {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+16+q<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		bl = bj
		goto ak
	}
	bk = bj
	cI = cH
	goto aj
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto d
	}
	goto ai
ao:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	r = dg
	s = dh
	goto k
bB:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	B = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B != 0 {
		goto bC
	}
	en = 0
	goto ab
at:
	c9 = 0
	aE = d
	aF = c9
	aG = c9
	goto i
bs:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
	X = c6
	Y = bq
	goto an
bD:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3 + 1
bE:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c4 {
		X = aB
		Y = bp
		goto an
	}
	c5 = c4
	c6 = aB
	bq = bp
	goto am
al:
	if W < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+107006, b)
	a = m.M
	goto at
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 2 {
		goto bD
	}
	W = c0
	goto al
bF:
	bo = 0
	if !(bo <= W) {
		aE = d
		aF = bo
		aG = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	c1 = m.G1
	if W != 0 {
		goto bG
	}
	c2 = 29282
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + c2
	gA = m.G34
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, c1+55781, b+16)
	a = m.M
	aE = d
	aF = bo
	aG = 0
	goto i
bG:
	c2 = 107542
	goto bH
bC:
	Z = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Z == 0 {
		en = 1
		goto ab
	}
	dc = 0
	gE = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gF = Fn2357(m, gE)
	a = m.M
	if gF < dc {
		aH = dc
		aI = B
		aJ = Z
		aK = k
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		r = B
		s = Z
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		r = B
		s = Z
		goto k
	}
	df = k
	dg = B
	dh = Z
	goto ao
bu:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bI
	}
	gI = m.G20
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, do, gJ)
	a = m.M
	if gK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dp = Fn2273(m, bs)
	a = m.M
	if dp == 0 {
		goto ad
	}
	t = dp
	goto ap
bv:
	gO = m.Env.PyObject_GetAttr(m, t, dq)
	a = m.M
	u = gO
	goto bw
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gQ = m.G32
	if gP == gQ {
		goto bJ
	}
	ab = u
	dy = -2147483647
	Q = 0
	dz = cD
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	dA = 0
	l = Fn2257(m, ab, dz, dy, dA)
	a = m.M
	if Q == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	aC = 0
	if l == aC {
		goto ag
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dF + 1
bL:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	v = m.Env.PyObject_VectorcallMethod(m, gS, b+112, int32(-2147483647), dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dH {
		goto H
	}
	bw = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dJ = bw
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto H
	}
	dJ = dI
bM:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if v == 0 {
		goto ag
	}
	dL = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[37])))
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bx, gU)
	a = m.M
	if ac == 0 {
		goto bN
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dM {
		w = ac
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM + 1
	w = ac
aw:
	gY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[38])))
	gZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dQ == 0 {
		goto bO
	}
	g0 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, w, dP)
	a = m.M
	x = g0
bP:
	if x != 0 {
		goto bQ
	}
	ae = v
	af = w
	ag = aC
	ah = 0
	ai = 454
	goto c
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	ab = bu
	dy = 2
	Q = bv
	dz = b + 112
	goto bK
bN:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bT
	}
	gV = m.G20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dN, gW)
	a = m.M
	if gX == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dO = Fn2273(m, bx)
	a = m.M
	if dO == 0 {
		goto ah
	}
	w = dO
	goto aw
bO:
	g1 = m.Env.PyObject_GetAttr(m, w, dP)
	a = m.M
	x = g1
	goto bP
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bU
	}
	R = 0
	dX = -2147483647
	ad = x
	dY = cD
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dZ = 0
	S = Fn2257(m, ad, dY, dX, dZ)
	a = m.M
	if R == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	d4 = 0
	if S != 0 {
		goto bW
	}
	d5 = 0
	ae = v
	af = d4
	ag = d5
	ah = d5
	ai = 454
	goto c
bU:
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dT + 1
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	R = bz
	dX = 2
	ad = by
	dY = b + 112
	goto bV
bW:
	g4 = m.Env.PyDict_SetItem(m, e, v, S)
	a = m.M
	if g4 != 0 {
		ae = v
		af = d4
		ag = 0
		ah = S
		ai = bt
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		h = s
		q = az
		i = r
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		h = s
		q = az
		i = r
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = s
	q = az
	i = r
	goto B
bf:
	er = 107542
	goto bg
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, bk, bl, b6, bm, b7, bn, b8, bo, b9, bp, fH, fI int32
	var ca, fJ, aO, cb, aP, cc, fK, cd, fL, ce, aQ, fM, bq, fN, br, aR int32
	var cf, cg, aS, ch, bs, bt, bu, ci, bv, cj, fO, aT, ck, bw, fP, cl int32
	var fQ, cm, az, fR, cn, co, fS, fT, fU, p, B, ac, q, g, cp, bx int32
	var cq, cr, cs, fV, by, ct, fW, fX, aA, cu, fY, C, cv, fZ, f0, l int32
	var cw, cx, cy, cz, cA, bz, cB, f1, f2, cC, cD, cE, cF, cG, aU, cH int32
	var f3, cI, f4, bA, aV, aW, aX, cJ, aY, e, aB, cK, cL, ad, ae, c int32
	var af, h, D, i, f5, f6, cM, f7, bB, cN, bC, cO, cP, bD, bE, cQ int32
	var cR, f8, f9, ga, cS, cT, cU, cV, gb, gc, ag, cW, cX, cY, cZ, c0 int32
	var c1, gd, ge, c2, c3, c4, f, E, c5, gf, gg, c6, c7, aZ, c8, gh int32
	var c9, bF, da, db, aC, gi, gj, gk, gl, dc, dd, de, gm, gn, gp, a0 int32
	var df, bG, dg, dh, di, bH, aD, aE, dj, dk, n, dl, dm, gq, bI, F int32
	var aF, gr, gs, dn, do, dp, dq, dr, d, j, ds, dt, du, dv, dw, dx int32
	var gt, gu, G, dy, dz, dA, dB, gv, gw, ah, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gx, gy, gz, gA, dL, dM, dN, gB, dO, gC, bJ, gD, aG int32
	var dP, dQ, gE, gF, gG, dR, r, gH, gI, bK, bL, dS, dT, dU, dV, aH int32
	var ai, dW, dX, a1, dY, dZ, d0, d1, d2, d3, gJ, bM, gK, aI, d4, d5 int32
	var gL, gM, gN, d6, s, gO, d7, gP, d8, gQ, gR, o, d9, ea, eb, ec int32
	var gS, bN, gT, aJ, ed, ee, gU, gV, gW, ef, t, gX, gY, bO, bP, eg int32
	var eh, ei, ej, ek, aK, aj, el, bQ, em, en, eo, ep, ak, eq, er, gZ int32
	var g0, bR, bS, es, et, eu, ev, al, ew, ex, aL, a2, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bT, eO, eP, eQ int32
	var eR, eS, g1, eT, eU, g2, g3, g4, bU, bV, bW, bX, bY, bZ, eV, am int32
	var an, ao, ap, aq, ar, as, at, eW, eX, b0, b1, b2, b3, b4, b5, a3 int32
	var a4, a5, a6, a7, a8, a9, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, e9 int32
	var fa, W, X, Y, Z, aa, ab, fb, fc, fd, fe, v, w, x, y, z int32
	var A, ff, au, av, aw, ax, ay, fg, fh, fi, fj, fk, fl, k, u, ba int32
	var fm, fn, bb, fo, fp, bc, fq, fr, bd, fs, ft, fu, be, g5, g6, g7 int32
	var bf, fv, fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, aM, aN int32
	var fE, g8, g9 int64
	_, _, _, _, _, _ = fR, fU, gl, gp, g4, g7
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	g8 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	if l3 == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 52064
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29282
	fR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aC
	}
	cn = az + 7868
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	if l2 < 2 {
		goto aE
	}
	co = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, az+106922, b)
	a = m.M
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	fD = m.G1
	Fn2591(m, fD+52042, 796, fD+2886)
	a = m.M
	aM = b
	aN = 0
g:
	m.G0 = aM + 160
	return aN
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 52064
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 29282
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, be+106922, b+80)
	a = m.M
	goto l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cp = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if q <= cp {
		goto aG
	}
	bx = 0
	v = b
	w = q
	x = 804
	y = bx
	z = bx
	A = bx
a:
	ff = m.G1
	Fn2591(m, ff+52042, x, ff+2886)
	a = m.M
	au = v
	av = w
	aw = y
	ax = z
	ay = A
M:
	if aw == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if ax == 0 {
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if ay == 0 {
		k = au
		u = av
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		k = au
		u = av
		goto c
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fl
	if fl != 0 {
		k = au
		u = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = au
	u = av
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if ba == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bb == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if bc == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bd == 0 {
		aM = k
		aN = u
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		aM = k
		aN = u
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		aM = k
		aN = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aM = k
	aN = u
	goto g
G:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto N
	case 1:
		cg = br
		goto O
	case 2:
		goto aH
	default:
		goto aB
	}
H:
	bp = 0
	fH = m.G1
	fI = Fn2694(m, l3, l1+l2<<2, b+112, bp, b+144, l2, bk, fH+52064, bp)
	a = m.M
	if fI < bp {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aP = ca
		goto aI
	}
	fJ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[43])))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = aO
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc != 0 {
		aQ = cc
		goto aK
	}
	fK = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cd {
		goto aL
	}
	fL = m.G26
	*(*int32)(unsafe.Add(a, uint32(fL))) = cd + 1
aL:
	ce = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	aQ = ce
aK:
	if 1 < uint32(l2) {
		p = aP
		B = aQ
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fM == 0 {
		fu = l2
		goto L
	}
	bq = l2 + 1
	if bq == 2 {
		p = aP
		B = aQ
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+144+bq<<2)))
	if fN == 0 {
		fu = bq
		goto L
	}
	p = aP
	B = aQ
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	goto J
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	goto K
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if bs != 0 {
		bw = bs
		goto aS
	}
	fO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	bw = aT
aS:
	if bt != 0 {
		p = bw
		B = bt
		goto b
	}
	fP = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cl {
		goto aU
	}
	fQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cl + 1
aU:
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	p = bw
	B = cm
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ch + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	bs = aS
	bt = cg
	goto N
aH:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	cg = aR
	goto O
aC:
	cn = az + 8549
	goto aD
aE:
	co = 2
	goto aF
aG:
	if cp != 0 {
		goto aX
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		k = b
		u = cq
		goto c
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	k = b
	u = cs
	goto c
aX:
	fV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[44])))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		aA = by
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[44])))
	aA = fX
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[45])))
	if C != 0 {
		goto a0
	}
	cA = g
a1:
	bz = 0
	b0 = cA
	b1 = bz
	b2 = bz
	b3 = bz
	b4 = aA
a2:
	b5 = 0
	if b0 == b5 {
		goto a3
	}
	a3 = b0
	a4 = 0
	a5 = b1
	a6 = b4
	a7 = b2
	a8 = b3
	a9 = b5
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY <= 1073741823 {
		goto a5
	}
	H = a4
	I = a5
	J = 807
	K = a6
	L = a7
	N = a8
	O = a9
d:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		goto u
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
h:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	W = P
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
u:
	if W == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if ab == 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = b
	w = q
	x = X
	y = Y
	z = Z
	A = aa
	goto a
a3:
	H = 0
	I = b1
	J = 807
	K = b4
	L = b2
	N = b3
	O = b5
	goto d
P:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	H = e2
	I = e3
	J = e4
	K = e5
	L = e6
	N = e7
	O = e8
	goto d
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G11
	if cB == f1 {
		goto a7
	}
	f2 = m.G13
	if cB != f2 {
		goto a8
	}
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if cC <= 1073741823 {
		goto a9
	}
	aY = 0
	e = l
	aB = 0
w:
	cK = b + 112 | 4
	cL = 0
	ad = cL
	ae = aY
	c = aA
	af = cL
e:
	h = ad
	D = ae
	i = af
ba:
	if aB != 0 {
		goto bb
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5 != f6 {
		goto bc
	}
	if cM <= D {
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f7+D<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cN < 1073741824 {
		cP = cN
		bD = bB
		goto Q
	}
	bE = bB
R:
	f = bE
	E = D + 1
bd:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G13
	if c5 == gf {
		goto be
	}
	gg = m.G11
	if c5 != gg {
		goto bf
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 != 2 {
		aC = c6
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		c9 = c7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c8 + 1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = gh
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bF)))
	if da <= 1073741823 {
		dh = aZ
		di = da
		bH = bF
		goto T
	}
	aD = aZ
	aE = bF
U:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		d = aD
		j = aE
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk == 0 {
		dp = aD
		dq = f
		dr = aE
		goto V
	}
	d = aD
	j = aE
j:
	if h == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	G = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if G != 0 {
		goto bi
	}
	bT = 808
X:
	eO = 0
	eP = bT
bj:
	P = eO
	Q = e
	R = eP
	S = c
	T = d
	U = j
	V = 0
	goto h
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cv + 1
bk:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[47])))
	l = m.Env.PyObject_VectorcallMethod(m, f0, b+112, int32(-2147483647), C)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	if l != 0 {
		goto a6
	}
	cA = 0
	goto a1
k:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		H = an
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX == 0 {
		e1 = am
		e2 = an
		e3 = ao
		e4 = ap
		e5 = aq
		e6 = ar
		e7 = as
		e8 = at
		goto P
	}
	H = an
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	goto d
z:
	eV = 0
	am = bU
	an = eV
	ao = bV
	ap = bW
	aq = bX
	ar = bY
	as = bZ
	at = eV
	goto k
aa:
	if 1073741823 < bA {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	cJ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aY = aV
	e = aW
	aB = aX
	goto w
a8:
	cF = 807
	cG = 0
	aU = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aU != 0 {
		goto bl
	}
	cH = 0
	bU = l
	bV = cH
	bW = cF
	bX = aA
	bY = cG
	bZ = cH
	goto z
a9:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 0
	bA = cD
	aV = cE
	aW = l
	aX = cE
	goto aa
bl:
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	if cI == 0 {
		bU = l
		bV = aU
		bW = cF
		bX = aA
		bY = cG
		bZ = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = f4
	aV = -1
	aW = aU
	aX = cI
	goto aa
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	g1 = Fn2729(m)
	a = m.M
	if g1 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eT = m.G1
	if F != 0 {
		goto bn
	}
	eU = 29282
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT + eU
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eT+55781, b+64)
	a = m.M
bm:
	b0 = F
	b1 = e
	b2 = h
	b3 = i
	b4 = c
	goto a2
ad:
	eN = 0
	am = eL
	an = eN
	ao = e
	ap = eM
	aq = c
	ar = d
	as = j
	at = eN
	goto k
ae:
	am = eH
	an = eI
	ao = e
	ap = eJ
	aq = c
	ar = d
	as = j
	at = eK
	goto k
A:
	bT = 810
	goto X
B:
	bT = 812
	goto X
bp:
	P = 0
	Q = e
	R = 813
	S = c
	T = d
	U = j
	V = o
	goto h
bq:
	gx = m.G26
	if c == gx {
		goto af
	}
	gy = m.G14
	if c == gy {
		goto af
	}
	gz = m.G5
	if c != gz {
		goto br
	}
af:
	gA = m.G26
	dN = base.B2i32(c == gA)
bs:
	gB = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[48])))
	if dN != 0 {
		goto bt
	}
	gC = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[49])))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bJ, gD)
	a = m.M
	if aG == 0 {
		goto bu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		r = aG
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP + 1
	r = aG
ag:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gI = m.G32
	if gH == gI {
		goto bv
	}
	aH = r
	ai = 0
	dW = -2147483645
	dX = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	a1 = Fn2583(m, aH, dX, dW)
	a = m.M
	if ai == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if a1 == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	eG = a1
bx:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = d
	ae = E
	c = eG
	af = j
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, gc, b+112, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if ag != 0 {
		goto bz
	}
	v = b
	w = q
	x = 814
	y = c
	z = h
	A = i
	goto a
bb:
	cQ = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		f = cQ
		E = D
		goto bd
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto i
	}
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn2615(m, cR, f9)
	a = m.M
	if ga != 0 {
		goto bA
	}
	cS = 0
	P = cS
	Q = e
	R = 807
	S = c
	T = h
	U = i
	V = cS
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
	bE = bD
	goto R
bc:
	if cM <= D {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		bE = bC
		goto R
	}
	cP = cO
	bD = bC
	goto Q
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	cY = 0
	cZ = Fn2746(m, c, ag)
	a = m.M
	if !(cY <= cZ) {
		P = cY
		Q = ag
		R = 814
		S = c
		T = h
		U = i
		V = 0
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ak:
	if cZ == 0 {
		goto al
	}
	gd = m.Env.PyObject_DelItem(m, g, p)
	a = m.M
	if 0 <= gd {
		goto bB
	}
	v = b
	w = q
	x = 815
	y = c
	z = h
	A = i
	goto a
al:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = b
		av = c2
		aw = c
		ax = h
		ay = i
		goto M
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = b
	av = c4
	aw = c
	ax = h
	ay = i
	goto M
bB:
	ge = m.Env.PyObject_SetItem(m, g, p, c)
	a = m.M
	if 0 <= ge {
		goto al
	}
	v = b
	w = q
	x = 816
	y = c
	z = h
	A = i
	goto a
V:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	d = dp
	j = dr
	goto j
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	F = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F != 0 {
		goto bD
	}
	eQ = 0
	goto ab
an:
	bU = f
	bV = e
	bW = 807
	bX = c
	bY = h
	bZ = i
	goto z
bf:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bC
	}
	goto an
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = di + 1
	aD = dh
	aE = bH
	goto U
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= dg {
		aD = a0
		aE = bG
		goto U
	}
	dh = a0
	di = dg
	bH = bG
	goto T
S:
	if aC < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gi = m.G1
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+107006, b+32)
	a = m.M
	goto an
be:
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if db == 2 {
		goto bE
	}
	aC = db
	goto S
bG:
	dc = 0
	if aC < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dd = m.G1
	if aC == 1 {
		goto bI
	}
	de = 29282
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd + de
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dd+55781, b+48)
	a = m.M
bH:
	am = f
	an = dc
	ao = e
	ap = 807
	aq = c
	ar = h
	as = i
	at = 0
	goto k
bI:
	de = 107542
	goto bJ
bD:
	aF = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		eQ = 1
		goto ab
	}
	gr = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gs = Fn2728(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		a3 = F
		a4 = aF
		a5 = e
		a6 = c
		a7 = h
		a8 = i
		a9 = n
		goto a4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		d = F
		j = aF
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		d = F
		j = aF
		goto j
	}
	dp = F
	dq = n
	dr = aF
	goto V
bi:
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA + 1
bK:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	ah = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dE = 808
	if ah == 0 {
		eL = G
		eM = dE
		goto ad
	}
	dF = 0
	dG = Fn2746(m, G, ah)
	a = m.M
	if dG < dF {
		eH = G
		eI = ah
		eJ = dE
		eK = dF
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if dG == 0 {
		h = d
		D = E
		i = j
		goto ba
	}
	goto bq
br:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bs
	}
	eO = dL
	eP = 809
	goto bj
D:
	goto bp
bt:
	gJ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[51])))
	gK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bM, gK)
	a = m.M
	if aI == 0 {
		goto bL
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		s = aI
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4 + 1
	s = aI
ar:
	gO = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[52])))
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d8 == 0 {
		goto bM
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, s, d7)
	a = m.M
	o = gQ
bN:
	d9 = 812
	if o == 0 {
		eL = s
		eM = d9
		goto ad
	}
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	ec = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[48])))
	bN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[49])))
	gT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bN, gT)
	a = m.M
	if aJ == 0 {
		goto bO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ed {
		t = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed + 1
	t = aJ
at:
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gY = m.G32
	if gX == gY {
		goto bP
	}
	ek = -2147483645
	aK = t
	aj = 0
	el = cK
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	bQ = Fn2583(m, aK, el, ek)
	a = m.M
	if aj == 0 {
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto E
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = en
	if en != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	if bQ == 0 {
		goto D
	}
	ak = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto bR
	}
	eH = bQ
	eI = 0
	eJ = d9
	eK = o
	goto ae
bu:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bS
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dR = Fn2594(m, bJ)
	a = m.M
	if dR == 0 {
		goto A
	}
	r = dR
	goto ag
bv:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dS + 1
bT:
	dT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aH = bK
	ai = bL
	dW = 4
	dX = b + 112
	goto bw
bL:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bV
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, d5, gM)
	a = m.M
	if gN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d6 = Fn2594(m, bM)
	a = m.M
	if d6 == 0 {
		goto B
	}
	s = d6
	goto ar
bM:
	gR = m.Env.PyObject_GetAttr(m, s, d7)
	a = m.M
	o = gR
	goto bN
bO:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bW
	}
	gU = m.G20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, ee, gV)
	a = m.M
	if gW == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ef = Fn2594(m, bN)
	a = m.M
	if ef == 0 {
		goto D
	}
	t = ef
	goto at
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eg + 1
bX:
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eh + 1
bY:
	ei = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ek = 4
	aK = bO
	aj = bP
	el = b + 112
	goto bQ
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(er))) = c
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g0 = m.G32
	if gZ == g0 {
		goto b0
	}
	al = 0
	ew = -2147483647
	ex = b + 116
	aL = o
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	a2 = Fn2583(m, aL, ex, ew)
	a = m.M
	if al == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	if a2 == 0 {
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eG = a2
	goto bx
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	al = bS
	ew = 2
	ex = b + 112
	aL = bR
	goto b1
bn:
	eU = 107542
	goto bo
a5:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eZ
	e0 = 807
	if eZ != 0 {
		H = a4
		I = a5
		J = e0
		K = a6
		L = a7
		N = a8
		O = a9
		goto d
	}
	e1 = a3
	e2 = a4
	e3 = a5
	e4 = e0
	e5 = a6
	e6 = a7
	e7 = a8
	e8 = a9
	goto P
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, eA, b, eB, aO, aP, bi, eC, eD, x, ai, eE, eF, eG, aj, bj int32
	var aQ, bk, aR, y, eH, aS, z, eI, bl, aT, ak, eJ, eK, eL, bm, bn int32
	var bo, aU, bp, eM, A, d, e, bq, br, eN, aV, eO, W, bs, bt, eP int32
	var eQ, eR, bu, q, eS, bv, eT, bw, eU, eV, k, bx, by, eW, eX, J int32
	var K, bz, bA, aW, aX, bB, bC, r, B, al, am, bD, L, bE, bF, an int32
	var bG, bH, bI, eY, bJ, bK, C, eZ, bL, bM, bN, bO, c, bP, e0, bQ int32
	var bR, D, aY, bS, bT, aZ, e1, s, a0, e2, ao, a1, bU, bV, bW, bX int32
	var bY, X, bZ, b0, b1, e3, ap, b2, b3, b4, b5, aq, b6, b7, a2, b8 int32
	var b9, ar, e4, a3, E, e5, ca, a4, cb, a5, cc, e6, F, f, g, cd int32
	var ce, e7, a6, e8, Y, cf, cg, e9, fa, fb, ch, fc, fd, a7, ci, cj int32
	var fe, ff, l, fg, ck, fh, cl, fi, fj, n, as, cm, fk, fl, at, au int32
	var cn, co, cp, cq, N, Z, cr, cs, fm, fn, fo, fp, aa, ct, cu, cv int32
	var cw, cx, cy, cz, cA, fq, fr, O, fs, ft, o, ab, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, fu, cK, fv, cL, fw, cM, cN, av, aw, cO, cP int32
	var p, cQ, ax, cR, cS, cT, cU, cV, cW, P, ay, cX, cY, cZ, Q, R int32
	var S, T, fx, c0, fy, fz, fA, c1, fB, fC, fD, fE, i, c2, c3, c4 int32
	var c5, fF, fG, fH, fI, fJ, a8, c6, c7, fK, a9, c8, az, c9, da, db int32
	var dc, ac, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aA, do, dp int32
	var dq, dr, ds, ba, dt, du, bb, fL, fM, dv, fN, fO, fP, fQ, U, dw int32
	var dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, fR, fS, fT int32
	var fU, dJ, fV, dK, fW, fX, G, dL, dM, dN, dO, fY, fZ, aB, dP, j int32
	var V, t, aC, dQ, dR, dS, aD, dT, dU, dV, dW, dX, aE, dY, dZ, d0 int32
	var ad, f0, H, u, f1, d1, f2, f3, f4, f5, f6, bc, d2, d3, bd, f7 int32
	var d4, be, d5, f8, f9, bf, ga, aF, d6, aG, d7, d8, gb, d9, gc, ea int32
	var aH, eb, ec, ed, ee, gd, ef, ge, eg, gf, gg, ae, eh, aI, ei, ej int32
	var ek, el, aJ, em, en, I, v, aK, eo, ep, aL, eq, er, aM, es, et int32
	var eu, bg, af, ag, ev, ew, w, aN, ex, ey, ez, ah int32
	var gh int64
	_, _, _ = eG, eL, fT
	bh = 0
	eA = m.G0
	b = eA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	eB = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(eB)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	if l3 == bh {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 74481
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 107542
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ak+106922, b+16)
	a = m.M
c:
	ez = m.G1
	Fn3396(m, ez+74458, 186, ez+2957)
	a = m.M
	ah = 0
g:
	m.G0 = b + 96
	return ah
X:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[54])))
	aV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	eO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aV, eO)
	a = m.M
	if W == bq {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		q = W
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
	q = W
Y:
	eS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[56])))
	eT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bw == 0 {
		goto aH
	}
	eU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	k = eU
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto Z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eX = m.G32
	if eW == eX {
		goto aJ
	}
	r = 0
	B = k
	al = aR
	am = -2147483648
k:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	L = Fn3393(m, B, al, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if r == bD {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aa
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if L == bI {
		j = an
		goto a
	}
	eY = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[57])))
	C = m.Env.X_PyType_Lookup(m, bJ, bK)
	a = m.M
	if C == 0 {
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eZ)+136))
	if bL != 0 {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		c = C
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bM + 1
	c = C
ab:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[58])))
	D = m.Env.X_PyType_Lookup(m, bQ, bR)
	a = m.M
	if D == bP {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	if bS != 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		s = D
		a0 = aY
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	s = D
	a0 = aY
ac:
	e2 = m.G32
	if a0 == e2 {
		goto aO
	}
	bY = 0
	X = s
	bZ = aR
	b0 = -2147483648
aP:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	e3 = Fn3393(m, X, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto af
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = b9
	if b9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a3 = e4
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	if E == 0 {
		goto aR
	}
	e5 = m.G5
	if E != e5 {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ca != 0 {
		a3 = ca
		goto aQ
	}
	a4 = 0
	F = a4
	f = a4
	g = a4
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[55])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a6, e8)
	a = m.M
	if Y == cd {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		l = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cf + 1
	l = Y
ag:
	fg = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[59])))
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cl == 0 {
		goto aV
	}
	fi = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l, ck)
	a = m.M
	n = fi
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto aX
	}
	if 1073741823 < as {
		goto ah
	}
	cm = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G32
	if fk == fl {
		goto aY
	}
	N = 0
	Z = n
	cr = aR
	cs = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fm = m.G61
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fp
	aa = Fn3393(m, Z, cr, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if N == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	if aa == cx {
		goto a0
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto aj
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cA = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[62])))
	O = Fn3390(m, fr, b+72, 1)
	a = m.M
	if O != 0 {
		goto a1
	}
	p = 192
d:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == cQ {
		P = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		P = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS == 0 {
		cV = ax
		cW = p
		goto ak
	}
	P = p
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	cZ = m.G1
	Fn3396(m, cZ+74458, P, cZ+2957)
	a = m.M
	Fn3496(m, ar, b+92, b+88, b+84)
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
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if c0 != 0 {
		goto a2
	}
	fy = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fy
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	if i == 0 {
		goto q
	}
	fF = m.G26
	if i == fF {
		goto ao
	}
	fG = m.G14
	if i == fG {
		goto ao
	}
	fH = m.G5
	if i != fH {
		goto a3
	}
ao:
	fI = m.G26
	a8 = base.B2i32(i == fI)
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	if a8 < 0 {
		goto q
	}
	if a8 != 0 {
		goto a5
	}
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3421(m, fK, Q, R, S)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	if az == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ac = 0
	if f == ac {
		j = ac
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		j = ac
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		j = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ac
a:
	V = j
	t = 0
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dQ {
		goto t
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dR
	if dR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dS
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == dS {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if V == dV {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	ad = *(*int32)(unsafe.Add(a, uint32(y)+88))
	f0 = m.G3
	if ad == d0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	if H != u {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aG = ad
a7:
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto x
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	gb = m.G14
	d9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < d9 {
		goto a8
	}
	gc = m.G14
	*(*int32)(unsafe.Add(a, uint32(gc))) = d9 + 1
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = A
	if aH == 0 {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eb {
		goto y
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	if ec != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	gd = m.G14
	if e == 0 {
		ae = gd
		goto A
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	ge = m.G14
	if 1073741823 < ef {
		ae = ge
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	gf = m.G14
	if eg != 0 {
		ae = gf
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gg = m.G14
	ae = gg
A:
	if t != 0 {
		af = ae
		ag = t
		goto B
	}
	w = ae
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		ah = w
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		ah = w
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		ah = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ah = w
	goto g
a9:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
ba:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
bb:
	eM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	d = aU
	e = eM
	goto X
bc:
	if x == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
C:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	aR = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aS = eH
bd:
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	if z == 0 {
		goto be
	}
	eI = m.G5
	if z != eI {
		goto a9
	}
be:
	bl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bl != 0 {
		aS = bl
		goto bd
	}
	aT = 0
	A = aT
	d = aT
	e = aT
	goto X
V:
	if l2 != 1 {
		goto aF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aQ = aj
	goto C
W:
	eC = m.G1
	eD = Fn3498(m, l3, l1+l2<<2, b+72, b+68, l2, aO, eC+74481)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eD < 0 {
		goto bc
	}
	if l2 != 0 {
		aQ = x
		goto C
	}
	if x != 0 {
		aQ = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 74481
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 107542
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ai+106922, b+48)
	a = m.M
	goto c
aE:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto W
B:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		w = af
		goto i
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		w = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	w = af
	goto i
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto D
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == 0 {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto F
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto F
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	eu = m.G1
	Fn3396(m, eu+74458, I, eu+2957)
	a = m.M
	bg = 0
	if v == bg {
		w = bg
		goto i
	}
	af = bg
	ag = v
	goto B
ar:
	j = 0
	goto a
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto bh
	}
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bt, eQ)
	a = m.M
	if eR == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bu = Fn3399(m, aV)
	a = m.M
	if bu == 0 {
		goto ar
	}
	q = bu
	goto Y
aH:
	eV = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	k = eV
	goto aI
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz + 1
bi:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	aW = 1
	aX = b + 72
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = J
	B = K
	al = aX
	am = aW
	goto k
e:
	if d == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if h != 0 {
		goto bk
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dI + 98240
	fR = m.G43
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, dI+10711, b)
	a = m.M
	I = 195
	v = 0
	goto b
as:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	h = dA
	goto e
J:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if U != 0 {
		goto bl
	}
	V = 0
	t = o
	goto aq
bm:
	fL = m.G1
	fM = m.Env.Py_EnterRecursiveCall(m, fL+14230)
	a = m.M
	if fM != 0 {
		goto au
	}
	dv = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		U = dv
		goto J
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto au
	}
	fO = m.G1
	fP = m.G24
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+53211)
	a = m.M
au:
	U = 0
	goto J
ak:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	P = cW
	goto f
aX:
	if 1073741823 < as {
		P = 191
		goto f
	}
	cT = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	cU = 191
	if cT != 0 {
		P = cU
		goto f
	}
	cV = l
	cW = cU
	goto ak
aK:
	fe = m.G4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetObject(m, ff, bK)
	a = m.M
	j = an
	goto a
aL:
	bN = 0
	bO = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, C, L, bJ)
	a = m.M
	if bO == bN {
		V = an
		t = bN
		goto aq
	}
	c = bO
	goto ab
n:
	a7 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		j = a7
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		j = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = a7
	goto a
aM:
	fc = m.G4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetObject(m, fd, bR)
	a = m.M
	goto n
aN:
	aZ = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, D, L, bQ)
	a = m.M
	if aZ == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	s = aZ
	a0 = e1
	goto ac
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bU + 1
bn:
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
bo:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto av
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	bY = ao
	X = a1
	bZ = b + 72
	b0 = 1
	goto aP
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
bp:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
bq:
	e6 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	f = e6
	g = a5
	goto aT
aU:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aw
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cg, fa)
	a = m.M
	if fb != 0 {
		goto br
	}
	p = 191
	goto d
aw:
	ch = Fn3399(m, a6)
	a = m.M
	if ch != 0 {
		l = ch
		goto ag
	}
	p = 191
	goto d
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
aV:
	fj = m.Env.PyObject_GetAttr(m, l, ck)
	a = m.M
	n = fj
	goto aW
aY:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
bs:
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < co {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = co + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto ax
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	N = at
	Z = au
	cr = b + 72
	cs = 3
	goto aZ
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cO {
		p = aw
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cP
	if cP != 0 {
		p = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	p = aw
	goto d
a0:
	cM = 191
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cN == 0 {
		p = cM
		goto d
	}
	av = cN
	aw = cM
	goto ay
a1:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[61])))
	o = Fn3391(m, O, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		av = O
		aw = 192
		goto ay
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	if ab == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		goto az
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	if cC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if g == cD {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[63])))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if cL != 0 {
		goto bm
	}
	fw = m.Env.PyObject_Call(m, c, cK, int32(0))
	a = m.M
	U = fw
	goto J
a5:
	if Q == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	if R == dh {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	if S == dk {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = F
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	if aA == do {
		goto R
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	ba = 0
	if f == ba {
		h = ba
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		h = ba
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	bb = 0
	if du == bb {
		dA = bb
		dB = f
		goto as
	}
	h = bb
	goto e
a2:
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+14230)
	a = m.M
	if fA != 0 {
		goto aA
	}
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		i = c1
		goto al
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		goto aA
	}
	fC = m.G1
	fD = m.G24
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+53211)
	a = m.M
aA:
	i = 0
	goto al
a3:
	fJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	a8 = fJ
	goto a4
bl:
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		h = o
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		h = o
		goto e
	}
	dA = o
	dB = U
	goto as
bk:
	fU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[64])))
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if dK == 0 {
		goto bu
	}
	fW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	G = fW
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	dL = 195
	if G == 0 {
		I = dL
		v = h
		goto b
	}
	dM = m.Env.PyObject_IsInstance(m, aQ, G)
	a = m.M
	if dM == -1 {
		I = dL
		v = h
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	fY = m.G14
	fZ = m.G26
	if dM != 0 {
		goto bw
	}
	aB = fY
bx:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = aB
	ag = h
	goto B
bu:
	fX = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	G = fX
	goto bv
bw:
	aB = fZ
	goto bx
h:
	eh = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = A
	if aI == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if d == 0 {
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	aJ = 190
	if e == 0 {
		I = aJ
		v = t
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		I = aJ
		v = t
		goto b
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		I = aJ
		v = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = aJ
	v = t
	goto b
a6:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if d1&67108864 == 0 {
		goto bz
	}
	f2 = Fn3505(m, H, u)
	a = m.M
	bf = f2
aC:
	if bf == 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(y)+88))
	aF = ga
aD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = d6
	if aF == d6 {
		goto x
	}
	aG = aF
	goto a7
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto j
	}
	if -1 < d1 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if f5&1073741824 == 0 {
		goto j
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if f6&64 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bc == 0 {
		goto bA
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if d2 < 1 {
		goto h
	}
	d3 = d2
	bd = bc + 16
bB:
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if f7 == u {
		aF = ad
		goto aD
	}
	d4 = d3 + -1
	if d4 == 0 {
		goto h
	}
	d3 = d4
	bd = bd + 4
	goto bB
j:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, H, u)
	a = m.M
	bf = f9
	goto aC
bA:
	be = H
bC:
	if be == 0 {
		goto bD
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if d5 != u {
		be = d5
		goto bC
	}
	aF = ad
	goto aD
bD:
	f8 = m.G23
	bf = base.B2i32(u == f8)
	goto aC
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eW, b, eX, aQ, aR, bE, eY, eZ, H, aA, e0, e1, e2, aB, bF int32
	var I, bG, e3, aS, e4, af, bH, aC, e5, e6, e7, bI, bJ, bK, e8, e9 int32
	var fa, bL, v, fb, fc, aT, aU, bM, bN, bO, bP, ag, bQ, O, bR, r int32
	var bS, bT, bU, bV, aD, fd, fe, ff, fg, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, fh, aV, fi, ah, b5, b6, fj, fk, fl, b7, w, fm, fn, aW int32
	var aX, b8, b9, ca, cb, P, ai, cc, cd, c, ce, cf, cg, ch, J, ci int32
	var fo, aY, fp, aj, cj, ck, cl, fq, fr, fs, aZ, ft, a0, ak, cm, cn int32
	var fu, a1, fv, al, co, cp, cq, fw, fx, fy, a2, fz, a3, am, cr, cs int32
	var fA, a4, fB, an, ct, cu, fC, fD, fE, cv, x, fF, fG, a5, a6, cw int32
	var cx, cy, cz, ao, cA, Q, cB, g, cC, cD, cE, cF, cG, fH, fI, cH int32
	var cI, cJ, cK, cL, aE, cM, cN, cO, cP, cQ, fJ, cR, fK, aF, a7, aG int32
	var aH, cS, e, aI, ap, K, y, fL, fM, cT, fN, a8, cU, a9, cV, cW int32
	var ba, bb, cX, cY, fO, fP, fQ, cZ, c0, c1, F, c2, c3, c4, fR, bc int32
	var fS, aq, c5, c6, fT, fU, fV, c7, z, fW, fX, bd, be, c8, c9, da int32
	var db, dc, ar, R, dd, s, de, df, dg, dh, fY, fZ, f0, f1, di, dj int32
	var dk, dl, dm, f2, dn, f3, do, bf, f4, dp, f5, f6, d, dq, f7, bg int32
	var f8, as, dr, ds, f9, ga, gb, dt, A, gc, gd, bh, bi, du, dv, dw int32
	var dx, dy, at, S, dz, t, dA, dB, dC, dD, ge, gf, gg, gh, dE, dF int32
	var dG, dH, dI, dJ, gi, bj, gj, au, dK, dL, gk, gl, gm, dM, B, gn int32
	var gp, bk, bl, dN, dO, dP, dQ, dR, av, T, dS, h, dT, dU, dV, dW int32
	var dX, gq, gr, dY, dZ, d0, aJ, gs, d1, gt, bm, aK, aL, aM, d2, f int32
	var aN, aw, C, L, gu, gv, d3, gw, bn, d4, bo, d5, d6, bp, bq, d7 int32
	var d8, gx, gy, gz, d9, ea, N, eb, ec, ed, ee, gA, br, gB, ax, ef int32
	var eg, gC, gD, gE, eh, D, gF, gG, bs, bt, ei, ej, ek, el, ay, em int32
	var U, en, u, eo, ep, eq, er, es, gH, gI, gJ, gK, et, eu, ev, ew int32
	var gL, ex, gM, ey, gN, ez, gO, gP, aO, eA, eB, eC, eD, bu, bv, V int32
	var G, W, X, Y, Z, eE, eF, bw, bx, by, bz, bA, aa, ab, ac, ad int32
	var ae, eG, eH, bB, bC, eI, eJ, eK, eL, i, j, k, l, eM, n, o int32
	var p, q, eN, eO, eP, eQ, eR, eS, E, aP, eT, eU, eV, az int32
	var gQ int64
	_, _ = e2, e7
	bD = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	eX = m.G1
	gQ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	if l3 == bD {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 98217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 107542
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aC+106922, b)
	a = m.M
c:
	eV = m.G1
	Fn3396(m, eV+98194, 210, eV+2957)
	a = m.M
	az = 0
h:
	m.G0 = b + 64
	return az
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		az = E
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eT {
		az = E
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eU
	if eU != 0 {
		az = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	az = E
	goto h
b:
	if q == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		E = n
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		E = n
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = n
	goto d
a:
	eM = m.G1
	Fn3396(m, eM+98194, l, eM+2957)
	a = m.M
	n = 0
	o = i
	p = j
	q = k
	goto b
K:
	eL = 0
	i = eL
	j = eJ
	k = eL
	l = eK
	goto a
L:
	eJ = eI
	eK = 211
	goto K
M:
	eI = 0
	goto L
p:
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fc = m.G32
	if fb == fc {
		goto aG
	}
	ag = v
	bQ = b + 60
	O = 0
	bR = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	r = Fn3393(m, ag, bQ, bR)
	a = m.M
	if O == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	aD = 0
	if r == aD {
		eI = aD
		goto L
	}
	fd = m.G26
	if r == fd {
		goto O
	}
	fe = m.G14
	if r == fe {
		goto O
	}
	ff = m.G5
	if r != ff {
		goto aI
	}
O:
	fg = m.G26
	bY = base.B2i32(r == fg)
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bY == 0 {
		goto aK
	}
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		E = b1
		goto d
	}
	b3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	E = b3
	goto d
aL:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bK, e9)
	a = m.M
	if fa == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn3399(m, aS)
	a = m.M
	if bL == 0 {
		goto M
	}
	v = bL
	goto p
aN:
	if H == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	bG = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aS, e4)
	a = m.M
	if af == 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		v = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
	v = af
	goto p
I:
	if l2 != 1 {
		goto aF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	I = aB
	goto r
J:
	eY = m.G1
	eZ = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aQ, eY+98217)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		I = H
		goto r
	}
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 98217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 107542
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aA+106922, b+32)
	a = m.M
	goto c
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	goto J
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ag = aT
	bQ = b + 56
	O = aU
	bR = 2
	goto aH
s:
	eJ = bC
	eK = 213
	goto K
t:
	i = 0
	j = bB
	k = c
	l = 215
	goto a
i:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = ab
	j = ac
	k = ad
	l = ae
	goto a
u:
	aa = e
	ab = F
	ac = 0
	ad = c
	ae = 216
	goto i
R:
	if bw == 0 {
		i = bx
		j = by
		k = bz
		l = bA
		goto a
	}
	aa = bw
	ab = bx
	ac = by
	ad = bz
	ae = bA
	goto i
e:
	eE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bw = V
	bx = Y
	by = Z
	bz = W
	bA = X
	goto R
f:
	dq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[67])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bg, f8)
	a = m.M
	if as == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		A = as
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dr + 1
	A = as
T:
	gc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = m.G32
	if gc == gd {
		goto aT
	}
	dy = b + 60
	at = A
	S = 0
	dz = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	t = Fn3393(m, at, dy, dz)
	a = m.M
	if S == 0 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if t != 0 {
		goto aV
	}
	i = d
	j = 0
	k = c
	l = 218
	goto a
j:
	K = aI
	y = 0
aW:
	if ap != 0 {
		goto aX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL != fM {
		goto aY
	}
	if cT <= K {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+K<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cU < 1073741824 {
		cW = cU
		ba = a8
		goto V
	}
	bb = a8
W:
	c1 = K + 1
	F = bb
aZ:
	if y == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c4 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[54])))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[66])))
	fS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bc, fS)
	a = m.M
	if aq == 0 {
		goto a0
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		z = aq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c5 + 1
	z = aq
X:
	fW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fX = m.G32
	if fW == fX {
		goto a1
	}
	dc = -2147483647
	ar = z
	R = 0
	dd = b + 60
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	s = Fn3393(m, ar, dd, dc)
	a = m.M
	if R == 0 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	if s == 0 {
		goto u
	}
	fY = m.G26
	if s == fY {
		goto Z
	}
	fZ = m.G14
	if s == fZ {
		goto Z
	}
	f0 = m.G5
	if s != f0 {
		goto a3
	}
Z:
	f1 = m.G26
	dk = base.B2i32(s == f1)
a4:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dk == 0 {
		K = c1
		y = F
		goto aW
	}
	f2 = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dn {
		goto a5
	}
	f3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(f3))) = dn + 1
a5:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 0
	f4 = m.G26
	if do <= 1073741823 {
		goto a6
	}
	n = f4
	o = F
	p = bf
	q = c
	goto b
ab:
	if 1073741823 < a7 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	cS = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = aF
	aI = aG
	ap = aH
	goto j
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	if cR != 0 {
		goto a8
	}
	V = aE
	G = g
	W = c
	X = cK
	Y = cL
	Z = 0
	goto e
ac:
	cQ = 0
	V = cQ
	G = cM
	W = cN
	X = cO
	Y = cP
	Z = cQ
	goto e
aI:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aJ
	}
	cM = r
	cN = bW
	cO = 211
	cP = 0
	goto ac
aK:
	b4 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[54])))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[68])))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aV, fi)
	a = m.M
	if ah == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		w = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	w = ah
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G32
	if fm == fn {
		goto ba
	}
	P = 0
	ai = w
	cc = b + 60
	cd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c = Fn3393(m, ai, cc, cd)
	a = m.M
	if P == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	J = 0
	if c == J {
		bC = J
		goto s
	}
	ci = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[54])))
	aY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[69])))
	fp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fo, aY, fp)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj < 1073741824 {
		goto bd
	}
	if c != aj {
		goto z
	}
g:
	cs = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[54])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[70])))
	fB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a4, fB)
	a = m.M
	if an == 0 {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		x = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ct + 1
	x = an
af:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G32
	if fF == fG {
		goto bf
	}
	ao = x
	cA = b + 60
	Q = 0
	cB = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	g = Fn3393(m, ao, cA, cB)
	a = m.M
	if Q == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if g != 0 {
		goto bh
	}
	bB = 0
	goto t
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bi
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, b6, fk)
	a = m.M
	if fl == 0 {
		bC = aD
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	b7 = Fn3399(m, aV)
	a = m.M
	if b7 == 0 {
		bC = aD
		goto s
	}
	w = b7
	goto ad
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
bj:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 + 1
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = aX
	ai = aW
	cc = b + 56
	cd = 2
	goto bb
l:
	i = 0
	j = J
	k = c
	l = 214
	goto a
z:
	cn = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[54])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[71])))
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a1, fv)
	a = m.M
	if al == 0 {
		goto bl
	}
	co = *(*int32)(unsafe.Add(a, uint32(al)))
	if co < 1073741824 {
		goto bm
	}
	if c == al {
		goto g
	}
	d = 0
	goto f
ai:
	if 1073741823 < a0 {
		goto aj
	}
	cm = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	if c == ak {
		goto g
	}
	goto z
bc:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bn
	}
	fq = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cl, fr)
	a = m.M
	if fs == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aZ = Fn3399(m, aY)
	a = m.M
	if aZ == 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ft
	ak = aZ
	goto ai
bd:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	a0 = ck
	ak = aj
	goto ai
aj:
	if c == ak {
		goto g
	}
	goto z
ak:
	if 1073741823 < a3 {
		goto al
	}
	cr = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	if c == am {
		goto g
	}
	d = 0
	goto f
bl:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bo
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cq, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	a2 = Fn3399(m, a1)
	a = m.M
	if a2 == 0 {
		goto l
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fz
	am = a2
	goto ak
bm:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	a3 = cp
	am = al
	goto ak
al:
	if c == am {
		goto g
	}
	d = 0
	goto f
be:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bp
	}
	fC = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cu, fD)
	a = m.M
	if fE == 0 {
		bB = J
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cv = Fn3399(m, a4)
	a = m.M
	if cv == 0 {
		bB = J
		goto t
	}
	x = cv
	goto af
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cx + 1
br:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ao = a5
	cA = b + 56
	Q = a6
	cB = 2
	goto bg
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G11
	if cG == fH {
		goto bs
	}
	fI = m.G13
	if cG != fI {
		goto bt
	}
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bu
	}
	e = g
	aI = 0
	ap = 0
	goto j
bt:
	cK = 215
	cL = 0
	aE = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aE != 0 {
		goto a7
	}
	cM = g
	cN = c
	cO = cK
	cP = cL
	goto ac
bu:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	aF = g
	a7 = cI
	aG = cJ
	aH = cJ
	goto ab
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = aE
	a7 = fK
	aG = -1
	aH = cR
	goto ab
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		d = y
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		d = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = y
	goto f
aX:
	cX = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cX != 0 {
		c1 = K
		F = cX
		goto aZ
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto k
	}
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn3420(m, cY, fP)
	a = m.M
	if fQ != 0 {
		goto bv
	}
	aa = e
	ab = y
	ac = 0
	ad = c
	ae = 215
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cW + 1
	bb = ba
	goto W
aY:
	if cT <= K {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16+K<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		bb = a9
		goto W
	}
	cW = cV
	ba = a9
	goto V
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a0:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bw
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c6, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c7 = Fn3399(m, bc)
	a = m.M
	if c7 == 0 {
		goto u
	}
	z = c7
	goto X
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	dc = 2
	ar = bd
	R = be
	dd = b + 56
	goto a2
a3:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto a4
	}
	V = e
	G = s
	W = c
	X = 216
	Y = F
	Z = di
	goto e
a6:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	f5 = m.G26
	if dp != 0 {
		n = f5
		o = F
		p = bf
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f6 = m.G26
	n = f6
	o = F
	p = bf
	q = c
	goto b
aS:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ao
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, ds, ga)
	a = m.M
	if gb != 0 {
		goto bz
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
ao:
	dt = Fn3399(m, bg)
	a = m.M
	if dt != 0 {
		A = dt
		goto T
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = du + 1
bA:
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	dy = b + 56
	at = bh
	S = bi
	dz = 2
	goto aU
aV:
	ge = m.G26
	if t == ge {
		goto aq
	}
	gf = m.G14
	if t == gf {
		goto aq
	}
	gg = m.G5
	if t != gg {
		goto bC
	}
aq:
	gh = m.G26
	dG = base.B2i32(t == gh)
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if dG != 0 {
		goto bE
	}
	aO = 0
B:
	eA = m.G14
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < eB {
		eD = eA
		goto bF
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB + 1
	eD = eC
bF:
	n = eD
	o = d
	p = aO
	q = c
	goto b
bC:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bD
	}
	bw = t
	bx = d
	by = dE
	bz = c
	bA = 218
	goto R
C:
	i = d
	j = 0
	k = c
	l = 219
	goto a
D:
	V = bu
	G = f
	W = c
	X = bv
	Y = d
	Z = N
	goto e
as:
	bu = 0
	bv = 220
	goto D
bE:
	dJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[54])))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[70])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if au == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		B = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	B = au
at:
	gn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G32
	if gn == gp {
		goto bH
	}
	dR = b + 60
	av = B
	T = 0
	dS = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	h = Fn3393(m, av, dR, dS)
	a = m.M
	if T == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	if h == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = m.G11
	if dX == gq {
		goto bJ
	}
	gr = m.G13
	if dX != gr {
		goto bK
	}
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if dY <= 1073741823 {
		goto bL
	}
	f = h
	aN = 0
	aw = 0
F:
	C = 0
	L = aN
bM:
	if aw != 0 {
		goto bN
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bO
	}
	if d3 <= L {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(gw+L<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d4 < 1073741824 {
		d6 = d4
		bp = bn
		goto av
	}
	bq = bn
aw:
	N = bq
	eb = L + 1
bP:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ee = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[54])))
	br = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[72])))
	gB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gA, br, gB)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		D = ax
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	D = ax
ax:
	gF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gG = m.G32
	if gF == gG {
		goto bR
	}
	ay = D
	em = -2147483647
	U = 0
	en = b + 60
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	u = Fn3393(m, ay, en, em)
	a = m.M
	if U == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	eq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eq {
		goto ay
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = er
	if er != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	es = 220
	if u != 0 {
		goto bT
	}
	bu = 0
	bv = es
	goto D
bG:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bU
	}
	gk = m.G20
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dL, gl)
	a = m.M
	if gm == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dM = Fn3399(m, bj)
	a = m.M
	if dM == 0 {
		goto C
	}
	B = dM
	goto at
bH:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
bV:
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dO + 1
bW:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dR = b + 56
	av = bk
	T = bl
	dS = 2
	goto bI
aA:
	if 1073741823 < bm {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	d2 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = aK
	aN = aL
	aw = aM
	goto F
bK:
	aJ = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aJ != 0 {
		goto bX
	}
	aa = h
	ab = d
	ac = 0
	ad = c
	ae = 219
	goto i
bL:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = 0
	bm = dZ
	aK = h
	aL = d0
	aM = d0
	goto aA
bX:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if d1 == 0 {
		V = h
		G = aJ
		W = c
		X = 219
		Y = d
		Z = 0
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = gt
	aK = aJ
	aL = -1
	aM = d1
	goto aA
bY:
	gL = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ex {
		goto bZ
	}
	gM = m.G26
	*(*int32)(unsafe.Add(a, uint32(gM))) = ex + 1
bZ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	gN = m.G26
	if 1073741823 < ey {
		n = gN
		o = d
		p = N
		q = c
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	gO = m.G26
	if ez != 0 {
		n = gO
		o = d
		p = N
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gP = m.G26
	n = gP
	o = d
	p = N
	q = c
	goto b
m:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		aO = C
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		aO = C
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = C
	goto B
bN:
	d7 = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d7 != 0 {
		N = d7
		eb = L
		goto bP
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto m
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn3420(m, d8, gy)
	a = m.M
	if gz != 0 {
		goto b0
	}
	V = 0
	G = f
	W = c
	X = 219
	Y = d
	Z = C
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(bp))) = d6 + 1
	bq = bp
	goto aw
bO:
	if d3 <= L {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		bq = bo
		goto aw
	}
	d6 = d5
	bp = bo
	goto av
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bQ:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto b1
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, eg, gD)
	a = m.M
	if gE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eh = Fn3399(m, br)
	a = m.M
	if eh == 0 {
		goto as
	}
	D = eh
	goto ax
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ei + 1
b2:
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
b3:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ay = bs
	em = 2
	U = bt
	en = b + 56
	goto bS
bT:
	gH = m.G26
	if u == gH {
		goto aC
	}
	gI = m.G14
	if u == gI {
		goto aC
	}
	gJ = m.G5
	if u != gJ {
		goto b4
	}
aC:
	gK = m.G26
	eu = base.B2i32(u == gK)
b5:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	if eu == 0 {
		C = N
		L = eb
		goto bM
	}
	goto bY
b4:
	et = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if et < 0 {
		bu = u
		bv = es
		goto D
	}
	eu = et
	goto b5
}
func Fn5516(m *base.Module, l0 int32) int32 {
	a := m.M
	var d8, g, d9, a2, ea, eb, ec, a3, a4, ai, aw, a5, a6, a7, a8, a9 int32
	var ba, ax, ed, ee, ef, eg, ay, bb, az, bc, eh, bd, aA, ei, be, ej int32
	var bf, bg, bh, bi, bj, bk, bl, aB, r, W, bm, bn, aC, ek, el, O int32
	var aj, G, em, en, bo, bp, eo, bq, br, aD, X, ep, eq, aE, ak, aF int32
	var aG, al, am, aH, an, aI, aJ, er, es, bs, bt, ao, et, ap, bu, bv int32
	var eu, bw, bx, ev, aq, by, ew, bz, ex, bA, ey, bB, bC, bD, aK, ez int32
	var eA, eB, bE, eC, eD, bF, Y, bG, bH, bI, bJ, eE, eF, bK, eG, eH int32
	var eI, eJ, aL, eK, eL, eM, eN, aM, eO, eP, bL, eQ, eR, v, aN, eS int32
	var eT, eU, eV, eW, aO, P, aP, bM, eX, eY, eZ, bN, bO, bP, bQ, e0 int32
	var t, bR, bS, ar, bT, Q, bU, e1, e2, e3, bV, bW, R, bX, e4, e5 int32
	var e6, bY, bZ, b0, b1, b2, e7, b3, e8, H, b4, e9, b5, S, b6, fa int32
	var fb, fc, b7, b8, b9, ca, cb, fd, cc, fe, I, cd, ff, ce, T, cf int32
	var fg, fh, fi, cg, ch, ci, cj, ck, fj, J, fk, K, cl, fl, cm, U int32
	var cn, fm, fn, fo, co, cp, cq, cr, s, cs, aQ, ct, fp, fq, fr, aR int32
	var cu, fs, ft, fu, Z, fv, fw, fx, fy, C, fz, aa, cv, cw, fA, fB int32
	var fC, cx, cy, q, cz, ab, cA, fD, fE, fF, cB, cC, fG, fH, fI, cD int32
	var fJ, fK, fL, fM, cE, fN, fO, fP, fQ, cF, fR, fS, fT, fU, cG, cH int32
	var fV, fW, fX, cI, cJ, b, cK, L, cL, fY, fZ, f0, cM, cN, f1, f2 int32
	var f3, cO, cP, f4, f5, f6, cQ, f7, f8, f9, ga, cR, gb, gc, gd, ge int32
	var aS, gf, gg, gh, gi, e, cS, u, cT, gj, gk, gl, cU, cV, gm, gn int32
	var gp, cW, cX, gq, gr, gs, cY, cZ, gt, gu, gv, c0, c1, gw, gx, gy int32
	var c2, c3, gz, gA, gB, c4, c5, gC, gD, gE, c6, c7, gF, gG, gH, aT int32
	var c8, gI, gJ, gK, ac, gL, gM, gN, gO, w, gP, c9, da, db, dc, dd int32
	var de, df, gQ, gR, gS, dg, dh, k, as, di, gT, gU, gV, dj, gW, gX int32
	var gY, gZ, g0, g1, g2, l, dk, N, dl, g3, g4, g5, dm, dn, g6, g7 int32
	var g8, do, dp, g9, ha, hb, dq, dr, hc, hd, he, ds, dt, hf, hg, hh int32
	var du, hi, hj, hk, ad, hl, hm, hn, ho, x, hp, dv, dw, dx, dy, dz int32
	var dA, dB, dC, hq, hr, hs, dD, dE, y, aU, dF, dG, ht, hu, hv, ae int32
	var hw, hx, hy, hz, D, hA, af, dH, dI, hB, hC, hD, dJ, dK, V, dL int32
	var dM, hE, hF, hG, dN, dO, at, au, dP, dQ, z, A, B, f, h, i int32
	var j, dR, dS, n, o, p, dT, dU, ag, ah, E, F, aV, dV, dW, dX int32
	var dY, aW, aX, dZ, d0, hH, hI, hJ, aY, aZ, d1, d2, c, d, hK, d3 int32
	var hL, hM, a0, d4, av, hN, d5, d6, hO, hP, hQ, hR, hS, hT, d7, a1 int32
	var hU int64
	_, _, _, _, _ = eh, fz, gP, hp, hA
	d8 = m.G0
	g = d8 - 256
	m.G0 = g
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[73])))
	if a2 == 0 {
		goto O
	}
	if a2 != l0 {
		goto P
	}
	a1 = 0
n:
	m.G0 = g + 256
	return a1
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
Q:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74]))) = ai
	aw = 0
	if ai != 0 {
		goto R
	}
	c = aw
	d = 1
a:
	hK = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[73])))
	if d3 == 0 {
		goto S
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[74])))
	if c^1|base.B2i32(hM == 0) != 0 {
		av = d3
		goto T
	}
	a0 = m.G1
	Fn5524(m, a0+28509, d, a0+2186)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[73])))
	if d4 == 0 {
		goto f
	}
	av = d4
T:
	hN = m.G1
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[73]))) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[73])))
	if hT != 0 {
		goto U
	}
	d7 = -1
V:
	a1 = d7
	goto n
P:
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+103389)
	a = m.M
	a1 = -1
	goto n
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
W:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[75]))) = a7
	if a7 == 0 {
		c = aw
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[76]))) = a9
	if a9 == 0 {
		c = aw
		d = 1
		goto a
	}
	ba = 0
	ax = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[73])))
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	ef = m.Env.PyObject_SetAttrString(m, ed, ax+88690, ee)
	a = m.M
	if !(ba <= ef) {
		c = ba
		d = 1
		goto a
	}
	eg = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ay&-65536 == 51314688 {
		goto X
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(ay)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az + 28514
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az + 58180
	bc = g + 48
	eh = m.Env.PyOS_snprintf(m, bc, int32(200), az+79676, g+bb)
	a = m.M
	bd = 1
	aA = 0
	ei = m.Env.PyErr_WarnEx(m, aA, bc, bd)
	a = m.M
	if ei < aA {
		c = aA
		d = bd
		goto a
	}
X:
	be = 0
	ej = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[77]))) = bf
	if bf == 0 {
		c = be
		d = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+107542, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[78]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+107542, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79]))) = bl
	if bl == 0 {
		c = bj
		d = 1
		goto a
	}
	aB = 0
	r = m.Env.PyBytes_FromStringAndSize(m, aB, int32(9057))
	a = m.M
	if r == aB {
		c = aB
		d = 1
		goto a
	}
	W = r + 16
	bm = 0
	bn = bm
	aC = bm
Y:
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+348688+aC))))
	O = bn
	aj = el | 65280
	G = aC + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+348688+G))))
	*(*uint8)(unsafe.Add(a, uint32(W+O))) = uint8(en)
	bo = 1
	al = O + bo
	am = G + bo
ab:
	if 9057 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bn = al
		aC = am
		goto Y
	}
	O = al
	aj = int32(uint32(aj) >> 1)
	G = am
	goto Z
ac:
	if am != 3747 {
		goto ad
	}
	aH = 0
	an = aH
	aI = aH
	aJ = aH
ae:
	er = m.G1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er+348256+an))))
	bs = es & 4095
	bt = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, W+aI, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ao
	if ao == bt {
		ap = ao
		goto o
	}
	if uint32(aJ) < 47 {
		ap = ao
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ap = et
o:
	if ap != 0 {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	c = 0
	d = 1
	goto a
aa:
	bp = G + 2
	eo = m.G1
	bq = eo + 348688 + G
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aD = br & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto ag
	}
	aE = bp
	ak = X
	aF = aD
p:
	aG = ak + 3
	if aG == 0 {
		goto ah
	}
	base.MemoryCopy(m, W+O, W+(O-(aF+ak))+-3, aG)
ah:
	al = aG + O
	am = aE
	goto ab
ag:
	if !(base.I32_extend8_s(X) < 0) {
		aE = bp
		ak = X & 31
		aF = X<<2&384 + aD
		goto p
	}
	ep = m.G1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+348688+G+2))))
	aE = G + 3
	ak = eq
	aF = X<<7&16256 + aD
	goto p
ad:
	hH = m.G1
	hI = m.G6
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+78180)
	a = m.M
	aY = 1
	aZ = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		c = aZ
		d = aY
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		c = aZ
		d = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aZ
	d = aY
	goto a
ai:
	ev = m.G1
	aq = W + bw
	by = m.Env.PyBytes_FromStringAndSize(m, aq, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[80]))) = by
	if by == 0 {
		goto h
	}
	ew = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, aq+97, int32(225))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[81]))) = bz
	if bz == 0 {
		goto h
	}
	ex = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, aq+322, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[82]))) = bA
	if bA == 0 {
		goto h
	}
	ey = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, aq+370, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[83]))) = bB
	if bB == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aK = 116
aj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez+955204+aK)))
	eB = m.Env.PyObject_Hash(m, eA)
	a = m.M
	if eB == -1 {
		goto k
	}
	bE = aK + 4
	if bE != 556 {
		aK = bE
		goto aj
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto d
	}
	eD = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	bF = 1
	Y = m.Env.PyTuple_Pack(m, bF, g)
	a = m.M
	if Y == 0 {
		goto ak
	}
	bG = m.G1
	bH = Fn5517(m, 0, bG+790800, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[84]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		bK = bH
		goto al
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[84])))
	bK = eF
al:
	if bK != 0 {
		goto r
	}
ak:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto r
	}
	c = bF
	d = 1
	goto a
af:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu+955204+an+116))) = ap
	bw = aI + bs
	bx = aJ + 1
	if bx != 106 {
		an = an + 4
		aI = bw
		aJ = bx
		goto ae
	}
	goto ai
h:
	aW = 1
	aX = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		c = aX
		d = aW
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		c = aX
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aX
	d = aW
	goto a
d:
	dY = 1
	c = dY
	d = dY
	goto a
r:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto d
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[85])))
	if eJ == 0 {
		goto an
	}
	aL = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73])))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[86])))
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[87])))
	eN = m.Env.PyObject_SetAttr(m, eK, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
an:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto d
	}
	eO = m.G1
	eP = m.Env.PyDict_GetItemString(m, aM, eO+28514)
	a = m.M
	if eP != 0 {
		goto ao
	}
	bL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[73])))
	eR = m.Env.PyDict_SetItemString(m, aM, bL+28514, eQ)
	a = m.M
	if eR < 0 {
		goto d
	}
ao:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))) = v + 955736
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92]))) = v + 955660
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93]))) = v + 955632
	eS = Fn5518(m)
	a = m.M
	if eS < 0 {
		goto d
	}
	eT = Fn5519(m)
	a = m.M
	if eT < 0 {
		goto d
	}
	eU = Fn5520(m)
	a = m.M
	if eU < 0 {
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[94])))
	aO = 0
	P = Fn5521(m, eW, aO, aO)
	a = m.M
	if P == aO {
		goto d
	}
	aP = 0
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
	eY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[94])))
	eZ = m.Env.PyDict_SetItem(m, eX, eY, P)
	a = m.M
	if eZ < aP {
		dP = P
		dQ = aP
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	bP = m.G1
	hU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hU
	bQ = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	t = Fn5521(m, e0, g+48, bQ)
	a = m.M
	if t == 0 {
		dX = bQ
		goto u
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	ar = 2
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[95])))
	Q = Fn5522(m, t, bT)
	a = m.M
	if Q == 0 {
		z = t
		A = ar
		B = aP
		goto e
	}
	bU = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[74])))
	e3 = m.Env.PyDict_SetItem(m, e2, bT, Q)
	a = m.M
	if e3 < bU {
		f = t
		h = ar
		i = bU
		j = Q
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = Fn5522(m, t, bS)
	a = m.M
	if R == 0 {
		at = t
		au = ar
		goto i
	}
	bX = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[74])))
	e6 = m.Env.PyDict_SetItem(m, e5, bS, R)
	a = m.M
	if e6 < bX {
		f = t
		h = ar
		i = bX
		j = R
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	b2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = e7
	b3 = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[99])))
	H = Fn5521(m, e8, g+48, b3)
	a = m.M
	if H != 0 {
		goto ap
	}
	c = b3
	d = 4
	goto a
u:
	c = 1
	d = dX
	goto a
g:
	aV = 1
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		c = aV
		d = E
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		c = aV
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = aV
	d = E
	goto a
j:
	if ah == 0 {
		dX = ag
		goto u
	}
	E = ag
	F = ah
	goto g
c:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		ag = n
		ah = o
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		ag = n
		ah = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ag = n
	ah = o
	goto j
b:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if j == 0 {
		ag = h
		ah = i
		goto j
	}
	n = h
	o = i
	p = j
	goto c
e:
	f = z
	h = A
	i = B
	j = 0
	goto b
s:
	z = dP
	A = 1
	B = dQ
	goto e
i:
	z = at
	A = au
	B = 0
	goto e
ap:
	b4 = 4
	e9 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[98])))
	S = Fn5522(m, H, b5)
	a = m.M
	if S == 0 {
		at = H
		au = b4
		goto i
	}
	b6 = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[74])))
	fc = m.Env.PyDict_SetItem(m, fb, b5, S)
	a = m.M
	if fc < b6 {
		f = H
		h = b4
		i = b6
		j = S
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fd
	cc = 1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101])))
	I = Fn5521(m, fe, g+48, cc)
	a = m.M
	if I == 0 {
		c = cc
		d = 5
		goto a
	}
	cd = 5
	ff = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[100])))
	T = Fn5522(m, I, ce)
	a = m.M
	if T == 0 {
		at = I
		au = cd
		goto i
	}
	cf = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[74])))
	fi = m.Env.PyDict_SetItem(m, fh, ce, T)
	a = m.M
	if fi < cf {
		f = I
		h = cd
		i = cf
		j = T
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	ck = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fj
	J = 1
	fk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[103])))
	K = Fn5521(m, fk, g+48, J)
	a = m.M
	if K == 0 {
		c = J
		d = 6
		goto a
	}
	cl = 6
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[102])))
	U = Fn5522(m, K, cm)
	a = m.M
	if U == 0 {
		at = K
		au = cl
		goto i
	}
	cn = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[74])))
	fo = m.Env.PyDict_SetItem(m, fn, cm, U)
	a = m.M
	if fo < cn {
		f = K
		h = cl
		i = cn
		j = U
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto E
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = J
		d = 9
		goto a
	}
	cs = 0
	aQ = 9
	ct = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[104])))
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[97])))
	fr = m.Env.PyDict_SetItem(m, s, fp, fq)
	a = m.M
	if fr < cs {
		z = s
		A = aQ
		B = cs
		goto e
	}
	aR = 0
	cu = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[105])))
	ft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[106])))
	fu = m.Env.PyDict_SetItem(m, s, fs, ft)
	a = m.M
	if fu < aR {
		z = s
		A = aQ
		B = aR
		goto e
	}
	Z = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	C = Fn5523(m, Z+790736, fv, fw, fx, fy)
	a = m.M
	if C == 0 {
		z = s
		A = aQ
		B = aR
		goto e
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	cv = 0
	cw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[107])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, C)
	a = m.M
	if !(cv <= fC) {
		n = 9
		o = cv
		p = C
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = J
		d = 32
		goto a
	}
	cz = 0
	ab = 32
	cA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[110])))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	fF = m.Env.PyDict_SetItem(m, q, fD, fE)
	a = m.M
	if fF < cz {
		n = ab
		o = cz
		p = q
		goto c
	}
	cB = 0
	cC = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[112])))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[113])))
	fI = m.Env.PyDict_SetItem(m, q, fG, fH)
	a = m.M
	if fI < cB {
		n = ab
		o = cB
		p = q
		goto c
	}
	cD = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[114])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, q, fK, fL)
	a = m.M
	if fM < cD {
		n = ab
		o = cD
		p = q
		goto c
	}
	cE = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[115])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, q, fO, fP)
	a = m.M
	if fQ < cE {
		n = ab
		o = cE
		p = q
		goto c
	}
	cF = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[116])))
	fT = m.G26
	fU = m.Env.PyDict_SetItem(m, q, fS, fT)
	a = m.M
	if fU < cF {
		n = ab
		o = cF
		p = q
		goto c
	}
	cG = 0
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[117])))
	fX = m.Env.PyDict_SetItem(m, fV, fW, q)
	a = m.M
	if !(cG <= fX) {
		n = 22
		o = cG
		p = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		c = J
		d = 40
		goto a
	}
	cK = 0
	L = 40
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[118])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[119])))
	f0 = m.Env.PyDict_SetItem(m, b, fY, fZ)
	a = m.M
	if f0 < cK {
		n = L
		o = cK
		p = b
		goto c
	}
	cM = 0
	cN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[121])))
	f3 = m.Env.PyDict_SetItem(m, b, f1, f2)
	a = m.M
	if f3 < cM {
		n = L
		o = cM
		p = b
		goto c
	}
	cO = 0
	cP = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[122])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[123])))
	f6 = m.Env.PyDict_SetItem(m, b, f4, f5)
	a = m.M
	if f6 < cO {
		n = L
		o = cO
		p = b
		goto c
	}
	cQ = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[124])))
	f9 = m.G5
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < cQ {
		n = L
		o = cQ
		p = b
		goto c
	}
	cR = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[125])))
	gd = m.G5
	ge = m.Env.PyDict_SetItem(m, b, gc, gd)
	a = m.M
	if ge < cR {
		n = L
		o = cR
		p = b
		goto c
	}
	aS = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[126])))
	gh = m.G5
	gi = m.Env.PyDict_SetItem(m, b, gg, gh)
	a = m.M
	if gi < aS {
		n = L
		o = aS
		p = b
		goto c
	}
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e == 0 {
		n = L
		o = aS
		p = b
		goto c
	}
	cS = 0
	u = 40
	cT = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	gk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[128])))
	gl = m.Env.PyDict_SetItem(m, e, gj, gk)
	a = m.M
	if gl < cS {
		f = e
		h = u
		i = cS
		j = b
		goto b
	}
	cU = 0
	cV = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[129])))
	gn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[130])))
	gp = m.Env.PyDict_SetItem(m, e, gm, gn)
	a = m.M
	if gp < cU {
		f = e
		h = u
		i = cU
		j = b
		goto b
	}
	cW = 0
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[118])))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[131])))
	gs = m.Env.PyDict_SetItem(m, e, gq, gr)
	a = m.M
	if gs < cW {
		f = e
		h = u
		i = cW
		j = b
		goto b
	}
	cY = 0
	cZ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[120])))
	gu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[132])))
	gv = m.Env.PyDict_SetItem(m, e, gt, gu)
	a = m.M
	if gv < cY {
		f = e
		h = u
		i = cY
		j = b
		goto b
	}
	c0 = 0
	c1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[122])))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[133])))
	gy = m.Env.PyDict_SetItem(m, e, gw, gx)
	a = m.M
	if gy < c0 {
		f = e
		h = u
		i = c0
		j = b
		goto b
	}
	c2 = 0
	c3 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[124])))
	gA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[134])))
	gB = m.Env.PyDict_SetItem(m, e, gz, gA)
	a = m.M
	if gB < c2 {
		f = e
		h = u
		i = c2
		j = b
		goto b
	}
	c4 = 0
	c5 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[125])))
	gD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[135])))
	gE = m.Env.PyDict_SetItem(m, e, gC, gD)
	a = m.M
	if gE < c4 {
		f = e
		h = u
		i = c4
		j = b
		goto b
	}
	c6 = 0
	c7 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[126])))
	gG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[136])))
	gH = m.Env.PyDict_SetItem(m, e, gF, gG)
	a = m.M
	if gH < c6 {
		f = e
		h = u
		i = c6
		j = b
		goto b
	}
	aT = 0
	c8 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[105])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[102])))
	gK = m.Env.PyDict_SetItem(m, e, gI, gJ)
	a = m.M
	if gK < aT {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	ac = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[137])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[108])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	gO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	w = Fn5523(m, ac+790752, gL, gM, gN, gO)
	a = m.M
	if w == 0 {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = b
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = e
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	df = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[74])))
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[137])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, w)
	a = m.M
	if !(0 <= gS) {
		E = 40
		F = w
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = J
		d = 197
		goto a
	}
	as = 197
	di = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[139])))
	gU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[140])))
	gV = m.Env.PyDict_SetItem(m, k, gT, gU)
	a = m.M
	if !(0 <= gV) {
		E = as
		F = k
		goto g
	}
	dj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[141])))
	gX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[123])))
	gY = m.Env.PyDict_SetItem(m, k, gW, gX)
	a = m.M
	if !(0 <= gY) {
		E = as
		F = k
		goto g
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[142])))
	g1 = m.G26
	g2 = m.Env.PyDict_SetItem(m, k, g0, g1)
	a = m.M
	if !(0 <= g2) {
		E = as
		F = k
		goto g
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		E = as
		F = k
		goto g
	}
	dk = 0
	N = 197
	dl = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[127])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[143])))
	g5 = m.Env.PyDict_SetItem(m, l, g3, g4)
	a = m.M
	if g5 < dk {
		f = l
		h = N
		i = k
		j = dk
		goto b
	}
	dm = 0
	dn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[129])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[130])))
	g8 = m.Env.PyDict_SetItem(m, l, g6, g7)
	a = m.M
	if g8 < dm {
		f = l
		h = N
		i = k
		j = dm
		goto b
	}
	do = 0
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[139])))
	ha = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[144])))
	hb = m.Env.PyDict_SetItem(m, l, g9, ha)
	a = m.M
	if hb < do {
		f = l
		h = N
		i = k
		j = do
		goto b
	}
	dq = 0
	dr = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[141])))
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[133])))
	he = m.Env.PyDict_SetItem(m, l, hc, hd)
	a = m.M
	if he < dq {
		f = l
		h = N
		i = k
		j = dq
		goto b
	}
	ds = 0
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[142])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[145])))
	hh = m.Env.PyDict_SetItem(m, l, hf, hg)
	a = m.M
	if hh < ds {
		f = l
		h = N
		i = k
		j = ds
		goto b
	}
	du = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[105])))
	hj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[102])))
	hk = m.Env.PyDict_SetItem(m, l, hi, hj)
	a = m.M
	if hk < 0 {
		z = l
		A = N
		B = k
		goto e
	}
	ad = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	x = Fn5523(m, ad+790768, hl, hm, hn, ho)
	a = m.M
	if x == 0 {
		z = l
		A = N
		B = k
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
at:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dB = 0
	dC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[74])))
	hr = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[146])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, x)
	a = m.M
	if !(dB <= hs) {
		n = 197
		o = dB
		p = x
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = J
		d = 301
		goto a
	}
	aU = 0
	dF = 301
	dG = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[105])))
	hu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[102])))
	hv = m.Env.PyDict_SetItem(m, y, ht, hu)
	a = m.M
	if hv < aU {
		n = dF
		o = aU
		p = y
		goto c
	}
	ae = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[148])))
	hx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[108])))
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[149])))
	D = Fn5523(m, ae+790784, hw, hx, hy, hz)
	a = m.M
	if D == 0 {
		n = dF
		o = aU
		p = y
		goto c
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = y
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
	if af == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dH = 0
	dI = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[74])))
	hC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[148])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, D)
	a = m.M
	if !(dH <= hD) {
		z = D
		A = 301
		B = dH
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto d
	}
	dL = 0
	dM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[150])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, V)
	a = m.M
	if hG < dL {
		dP = V
		dQ = dL
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
S:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		goto f
	}
	hP = m.G1
	hQ = m.G3
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+28509)
	a = m.M
	goto f
U:
	d7 = 0
	goto V
}
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, a1, dF, al, a2, aw, a3, ax, a4, dG, dH, ay, a5, az, a6 int32
	var am, dI, dJ, dK, dL, dM, a7, aA, aB, a8, dN, a9, ba, aC, B, C int32
	var dO, dP, dQ, dR, bb, f, g, bc, dS, dT, bd, dU, dV, dW, c, dX int32
	var U, dY, dZ, aD, d0, d1, d2, d3, be, bf, q, d4, d5, d6, d7, d8 int32
	var aE, bg, bh, bi, bj, bk, d9, ea, bl, eb, ec, ed, D, bm, ee, ef int32
	var v, bn, bo, bp, bq, eg, br, bs, bt, bu, eh, ei, ej, ek, el, em int32
	var en, E, bv, bw, eo, V, ep, eq, aF, er, es, et, eu, bx, r, ev int32
	var ew, ex, ey, ez, aG, by, bz, bA, bB, bC, eA, eB, bD, eC, eD, eE int32
	var F, aH, eF, eG, aI, bE, bF, bG, bH, o, eH, bI, eI, eJ, eK, bJ int32
	var bK, bL, bM, eL, eM, eN, eO, eP, eQ, eR, G, bN, bO, bP, eS, W int32
	var eT, eU, aJ, eV, eW, eX, eY, bQ, s, eZ, e0, e1, e2, e3, aK, bR int32
	var bS, bT, bU, bV, e4, e5, bW, e6, e7, e8, H, bX, e9, fa, h, bY int32
	var bZ, b0, b1, fb, fc, fd, b2, fe, b3, ff, b4, b5, b6, b7, fg, b8 int32
	var fh, fi, b9, ca, fj, fk, fl, cb, fm, cc, cd, fn, fo, ce, cf, fp int32
	var fq, cg, fr, ch, fs, ci, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, X, fF, Y, fG, fH, aL, fI, fJ, fK, fL, cj, t, fM, fN int32
	var fO, fP, fQ, aM, ck, cl, cm, cn, fR, aN, fS, Z, co, cp, fT, fU int32
	var fV, cq, fW, fX, cr, fY, cs, fZ, ct, f0, f1, j, cu, cv, f2, f3 int32
	var cw, f4, f5, f6, I, cx, f7, f8, i, cy, cz, cA, cB, cC, cD, an int32
	var f9, ga, gb, gc, cE, cF, gd, ge, J, ao, cG, cH, cI, w, cJ, gf int32
	var gg, n, cK, gh, gi, cL, gj, gk, gl, K, gm, gn, aO, aP, cM, cN int32
	var cO, cP, aQ, cQ, cR, aa, u, cS, cT, cU, cV, ab, cW, cX, cY, k int32
	var cZ, gp, gq, c0, gr, gs, gt, l, aR, aS, c1, c2, c3, c4, gu, gv int32
	var c5, c6, c7, gw, aT, ap, c8, p, c9, da, db, dc, gx, gy, gz, gA int32
	var L, dd, de, df, dg, aU, aV, gB, aW, aq, dh, x, ac, ad, ae, af int32
	var di, dj, aX, aY, aZ, a0, N, O, P, Q, dk, dl, ag, ah, ai, R int32
	var S, T, dm, dn, y, z, do, dp, dq, dr, d, ds, e, dt, du, A int32
	var ar, dv, dw, as, dx, dy, aj, at, gC, gD, gE, au, dz, dA, av, dB int32
	var dC, dD, ak int32
	var gF int64
	_, _, _ = dK, fC, gE
	dE = m.G0
	b = dE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a1 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	gF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	if l3 == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto e
	}
	if al == 0 {
		goto D
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto E
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 50564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 29282
	dI = m.G16
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, am+106922, b+16)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	dD = m.G1
	Fn8164(m, dD+50539, 425, dD+1010)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 50564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 29282
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, at+106922, b+48)
	a = m.M
	goto e
aB:
	aj = B + 2
	goto c
aC:
	aj = B + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G9
	dT = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[153])))
	if bc == dS {
		goto aD
	}
	dU = m.G10
	if bc != dU {
		goto aE
	}
aD:
	dV = Fn8390(m, g, bd)
	a = m.M
	c = dV
aF:
	if c == 0 {
		goto aG
	}
	dX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[154])))
	dY = m.G5
	if U != dY {
		goto aH
	}
	dZ = m.G5
	if c != dZ {
		goto i
	}
p:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = m.G9
	ea = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[155])))
	if bk == d9 {
		goto aJ
	}
	eb = m.G10
	if bk != eb {
		goto aK
	}
aJ:
	ec = Fn8390(m, g, bl)
	a = m.M
	D = ec
aL:
	if D != 0 {
		goto aM
	}
	bm = 0
	N = f
	O = bm
	P = 428
	Q = bm
q:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = O
	ah = P
	ai = Q
r:
	if ag == 0 {
		y = ah
		z = ai
		goto s
	}
	R = ag
	S = ah
	T = ai
t:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		y = S
		z = T
		goto s
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		y = S
		z = T
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = T
s:
	if z == 0 {
		d = y
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		d = y
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		d = y
		goto a
	}
	dq = y
	dr = z
aN:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	d = dq
a:
	ds = m.G1
	Fn8164(m, ds+50539, d, ds+1010)
	a = m.M
	e = 0
b:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		A = e
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		A = e
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = e
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		ak = A
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		ak = A
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		ak = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = A
	goto g
F:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aC = l2
		goto aO
	}
	aA = l2
	aB = b + 88 + l2<<2
	a8 = a7
aP:
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dN == 0 {
		aj = aA
		goto c
	}
	a9 = aA + 1
	ba = a8 + -1
	if ba != 0 {
		aA = a9
		aB = aB + 4
		a8 = ba
		goto aP
	}
	aC = a9
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = aC
	C = b + 88 + aC<<2
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if dO == 0 {
		aj = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dP != 0 {
		goto aR
	}
	aj = B + 1
	goto c
ay:
	dL = m.G1
	dM = Fn8358(m, l3, a2, b+72, b+88, l2, al, dL+50564)
	a = m.M
	if dM < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto aA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	goto h
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	dG = m.G1
	dH = Fn8358(m, l3, a2, b+72, b+88, l2, al, dG+50564)
	a = m.M
	if dH < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
az:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	goto E
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dQ == 0 {
		goto aB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dR == 0 {
		goto aC
	}
	bb = B + 4
	if bb != 2 {
		B = bb
		C = C + 16
		goto aQ
	}
	goto h
aE:
	dW = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	c = dW
	goto aF
G:
	if aX == 0 {
		ag = aY
		ah = aZ
		ai = a0
		goto r
	}
	N = aX
	O = aY
	P = aZ
	Q = a0
	goto q
d:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto H
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	aX = af
	aY = ac
	aZ = ad
	a0 = ae
	goto G
I:
	if 1073741823 < aW {
		e = aq
		goto b
	}
	dh = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		e = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aq
	goto b
w:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = gB
	aq = aV
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aW = aU
	aq = h
	goto I
aW:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gv = m.G13
	if gu != gv {
		goto aX
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c5 <= 1073741823 {
		goto aY
	}
	p = l
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+52))
	db = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	if db == 0 {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto K
	}
	gx = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	L = gx
L:
	if L != 0 {
		goto aZ
	}
	x = k
	ac = 0
	ad = aS
	ae = aR
	af = p
	goto d
M:
	c4 = 0
	x = c1
	ac = c4
	ad = c2
	ae = c3
	af = c4
	goto d
a0:
	eo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[156])))
	ep = m.G5
	if V != ep {
		goto a1
	}
	eq = m.G5
	if c != eq {
		goto j
	}
y:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
a2:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G9
	eB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[155])))
	if bC == eA {
		goto a3
	}
	eC = m.G10
	if bC != eC {
		goto a4
	}
a3:
	eD = Fn8390(m, g, bD)
	a = m.M
	F = eD
a5:
	if F != 0 {
		goto a6
	}
	aH = 0
	x = f
	ac = aH
	ad = 430
	ae = aH
	af = aH
	goto d
N:
	if bi == 0 {
		goto a0
	}
	goto p
i:
	bf = 427
	q = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	if q == 0 {
		d = bf
		goto a
	}
	d4 = m.G26
	if q == d4 {
		goto O
	}
	d5 = m.G14
	if q == d5 {
		goto O
	}
	d6 = m.G5
	if q != d6 {
		goto a7
	}
O:
	d7 = m.G26
	aE = base.B2i32(q == d7)
a8:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if aE < 0 {
		d = bf
		goto a
	}
	bi = aE
	goto N
aG:
	be = m.G1
	Fn8164(m, be+50539, 426, be+1010)
	a = m.M
	A = 0
	goto u
aH:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G25
	if aD == d0 {
		goto i
	}
	d1 = m.G27
	if aD != d1 {
		goto a9
	}
	if c == U {
		goto p
	}
	goto i
a9:
	d2 = m.G33
	if aD != d2 {
		goto i
	}
	if c == U {
		goto p
	}
	d3 = m.Env.PyUnicode_Equal(m, c, U)
	a = m.M
	bi = base.B2i32(d3 != 0)
	goto N
a7:
	d8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aE = d8
	goto a8
aK:
	ed = m.Env.PyObject_GetItem(m, g, bl)
	a = m.M
	D = ed
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	v = m.Env.PyObject_VectorcallMethod(m, ef, b+72, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	if v == 0 {
		d = 428
		goto a
	}
	eg = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bt == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto S
	}
	eh = m.G11
	ei = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, eh, v)
	a = m.M
	E = ei
T:
	if E != 0 {
		goto ba
	}
	c1 = v
	c2 = 428
	c3 = 0
	goto M
S:
	if bs == 0 {
		goto bb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if ej != 0 {
		ek = m.G11
		el = Fn8437(m, ek, v)
		a = m.M
		E = el
		goto T
	}
bb:
	em = m.G11
	en = Fn8438(m, em, v)
	a = m.M
	E = en
	goto T
ba:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		e = E
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		e = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = E
	goto b
bc:
	eS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[158])))
	eT = m.G5
	if W != eT {
		goto bd
	}
	eU = m.G5
	if c != eU {
		goto k
	}
z:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G9
	e5 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[155])))
	if bV == e4 {
		goto bf
	}
	e6 = m.G10
	if bV != e6 {
		goto bg
	}
bf:
	e7 = Fn8390(m, g, bW)
	a = m.M
	H = e7
bh:
	if H != 0 {
		goto bi
	}
	bX = 0
	N = f
	O = bX
	P = 432
	Q = bX
	goto q
U:
	if bA == 0 {
		goto bc
	}
	goto y
j:
	bx = 429
	r = m.Env.PyObject_RichCompare(m, c, V, int32(2))
	a = m.M
	if r == 0 {
		d = bx
		goto a
	}
	ev = m.G26
	if r == ev {
		goto V
	}
	ew = m.G14
	if r == ew {
		goto V
	}
	ex = m.G5
	if r != ex {
		goto bj
	}
V:
	ey = m.G26
	aG = base.B2i32(r == ey)
bk:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	if aG < 0 {
		d = bx
		goto a
	}
	bA = aG
	goto U
a1:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = m.G25
	if aF == er {
		goto j
	}
	es = m.G27
	if aF != es {
		goto bl
	}
	if c == V {
		goto y
	}
	goto j
bl:
	et = m.G33
	if aF != et {
		goto j
	}
	if c == V {
		goto y
	}
	eu = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	bA = base.B2i32(eu != 0)
	goto U
bj:
	ez = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aG = ez
	goto bk
a4:
	eE = m.Env.PyObject_GetItem(m, g, bD)
	a = m.M
	F = eE
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aI = m.Env.PyObject_VectorcallMethod(m, eG, b+72, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto Y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if aI == 0 {
		d = 430
		goto a
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		R = aI
		S = 430
		T = 0
		goto t
	}
	eH = m.G33
	bI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bI {
		goto bm
	}
	eI = m.G33
	*(*int32)(unsafe.Add(a, uint32(eI))) = bI + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aI
	eJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eJ
	eK = m.G9
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	if bL == 0 {
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto Z
	}
	eL = m.G9
	eM = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, eL, o)
	a = m.M
	G = eM
aa:
	if G != 0 {
		goto bn
	}
	bN = 0
	N = o
	O = bN
	P = 430
	Q = bN
	goto q
Z:
	if bK == 0 {
		goto bo
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if eN != 0 {
		eO = m.G9
		eP = Fn8437(m, eO, o)
		a = m.M
		G = eP
		goto aa
	}
bo:
	eQ = m.G9
	eR = Fn8438(m, eQ, o)
	a = m.M
	G = eR
	goto aa
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		e = G
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		e = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = G
	goto b
bp:
	fF = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[159])))
	fG = m.G5
	if Y != fG {
		goto bq
	}
	fH = m.G5
	if c != fH {
		goto l
	}
A:
	cn = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[160])))
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[161])))
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fR, aN, fS)
	a = m.M
	if Z == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		k = Z
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	k = Z
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gp = m.G9
	gq = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[162])))
	if cZ == gp {
		goto bs
	}
	gr = m.G10
	if cZ != gr {
		goto bt
	}
bs:
	gs = Fn8390(m, g, c0)
	a = m.M
	l = gs
bu:
	aR = 0
	aS = 434
	if l != 0 {
		goto aW
	}
	c1 = k
	c2 = aS
	c3 = aR
	goto M
ac:
	if bT == 0 {
		goto bp
	}
	goto z
k:
	bQ = 431
	s = m.Env.PyObject_RichCompare(m, c, W, int32(2))
	a = m.M
	if s == 0 {
		d = bQ
		goto a
	}
	eZ = m.G26
	if s == eZ {
		goto ad
	}
	e0 = m.G14
	if s == e0 {
		goto ad
	}
	e1 = m.G5
	if s != e1 {
		goto bv
	}
ad:
	e2 = m.G26
	aK = base.B2i32(s == e2)
bw:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto ae
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if aK < 0 {
		d = bQ
		goto a
	}
	bT = aK
	goto ac
bd:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G25
	if aJ == eV {
		goto k
	}
	eW = m.G27
	if aJ != eW {
		goto bx
	}
	if c == W {
		goto z
	}
	goto k
bx:
	eX = m.G33
	if aJ != eX {
		goto k
	}
	if c == W {
		goto z
	}
	eY = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	bT = base.B2i32(eY != 0)
	goto ac
bv:
	e3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aK = e3
	goto bw
bg:
	e8 = m.Env.PyObject_GetItem(m, g, bW)
	a = m.M
	H = e8
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	h = m.Env.PyObject_VectorcallMethod(m, fa, b+72, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto af
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		goto ag
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	if h == 0 {
		d = 432
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = m.G27
	if fb != fc {
		goto by
	}
	fd = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = m.G27
	if b2 != fe {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(b3) {
		goto bz
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = ff * (1 - b3&3)
	if b4 != 0 {
		goto bA
	}
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		aV = b5
		goto w
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	aV = b7
	goto w
ah:
	R = h
	S = 432
	T = 0
	goto t
m:
	if X != 0 {
		aV = X
		goto w
	}
	goto ah
by:
	fD = m.G5
	fE = m.Env.PyNumber_Or(m, h, fD)
	a = m.M
	X = fE
	goto m
B:
	ce = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if ce == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+60))
	if cf == 0 {
		goto n
	}
	fp = m.G39
	fq = m.G5
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, h, fq)
	a = m.M
	if fp != cg {
		X = cg
		goto m
	}
	fr = m.G39
	ch = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ch {
		goto n
	}
	fs = m.G39
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ci
	if ci != 0 {
		goto n
	}
	ft = m.G39
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	fu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+107322, b)
	a = m.M
	goto ah
ai:
	fm = m.G27
	cc = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	if cc == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+60))
	if cd == 0 {
		goto B
	}
	fn = m.G5
	fo = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, fn)
	a = m.M
	X = fo
	goto m
bz:
	fk = m.G5
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+8)))
	if fl&1 == 0 {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb <= 1073741823 {
		goto bB
	}
	e = h
	goto b
bA:
	fg = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if 15 < uint32(b8) {
		goto ai
	}
	fh = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	b9 = fi * (1 - b8&3)
	if b9 != 0 {
		goto bC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if ca <= 1073741823 {
		goto bD
	}
	e = h
	goto b
bC:
	fj = m.Env.PyLong_FromSsize_t(m, b9|b4)
	a = m.M
	X = fj
	goto m
bD:
	aU = ca + 1
	goto J
bB:
	aU = cb + 1
	goto J
bE:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[163])))
	cr = Fn8399(m, c, fX)
	a = m.M
	if 0 <= cr {
		goto bF
	}
	d = 435
	goto a
aj:
	if cm == 0 {
		goto bE
	}
	goto A
l:
	cj = 433
	t = m.Env.PyObject_RichCompare(m, c, Y, int32(2))
	a = m.M
	if t == 0 {
		d = cj
		goto a
	}
	fM = m.G26
	if t == fM {
		goto ak
	}
	fN = m.G14
	if t == fN {
		goto ak
	}
	fO = m.G5
	if t != fO {
		goto bG
	}
ak:
	fP = m.G26
	aM = base.B2i32(t == fP)
bH:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto al
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if aM < 0 {
		d = cj
		goto a
	}
	cm = aM
	goto aj
bq:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G25
	if aL == fI {
		goto l
	}
	fJ = m.G27
	if aL != fJ {
		goto bI
	}
	if c == Y {
		goto A
	}
	goto l
bI:
	fK = m.G33
	if aL != fK {
		goto l
	}
	if c == Y {
		goto A
	}
	fL = m.Env.PyUnicode_Equal(m, c, Y)
	a = m.M
	cm = base.B2i32(fL != 0)
	goto aj
bG:
	fQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aM = fQ
	goto bH
br:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto am
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cp, fU)
	a = m.M
	if fV != 0 {
		goto bJ
	}
	d = 434
	goto a
am:
	cq = Fn8167(m, aN)
	a = m.M
	if cq != 0 {
		k = cq
		goto ab
	}
	d = 434
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bF:
	if cr == 0 {
		goto bK
	}
	fY = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[164])))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if ct == 0 {
		goto bL
	}
	f0 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, f, cs)
	a = m.M
	j = f0
bM:
	if j != 0 {
		goto bN
	}
	d = 436
	goto a
an:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if cI != 0 {
		goto bO
	}
	if 1073741823 < w {
		goto ao
	}
	cJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[165])))
	n = Fn8156(m, gg)
	a = m.M
	if n == 0 {
		d = an
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G9
	gi = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[166])))
	if cK == gh {
		goto bP
	}
	gj = m.G10
	if cK != gj {
		goto bQ
	}
bP:
	gk = Fn8390(m, g, cL)
	a = m.M
	K = gk
bR:
	if K == 0 {
		goto bS
	}
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G32
	if gm == gn {
		goto bT
	}
	aQ = 0
	cQ = b + 76
	cR = -2147483647
	aa = n
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	u = Fn8157(m, aa, cQ, cR, 0)
	a = m.M
	Fn8127(m, aQ)
	a = m.M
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
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		goto aq
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	if u == 0 {
		d = an
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	if ab == 1073741823 {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		e = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = u
	goto b
bK:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[167])))
	J = Fn8156(m, ge)
	a = m.M
	if J != 0 {
		goto bV
	}
	d = 437
	goto a
bL:
	f1 = m.Env.PyObject_GetAttr(m, f, cs)
	a = m.M
	j = f1
	goto bM
bN:
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cu + 1
bW:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G9
	f3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[166])))
	if cv == f2 {
		goto bX
	}
	f4 = m.G10
	if cv != f4 {
		goto bY
	}
bX:
	f5 = Fn8390(m, g, cw)
	a = m.M
	I = f5
bZ:
	if I != 0 {
		goto b0
	}
	cx = 0
	x = j
	ac = cx
	ad = 436
	ae = j
	af = cx
	goto d
bY:
	f6 = m.Env.PyObject_GetItem(m, g, cw)
	a = m.M
	I = f6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	i = m.Env.PyObject_VectorcallMethod(m, f8, b+72, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto ar
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto as
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto at
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	an = 436
	if i == 0 {
		d = an
		goto a
	}
	f9 = m.G26
	if i == f9 {
		goto au
	}
	ga = m.G14
	if i == ga {
		goto au
	}
	gb = m.G5
	if i != gb {
		goto b1
	}
au:
	gc = m.G26
	cI = base.B2i32(i == gc)
	goto an
b1:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cE <= cF {
		cI = cF
		goto an
	}
	aX = i
	aY = cE
	aZ = 436
	a0 = 0
	goto G
bV:
	ao = Fn8443(m, J, c)
	a = m.M
	if ao == 0 {
		R = J
		S = 437
		T = 0
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		e = ao
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		e = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = ao
	goto b
bQ:
	gl = m.Env.PyObject_GetItem(m, g, cL)
	a = m.M
	K = gl
	goto bR
bO:
	if 1073741823 < w {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	e = i
	goto b
bS:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		d = an
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	cY = 436
	if cX != 0 {
		d = cY
		goto a
	}
	dq = cY
	dr = n
	goto aN
bT:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cM + 1
b2:
	cN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cN + 1
b3:
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto av
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aQ = aP
	cQ = b + 72
	cR = 2
	aa = aO
	goto bU
bt:
	gt = m.Env.PyObject_GetItem(m, g, c0)
	a = m.M
	l = gt
	goto bu
aw:
	if 1073741823 < aT {
		p = ap
		goto x
	}
	c8 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		p = ap
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = ap
	goto x
aX:
	c7 = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if c7 != 0 {
		goto b4
	}
	x = k
	ac = l
	ad = aS
	ae = aR
	af = 0
	goto d
aY:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	aT = c6
	ap = l
	goto aw
b4:
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = gw
	ap = c7
	goto aw
K:
	if da == 0 {
		goto b5
	}
	gy = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if gy != 0 {
		gz = Fn8437(m, k, p)
		a = m.M
		L = gz
		goto L
	}
b5:
	gA = Fn8438(m, k, p)
	a = m.M
	L = gA
	goto L
aZ:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ax
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		e = L
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		e = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = L
	goto b
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, eH, b, d, bH, bI, e, bJ, bK, bL, aT, aU, bM, bN, eI, eJ int32
	var eK, al, bO, am, aV, F, bP, bQ, an, bR, eL, eM, eN, ao, eO, eP int32
	var eQ, ap, bS, bT, eR, bU, eS, bV, eT, eU, c, X, eV, eW, eX, eY int32
	var bW, bX, bY, aq, eZ, aW, x, e0, bZ, aX, b0, aY, b1, e1, G, o int32
	var p, i, b2, e2, e3, e4, b3, b4, b5, e5, e6, e7, ar, e8, b6, e9 int32
	var b7, fa, fb, y, H, b8, b9, fc, fd, I, ca, cb, cc, cd, ce, cf int32
	var aZ, cg, a0, fe, ff, fg, ch, ci, cj, ck, fh, Y, a1, cl, cm, J int32
	var fi, fj, a2, K, Z, cn, co, cp, cq, cr, a3, cs, ct, cu, aa, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, a4, cE, as, a5, a6, cF, at, cG int32
	var fk, fl, fm, fn, cH, fo, cI, fp, fq, au, g, s, av, cJ, fr, fs int32
	var ft, fu, cK, fv, cL, fw, fx, f, L, aw, fy, fz, fA, fB, fC, fD int32
	var fE, ab, cM, cN, a7, fF, a8, cO, cP, t, a9, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, cQ, cR, cS, ax, cT, fQ, fR, fS, fT, cU, fU int32
	var cV, fV, fW, ba, ac, cW, bb, cX, fX, fY, cY, bc, cZ, fZ, N, bd int32
	var c0, c1, c2, be, c3, c4, z, c5, c6, c7, u, O, f0, c8, f1, f2 int32
	var bf, f3, f4, f5, f6, c9, bg, da, db, dc, dd, de, df, dg, P, Q int32
	var R, A, B, dh, ad, ae, di, dj, dk, ay, dl, dm, q, af, az, dn int32
	var do, v, dp, f7, C, w, f8, dq, f9, ga, gb, gc, gd, bh, dr, ds int32
	var bi, ge, dt, bj, du, gf, gg, bk, dv, bl, gh, dw, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, aA, h, bm, bn, ag, aB, gu, dx, dy int32
	var dz, dA, aC, gv, dB, dC, gw, bo, dD, bp, gx, aD, j, bq, aE, D int32
	var aF, dE, dF, gy, aG, dG, aH, aI, aJ, gz, dH, gA, dI, gB, dJ, gC int32
	var br, bs, bt, bu, dK, gD, dL, dM, gE, dN, r, dO, gF, gG, dP, dQ int32
	var gH, gI, ah, dR, dS, dT, dU, dV, gJ, gK, ai, dW, dX, S, dY, dZ int32
	var aK, k, l, n, d0, aL, d1, d2, d3, d4, d5, d6, d7, d8, d9, bv int32
	var bw, bx, by, bz, bA, bB, bC, T, bD, bE, U, bF, V, bG, aM, ea int32
	var eb, aN, ec, ed, ee, ef, aO, eg, eh, ei, ej, ek, el, em, aj, aP int32
	var ak, aQ, aR, en, eo, ep, eq, er, es, et, eu, aS, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, E int32
	_, _, _, _, _, _, _, _, _ = eN, eQ, e4, e7, fm, ft, fP, fS, gw
	W = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == W {
		E = W
		goto b
	}
	bH = 1
	if bH < l2 {
		goto as
	}
	bI = bH
at:
	e = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if e != 0 {
		goto au
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		E = W
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK == 0 {
		eB = W
		goto G
	}
	E = W
b:
	m.G0 = b + 176
	return E
c:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	eG = m.G1
	Fn8894(m, eG+75261, 454, eG+1770)
	a = m.M
	E = 0
	goto b
G:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = eB
	goto b
au:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	if l3 == bL {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT <= -1 {
		goto c
	}
	if aT == 0 {
		goto J
	}
	if l2 == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	bN = 0
	eI = m.G1
	eJ = Fn9055(m, l3, l1+l2<<2, b+144, d, b+132, bN, aT, eI+75306, 1)
	a = m.M
	if eJ < bN {
		goto aw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = eK
ax:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 1
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
az:
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if an != 0 {
		goto aA
	}
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 59616
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bR+67918, b+32)
	a = m.M
aB:
	X = 0
	bw = X
	bx = X
	by = X
	bz = X
	bA = 455
	bB = X
L:
	bC = bw
	T = bx
	bD = d
	bE = by
	U = bz
	bF = bA
	V = bB
	bG = e
M:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aM == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aO == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	em = m.G1
	Fn8894(m, em+75261, bF, em+1770)
	a = m.M
	aj = bC
	aP = bD
	ak = bE
	aQ = 0
	aR = bG
aC:
	en = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	if ak == 0 {
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < er {
		goto r
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = es
	if es != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS == 0 {
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto t
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto P
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		E = aQ
		goto b
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		E = aQ
		goto b
	}
	eB = aQ
	goto G
as:
	bI = l2
	goto at
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eV = m.G26
	if c == eV {
		goto Q
	}
	eW = m.G14
	if c == eW {
		goto Q
	}
	eX = m.G5
	if c != eX {
		goto aE
	}
Q:
	eY = m.G26
	bY = base.B2i32(c == eY)
aF:
	if bY == 0 {
		goto aG
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aW = eZ
aH:
	x = *(*int32)(unsafe.Add(a, uint32(aW)))
	if x == 0 {
		goto aI
	}
	e0 = m.G5
	if x != e0 {
		goto aJ
	}
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bZ != 0 {
		aW = bZ
		goto aH
	}
	aX = 0
	G = aX
	o = aX
	p = aX
aK:
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if i != 0 {
		goto aL
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2 + 59616
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b2+67918, b+112)
	a = m.M
	a5 = 458
	a6 = 0
R:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	q = a5
	af = a6
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	f7 = m.G19
	if dp != 0 {
		goto aM
	}
	k = v
	l = q
	n = 0
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = G
	if aL == 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	d5 = 0
	if p == d5 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bw = af
	bx = d5
	by = c
	bz = k
	bA = l
	bB = n
	goto L
aA:
	eR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[169])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bV == 0 {
		goto aN
	}
	eT = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, an, bU)
	a = m.M
	c = eT
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	goto aB
aw:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 75306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107542
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ao+106922, b)
	a = m.M
	goto c
J:
	if l2 < 1 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	am = al
	goto ax
aN:
	eU = m.Env.PyObject_GetAttr(m, an, bU)
	a = m.M
	c = eU
	goto aO
S:
	bv = 0
	bw = bv
	bx = d8
	by = c
	bz = bv
	bA = d9
	bB = bv
	goto L
aE:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aF
	}
	d8 = bW
	d9 = 456
	goto S
T:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	ay = 458
	if ad == dk {
		q = ay
		af = ae
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		q = ay
		af = ae
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		q = ay
		af = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	q = ay
	af = ae
	goto g
V:
	ad = 0
	goto T
e:
	av = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if av != 0 {
		goto aQ
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ + 59616
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, cJ+67918, b+64)
	a = m.M
	A = 0
	B = 466
d:
	dh = 0
	bC = g
	T = A
	bD = d
	bE = c
	U = dh
	bF = B
	V = dh
	bG = s
	goto M
aG:
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if at != 0 {
		goto aR
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 59616
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, cG+67918, b+48)
	a = m.M
aS:
	d8 = 0
	d9 = 465
	goto S
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1 + 1
aU:
	e1 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	G = x
	o = aY
	p = e1
	goto aK
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		ar = i
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b4 != 0 {
		ar = b4
		goto W
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5 + 59616
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, b5+67918, b+128)
	a = m.M
	goto V
W:
	e8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[170])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b7 == 0 {
		goto aV
	}
	fa = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, ar, b6)
	a = m.M
	y = fa
aW:
	if y == 0 {
		goto V
	}
	H = m.Env.PyNumber_Add(m, y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	if H == 0 {
		ad = y
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto X
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	I = m.Env.PyObject_VectorcallMethod(m, fd, b+144, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	if I != 0 {
		goto aX
	}
	a5 = 458
	a6 = ce
	goto R
aV:
	fb = m.Env.PyObject_GetAttr(m, ar, b6)
	a = m.M
	y = fb
	goto aW
aX:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		a0 = aZ
		goto aY
	}
	cg = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	a0 = cg
aY:
	fe = m.G5
	if c == fe {
		K = cf
		Z = a0
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+87)))
	if fg&1 == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = int32(uint32(ch) >> 3)
	switch ci {
	case 0:
		K = ci
		Z = a0
		goto y
	case 1:
		goto a0
	default:
	}
	fh = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	J = fh
h:
	if J == -1 {
		goto aa
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J
	Z = fi
y:
	if 1073741823 < Z {
		goto ab
	}
	cn = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = co + K
	cq = 0
	if cq < cp {
		goto a1
	}
	cr = cq
a2:
	if K < 0 {
		goto a3
	}
	a3 = K
a4:
	cs = co - a3
	ct = 0
	if ct < cs {
		goto a5
	}
	cu = ct
a6:
	aa = m.Env.PyTuple_FromArray(m, e+a3<<2+16, cu)
	a = m.M
	if aa != 0 {
		goto a7
	}
	as = 459
z:
	a5 = as
	a6 = I
	goto R
a8:
	a4 = 459
	if 1073741823 < a2 {
		as = a4
		goto z
	}
	cE = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		as = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = a4
	goto z
aa:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if fj != 0 {
		goto a8
	}
	K = -1
	Z = a2
	goto y
aZ:
	Y = m.Env.PyNumber_Index(m, c)
	a = m.M
	if Y == 0 {
		goto aa
	}
	a1 = Fn9091(m, Y)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		J = a1
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		J = a1
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = a1
	goto h
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ch&2 != 0 {
		goto a9
	}
	ck = cj
ba:
	J = ck
	goto h
a9:
	ck = 0 - cj
	goto ba
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	if o == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if p == 0 {
		g = I
		s = aa
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		g = I
		s = aa
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		g = I
		s = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = I
	s = aa
	goto e
a1:
	cr = cp
	goto a2
a3:
	a3 = cr
	goto a4
a5:
	cu = cs
	goto a6
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = au
	s = e
	goto e
aR:
	fn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[170])))
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cI == 0 {
		goto bc
	}
	fp = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, at, cH)
	a = m.M
	au = fp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	if au != 0 {
		goto bb
	}
	goto aS
bc:
	fq = m.Env.PyObject_GetAttr(m, at, cH)
	a = m.M
	au = fq
	goto bd
aQ:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[172])))
	fv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cL == 0 {
		goto be
	}
	fw = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, av, cK)
	a = m.M
	f = fw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	L = 466
	aw = 0
	if f == aw {
		A = aw
		B = L
		goto d
	}
	fy = m.G5
	if f != fy {
		goto bg
	}
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+67634)
	a = m.M
	A = aw
	B = L
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, av, cK)
	a = m.M
	f = fx
	goto bf
bg:
	fC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fD = m.G9
	if fC != fD {
		goto bh
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if fE != 1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	t = f
i:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	fG = m.Env.PyDict_Update(m, t, d)
	a = m.M
	if -1 < fG {
		goto bj
	}
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_ExceptionMatches(m, fI)
	a = m.M
	if fJ == 0 {
		A = a9
		B = L
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = m.G1
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, fM+59230, b+80)
	a = m.M
	A = a9
	B = L
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	fF = m.G9
	a8 = Fn8882(m, fF, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	if a8 == a7 {
		A = a7
		B = L
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	t = a8
	goto i
bi:
	ab = m.Env.PyDict_Copy(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	if ab == 0 {
		A = aw
		B = L
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cM <= 1073741823) {
		t = ab
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		t = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = ab
	goto i
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	ax = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ax != 0 {
		goto bk
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT + 59616
	fQ = m.G17
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cT+67918, b+96)
	a = m.M
	P = cS
	Q = 467
	R = 0
f:
	bC = g
	T = P
	bD = t
	bE = c
	U = 0
	bF = Q
	V = R
	bG = s
	goto M
bk:
	fT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[173])))
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cV == 0 {
		goto bl
	}
	fV = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, ax, cU)
	a = m.M
	ba = fV
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	ac = 467
	cW = 0
	if ba == cW {
		goto j
	}
	bb = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if bb == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = am
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = m.G13
	if fX != fY {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	cZ = g
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	N = m.Env.PyNumber_Add(m, fZ, cZ)
	a = m.M
	if N == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	be = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	z = m.Env.PyNumber_Add(m, N, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	if z != 0 {
		goto br
	}
	P = N
	Q = ac
	R = c2
	goto f
bl:
	fW = m.Env.PyObject_GetAttr(m, ax, cU)
	a = m.M
	ba = fW
	goto bm
j:
	P = cW
	Q = ac
	R = 0
	goto f
bo:
	bc = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	if bc == 0 {
		goto j
	}
	cZ = bc
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	c7 = 0
	u = m.Env.PyDict_Copy(m, t)
	a = m.M
	if u == 0 {
		P = 0
		Q = ac
		R = c7
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c8 == 0 {
		goto bs
	}
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+14230)
	a = m.M
	if f2 != 0 {
		goto C
	}
	bf = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, O, z, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	da = bf
bu:
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	aj = g
	aP = t
	ak = c
	aQ = da
	aR = s
	goto aC
bs:
	bg = m.Env.PyObject_Call(m, O, z, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	if bg == 0 {
		P = u
		Q = ac
		R = c7
		goto f
	}
	da = bg
	goto bu
C:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c9
	P = u
	Q = ac
	R = c9
	goto f
bt:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto C
	}
	f4 = m.G1
	f5 = m.G24
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+53211)
	a = m.M
	goto C
aM:
	C = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f7)))
	if C == w {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if dq&67108864 == 0 {
		goto bv
	}
	f9 = Fn8901(m, C, w)
	a = m.M
	bk = f9
al:
	if bk == 0 {
		k = v
		l = q
		n = 0
		goto a
	}
D:
	dv = m.G1
	Fn8894(m, dv+75261, q, dv+1770)
	a = m.M
	Fn9106(m, aq, b+172, b+164, b+168)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G33
	if bl != gh {
		goto bw
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		h = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
	h = c
am:
	bm = 463
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == -1 {
		k = v
		l = bm
		n = h
		goto a
	}
	ag = b + 159
	aB = bn
bx:
	gu = m.G1
	dx = 100
	dy = base.I32_div_s(aB, dx)
	dz = aB - dy*dx
	dA = dz >> 31
	aC = dz ^ dA - dA
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu+492320+aC<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ag+-3))) = uint16(gv)
	dB = ag + -2
	if 198 < uint32(aB+99) {
		ag = dB
		aB = dy
		goto bx
	}
	dC = ag + -3
	gw = base.B2i32(uint32(aC) < 10)
	if uint32(aC) < 10 {
		goto by
	}
	bo = dC
bz:
	dD = b + 158 - bo
	if -1 < bn {
		aD = bo
		j = dD
		goto bA
	}
	if uint32(aC) < 10 {
		goto bB
	}
	bp = ag + -4
bC:
	gx = 45
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gx)
	aD = bp
	j = dD + 1
bA:
	if j == 1 {
		goto bD
	}
	bq = 0
	if bq < j {
		goto bE
	}
	aE = bq
bF:
	D = m.Env.PyUnicode_New(m, aE, int32(127))
	a = m.M
	if D == 0 {
		k = bq
		l = bm
		n = h
		goto a
	}
	aF = aE - j
	dE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dE&32 == 0 {
		goto bG
	}
	if dE&64 != 0 {
		goto bH
	}
	dF = 28
bI:
	aG = D + dF
bJ:
	if aF < 1 {
		goto an
	}
	if aF == 0 {
		goto an
	}
	base.MemoryFill(m, aG, int32(32), aF)
an:
	if j < 1 {
		r = D
		goto E
	}
	dG = j & 3
	if uint32(j) < 4 {
		bs = 0
		goto bK
	}
	aH = 0
bL:
	aI = aG + aF + aH
	aJ = aD + aH
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(gz)
	dH = 1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dH))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dH))) = uint8(gA)
	dI = 2
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dI))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dI))) = uint8(gB)
	dJ = 3
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dJ))) = uint8(gC)
	br = aH + 4
	if j&2147483644 != br {
		aH = br
		goto bL
	}
	if dG == 0 {
		r = D
		goto E
	}
	bs = br
bK:
	bt = aG + (bs + aE - j)
	bu = aD + bs
	dK = dG
bM:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(gD)
	dL = 1
	dM = dK + -1
	if dM != 0 {
		bt = bt + dL
		bu = bu + dL
		dK = dM
		goto bM
	}
	r = D
E:
	dO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	dP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	dQ = 461
	gH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = Fn9109(m, b+144, 4, gH+gI+78, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ah != 0 {
		goto bN
	}
	k = r
	l = dQ
	n = h
	goto a
bv:
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < gb {
		goto k
	}
	if -1 < dq {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if gc&1073741824 == 0 {
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if gd&64 == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bh == 0 {
		goto bO
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 1 <= dr {
		goto bP
	}
	k = v
	l = q
	n = 0
	goto a
k:
	gg = m.Env.PyErr_GivenExceptionMatches(m, C, w)
	a = m.M
	bk = gg
	goto al
bO:
	bj = C
bQ:
	if bj == 0 {
		goto bR
	}
	du = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if du == w {
		goto D
	}
	bj = du
	goto bQ
bP:
	ds = dr
	bi = bh + 16
bS:
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ge == w {
		goto D
	}
	dt = ds + -1
	if dt != 0 {
		ds = dt
		bi = bi + 4
		goto bS
	}
	k = v
	l = q
	n = 0
	goto a
bR:
	gf = m.G23
	bk = base.B2i32(w == gf)
	goto al
bw:
	gi = m.G27
	if bl != gi {
		goto bT
	}
	gj = m.G27
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+44))
	gl = m.T0[gk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = gl
ao:
	if aA != 0 {
		h = aA
		goto am
	}
	k = v
	l = 463
	n = 0
	goto a
bT:
	gm = m.G25
	if bl == gm {
		gn = m.G25
		gp = *(*int32)(unsafe.Add(a, uint32(gn)+44))
		gq = m.T0[gp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = gq
		goto ao
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[176])))
	gt = m.Env.PyObject_Format(m, c, gs)
	a = m.M
	aA = gt
	goto ao
by:
	bo = dB
	goto bz
bB:
	bp = dC
	goto bC
bD:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	dN = m.Env.PyUnicode_FromOrdinal(m, gE)
	a = m.M
	if dN == 0 {
		k = v
		l = bm
		n = h
		goto a
	}
	r = dN
	goto E
bE:
	aE = j
	goto bF
bG:
	gy = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aG = gy
	goto bJ
bH:
	dF = 20
	goto bI
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ai = Fn8882(m, gK, b+140, -2147483647)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if ai == 0 {
		aK = dV
		goto F
	}
	S = 0
	Fn8927(m, ai, S, S, S)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		aK = S
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		aK = S
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aK = S
F:
	k = 0
	l = dQ
	n = aK
	goto a
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fh, d, fi, bf, bg, cg, bh, fj, fk, ac, aE, fl, fm, fn, aF int32
	var ch, ad, ci, bi, p, cj, bj, aG, fo, fp, fq, ck, cl, cm, aH, b int32
	var bk, Q, bl, t, bm, R, bn, S, bo, g, bp, cn, fr, fs, co, cp int32
	var cq, cr, cs, aI, ft, ct, bq, k, aJ, T, u, fu, fv, cu, fw, br int32
	var cv, bs, cw, bt, cx, bu, cy, cz, fx, fy, fz, cA, cB, cC, cD, cE int32
	var cF, fA, fB, fC, fD, cG, cH, cI, cJ, cK, fE, fF, cL, cM, cN, aK int32
	var fG, cO, h, aL, bv, K, L, C, U, fH, fI, cP, fJ, bw, cQ, bx int32
	var cR, cS, by, bz, cT, cU, fK, fL, fM, cV, cW, cX, fN, fO, fP, D int32
	var aM, cY, cZ, al, N, c0, c1, c2, fQ, fR, c3, c4, c5, c6, aN, fS int32
	var c7, bA, i, aO, ae, af, fT, fU, c8, fV, bB, c9, bC, da, bD, db int32
	var bE, dc, dd, fW, fX, fY, de, df, dg, dh, di, O, dj, dk, dl, dm int32
	var dn, fZ, f0, f1, f2, f3, do, f4, f5, am, dp, dq, dr, f6, ds, f7 int32
	var dt, du, dv, f8, dw, f9, ga, q, r, c, gb, dx, gc, gd, ge, gf int32
	var ao, aP, gg, bF, dy, gh, dz, gi, gj, dA, aQ, dB, gk, gl, dC, gm int32
	var gn, dD, dE, dF, aR, gp, dG, bG, l, aS, dH, aT, Z, V, gq, gr int32
	var dI, gs, bH, dJ, bI, dK, bJ, dL, bK, dM, dN, gt, gu, gv, dO, dP int32
	var dQ, bL, v, dR, dS, dT, an, e, ap, gw, dU, gx, gy, bM, dV, gz int32
	var dW, W, gA, gB, gC, gD, gE, aU, dX, dY, gF, dZ, gG, aV, bN, d0 int32
	var d1, d2, d3, d4, aq, d5, bO, bP, bQ, gH, gI, d6, d7, gJ, bR, d8 int32
	var gK, d9, X, gL, gM, gN, gO, gP, aW, ea, eb, gQ, gR, gS, gT, gU int32
	var ec, gV, bS, gW, gX, gY, bT, gZ, g0, bU, g1, g2, ed, g3, bV, g4 int32
	var g5, bW, ee, g6, aX, g7, ef, g8, eg, g9, bX, ha, hb, aY, hc, eh int32
	var hd, he, bY, hf, Y, hg, hh, hi, hj, hk, aZ, ei, ej, bZ, b0, aa int32
	var ek, hl, hm, f, el, em, a0, hn, en, eo, ep, b1, ar, b2, eq, er int32
	var es, et, eu, ho, ev, ew, b3, as, b4, ex, ey, b5, at, b6, ez, eA int32
	var P, eB, a1, a2, eC, eD, b7, b8, b9, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, a3, j, eP, eQ, hp, hq, hr, hs, eR, eS, ht, ca int32
	var eT, hu, hv, cb, a4, cc, cd, eU, eV, au, av, aw, n, E, s, F int32
	var G, H, I, o, J, eW, eX, eY, eZ, e0, e1, w, x, y, z, A int32
	var B, e2, hw, ce, a5, a6, a7, a8, a9, ba, e3, ax, ay, ag, az, ah int32
	var ai, aj, e4, e5, e6, e7, e8, e9, fa, fb, bb, bc, bd, fc, fd, ak int32
	var ab, be, fe, ff, fg, aA, aB int32
	var hx int64
	var hy, hz, aC, aD float64
	_, _, _, _ = fn, fq, fP, f3
	cf = 0
	fh = m.G0
	d = fh - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cf
	fi = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hx
	if l3 == cf {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto g
	}
	if bf == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG + 72403
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG + 107542
	fo = m.G16
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aG+106922, d+32)
	a = m.M
g:
	fg = m.G1
	Fn8894(m, fg+72393, 756, fg+1770)
	a = m.M
	aA = 0
	aB = d
j:
	m.G0 = aB + 96
	return aA
k:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if be == 0 {
		aA = ak
		aB = ab
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		aA = ak
		aB = ab
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		aA = ak
		aB = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = ak
	aB = ab
	goto j
N:
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		ak = bb
		ab = bc
		goto k
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		ak = bb
		ab = bc
		goto k
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ak = bb
	ab = bc
	goto k
l:
	if ah == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if az == 0 {
		ak = ax
		ab = ay
		goto k
	}
	bb = ax
	bc = ay
	bd = az
	goto N
O:
	if 1073741823 < ce {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	e3 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = a5
	ay = d
	ag = a6
	az = a7
	ah = a8
	ai = a9
	aj = ba
	goto l
c:
	e2 = m.G1
	Fn8894(m, e2+72393, B, e2+1770)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = hw
	a5 = 0
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	goto O
aA:
	aH = 0
	bk = cj
	bl = aH
	bm = ad
	bn = aH
	bo = aH
	bp = aH
	b = bk
	Q = bl
	t = bm
	R = bn
	S = bo
	g = bp
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fr = m.G11
	if cn == fr {
		goto aC
	}
	fs = m.G13
	if cn != fs {
		goto aD
	}
aC:
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		bq = co
		k = t
		aJ = co
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cp + 1
	cq = 0
	bq = cq
	k = t
	aJ = cq
P:
	T = bq
	u = 0
v:
	if aJ != 0 {
		goto aE
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fu != fv {
		goto aF
	}
	if cu <= T {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fw+T<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(br)))
	if cv < 1073741824 {
		bt = br
		cx = cv
		goto Q
	}
	bu = br
R:
	a3 = T + 1
	j = bu
aG:
	if u == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	hp = m.G26
	if j == hp {
		goto S
	}
	hq = m.G14
	if j == hq {
		goto S
	}
	hr = m.G5
	if j != hr {
		goto aH
	}
S:
	hs = m.G26
	eS = base.B2i32(j == hs)
aI:
	if eS == 0 {
		T = a3
		u = j
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ht <= ca {
		goto aJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca + 1
	hu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hu+ca<<2))) = j
	T = a3
	u = j
	goto v
aL:
	cm = m.G1
	Fn8894(m, cm+72393, 762, cm+1770)
	a = m.M
	bb = 0
	bc = d
	bd = ad
	goto N
aM:
	if ac == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto g
x:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci + 1
aN:
	bi = 0
	p = m.Env.PyList_New(m, bi)
	a = m.M
	if p == bi {
		goto aL
	}
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj != 0 {
		goto aA
	}
	bj = 0
	w = bj
	x = ad
	y = bi
	z = bj
	A = bj
	B = 764
	goto c
L:
	if l2 != 1 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ch {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aF
	ad = aF
	goto x
M:
	bh = 0
	fj = m.G1
	fk = Fn9055(m, l3, l1+l2<<2, d+88, bh, d+84, l2, bf, fj+72403, bh)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fk < bh {
		goto aM
	}
	if l2 != 0 {
		ad = ac
		goto x
	}
	if ac != 0 {
		ad = ac
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aE + 72403
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aE + 107542
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aE+106922, d+64)
	a = m.M
	goto g
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	goto M
d:
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eW {
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	if eX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if n == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	w = E
	x = H
	y = J
	z = I
	A = F
	B = G
	goto c
i:
	n = au
	E = Q
	s = b
	F = g
	G = av
	H = t
	I = S
	o = aw
	J = R
	goto d
U:
	cc = 764
	cd = 0
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		au = k
		av = cc
		aw = cd
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		au = k
		av = cc
		aw = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	au = k
	av = cc
	aw = cd
	goto i
aQ:
	if cb != 0 {
		a4 = cb
		goto U
	}
	au = k
	av = 764
	aw = 0
	goto i
aD:
	cr = 764
	cs = 0
	aI = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aI == 0 {
		n = 0
		E = Q
		s = b
		F = g
		G = cr
		H = t
		I = S
		o = cs
		J = R
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if ct == 0 {
		au = aI
		av = cr
		aw = cs
		goto i
	}
	bq = -1
	k = aI
	aJ = ct
	goto P
V:
	goto aQ
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	if u == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fA = m.G26
	if b == fA {
		goto Y
	}
	fB = m.G14
	if b == fB {
		goto Y
	}
	fC = m.G5
	if b != fC {
		goto aR
	}
Y:
	fD = m.G26
	cH = base.B2i32(b == fD)
aS:
	if cH != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cI <= 1073741823 {
		goto aU
	}
	ax = p
	ay = d
	ag = Q
	az = b
	ah = R
	ai = S
	aj = g
	goto l
aE:
	cy = m.T0[aJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cy != 0 {
		a3 = T
		j = cy
		goto aG
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto m
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn8918(m, cz, fy)
	a = m.M
	if fz != 0 {
		goto aV
	}
	cb = u
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
	bu = bt
	goto R
aF:
	if cu <= T {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cw {
		bu = bs
		goto R
	}
	bt = bs
	cx = cw
	goto Q
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aR:
	cG = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto aS
	}
	w = Q
	x = b
	y = R
	z = S
	A = g
	B = 765
	goto c
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = m.G11
	if cK == fE {
		goto aW
	}
	fF = m.G13
	if cK != fF {
		goto aX
	}
aW:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		h = b
		aL = cL
		bv = cL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 1
	cN = 0
	h = b
	aL = cN
	bv = cN
Z:
	K = Q
	L = R
	C = S
	U = bv
B:
	if aL != 0 {
		goto aY
	}
	fH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fI = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != fI {
		goto aZ
	}
	if cP <= U {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(fJ+U<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cQ < 1073741824 {
		cS = cQ
		by = bw
		goto aa
	}
	bz = bw
ab:
	D = bz
	aM = U + 1
a0:
	if L == 0 {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	al = 0
	N = Fn9092(m, D, al, al)
	a = m.M
	if N != 0 {
		goto a1
	}
	n = 0
	E = K
	s = h
	F = g
	G = 768
	H = b
	I = C
	o = al
	J = D
	goto d
aU:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	ce = cJ
	a5 = p
	a6 = Q
	a7 = b
	a8 = R
	a9 = S
	ba = g
	goto O
ac:
	eO = 0
	n = eO
	E = eI
	s = eJ
	F = eM
	G = eN
	H = b
	I = eL
	o = eO
	J = eK
	goto d
ad:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	eM = g
	eN = 767
	goto ac
aX:
	aK = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aK == 0 {
		w = Q
		x = b
		y = R
		z = S
		A = g
		B = 767
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	if cO == 0 {
		eE = Q
		eF = aK
		eG = R
		eH = S
		goto ad
	}
	h = aK
	aL = cO
	bv = -1
	goto Z
D:
	n = b7
	E = b8
	s = h
	F = g
	G = b9
	H = b
	I = N
	o = al
	J = D
	goto d
ae:
	gb = m.G5
	if c != gb {
		goto a2
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dx
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	ge = m.G6
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ao = Fn8882(m, gf, d+92, -2147483647)
	a = m.M
	aP = 776
	gg = m.G5
	if ao == dx {
		w = q
		x = b
		y = r
		z = gg
		A = g
		B = aP
		goto c
	}
	bF = 0
	Fn8927(m, ao, bF, bF, bF)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	gh = m.G5
	if 1073741823 < dy {
		w = q
		x = b
		y = r
		z = gh
		A = g
		B = aP
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	gi = m.G5
	if dz != 0 {
		w = q
		x = b
		y = r
		z = gi
		A = g
		B = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	gj = m.G5
	w = q
	x = b
	y = r
	z = gj
	A = g
	B = aP
	goto c
n:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if C != 0 {
		q = K
		r = L
		c = C
		goto ae
	}
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cX + 64060
	fN = m.G43
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cX+10711, d+16)
	a = m.M
	w = K
	x = b
	y = L
	z = 0
	A = g
	B = 775
	goto c
aY:
	cT = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cT != 0 {
		D = cT
		aM = U
		goto a0
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto n
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = Fn8918(m, cU, fL)
	a = m.M
	if fM == 0 {
		eE = K
		eF = h
		eG = L
		eH = C
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(by))) = cS + 1
	bz = by
	goto ab
aZ:
	if cP <= U {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h+16+U<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cR {
		bz = bx
		goto ab
	}
	cS = cR
	by = bx
	goto aa
a1:
	if C == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fQ = m.G11
	if c2 == fQ {
		goto a3
	}
	fR = m.G13
	if c2 != fR {
		goto a4
	}
a3:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		bA = c3
		i = b
		aO = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c4 + 1
	c5 = 0
	bA = c5
	i = b
	aO = c5
ag:
	ae = bA
	af = K
a5:
	if aO != 0 {
		goto a6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fT != fU {
		goto a7
	}
	if c8 <= ae {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fV+ae<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c9 < 1073741824 {
		bD = bB
		db = c9
		goto ah
	}
	bE = bB
ai:
	di = ae + 1
	O = bE
a8:
	if af == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	if dm == 0 {
		goto a9
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn != 0 {
		goto ba
	}
a9:
	fZ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+71878, d)
	a = m.M
	b7 = i
	b8 = O
	b9 = 770
	goto D
a4:
	c6 = 769
	aN = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aN == 0 {
		n = 0
		E = K
		s = h
		F = g
		G = c6
		H = b
		I = N
		o = al
		J = D
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if c7 == 0 {
		b7 = aN
		b8 = K
		b9 = c6
		goto D
	}
	bA = -1
	i = aN
	aO = c7
	goto ag
bb:
	f6 = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ds {
		goto bc
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = ds + 1
bc:
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = m.G5
	if 1073741823 < dv {
		K = O
		L = D
		C = f8
		U = aM
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	f9 = m.G5
	if dw != 0 {
		K = O
		L = D
		C = f9
		U = aM
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ga = m.G5
	K = O
	L = D
	C = ga
	U = aM
	goto B
o:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	q = af
	r = D
	c = N
	goto ae
a6:
	dc = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dc != 0 {
		di = ae
		O = dc
		goto a8
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto o
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn8918(m, dd, fX)
	a = m.M
	if fY != 0 {
		goto bd
	}
	n = i
	E = af
	s = h
	F = g
	G = 769
	H = b
	I = N
	o = al
	J = D
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(bD))) = db + 1
	bE = bD
	goto ai
a7:
	if c8 <= ae {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i+16+ae<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < da {
		bE = bC
		goto ai
	}
	bD = bC
	db = da
	goto ah
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ba:
	do = 770
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[179])))
	am = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	if am == 0 {
		b7 = i
		b8 = O
		b9 = do
		goto D
	}
	dp = m.Env.PySequence_Contains(m, am, N)
	a = m.M
	if !(0 <= dp) {
		n = i
		E = O
		s = h
		F = g
		G = do
		H = b
		I = N
		o = am
		J = D
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dp != 1 {
		ae = di
		af = O
		goto a5
	}
	goto bb
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dA <= aQ {
		goto an
	}
	if aQ <= dA>>1 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ + 1
	gk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aQ<<2))) = c
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G11
	if dC == gm {
		goto bg
	}
	gn = m.G13
	if dC != gn {
		goto bh
	}
bg:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		bG = dD
		l = b
		aS = dD
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
	dF = 0
	bG = dF
	l = b
	aS = dF
ao:
	dH = 16
	aT = c + dH
	Z = bG
	V = g
ap:
	if aS != 0 {
		goto bi
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gq != gr {
		goto bj
	}
	if dI <= Z {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gs+Z<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dJ < 1073741824 {
		bJ = bH
		dL = dJ
		goto aq
	}
	bK = bH
ar:
	bL = Z + 1
	v = bK
bk:
	if V == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dT = 780
	an = 0
	e = Fn9092(m, v, an, an)
	a = m.M
	if e != 0 {
		goto bl
	}
	n = 0
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = an
	J = r
	goto d
an:
	gl = m.Env.PyList_Append(m, p, c)
	a = m.M
	if gl != -1 {
		goto bf
	}
	w = q
	x = b
	y = r
	z = c
	A = g
	B = 777
	goto c
as:
	eI = q
	eJ = eC
	eK = r
	eL = c
	eM = eD
	eN = 779
	goto ac
bh:
	aR = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aR == 0 {
		w = q
		x = b
		y = r
		z = c
		A = g
		B = 779
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	if dG == 0 {
		eC = aR
		eD = g
		goto as
	}
	bG = -1
	l = aR
	aS = dG
	goto ao
q:
	n = e
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = a2
	J = r
	goto d
bm:
	n = a1
	E = q
	s = l
	F = v
	G = 781
	H = b
	I = c
	o = 0
	J = r
	goto d
p:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto at
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	dQ = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dQ != 0 {
		bk = dQ
		bl = q
		bm = b
		bn = r
		bo = c
		bp = V
		b = bk
		Q = bl
		t = bm
		R = bn
		S = bo
		g = bp
		goto aB
	}
	w = q
	x = b
	y = r
	z = c
	A = V
	B = 764
	goto c
bi:
	dM = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dM != 0 {
		bL = Z
		v = dM
		goto bk
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto p
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn8918(m, dN, gu)
	a = m.M
	if gv == 0 {
		eC = l
		eD = V
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	bK = bJ
	goto ar
bj:
	if dI <= Z {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+dH+Z<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dK {
		bK = bI
		goto ar
	}
	bJ = bI
	dL = dK
	goto aq
bl:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gw = m.G25
	if ap != gw {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G25
	if dU != gx {
		goto bo
	}
	hy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(hy, hz) != 0 {
		goto a
	}
	f = 1
b:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f == 0 {
		Z = bL
		V = v
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	en = hn & 96
	if en == 32 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if eo == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ep == 0 {
		goto H
	}
	b1 = 0
	ar = m.Env.PyLong_FromSsize_t(m, b1)
	a = m.M
	if ar == b1 {
		a1 = b1
		goto I
	}
	b2 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, v, ar, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		P = b2
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		P = b2
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	P = b2
e:
	eB = 0
	if eB <= P {
		Z = bL
		V = v
		goto ap
	}
	a1 = eB
I:
	goto bm
bp:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(hl-hm == 0)
	goto b
f:
	ek = 0
	if aa < ek {
		a2 = ek
		goto q
	}
	f = aa
	goto b
J:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = bZ
	goto f
h:
	Y = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if Y == 0 {
		a2 = an
		goto q
	}
	hg = m.G26
	if Y == hg {
		goto av
	}
	hh = m.G14
	if Y == hh {
		goto av
	}
	hi = m.G5
	if Y != hi {
		goto bq
	}
av:
	hj = m.G26
	aZ = base.B2i32(Y == hj)
br:
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ei {
		aa = aZ
		goto f
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej
	if ej != 0 {
		aa = aZ
		goto f
	}
	bZ = aZ
	b0 = Y
	goto J
a:
	f = 0
	goto b
bn:
	gF = m.G27
	if ap != gF {
		goto bs
	}
	if e == c {
		f = 1
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = m.G27
	if dZ != gG {
		goto bt
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != bN {
		goto bu
	}
	aq = int32(uint32(aV) >> 3)
bv:
	if aq == 0 {
		f = 1
		goto b
	}
	if aq == 1 {
		goto bp
	}
	d5 = aq << 2
	bO = c + 8 + d5
	bP = e + d5 + 8
	bQ = aq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(bP)))
	gI = *(*int32)(unsafe.Add(a, uint32(bO)))
	d6 = gH - gI
	if uint32(bQ) < 2 {
		goto bx
	}
	d7 = -4
	if d6 == 0 {
		bO = bO + d7
		bP = bP + d7
		bQ = bQ + -1
		goto bw
	}
bx:
	f = base.B2i32(d6 == 0)
	goto b
bo:
	gy = m.G27
	if dU != gy {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bM) {
		goto by
	}
	dV = 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aC, base.F64_convert_i32_s(gz*(dV-bM&3))) != 0 {
		goto a
	}
	f = dV
	goto b
by:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto a
	}
	dW = bM & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(dW) {
		goto a
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	W = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if W == 0 {
		a2 = an
		goto q
	}
	gA = m.G26
	if W == gA {
		goto aw
	}
	gB = m.G14
	if W == gB {
		goto aw
	}
	gC = m.G5
	if W != gC {
		goto bB
	}
aw:
	gD = m.G26
	aU = base.B2i32(W == gD)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		aa = aU
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY == 0 {
		bZ = aU
		b0 = W
		goto J
	}
	aa = aU
	goto f
bz:
	if dW == 0 {
		goto a
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	gE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	aU = gE
	goto bC
bs:
	gQ = m.G33
	if ap != gQ {
		goto bD
	}
	if e != c {
		goto bE
	}
	f = 1
	goto b
bt:
	gJ = m.G25
	if dZ != gJ {
		goto h
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bR) {
		goto bF
	}
	d8 = 1
	gK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(aD, base.F64_convert_i32_s(gK*(d8-bR&3))) != 0 {
		goto a
	}
	f = d8
	goto b
bu:
	d0 = 3
	d1 = aV & d0
	if d1 != bN&d0 {
		f = 0
		goto b
	}
	d2 = 0
	d3 = 3
	d4 = int32(uint32(aV) >> (uint(d3) % 32))
	if base.B2i32(d4-int32(uint32(bN)>>(uint(d3)%32)) != d2)&base.B2i32(d1 != 1) != 0 {
		f = d2
		goto b
	}
	aq = d4
	goto bv
bF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto a
	}
	d9 = bR & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bG
	}
	if 1 < uint32(d9) {
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto a
	}
bH:
	X = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if X == 0 {
		a2 = an
		goto q
	}
	gL = m.G26
	if X == gL {
		goto ax
	}
	gM = m.G14
	if X == gM {
		goto ax
	}
	gN = m.G5
	if X != gN {
		goto bI
	}
ax:
	gO = m.G26
	aW = base.B2i32(X == gO)
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		aa = aW
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb == 0 {
		bZ = aW
		b0 = X
		goto J
	}
	aa = aW
	goto f
bG:
	if d9 == 0 {
		goto a
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bH
bI:
	gP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	aW = gP
	goto bJ
bD:
	gU = m.G42
	if ap != gU {
		goto bK
	}
	if e != c {
		goto bL
	}
	f = 1
	goto b
bE:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G33
	if gR != gS {
		goto h
	}
	gT = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(gT != 0)
	goto b
bK:
	g5 = m.G38
	if ap != g5 {
		goto h
	}
	bW = 1
	if e == c {
		f = bW
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = m.G38
	if ee != g6 {
		goto bM
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX != g7 {
		goto a
	}
	if aX == 0 {
		f = bW
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if g8 != g9 {
		goto a
	}
	bX = 1
	if aX == bX {
		f = bX
		goto b
	}
	ha = m.Env.Memcmp(m, ef, eg, aX)
	a = m.M
	if ha != 0 {
		goto a
	}
	f = bX
	goto b
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G42
	if ec != gV {
		goto bN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != gW {
		goto a
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gX != gY {
		goto a
	}
	bT = 1
	if bS == bT {
		f = bT
		goto b
	}
	gZ = m.Env.Memcmp(m, e+16, aT, bS)
	a = m.M
	if gZ != 0 {
		goto a
	}
	f = bT
	goto b
bN:
	g0 = m.G38
	if ec != g0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU != g1 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if g2 != g3 {
		goto a
	}
	bV = 1
	if bU == bV {
		f = bV
		goto b
	}
	g4 = m.Env.Memcmp(m, e+16, ed, bU)
	a = m.M
	if g4 != 0 {
		goto a
	}
	f = bV
	goto b
bM:
	hb = m.G42
	if ee != hb {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != hc {
		goto a
	}
	if aY == 0 {
		f = bW
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hd != he {
		goto a
	}
	bY = 1
	if aY == bY {
		f = bY
		goto b
	}
	hf = m.Env.Memcmp(m, eh, aT, aY)
	a = m.M
	if hf == 0 {
		f = bY
		goto b
	}
	goto a
bq:
	hk = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	aZ = hk
	goto br
H:
	es = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if es == 0 {
		goto bO
	}
	et = *(*int32)(unsafe.Add(a, uint32(es)+20))
	if et != 0 {
		eu = 0
		ho = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, v, eu, eu)
		a = m.M
		P = ho
		goto e
	}
bO:
	if en != 32 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if ev == 0 {
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if ew == 0 {
		goto K
	}
	b3 = 0
	as = m.Env.PyLong_FromSsize_t(m, b3)
	a = m.M
	if as == b3 {
		a1 = b3
		goto I
	}
	b4 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, v, as, 0)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		P = b4
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		P = b4
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	P = b4
	goto e
K:
	b5 = 0
	at = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	if at == b5 {
		a1 = b5
		goto I
	}
	b6 = m.Env.PyObject_DelItem(m, v, at)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		P = b6
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		P = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = b6
	goto e
aH:
	eR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if eR < 0 {
		cb = j
		goto V
	}
	eS = eR
	goto aI
aJ:
	hv = m.Env.PyList_Append(m, b, j)
	a = m.M
	if hv == 0 {
		T = a3
		u = j
		goto v
	}
	a4 = j
	goto U
}
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ex, d, c, ey, ez, bh, eA, eB, eC, bi, eD, aB, eE, U, bj, bk int32
	var eF, eG, eH, bl, eI, eJ, eK, H, eL, bm, bn, bo, aC, bp, bq, q int32
	var br, eM, eN, bs, aD, eO, bt, bu, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var bv, bw, eX, h, eY, bx, aE, eZ, by, e0, e1, w, bz, bA, bB, bC int32
	var bD, bE, bF, e2, x, aF, e3, bG, bH, bI, bJ, e4, aG, e5, V, bK int32
	var bL, e6, e7, e8, bM, y, e9, bN, bO, bP, bQ, fa, fb, an, fc, fd int32
	var W, aH, bR, bS, fe, bT, aI, ff, bU, fg, fh, r, fi, bV, aJ, fj int32
	var bW, fk, fl, z, bX, bY, bZ, b0, b1, b2, b3, fm, b4, ao, fn, fo int32
	var fp, b5, l, fq, aK, b6, fr, ap, fs, ft, fu, b7, b8, s, b9, fv int32
	var fw, ca, fx, fy, cb, cc, cd, ce, cf, X, Y, Z, cg, ch, ci, cj int32
	var ck, cl, fz, fA, aa, cm, cn, aq, aL, co, cp, fB, cq, cr, fC, fD int32
	var ar, fE, fF, ab, aM, cs, ct, fG, cu, aN, fH, cv, fI, fJ, i, fK int32
	var cw, cx, fL, fM, fN, cy, fO, cz, fP, ac, cA, cB, cC, fQ, aO, fR int32
	var as, cD, cE, fS, fT, fU, cF, fV, cG, aP, fW, cH, fX, fY, j, fZ int32
	var cI, cJ, f0, f1, f2, cK, f3, cL, f4, ad, cM, cN, cO, f5, aQ, f6 int32
	var at, cP, cQ, f7, f8, f9, cR, cS, ga, gb, au, gc, gd, ae, aR, cT int32
	var cU, cV, aS, af, ge, cW, aT, gf, cX, gg, gh, aU, gi, cY, aV, gj int32
	var cZ, gk, gl, aW, gm, c0, aX, gn, c1, gp, gq, av, c2, gr, c3, c4 int32
	var gs, gt, f, c5, gu, gv, I, aY, c6, c7, c8, gw, gx, gy, gz, gA int32
	var gB, gC, gD, c9, da, db, dc, dd, gE, J, k, de, df, dg, dh, gF int32
	var gG, g, di, aZ, dj, dk, dl, dm, gH, gI, dn, a0, gJ, do, dp, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, dq, dr, gS, e, ds, dt, du, dv, dw int32
	var dx, gT, a1, gU, ag, dy, dz, gV, gW, gX, dA, p, gY, gZ, a2, a3 int32
	var dB, dC, dD, dE, dF, ah, K, dG, g0, g1, n, dH, dI, dJ, dK, dL int32
	var dM, dN, g2, dO, dP, a4, aw, dQ, t, dR, dS, ai, ax, dT, dU, a5 int32
	var dV, g3, o, dW, g4, g5, a6, A, a7, dX, g6, dY, g7, g8, a8, a9 int32
	var dZ, d0, d1, d2, aj, d3, L, d4, d5, d6, d7, d8, d9, ea, eb, ay int32
	var ec, ed, ba, ee, g9, ef, az, eg, eh, bb, bc, bd, B, C, D, be int32
	var ei, ej, N, O, P, Q, R, S, T, ek, el, E, F, G, ak, al int32
	var am, em, en, u, v, eo, ep, b, bf, ha, eq, aA, bg int32
	var hb, hc, er, es, hd, he, et, eu, hf, hg, ev, ew int64
	var hh, hi, hj, hk, hl float64
	ex = m.G0
	d = ex - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ey {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		bg = 0
	}
A:
	m.G0 = d + 32
	return bg
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	bg = aA
	goto A
a:
	bf = 0
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == bf {
		aA = bf
		goto i
	}
	eq = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, eq+72490, b, eq+1278)
	a = m.M
	aA = bf
	goto i
c:
	if v == 0 {
		b = u
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eo {
		b = u
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	if ep != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = u
	goto a
n:
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < em {
		u = al
		v = am
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = en
	if en != 0 {
		u = al
		v = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	u = al
	v = am
	goto c
b:
	if E == 0 {
		u = F
		v = G
		goto c
	}
	ak = E
	al = F
	am = G
	goto n
j:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		E = Q
		F = S
		G = T
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		E = Q
		F = S
		G = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = S
	G = T
	goto b
d:
	if N == 0 {
		u = O
		v = P
		goto c
	}
	Q = 0
	R = N
	S = O
	T = P
	goto j
e:
	be = 0
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		N = C
		O = D
		P = be
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		N = C
		O = D
		P = be
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = C
	O = D
	P = be
	goto d
o:
	Q = bb
	R = bc
	S = bd
	T = 0
	goto j
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dx = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[180])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[184])))
	gU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, a1, gU)
	a = m.M
	if ag == 0 {
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		p = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	p = ag
C:
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gZ = m.G32
	if gY == gZ {
		goto al
	}
	dF = d + 20
	ah = p
	K = 0
	dG = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g1
	n = Fn11824(m, ah, dF, dG)
	a = m.M
	if K == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if n == 0 {
		goto q
	}
	dL = 0
	dM = Fn12049(m, e, n)
	a = m.M
	if dM < dL {
		Q = e
		R = n
		S = ds
		T = dL
		goto j
	}
	if dM == 0 {
		goto an
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = g2
	aw = e
ap:
	if 1073741823 < a4 {
		t = aw
		goto r
	}
	dQ = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	if dQ != 0 {
		t = aw
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = aw
r:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	if ai == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if ax == 0 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dV {
		o = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dV + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = g3
aq:
	dW = 245
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = Fn12064(m, g4, g5)
	a = m.M
	if a6 != 0 {
		goto ar
	}
	N = o
	O = dW
	P = 0
	goto d
F:
	bb = 0
	bc = dt
	bd = du
	goto o
u:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dg + 1
as:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dh
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	g = m.Env.PyObject_VectorcallMethod(m, gG, d+16, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto v
	}
	aZ = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		dk = aZ
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj
at:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if g == 0 {
		b = c4
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G27
	gI = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[186])))
	if dm != gH {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0&1 == 0 {
		goto av
	}
	gJ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = gJ
f:
	ds = 244
	if e != 0 {
		goto aj
	}
	dt = g
	du = ds
	goto F
g:
	if J != 0 {
		k = J
		goto u
	}
	B = f
	C = 0
	D = 244
	goto e
aw:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c7 != 0 {
		goto ax
	}
	dd = dc
ay:
	gE = m.Env.PyLong_FromLong(m, dd+1)
	a = m.M
	J = gE
	goto g
H:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		aA = c9
		goto i
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	aA = db
	goto i
I:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = Fn12063(m, gr, c2)
	a = m.M
	if 0 <= c3 {
		goto az
	}
	b = 242
	goto a
w:
	aF = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyObject_IsInstance(m, e3, x)
	a = m.M
	if bG != -1 {
		goto aA
	}
	B = x
	C = aF
	D = 223
	goto e
ai:
	if l2 != 0 {
		goto aB
	}
	b = 246
	goto a
ah:
	ez = m.G5
	if l2 == ez {
		goto aC
	}
	bh = 197
	if l2 == 0 {
		b = bh
		goto a
	}
	eA = m.G1
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+38944)
	a = m.M
	b = bh
	goto a
aC:
	bi = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[180])))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[181])))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aB, eE)
	a = m.M
	if U == 0 {
		goto aD
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		x = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
	x = U
	goto w
aD:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto J
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bk, eG)
	a = m.M
	if eH != 0 {
		goto aE
	}
	b = 223
	goto a
J:
	bl = Fn11838(m, aB)
	a = m.M
	if bl != 0 {
		x = bl
		goto w
	}
	b = 223
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[186])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = m.Env.PyNumber_Lshift(m, eJ, eK)
	a = m.M
	if H == 0 {
		b = 247
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = Fn12059(m, eL, H, 1)
	a = m.M
	if bm == 0 {
		ak = H
		al = 247
		am = 0
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G27
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[186])))
	if br != eM {
		goto aF
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD&1 == 0 {
		goto aG
	}
	eO = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = eO
h:
	if h != 0 {
		goto aH
	}
	b = 248
	goto a
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bt != 0 {
		goto aJ
	}
	bw = bv
aK:
	eX = m.Env.PyLong_FromLong(m, bw+-1)
	a = m.M
	h = eX
	goto h
aF:
	eU = m.G25
	if br != eU {
		goto aL
	}
	hh = *(*float64)(unsafe.Add(a, uint32(q)+8))
	eV = m.Env.PyFloat_FromDouble(m, base.F64_add(hh, float64(-1)))
	a = m.M
	h = eV
	goto h
aG:
	bt = aD & 2
	bu = int32(uint32(aD) >> 3)
	if bu == 1 {
		goto aI
	}
	if bu != 2 {
		goto aM
	}
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	er = hb<<30 | hc
	if bt != 0 {
		goto aN
	}
	es = er
aO:
	eP = m.Env.PyLong_FromLongLong(m, es+-1)
	a = m.M
	h = eP
	goto h
aM:
	eQ = m.G27
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eT = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, q, bs)
	a = m.M
	h = eT
	goto h
aN:
	es = 0 - er
	goto aO
aL:
	eW = m.Env.PyNumber_Subtract(m, q, bs)
	a = m.M
	h = eW
	goto h
aJ:
	bw = 0 - bv
	goto aK
aH:
	eY = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[187])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if by == 0 {
		goto aP
	}
	e0 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aE, bx)
	a = m.M
	w = e0
aQ:
	bz = 248
	if w == 0 {
		dt = h
		du = bz
		goto F
	}
	bA = 0
	bB = Fn12060(m, h, w)
	a = m.M
	if bB < bA {
		Q = w
		R = h
		S = bz
		T = bA
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if bB != 0 {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c2 = e2
	goto I
aP:
	e1 = m.Env.PyObject_GetAttr(m, aE, bx)
	a = m.M
	w = e1
	goto aQ
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if bG == 0 {
		goto P
	}
	bJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[180])))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[181])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aG, e5)
	a = m.M
	if V == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		y = V
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	y = V
Q:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = m.Env.PyObject_IsInstance(m, e9, y)
	a = m.M
	if bN != -1 {
		goto aS
	}
	B = y
	C = aF
	D = 224
	goto e
aT:
	fe = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[183])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bU == 0 {
		goto aU
	}
	fg = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aI, bT)
	a = m.M
	r = fg
aV:
	if r != 0 {
		goto aW
	}
	b = 226
	goto a
P:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bQ
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb
	an = 225
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	W = Fn11824(m, fd, d+20, -2147483647)
	a = m.M
	if W == bQ {
		b = an
		goto a
	}
	aH = 0
	Fn11865(m, W, aH, aH, aH)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		b = an
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = an
	goto a
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto R
	}
	e6 = m.G20
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bL, e7)
	a = m.M
	if e8 != 0 {
		goto aX
	}
	b = 224
	goto a
R:
	bM = Fn11838(m, aG)
	a = m.M
	if bM != 0 {
		y = bM
		goto Q
	}
	b = 224
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bN != 0 {
		goto aT
	}
	goto P
aU:
	fh = m.Env.PyObject_GetAttr(m, aI, bT)
	a = m.M
	r = fh
	goto aV
aW:
	fi = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[183])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bW == 0 {
		goto aY
	}
	fk = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aJ, bV)
	a = m.M
	z = fk
aZ:
	bX = 226
	if z == 0 {
		B = r
		C = aF
		D = bX
		goto e
	}
	bY = Fn12038(m, r, z)
	a = m.M
	if 0 <= bY {
		goto a0
	}
	B = r
	C = z
	D = bX
	goto e
aY:
	fl = m.Env.PyObject_GetAttr(m, aJ, bV)
	a = m.M
	z = fl
	goto aZ
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY == 0 {
		goto a1
	}
	fm = m.G1
	b4 = 228
	ao = m.Env.PyObject_Str(m, b3)
	a = m.M
	if ao == 0 {
		b = b4
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[188])))
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = m.G33
	if fo == fp {
		l = ao
		goto a2
	}
	b5 = Fn12018(m, ao, fn)
	a = m.M
	if b5 == 0 {
		b = b4
		goto a
	}
	l = b5
a2:
	fq = m.G1
	aK = 0
	b6 = 228
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = m.Env.PyObject_Str(m, fr)
	a = m.M
	if ap != 0 {
		goto a3
	}
	Y = 0
	Z = b6
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		E = Y
		F = Z
		G = aK
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		E = Y
		F = Z
		G = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = Y
	F = Z
	G = aK
	goto b
a1:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cq = Fn12062(m, b3, fB)
	a = m.M
	if 0 <= cq {
		goto a4
	}
	b = 229
	goto a
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn11824(m, fA, d+12, -2147483647)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	aq = 227
	if aa == 0 {
		b = aq
		goto a
	}
	aL = 0
	Fn11865(m, aa, aL, aL, aL)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		b = aq
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		b = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = aq
	goto a
a3:
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[188])))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = m.G33
	if ft == fu {
		s = ap
		goto a6
	}
	b7 = 0
	b8 = Fn12018(m, ap, fs)
	a = m.M
	if b8 == b7 {
		Y = b7
		Z = b6
		goto V
	}
	s = b8
a6:
	b9 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	fx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = 25
	cd = 31
	ce = 2
	cf = 7
	X = Fn12061(m, d+16, 4, fx+fy+33, cb<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(cb)>>(uint(ce)%32))&cf|(ca<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(ca)>>(uint(ce)%32))&cf))
	a = m.M
	if X != 0 {
		goto a5
	}
	Y = s
	Z = 227
	goto V
a4:
	if cq == 0 {
		goto a7
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cr
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fD
	ar = 230
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ab = Fn11824(m, fF, d+20, -2147483647)
	a = m.M
	if ab == cr {
		b = ar
		goto a
	}
	aM = 0
	Fn11865(m, ab, aM, aM, aM)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		b = ar
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	b = ar
	goto a
a7:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[183])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cv == 0 {
		goto a8
	}
	fI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, aN, cu)
	a = m.M
	i = fI
a9:
	if i != 0 {
		goto ba
	}
	b = 232
	goto a
a8:
	fJ = m.Env.PyObject_GetAttr(m, aN, cu)
	a = m.M
	i = fJ
	goto a9
ba:
	fK = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[192])))
	if i != cw {
		goto bb
	}
	ac = 1
k:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if ac == 0 {
		goto bc
	}
	cC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[180])))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[193])))
	fR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aO, fR)
	a = m.M
	if as == 0 {
		goto bd
	}
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cD {
		af = as
		goto l
	}
	cV = cD
	aS = as
be:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cV + 1
	af = aS
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ge = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[194])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cX == 0 {
		goto bf
	}
	gg = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, aT, cW)
	a = m.M
	aU = gg
bg:
	if aU != 0 {
		goto bh
	}
	b = 239
	goto a
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fL = m.G27
	if cx != fL {
		goto bi
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fM&-6 != 8 {
		ac = 0
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = base.B2i32(fP == 4)
	goto k
bi:
	fN = m.G25
	if cx == fN {
		hi = *(*float64)(unsafe.Add(a, uint32(i)+8))
		ac = base.F64_eq(hi, float64(4))
		goto k
	}
	cy = 0
	fO = m.Env.PyObject_RichCompare(m, i, cw, int32(2))
	a = m.M
	cz = Fn12046(m, fO)
	a = m.M
	if cy <= cz {
		ac = cz
		goto k
	}
	bb = cy
	bc = i
	bd = 232
	goto o
bc:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[183])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bj
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, aP, cG)
	a = m.M
	j = fX
bk:
	if j != 0 {
		goto bl
	}
	b = 234
	goto a
bd:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aa
	}
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cE, fT)
	a = m.M
	if fU != 0 {
		goto bm
	}
	b = 233
	goto a
aa:
	cF = Fn11838(m, aO)
	a = m.M
	if cF != 0 {
		af = cF
		goto l
	}
	b = 233
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bj:
	fY = m.Env.PyObject_GetAttr(m, aP, cG)
	a = m.M
	j = fY
	goto bk
bl:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[195])))
	if j != cI {
		goto bn
	}
	ad = 1
m:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if ad == 0 {
		goto bo
	}
	cO = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[180])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[196])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, f5, aQ, f6)
	a = m.M
	if at == 0 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(at)))
	if cP < 1073741824 {
		cV = cP
		aS = at
		goto be
	}
	af = at
	goto l
bn:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = m.G27
	if cJ != f0 {
		goto bq
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f1&-6 != 8 {
		ad = 0
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = base.B2i32(f4 == 6)
	goto m
bq:
	f2 = m.G25
	if cJ == f2 {
		hj = *(*float64)(unsafe.Add(a, uint32(j)+8))
		ad = base.F64_eq(hj, float64(6))
		goto m
	}
	cK = 0
	f3 = m.Env.PyObject_RichCompare(m, j, cI, int32(2))
	a = m.M
	cL = Fn12046(m, f3)
	a = m.M
	if cK <= cL {
		ad = cL
		goto m
	}
	bb = cK
	bc = j
	bd = 234
	goto o
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb
	au = 237
	gc = m.G34
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ae = Fn11824(m, gd, d+20, -2147483647)
	a = m.M
	if ae == cS {
		b = au
		goto a
	}
	aR = 0
	Fn11865(m, ae, aR, aR, aR)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		b = au
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		b = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = au
	goto a
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ac
	}
	f7 = m.G20
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f8)
	a = m.M
	if f9 != 0 {
		goto br
	}
	b = 235
	goto a
ac:
	cR = Fn11838(m, aQ)
	a = m.M
	if cR != 0 {
		af = cR
		goto l
	}
	b = 235
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bf:
	gh = m.Env.PyObject_GetAttr(m, aT, cW)
	a = m.M
	aU = gh
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[198])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto bs
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aV, cY)
	a = m.M
	aW = gk
bt:
	if aW != 0 {
		goto bu
	}
	b = 240
	goto a
bs:
	gl = m.Env.PyObject_GetAttr(m, aV, cY)
	a = m.M
	aW = gl
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	gm = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[198])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if c1 == 0 {
		goto bv
	}
	gp = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, aX, c0)
	a = m.M
	av = gp
bw:
	if av != 0 {
		goto bx
	}
	b = 241
	goto a
bv:
	gq = m.Env.PyObject_GetAttr(m, aX, c0)
	a = m.M
	av = gq
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	c2 = av
	goto I
az:
	if c3 == 0 {
		goto H
	}
	c4 = 244
	gs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn12064(m, gs, gt)
	a = m.M
	if f == 0 {
		b = c4
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m.G27
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[186])))
	if c5 != gu {
		goto by
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aY&1 == 0 {
		goto bz
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		k = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
	k = I
	goto u
by:
	gB = m.G25
	if c5 != gB {
		goto bA
	}
	hk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gC = m.Env.PyFloat_FromDouble(m, base.F64_add(hk, float64(1)))
	a = m.M
	J = gC
	goto g
bz:
	c7 = aY & 2
	c8 = int32(uint32(aY) >> 3)
	if c8 == 1 {
		goto aw
	}
	if c8 != 2 {
		goto bB
	}
	hd = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	he = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	et = hd<<30 | he
	if c7 != 0 {
		goto bC
	}
	eu = et
bD:
	gw = m.Env.PyLong_FromLongLong(m, eu+1)
	a = m.M
	J = gw
	goto g
bB:
	gx = m.G27
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	J = gA
	goto g
bC:
	eu = 0 - et
	goto bD
bA:
	gD = m.Env.PyNumber_Add(m, f, I)
	a = m.M
	J = gD
	goto g
ax:
	dd = 0 - dc
	goto ay
bE:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if do != 0 {
		goto bF
	}
	dr = dq
bG:
	gS = m.Env.PyLong_FromLong(m, dr+-1)
	a = m.M
	e = gS
	goto f
au:
	gP = m.G25
	if dm != gP {
		goto bH
	}
	hl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gQ = m.Env.PyFloat_FromDouble(m, base.F64_add(hl, float64(-1)))
	a = m.M
	e = gQ
	goto f
av:
	do = a0 & 2
	dp = int32(uint32(a0) >> 3)
	if dp == 1 {
		goto bE
	}
	if dp != 2 {
		goto bI
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	ev = hf<<30 | hg
	if do != 0 {
		goto bJ
	}
	ew = ev
bK:
	gK = m.Env.PyLong_FromLongLong(m, ew+-1)
	a = m.M
	e = gK
	goto f
bI:
	gL = m.G27
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gO = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, g, dn)
	a = m.M
	e = gO
	goto f
bJ:
	ew = 0 - ev
	goto bK
bH:
	gR = m.Env.PyNumber_Subtract(m, g, dn)
	a = m.M
	e = gR
	goto f
bF:
	dr = 0 - dq
	goto bG
q:
	ak = e
	al = 243
	am = 0
	goto n
ak:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bL
	}
	gV = m.G20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dz, gW)
	a = m.M
	if gX == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dA = Fn11838(m, a1)
	a = m.M
	if dA == 0 {
		goto q
	}
	p = dA
	goto C
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB + 1
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dC + 1
bN:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	dF = d + 16
	ah = a2
	K = a3
	dG = 3
	goto am
an:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(dO <= 1073741823) {
		t = n
		goto r
	}
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	a4 = dP
	aw = n
	goto ap
ar:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		N = o
		O = dW
		P = a6
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dX {
		dY = a7
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dX + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = g6
bO:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dY
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g8 = m.G32
	if g7 == g8 {
		goto bP
	}
	aj = o
	d3 = d + 20
	L = 0
	d4 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	d5 = Fn11824(m, aj, d3, d4)
	a = m.M
	if L == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	if d5 != 0 {
		goto bR
	}
	b = 245
	goto a
bP:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dZ + 1
bS:
	d0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d0 + 1
bT:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	aj = a8
	d3 = d + 16
	L = a9
	d4 = 2
	goto bQ
bR:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d5
	if ay == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ee {
		ef = ba
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ef = g9
bU:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eg {
		goto z
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eh
	if eh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = ef
	goto A
}
