//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p72"
	"unsafe"
)

func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, bp, eD, aC, bq, aV, br, aW, bs, eE, eF, aX, bt, aY, bu int32
	var aD, eG, eH, eI, eJ, eK, bv, aZ, a0, bw, eL, bx, by, a1, J, K int32
	var eM, eN, eO, eP, bz, bA, a2, s, eQ, eR, L, bB, eS, eT, i, a3 int32
	var ae, bC, bD, bE, d, eU, bF, eV, bG, eW, eX, g, bH, eY, a4, eZ int32
	var af, bI, bJ, e0, e1, e2, bK, k, e3, e4, e5, e6, bL, e7, e8, bM int32
	var ag, e9, fa, a5, a6, bN, bO, bP, bQ, ah, bR, N, bS, l, bT, bU int32
	var bV, bW, bX, bY, fb, fc, fd, fe, bZ, b0, b1, b2, b3, ff, b4, fg int32
	var b5, fh, fi, a7, b6, b7, c, fj, b8, fk, b9, fl, fm, j, aE, fn int32
	var fo, fp, fq, ca, cb, cc, cd, ce, cf, fr, a8, fs, ai, cg, ch, ft int32
	var fu, fv, ci, t, fw, fx, a9, ba, cj, ck, cl, cm, aj, cn, O, co int32
	var n, cp, cq, cr, cs, fy, fz, fA, fB, ct, cu, cv, cw, cx, cy, fC int32
	var bb, fD, ak, cz, cA, fE, fF, fG, cB, cC, fH, bc, fI, al, cD, cE int32
	var fJ, fK, fL, cF, u, fM, fN, bd, be, cG, cH, cI, cJ, cK, am, P int32
	var cL, o, cM, cN, cO, cP, cQ, fO, fP, fQ, fR, cR, cS, cT, cU, cV int32
	var cW, fS, fT, v, fU, fV, bf, bg, cX, cY, cZ, c0, c1, Q, c2, aF int32
	var fW, x, c3, R, c4, c5, c6, c7, c8, c9, da, aG, db, dc, dd, de int32
	var df, fX, bh, fY, an, dg, dh, fZ, f0, f1, di, p, dj, f2, bi, f3 int32
	var ao, dk, dl, f4, f5, f6, dm, S, f7, f8, bj, bk, dn, do, dp, dq int32
	var dr, ap, ds, T, q, dt, du, dv, dw, dx, dy, f9, ga, gb, gc, dz int32
	var dA, dB, dC, dD, dE, gd, ge, aH, dF, dG, dH, dI, dJ, U, V, W int32
	var X, r, gf, dK, gg, dL, gh, gi, y, gj, gk, bl, bm, dM, dN, dO int32
	var dP, Y, dQ, z, dR, gl, A, dS, Z, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, aI, d2, d3, d4, d5, aq, ar, as, at, au, d6, d7, aJ, av int32
	var aw, B, d8, d9, ea, eb, bn, bo, h, ec, aK, aL, aM, aN, ed, ee int32
	var ax, ay, az, aa, ab, ac, ad, ef, eg, aO, aP, C, eh, ei, ej, ek int32
	var el, e, f, em, D, E, F, en, eo, G, H, I, ep, eq, er, es int32
	var w, aQ, et, eu, aR, ev, ew, aA, aS, gm, gn, gp, aT, ex, ey, aU int32
	var ez, eA, eB, aB int32
	var gq int64
	_, _ = eI, gp
	eC = m.G0
	b = eC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	gq = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gq
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto f
	}
	if aC == 0 {
		goto C
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto D
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 64874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 21592
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aD+102398, b)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ez {
		goto n
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eA
	if eA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	eB = m.G1
	Fn956(m, eB+64855, 369, eB+2608)
	a = m.M
	aB = 0
h:
	m.G0 = b + 80
	return aB
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 64874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 21592
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aS+102398, b+32)
	a = m.M
	goto f
aF:
	aA = J + 2
	goto c
aG:
	aA = J + 3
	goto c
i:
	bA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	L = Fn942(m, eR, b+64, 1)
	a = m.M
	if L != 0 {
		goto aH
	}
	bB = m.G1
	Fn956(m, bB+64855, 381, bB+2608)
	a = m.M
	w = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		aB = w
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		aB = w
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		aB = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aB = w
	goto h
E:
	bv = (2 - l2) & 3
	if bv == 0 {
		a1 = l2
		goto aI
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bw = bv
aJ:
	eL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eL == 0 {
		aA = aZ
		goto c
	}
	bx = aZ + 1
	by = bw + -1
	if by != 0 {
		aZ = bx
		a0 = a0 + 4
		bw = by
		goto aJ
	}
	a1 = bx
aI:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = a1
	K = b + 56 + a1<<2
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	if eM == 0 {
		aA = J
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eN != 0 {
		goto aL
	}
	aA = J + 1
	goto c
aC:
	eJ = m.G1
	eK = Fn1096(m, l3, bq, b+64, b+56, l2, aC, eJ+64874)
	a = m.M
	if eK < 0 {
		goto f
	}
	goto E
C:
	if l2 != 2 {
		goto aE
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto i
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eE = m.G1
	eF = Fn1096(m, l3, bq, b+64, b+56, l2, aC, eE+64874)
	a = m.M
	if eF < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto E
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto D
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eO == 0 {
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eP == 0 {
		goto aG
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aK
	}
	goto i
aH:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[2])))
	i = Fn943(m, L, eT)
	a = m.M
	if i != 0 {
		goto aQ
	}
	a3 = 0
	aq = 381
	ar = L
	as = a3
	at = a3
	au = a3
F:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aJ = aq
	av = as
	aw = at
	B = au
p:
	if B == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	ea = m.G1
	Fn956(m, ea+64855, aJ, ea+2608)
	a = m.M
	eb = 0
	if i != 0 {
		D = av
		E = eb
		F = aw
		goto d
	}
	G = av
	H = eb
	I = aw
r:
	if I == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if G == 0 {
		w = H
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		w = H
		goto j
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		w = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		G = D
		H = E
		I = F
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		G = D
		H = E
		I = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = D
	H = E
	I = F
	goto r
a:
	em = m.G1
	Fn956(m, em+64855, f, em+2608)
	a = m.M
	D = e
	E = bE
	F = d
	goto d
G:
	e = 0
	f = el
	goto a
H:
	D = ek
	E = 0
	F = d
	goto d
k:
	if C == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ej = m.G1
	Fn956(m, ej+64855, aO, ej+2608)
	a = m.M
	ek = aP
	goto H
l:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aO = ab
	aP = ac
	C = ad
	goto k
m:
	if ax == 0 {
		aO = ay
		aP = c
		C = az
		goto k
	}
	aa = ax
	ab = ay
	ac = c
	ad = az
	goto l
I:
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ax = aK
	ay = aL
	az = aN
	goto m
aR:
	aK = Y
	aL = 390
	aM = y
	aN = z
	goto I
b:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if ec <= 1073741823 {
		goto aS
	}
	D = c
	E = h
	F = h
	goto d
u:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto b
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	if ae == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	bE = 0
	d = m.Env.PySet_New(m, bE)
	a = m.M
	if d == 0 {
		el = 383
		goto G
	}
	eU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[4])))
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bG == 0 {
		goto aT
	}
	eW = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, s, bF)
	a = m.M
	g = eW
aU:
	if g != 0 {
		goto aV
	}
	el = 385
	goto G
aT:
	eX = m.Env.PyObject_GetAttr(m, s, bF)
	a = m.M
	g = eX
	goto aU
aV:
	bH = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[6])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a4, eZ)
	a = m.M
	if af == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		k = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
	k = af
K:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[7])))
	e5 = m.Env.PyObject_GetOptionalAttr(m, g, e4, b+64)
	a = m.M
	if e5 != 0 {
		goto aX
	}
	e6 = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bL {
		goto aY
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = bL + 1
aY:
	e8 = m.G5
	ag = e8
aZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G28
	if e9 == fa {
		goto a0
	}
	ah = k
	bR = b + 68
	N = 0
	bS = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	l = Fn966(m, ah, bR, bS)
	a = m.M
	if N == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	if l != 0 {
		goto a2
	}
	e = g
	f = 386
	goto a
aW:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto N
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e1)
	a = m.M
	if e2 != 0 {
		goto a3
	}
	e = g
	f = 386
	goto a
N:
	bK = Fn959(m, a4)
	a = m.M
	if bK != 0 {
		k = bK
		goto K
	}
	e = g
	f = 386
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		ag = bM
		goto aZ
	}
	aa = k
	ab = 386
	ac = g
	ad = 0
	goto l
a0:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ah = a5
	bR = b + 64
	N = a6
	bS = 3
	goto a1
a2:
	fb = m.G23
	if l == fb {
		goto P
	}
	fc = m.G24
	if l == fc {
		goto P
	}
	fd = m.G5
	if l != fd {
		goto a6
	}
P:
	fe = m.G23
	b1 = base.B2i32(l == fe)
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b1 == 0 {
		c = g
		goto R
	}
	ff = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[7])))
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b5 == 0 {
		goto a8
	}
	fh = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, g, b4)
	a = m.M
	a7 = fh
a9:
	if a7 != 0 {
		goto ba
	}
	e = g
	f = 387
	goto a
x:
	gf = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[8])))
	gg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dL == 0 {
		goto bb
	}
	gh = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, s, dK)
	a = m.M
	y = gh
bc:
	if y != 0 {
		goto bd
	}
	aa = r
	ab = 390
	ac = c
	ad = 0
	goto l
e:
	if V == 0 {
		aJ = U
		av = W
		aw = d
		B = X
		goto p
	}
	aq = U
	ar = V
	as = W
	at = d
	au = X
	goto F
a6:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a7
	}
	U = 386
	V = l
	W = g
	X = bZ
	goto e
R:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[8])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto be
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	j = fl
bf:
	aE = 389
	if j == 0 {
		e = c
		f = aE
		goto a
	}
	fn = m.G23
	if j == fn {
		goto S
	}
	fo = m.G24
	if j == fo {
		goto S
	}
	fp = m.G5
	if j != fp {
		goto bg
	}
S:
	fq = m.G23
	cc = base.B2i32(j == fq)
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if cc == 0 {
		goto U
	}
	cf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[5])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[6])))
	fs = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a8, fs)
	a = m.M
	if ai == 0 {
		goto bi
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg + 1
	t = ai
V:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fx = m.G28
	if fw == fx {
		goto bj
	}
	aj = t
	cn = b + 68
	O = 0
	co = -2147483646
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	n = Fn966(m, aj, cn, co)
	a = m.M
	if O == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if n == 0 {
		e = c
		f = aE
		goto a
	}
	fy = m.G23
	if n == fy {
		goto X
	}
	fz = m.G24
	if n == fz {
		goto X
	}
	fA = m.G5
	if n != fA {
		goto bl
	}
X:
	fB = m.G23
	cv = base.B2i32(n == fB)
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if cv != 0 {
		goto U
	}
	cy = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[9])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if ak == 0 {
		goto bn
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz + 1
	r = ak
	goto x
a8:
	fi = m.Env.PyObject_GetAttr(m, g, b4)
	a = m.M
	a7 = fi
	goto a9
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	c = a7
	goto R
be:
	fm = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	j = fm
	goto bf
bg:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ca <= cb {
		cc = cb
		goto bh
	}
	U = 389
	V = j
	W = c
	X = ca
	goto e
U:
	cC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[6])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if al == 0 {
		goto bo
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		u = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cD + 1
	u = al
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = m.G28
	if fM == fN {
		goto bp
	}
	cK = b + 68
	am = u
	P = 0
	cL = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	o = Fn966(m, am, cK, cL)
	a = m.M
	if P == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cQ = 391
	if o == 0 {
		e = c
		f = cQ
		goto a
	}
	fO = m.G23
	if o == fO {
		goto ac
	}
	fP = m.G24
	if o == fP {
		goto ac
	}
	fQ = m.G5
	if o != fQ {
		goto br
	}
ac:
	fR = m.G23
	cT = base.B2i32(o == fR)
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if cT == 0 {
		goto ae
	}
	cW = m.Env.PySequence_Contains(m, a2, c)
	a = m.M
	if cW < 0 {
		e = c
		f = cQ
		goto a
	}
	if cW != 0 {
		goto ae
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[10])))
	v = Fn944(m, fT)
	a = m.M
	if v != 0 {
		goto bt
	}
	e = c
	f = 392
	goto a
bi:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bu
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, ch, fu)
	a = m.M
	if fv == 0 {
		e = c
		f = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	ci = Fn959(m, a8)
	a = m.M
	if ci == 0 {
		e = c
		f = aE
		goto a
	}
	t = ci
	goto V
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	aj = a9
	cn = b + 64
	O = ba
	co = 3
	goto bk
bl:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bm
	}
	U = 389
	V = n
	W = c
	X = ct
	goto e
bn:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ag
	}
	fE = m.G17
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cA, fF)
	a = m.M
	if fG != 0 {
		goto bx
	}
	e = c
	f = 390
	goto a
ag:
	cB = Fn959(m, bb)
	a = m.M
	if cB != 0 {
		r = cB
		goto x
	}
	e = c
	f = 390
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bo:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	fJ = m.G17
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cE, fK)
	a = m.M
	if fL != 0 {
		goto by
	}
	e = c
	f = 391
	goto a
ah:
	cF = Fn959(m, bc)
	a = m.M
	if cF != 0 {
		u = cF
		goto aa
	}
	e = c
	f = 391
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	cK = b + 64
	am = bd
	P = be
	cL = 3
	goto bq
br:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bs
	}
	ax = o
	ay = 391
	az = cR
	goto m
ae:
	df = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[5])))
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[6])))
	fY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bh, fY)
	a = m.M
	if an == 0 {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		p = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
	p = an
aj:
	dj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[5])))
	bi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[11])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ao == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		S = ao
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk + 1
	S = ao
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G28
	if f7 == f8 {
		goto bD
	}
	dr = b + 68
	ap = p
	ds = -2147483646
	T = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn966(m, ap, dr, ds)
	a = m.M
	if T == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	if q != 0 {
		goto bF
	}
	e = c
	f = 393
	goto a
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fV = m.G28
	if fU == fV {
		goto bG
	}
	c1 = b + 68
	Q = v
	c2 = -2147483647
	aF = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	fW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[12])))
	if x == 0 {
		c9 = Q
		da = aF
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c3 + 1
bJ:
	R = m.Env.PyObject_Vectorcall(m, Q, c1, c2, x)
	a = m.M
	Fn924(m, aF)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if R != 0 {
		goto bK
	}
	c8 = 0
	c9 = c8
	da = c8
bI:
	U = 392
	V = c9
	W = c
	X = da
	goto e
bG:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bL:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bM:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ap
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	c1 = b + 64
	Q = bf
	c2 = 2
	aF = bg
	goto bH
bK:
	aG = m.Env.PyNumber_InPlaceOr(m, d, R)
	a = m.M
	if aG == 0 {
		aa = R
		ab = 392
		ac = c
		ad = 0
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		h = aG
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		bn = d
		bo = aG
		goto u
	}
	h = aG
	goto b
bB:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ar
	}
	fZ = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dh, f0)
	a = m.M
	if f1 != 0 {
		goto bN
	}
	e = c
	f = 393
	goto a
ar:
	di = Fn959(m, bh)
	a = m.M
	if di != 0 {
		p = di
		goto aj
	}
	e = c
	f = 393
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	dJ = 0
	aK = dJ
	aL = 393
	aM = p
	aN = dJ
	goto I
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bO
	}
	f4 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dl, f5)
	a = m.M
	if f6 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dm = Fn959(m, bi)
	a = m.M
	if dm == 0 {
		goto as
	}
	S = dm
	goto ak
bD:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dn + 1
bP:
	do = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < do {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = do + 1
bQ:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	dr = b + 64
	ap = bj
	ds = 3
	T = bk
	goto bE
bF:
	f9 = m.G23
	if q == f9 {
		goto au
	}
	ga = m.G24
	if q == ga {
		goto au
	}
	gb = m.G5
	if q != gb {
		goto bR
	}
au:
	gc = m.G23
	dB = base.B2i32(q == gc)
bS:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if dB != 0 {
		goto bT
	}
	h = d
	goto b
bR:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bS
	}
	U = 393
	V = q
	W = c
	X = dz
	goto e
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if aH == 0 {
		e = c
		f = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(dH <= 1073741823) {
		h = d
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		h = d
		goto b
	}
	bn = aH
	bo = d
	goto u
bb:
	gi = m.Env.PyObject_GetAttr(m, s, dK)
	a = m.M
	y = gi
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gk = m.G28
	if gj == gk {
		goto bV
	}
	Y = r
	dQ = b + 68
	z = 0
	dR = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	gl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[12])))
	if A == 0 {
		goto aR
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bX:
	Z = m.Env.PyObject_Vectorcall(m, Y, dQ, dR, A)
	a = m.M
	if z == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if Z != 0 {
		goto bY
	}
	d1 = m.G1
	Fn956(m, d1+64855, 390, d1+2608)
	a = m.M
	ek = c
	goto H
bV:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto aA
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	Y = bl
	dQ = b + 64
	z = bm
	dR = 2
	goto bW
bY:
	aI = m.Env.PyNumber_InPlaceOr(m, d, Z)
	a = m.M
	if aI == 0 {
		aq = 390
		ar = Z
		as = c
		at = d
		au = 0
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		h = aI
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		bn = d
		bo = aI
		goto u
	}
	h = aI
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
	D = c
	E = h
	F = h
	goto d
}
func Fn1832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, eX, b, eY, bd, be, bM, eZ, e0, I, aQ, e1, e2, e3, aR, bN int32
	var aj, bf, bO, aS, bP, e4, bQ, bR, ak, e5, aT, e6, e7, e8, bS, bT int32
	var e9, bU, bV, bW, bX, bY, bZ, b0, c, b1, b2, fa, bg, fb, al, b3 int32
	var b4, fc, fd, fe, b5, w, ff, fg, bh, bi, b6, b7, b8, b9, ca, am int32
	var Z, cb, fh, e, cc, cd, ce, cf, fi, fj, fk, fl, cg, ch, ci, J int32
	var cj, fm, fn, ck, an, cl, cm, cn, bj, co, fo, cp, fp, bk, fq, ao int32
	var cq, cr, fr, fs, ft, cs, x, fu, fv, bl, bm, ct, cu, cv, cw, cx int32
	var ap, aa, cy, fw, d, cz, cA, cB, cC, y, cD, fx, bn, fy, aq, cE int32
	var cF, cG, fz, fA, fB, bo, fC, ar, bp, cH, cI, fD, bq, fE, as, cJ int32
	var cK, fF, fG, fH, cL, t, cM, fI, br, fJ, at, cN, cO, fK, fL, fM int32
	var cP, u, aU, ab, au, fN, fO, bs, bt, cQ, cR, cS, cT, ac, av, cU int32
	var cV, bu, cW, cX, cY, cZ, c0, c1, aV, z, fP, c2, c3, c4, fQ, fR int32
	var fS, fT, fU, fV, fW, ad, c5, c6, fX, c7, c8, ae, c9, da, bv, aW int32
	var db, dc, dd, bw, de, df, dg, dh, aX, aY, aZ, di, dj, a0, dk, fY int32
	var dl, dm, K, fZ, f0, dn, do, dp, dq, C, dr, ds, f1, aw, f2, f3 int32
	var f4, f5, f6, r, dt, du, f7, f8, dv, ax, a1, dw, dx, dy, dz, dA int32
	var f9, a2, bx, dB, f, dC, A, ga, gb, gc, gd, ge, by, dD, dE, v int32
	var a3, dF, gf, bz, gg, ay, dG, dH, gh, gi, gj, dI, L, dJ, dK, dL int32
	var dM, dN, dO, gk, bA, gl, az, dP, dQ, gm, gn, gp, dR, D, dS, gq int32
	var gr, af, dT, dU, dV, dW, dX, dY, gs, gt, E, gu, dZ, gv, d0, gw int32
	var gx, s, d1, d2, d3, gy, gz, F, gA, d4, gB, d5, gC, gD, ag, d6 int32
	var d7, gE, gF, bB, bC, d8, d9, ea, eb, ec, ed, bD, aA, ee, ef, eg int32
	var eh, ei, ah, G, ej, gG, gH, gI, a4, ek, gJ, gK, gL, a5, el, em int32
	var en, gM, gN, gO, eo, gP, bE, gQ, gR, bF, ep, gS, gT, gU, gV, B int32
	var gW, gX, bG, bH, eq, er, es, et, eu, aB, ev, ai, ew, ex, ey, ez int32
	var eA, eB, eC, N, O, P, H, Q, R, S, eD, eE, T, U, V, W int32
	var X, Y, eF, eG, aC, aD, aE, aF, aG, a6, a7, a8, a9, ba, eH, eI int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, eJ, eK, bI, bJ, bK, eL, g, h int32
	var i, j, k, eM, l, n, q, o, p, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, bb, eV, eW, aP int32
	var gY, bc int64
	_, _, _, _, _ = e3, e5, e8, fU, fZ
	bL = 0
	eX = m.G0
	b = eX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	eY = m.G1
	gY = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gY
	if l3 == bL {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto c
	}
	if bd == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 102944
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aT+102398, b+16)
	a = m.M
c:
	b0 = m.G1
	Fn1708(m, b0+20971, 218, b0+2326)
	a = m.M
	aP = 0
e:
	m.G0 = b + 96
	return aP
b:
	if l == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		aP = p
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eV {
		aP = p
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eW
	if eW != 0 {
		aP = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aP = p
	goto e
a:
	eM = m.G1
	Fn1708(m, eM+20971, k, eM+2326)
	a = m.M
	l = g
	n = h
	q = i
	o = j
	p = 0
	goto b
k:
	eL = 0
	g = eL
	h = eL
	i = bI
	j = bJ
	k = bK
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1 + 1
aC:
	b2 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	bg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	fb = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fa, bg, fb)
	a = m.M
	if al == 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		w = al
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	w = al
C:
	ff = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fg = m.G28
	if ff == fg {
		goto aE
	}
	ca = b + 76
	am = w
	Z = 0
	cb = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	e = Fn1714(m, am, ca, cb)
	a = m.M
	if Z == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	if e == 0 {
		goto m
	}
	fi = m.G23
	if e == fi {
		goto E
	}
	fj = m.G24
	if e == fj {
		goto E
	}
	fk = m.G5
	if e != fk {
		goto aG
	}
E:
	fl = m.G23
	ci = base.B2i32(e == fl)
aH:
	if ci == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
aI:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[19])))
	ck = m.Env.PyObject_HasAttrWithError(m, J, fn)
	a = m.M
	if ck != -1 {
		goto aJ
	}
	an = 0
	N = an
	O = an
	P = an
	H = J
	Q = 229
	R = an
	S = an
d:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if P == 0 {
		aC = N
		aD = O
		aE = Q
		aF = R
		aG = S
		goto n
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
f:
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aC = T
	aD = U
	aE = W
	aF = X
	aG = Y
n:
	if aG == 0 {
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto o
	}
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
aK:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eI
	if eI != 0 {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aH = a6
	aI = a7
	aJ = a8
	aK = a9
o:
	if aK == 0 {
		g = e
		h = aH
		i = c
		j = aI
		k = aJ
		goto a
	}
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	g = e
	h = aL
	i = c
	j = aM
	k = aN
	goto a
I:
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+152))
	bU = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, aS, 0)
	a = m.M
	if bU != 0 {
		c = bU
		goto B
	}
	bV = 0
	bW = 218
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		bI = bX
		bJ = bV
		bK = bW
		goto k
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	bI = bZ
	bJ = bV
	bK = bW
	goto k
aL:
	if I == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	bO = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[15])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[16])))
	if bP < 1 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if e4 != 12 {
		goto I
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[16]))) = bR
	ak = *(*int32)(unsafe.Add(a, uint32(bQ+874388+bR<<2)+1476))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	e5 = m.Env.PyObject_Init(m, ak, aS)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
	goto B
y:
	if l2 != 1 {
		goto aB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aj = aR
	goto p
z:
	eZ = m.G1
	e0 = Fn1806(m, l3, l1+l2<<2, b+72, b+68, l2, bd, eZ+20990)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e0 < 0 {
		goto aL
	}
	if l2 != 0 {
		aj = I
		goto p
	}
	if I != 0 {
		aj = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 102944
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, aQ+102398, b+48)
	a = m.M
	goto c
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	goto z
m:
	bI = c
	bJ = 0
	bK = 228
	goto k
aD:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aO
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	b5 = Fn1720(m, bg)
	a = m.M
	if b5 == 0 {
		goto m
	}
	w = b5
	goto C
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	ca = b + 72
	am = bh
	Z = bi
	cb = 2
	goto aF
aG:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aH
	}
	g = e
	h = 0
	i = c
	j = cg
	k = 229
	goto a
aR:
	cp = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[20])))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bk, fq)
	a = m.M
	if ao == 0 {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cq {
		x = ao
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq + 1
	x = ao
K:
	fu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fv = m.G28
	if fu == fv {
		goto aT
	}
	cx = b + 76
	ap = x
	aa = 0
	cy = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	fw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fw
	d = Fn1714(m, ap, cx, cy)
	a = m.M
	if aa == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	y = 0
	if d == y {
		eC = y
		goto M
	}
	cD = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[17])))
	bn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[21])))
	fy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fx, bn, fy)
	a = m.M
	if aq == 0 {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cE < 1073741824 {
		goto aW
	}
	if e == aq {
		goto r
	}
N:
	dj = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[22])))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[23])))
	if dk < 1 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if fY != 32 {
		goto O
	}
	dl = m.G1
	dm = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23]))) = dm
	K = *(*int32)(unsafe.Add(a, uint32(dl+874388+dm<<2)+1512))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(K))) = bc
	fZ = m.Env.PyObject_Init(m, K, a0)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	C = K
aX:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
aZ:
	f1 = m.G2
	aw = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	r = Fn1834(m, f2, f1+872, f3, C, f4, f5, f6)
	a = m.M
	if r == 0 {
		ax = C
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f8 = m.G29
	if f7 != f8 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if dv <= 1073741823 {
		goto a1
	}
	f = r
t:
	dC = 244
	A = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if A == 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	ga = m.G23
	if A == ga {
		goto Q
	}
	gb = m.G24
	if A == gb {
		goto Q
	}
	gc = m.G5
	if A != gc {
		goto a2
	}
Q:
	gd = m.G23
	by = base.B2i32(A == gd)
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if by < 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if by == 0 {
		goto a4
	}
	if 1073741823 < a3 {
		l = e
		n = d
		q = c
		o = f
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = d
	q = c
	o = f
	p = gS
	goto b
F:
	cn = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if co <= 1073741823 {
		goto a6
	}
	l = e
	n = 0
	q = c
	o = cn
	p = bj
	goto b
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if ck != 0 {
		goto aR
	}
	goto F
a6:
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = 0
	q = c
	o = cn
	p = fo
	goto b
M:
	g = e
	h = 0
	i = c
	j = eC
	k = 232
	goto a
T:
	eC = 0
	goto M
aS:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a7
	}
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cr, fs)
	a = m.M
	if ft == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cs = Fn1720(m, bk)
	a = m.M
	if cs == 0 {
		goto T
	}
	x = cs
	goto K
aT:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cu + 1
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cx = b + 72
	ap = bl
	aa = bm
	cy = 2
	goto aU
r:
	cI = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[21])))
	fE = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bq, fE)
	a = m.M
	if as == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		t = as
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	t = as
V:
	cM = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[17])))
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[29])))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fI, br, fJ)
	a = m.M
	if at == 0 {
		goto bb
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		u = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cN + 1
	u = at
W:
	aU = 0
	ab = 236
	au = Fn1816(m, d, aU, aU)
	a = m.M
	if au == aU {
		aX = ab
		aY = u
		aZ = aU
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fO = m.G28
	if fN == fO {
		goto bc
	}
	ac = 0
	av = u
	cU = b + 76
	cV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bu = Fn1714(m, av, cU, cV)
	a = m.M
	if ac == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Y:
	aV = 0
	if bu == aV {
		dg = aV
		goto Z
	}
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		aX = ab
		aY = aV
		aZ = bu
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bu
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	if c3 == 0 {
		goto be
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 != 0 {
		goto bf
	}
be:
	fQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+60018, b)
	a = m.M
bg:
	c5 = 0
	N = d
	O = c5
	P = z
	H = t
	Q = ab
	R = aV
	S = c5
	goto d
aa:
	if 1073741823 < bp {
		goto ab
	}
	cH = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	if e != ar {
		goto N
	}
	goto r
aV:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	fz = m.G17
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cG, fA)
	a = m.M
	if fB != 0 {
		goto bh
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
aW:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF
	ar = aq
	bp = cF
	goto aa
ac:
	bo = Fn1720(m, bn)
	a = m.M
	if bo != 0 {
		goto bi
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bi:
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	ar = bo
	bp = fC
	goto aa
ab:
	if e != ar {
		goto N
	}
	goto r
ba:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cK, fG)
	a = m.M
	if fH != 0 {
		goto bj
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
ad:
	cL = Fn1720(m, bq)
	a = m.M
	if cL != 0 {
		t = cL
		goto V
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
g:
	di = 0
	N = d
	O = di
	P = di
	H = t
	Q = aX
	R = aY
	S = aZ
	goto d
ae:
	dh = 0
	aX = 236
	aY = dh
	aZ = dh
	goto g
bb:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bk
	}
	fK = m.G17
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cO, fL)
	a = m.M
	if fM == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cP = Fn1720(m, br)
	a = m.M
	if cP == 0 {
		goto ae
	}
	u = cP
	goto W
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cQ + 1
bl:
	cR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cR + 1
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	ac = bt
	av = bs
	cU = b + 72
	cV = 2
	goto bd
Z:
	aX = ab
	aY = dg
	aZ = 0
	goto g
bn:
	c6 = 0
	fX = m.Env.PyList_Extend(m, z, ad)
	a = m.M
	if c6 <= fX {
		goto bo
	}
	N = d
	O = 0
	P = z
	H = t
	Q = ab
	R = ad
	S = c6
	goto d
bf:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[30])))
	ad = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, fW)
	a = m.M
	if ad != 0 {
		goto bn
	}
	goto bg
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = m.Env.PyList_AsTuple(m, z)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	bv = 0
	if ae == bv {
		dg = bv
		goto Z
	}
	aW = Fn1715(m, t, ae)
	a = m.M
	if aW == 0 {
		db = 0
		N = d
		O = db
		P = ae
		H = t
		Q = ab
		R = bv
		S = db
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	bw = 0
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = e
	n = d
	q = c
	o = bw
	p = aW
	goto b
aj:
	if 1073741823 < bx {
		f = a2
		goto t
	}
	dB = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		f = a2
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = a2
	goto t
a0:
	dA = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if dA != 0 {
		goto bp
	}
	aL = d
	aM = 0
	aN = 239
	aO = r
	goto H
a1:
	dz = dv + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	a2 = r
	bx = dz
	goto aj
s:
	a1 = 240
	dw = m.G1
	Fn1708(m, dw+24671, a1, dw+2326)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	g = e
	h = d
	i = c
	j = y
	k = a1
	goto a
O:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	dn = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, a0, 0)
	a = m.M
	if dn != 0 {
		C = dn
		goto aX
	}
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		ax = do
		goto s
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	ax = dq
	goto s
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = dA
	bx = f9
	goto aj
a2:
	ge = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	by = ge
	goto a3
ak:
	eB = 0
	T = d
	U = f
	V = v
	W = 246
	X = eB
	Y = eB
	goto f
v:
	gW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gX = m.G28
	if gW == gX {
		goto bq
	}
	eu = b + 76
	aB = B
	ev = -2147483646
	ai = 0
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	ew = Fn1714(m, aB, eu, ev)
	a = m.M
	if ai == 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto w
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto al
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eA
	if eA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	if ew != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ew
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bs:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1710(m, ah, gT, gU, gV)
	a = m.M
	g = e
	h = d
	i = c
	j = f
	k = 253
	goto a
a4:
	if 1073741823 < a3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
bt:
	dF = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[17])))
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	gg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bz, gg)
	a = m.M
	if ay == 0 {
		goto bu
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		L = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG + 1
	L = ay
am:
	dJ = m.Env.PyObject_IsInstance(m, v, L)
	a = m.M
	if dJ != -1 {
		goto bv
	}
	T = d
	U = f
	V = v
	W = 246
	X = L
	Y = 0
	goto f
bu:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bw
	}
	gh = m.G17
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dH, gi)
	a = m.M
	if gj == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dI = Fn1720(m, bz)
	a = m.M
	if dI == 0 {
		goto ak
	}
	L = dI
	goto am
bv:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	if dJ == 0 {
		goto bx
	}
	dO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[17])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[31])))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bA, gl)
	a = m.M
	if az == 0 {
		goto by
	}
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dP {
		B = az
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dP + 1
	B = az
	goto v
bx:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dS + 1
bz:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[32])))
	af = Fn1711(m, gr)
	a = m.M
	if af != 0 {
		goto bA
	}
	aL = d
	aM = f
	aN = 248
	aO = D
	goto H
by:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ap
	}
	gm = m.G17
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, dQ, gn)
	a = m.M
	if gp != 0 {
		goto bB
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
ap:
	dR = Fn1720(m, bA)
	a = m.M
	if dR != 0 {
		B = dR
		goto v
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bA:
	dT = m.Env.PyObject_IsInstance(m, D, af)
	a = m.M
	if dT == -1 {
		dU = 0
		N = d
		O = f
		P = dU
		H = af
		Q = 248
		R = D
		S = dU
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto aq
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto ar
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if dT == 0 {
		goto bC
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[33])))
	E = Fn1711(m, gt)
	a = m.M
	if E != 0 {
		goto bD
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bC:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1706(m, ah, b+92, b+88, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ej + 1
bE:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[19])))
	gI = m.Env.PyObject_SetAttr(m, G, gH, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if gI != -1 {
		goto bF
	}
	if 1073741823 < a4 {
		goto as
	}
	ek = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	gJ = m.G4
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = Fn1707(m, ah, gK)
	a = m.M
	if gL == 0 {
		goto bs
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = el
	if a5 == el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1710(m, ah, gM, gN, gO)
	a = m.M
bG:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ep {
		l = e
		n = d
		q = c
		o = f
		p = bF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ep + 1
	goto a5
bD:
	gu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[34])))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if d0 == 0 {
		goto bH
	}
	gw = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, E, dZ)
	a = m.M
	s = gw
bI:
	if s != 0 {
		goto bJ
	}
	d1 = 0
	T = d
	U = f
	V = E
	W = 250
	X = d1
	Y = d1
	goto f
bH:
	gx = m.Env.PyObject_GetAttr(m, E, dZ)
	a = m.M
	s = gx
	goto bI
bJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[35])))
	F = Fn1711(m, gz)
	a = m.M
	if F == 0 {
		a6 = d
		a7 = f
		a8 = 250
		a9 = 0
		ba = s
		goto aK
	}
	gA = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[36])))
	gB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if d5 == 0 {
		goto bK
	}
	gC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	ag = gC
bL:
	if ag != 0 {
		goto bM
	}
	T = d
	U = f
	V = F
	W = 250
	X = 0
	Y = s
	goto f
bK:
	gD = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	ag = gD
	goto bL
bM:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gF = m.G28
	if gE == gF {
		goto bN
	}
	ec = b + 76
	ed = -2147483646
	bD = 0
	aA = s
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ee = Fn1714(m, aA, ec, ed)
	a = m.M
	Fn1694(m, bD)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	if ee != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ee
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bN:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	ec = b + 72
	ed = 3
	bD = bC
	aA = bB
	goto bO
bF:
	if 1073741823 < a4 {
		goto ay
	}
	eo = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1694(m, gP)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1694(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	gR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1694(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	goto bG
bq:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eq + 1
bR:
	er = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < er {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = er + 1
bS:
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eu = b + 72
	aB = bG
	ev = 3
	ai = bH
	goto br
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, fd, b, bM, aD, bN, a7, bO, a8, bP, a9, bQ, fe, ff, ba, bR int32
	var bb, bS, bc, bT, aE, fg, fh, fi, fj, fk, bU, bV, bd, be, fl, bf int32
	var bg, Q, R, fm, fn, fo, fp, bW, fq, bX, d, bh, c, fr, bY, fs int32
	var ft, q, e, fu, bZ, fv, b0, fw, fx, u, b1, b2, b3, b4, fy, bi int32
	var fz, Z, b5, b6, fA, fB, fC, b7, y, b8, bj, b9, ca, cb, cc, cd int32
	var fD, bk, fE, aa, ce, cf, fF, fG, fH, cg, l, fI, ch, fJ, ci, fK int32
	var fL, z, cj, fM, fN, fO, fP, ck, cl, cm, cn, bl, co, cp, bm, S int32
	var fQ, fR, bn, bo, cq, cr, cs, ct, cu, T, ab, cv, A, cw, cx, cy int32
	var cz, cA, cB, cC, cD, fS, cE, fT, cF, fU, fV, cG, cH, cI, cJ, fW int32
	var cK, fX, cL, fY, fZ, r, f0, cM, f1, cN, f2, f3, v, cO, cP, cQ int32
	var cR, cS, cT, cU, f4, bp, f5, ac, cV, cW, f6, f7, f8, cX, B, cY int32
	var cZ, c0, c1, c2, c3, c4, f9, bq, ga, ad, c5, c6, gb, gc, gd, c7 int32
	var n, ge, c8, gf, c9, gg, gh, C, gi, gj, gk, gl, da, db, dc, dd int32
	var br, de, df, bs, U, gm, gn, bt, bu, dg, dh, di, dj, dk, V, dl int32
	var ae, D, dm, dn, do, dp, dq, dr, ds, dt, gp, du, gq, dv, gr, gs int32
	var dw, dx, dy, dz, dA, bv, gt, gu, aF, dB, dC, dD, dE, gv, dF, gw int32
	var dG, gx, gy, o, gz, gA, gB, gC, dH, dI, dJ, dK, dL, gD, dM, gE int32
	var dN, gF, gG, g, dO, gH, gI, dP, dQ, dR, dS, dT, aG, gJ, dU, gK int32
	var bw, aH, aI, aJ, dV, aK, f, af, p, s, gL, gM, dW, gN, bx, dX int32
	var by, dY, dZ, bz, bA, d0, d1, gO, gP, gQ, d2, d3, w, aL, d4, d5 int32
	var d6, gR, bB, gS, ag, d7, d8, gT, gU, gV, d9, t, gW, gX, bC, bD int32
	var ea, eb, ec, ed, W, E, ee, ef, gY, F, eg, aM, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, X, gZ, es, g0, et, g1, g2, Y, eu int32
	var ev, g3, ew, ex, g4, g5, aN, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, bE, G, H, I, J, aO, eI, eJ, eK, eL, eM, eN, eO, bF, bG int32
	var bH, bI, bJ, bK, aP, aQ, aR, aS, aT, aU, aV, eP, eQ, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, eR, eS, ar, as, at, au, aW, aX, aY int32
	var aZ, eT, eU, av, aw, ax, K, L, N, O, P, eV, eW, h, i, j int32
	var k, eX, x, ay, az, eY, eZ, a0, e0, e1, a1, e2, e3, a2, e4, e5 int32
	var aA, a3, g6, g7, g8, a4, e6, e7, a5, e8, e9, a6, fa, fb, fc, aB int32
	var aC int32
	var g9, ha int64
	_, _ = fi, g8
	bL = 0
	fd = m.G0
	b = fd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bM = m.G1
	g9 = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	if l3 == bL {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto d
	}
	if aD == 0 {
		goto E
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 17867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 21592
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aE+102398, b)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 == 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e8 {
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e9
	if e9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	fc = m.G1
	Fn1708(m, fc+17848, 537, fc+2326)
	a = m.M
	aB = b
	aC = 0
f:
	m.G0 = aB + 96
	return aC
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 == 0 {
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e6 {
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e7
	if e7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 17867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 21592
	g6 = m.G15
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, a3+102398, b+32)
	a = m.M
	goto d
aD:
	aA = R + 2
	goto c
aE:
	aA = R + 3
	goto c
aF:
	aA = l2 + be
	goto c
g:
	fq = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[39])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bY == 0 {
		goto aG
	}
	fs = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	q = fs
aH:
	e = 0
	if q != 0 {
		goto aI
	}
	h = b
	i = 0
	j = 542
	k = e
a:
	eX = m.G1
	Fn1708(m, eX+17848, j, eX+2326)
	a = m.M
	x = h
	ay = i
	az = k
aJ:
	if ay == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if a0 == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if a1 == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if a2 == 0 {
		aB = x
		aC = az
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e4 {
		aB = x
		aC = az
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e5
	if e5 != 0 {
		aB = x
		aC = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aB = x
	aC = az
	goto f
H:
	bU = 3
	bV = l2 & bU
	if bV == bU {
		bg = l2
		goto aK
	}
	bd = b + 64 + l2<<2
	be = 0
aL:
	fl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fl == 0 {
		goto aF
	}
	bf = be + 1
	if bV^bf != 3 {
		bd = bd + 4
		be = bf
		goto aL
	}
	bg = l2 + bf
aK:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 64 + bg<<2
	R = bg
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fm == 0 {
		aA = R
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fn != 0 {
		goto aN
	}
	aA = R + 1
	goto c
aA:
	fj = m.G1
	fk = Fn1806(m, l3, bN, b+80, b+64, l2, aD, fj+17867)
	a = m.M
	if fk < 0 {
		goto d
	}
	goto H
E:
	if l2 != 3 {
		goto aC
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bR + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	goto g
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	fe = m.G1
	ff = Fn1806(m, l3, bN, b+80, b+64, l2, aD, fe+17867)
	a = m.M
	if ff < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto H
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	goto F
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	goto G
aN:
	fo = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fo == 0 {
		goto aD
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fp == 0 {
		goto aE
	}
	bW = R + 4
	if bW != 3 {
		Q = Q + 16
		R = bW
		goto aM
	}
	goto g
aG:
	ft = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	q = ft
	goto aH
aI:
	fu = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[40])))
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if b0 == 0 {
		goto aU
	}
	fw = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, q, bZ)
	a = m.M
	u = fw
aV:
	b1 = 542
	if u == 0 {
		cP = q
		cQ = b1
		goto I
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	b4 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	bi = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[41])))
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bi, fz)
	a = m.M
	if Z == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		y = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
	y = Z
K:
	b8 = 0
	bj = Fn1825(m, u, y)
	a = m.M
	if bj < b8 {
		G = y
		H = u
		I = b8
		J = b1
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if bj == 0 {
		goto h
	}
	cd = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	fE = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bk, fE)
	a = m.M
	if aa == 0 {
		goto aX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		l = aa
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce + 1
	l = aa
N:
	fI = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[39])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if ci == 0 {
		goto aY
	}
	fK = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	z = fK
aZ:
	cj = 544
	if z == 0 {
		eG = l
		eH = cj
		goto O
	}
	fM = m.G23
	if d == fM {
		goto P
	}
	fN = m.G24
	if d == fN {
		goto P
	}
	fO = m.G5
	if d != fO {
		goto a0
	}
P:
	fP = m.G23
	cm = base.B2i32(d == fP)
a1:
	if cm == 0 {
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn < 1073741824 {
		cp = cn
		bm = d
		goto Q
	}
	S = d
R:
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fR = m.G28
	if fQ == fR {
		goto a3
	}
	cu = b + 80 | 4
	T = 0
	ab = l
	cv = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	A = Fn1714(m, ab, cu, cv)
	a = m.M
	if T == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	if A == 0 {
		goto t
	}
	fS = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[39])))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if cF == 0 {
		goto a5
	}
	fU = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, A)
	a = m.M
	cG = fU
a6:
	cH = 0
	if cH <= cG {
		goto a7
	}
	G = A
	H = cH
	I = 0
	J = 544
b:
	aO = G
	eI = H
	eJ = I
	eK = 0
	eL = J
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	eO = 0
	bF = eO
	bG = eI
	bH = eO
	bI = eJ
	bJ = eK
	bK = eL
a9:
	if bG == 0 {
		ah = bF
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		goto u
	}
	aQ = bF
	aR = bG
	aS = bH
	aT = bI
	aU = bJ
	aV = bK
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		ah = aQ
		ai = aS
		aj = aT
		ak = aU
		al = aV
		goto u
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		ah = aQ
		ai = aS
		aj = aT
		ak = aU
		al = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ah = aQ
	ai = aS
	aj = aT
	ak = aU
	al = aV
u:
	if aj == 0 {
		ar = ah
		as = ai
		at = ak
		au = al
		goto v
	}
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
W:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eR {
		ar = am
		as = an
		at = ap
		au = aq
		goto v
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eS
	if eS != 0 {
		ar = am
		as = an
		at = ap
		au = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ar = am
	as = an
	at = ap
	au = aq
v:
	if ar == 0 {
		av = as
		aw = at
		ax = au
		goto w
	}
	aW = ar
	aX = as
	aY = at
	aZ = au
bb:
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		av = aX
		aw = aY
		ax = aZ
		goto w
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		av = aX
		aw = aY
		ax = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	av = aX
	aw = aY
	ax = aZ
w:
	if aw == 0 {
		h = b
		i = av
		j = ax
		k = e
		goto a
	}
	K = b
	L = av
	N = aw
	O = ax
	P = e
i:
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eV {
		h = K
		i = L
		j = O
		k = P
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eW
	if eW != 0 {
		h = K
		i = L
		j = O
		k = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = K
	i = L
	j = O
	k = P
	goto a
aU:
	fx = m.Env.PyObject_GetAttr(m, q, bZ)
	a = m.M
	u = fx
	goto aV
X:
	aP = 0
	aQ = aP
	aR = u
	aS = aP
	aT = aP
	aU = aP
	aV = 542
	goto ba
t:
	h = b
	i = 0
	j = 544
	k = e
	goto a
O:
	bE = 0
	am = bE
	an = bE
	ao = eG
	ap = bE
	aq = eH
	goto W
bc:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto Y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cU = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[41])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bp, f5)
	a = m.M
	if ac == 0 {
		goto bd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		B = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV + 1
	B = ac
Z:
	cY = 0
	cZ = Fn1825(m, v, B)
	a = m.M
	if cZ < cY {
		G = B
		H = cY
		I = v
		J = cO
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if cZ == 0 {
		goto be
	}
	c4 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[17])))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[42])))
	ga = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bq, ga)
	a = m.M
	if ad == 0 {
		goto bf
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		n = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5 + 1
	n = ad
ac:
	ge = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[43])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c9 == 0 {
		goto bg
	}
	gg = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	C = gg
bh:
	if C != 0 {
		goto bi
	}
	K = b
	L = 0
	N = n
	O = 547
	P = e
	goto i
I:
	cR = 0
	G = cP
	H = cR
	I = cR
	J = cQ
	goto b
aW:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bj
	}
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, b6, fB)
	a = m.M
	if fC == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	b7 = Fn1720(m, bi)
	a = m.M
	if b7 == 0 {
		goto X
	}
	y = b7
	goto K
h:
	fW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[43])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cL == 0 {
		goto bk
	}
	fY = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	r = fY
bl:
	if r != 0 {
		goto bm
	}
	h = b
	i = 0
	j = 545
	k = e
	goto a
aX:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bn
	}
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cf, fG)
	a = m.M
	if fH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cg = Fn1720(m, bk)
	a = m.M
	if cg == 0 {
		goto t
	}
	l = cg
	goto N
aY:
	fL = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	z = fL
	goto aZ
a0:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ck <= cl {
		cm = cl
		goto a1
	}
	am = z
	an = ck
	ao = l
	ap = 0
	aq = cj
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cp + 1
	S = bm
	goto R
a2:
	bl = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < co {
		S = bl
		goto R
	}
	cp = co
	bm = bl
	goto Q
a3:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cq {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
bo:
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cr {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cr + 1
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cu = b + 80
	T = bo
	ab = bn
	cv = 4
	goto a4
a5:
	fV = m.Env.PyObject_SetAttr(m, c, cE, A)
	a = m.M
	cG = fV
	goto a6
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
bk:
	fZ = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	r = fZ
	goto bl
bm:
	f0 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[40])))
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cN == 0 {
		goto bq
	}
	f2 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, r, cM)
	a = m.M
	v = f2
br:
	cO = 545
	if v != 0 {
		goto bc
	}
	cP = r
	cQ = cO
	goto I
bq:
	f3 = m.Env.PyObject_GetAttr(m, r, cM)
	a = m.M
	v = f3
	goto br
ae:
	eG = v
	eH = 545
	goto O
bd:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bs
	}
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cW, f7)
	a = m.M
	if f8 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cX = Fn1720(m, bp)
	a = m.M
	if cX == 0 {
		goto ae
	}
	B = cX
	goto Z
x:
	h = b
	i = 0
	j = 547
	k = e
	goto a
j:
	gv = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[44])))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dG == 0 {
		goto bt
	}
	gx = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	o = gx
bu:
	if o != 0 {
		goto bv
	}
	h = b
	i = 0
	j = 551
	k = e
	goto a
k:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
bw:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483647), bv)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto af
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aF != 0 {
		goto bx
	}
	h = b
	i = bv
	j = 549
	k = e
	goto a
ag:
	if dc == 0 {
		goto by
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd < 1073741824 {
		df = dd
		bs = d
		goto ah
	}
	U = d
ai:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G28
	if gm == gn {
		goto bz
	}
	dk = b + 80 | 4
	V = 0
	dl = -2147483645
	ae = n
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	D = Fn1714(m, ae, dk, dl)
	a = m.M
	if V == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	if D == 0 {
		goto x
	}
	gp = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[43])))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if dv == 0 {
		goto bB
	}
	gr = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, D)
	a = m.M
	dw = gr
bC:
	dx = 0
	if dx <= dw {
		goto bD
	}
	G = D
	H = dx
	I = 0
	J = 547
	goto b
be:
	if bj == 0 {
		goto j
	}
	goto k
bf:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bE
	}
	gb = m.G17
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, c6, gc)
	a = m.M
	if gd == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	c7 = Fn1720(m, bq)
	a = m.M
	if c7 == 0 {
		goto x
	}
	n = c7
	goto ac
bg:
	gh = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	C = gh
	goto bh
bi:
	gi = m.G23
	if d == gi {
		goto am
	}
	gj = m.G24
	if d == gj {
		goto am
	}
	gk = m.G5
	if d != gk {
		goto bF
	}
am:
	gl = m.G23
	dc = base.B2i32(d == gl)
	goto ag
bF:
	da = 0
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if da <= db {
		dc = db
		goto ag
	}
	aW = C
	aX = da
	aY = n
	aZ = 547
	goto bb
ah:
	*(*int32)(unsafe.Add(a, uint32(bs))) = df + 1
	U = bs
	goto ai
by:
	br = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < de {
		U = br
		goto ai
	}
	df = de
	bs = br
	goto ah
bz:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bG:
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
bH:
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto an
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	dk = b + 80
	V = bu
	dl = 4
	ae = bt
	goto bA
bB:
	gs = m.Env.PyObject_SetAttr(m, c, du, D)
	a = m.M
	dw = gs
	goto bC
bD:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto k
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto j
bt:
	gy = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	o = gy
	goto bu
bv:
	gz = m.G23
	if o == gz {
		goto ao
	}
	gA = m.G24
	if o == gA {
		goto ao
	}
	gB = m.G5
	if o != gB {
		goto bI
	}
ao:
	gC = m.G23
	dJ = base.B2i32(o == gC)
bJ:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto ap
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if dJ != 0 {
		goto bK
	}
	X = 0
z:
	gZ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[46])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if et == 0 {
		goto bL
	}
	g1 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	Y = g1
bM:
	if Y != 0 {
		goto bN
	}
	h = b
	i = X
	j = 555
	k = e
	goto a
bI:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bJ
	}
	G = o
	H = dH
	I = 0
	J = 551
	goto b
bK:
	gD = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[44])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dN == 0 {
		goto bO
	}
	gF = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	g = gF
bP:
	if g != 0 {
		goto bQ
	}
	h = b
	i = 0
	j = 552
	k = e
	goto a
bO:
	gG = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	g = gG
	goto bP
bQ:
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G12
	if dO == gH {
		goto bR
	}
	gI = m.G29
	if dO != gI {
		goto bS
	}
bR:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if dP <= 1073741823 {
		goto bT
	}
	aK = 0
	f = g
	af = 0
A:
	p = 0
	s = aK
B:
	if af != 0 {
		goto bU
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gM = m.G12
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gL != gM {
		goto bV
	}
	if dW <= s {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(gN+s<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dX < 1073741824 {
		dZ = dX
		bz = bx
		goto aq
	}
	bA = bx
ar:
	w = bA
	aL = s + 1
bW:
	if p == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	d6 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[47])))
	gS = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bB, gS)
	a = m.M
	if ag == 0 {
		goto bX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		t = ag
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = d7 + 1
	t = ag
as:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gX = m.G28
	if gW == gX {
		goto bY
	}
	W = t
	E = 0
	ee = -2147483647
	ef = b + 80 | 4
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	gY = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[48])))
	if F == 0 {
		eo = W
		ep = E
		goto b0
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eg + 1
b1:
	aM = m.Env.PyObject_Vectorcall(m, W, ef, ee, F)
	a = m.M
	if E == 0 {
		goto D
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto D
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	ej = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	if aM != 0 {
		goto b2
	}
	en = 0
	eo = en
	ep = en
b0:
	bF = eo
	bG = ep
	bH = w
	bI = 0
	bJ = f
	bK = 553
	goto a9
av:
	if 1073741823 < bw {
		aK = aH
		f = aI
		af = aJ
		goto A
	}
	dV = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		aK = aH
		f = aI
		af = aJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aK = aH
	f = aI
	af = aJ
	goto A
bS:
	dS = 552
	dT = 0
	aG = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aG != 0 {
		goto b3
	}
	G = g
	H = dT
	I = 0
	J = dS
	goto b
bT:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	dR = 0
	bw = dQ
	aH = dR
	aI = g
	aJ = dR
	goto av
b3:
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gJ)+112))
	if dU == 0 {
		aO = g
		eI = dT
		eJ = 0
		eK = aG
		eL = dS
		goto a8
	}
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = gK
	aH = -1
	aI = aG
	aJ = dU
	goto av
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		X = p
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		X = p
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = p
	goto z
bU:
	d0 = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d0 != 0 {
		w = d0
		aL = s
		goto bW
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto l
	}
	gO = m.G30
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn1741(m, d1, gP)
	a = m.M
	if gQ != 0 {
		goto b4
	}
	K = b
	L = p
	N = f
	O = 552
	P = e
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dZ + 1
	bA = bz
	goto ar
bV:
	if dW <= s {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+16+s<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dY {
		bA = by
		goto ar
	}
	dZ = dY
	bz = by
	goto aq
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bX:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aw
	}
	gT = m.G17
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, d8, gU)
	a = m.M
	if gV != 0 {
		goto b5
	}
	K = b
	L = w
	N = f
	O = 553
	P = e
	goto i
aw:
	d9 = Fn1720(m, bB)
	a = m.M
	if d9 != 0 {
		t = d9
		goto as
	}
	K = b
	L = w
	N = f
	O = 553
	P = e
	goto i
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bY:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b6:
	eb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eb + 1
b7:
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	W = bC
	E = bD
	ee = 2
	ef = b + 80
	goto bZ
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		p = w
		s = aL
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		p = w
		s = aL
		goto B
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	p = w
	s = aL
	goto B
bL:
	g2 = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	Y = g2
	goto bM
bN:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	g3 = m.G5
	if Y == g3 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
b8:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aN != 0 {
		goto b9
	}
	h = b
	i = X
	j = 556
	k = e
	goto a
m:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		eF = eC
		goto ca
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	eF = eE
ca:
	x = b
	ay = X
	az = eF
	goto aJ
b9:
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto m
}
func Fn4832(m *base.Module) int32 {
	a := m.M
	var ba, b, ag, c, G, bb, bc, bd, be, bf, ah, H, bg, bh, bi, bj int32
	var bk, ai, I, bl, bm, bn, bo, bp, aj, J, bq, br, bs, bt, bu, ak int32
	var B, bv, bw, bx, by, bz, bA, al, n, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, am, K, bK, bL, bM, bN, bO, an, C, bP, bQ, bR, bS, bT int32
	var bU, ao, o, bV, bW, bX, bY, bZ, b0, b1, b2, b3, ap, L, b4, b5 int32
	var b6, b7, b8, aq, x, b9, ca, cb, cc, cd, ce, cf, ar, r, cg, ch int32
	var ci, cj, ck, cl, cm, cn, as, f, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, at, d, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var au, s, c0, c1, c2, c3, c4, c5, c6, c7, av, t, c8, c9, da, db int32
	var dc, dd, de, df, aw, i, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, ax, u, du, dv, dw, dx, dy, dz, dA, dB, ay, v int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, az, N, dK, dL, dM, dN, dO, aA int32
	var D, dP, dQ, dR, dS, dT, dU, aB, O, dV, dW, dX, dY, dZ, aC, P int32
	var d0, d1, d2, d3, d4, aD, Q, d5, d6, d7, d8, d9, aE, R, ea, eb int32
	var ec, ed, ee, aF, S, ef, eg, eh, ei, ej, aG, E, ek, el, em, en int32
	var eo, ep, aH, T, eq, er, es, et, eu, aI, F, ev, ew, ex, ey, ez int32
	var eA, aJ, p, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aK, l, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, aL, h, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aM, U, e8, e9, fa, fb, fc, aN int32
	var j, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aO int32
	var q, fr, fs, ft, fu, fv, fw, fx, fy, fz, aP, y, fA, fB, fC, fD int32
	var fE, fF, fG, aQ, z, fH, fI, fJ, fK, fL, fM, fN, aR, A, fO, fP int32
	var fQ, fR, fS, fT, fU, aS, V, fV, fW, fX, fY, fZ, aT, W, f0, f1 int32
	var f2, f3, f4, aU, X, f5, f6, f7, f8, f9, aV, Y, ga, gb, gc, gd int32
	var ge, aW, Z, gf, gg, gh, gi, gj, aX, aa, gk, gl, gm, gn, gp, aY int32
	var ab, gq, gr, gs, gt, gu, aZ, w, gv, gw, gx, gy, gz, gA, gB, gC int32
	var a0, e, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, a1, ac, gW, gX, gY, gZ, g0, a2, k, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, a3, g, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, a4, a5, a6, ae int32
	var a7, af, a8, a9, ad int32
	var ht int64
	ba = m.G0
	b = ba - 288
	m.G0 = b
	ag = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ad = ag
		goto b
	}
	G = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	ah = Fn4861(m, b+204, b+208, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	ai = Fn4861(m, b+200, b+208, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57]))) = ai
	if ai == 0 {
		goto a
	}
	I = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	aj = Fn4861(m, b+196, b+208, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59]))) = aj
	if aj == 0 {
		goto a
	}
	J = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	ak = Fn4861(m, b+192, b+208, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[61]))) = ak
	if ak == 0 {
		goto a
	}
	B = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	al = Fn4861(m, b+188, b+208, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	am = Fn4861(m, b+184, b+208, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = am
	if am == 0 {
		goto a
	}
	K = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	an = Fn4861(m, b+180, b+208, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	ao = Fn4861(m, b+176, b+208, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	ap = Fn4861(m, b+172, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))) = ap
	if ap == 0 {
		goto a
	}
	L = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[96])))
	aq = Fn4861(m, b+168, b+208, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97]))) = aq
	if aq == 0 {
		goto a
	}
	x = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	ar = Fn4861(m, b+164, b+208, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	as = Fn4861(m, b+160, b+208, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	at = Fn4861(m, b+156, b+208, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = at
	if at == 0 {
		goto a
	}
	d = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cZ
	au = Fn4861(m, b+152, b+208, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	av = Fn4861(m, b+148, b+208, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = da
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	aw = Fn4861(m, b+144, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	ax = Fn4861(m, b+140, b+208, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	ay = Fn4861(m, b+136, b+208, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	az = Fn4861(m, b+132, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	aA = Fn4861(m, b+128, b+208, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[169]))) = aA
	if aA == 0 {
		goto a
	}
	D = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	aB = Fn4861(m, b+124, b+208, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176])))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	aC = Fn4861(m, b+120, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	aD = Fn4861(m, b+116, b+208, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[182]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	aE = Fn4861(m, b+112, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[52])))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	aF = Fn4861(m, b+108, b+208, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[52])))
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	aG = Fn4861(m, b+104, b+208, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[196])))
	aH = Fn4861(m, b+100, b+208, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197]))) = aH
	if aH == 0 {
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	aI = Fn4861(m, b+96, b+208, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200]))) = aI
	if aI == 0 {
		goto a
	}
	F = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[202])))
	aJ = Fn4861(m, b+92, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203]))) = aJ
	if aJ == 0 {
		goto a
	}
	p = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	aK = Fn4861(m, b+88, b+208, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	aL = Fn4861(m, b+84, b+208, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217]))) = aL
	if aL == 0 {
		goto a
	}
	h = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e2
	ht = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ht
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	aM = Fn4861(m, b+80, b+208, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227]))) = aM
	if aM == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[230])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[231])))
	aN = Fn4861(m, b+76, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232]))) = aN
	if aN == 0 {
		goto a
	}
	j = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
	aO = Fn4861(m, b+72, b+208, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242]))) = aO
	if aO == 0 {
		goto a
	}
	q = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	fz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	aP = Fn4861(m, b+68, b+208, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248]))) = aP
	if aP == 0 {
		goto a
	}
	y = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250])))
	aQ = Fn4861(m, b+64, b+208, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[251]))) = aQ
	if aQ == 0 {
		goto a
	}
	z = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254])))
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	aR = Fn4861(m, b+60, b+208, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256]))) = aR
	if aR == 0 {
		goto a
	}
	A = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	fT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258])))
	fU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	aS = Fn4861(m, b+56, b+208, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	fY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262])))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263])))
	aT = Fn4861(m, b+52, b+208, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[264]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52])))
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[266])))
	f4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	aU = Fn4861(m, b+48, b+208, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[267]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[52])))
	f8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[269])))
	f9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[270])))
	aV = Fn4861(m, b+44, b+208, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	gd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	aW = Fn4861(m, b+40, b+208, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[274]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	gj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[277])))
	aX = Fn4861(m, b+36, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[278]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	aY = Fn4861(m, b+32, b+208, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[281]))) = aY
	if aY == 0 {
		goto a
	}
	ab = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[52])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[283])))
	aZ = Fn4861(m, b+28, b+208, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[284]))) = aZ
	if aZ == 0 {
		goto a
	}
	w = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290])))
	a0 = Fn4861(m, b+24, b+208, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291]))) = a0
	if a0 == 0 {
		goto a
	}
	e = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	a1 = Fn4861(m, b+20, b+208, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[306])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[307])))
	a2 = Fn4861(m, b+16, b+208, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[308]))) = a2
	if a2 == 0 {
		goto a
	}
	k = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	ha = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[312])))
	hb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	hc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hc
	a3 = Fn4861(m, b+12, b+208, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	a4 = Fn4861(m, b+8, b+208, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ad = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ae = 0
	if a6 == ae {
		a9 = ae
		goto c
	}
	ad = ae
b:
	m.G0 = b + 288
	return ad
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ad = ag
		goto b
	}
	af = -1
	a8 = a7 + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ad = af
		goto b
	}
	a9 = af
	goto c
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, fM, b, fN, bh, bi, b4, fO, fP, I, aL, fQ, fR, fS, aM, b5 int32
	var c, fT, fU, fV, fW, b6, fX, fY, aN, fZ, f0, f1, b7, b8, b9, ca int32
	var bj, cb, p, f2, cc, f3, cd, f4, f5, x, f6, ce, f7, cf, f8, f9 int32
	var J, cg, ch, ga, ci, gb, cj, gc, gd, y, bk, ge, ck, gf, cl, gg int32
	var gh, ad, cm, cn, gi, gj, gk, co, gl, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, bl, cy, cz, bm, cA, cB, cC, cD, gm, ai, cE, aj, gn, gp int32
	var aO, cF, cG, gq, cH, gr, cI, gs, gt, ae, gu, cJ, gv, cK, gw, gx int32
	var ak, gy, cL, gz, cM, gA, gB, aP, h, gC, gD, cN, cO, cP, cQ, gE int32
	var cR, cS, cT, cU, z, gF, bn, K, gG, cV, bo, cW, bp, cX, gH, i int32
	var L, j, cY, cZ, gI, gJ, d, c0, c1, gK, gL, gM, gN, c2, c3, gO int32
	var gP, c4, c5, E, gQ, gR, N, aQ, c6, c7, aR, c8, bq, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, O, F, dm, al, dn, am int32
	var do, s, e, dp, gS, br, gT, an, dq, dr, gU, gV, gW, ds, k, gX int32
	var bs, q, gY, gZ, g0, ao, bt, bu, dt, du, bv, bw, dv, bx, g1, by int32
	var dw, g2, dx, bz, dy, bA, bB, dz, dA, bC, dB, g3, l, aS, g4, g5 int32
	var ap, dC, dD, g6, g7, aT, dE, dF, dG, dH, dI, dJ, bD, aU, dK, dL int32
	var dM, dN, aV, dO, dP, dQ, dR, dS, dT, A, g8, bE, P, g9, dU, bF int32
	var dV, bG, dW, ha, Q, t, B, dX, dY, hb, hc, g, dZ, d0, hd, he int32
	var hf, hg, d1, d2, hh, hi, d3, d4, G, hj, hk, R, aW, d5, d6, aX int32
	var d7, bH, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, S int32
	var H, el, aq, em, ar, en, f, u, eo, hl, bI, hm, as, ep, eq, hn int32
	var ho, hp, er, n, hq, bJ, r, hr, hs, ht, at, bK, bL, es, et, bM int32
	var bN, eu, bO, hu, bP, ev, hv, ew, bQ, ex, bR, bS, ey, ez, bT, eA int32
	var hw, o, aY, hx, hy, au, eB, eC, hz, hA, aZ, eD, eE, eF, eG, eH int32
	var eI, bU, a0, eJ, eK, eL, eM, a1, eN, eO, eP, eQ, eR, eS, v, w int32
	var hB, hC, eT, bV, eU, eV, bW, eW, hD, eX, eY, eZ, e0, av, aw, ax int32
	var ay, e1, a2, e2, e3, e4, e5, az, e6, e7, e8, e9, aA, aB, aC, aD int32
	var fa, fb, fc, a3, a4, bX, bY, bZ, b0, b1, b2, fd, fe, aE, aF, aG int32
	var aH, aI, aJ, ff, fg, T, a5, U, V, a6, a7, fh, fi, fj, fk, fl int32
	var fm, fn, fo, W, X, C, Y, Z, D, fp, fq, fr, fs, a8, a9, ba int32
	var bb, ft, fu, bc, bd, be, fv, fw, fx, fy, fz, fA, fB, af, ag, ah int32
	var fC, fD, aa, ab, ac, bf, fE, fF, fG, fH, fI, fJ, bg, fK, fL, aK int32
	var hE int64
	_, _, _, _ = fS, f1, g7, hA
	b3 = 0
	fM = m.G0
	b = fM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	fN = m.G1
	hE = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	if l3 == b3 {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 102944
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aN+102398, b)
	a = m.M
e:
	cb = m.G1
	Fn4841(m, cb+84553, 248, cb+890)
	a = m.M
	aK = 0
i:
	m.G0 = b + 80
	return aK
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bf == 0 {
		goto m
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fE {
		goto m
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fF
	if fF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	if ab == 0 {
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fG {
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fH
	if fH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		aK = ac
		goto i
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		aK = ac
		goto i
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fL
	if fL != 0 {
		aK = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aK = ac
	goto i
Z:
	f2 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[322])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cd == 0 {
		goto aK
	}
	f4 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	x = f4
aL:
	if x != 0 {
		goto aM
	}
	fw = 254
	fx = 0
aN:
	fy = fw
	fz = fx
	fA = 0
aO:
	fB = m.G1
	Fn4841(m, fB+84553, fy, fB+890)
	a = m.M
	af = fz
	ag = fA
	ah = 0
p:
	fC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fC {
		aa = af
		ab = ag
		ac = ah
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fD
	if fD != 0 {
		aa = af
		ab = ag
		ac = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = af
	ab = ag
	ac = ah
	goto j
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 != 0 {
		p = b9
		goto Z
	}
	ca = m.G1
	Fn4841(m, ca+84553, 252, ca+890)
	a = m.M
	bj = 0
	aa = bj
	ab = bj
	ac = bj
	goto j
aQ:
	if I == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[323])))
	fV = m.Env.PyObject_GetOptionalAttr(m, c, fU, b+64)
	a = m.M
	if fV != 0 {
		goto aP
	}
	fW = m.G24
	b6 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < b6 {
		goto aR
	}
	fX = m.G24
	*(*int32)(unsafe.Add(a, uint32(fX))) = b6 + 1
aR:
	fY = m.G24
	p = fY
	goto Z
X:
	if l2 != 1 {
		goto aJ
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	c = aM
	goto q
Y:
	fO = m.G1
	fP = Fn4920(m, l3, l1+l2<<2, b+64, b+60, l2, bh, fO+86199)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fP < 0 {
		goto aQ
	}
	if l2 != 0 {
		c = I
		goto q
	}
	if I != 0 {
		c = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 102944
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aL+102398, b+32)
	a = m.M
	goto e
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	goto Y
aK:
	f5 = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	x = f5
	goto aL
aM:
	f6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[324])))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cf == 0 {
		goto aU
	}
	f8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, x, ce)
	a = m.M
	J = f8
aV:
	if J != 0 {
		goto aW
	}
	fa = x
	fb = 0
	fc = 254
aX:
	a3 = 0
	a4 = fa
	bX = a3
	bY = a3
	bZ = a3
	b0 = fb
	b1 = fc
	b2 = a3
aY:
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	if J == 0 {
		T = bX
		a5 = bY
		U = bZ
		V = b0
		a6 = b1
		a7 = b2
		goto r
	}
	aE = bX
	aF = bY
	aG = bZ
	aH = b0
	aI = b1
	aJ = b2
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		T = aE
		a5 = aF
		U = aG
		V = aH
		a6 = aI
		a7 = aJ
		goto r
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		T = aE
		a5 = aF
		U = aG
		V = aH
		a6 = aI
		a7 = aJ
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	T = aE
	a5 = aF
	U = aG
	V = aH
	a6 = aI
	a7 = aJ
r:
	if T == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	fl = 0
	if V == fl {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	fo = 0
	W = fo
	X = fo
	C = a5
	Y = fl
	Z = a6
	D = a7
h:
	if C == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if W == 0 {
		bc = X
		bd = Y
		be = Z
		goto x
	}
	a8 = W
	a9 = X
	ba = Y
	bb = Z
aZ:
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		bc = a9
		bd = ba
		be = bb
		goto x
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		bc = a9
		bd = ba
		be = bb
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bc = a9
	bd = ba
	be = bb
x:
	fv = m.G1
	Fn4841(m, fv+84553, be, fv+890)
	a = m.M
	af = bc
	ag = bd
	ah = 0
	goto p
aU:
	f9 = m.Env.PyObject_GetAttr(m, x, ce)
	a = m.M
	J = f9
	goto aV
aW:
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	ga = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[322])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cj == 0 {
		goto a0
	}
	gc = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	y = gc
a1:
	if y != 0 {
		goto a2
	}
	bk = 0
	cr = bk
	cs = bk
	ct = 255
	cu = bk
a3:
	cv = 0
	aE = cr
	aF = cs
	aG = cv
	aH = cv
	aI = ct
	aJ = cu
	goto ab
a0:
	gd = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	y = gd
	goto a1
ad:
	if cw == 0 {
		goto a4
	}
	cx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[325])))
	cy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= cy {
		ai = bl
		goto ae
	}
	cB = cy
	cC = bl
	cD = cx + 905732
a5:
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	gm = *(*int32)(unsafe.Add(a, uint32(cD)))
	ai = gm
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
a6:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, gp, b+64, int32(-2147483647), aj)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aO != 0 {
		goto a7
	}
	e8 = 257
a8:
	e9 = 0
	aA = e9
	aB = e9
	aC = e8
	aD = aj
y:
	if ai == 0 {
		aE = ad
		aF = aA
		aG = aO
		aH = aB
		aI = aC
		aJ = aD
		goto ab
	}
	a4 = ai
	bX = ad
	bY = aA
	bZ = aO
	b0 = aB
	b1 = aC
	b2 = aD
	goto aY
a2:
	ge = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[326])))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cl == 0 {
		goto a9
	}
	gg = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, y, ck)
	a = m.M
	ad = gg
ba:
	if ad != 0 {
		goto bb
	}
	fa = y
	fb = 0
	fc = 255
	goto aX
a9:
	gh = m.Env.PyObject_GetAttr(m, y, ck)
	a = m.M
	ad = gh
	goto ba
bb:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	gi = m.G5
	gj = m.G24
	gk = m.G23
	co = base.B2i32(p == gk) | (base.B2i32(p == gj) | base.B2i32(p == gi))
	if co == 1 {
		gl = m.G23
		cw = base.B2i32(p == gl)
		goto ad
	}
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cp <= cq {
		cw = cq
		goto ad
	}
	cr = ad
	cs = cp
	ct = 256
	cu = 0
	goto a3
a4:
	cz = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[327])))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		ai = bm
		goto ae
	}
	cB = cA
	cC = bm
	cD = cz + 905720
	goto a5
a7:
	gq = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[69])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cI == 0 {
		goto bc
	}
	gs = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	ae = gs
bd:
	if ae != 0 {
		goto be
	}
	e8 = 258
	goto a8
bc:
	gt = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	ae = gt
	goto bd
be:
	gu = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cK == 0 {
		goto bf
	}
	gw = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	ak = gw
bg:
	if ak != 0 {
		goto bh
	}
	aA = 0
	aB = ae
	aC = 259
	aD = aj
	goto y
bf:
	gx = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	ak = gx
	goto bg
bh:
	gy = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[71])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cM == 0 {
		goto bi
	}
	gA = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	aP = gA
bj:
	if aP != 0 {
		goto bk
	}
	aA = ak
	aB = ae
	aC = 260
	aD = aj
	goto y
bi:
	gB = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	aP = gB
	goto bj
bk:
	h = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if h == 0 {
		aA = ak
		aB = ae
		aC = 254
		aD = aP
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[328])))
	cN = m.Env.PyUnicode_Format(m, gD, h)
	a = m.M
	if cN == 0 {
		cO = 0
		a8 = h
		a9 = cO
		ba = cO
		bb = 254
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	if co == 0 {
		goto bl
	}
	gE = m.G23
	cT = base.B2i32(p == gE)
bm:
	cU = 0
	if cT != 0 {
		v = cU
		w = cU
		goto c
	}
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bn = gF
bn:
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	if K == 0 {
		goto bo
	}
	gG = m.G5
	if K != gG {
		goto bp
	}
bo:
	cV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cV != 0 {
		bn = cV
		goto bn
	}
	bo = 0
	i = bo
	L = bo
	j = bo
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, gJ, b+64, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if d != 0 {
		goto bs
	}
	O = 264
f:
	F = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	if F != 0 {
		goto bt
	}
	dm = 0
	s = dm
	e = dm
z:
	dp = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[330])))
	br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[331])))
	gT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gS, br, gT)
	a = m.M
	if an == 0 {
		goto bu
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		k = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	k = an
aj:
	gX = m.G4
	bs = 0
	if e == k {
		ap = bs
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(gX)))
	if e == q {
		ap = bs
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto ak
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if g0&64 == 0 {
		goto ak
	}
	if k == 0 {
		goto bv
	}
	ao = 1
	if e == k {
		l = ao
		goto a
	}
	if e == q {
		l = ao
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bt != 0 {
		goto bw
	}
	bu = e
bx:
	if bu == 0 {
		goto by
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if dt != k {
		bu = dt
		goto bx
	}
	l = ao
a:
	aS = l
A:
	ap = base.B2i32(aS == 0)
k:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if F == 0 {
		goto am
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if g6 == s {
		goto am
	}
	g7 = m.Env.PyException_SetTraceback(m, F, s)
	a = m.M
am:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = F
	if aT == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if s == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if ap == 0 {
		goto bz
	}
	bD = 0
	av = bD
	aw = bD
	ax = O
	ay = bD
bA:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = L
	if a2 == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = 0
	if j == az {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = av
	X = az
	C = aw
	Y = d
	Z = ax
	D = ay
	goto h
bl:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bm
	}
	fw = 261
	fx = cR
	goto aN
an:
	Fn4843(m, A, t, Q, B)
	a = m.M
	W = eX
	X = g
	C = eY
	Y = d
	Z = eZ
	D = e0
	goto h
c:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[332])))
	eT = Fn4935(m, b+76, hC)
	a = m.M
	if eT != 0 {
		goto bB
	}
	fy = 275
	fz = v
	fA = w
	goto aO
bp:
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cW + 1
bC:
	bp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cX + 1
bD:
	gH = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	i = bp
	L = K
	j = gH
	goto bq
d:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bE = g8
bE:
	P = *(*int32)(unsafe.Add(a, uint32(bE)))
	if P == 0 {
		goto bF
	}
	g9 = m.G5
	if P != g9 {
		goto bG
	}
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if dU != 0 {
		bE = dU
		goto bE
	}
	bF = 0
	Q = bF
	t = bF
	B = bF
bH:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bI:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if g != 0 {
		goto bJ
	}
	S = 270
g:
	H = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if H != 0 {
		goto bK
	}
	el = 0
	f = el
	u = el
G:
	eo = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[330])))
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[331])))
	hm = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bI, hm)
	a = m.M
	if as == 0 {
		goto bL
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		n = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ep + 1
	n = as
ap:
	hq = m.G4
	bJ = 0
	if f == n {
		au = bJ
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(hq)))
	if f == r {
		au = bJ
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+84))
	if -1 < hs {
		goto aq
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ht&64 == 0 {
		goto aq
	}
	if n == 0 {
		goto bM
	}
	at = 1
	if f == n {
		o = at
		goto b
	}
	if f == r {
		o = at
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bK != 0 {
		goto bN
	}
	bL = f
bO:
	if bL == 0 {
		goto bP
	}
	es = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if es != n {
		bL = es
		goto bO
	}
	o = at
b:
	aY = o
H:
	au = base.B2i32(aY == 0)
l:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	if H == 0 {
		goto as
	}
	hz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if hz == u {
		goto as
	}
	hA = m.Env.PyException_SetTraceback(m, H, u)
	a = m.M
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = H
	if aZ == 0 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto I
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eF {
		goto J
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eG
	if eG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if u == 0 {
		goto K
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto K
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if au == 0 {
		goto bQ
	}
	bU = 0
	eX = bU
	eY = bU
	eZ = S
	e0 = bU
	goto an
at:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
bs:
	gK = m.G23
	if d == gK {
		goto au
	}
	gL = m.G24
	if d == gL {
		goto au
	}
	gM = m.G5
	if d != gM {
		goto bR
	}
au:
	gN = m.G23
	c3 = base.B2i32(d == gN)
bS:
	if c3 == 0 {
		goto L
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G11
	if gO != gP {
		goto bT
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		E = d
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
	E = d
av:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[334])))
	N = m.Env.PyUnicode_Format(m, gR, E)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if N == 0 {
		goto bU
	}
	if 1073741823 < aQ {
		goto aw
	}
	c6 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	c7 = Fn4935(m, b+76, N)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if c7 == 0 {
		goto bV
	}
	if 1073741823 < aR {
		goto ax
	}
	c8 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c8
	if c8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto N
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if j == 0 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg == 0 {
		goto at
	}
	goto d
bR:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c3 = c2
		goto bS
	}
	O = 265
	goto f
ay:
	O = 266
	goto f
az:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto ay
bU:
	dj = 266
	if 1073741823 < aQ {
		O = dj
		goto f
	}
	dk = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		O = dj
		goto f
	}
	dl = E
	goto az
bV:
	dh = 266
	if 1073741823 < aR {
		O = dh
		goto f
	}
	di = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = di
	if di == 0 {
		dl = N
		goto az
	}
	O = dh
	goto f
bT:
	c5 = m.Env.PyObject_Str(m, d)
	a = m.M
	if c5 == 0 {
		goto ay
	}
	E = c5
	goto av
bt:
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dn {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dn + 1
bW:
	am = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if am == 0 {
		s = 0
		e = al
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		s = am
		e = al
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
	s = am
	e = al
	goto z
bu:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bX
	}
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dr, gV)
	a = m.M
	if gW == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ds = Fn4865(m, br)
	a = m.M
	if ds != 0 {
		k = ds
		goto aj
	}
bY:
	av = F
	aw = s
	ax = 267
	ay = e
	goto bA
ak:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, e, k)
	a = m.M
	if g4 != 0 {
		ap = bs
		goto k
	}
	g5 = m.Env.PyErr_GivenExceptionMatches(m, e, q)
	a = m.M
	ap = base.B2i32(g5 == 0)
	goto k
bv:
	dx = 1
	if e == q {
		l = dx
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bz == 0 {
		goto bZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= dy {
		goto b0
	}
	aS = 0
	goto A
by:
	g1 = m.G20
	if k == g1 {
		l = ao
		goto a
	}
	by = e
b1:
	if by == 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if dw != q {
		by = dw
		goto b1
	}
	l = ao
	goto a
bw:
	du = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= du) {
		aS = 0
		goto A
	}
	bv = bt + 16
	bw = du + -1
b3:
	dv = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(dv == k) | base.B2i32(dv == q)
	if bx != 0 {
		l = bx
		goto a
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto b3
	}
	l = bx
	goto a
b2:
	g2 = m.G20
	aS = base.B2i32(q == g2)
	goto A
bZ:
	bC = e
b4:
	if bC == 0 {
		goto b5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dB != q {
		bC = dB
		goto b4
	}
	l = dx
	goto a
b0:
	bA = bz + 16
	bB = dy + -1
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	dA = base.B2i32(dz == q)
	if dz == q {
		l = dA
		goto a
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto b6
	}
	l = dA
	goto a
b5:
	g3 = m.G20
	l = base.B2i32(q == g3)
	goto a
bz:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = dK
	if aU == dK {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = L
	if aV == 0 {
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	if i == 0 {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if j == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		goto d
	}
	goto at
bG:
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dV + 1
b7:
	bG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dW {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dW + 1
b8:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	t = bG
	B = ha
	goto bH
aA:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = g
	w = d
	goto c
bJ:
	hd = m.G23
	if g == hd {
		goto aB
	}
	he = m.G24
	if g == he {
		goto aB
	}
	hf = m.G5
	if g != hf {
		goto b9
	}
aB:
	hg = m.G23
	d2 = base.B2i32(g == hg)
ca:
	if d2 == 0 {
		goto R
	}
	hh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = m.G11
	if hh != hi {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		G = g
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d3 + 1
	G = g
aC:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[335])))
	R = m.Env.PyUnicode_Format(m, hk, G)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if R == 0 {
		goto cc
	}
	if 1073741823 < aW {
		goto aD
	}
	d5 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	d6 = Fn4935(m, b+76, R)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if d6 == 0 {
		goto cd
	}
	if 1073741823 < aX {
		goto aE
	}
	d7 = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if B == 0 {
		v = g
		w = d
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		v = g
		w = d
		goto c
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ef
	if ef == 0 {
		goto aA
	}
	v = g
	w = d
	goto c
b9:
	d1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= d1 {
		d2 = d1
		goto ca
	}
	S = 271
	goto g
aF:
	S = 272
	goto g
aG:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto aF
cc:
	ei = 272
	if 1073741823 < aW {
		S = ei
		goto g
	}
	ej = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		S = ei
		goto g
	}
	ek = G
	goto aG
cd:
	eg = 272
	if 1073741823 < aX {
		S = eg
		goto g
	}
	eh = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh == 0 {
		ek = R
		goto aG
	}
	S = eg
	goto g
cb:
	d4 = m.Env.PyObject_Str(m, g)
	a = m.M
	if d4 == 0 {
		goto aF
	}
	G = d4
	goto aC
bK:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
ce:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ar == 0 {
		f = aq
		u = 0
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < en {
		f = aq
		u = ar
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = en + 1
	f = aq
	u = ar
	goto G
bL:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cf
	}
	hn = m.G17
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, eq, ho)
	a = m.M
	if hp == 0 {
		goto cg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	er = Fn4865(m, bI)
	a = m.M
	if er != 0 {
		n = er
		goto ap
	}
cg:
	eX = H
	eY = f
	eZ = 273
	e0 = u
	goto an
aq:
	hx = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	if hx != 0 {
		au = bJ
		goto l
	}
	hy = m.Env.PyErr_GivenExceptionMatches(m, f, r)
	a = m.M
	au = base.B2i32(hy == 0)
	goto l
bM:
	ew = 1
	if f == r {
		o = ew
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bQ == 0 {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ex {
		goto ci
	}
	aY = 0
	goto H
bP:
	hu = m.G20
	if n == hu {
		o = at
		goto b
	}
	bP = f
cj:
	if bP == 0 {
		goto ck
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bP)+128))
	if ev != r {
		bP = ev
		goto cj
	}
	o = at
	goto b
bN:
	et = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if !(1 <= et) {
		aY = 0
		goto H
	}
	bM = bK + 16
	bN = et + -1
cl:
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = base.B2i32(eu == n) | base.B2i32(eu == r)
	if bO != 0 {
		o = bO
		goto b
	}
	if bN != 0 {
		bM = bM + 4
		bN = bN + -1
		goto cl
	}
	o = bO
	goto b
ck:
	hv = m.G20
	aY = base.B2i32(r == hv)
	goto H
ch:
	bT = f
cm:
	if bT == 0 {
		goto cn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eA != r {
		bT = eA
		goto cm
	}
	o = ew
	goto b
ci:
	bR = bQ + 16
	bS = ex + -1
co:
	ey = *(*int32)(unsafe.Add(a, uint32(bR)))
	ez = base.B2i32(ey == r)
	if ey == r {
		o = ez
		goto b
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto co
	}
	o = ez
	goto b
cn:
	hw = m.G20
	o = base.B2i32(r == hw)
	goto b
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eJ
	if a0 == eJ {
		goto U
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = Q
	if a1 == 0 {
		goto V
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	if t == 0 {
		goto W
	}
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		goto W
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if B == 0 {
		v = g
		w = d
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eR {
		v = g
		w = d
		goto c
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eS
	if eS != 0 {
		v = g
		w = d
		goto c
	}
	goto aA
bB:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eW {
		af = v
		ag = w
		ah = bW
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eW + 1
	hD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = v
	ag = w
	ah = hD
	goto p
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, em, b, aR, al, by, aS, bz, aT, bA, aU, bB, aV, bC, aW, bD int32
	var en, eo, aX, bE, aY, bF, aZ, bG, a0, bH, a1, bI, am, ep, eq, er int32
	var es, et, bJ, a2, bK, a3, eu, bL, bM, a4, D, E, ev, ew, ex, ey int32
	var bN, c, e, ez, d, f, bO, bP, eA, a5, eB, T, bQ, bR, eC, eD int32
	var eE, bS, p, eF, bT, eG, bU, eH, eI, q, U, bV, bW, eJ, eK, a6 int32
	var a7, bX, bY, bZ, b0, b1, V, F, b2, w, b3, b4, b5, b6, an, eL int32
	var b7, eM, b8, eN, eO, h, b9, ca, eP, cb, eQ, cc, eR, eS, a8, cd int32
	var eT, eU, eV, eW, a9, ce, G, cf, cg, ch, eX, eY, eZ, ci, cj, ck int32
	var e0, ao, e1, e2, e3, cl, e4, cm, cn, e5, e6, e7, e8, co, cp, e9 int32
	var cq, cr, fa, cs, fb, ct, fc, cu, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, ba, fn, cv, cw, fo, cx, cy, fp, fq, fr, cz, fs, cA, cB int32
	var ft, fu, cC, fv, fw, fx, cD, cE, fy, cF, fz, cG, fA, cH, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, j, bb, H, cI, I, cJ, cK, cL int32
	var fL, fM, fN, cM, cN, W, fO, cO, fP, fQ, bc, fR, cP, r, fS, fT int32
	var fU, fV, fW, ap, cQ, cR, fX, cS, fY, aq, bd, cT, cU, cV, cW, X int32
	var cX, be, bf, bg, fZ, f0, bh, cY, f1, bi, f2, cZ, s, f3, f4, f5 int32
	var f6, f7, ar, c0, c1, f8, f9, ga, gb, gc, c2, gd, ge, gf, gg, gh int32
	var c3, gi, gj, gk, gl, t, gm, gn, gp, gq, gr, as, c4, c5, bj, bk int32
	var x, gs, gt, c6, bl, c7, gu, bm, gv, Y, c8, c9, gw, gx, gy, da int32
	var u, gz, db, gA, dc, gB, gC, i, bn, dd, de, y, gD, df, gE, dg int32
	var gF, gG, dh, gH, gI, gJ, gK, di, at, dj, dk, dl, dm, dn, gL, bo int32
	var gM, Z, do, dp, gN, gO, gP, dq, aa, dr, v, gQ, ds, gR, dt, gS int32
	var gT, k, du, dv, dw, dx, dy, A, dz, dA, dB, dC, gU, dD, gV, dE int32
	var gW, gX, dF, gY, gZ, g0, g1, dG, au, dH, dI, dJ, dK, bp, av, aw int32
	var bq, br, bs, dL, dM, bt, J, K, L, N, O, P, Q, R, B, S int32
	var dN, dO, ax, ay, az, aA, aB, dP, dQ, ab, ac, C, ad, dR, dS, aC int32
	var aD, aE, dT, dU, ae, af, aF, dV, bu, l, n, o, dW, dX, g, z int32
	var aG, dY, dZ, aH, d0, d1, aI, d2, d3, aJ, d4, d5, aK, d6, d7, ag int32
	var aL, g2, g3, g4, aM, d8, d9, aN, ea, eb, aO, ec, ed, aP, ee, ef int32
	var aQ, eg, eh, ei, ah, ai int32
	var ej, g5, g6, g7 int64
	var g8, g9, ek, bv, ha, el, bw, hb, hc, hd, aj, ak float64
	_, _, _, _ = er, fl, fJ, g4
	bx = 0
	em = m.G0
	b = em - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	aR = m.G1
	g5 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g7
	if l3 == bx {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto Q
	}
	by = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 56476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21592
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, am+102398, b+32)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aP == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
y:
	ei = m.G1
	Fn6706(m, ei+56426, 188, ei+1201)
	a = m.M
	ah = b
	ai = 0
m:
	m.G0 = ah + 160
	return ai
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL + 56476
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL + 21592
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, aL+102398, b+64)
	a = m.M
	goto k
aC:
	ag = E + 2
	goto g
aD:
	ag = E + 3
	goto g
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aE
	}
	bO = m.G1
	Fn6706(m, bO+56426, 191, bO+1201)
	a = m.M
	g = b
	z = 0
o:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if aG == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if aH == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if aI == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aJ == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if aK == 0 {
		ah = g
		ai = z
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d6 {
		ah = g
		ai = z
		goto m
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d7
	if d7 != 0 {
		ah = g
		ai = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ah = g
	ai = z
	goto m
V:
	bJ = (1 - l2) & 3
	if bJ == 0 {
		a4 = l2
		goto aF
	}
	a2 = b + 128 + l2<<2
	bK = bJ
	a3 = l2
aG:
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eu == 0 {
		ag = a3
		goto g
	}
	bL = a3 + 1
	bM = bK + -1
	if bM != 0 {
		a2 = a2 + 4
		bK = bM
		a3 = bL
		goto aG
	}
	a4 = bL
aF:
	if uint32(l2+-2) < 3 {
		goto n
	}
	D = b + 128 + a4<<2
	E = a4
aH:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if ev == 0 {
		ag = E
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ew != 0 {
		goto aI
	}
	ag = E + 1
	goto g
az:
	es = m.G1
	et = Fn6815(m, l3, by, b+96, b+128, l2, al, es+56476)
	a = m.M
	if et < 0 {
		goto k
	}
	goto V
Q:
	if l2 != 5 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	goto n
R:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	en = m.G1
	eo = Fn6815(m, l3, by, b+96, b+128, l2, al, en+56476)
	a = m.M
	if eo < 0 {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto V
S:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	goto R
T:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	goto S
U:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	goto T
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bz + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	goto U
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ex == 0 {
		goto aC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ey == 0 {
		goto aD
	}
	bN = E + 4
	if bN != 5 {
		D = D + 16
		E = bN
		goto aH
	}
	goto n
aE:
	bP = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[339])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[340])))
	eB = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, a5, eB)
	a = m.M
	if T == 0 {
		goto aT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		p = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ + 1
	p = T
W:
	eF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[341])))
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bU == 0 {
		goto aU
	}
	eH = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, p, bT)
	a = m.M
	q = eH
aV:
	U = 191
	if q == 0 {
		dL = p
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eK = m.G28
	if eJ == eK {
		goto aW
	}
	b1 = b + 100
	V = q
	F = 0
	b2 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	w = Fn6733(m, V, b1, b2)
	a = m.M
	if F == 0 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	an = 0
	if w == an {
		dL = an
		goto X
	}
	eL = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[342])))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b8 == 0 {
		goto aY
	}
	eN = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, w, b7)
	a = m.M
	h = eN
aZ:
	if h == 0 {
		bq = w
		br = an
		bs = U
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto aa
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	eP = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[343])))
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cc == 0 {
		goto a0
	}
	eR = m.G1
	eS = m.Env.Py_EnterRecursiveCall(m, eR+10679)
	a = m.M
	if eS != 0 {
		av = h
		aw = an
		goto p
	}
	a8 = 0
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, h, cb, a8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd != 0 {
		G = cd
		goto ab
	}
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT != 0 {
		av = h
		aw = a8
		goto p
	}
	eU = m.G1
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	m.Env.PyErr_SetString(m, eW, eU+42561)
	a = m.M
	J = 0
	K = h
	L = a8
	N = U
h:
	O = J
	P = 0
	Q = K
	R = L
	B = f
	S = N
q:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if O == 0 {
		ab = P
		ac = Q
		C = R
		ad = S
		goto F
	}
	ax = O
	ay = P
	az = Q
	aA = R
	aB = S
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		ab = ay
		ac = az
		C = aA
		ad = aB
		goto F
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		ab = ay
		ac = az
		C = aA
		ad = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = ay
	ac = az
	C = aA
	ad = aB
F:
	if C == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if ac == 0 {
		ae = ab
		af = b
		aF = ad
		goto H
	}
	aC = ab
	aD = ac
	aE = ad
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dT {
		ae = aC
		af = b
		aF = aE
		goto H
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dU
	if dU != 0 {
		ae = aC
		af = b
		aF = aE
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ae = aC
	af = b
	aF = aE
H:
	dV = m.G1
	Fn6706(m, dV+56426, aF, dV+1201)
	a = m.M
	bu = 0
	if ae == bu {
		g = af
		z = bu
		goto o
	}
	l = ae
	n = af
	o = bu
d:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		g = n
		z = o
		goto o
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		g = n
		z = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	z = o
	goto o
ad:
	bt = 0
	J = bt
	K = bt
	L = bt
	N = 191
	goto h
aT:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto a3
	}
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bR, eD)
	a = m.M
	if eE == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bS = Fn6749(m, a5)
	a = m.M
	if bS == 0 {
		goto ad
	}
	p = bS
	goto W
aU:
	eI = m.Env.PyObject_GetAttr(m, p, bT)
	a = m.M
	q = eI
	goto aV
X:
	dM = 0
	J = dM
	K = dM
	L = dL
	N = U
	goto h
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto ae
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	b1 = b + 96
	V = a6
	F = a7
	b2 = 2
	goto aX
aY:
	eO = m.Env.PyObject_GetAttr(m, w, b7)
	a = m.M
	h = eO
	goto aZ
E:
	J = bq
	K = 0
	L = br
	N = bs
	goto h
p:
	J = 0
	K = av
	L = aw
	N = U
	goto h
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto af
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	ch = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[344])))
	eZ = m.Env.PyDict_SetItem(m, f, eY, G)
	a = m.M
	if eZ < ch {
		bq = G
		br = ch
		bs = U
		goto E
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G22
	if ck != e0 {
		goto a6
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G22
	if ao != e1 {
		goto a7
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e2 = m.Env.PyFloat_FromDouble(m, base.F64_sub(g8, g9))
	a = m.M
	j = e2
c:
	if j == 0 {
		goto i
	}
	H = j
a8:
	cI = 0
	I = Fn6835(m, H, d, cI)
	a = m.M
	if I != 0 {
		goto a9
	}
	bq = H
	br = cI
	bs = 192
	goto E
a0:
	a9 = 0
	ce = m.Env.PyObject_Call(m, h, cb, a9)
	a = m.M
	if ce == a9 {
		av = h
		aw = a9
		goto p
	}
	G = ce
	goto ab
i:
	bp = 0
	J = bp
	K = bp
	L = bp
	N = 192
	goto h
r:
	H = e
	goto a8
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = bb + 1
	goto r
a6:
	fm = m.G25
	if ck != fm {
		goto ba
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = m.G25
	if ba != fn {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cv) {
		goto bc
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cw) {
		goto ah
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = fo * (1 - cw&3)
	if cx != 0 {
		goto bd
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cy {
		goto r
	}
	bb = cy
	goto I
a7:
	e3 = m.G25
	if ao != e3 {
		goto be
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cl) {
		goto bf
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = e4 * (1 - cl&3)
	if cm != 0 {
		goto bg
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn < 1073741824 {
		bb = cn
		goto I
	}
	goto r
be:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if e7&1 == 0 {
		goto J
	}
	e8 = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if co == 0 {
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto J
	}
	e9 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	j = e9
	goto c
K:
	ha = *(*float64)(unsafe.Add(a, uint32(e)+8))
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_sub(ha, bv))
	a = m.M
	j = e6
	goto c
bg:
	bv = base.F64_convert_i32_s(cm)
	goto K
bf:
	ek = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ek, float64(-1)) != 0 {
		bv = ek
		goto K
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		bv = float64(-1)
		goto K
	}
	goto i
J:
	cq = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if cq == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto s
	}
	fa = m.G42
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if fa != cs {
		j = cs
		goto c
	}
	fb = m.G42
	ct = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ct {
		goto s
	}
	fc = m.G42
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = cu
	if cu != 0 {
		goto s
	}
	fd = m.G42
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, fi+102789, b)
	a = m.M
	goto i
ba:
	fK = m.Env.PyNumber_Subtract(m, e, c)
	a = m.M
	j = fK
	goto c
L:
	cD = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if cD == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if cE == 0 {
		goto t
	}
	fy = m.G42
	cF = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if fy != cF {
		j = cF
		goto c
	}
	fz = m.G42
	cG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < cG {
		goto t
	}
	fA = m.G42
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = cH
	if cH != 0 {
		goto t
	}
	fB = m.G42
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD
	fG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+102789, b+16)
	a = m.M
	goto i
bb:
	fu = m.G22
	if ba != fu {
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = base.F64_convert_i32_s(fv * (1 - cC&3))
ai:
	hb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_sub(bw, hb))
	a = m.M
	j = fx
	goto c
ah:
	fs = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	if cA == 0 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto L
	}
	ft = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	j = ft
	goto c
bc:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fr&1 == 0 {
		goto ah
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz < 1073741824 {
		bb = cz
		goto I
	}
	goto r
bd:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = m.Env.PyLong_FromSsize_t(m, fp*(1-cv&3)-cx)
	a = m.M
	j = fq
	goto c
bh:
	el = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(el, float64(-1)) != 0 {
		bw = el
		goto ai
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw != 0 {
		goto i
	}
	bw = float64(-1)
	goto ai
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	cL = 0
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[345])))
	fN = m.Env.PyDict_SetItem(m, f, fM, I)
	a = m.M
	if fN < cL {
		av = I
		aw = cL
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto ak
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G22
	if W != fO {
		goto bi
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = m.G22
	if cO != fP {
		goto bj
	}
	hc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(hc, hd) != 0 {
		goto b
	}
a:
	c7 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[339])))
	bm = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[346])))
	gv = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bm, gv)
	a = m.M
	if Y == 0 {
		goto bk
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		u = Y
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8 + 1
	u = Y
al:
	gz = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[347])))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dc == 0 {
		goto bl
	}
	gB = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, u, db)
	a = m.M
	i = gB
bm:
	bn = 0
	if i != 0 {
		goto bn
	}
	dz = bn
	dA = u
	dB = 196
bo:
	dC = 0
	O = dC
	P = f
	Q = dC
	R = dz
	B = dA
	S = dB
	goto q
bp:
	gU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[348])))
	gV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	if dE == 0 {
		goto bq
	}
	gW = m.G1
	gX = m.Env.Py_EnterRecursiveCall(m, gW+10679)
	a = m.M
	if gX != 0 {
		goto M
	}
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, k, dD, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		au = dF
		goto am
	}
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY != 0 {
		goto M
	}
	gZ = m.G1
	g0 = m.G16
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.Env.PyErr_SetString(m, g1, gZ+42561)
	a = m.M
M:
	O = A
	P = f
	Q = 0
	R = dy
	B = k
	S = dx
	goto q
N:
	gQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[347])))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dt == 0 {
		goto br
	}
	gS = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, v, ds)
	a = m.M
	k = gS
bs:
	if k != 0 {
		goto bt
	}
	du = 0
	ax = v
	ay = f
	az = du
	aA = du
	aB = 197
	goto a1
j:
	dr = m.G1
	Fn6706(m, dr+56426, aa, dr+1201)
	a = m.M
	l = f
	n = b
	o = 0
	goto d
b:
	dn = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[339])))
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[349])))
	gM = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bo, gM)
	a = m.M
	if Z == 0 {
		goto bu
	}
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < do {
		v = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = do + 1
	v = Z
	goto N
u:
	aa = 195
	goto j
O:
	if bl == 0 {
		goto b
	}
	goto a
an:
	if c6 == 0 {
		goto b
	}
	goto a
bv:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = gs - gt
	goto O
e:
	if x < 0 {
		goto u
	}
	c6 = x
	goto an
P:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	x = bk
	goto e
f:
	t = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if t == 0 {
		goto u
	}
	gm = m.G23
	if t == gm {
		goto ao
	}
	gn = m.G24
	if t == gn {
		goto ao
	}
	gp = m.G5
	if t != gp {
		goto bw
	}
ao:
	gq = m.G23
	as = base.B2i32(t == gq)
bx:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		x = as
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		x = as
		goto e
	}
	bj = t
	bk = as
	goto P
bi:
	fX = m.G25
	if W != fX {
		goto by
	}
	if d == c {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G25
	if cS != fY {
		goto bz
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != bd {
		goto bA
	}
	X = int32(uint32(aq) >> 3)
bB:
	if X == 0 {
		goto b
	}
	if X == 1 {
		goto bv
	}
	cX = X<<2 + 8
	be = X
	bf = c + cX
	bg = d + cX
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = fZ - f0
	if uint32(be) < 2 {
		bl = bh
		goto O
	}
	cY = -4
	if bh == 0 {
		be = be + -1
		bf = bf + cY
		bg = bg + cY
		goto bC
	}
	bl = bh
	goto O
bj:
	fQ = m.G25
	if cO != fQ {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bc) {
		goto bD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aj, base.F64_convert_i32_s(fR*(1-bc&3))) != 0 {
		goto a
	}
	goto b
bD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aj)<<1) {
		goto a
	}
	cP = bc & 3
	if base.F64_ge(aj, float64(0)) == 0 {
		goto bE
	}
	if 1 < uint32(cP) {
		goto a
	}
	if base.F64_lt(aj, float64(1.073741824e+09)) != 0 {
		goto a
	}
bF:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if r == 0 {
		goto u
	}
	fS = m.G23
	if r == fS {
		goto ap
	}
	fT = m.G24
	if r == fT {
		goto ap
	}
	fU = m.G5
	if r != fU {
		goto bG
	}
ap:
	fV = m.G23
	ap = base.B2i32(r == fV)
bH:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		x = ap
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR == 0 {
		bj = r
		bk = ap
		goto P
	}
	x = ap
	goto e
bE:
	if cP == 0 {
		goto a
	}
	if base.F64_gt(aj, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bF
bG:
	fW = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ap = fW
	goto bH
by:
	f8 = m.G11
	if W != f8 {
		goto bI
	}
	if d == c {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G11
	if f9 != ga {
		goto f
	}
	gb = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if gb != 0 {
		goto b
	}
	goto a
bz:
	f1 = m.G22
	if cS != f1 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bi) {
		goto bJ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(ak, base.F64_convert_i32_s(f2*(1-bi&3))) != 0 {
		goto b
	}
	goto a
bA:
	cT = 3
	cU = aq & cT
	if cU != bd&cT {
		goto a
	}
	cV = 3
	cW = int32(uint32(aq) >> (uint(cV) % 32))
	if base.B2i32(cW-int32(uint32(bd)>>(uint(cV)%32)) != 0)&base.B2i32(cU != 1) != 0 {
		goto a
	}
	X = cW
	goto bB
bJ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ak)<<1) {
		goto a
	}
	cZ = bi & 3
	if base.F64_ge(ak, float64(0)) == 0 {
		goto bK
	}
	if 1 < uint32(cZ) {
		goto a
	}
	if base.F64_lt(ak, float64(1.073741824e+09)) != 0 {
		goto a
	}
bL:
	s = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if s == 0 {
		goto u
	}
	f3 = m.G23
	if s == f3 {
		goto aq
	}
	f4 = m.G24
	if s == f4 {
		goto aq
	}
	f5 = m.G5
	if s != f5 {
		goto bM
	}
aq:
	f6 = m.G23
	ar = base.B2i32(s == f6)
bN:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		x = ar
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 == 0 {
		bj = s
		bk = ar
		goto P
	}
	x = ar
	goto e
bK:
	if cZ == 0 {
		goto a
	}
	if base.F64_gt(ak, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bL
bM:
	f7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ar = f7
	goto bN
bI:
	gc = m.G10
	if W != gc {
		goto bO
	}
	if d == c {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G10
	if c2 != gd {
		goto bP
	}
	ge = Fn6836(m, d, c)
	a = m.M
	if ge == 0 {
		goto b
	}
	goto a
bO:
	gh = m.G26
	if W != gh {
		goto f
	}
	if d == c {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G26
	if c3 != gi {
		goto bQ
	}
	gj = Fn6838(m, d, c)
	a = m.M
	if gj == 0 {
		goto b
	}
	goto a
bP:
	gf = m.G26
	if c2 != gf {
		goto f
	}
	gg = Fn6837(m, d, c)
	a = m.M
	if gg == 0 {
		goto b
	}
	goto a
bQ:
	gk = m.G10
	if c3 != gk {
		goto f
	}
	gl = Fn6839(m, d, c)
	a = m.M
	c6 = gl
	goto an
bw:
	gr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	as = gr
	goto bx
bk:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto ar
	}
	gw = m.G17
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, c9, gx)
	a = m.M
	if gy != 0 {
		goto bR
	}
	aa = 196
	goto j
ar:
	da = Fn6749(m, bm)
	a = m.M
	if da != 0 {
		u = da
		goto al
	}
	aa = 196
	goto j
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bl:
	gC = m.Env.PyObject_GetAttr(m, u, db)
	a = m.M
	i = gC
	goto bm
bn:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	y = m.Env.PyDict_Copy(m, f)
	a = m.M
	if y == 0 {
		aC = f
		aD = i
		aE = 196
		goto a2
	}
	gD = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[348])))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	if dg == 0 {
		goto bS
	}
	gF = m.G1
	gG = m.Env.Py_EnterRecursiveCall(m, gF+10679)
	a = m.M
	if gG != 0 {
		goto at
	}
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, i, df, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dh != 0 {
		at = dh
		goto au
	}
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH != 0 {
		goto at
	}
	gI = m.G1
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	m.Env.PyErr_SetString(m, gK, gI+42561)
	a = m.M
at:
	O = 0
	P = f
	Q = i
	R = bn
	B = y
	S = 196
	goto q
au:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		l = f
		n = b
		o = at
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		l = f
		n = b
		o = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = f
	n = b
	o = at
	goto d
bS:
	di = m.Env.PyObject_Call(m, i, df, y)
	a = m.M
	if di != 0 {
		at = di
		goto au
	}
	O = 0
	P = f
	Q = i
	R = bn
	B = y
	S = 196
	goto q
bu:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aw
	}
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dp, gO)
	a = m.M
	if gP != 0 {
		goto bT
	}
	aa = 197
	goto j
aw:
	dq = Fn6749(m, bo)
	a = m.M
	if dq != 0 {
		v = dq
		goto N
	}
	aa = 197
	goto j
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
br:
	gT = m.Env.PyObject_GetAttr(m, v, ds)
	a = m.M
	k = gT
	goto bs
bt:
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto ax
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	dx = 197
	dy = 0
	A = m.Env.PyDict_Copy(m, f)
	a = m.M
	if A != 0 {
		goto bp
	}
	dz = dy
	dA = k
	dB = dx
	goto bo
am:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto ay
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		l = f
		n = b
		o = au
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		l = f
		n = b
		o = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = f
	n = b
	o = au
	goto d
bq:
	dG = m.Env.PyObject_Call(m, k, dD, A)
	a = m.M
	if dG == 0 {
		goto M
	}
	au = dG
	goto am
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, E, eK, af, aB, aC, bq, aD, br, aE, bs, aF, bt, aG, bu int32
	var aH, bv, aI, bw, aJ, bx, aK, by, eL, eM, eN, eO, aL, bz, eP, eQ int32
	var aM, bA, bB, eR, ag, bC, aN, bD, eS, bE, eT, bF, aO, bG, eU, bH int32
	var eV, bI, aP, bJ, eW, bK, eX, bL, aQ, bM, eY, bN, eZ, bO, aR, bP int32
	var e0, bQ, e1, bR, aS, bS, e2, bT, e3, bU, aT, e4, ah, e5, e6, e7 int32
	var aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ, aZ, b0, a0, b1, ai, b2 int32
	var b3, a1, b4, e8, b5, e9, a2, b6, fa, fb, a3, b7, b8, fc, aj, b9 int32
	var a4, ca, fd, cb, fe, cc, a5, cd, ff, ce, fg, cf, a6, cg, fh, ch int32
	var fi, ci, a7, cj, fj, ck, fk, cl, a8, cm, fl, cn, fm, co, a9, cp int32
	var fn, cq, fo, cr, d, ak, N, al, am, an, O, cs, ct, h, cu, cv int32
	var fp, fq, cw, F, fr, cx, cy, cz, fs, ft, fu, ao, ba, ap, cA, cB int32
	var cC, cD, cE, fv, aq, fw, o, cF, cG, fx, fy, fz, cH, cI, cJ, fA int32
	var fB, fC, cK, p, fD, cL, fE, cM, fF, fG, q, bb, cN, cO, fH, fI int32
	var bc, bd, cP, cQ, cR, cS, P, cT, G, cU, l, cV, cW, cX, cY, cZ int32
	var c0, c1, fJ, be, fK, Q, c2, c3, fL, fM, fN, c4, r, fO, c5, fP int32
	var c6, fQ, fR, n, c7, c8, c9, fS, bf, fT, R, da, db, fU, fV, fW int32
	var dc, s, fX, dd, fY, de, fZ, f0, t, bg, df, dg, dh, f1, f2, bh int32
	var bi, di, dj, dk, dl, H, dm, dn, S, do, I, dp, dq, dr, ds, f3 int32
	var f4, bj, bk, dt, du, dv, dw, dx, x, J, dy, f5, y, dz, z, dA int32
	var dB, dC, dD, dE, dF, dG, dH, f6, dI, f7, dJ, f8, f9, dK, dL, dM int32
	var dN, bl, T, U, V, W, X, K, dO, dP, u, ga, dQ, gb, dR, gc int32
	var gd, v, dS, dT, dU, ge, gf, bm, bn, dV, dW, dX, dY, dZ, Y, L int32
	var d0, d1, A, d2, d3, d4, d5, gg, d6, gh, d7, gi, gj, d8, d9, ea int32
	var eb, ec, e, gk, ed, gl, ee, gm, gn, ef, gp, eg, gq, eh, gr, gs int32
	var gt, gu, ei, c, w, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, ej, gU int32
	var ek, gV, gW, el, em, en, eo, ep, eq, ar, as, at, au, av, er, es int32
	var Z, aa, ab, ac, aw, ax, ay, az, et, eu, B, C, D, ev, ew, i int32
	var j, k, ex, ey, ez, eA, eB, f, g, eC, ad, bo, eD, eE, bp, aA int32
	var eF, eG, eH, eI int32
	var ae, gX, gY, gZ, g0, g1 int64
	_, _, _ = e7, fr, fu
	eJ = m.G0
	b = eJ - 160
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	E = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	gX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g1
	if l3 == 0 {
		goto q
	}
	af = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < af {
		ao = af
		goto e
	}
	if aB == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 78734
	fr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	cx = F + 4913
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto an
	}
	cy = 9
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto ap
	}
	cz = F + 21592
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fs = m.G15
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, F+102398, b)
	a = m.M
	ao = 0
e:
	ba = ao
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(b+112+ba)))
	if ap == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
f:
	cC = ba + 4
	if cC != 40 {
		ba = cC
		goto ar
	}
	cD = m.G1
	Fn9284(m, cD+77546, 767, cD+2460)
	a = m.M
	eI = 0
as:
	m.G0 = b + 160
	return eI
g:
	eD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eD {
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE
	if eE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	bp = 0
at:
	aA = *(*int32)(unsafe.Add(a, uint32(b+112+bp)))
	if aA == 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		goto h
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eG
	if eG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	eH = bp + 4
	if eH != 40 {
		bp = eH
		goto at
	}
	eI = bo
	goto as
a:
	eC = m.G1
	Fn9284(m, eC+77546, g, eC+2460)
	a = m.M
	ad = f
	bo = cv
	goto g
au:
	cE = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[360])))
	aq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[361])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, fv, aq, fw)
	a = m.M
	if cw != 1 {
		goto av
	}
	if o == 0 {
		goto aw
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		u = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cF + 1
	u = o
B:
	ga = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[364])))
	gb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dR == 0 {
		goto ax
	}
	gc = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, u, dQ)
	a = m.M
	v = gc
ay:
	if v != 0 {
		goto az
	}
	dS = 0
	ar = d
	as = dS
	at = dS
	au = u
	av = 771
aA:
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		Z = ar
		aa = as
		ab = at
		ac = av
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		Z = ar
		aa = as
		ab = at
		ac = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Z = ar
	aa = as
	ab = at
	ac = av
i:
	if ab == 0 {
		B = Z
		C = aa
		D = ac
		goto j
	}
	aw = Z
	ax = aa
	ay = ab
	az = ac
aB:
	et = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < et {
		B = aw
		C = ax
		D = az
		goto j
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eu
	if eu != 0 {
		B = aw
		C = ax
		D = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	B = aw
	C = ax
	D = az
j:
	if C == 0 {
		f = B
		g = D
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		f = B
		g = D
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		f = B
		g = D
		goto a
	}
	ez = B
	eA = C
	eB = D
aC:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	f = ez
	g = eB
	goto a
d:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
aD:
	cv = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[359])))
	cw = m.Env.PySequence_Contains(m, cs, fq)
	a = m.M
	if cv <= cw {
		goto au
	}
	f = d
	g = 770
	goto a
q:
	switch l2 + -1 {
	case 0:
		b3 = 0
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto aE
	default:
		goto ak
	}
r:
	eL = m.G1
	eM = Fn9409(m, l3, l1+l2<<2, b+64, b+112, l2, aB, eL+78734)
	a = m.M
	if eM < 0 {
		ao = af
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eN != 0 {
		goto aF
	}
	eO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[356])))
	bz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
aF:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eP != 0 {
		goto aH
	}
	eQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[357])))
	bA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		aN = bB
		goto aJ
	}
	eR = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[358])))
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bC + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	aN = ag
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD != 0 {
		aO = bD
		goto aL
	}
	eS = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bE {
		goto aM
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = bE + 1
aM:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	aO = bF
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bG != 0 {
		aP = bG
		goto aN
	}
	eU = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < bH {
		goto aO
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = bH + 1
aO:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	aP = bI
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bJ != 0 {
		aQ = bJ
		goto aP
	}
	eW = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bK {
		goto aQ
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = bK + 1
aQ:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	aQ = bL
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bM != 0 {
		aR = bM
		goto aR
	}
	eY = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < bN {
		goto aS
	}
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bN + 1
aS:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	aR = bO
aR:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP != 0 {
		aS = bP
		goto aT
	}
	e0 = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bQ {
		goto aU
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bQ + 1
aU:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	aS = bR
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bS != 0 {
		aT = bS
		goto aV
	}
	e2 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bT {
		goto aW
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = bT + 1
aW:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	aT = bU
aV:
	if l2 != 0 {
		d = aO
		ak = aN
		N = aP
		al = aQ
		am = aR
		an = aS
		O = aT
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e4 != 0 {
		d = aO
		ak = aN
		N = aP
		al = aQ
		am = aR
		an = aS
		O = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 102944
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ah+102398, b+32)
	a = m.M
	ao = af
	goto e
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	goto r
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	goto s
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bw + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	goto t
v:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bv + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	goto u
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bs + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	goto x
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < br {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = br + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	goto y
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	goto z
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b4 {
		b5 = b3
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b4 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b5 = e8
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	if b5 != 0 {
		goto a7
	}
	e9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[356])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b6 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
a7:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fa != 0 {
		goto a9
	}
	fb = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[357])))
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b8 != 0 {
		a4 = b8
		goto bb
	}
	fc = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[358])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	a4 = aj
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ca != 0 {
		a5 = ca
		goto bd
	}
	fd = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < cb {
		goto be
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = cb + 1
be:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	a5 = cc
bd:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		a6 = cd
		goto bf
	}
	ff = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ce {
		goto bg
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = ce + 1
bg:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	a6 = cf
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg != 0 {
		a7 = cg
		goto bh
	}
	fh = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < ch {
		goto bi
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = ch + 1
bi:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	a7 = ci
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cj != 0 {
		a8 = cj
		goto bj
	}
	fj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ck {
		goto bk
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = ck + 1
bk:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	a8 = cl
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cm != 0 {
		a9 = cm
		goto bl
	}
	fl = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < cn {
		goto bm
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = cn + 1
bm:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	a9 = co
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cp != 0 {
		d = a5
		ak = a4
		N = a6
		al = a7
		am = a8
		an = a9
		O = cp
		goto d
	}
	fn = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < cq {
		goto bn
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = cq + 1
bn:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	d = a5
	ak = a4
	N = a6
	al = a7
	am = a8
	an = a9
	O = cr
	goto d
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	b3 = ai
	goto C
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b1 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	goto D
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b0 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	goto E
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bZ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bZ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	goto F
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bY + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	goto G
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	goto H
J:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	goto I
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bV {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	goto J
al:
	cx = F + 5666
	goto am
an:
	cy = 1
	goto ao
ap:
	cz = F + 102944
	goto aq
b:
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ex {
		f = i
		g = k
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	if ey != 0 {
		f = i
		g = k
		goto a
	}
	ez = i
	eA = j
	eB = k
	goto aC
c:
	gk = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[365])))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gl)+76))
	if ee == 0 {
		goto bw
	}
	gm = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, h, ed, ct)
	a = m.M
	ef = gm
bx:
	if 0 <= ef {
		goto by
	}
	f = e
	g = 777
	goto a
K:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	e = eb
	goto c
av:
	if o == 0 {
		goto bz
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		p = o
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cI + 1
	p = o
L:
	fD = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[362])))
	fE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cM == 0 {
		goto bA
	}
	fF = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, p, cL)
	a = m.M
	q = fF
bB:
	if q != 0 {
		goto bC
	}
	bb = 0
	T = d
	U = bb
	V = bb
	W = bb
	X = 773
	K = p
k:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if W == 0 {
		Z = T
		aa = U
		ab = V
		ac = X
		goto i
	}
	ar = T
	as = U
	at = V
	au = W
	av = X
	goto aA
aw:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto N
	}
	fx = m.G17
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cG, fy)
	a = m.M
	if fz != 0 {
		goto bD
	}
	f = d
	g = 771
	goto a
N:
	cH = Fn9297(m, aq)
	a = m.M
	if cH != 0 {
		u = cH
		goto B
	}
	f = d
	g = 771
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bz:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto O
	}
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cJ, fB)
	a = m.M
	if fC != 0 {
		goto bE
	}
	f = d
	g = 773
	goto a
O:
	cK = Fn9297(m, aq)
	a = m.M
	if cK != 0 {
		p = cK
		goto L
	}
	f = d
	g = 773
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bA:
	fG = m.Env.PyObject_GetAttr(m, p, cL)
	a = m.M
	q = fG
	goto bB
l:
	f = l
	g = 774
	goto a
bC:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fI = m.G28
	if fH == fI {
		goto bF
	}
	P = q
	cT = b + 68
	G = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	l = Fn9278(m, P, cT, cU)
	a = m.M
	if G == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	if l != 0 {
		goto bH
	}
	f = d
	g = 773
	goto a
bF:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	P = bc
	cT = b + 64
	G = bd
	cU = 2
	goto bG
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	c1 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[360])))
	be = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[361])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, be, fK)
	a = m.M
	if Q == 0 {
		goto bK
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		r = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2 + 1
	r = Q
T:
	fO = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[363])))
	fP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c6 == 0 {
		goto bL
	}
	fQ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, r, c5)
	a = m.M
	n = fQ
bM:
	if n != 0 {
		goto bN
	}
	aw = l
	ax = 0
	ay = r
	az = 774
	goto aB
bK:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bO
	}
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, c3, fM)
	a = m.M
	if fN == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c4 = Fn9297(m, be)
	a = m.M
	if c4 == 0 {
		goto l
	}
	r = c4
	goto T
bL:
	fR = m.Env.PyObject_GetAttr(m, r, c5)
	a = m.M
	n = fR
	goto bM
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	c9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[360])))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[361])))
	fT = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bf, fT)
	a = m.M
	if R == 0 {
		goto bP
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		s = R
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = da + 1
	s = R
V:
	fX = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[364])))
	fY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if de == 0 {
		goto bQ
	}
	fZ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, s, dd)
	a = m.M
	t = fZ
bR:
	bg = 774
	if t != 0 {
		goto bS
	}
	df = 0
	T = l
	U = s
	V = df
	W = df
	X = bg
	K = n
	goto k
W:
	bl = 0
	T = l
	U = bl
	V = bl
	W = bl
	X = dN
	K = n
	goto k
X:
	dN = 774
	goto W
bP:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bT
	}
	fU = m.G17
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, db, fV)
	a = m.M
	if fW == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dc = Fn9297(m, bf)
	a = m.M
	if dc == 0 {
		goto X
	}
	s = dc
	goto V
bQ:
	f0 = m.Env.PyObject_GetAttr(m, s, dd)
	a = m.M
	t = f0
	goto bR
bS:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G28
	if f1 == f2 {
		goto bU
	}
	H = 0
	dm = b + 68
	dn = -2147483648
	S = t
bV:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = Fn9278(m, S, dm, dn)
	a = m.M
	if H == do {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if I == 0 {
		dN = bg
		goto W
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f4 = m.G28
	if f3 == f4 {
		goto bW
	}
	dx = b + 64 | 4
	x = 0
	J = n
	dy = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	f5 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[366])))
	if y == 0 {
		goto bY
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dz + 1
bZ:
	z = m.Env.PyObject_Vectorcall(m, J, dx, dy, y)
	a = m.M
	if x == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dC {
		goto aa
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dD
	if dD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ab
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		goto ac
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if z == 0 {
		goto l
	}
	f6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[367])))
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if dJ == 0 {
		goto b0
	}
	f8 = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, h, dI, z)
	a = m.M
	dK = f8
b1:
	if 0 <= dK {
		goto b2
	}
	i = l
	j = z
	k = 774
	goto b
bU:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < di {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = di + 1
b3:
	dj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dj + 1
b4:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto ad
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	H = bi
	dm = b + 64
	dn = 1
	S = bh
	goto bV
bW:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dt {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dt + 1
b5:
	du = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < du {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = du + 1
b6:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	dx = b + 64
	x = bk
	J = bj
	dy = 2
	goto bX
bY:
	T = l
	U = 0
	V = I
	W = x
	X = bg
	K = J
	goto k
b0:
	f9 = m.Env.PyObject_SetAttr(m, h, dI, z)
	a = m.M
	dK = f9
	goto b1
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(dL <= 1073741823) {
		e = l
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		e = l
		goto c
	}
	eb = l
	ec = z
	goto K
ax:
	gd = m.Env.PyObject_GetAttr(m, u, dQ)
	a = m.M
	v = gd
	goto ay
az:
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	ge = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gf = m.G28
	if ge == gf {
		goto b7
	}
	dZ = b + 68
	Y = v
	L = 0
	d0 = -2147483648
b8:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	A = Fn9278(m, Y, dZ, d0)
	a = m.M
	if L == d1 {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if A != 0 {
		goto b9
	}
	f = d
	g = 771
	goto a
b7:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dV + 1
ca:
	dW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dW + 1
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	dZ = b + 64
	Y = bm
	L = bn
	d0 = 1
	goto b8
b9:
	gg = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[367])))
	gh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	if d7 == 0 {
		goto cc
	}
	gi = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, h, d6, A)
	a = m.M
	d8 = gi
cd:
	if 0 <= d8 {
		goto ce
	}
	i = d
	j = A
	k = 771
	goto b
cc:
	gj = m.Env.PyObject_SetAttr(m, h, d6, A)
	a = m.M
	d8 = gj
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		e = d
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		e = d
		goto c
	}
	eb = d
	ec = A
	goto K
bw:
	gn = m.Env.PyObject_SetAttr(m, h, ed, ct)
	a = m.M
	ef = gn
	goto bx
by:
	gp = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[368])))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if eh == 0 {
		goto cf
	}
	gr = m.G24
	gs = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, h, eg, gr)
	a = m.M
	ei = gs
cg:
	if 0 <= ei {
		goto ch
	}
	f = e
	g = 778
	goto a
cf:
	gt = m.G24
	gu = m.Env.PyObject_SetAttr(m, h, eg, gt)
	a = m.M
	ei = gu
	goto cg
ch:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = e
		g = 779
		goto a
	}
	w = 779
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[369])))
	gx = m.Env.PyDict_SetItem(m, c, gw, cs)
	a = m.M
	if gx < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[370])))
	gA = m.Env.PyDict_SetItem(m, c, gz, ak)
	a = m.M
	if gA < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[371])))
	gD = m.Env.PyDict_SetItem(m, c, gC, al)
	a = m.M
	if gD < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[372])))
	gG = m.Env.PyDict_SetItem(m, c, gF, am)
	a = m.M
	if gG < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[373])))
	gJ = m.Env.PyDict_SetItem(m, c, gI, e)
	a = m.M
	if gJ < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[374])))
	gM = m.Env.PyDict_SetItem(m, c, gL, N)
	a = m.M
	if gM < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[375])))
	gP = m.Env.PyDict_SetItem(m, c, gO, an)
	a = m.M
	if gP < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[376])))
	gS = m.Env.PyDict_SetItem(m, c, gR, O)
	a = m.M
	if gS < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gT = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[377])))
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(gU)+76))
	if ek == 0 {
		goto ci
	}
	gV = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, h, ej, c)
	a = m.M
	el = gV
cj:
	if el < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		ad = e
		bo = eo
		goto g
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	ad = e
	bo = eq
	goto g
ci:
	gW = m.Env.PyObject_SetAttr(m, h, ej, c)
	a = m.M
	el = gW
	goto cj
}
func Fn10539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fE, b, fF, a6, a7, b1, a8, fG, fH, w, aG, fI, fJ, fK, aH int32
	var b2, s, b3, b4, fL, fM, C, b5, b6, b7, aI, fN, fO, fP, b8, b9 int32
	var ca, j, R, cb, cc, cd, ce, fQ, fR, cf, g, cg, ch, a9, ci, fS int32
	var fT, cj, ck, aJ, cl, fU, ba, aK, cm, fV, cn, bb, co, cp, S, fW int32
	var fX, fY, fZ, bc, cq, cr, cs, f0, f1, f2, aL, ct, aM, cu, bd, cv int32
	var cw, cx, be, cy, T, U, V, cz, cA, k, cB, cC, f3, f4, aN, D int32
	var cD, f5, E, f6, W, cE, f7, f8, cF, cG, cH, cI, cJ, cK, cL, h int32
	var f, i, f9, ga, gb, gc, cM, cN, cO, gd, ge, gf, gg, cP, cQ, cR int32
	var cS, gh, gi, cT, d, cU, cV, cW, gj, gk, cX, cY, aO, cZ, gl, bf int32
	var aP, c0, gm, c1, bg, c2, c3, X, gn, gp, gq, gr, bh, c4, c5, c6 int32
	var gs, gt, gu, aQ, c7, aR, c8, bi, c9, da, db, dc, bj, Y, Z, aa int32
	var dd, de, l, df, dg, gv, gw, aS, F, dh, gx, G, gy, ab, gz, gA int32
	var di, dj, dk, dl, dm, dn, bk, bl, bm, do, dp, gB, gC, gD, gE, gF int32
	var dq, bn, gG, gH, dr, gI, gJ, ac, aT, ds, dt, du, aU, dv, dw, gK int32
	var gL, dx, e, dy, dz, dA, gM, gN, dB, dC, aV, dD, gO, bo, aW, dE int32
	var gP, dF, bp, dG, dH, ad, gQ, gR, gS, gT, bq, dI, dJ, dK, gU, gV int32
	var gW, aX, dL, aY, dM, br, dN, bs, dO, dP, dQ, ae, af, ag, dR, dS int32
	var n, dT, dU, gX, gY, aZ, H, dV, gZ, I, g0, ah, g1, g2, dW, dX int32
	var dY, dZ, d0, d1, c, o, p, g3, g4, g5, g6, d2, d3, d4, d5, g7 int32
	var g8, q, d6, d7, g9, ha, hb, hc, d8, d9, ea, eb, ec, hd, he, ed int32
	var hf, hg, ai, bt, ee, ef, eg, t, x, y, eh, hh, bu, hi, aj, ei int32
	var ej, hj, hk, hl, ek, r, hm, hn, bv, bw, el, em, en, eo, ak, J int32
	var ep, eq, a0, er, es, et, eu, ev, ew, ex, ey, ez, eA, bx, by, bz int32
	var eB, eC, ho, hp, hq, hr, hs, K, L, N, eD, eE, eF, eG, eH, eI int32
	var z, A, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, al, am, an int32
	var ao, bA, bB, bC, bD, bE, bF, bG, eU, bH, bI, bJ, eV, eW, ht, hu int32
	var hv, hw, hx, eX, bK, bL, bM, bN, bO, bP, ap, B, aq, ar, as, at int32
	var au, av, aw, eY, eZ, bQ, a1, O, a2, a3, P, Q, e0, e1, e2, e3 int32
	var e4, e5, e6, u, bR, bS, ax, e7, a4, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, bT, bU, bV, bW, bX, bY, bZ, fn int32
	var fo, ay, az, aA, aB, aC, aD, aE, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, v, a5, fB, fC, fD, aF int32
	var hy int64
	_, _, _, _, _, _, _, _, _, _, _ = fK, fP, fZ, f2, gr, gu, gF, gT, gW, hs, hx
	b0 = 0
	fE = m.G0
	b = fE - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b0
	fF = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hy
	if l3 == b0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto b
	}
	if a6 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI + 67146
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI + 102944
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aI+102398, b+144)
	a = m.M
b:
	fD = m.G1
	Fn10340(m, fD+67133, 527, fD+2409)
	a = m.M
	aF = 0
g:
	m.G0 = b + 208
	return aF
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a5 == 0 {
		aF = v
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fB {
		aF = v
		goto g
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fC
	if fC != 0 {
		aF = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aF = v
	goto g
aA:
	ca = 0
	j = Fn10494(m, C, 2, ca)
	a = m.M
	if j != 0 {
		goto aB
	}
	R = 0
	B = C
	aq = 530
	ar = ca
	as = R
	at = R
	au = R
	av = R
	aw = R
h:
	eY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	bQ = aq
	a1 = ar
	O = av
	a2 = as
	a3 = at
	P = au
	Q = aw
D:
	if Q == 0 {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e2 {
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e3
	if e3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto m
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	e6 = m.G1
	Fn10340(m, e6+67133, bQ, e6+2409)
	a = m.M
	u = 0
	if j != 0 {
		bT = u
		bU = a1
		bV = u
		bW = a2
		bX = a3
		bY = u
		bZ = u
		goto n
	}
	ay = u
	az = a1
	aA = u
	aB = u
	aC = a2
	aD = a3
	aE = u
aC:
	if az == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fp {
		goto o
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fq
	if fq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aD == 0 {
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ft {
		goto q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu
	if fu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fv {
		goto r
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fw
	if fw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if aB == 0 {
		goto s
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fx {
		goto s
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fy
	if fy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	if aE == 0 {
		v = ay
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fz {
		v = ay
		goto e
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA
	if fA != 0 {
		v = ay
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	v = ay
	goto e
aD:
	if w == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 + 1
aE:
	b4 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
	C = m.Env.PyObject_VectorcallMethod(m, fM, b+200, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if C != 0 {
		goto aA
	}
	b7 = m.G1
	Fn10340(m, b7+67133, 530, b7+2409)
	a = m.M
	v = 0
	goto e
A:
	if l2 != 1 {
		goto az
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aH
	s = aH
	goto t
B:
	a8 = 0
	fG = m.G1
	fH = Fn10470(m, l3, l1+l2<<2, b+200, a8, b+196, l2, a6, fG+67146, a8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fH < a8 {
		goto aD
	}
	if l2 != 0 {
		s = w
		goto t
	}
	if w != 0 {
		s = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG + 67146
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG + 102944
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aG+102398, b+176)
	a = m.M
	goto b
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b1 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a7
	goto B
n:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto F
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ay = bY
	az = bU
	aA = bV
	aB = bZ
	aC = bW
	aD = bX
	aE = bT
	goto aC
G:
	bT = fh
	bU = fi
	bV = fj
	bW = fk
	bX = fl
	bY = 0
	bZ = fm
	goto n
H:
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
I:
	fg = m.G1
	Fn10340(m, fg+67133, fc, fg+2409)
	a = m.M
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fd
	goto G
u:
	ax = 0
	e7 = bR
	a4 = g
	e8 = ax
	e9 = ax
	fa = ax
	fb = ax
	fc = bS
	fd = ax
	goto H
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cd + 1
aH:
	ce = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cf = 0
	g = m.Env.PyObject_VectorcallMethod(m, fR, b+200, int32(-2147483646), cf)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if g != 0 {
		goto aI
	}
	a9 = 0
	eJ = 531
	eK = cf
	eL = a9
	eM = a9
	eN = a9
aJ:
	eO = 0
	bA = eO
	bB = eJ
	bC = eK
	bD = eL
	bE = eM
	bF = eN
	bG = eO
L:
	eU = m.G1
	Fn10340(m, eU+67133, bB, eU+2409)
	a = m.M
	fh = bA
	fi = bC
	fj = bD
	fk = bE
	fl = bF
	fm = bG
	goto G
M:
	ap = 0
	if bK == ap {
		bQ = bL
		a1 = bM
		O = ap
		a2 = bN
		a3 = bO
		P = ap
		Q = bP
		goto D
	}
	B = bK
	aq = bL
	ar = bM
	as = bN
	at = bO
	au = ap
	av = ap
	aw = bP
	goto h
v:
	eV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eV {
		goto N
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eW
	if eW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ht = Fn10502(m)
	a = m.M
	if ht != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	hu = m.G1
	hv = m.G35
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, hu+44210, b+128)
	a = m.M
aK:
	eX = 0
	bK = D
	bL = 531
	bM = eX
	bN = eX
	bO = 0
	bP = bJ
	goto M
f:
	bA = al
	bB = am
	bC = i
	bD = an
	bE = h
	bF = f
	bG = ao
	goto L
O:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	al = eP
	am = eQ
	an = eS
	ao = eT
	goto f
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fS = m.G29
	if ci == fS {
		goto aL
	}
	fT = m.G12
	if ci != fT {
		goto aM
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cj != 3 {
		S = cj
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cl {
		ba = ck
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cl + 1
	fU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = fU
aN:
	aK = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		cn = ba
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cn = fV
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	if co <= 1073741823 {
		cw = co
		cx = aK
		be = bb
		cy = aJ
		goto Q
	}
	T = aK
	U = bb
	V = aJ
R:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		h = T
		f = U
		i = V
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA == 0 {
		cI = g
		cJ = T
		cK = U
		cL = V
		goto S
	}
	h = T
	f = U
	i = V
i:
	f9 = m.G23
	if h == f9 {
		goto T
	}
	ga = m.G24
	if h == ga {
		goto T
	}
	gb = m.G5
	if h != gb {
		goto aP
	}
T:
	gc = m.G23
	cO = base.B2i32(h == gc)
aQ:
	if cO == 0 {
		goto aR
	}
	gd = m.G23
	if i == gd {
		goto U
	}
	ge = m.G24
	if i == ge {
		goto U
	}
	gf = m.G5
	if i != gf {
		goto aS
	}
U:
	gg = m.G23
	dq = base.B2i32(i == gg)
aT:
	if dq == 0 {
		goto aU
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bn
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gH
	dr = 535
	gI = m.G35
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	ac = Fn10330(m, gJ, b+204, -2147483647)
	a = m.M
	if ac == bn {
		z = dr
		A = bn
		goto a
	}
	aT = 0
	Fn10373(m, ac, aT, aT, aT)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ds {
		z = dr
		A = aT
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt
	du = 535
	aU = 0
	if dt != 0 {
		z = du
		A = aU
		goto a
	}
	eP = aU
	eQ = du
	eR = ac
	eS = aU
	eT = aU
	goto O
S:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	h = cJ
	f = cK
	i = cL
	goto i
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D != 0 {
		goto aW
	}
	cD = 0
	bH = f3 + 21592
	bI = cD
	bJ = cD
	goto v
W:
	bR = 0
	bS = 531
	goto u
aM:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto aV
	}
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	T = cx
	U = be
	V = cy
	goto R
aX:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ct + 1
aY:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu + 1
aZ:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cv {
		T = aM
		U = bd
		V = aL
		goto R
	}
	cw = cv
	cx = aM
	be = bd
	cy = aL
	goto Q
P:
	if S < 4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	fW = m.G1
	fX = m.G35
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, fW+102482, b+96)
	a = m.M
	goto W
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cp == 3 {
		goto aX
	}
	S = cp
	goto P
a0:
	bc = 0
	cq = 531
	if S < bc {
		bR = bc
		bS = cq
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	cr = m.G1
	if S == 1 {
		goto a1
	}
	cs = 21592
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr + cs
	f0 = m.G35
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, cr+44210, b+112)
	a = m.M
	bR = bc
	bS = cq
	goto u
a1:
	cs = 102944
	goto a2
aW:
	f5 = m.G1
	E = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if E == 0 {
		bH = f5 + 102944
		bI = 1
		bJ = 0
		goto v
	}
	f6 = m.G1
	W = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if W == 0 {
		bH = f6 + 21592
		bI = 2
		bJ = E
		goto v
	}
	cE = 0
	f7 = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn10500(m, f7, 3)
	a = m.M
	if !(cE <= f8) {
		cF = 0
		B = D
		aq = 531
		ar = cE
		as = cF
		at = cF
		au = k
		av = W
		aw = E
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		h = E
		f = W
		i = D
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		h = E
		f = W
		i = D
		goto i
	}
	cI = k
	cJ = E
	cK = W
	cL = D
	goto S
a:
	eJ = z
	eK = i
	eL = A
	eM = h
	eN = f
	goto aJ
aP:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cM <= cN {
		cO = cN
		goto aQ
	}
	z = 532
	A = cM
	goto a
X:
	e7 = eE
	a4 = eF
	e8 = i
	e9 = eG
	fa = h
	fb = f
	fc = eH
	fd = eI
	goto H
c:
	eD = 0
	eE = K
	eF = L
	eG = eD
	eH = N
	eI = eD
	goto X
w:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ho = Fn10502(m)
	a = m.M
	if ho != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	hp = m.G1
	hq = m.G35
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+44210, b+80)
	a = m.M
a3:
	bQ = 536
	a1 = i
	O = H
	a2 = h
	a3 = f
	P = 0
	Q = bz
	goto D
d:
	eh = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[384])))
	bu = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[385])))
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bu, hi)
	a = m.M
	if aj == 0 {
		goto a4
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		r = aj
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei + 1
	r = aj
Z:
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hn = m.G28
	if hm == hn {
		goto a5
	}
	ak = r
	J = 0
	ep = b + 204
	eq = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	a0 = Fn10330(m, ak, ep, eq)
	a = m.M
	if J == 0 {
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < er {
		goto x
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = es
	if es != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	et = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	if a0 == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		eA = ex
		goto a7
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	eA = ez
a7:
	bT = y
	bU = i
	bV = t
	bW = h
	bX = f
	bY = eA
	bZ = x
	goto n
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
a8:
	cS = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cT = 0
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+200, int32(-2147483646), cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if d != 0 {
		goto a9
	}
	z = 541
	A = cT
	goto a
aS:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cP <= cQ {
		dq = cQ
		goto aT
	}
	z = 534
	A = cP
	goto a
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gj = m.G29
	if cW == gj {
		goto ba
	}
	gk = m.G12
	if cW != gk {
		goto bb
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cX != 3 {
		X = cX
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		bf = cY
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cZ + 1
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = gl
bc:
	aP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		c1 = bf
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = gm
bd:
	bg = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if c2 <= 1073741823 {
		da = aO
		db = c2
		dc = aP
		bj = bg
		goto ae
	}
	Y = aO
	Z = aP
	aa = bg
af:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		t = Y
		x = Z
		y = aa
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		dk = Y
		dl = d
		dm = Z
		dn = aa
		goto ag
	}
	t = Y
	x = Z
	y = aa
	goto d
z:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	gB = Fn10502(m)
	a = m.M
	if gB != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	gC = m.G1
	gD = m.G35
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, gC+44210, b+32)
	a = m.M
be:
	bK = F
	bL = 541
	bM = i
	bN = h
	bO = f
	bP = bm
	goto M
ag:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	t = dk
	x = dm
	y = dn
	goto d
bf:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	F = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if F != 0 {
		goto bg
	}
	dh = 0
	bk = gv + 21592
	bl = dh
	bm = dh
	goto z
aj:
	K = 0
	L = d
	N = 541
	goto c
bb:
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l != 0 {
		goto bf
	}
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(bj))) = db + 1
	Y = da
	Z = dc
	aa = bj
	goto af
bh:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c7 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c7 + 1
bi:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c8 + 1
bj:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= c9 {
		Y = aQ
		Z = aR
		aa = bi
		goto af
	}
	da = aQ
	db = c9
	dc = aR
	bj = bi
	goto ae
ad:
	if X < 4 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gn = m.G1
	gp = m.G35
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+102482, b)
	a = m.M
	goto aj
ba:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c3 == 3 {
		goto bh
	}
	X = c3
	goto ad
bk:
	bh = 0
	c4 = 541
	if X < bh {
		K = bh
		L = d
		N = c4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	c5 = m.G1
	if X == 1 {
		goto bl
	}
	c6 = 21592
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5 + c6
	gs = m.G35
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c5+44210, b+16)
	a = m.M
	K = bh
	L = d
	N = c4
	goto c
bl:
	c6 = 102944
	goto bm
bg:
	gx = m.G1
	G = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if G == 0 {
		bk = gx + 102944
		bl = 1
		bm = 0
		goto z
	}
	gy = m.G1
	ab = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab == 0 {
		bk = gy + 21592
		bl = 2
		bm = G
		goto z
	}
	gz = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gA = Fn10500(m, gz, 3)
	a = m.M
	if !(0 <= gA) {
		B = F
		aq = 541
		ar = i
		as = h
		at = f
		au = l
		av = ab
		aw = G
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		t = F
		x = G
		y = ab
		goto d
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		t = F
		x = G
		y = ab
		goto d
	}
	dk = F
	dl = l
	dm = G
	dn = ab
	goto ag
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
bn:
	dw = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	dx = 0
	e = m.Env.PyObject_VectorcallMethod(m, gL, b+200, int32(-2147483646), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if e == 0 {
		z = 536
		A = dx
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gM = m.G29
	if dA == gM {
		goto bo
	}
	gN = m.G12
	if dA != gN {
		goto bp
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB != 3 {
		ad = dB
		goto al
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dD {
		bo = dC
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dD + 1
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = gO
bq:
	aW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		dF = bo
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dE + 1
	gP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dF = gP
br:
	bp = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dG <= 1073741823 {
		bs = bp
		dO = dG
		dP = aV
		dQ = aW
		goto am
	}
	ae = bp
	af = aV
	ag = aW
an:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		c = ae
		o = af
		p = ag
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS == 0 {
		dY = ae
		dZ = e
		d0 = af
		d1 = ag
		goto ao
	}
	c = ae
	o = af
	p = ag
j:
	g3 = m.G23
	if c == g3 {
		goto ap
	}
	g4 = m.G24
	if c == g4 {
		goto ap
	}
	g5 = m.G5
	if c != g5 {
		goto bs
	}
ap:
	g6 = m.G23
	d3 = base.B2i32(c == g6)
bt:
	if d3 == 0 {
		goto aq
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d4 + 1
bu:
	d5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	q = m.Env.PyObject_VectorcallMethod(m, g8, b+200, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	if q == 0 {
		goto as
	}
	g9 = m.G23
	if q == g9 {
		goto at
	}
	ha = m.G24
	if q == ha {
		goto at
	}
	hb = m.G5
	if q != hb {
		goto bv
	}
at:
	hc = m.G23
	d9 = base.B2i32(q == hc)
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if d9 != 0 {
		goto aq
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = he
	ed = 539
	hf = m.G35
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ai = Fn10330(m, hg, b+204, -2147483647)
	a = m.M
	if ai == ec {
		al = c
		am = ed
		an = o
		ao = p
		goto f
	}
	bt = 0
	Fn10373(m, ai, bt, bt, bt)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		al = c
		am = ed
		an = o
		ao = p
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	eg = 539
	if ef == 0 {
		eP = c
		eQ = eg
		eR = ai
		eS = o
		eT = p
		goto O
	}
	al = c
	am = eg
	an = o
	ao = p
	goto f
ao:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	c = dY
	o = d0
	p = d1
	goto j
bx:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	H = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if H != 0 {
		goto by
	}
	dV = 0
	bx = gX + 21592
	by = dV
	bz = dV
	goto w
aw:
	K = 0
	L = e
	N = 536
	goto c
bp:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bx
	}
	goto aw
am:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dO + 1
	ae = bs
	af = dP
	ag = dQ
	goto an
bz:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dL + 1
bA:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dM + 1
bB:
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= dN {
		ae = br
		af = aX
		ag = aY
		goto an
	}
	bs = br
	dO = dN
	dP = aX
	dQ = aY
	goto am
al:
	if ad < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	gQ = m.G1
	gR = m.G35
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, gQ+102482, b+48)
	a = m.M
	goto aw
bo:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH == 3 {
		goto bz
	}
	ad = dH
	goto al
bC:
	bq = 0
	dI = 536
	if ad < bq {
		K = bq
		L = e
		N = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dJ = m.G1
	if ad == 1 {
		goto bD
	}
	dK = 21592
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ + dK
	gU = m.G35
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dJ+44210, b+64)
	a = m.M
	K = bq
	L = e
	N = dI
	goto c
bD:
	dK = 102944
	goto bE
by:
	gZ = m.G1
	I = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if I == 0 {
		bx = gZ + 102944
		by = 1
		bz = 0
		goto w
	}
	g0 = m.G1
	ah = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ah == 0 {
		bx = g0 + 21592
		by = 2
		bz = I
		goto w
	}
	g1 = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	g2 = Fn10500(m, g1, 3)
	a = m.M
	if !(0 <= g2) {
		B = ah
		aq = 536
		ar = i
		as = h
		at = f
		au = n
		av = H
		aw = I
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		c = ah
		o = H
		p = I
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		c = ah
		o = H
		p = I
		goto j
	}
	dY = ah
	dZ = n
	d0 = H
	d1 = I
	goto ao
aq:
	t = o
	x = p
	y = c
	goto d
as:
	al = c
	am = 538
	an = o
	ao = p
	goto f
bs:
	d2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d2 < 0 {
		goto as
	}
	d3 = d2
	goto bt
bv:
	d8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= d8 {
		d9 = d8
		goto bw
	}
	eE = c
	eF = q
	eG = o
	eH = 538
	eI = p
	goto X
y:
	bA = y
	bB = 542
	bC = i
	bD = t
	bE = h
	bF = f
	bG = x
	goto L
a4:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bF
	}
	hj = m.G17
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ej, hk)
	a = m.M
	if hl == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	ek = Fn10347(m, bu)
	a = m.M
	if ek == 0 {
		goto y
	}
	r = ek
	goto Z
a5:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < el {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = el + 1
bG:
	em = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < em {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = em + 1
bH:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	ak = bv
	J = bw
	ep = b + 200
	eq = 2
	goto a6
}
func Fn11529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eA, b, bb, eB, aI, aJ, bc, aK, bd, eC, eD, be, eE, bf, eF, bg int32
	var aL, eG, al, eH, eI, eJ, am, bh, bi, an, bj, aM, aN, bk, eK, bl int32
	var eL, bm, w, bn, ao, eM, aO, eN, R, bo, D, eO, bp, bq, br, eP int32
	var eQ, eR, ap, bs, bt, bu, bv, eS, eT, eU, bw, x, bx, by, bz, eV int32
	var bA, eW, aq, eX, g, bB, bC, eY, eZ, e0, bD, bE, bF, e1, e2, e3 int32
	var bG, bH, e4, aP, e5, S, bI, bJ, e6, e7, e8, bK, y, bL, bM, bN int32
	var e9, bO, fa, ar, fb, h, bP, bQ, fc, fd, fe, bR, bS, bT, ff, fg int32
	var fh, bU, bV, fi, aQ, fj, T, bW, bX, fk, fl, fm, bY, z, bZ, b0 int32
	var b1, fn, b2, fo, aR, fp, U, b3, b4, fq, fr, fs, b5, ft, aS, fu int32
	var V, b6, b7, fv, fw, fx, b8, A, b9, ca, cb, cc, fy, aT, fz, W int32
	var cd, ce, fA, fB, fC, cf, cg, ch, ci, i, fD, cj, fE, ck, fF, fG int32
	var j, cl, cm, fH, fI, aU, aV, cn, co, cp, cq, B, cr, E, cs, fJ int32
	var C, ct, cu, cv, cw, cx, cy, cz, cA, k, fK, fL, aW, aX, cB, cC int32
	var cD, cE, F, cF, X, cG, cH, cI, cJ, cK, cL, cM, l, fM, cN, fN int32
	var cO, fO, fP, n, cP, cQ, fQ, fR, aY, aZ, cR, cS, cT, cU, G, cV int32
	var Y, cW, cX, cY, cZ, c0, c1, c2, o, fS, c3, fT, c4, fU, fV, p int32
	var as, at, c5, c6, c7, c8, fW, fX, a0, a1, c9, da, db, dc, Z, dd int32
	var H, de, df, dg, dh, di, dj, q, fY, dk, fZ, dl, f0, f1, d, dm int32
	var dn, do, f2, a2, f3, aa, dp, dq, f4, f5, f6, dr, r, f7, ds, f8 int32
	var dt, f9, ga, s, au, du, dv, dw, gb, a3, gc, ab, dx, dy, gd, ge int32
	var gf, dz, t, gg, dA, gh, dB, gi, gj, I, dC, dD, gk, gl, a4, a5 int32
	var dE, dF, dG, dH, dI, ac, J, dJ, gm, gn, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, ad, ae, af, av, aw, ag, ax, dT, dU, dV, u, gp, dW int32
	var gq, dX, gr, gs, f, dY, dZ, d0, d1, d2, gt, a6, gu, ah, d3, d4 int32
	var gv, gw, gx, d5, v, gy, d6, gz, d7, gA, gB, K, d8, d9, gC, gD int32
	var a7, a8, ea, eb, ec, ed, L, ee, ai, ef, gE, gF, eg, eh, ei, ej int32
	var ek, el, em, aj, ay, az, aA, en, eo, aB, aC, aD, ep, eq, N, O int32
	var aE, aF, er, es, P, Q, et, eu, a9, ba, c, ev, e, aG, ew, ex int32
	var aH, ey, ez, ak int32
	var gG int64
	_, _, _ = eJ, eO, eR
	eA = m.G0
	b = eA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gG = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	if l3 == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto h
	}
	if aI == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 29840
	eO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bp = D + 4913
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 1 {
		goto aF
	}
	bq = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	if l2 < 1 {
		goto aH
	}
	br = D + 21592
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, D+102398, b)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
i:
	bu = m.G1
	Fn11252(m, bu+29832, 863, bu+2891)
	a = m.M
	ak = 0
e:
	m.G0 = b + 80
	return ak
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ak = e
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ey {
		ak = e
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ez
	if ez != 0 {
		ak = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ak = e
	goto e
a:
	ev = m.G1
	Fn11252(m, ev+29832, c, ev+2891)
	a = m.M
	e = 0
	goto b
k:
	bx = Fn11426(m, ao, x)
	a = m.M
	if 0 <= bx {
		goto aJ
	}
	P = x
	Q = 864
l:
	et = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < et {
		c = Q
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eu
	if eu != 0 {
		c = Q
		goto a
	}
	a9 = P
	ba = Q
y:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	c = ba
	goto a
aK:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto z
	}
	eS = m.G17
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bv, eT)
	a = m.M
	if eU != 0 {
		goto aL
	}
	c = 864
	goto a
f:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[391])))
	aO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[392])))
	eN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aO, eN)
	a = m.M
	if R == 0 {
		goto aK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		x = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	x = R
	goto k
v:
	switch l2 + -1 {
	case 0:
		aM = 0
		goto A
	case 1:
		goto aM
	default:
		goto aC
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
w:
	eC = m.G1
	eD = Fn11405(m, l3, l1+l2<<2, b+64, b+56, l2, aI, eC+29840)
	a = m.M
	if eD < 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be != 0 {
		aL = be
		goto aN
	}
	eE = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bf {
		goto aO
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bf + 1
aO:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	aL = bg
aN:
	if l2 != 0 {
		w = aL
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eG != 0 {
		w = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 29840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 102944
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, al+102398, b+32)
	a = m.M
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bd + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	goto w
aB:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto x
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	if aM != 0 {
		w = aM
		goto f
	}
	eK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < bl {
		goto aS
	}
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(eL))) = bl + 1
aS:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	w = bm
	goto f
aM:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bj + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	aM = an
	goto A
aD:
	bp = D + 5666
	goto aE
aF:
	bq = 1
	goto aG
aH:
	br = D + 102944
	goto aI
z:
	bw = Fn11271(m, aO)
	a = m.M
	if bw != 0 {
		x = bw
		goto k
	}
	c = 864
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bx == 0 {
		goto aU
	}
	eV = m.G5
	bA = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[391])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[399])))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aq, eX)
	a = m.M
	if w == eV {
		goto aV
	}
	if g == 0 {
		goto aW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		u = g
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
	u = g
C:
	gp = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[400])))
	gq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dX == 0 {
		goto aX
	}
	gr = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, u, dW)
	a = m.M
	f = gr
aY:
	dY = 866
	if f != 0 {
		goto aZ
	}
	dZ = 0
	aj = u
	ay = dZ
	az = dZ
	aA = dY
D:
	en = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if az == 0 {
		N = ay
		O = aA
		goto g
	}
	aB = ay
	aC = az
	aD = aA
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ep {
		N = aB
		O = aD
		goto g
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eq
	if eq != 0 {
		N = aB
		O = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	N = aB
	O = aD
g:
	if N == 0 {
		c = O
		goto a
	}
	aE = N
	aF = O
a1:
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		c = aF
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = es
	if es != 0 {
		c = aF
		goto a
	}
	a9 = aE
	ba = aF
	goto y
F:
	aB = 0
	aC = f
	aD = 866
	goto a0
m:
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	dV = 0
	if av == dV {
		N = aw
		O = ax
		goto g
	}
	aj = av
	ay = aw
	az = dV
	aA = ax
	goto D
c:
	av = ad
	aw = 0
	ag = ae
	ax = af
	goto m
n:
	fY = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[400])))
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if dl == 0 {
		goto a2
	}
	f0 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, q, dk)
	a = m.M
	d = f0
a3:
	if d != 0 {
		goto a4
	}
	aE = q
	aF = 867
	goto a1
aU:
	bH = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[391])))
	aP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[393])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aP, e5)
	a = m.M
	if S == 0 {
		goto a5
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		y = S
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	y = S
H:
	bL = Fn11426(m, ao, y)
	a = m.M
	if 0 <= bL {
		goto a6
	}
	P = y
	Q = 868
	goto l
aV:
	if g == 0 {
		goto a7
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		q = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
	q = g
	goto n
aW:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto I
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, bC, eZ)
	a = m.M
	if e0 != 0 {
		goto a8
	}
	c = 866
	goto a
I:
	bD = Fn11271(m, aq)
	a = m.M
	if bD != 0 {
		u = bD
		goto C
	}
	c = 866
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
a7:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto J
	}
	e1 = m.G17
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, bF, e2)
	a = m.M
	if e3 != 0 {
		goto a9
	}
	c = 867
	goto a
J:
	bG = Fn11271(m, aq)
	a = m.M
	if bG != 0 {
		q = bG
		goto n
	}
	c = 867
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
a5:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto K
	}
	e6 = m.G17
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e7)
	a = m.M
	if e8 != 0 {
		goto ba
	}
	c = 868
	goto a
K:
	bK = Fn11271(m, aP)
	a = m.M
	if bK != 0 {
		y = bK
		goto H
	}
	c = 868
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if bL == 0 {
		goto bb
	}
	e9 = m.G5
	bO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[391])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[401])))
	fb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, fa, ar, fb)
	a = m.M
	if w == e9 {
		goto bc
	}
	if h == 0 {
		goto bd
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		o = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
	o = h
M:
	fS = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[402])))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if c4 == 0 {
		goto be
	}
	fU = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	p = fU
bf:
	if p != 0 {
		goto bg
	}
	as = o
	at = 870
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		c = at
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 == 0 {
		a9 = as
		ba = at
		goto y
	}
	c = at
	goto a
bg:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fX = m.G28
	if fW == fX {
		goto bi
	}
	Z = p
	dd = b + 68
	H = 0
	de = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	df = Fn11261(m, Z, dd, de)
	a = m.M
	if H == 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto o
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto O
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if df != 0 {
		e = df
		goto b
	}
	c = 870
	goto a
p:
	fM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[402])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cO == 0 {
		goto bk
	}
	fO = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, l, cN)
	a = m.M
	n = fO
bl:
	if n != 0 {
		goto bm
	}
	ad = 0
	ae = l
	af = 871
	goto c
bb:
	bV = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[391])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[394])))
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aQ, fj)
	a = m.M
	if T == 0 {
		goto bn
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		z = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
	z = T
P:
	bZ = Fn11426(m, ao, z)
	a = m.M
	if 0 <= bZ {
		goto bo
	}
	P = z
	Q = 873
	goto l
bc:
	if h == 0 {
		goto bp
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		l = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
	l = h
	goto p
bd:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto Q
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bQ, fd)
	a = m.M
	if fe != 0 {
		goto bq
	}
	c = 870
	goto a
Q:
	bR = Fn11271(m, ar)
	a = m.M
	if bR != 0 {
		o = bR
		goto M
	}
	c = 870
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bp:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto R
	}
	ff = m.G17
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, bT, fg)
	a = m.M
	if fh != 0 {
		goto br
	}
	c = 871
	goto a
R:
	bU = Fn11271(m, ar)
	a = m.M
	if bU != 0 {
		l = bU
		goto p
	}
	c = 871
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bn:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto S
	}
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, bX, fl)
	a = m.M
	if fm != 0 {
		goto bs
	}
	c = 873
	goto a
S:
	bY = Fn11271(m, aQ)
	a = m.M
	if bY != 0 {
		z = bY
		goto P
	}
	c = 873
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	fn = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[391])))
	if bZ == 0 {
		goto bt
	}
	fo = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[403])))
	fp = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aR, fp)
	a = m.M
	if U == 0 {
		goto bu
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		k = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b3 + 1
	k = U
U:
	fK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fL = m.G28
	if fK == fL {
		goto bv
	}
	F = 0
	cF = b + 68
	X = k
	cG = -2147483648
bw:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cI = Fn11261(m, X, cF, cG)
	a = m.M
	if F == cH {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if cI != 0 {
		e = cI
		goto b
	}
	c = 874
	goto a
bt:
	ft = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[395])))
	fu = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aS, fu)
	a = m.M
	if V == 0 {
		goto bx
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		A = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b6 + 1
	A = V
W:
	b9 = Fn11426(m, ao, A)
	a = m.M
	if 0 <= b9 {
		goto by
	}
	P = A
	Q = 875
	goto l
bu:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto X
	}
	fq = m.G17
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, b4, fr)
	a = m.M
	if fs != 0 {
		goto bz
	}
	c = 874
	goto a
X:
	b5 = Fn11271(m, aR)
	a = m.M
	if b5 != 0 {
		k = b5
		goto U
	}
	c = 874
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bx:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto Y
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, b7, fw)
	a = m.M
	if fx != 0 {
		goto bA
	}
	c = 875
	goto a
Y:
	b8 = Fn11271(m, aS)
	a = m.M
	if b8 != 0 {
		A = b8
		goto W
	}
	c = 875
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
by:
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	if b9 == 0 {
		goto bB
	}
	cc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[391])))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[396])))
	fz = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aT, fz)
	a = m.M
	if W == 0 {
		goto bC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		i = W
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
	i = W
aa:
	fD = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[397])))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ck == 0 {
		goto bD
	}
	fF = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, i, cj)
	a = m.M
	j = fF
bE:
	if j != 0 {
		goto bF
	}
	as = i
	at = 876
	goto bh
bB:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		e = cg
		goto b
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	e = ci
	goto b
bC:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto ab
	}
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ce, fB)
	a = m.M
	if fC != 0 {
		goto bG
	}
	c = 876
	goto a
ab:
	cf = Fn11271(m, aT)
	a = m.M
	if cf != 0 {
		i = cf
		goto aa
	}
	c = 876
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bD:
	fG = m.Env.PyObject_GetAttr(m, i, cj)
	a = m.M
	j = fG
	goto bE
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fI = m.G28
	if fH == fI {
		goto bH
	}
	B = 0
	cr = b + 68
	E = j
	cs = -2147483648
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fJ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[398])))
	if C == 0 {
		goto bJ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
bK:
	cu = m.Env.PyObject_Vectorcall(m, E, cr, cs, C)
	a = m.M
	if B == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if cu != 0 {
		e = cu
		goto b
	}
	c = 876
	goto a
bH:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
bL:
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < co {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
bM:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	B = aV
	cr = b + 64
	E = aU
	cs = 1
	goto bI
bJ:
	ad = B
	ae = E
	af = 876
	goto c
bv:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cB + 1
bN:
	cC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cC + 1
bO:
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	F = aX
	cF = b + 64
	X = aW
	cG = 1
	goto bw
bk:
	fP = m.Env.PyObject_GetAttr(m, l, cN)
	a = m.M
	n = fP
	goto bl
bm:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fR = m.G28
	if fQ == fR {
		goto bP
	}
	G = 0
	cV = b + 68
	Y = n
	cW = -2147483648
bQ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cY = Fn11261(m, Y, cV, cW)
	a = m.M
	if G == cX {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if cY != 0 {
		e = cY
		goto b
	}
	c = 871
	goto a
bP:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + 1
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cS + 1
bS:
	cT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	G = aZ
	cV = b + 64
	Y = aY
	cW = 1
	goto bQ
be:
	fV = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	p = fV
	goto bf
bi:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c9 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c9 + 1
bT:
	da = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = da + 1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	Z = a0
	dd = b + 64
	H = a1
	de = 2
	goto bj
a2:
	f1 = m.Env.PyObject_GetAttr(m, q, dk)
	a = m.M
	d = f1
	goto a3
a4:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	do = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[391])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[399])))
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f2, a2, f3)
	a = m.M
	if aa == 0 {
		goto bV
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		r = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dp + 1
	r = aa
am:
	f7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[404])))
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dt == 0 {
		goto bW
	}
	f9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, r, ds)
	a = m.M
	s = f9
bX:
	au = 867
	if s != 0 {
		goto bY
	}
	av = 0
	aw = r
	ag = d
	ax = au
	goto m
an:
	ad = 0
	ae = d
	af = 867
	goto c
bV:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bZ
	}
	f4 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dq, f5)
	a = m.M
	if f6 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dr = Fn11271(m, a2)
	a = m.M
	if dr == 0 {
		goto an
	}
	r = dr
	goto am
bW:
	ga = m.Env.PyObject_GetAttr(m, r, ds)
	a = m.M
	s = ga
	goto bX
bY:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	dw = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[391])))
	a3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[399])))
	gc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gb, a3, gc)
	a = m.M
	if ab == 0 {
		goto b0
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		t = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dx + 1
	t = ab
ap:
	gg = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[405])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dB == 0 {
		goto b1
	}
	gi = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, t, dA)
	a = m.M
	I = gi
b2:
	if I == 0 {
		av = s
		aw = t
		ag = d
		ax = au
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G28
	if gk == gl {
		goto b3
	}
	dI = b + 64 | 4
	ac = d
	J = 0
	dJ = -2147483645
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	dK = Fn11261(m, ac, dI, dJ)
	a = m.M
	if J == 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto t
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		goto as
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	if dK != 0 {
		e = dK
		goto b
	}
	c = 867
	goto a
b0:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto b5
	}
	gd = m.G17
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, dy, ge)
	a = m.M
	if gf == 0 {
		ad = s
		ae = d
		af = au
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dz = Fn11271(m, a3)
	a = m.M
	if dz == 0 {
		ad = s
		ae = d
		af = au
		goto c
	}
	t = dz
	goto ap
b1:
	gj = m.Env.PyObject_GetAttr(m, t, dA)
	a = m.M
	I = gj
	goto b2
b3:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
b6:
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dF + 1
b7:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	dI = b + 64
	ac = a4
	J = a5
	dJ = 4
	goto b4
aX:
	gs = m.Env.PyObject_GetAttr(m, u, dW)
	a = m.M
	f = gs
	goto aY
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto av
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d1
	if d1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	d2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[391])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[399])))
	gu = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gt, a6, gu)
	a = m.M
	if ah == 0 {
		goto b8
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		v = ah
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3 + 1
	v = ah
aw:
	gy = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[405])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if d7 == 0 {
		goto b9
	}
	gA = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, d6)
	a = m.M
	K = gA
ca:
	if K != 0 {
		goto cb
	}
	aj = v
	ay = 0
	az = f
	aA = dY
	goto D
b8:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cc
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, d4, gw)
	a = m.M
	if gx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d5 = Fn11271(m, a6)
	a = m.M
	if d5 == 0 {
		goto F
	}
	v = d5
	goto aw
b9:
	gB = m.Env.PyObject_GetAttr(m, v, d6)
	a = m.M
	K = gB
	goto ca
cb:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	gC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = m.G28
	if gC == gD {
		goto cd
	}
	L = 0
	ee = b + 64 | 4
	ai = f
	ef = -2147483645
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	eg = Fn11261(m, ai, ee, ef)
	a = m.M
	if L == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	el = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
az:
	if eg != 0 {
		e = eg
		goto b
	}
	c = 866
	goto a
cd:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ea {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ea + 1
cf:
	eb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eb {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb + 1
cg:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	L = a8
	ee = b + 64
	ai = a7
	ef = 4
	goto ce
}
func Fn11588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, e0, b, e1, aO, aP, bt, e2, e3, B, aj, e4, e5, e6, ak, bu int32
	var q, aQ, e7, bv, e8, bw, e9, al, fa, fb, fc, bx, by, fd, r, bz int32
	var bA, fe, ff, bB, bC, bD, bE, bF, am, bG, fg, bH, fh, aR, an, ao int32
	var ap, bI, aq, h, ab, aS, u, e, v, fi, fj, bJ, fk, aT, bK, aU int32
	var bL, bM, aV, ar, aW, bN, fl, fm, fn, bO, bP, bQ, bR, bS, bT, i int32
	var ac, bU, bV, y, fo, aX, C, fp, bW, aY, bX, aZ, bY, fq, D, l int32
	var n, bZ, fr, b0, fs, b1, ft, fu, E, b2, fv, fw, w, b3, b4, b5 int32
	var b6, z, fx, b7, b8, F, fy, b9, ca, cb, f, fz, cc, cd, G, ce int32
	var cf, cg, as, fA, ch, H, fB, at, a0, ci, cj, ck, cl, ad, R, cm int32
	var cn, co, c, cp, cq, cr, cs, ct, cu, cv, au, fC, a1, I, fD, cw int32
	var a2, cx, a3, cy, fE, J, o, p, cz, cA, cB, ae, fF, fG, s, cC int32
	var cD, cE, cF, fH, fI, fJ, fK, cG, cH, cI, cJ, av, cK, cL, cM, cN int32
	var cO, cP, fL, cQ, fM, cR, fN, cS, cT, cU, cV, cW, cX, S, T, U int32
	var V, fO, cY, fP, fQ, fR, cZ, fS, fT, fU, fV, t, c0, c1, c2, c3 int32
	var fW, fX, fY, fZ, f0, a4, c4, c5, f1, a5, c6, aw, c7, c8, c9, da int32
	var ax, db, dc, dd, de, df, dg, dh, di, dj, ay, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, f2, f3, dt, f4, f5, f6, f7, W, du, dv, dw, dx int32
	var dy, f8, f9, dz, dA, ga, gb, j, k, az, dB, dC, aA, dD, dE, dF int32
	var dG, aB, dH, dI, A, a6, dJ, X, dK, Y, dL, x, d, dM, gc, a7 int32
	var gd, af, dN, dO, ge, gf, gg, dP, g, gh, gi, gj, gk, dQ, gl, dR int32
	var a8, dS, a9, ba, dT, dU, bb, dV, gm, ag, dW, bc, bd, dX, gn, dY int32
	var be, Z, gp, gq, gr, aC, bf, dZ, bg, d0, gs, d1, bh, d2, gt, d3 int32
	var ah, bi, gu, aD, d4, d5, gv, gw, aE, d6, d7, d8, d9, ea, eb, bj int32
	var bk, ec, gx, ed, gy, gz, aa, bl, ee, ef, eg, eh, bm, ei, ej, bn int32
	var ek, el, em, aF, en, eo, ep, eq, er, es, et, bo, eu, aG, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aH, aI, aJ, K, aK, eH int32
	var eI, eJ, eK, eL, eM, eN, aL, eO, eP, aM, eQ, eR, eS, bp, bq, br int32
	var L, N, O, eT, eU, P, Q, eV, eW, aN, eX, eY, eZ, ai int32
	var gA int64
	_, _, _ = e6, fc, gw
	bs = 0
	e0 = m.G0
	b = e0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	e1 = m.G1
	gA = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gA
	if l3 == bs {
		goto aa
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto b
	}
	if aO == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 34749
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 102944
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, al+102398, b)
	a = m.M
b:
	eZ = m.G1
	Fn11252(m, eZ+34733, 1660, eZ+2891)
	a = m.M
	ai = 0
h:
	m.G0 = b + 80
	return ai
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if r != 0 {
		goto aO
	}
	bz = 0
	eL = 1666
	eM = bz
	eN = bz
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto l
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eP
	if eP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	eS = m.G1
	Fn11252(m, eS+34733, eL, eS+2891)
	a = m.M
	bp = 0
	bq = eM
	br = eN
aQ:
	if br == 0 {
		P = bp
		Q = bq
		goto n
	}
	L = bp
	N = bq
	O = br
i:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		P = L
		Q = N
		goto n
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		P = L
		Q = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	Q = N
n:
	if Q == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN == 0 {
		ai = P
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		ai = P
		goto h
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		ai = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = P
	goto h
aR:
	fd = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	r = fd
	goto ac
aS:
	if B == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
p:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	e7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[408])))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if bw == aQ {
		goto aR
	}
	e9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	r = e9
	goto ac
aa:
	if l2 != 1 {
		goto aN
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	q = ak
	goto p
ab:
	e2 = m.G1
	e3 = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, aO, e2+34749)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e3 < 0 {
		goto aS
	}
	if l2 != 0 {
		q = B
		goto p
	}
	if B != 0 {
		q = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 34749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 102944
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aj+102398, b+32)
	a = m.M
	goto b
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	goto ab
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fe = m.G12
	if bA == fe {
		goto aV
	}
	ff = m.G29
	if bA != ff {
		goto aW
	}
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB <= 1073741823 {
		goto aX
	}
	aq = 0
	h = r
	ab = 0
q:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	u = aS
	e = aS
	v = aq
j:
	if ab != 0 {
		goto aY
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fi != fj {
		goto aZ
	}
	if bJ <= v {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(fk+v<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bK < 1073741824 {
		bM = bK
		aV = aT
		goto ad
	}
	ar = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	i = ar
	ac = v + 1
a0:
	if u == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aX = fo
a1:
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	if C == 0 {
		goto a2
	}
	fp = m.G5
	if C != fp {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bW != 0 {
		aX = bW
		goto a1
	}
	aY = 0
	D = aY
	l = aY
	n = aY
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
a5:
	fr = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[409])))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if b1 == 0 {
		goto a6
	}
	ft = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, i, b0)
	a = m.M
	E = ft
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	if E != 0 {
		goto a8
	}
	j = e
	k = q
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto v
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	A = *(*int32)(unsafe.Add(a, uint32(y)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto a9
	}
	dJ = 0
	x = dJ
	d = dJ
w:
	dM = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[391])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[410])))
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gc, a7, gd)
	a = m.M
	if af == 0 {
		goto ba
	}
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		g = af
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dN + 1
	g = af
af:
	if d == g {
		aD = 1
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto y
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gj&64 == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if -1 < dQ {
		goto ag
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gl&64 == 0 {
		goto ag
	}
	dR = 1
	if d == g {
		ag = dR
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 == 0 {
		goto bb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if 1 <= dS {
		goto bc
	}
	dW = 0
bd:
	aD = dW
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto ah
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if A == 0 {
		goto ai
	}
	gv = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if gv == x {
		goto ai
	}
	gw = m.Env.PyException_SetTraceback(m, A, x)
	a = m.M
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = A
	if aE == 0 {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if aD != 0 {
		goto be
	}
	bo = 1670
aj:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = D
	if aG == 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto C
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	aH = bo
	aI = i
	aJ = j
	K = h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	eL = aH
	eM = aJ
	eN = aI
	goto aP
ak:
	if 1073741823 < aR {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	bI = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aq = an
	h = ao
	ab = ap
	goto q
aW:
	bE = 0
	bF = 1666
	am = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if am != 0 {
		goto bf
	}
	bG = 0
	aH = bF
	aI = bG
	aJ = bE
	K = bG
	goto F
aX:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	bD = 0
	aR = bC
	an = bD
	ao = r
	ap = bD
	goto ak
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if bH == 0 {
		aH = bF
		aI = 0
		aJ = bE
		K = am
		goto F
	}
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = fh
	an = -1
	ao = am
	ap = bH
	goto ak
k:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto al
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto bg
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
bg:
	bp = bT
	bq = e
	br = u
	goto aQ
aY:
	aW = m.T0[ab].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	if aW != 0 {
		i = aW
		ac = v
		goto a0
	}
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto k
	}
	fl = m.G30
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn11292(m, bN, fm)
	a = m.M
	if fn != 0 {
		goto bh
	}
	aH = 1666
	aI = u
	aJ = e
	K = h
	goto F
ad:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
	ar = aV
	goto ae
aZ:
	if bJ <= v {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		ar = aU
		goto ae
	}
	bM = bL
	aV = aU
	goto ad
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
bj:
	fq = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	l = aZ
	n = fq
	goto a4
a6:
	fu = m.Env.PyObject_GetAttr(m, i, b0)
	a = m.M
	E = fu
	goto a7
c:
	if l == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if n == 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		u = i
		e = c
		v = ac
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = i
	e = c
	v = ac
	goto j
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b2 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	w = m.Env.PyObject_VectorcallMethod(m, fw, b+56, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto am
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto an
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if w == z {
		j = e
		k = z
		goto a
	}
	fx = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[413])))
	F = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if F == 0 {
		goto bk
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fy)+136))
	if b9 != 0 {
		goto bl
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		f = F
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ca + 1
	f = F
ao:
	fz = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[414])))
	G = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if G == 0 {
		goto bm
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if cf != 0 {
		goto bn
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ch = ce
	H = G
bp:
	fB = m.G28
	if ch == fB {
		goto bq
	}
	ad = H
	R = 0
	cm = -2147483648
	cn = b + 60
br:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn11261(m, ad, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if R == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto ap
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if c == ct {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto aq
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a1 = fC
bs:
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	if I == 0 {
		goto bt
	}
	fD = m.G5
	if I != fD {
		goto bu
	}
bt:
	cw = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cw != 0 {
		a1 = cw
		goto bs
	}
	a2 = 0
	J = a2
	o = a2
	p = a2
bv:
	if e == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bx:
	ae = m.Env.PyLong_FromLong(m, int32(1048576))
	a = m.M
	if ae == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fG, b+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto as
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	if s == 0 {
		goto d
	}
	fH = m.G23
	if s == fH {
		goto at
	}
	fI = m.G24
	if s == fI {
		goto at
	}
	fJ = m.G5
	if s != fJ {
		goto bz
	}
at:
	fK = m.G23
	cH = base.B2i32(s == fK)
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto au
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if cH != 0 {
		goto bw
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if p == av {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if o == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	fL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[416])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	if cR != 0 {
		goto bB
	}
	fN = m.Env.PyObject_Call(m, f, cQ, int32(0))
	a = m.M
	W = fN
av:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if W != 0 {
		goto bC
	}
	j = c
	k = 0
	goto a
bk:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, b8)
	a = m.M
	j = e
	k = z
	goto a
bl:
	cb = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, F, w, b7)
	a = m.M
	if cb == 0 {
		j = e
		k = z
		goto a
	}
	f = cb
	goto ao
L:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = e
		k = z
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = e
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	k = z
	goto a
bm:
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetObject(m, f9, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto L
bn:
	as = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, G, w, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto L
	}
	fA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ch = fA
	H = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ci {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ci + 1
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto ax
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	ad = at
	R = a0
	cm = 1
	cn = b + 56
	goto br
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bF:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cy + 1
bG:
	fE = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	o = fE
	p = a3
	goto bv
ay:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
bB:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+10679)
	a = m.M
	if f3 != 0 {
		goto az
	}
	dt = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, f, cQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dt != 0 {
		W = dt
		goto av
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto az
	}
	f5 = m.G1
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+42561)
	a = m.M
az:
	W = 0
	goto av
d:
	cX = m.G1
	Fn11252(m, cX+34733, 1671, cX+2891)
	a = m.M
	Fn11253(m, au, b+68, b+72, b+76)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if cY != 0 {
		goto bH
	}
	fP = m.Env.PyObject_Call(m, f, V, int32(0))
	a = m.M
	t = fP
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto aB
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto aC
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	if t == 0 {
		goto Q
	}
	fW = m.G23
	if t == fW {
		goto aD
	}
	fX = m.G24
	if t == fX {
		goto aD
	}
	fY = m.G5
	if t != fY {
		goto bI
	}
aD:
	fZ = m.G23
	a4 = base.B2i32(t == fZ)
bJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	if a4 < 0 {
		goto Q
	}
	if a4 != 0 {
		goto bK
	}
	f1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, f1, S, T, U)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aw == 0 {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	ax = 0
	if o != 0 {
		goto bL
	}
	j = c
	k = ax
	goto a
aF:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
bM:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto d
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto d
	}
	cW = s
	goto aF
by:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT == 0 {
		cW = c
		goto aF
	}
	goto d
bz:
	cG = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cG < 0 {
		goto bM
	}
	cH = cG
	goto bA
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if dr <= 1073741823 {
		goto bN
	}
	j = c
	k = ax
	goto a
bK:
	if S == 0 {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	if T == dd {
		goto U
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	if U == dg {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	dj = *(*int32)(unsafe.Add(a, uint32(au)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = J
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	if ay == dk {
		goto W
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if p == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto X
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if o == 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq == 0 {
		dy = o
		goto ay
	}
	goto c
bH:
	fQ = m.G1
	fR = m.Env.Py_EnterRecursiveCall(m, fQ+10679)
	a = m.M
	if fR != 0 {
		goto aG
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, f, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		t = cZ
		goto aA
	}
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS != 0 {
		goto aG
	}
	fT = m.G1
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetString(m, fV, fT+42561)
	a = m.M
aG:
	t = 0
	goto aA
bI:
	f0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a4 = f0
	goto bJ
bN:
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		j = c
		k = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = c
	k = ax
	goto a
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto c
	}
	dy = W
	goto ay
a9:
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dK + 1
bO:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if Y == 0 {
		x = 0
		d = X
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		x = Y
		d = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL + 1
	x = Y
	d = X
	goto w
ba:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bP
	}
	ge = m.G17
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dO, gf)
	a = m.M
	if gg == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dP = Fn11271(m, a7)
	a = m.M
	if dP != 0 {
		g = dP
		goto af
	}
bQ:
	bo = 1673
	goto aj
y:
	gu = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aD = gu
	goto x
ag:
	if dQ&67108864 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bc {
		goto bR
	}
	bi = 0
aH:
	aD = bi
	goto x
e:
	dW = ag
	goto bd
bb:
	bb = d
bS:
	if bb == 0 {
		goto bT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dV != g {
		bb = dV
		goto bS
	}
	ag = dR
	goto e
bc:
	a9 = a8 + 16
	ba = dS + -1
bU:
	dT = *(*int32)(unsafe.Add(a, uint32(a9)))
	dU = base.B2i32(dT == g)
	if dT == g {
		ag = dU
		goto e
	}
	if ba != 0 {
		a9 = a9 + 4
		ba = ba + -1
		goto bU
	}
	ag = dU
	goto e
bT:
	gm = m.G20
	ag = base.B2i32(g == gm)
	goto e
bR:
	bd = g + 16
	dX = bc
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if d == gn {
		goto bW
	}
	dY = dX + -1
	if dY != 0 {
		bd = bd + 4
		dX = dY
		goto bV
	}
	be = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+be<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if -1 < gq {
		goto f
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if gr&64 == 0 {
		goto f
	}
	aC = 1
	if d == Z {
		ah = aC
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bf == 0 {
		goto bY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if dZ < 1 {
		goto f
	}
	bg = bf + 16
	d0 = dZ
bZ:
	gs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gs == Z {
		ah = aC
		goto g
	}
	d1 = d0 + -1
	if d1 == 0 {
		goto f
	}
	bg = bg + 4
	d0 = d1
	goto bZ
bW:
	bi = 1
	goto aH
g:
	bi = ah
	goto aH
b0:
	ah = 0
	goto g
f:
	d3 = be + 1
	if d3 != bc {
		be = d3
		goto bX
	}
	goto b0
bY:
	bh = d
b1:
	if bh == 0 {
		goto b2
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if d2 != Z {
		bh = d2
		goto b1
	}
	ah = aC
	goto g
b2:
	gt = m.G20
	if Z == gt {
		ah = aC
		goto g
	}
	goto f
be:
	bk = m.G1
	Fn11252(m, bk+34733, 1670, bk+2891)
	a = m.M
	Fn11253(m, y, b+68, b+72, b+76)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[409])))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if ed == 0 {
		goto b3
	}
	gy = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, i, ec)
	a = m.M
	aa = gy
b4:
	if aa != 0 {
		goto b5
	}
	bo = 1674
	goto aj
b3:
	gz = m.Env.PyObject_GetAttr(m, i, ec)
	a = m.M
	aa = gz
	goto b4
b5:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ee = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto aJ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ek {
		goto aL
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = el
	if el != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	em = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = D
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = en
	if aF == en {
		goto Y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto Y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if l == 0 {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if n == 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		L = aa
		N = j
		O = i
		goto i
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = aa
	N = j
	O = i
	goto i
}
