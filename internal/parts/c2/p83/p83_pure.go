//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p82"
	"unsafe"
)

func Fn1071(m *base.Module, l0 int32) int32 {
	Fn1065(m, l0)
	return 0
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, v, ds, I, ab, ac, aG, dt, aH, du, aI, dv, aJ, dw, aK int32
	var ad, aL, dx, aM, dy, aN, ae, aO, dz, aP, dA, aQ, af, aR, dB, aS int32
	var dC, aT, ag, aU, dD, aV, dE, aW, ah, aX, dF, aY, dG, aZ, ai, a0 int32
	var dH, a1, dI, a2, aj, a3, dJ, a4, dK, a5, ak, a6, dL, a7, dM, a8 int32
	var al, dN, J, dO, dP, dQ, am, a9, dR, w, dS, ba, bb, dT, bc, dU int32
	var dV, bd, an, dW, dX, be, K, dY, dZ, d0, L, ao, N, bf, bg, bh int32
	var bi, d1, d2, ap, d3, d4, bj, d5, d6, aq, d7, d8, bk, d9, ea, ar int32
	var eb, ec, bl, ed, ee, as, ef, eg, bm, eh, ei, at, ej, ek, i, p int32
	var d, O, P, Q, R, S, T, U, c, bn, bo, el, em, en, eo, bp int32
	var bq, br, ep, au, eq, A, bs, bt, er, es, et, bu, l, eu, ev, av int32
	var aw, bv, bw, bx, by, x, B, bz, bA, bB, V, bC, bD, bE, bF, bG int32
	var bH, j, bI, ew, ax, ex, C, bJ, bK, ey, ez, eA, bL, n, eB, eC int32
	var ay, az, bM, bN, bO, bP, y, bQ, D, bR, k, bS, bT, bU, bV, bW int32
	var bX, bY, eD, eE, h, bZ, aA, b0, b1, b2, eF, b3, eG, b4, eH, eI int32
	var b5, b6, eJ, b7, eK, aB, eL, E, b8, b9, eM, eN, eO, eP, eQ, ca int32
	var o, eR, eS, aC, aD, cb, cc, cd, ce, z, F, cf, cg, ch, ci, cj int32
	var ck, cl, cm, eT, eU, cn, eV, co, eW, e, eX, cp, eY, cq, eZ, e0 int32
	var cr, e1, cs, e2, ct, e3, e4, cu, e5, cv, e6, cw, e7, e8, q, e9 int32
	var cx, fa, cy, fb, fc, cz, cA, cB, fd, cC, fe, cD, ff, fg, r, fh int32
	var cE, fi, cF, fj, fk, cG, cH, cI, fl, cJ, fm, cK, fn, fo, s, fp int32
	var cL, fq, cM, fr, fs, cN, cO, cP, ft, cQ, fu, cR, fv, fw, cS, fx int32
	var cT, fy, cU, fz, fA, cV, fB, cW, fC, cX, fD, fE, cY, fF, cZ, fG int32
	var c0, fH, fI, c1, fJ, c2, fK, c3, fL, fM, c4, fN, c5, fO, c6, fP int32
	var fQ, c7, c8, c9, da, aE, G, db, dc, dd, f, g, de, W, X, df int32
	var dg, t, u, dh, Y, di, Z, dj, dk, dl, dm, aF, aa, dn, do, dp int32
	var dq int32
	var H, fR, fS, fT, fU, fV int64
	_, _ = dQ, d0
	dr = m.G0
	b = dr - 160
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	v = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	fR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	if l3 == 0 {
		goto m
	}
	I = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < I {
		L = I
		goto c
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+124861, b)
	a = m.M
	L = 0
c:
	ao = L
P:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if N == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
d:
	bh = ao + 4
	if bh != 40 {
		ao = bh
		goto P
	}
	bi = m.G1
	Fn1387(m, bi+93603, 111, bi+4222)
	a = m.M
	dq = 0
Q:
	m.G0 = b + 160
	return dq
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
S:
	el = m.G18
	if d == el {
		goto o
	}
	em = m.G17
	if d == em {
		goto o
	}
	en = m.G5
	if d != en {
		goto T
	}
o:
	eo = m.G18
	bq = base.B2i32(d == eo)
U:
	if bq == 0 {
		goto V
	}
	j = d
f:
	bI = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[7])))
	ex = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ew, ax, ex)
	a = m.M
	if C == 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
p:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eC = m.G12
	if eB == eC {
		goto X
	}
	y = 0
	bQ = b + 68
	D = n
	bR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	k = Fn1380(m, D, bQ, bR)
	a = m.M
	if y == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	bW = 126
	if k != 0 {
		goto Z
	}
	t = bW
	u = j
b:
	dh = m.G1
	Fn1387(m, dh+93603, t, dh+4222)
	a = m.M
	Y = p
	di = 0
	Z = u
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	aF = 0
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(b+112+aF)))
	if aa == 0 {
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto h
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	dp = aF + 4
	if dp != 40 {
		aF = dp
		goto ab
	}
	dq = di
	goto Q
t:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	if 1073741823 < ap {
		goto ac
	}
	d4 = m.G5
	bj = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = bj
	aq = bj
ad:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if 1073741823 < aq {
		goto ae
	}
	d8 = m.G5
	bk = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = bk
	ar = bk
af:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eb
	if 1073741823 < ar {
		goto ag
	}
	ec = m.G5
	bl = ar + 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bl
	as = bl
ah:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	if 1073741823 < as {
		goto ai
	}
	eg = m.G5
	bm = as + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = bm
	at = bm
aj:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ej
	if 1073741823 < at {
		goto ak
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = at + 1
ak:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	p = i
	d = i
	O = i
	P = i
	Q = i
	R = i
	S = i
	T = i
	U = i
	goto e
u:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ap = d2
	goto t
m:
	if l2 != 1 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dR = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(dR)))
	if w < 1073741824 {
		goto am
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
an:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	dT = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = dT
ao:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	if 1073741823 < an {
		goto u
	}
	dX = m.G5
	be = an + 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = be
	ap = be
	goto t
n:
	dt = m.G1
	aH = 0
	du = Fn1433(m, l3, l1+l2<<2, b+64, b+112, l2, ab, dt+94045, aH)
	a = m.M
	if du < aH {
		L = I
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI != 0 {
		ad = aI
		goto ap
	}
	dv = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < aJ {
		goto aq
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ + 1
aq:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	ad = aK
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		ae = aL
		goto ar
	}
	dx = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aM {
		goto as
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aM + 1
as:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	ae = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		af = aO
		goto at
	}
	dz = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < aP {
		goto au
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	af = aQ
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		ag = aR
		goto av
	}
	dB = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aS {
		goto aw
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aS + 1
aw:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	ag = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		ah = aU
		goto ax
	}
	dD = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aV {
		goto ay
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aV + 1
ay:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	ah = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		ai = aX
		goto az
	}
	dF = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aY {
		goto aA
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aY + 1
aA:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	ai = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		aj = a0
		goto aB
	}
	dH = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a1 {
		goto aC
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a1 + 1
aC:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	aj = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 != 0 {
		ak = a3
		goto aD
	}
	dJ = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a4 {
		goto aE
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	ak = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 != 0 {
		al = a6
		goto aF
	}
	dL = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a7 {
		goto aG
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	al = a8
aF:
	if l2 != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		p = ae
		d = af
		O = ad
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125320
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, J+124861, b+32)
	a = m.M
	L = I
	goto c
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto n
aI:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if w < 1073741822 {
		goto aJ
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dU
	goto u
am:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	if w != 1073741823 {
		goto aI
	}
	goto an
aJ:
	dV = m.G5
	bd = w + 3
	*(*int32)(unsafe.Add(a, uint32(dV))) = bd
	an = bd
	goto ao
ac:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aq = d6
	goto ad
ae:
	d9 = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto af
ag:
	ed = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	as = ee
	goto ah
ai:
	eh = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aj
T:
	bp = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto U
	}
	t = 124
	u = d
	goto b
V:
	br = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[8])))
	eq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ep, au, eq)
	a = m.M
	if A == 0 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		l = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bs + 1
	l = A
v:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G12
	if eu == ev {
		goto aL
	}
	x = 0
	B = l
	bz = b + 68
	bA = -2147483648
aM:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	V = Fn1380(m, B, bz, bA)
	a = m.M
	if x == bB {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if V != 0 {
		goto aN
	}
	t = 125
	u = d
	goto b
aK:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto x
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bt, es)
	a = m.M
	if et != 0 {
		goto aO
	}
	t = 125
	u = d
	goto b
x:
	bu = Fn1389(m, au)
	a = m.M
	if bu != 0 {
		l = bu
		goto v
	}
	t = 125
	u = d
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aL:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bw + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	x = aw
	B = av
	bz = b + 64
	bA = 1
	goto aM
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		j = V
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		j = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = V
	goto f
z:
	t = 126
	u = j
	goto b
W:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aR
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bK, ez)
	a = m.M
	if eA == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bL = Fn1389(m, ax)
	a = m.M
	if bL == 0 {
		goto z
	}
	n = bL
	goto p
X:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	y = az
	bQ = b + 64
	D = ay
	bR = 2
	goto Y
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
aU:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.Env.PyObject_VectorcallMethod(m, eE, b+64, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto j
	}
	aA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		b1 = aA
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0
aV:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if h == 0 {
		t = bW
		u = j
		goto b
	}
	eF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[10])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b4 == 0 {
		goto aW
	}
	eH = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, O)
	a = m.M
	b5 = eH
aX:
	b6 = 0
	if b6 <= b5 {
		goto aY
	}
	f = p
	g = 127
a:
	de = m.G1
	Fn1387(m, de+93603, g, de+4222)
	a = m.M
	W = f
	X = b6
k:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	Y = W
	di = X
	Z = j
	goto aa
aW:
	eI = m.Env.PyObject_SetAttr(m, c, b3, O)
	a = m.M
	b5 = eI
	goto aX
aY:
	eJ = m.G5
	if p != eJ {
		e = p
		goto C
	}
	b7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	eL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aB, eL)
	a = m.M
	if E == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		o = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b8 + 1
	o = E
D:
	eR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eS = m.G12
	if eR == eS {
		goto a0
	}
	z = 0
	F = o
	cf = b + 68
	cg = -2147483648
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ci = Fn1380(m, F, cf, cg)
	a = m.M
	if z == ch {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	eT = m.G5
	if ci != 0 {
		goto a2
	}
	f = eT
	g = 129
	goto a
C:
	eX = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[12])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cq == 0 {
		goto a3
	}
	eZ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, e)
	a = m.M
	cr = eZ
a4:
	if 0 <= cr {
		goto a5
	}
	f = e
	g = 130
	goto a
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto F
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.G5
	eP = m.Env.PyErr_GivenExceptionMatches(m, b9, eN)
	a = m.M
	if eP != 0 {
		goto a6
	}
	f = eO
	g = 129
	goto a
F:
	eQ = m.G5
	ca = Fn1389(m, aB)
	a = m.M
	if ca != 0 {
		o = ca
		goto D
	}
	f = eQ
	g = 129
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cb + 1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cc + 1
a8:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	z = aD
	F = aC
	cf = b + 64
	cg = 1
	goto a1
a2:
	eU = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cn {
		goto H
	}
	eV = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = co
	if co != 0 {
		goto H
	}
	eW = m.G5
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
H:
	e = ci
	goto C
a3:
	e0 = m.Env.PyObject_SetAttr(m, c, cp, e)
	a = m.M
	cr = e0
	goto a4
a5:
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[13])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	if ct == 0 {
		goto a9
	}
	e3 = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, j)
	a = m.M
	cu = e3
ba:
	if 0 <= cu {
		goto bb
	}
	f = e
	g = 131
	goto a
a9:
	e4 = m.Env.PyObject_SetAttr(m, c, cs, j)
	a = m.M
	cu = e4
	goto ba
bb:
	e5 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[14])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cw == 0 {
		goto bc
	}
	e7 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, h, cv)
	a = m.M
	q = e7
bd:
	if q != 0 {
		goto be
	}
	f = e
	g = 132
	goto a
bc:
	e8 = m.Env.PyObject_GetAttr(m, h, cv)
	a = m.M
	q = e8
	goto bd
be:
	e9 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[14])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cy == 0 {
		goto bf
	}
	fb = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, q)
	a = m.M
	cz = fb
bg:
	if 0 <= cz {
		goto bh
	}
	aE = 132
	G = q
I:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto J
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	dd = m.G1
	Fn1387(m, dd+93603, aE, dd+4222)
	a = m.M
	W = e
	X = 0
	goto k
bf:
	fc = m.Env.PyObject_SetAttr(m, c, cx, q)
	a = m.M
	cz = fc
	goto bg
bh:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	fd = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[15])))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cD == 0 {
		goto bi
	}
	ff = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	r = ff
bj:
	if r != 0 {
		goto bk
	}
	f = e
	g = 133
	goto a
bi:
	fg = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	r = fg
	goto bj
bk:
	fh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[15])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cF == 0 {
		goto bl
	}
	fj = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, r)
	a = m.M
	cG = fj
bm:
	if 0 <= cG {
		goto bn
	}
	aE = 133
	G = r
	goto I
bl:
	fk = m.Env.PyObject_SetAttr(m, c, cE, r)
	a = m.M
	cG = fk
	goto bm
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	fl = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[16])))
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cK == 0 {
		goto bo
	}
	fn = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, h, cJ)
	a = m.M
	s = fn
bp:
	if s != 0 {
		goto bq
	}
	f = e
	g = 134
	goto a
bo:
	fo = m.Env.PyObject_GetAttr(m, h, cJ)
	a = m.M
	s = fo
	goto bp
bq:
	fp = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[16])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cM == 0 {
		goto br
	}
	fr = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, s)
	a = m.M
	cN = fr
bs:
	if 0 <= cN {
		goto bt
	}
	aE = 134
	G = s
	goto I
br:
	fs = m.Env.PyObject_SetAttr(m, c, cL, s)
	a = m.M
	cN = fs
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ft = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[17])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if cR == 0 {
		goto bu
	}
	fv = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, P)
	a = m.M
	cS = fv
bv:
	if 0 <= cS {
		goto bw
	}
	f = e
	g = 135
	goto a
bu:
	fw = m.Env.PyObject_SetAttr(m, c, cQ, P)
	a = m.M
	cS = fw
	goto bv
bw:
	fx = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[18])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if cU == 0 {
		goto bx
	}
	fz = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, Q)
	a = m.M
	cV = fz
by:
	if 0 <= cV {
		goto bz
	}
	f = e
	g = 136
	goto a
bx:
	fA = m.Env.PyObject_SetAttr(m, c, cT, Q)
	a = m.M
	cV = fA
	goto by
bz:
	fB = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[19])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cX == 0 {
		goto bA
	}
	fD = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, c, cW, R)
	a = m.M
	cY = fD
bB:
	if 0 <= cY {
		goto bC
	}
	f = e
	g = 137
	goto a
bA:
	fE = m.Env.PyObject_SetAttr(m, c, cW, R)
	a = m.M
	cY = fE
	goto bB
bC:
	fF = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[20])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if c0 == 0 {
		goto bD
	}
	fH = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, S)
	a = m.M
	c1 = fH
bE:
	if 0 <= c1 {
		goto bF
	}
	f = e
	g = 138
	goto a
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cZ, S)
	a = m.M
	c1 = fI
	goto bE
bF:
	fJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[21])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if c3 == 0 {
		goto bG
	}
	fL = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, T)
	a = m.M
	c4 = fL
bH:
	if 0 <= c4 {
		goto bI
	}
	f = e
	g = 139
	goto a
bG:
	fM = m.Env.PyObject_SetAttr(m, c, c2, T)
	a = m.M
	c4 = fM
	goto bH
bI:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[22])))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bJ
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, U)
	a = m.M
	c7 = fP
bK:
	if 0 <= c7 {
		goto bL
	}
	f = e
	g = 140
	goto a
bJ:
	fQ = m.Env.PyObject_SetAttr(m, c, c5, U)
	a = m.M
	c7 = fQ
	goto bK
bL:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < c9 {
		W = e
		X = c8
		goto k
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	W = e
	X = da
	goto k
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dF, b, a3, W, a4, ax, a5, ay, a6, az, a7, dG, dH, aA, a8 int32
	var aB, a9, aC, ba, X, dI, dJ, dK, dL, dM, bb, bc, aD, aE, dN, aF int32
	var aG, v, w, dO, dP, dQ, dR, bd, be, G, r, d, dS, aH, dT, H int32
	var bf, bg, dU, dV, dW, bh, j, dX, dY, aI, aJ, bi, bj, bk, bl, bm int32
	var I, x, bn, g, bo, bp, bq, br, dZ, d0, d1, d2, bs, bt, bu, bv int32
	var bw, bx, d3, aK, d4, J, by, bz, d5, d6, d7, bA, d8, bB, d9, bC int32
	var ea, eb, s, bD, bE, bF, bG, ec, bH, ed, bI, ee, ef, t, bJ, bK int32
	var bL, p, bM, eg, aL, eh, K, bN, bO, ei, ej, ek, bP, u, bQ, bR int32
	var bS, bT, bU, bV, bW, el, aM, em, L, bX, bY, en, eo, ep, bZ, eq int32
	var b0, er, b1, es, et, f, b2, b3, b4, eu, ev, c, b5, aN, b6, b7 int32
	var b8, b9, ew, ex, ey, aO, Y, ca, cb, cc, cd, N, ce, cf, q, ez int32
	var cg, ch, eA, eB, y, ci, cj, eC, ck, cl, cm, eD, aP, eE, O, cn int32
	var co, eF, eG, eH, cp, k, eI, eJ, aQ, aR, cq, cr, cs, ct, cu, P int32
	var z, cv, cw, cx, cy, cz, cA, aS, aT, cB, h, eK, cC, eL, cD, eM int32
	var eN, l, Z, cE, eO, eP, aU, aV, cF, cG, cH, cI, A, Q, cJ, cK int32
	var eQ, eR, aa, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ab, aW, aX, aY int32
	var ac, ad, ae, af, cU, cV, n, eS, cW, eT, cX, eU, eV, o, cY, ag int32
	var ah, ai, aj, cZ, c0, c1, c2, eW, eX, aZ, a0, c3, c4, c5, c6, B int32
	var R, c7, c8, eY, eZ, ak, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, C, D, E, al, am, an, dk, dl, ao, S, dm, ap, a1, F, T int32
	var dn, do, dp, dq, e, dr, i, aq, ds, dt, ar, du, dv, as, dw, dx int32
	var U, at, e0, e1, e2, au, dy, dz, av, dA, dB, aw, dC, dD, dE, V int32
	var e3, e4 int64
	_, _ = dK, e2
	a2 = 0
	dF = m.G0
	b = dF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == a2 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto x
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 60374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27635
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+124861, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dE = m.G1
	Fn2451(m, dE+60338, 313, dE+3214)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 60374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27635
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, at+124861, b+32)
	a = m.M
	goto d
ap:
	U = w + 2
	goto c
aq:
	U = w + 3
	goto c
ar:
	U = l2 + aE
	goto c
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[26])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if H == 0 {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		j = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	j = H
A:
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G12
	if dX == dY {
		goto at
	}
	bm = b + 84
	I = j
	x = 0
	bn = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	g = Fn2440(m, I, bm, bn)
	a = m.M
	if x == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	dZ = m.G18
	if g == dZ {
		goto C
	}
	d0 = m.G17
	if g == d0 {
		goto C
	}
	d1 = m.G5
	if g != d1 {
		goto av
	}
C:
	d2 = m.G18
	bu = base.B2i32(g == d2)
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if bu != 0 {
		goto ax
	}
	bx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[25])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[27])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aK, d4)
	a = m.M
	if J == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		n = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = by + 1
	n = J
E:
	eS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[28])))
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cX == 0 {
		goto az
	}
	eU = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, n, cW)
	a = m.M
	o = eU
aA:
	if o != 0 {
		goto aB
	}
	cY = 0
	ag = n
	ah = 338
	ai = cY
	aj = cY
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		C = ah
		D = ai
		E = aj
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 == 0 {
		dg = ag
		dh = ah
		di = ai
		dj = aj
		goto F
	}
	C = ah
	D = ai
	E = aj
h:
	if E == 0 {
		ao = C
		S = D
		goto n
	}
	al = C
	am = D
	an = E
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		ao = al
		S = am
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		ao = al
		S = am
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = al
	S = am
n:
	dm = m.G1
	Fn2451(m, dm+60338, ao, dm+3214)
	a = m.M
	ap = 0
	if S == ap {
		i = ap
		goto b
	}
	a1 = ap
	F = ap
	T = S
G:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	if F == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	i = a1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		V = i
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		V = i
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		V = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	V = i
	goto f
I:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aG = l2
		goto aE
	}
	aD = b + 64 + l2<<2
	aE = 0
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dN == 0 {
		goto ar
	}
	aF = aE + 1
	if bc^aF != 3 {
		aD = aD + 4
		aE = aF
		goto aF
	}
	aG = l2 + aF
aE:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 64 + aG<<2
	w = aG
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if dO == 0 {
		U = w
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dP != 0 {
		goto aH
	}
	U = w + 1
	goto c
am:
	dL = m.G1
	dM = Fn2537(m, l3, a4, b+80, b+64, l2, W, dL+60374)
	a = m.M
	if dM < 0 {
		goto d
	}
	goto I
x:
	if l2 != 3 {
		goto ao
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto g
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	dG = m.G1
	dH = Fn2537(m, l3, a4, b+80, b+64, l2, W, dG+60374)
	a = m.M
	if dH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto I
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto y
an:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto z
aH:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dR == 0 {
		goto aq
	}
	bd = w + 4
	if bd != 3 {
		v = v + 16
		w = bd
		goto aG
	}
	goto g
J:
	i = 0
	goto b
a:
	dr = m.G1
	Fn2451(m, dr+60338, e, dr+3214)
	a = m.M
	goto J
m:
	e = 337
	goto a
as:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aO
	}
	dU = m.G22
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bh = Fn2454(m, aH)
	a = m.M
	if bh == 0 {
		goto m
	}
	j = bh
	goto A
at:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bm = b + 80
	I = aI
	x = aJ
	bn = 3
	goto au
F:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	C = dh
	D = di
	E = dj
	goto h
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G12
	if eW == eX {
		goto aR
	}
	B = 0
	R = o
	c7 = b + 80 | 4
	c8 = -2147483645
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	ak = Fn2440(m, R, c7, c8)
	a = m.M
	if B == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	if ak != 0 {
		goto aT
	}
	e = 338
	goto a
N:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		C = ad
		D = ae
		E = af
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		C = ad
		D = ae
		E = af
		goto h
	}
	dg = ac
	dh = ad
	di = ae
	dj = af
	goto F
s:
	ac = aW
	ad = aX
	ae = aY
	af = 0
	goto N
av:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aw
	}
	aW = g
	aX = 337
	aY = bs
	goto s
ax:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[30])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bC == 0 {
		goto aU
	}
	ea = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	s = ea
aV:
	if s != 0 {
		goto aW
	}
	e = 343
	goto a
ay:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	d5 = m.G22
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bz, d6)
	a = m.M
	if d7 != 0 {
		goto aX
	}
	e = 338
	goto a
O:
	bA = Fn2454(m, aK)
	a = m.M
	if bA != 0 {
		n = bA
		goto E
	}
	e = 338
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	eb = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	s = eb
	goto aV
aW:
	bD = 0
	bE = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bE < bD {
		ab = s
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bE != 0 {
		goto Q
	}
	ec = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bI == 0 {
		goto aY
	}
	ee = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	t = ee
aZ:
	if t != 0 {
		goto a0
	}
	e = 343
	goto a
i:
	aW = ab
	aX = 343
	aY = bD
	goto s
t:
	eK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[28])))
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cD == 0 {
		goto a1
	}
	eM = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, h, cC)
	a = m.M
	l = eM
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto a3
	}
	if 1073741823 < Z {
		goto R
	}
	cE = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G12
	if eO == eP {
		goto a4
	}
	A = 0
	Q = l
	cJ = b + 84
	cK = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	aa = Fn2440(m, Q, cJ, cK)
	a = m.M
	if A == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if aa != 0 {
		goto a6
	}
	e = 344
	goto a
Q:
	eq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b1 == 0 {
		goto a7
	}
	es = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	f = es
a8:
	b2 = 346
	if f == 0 {
		e = b2
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
a9:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto v
	}
	aN = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		b7 = aN
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6
ba:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		e = b2
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bb:
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aO = 0
	Y = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), aO)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if Y != 0 {
		goto bc
	}
	aS = 347
	aT = aO
U:
	cB = m.G1
	Fn2451(m, cB+60338, aS, cB+3214)
	a = m.M
	a1 = 0
	F = aT
	T = c
	goto G
aY:
	ef = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	t = ef
	goto aZ
a0:
	bJ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bJ == -1 {
		ab = t
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto V
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	p = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	if p == 0 {
		e = 343
		goto a
	}
	bM = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[25])))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aL, eh)
	a = m.M
	if K == 0 {
		goto bd
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		u = K
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bN + 1
	u = K
W:
	bQ = 0
	bR = Fn2577(m, p, u)
	a = m.M
	if bQ <= bR {
		goto be
	}
	ac = p
	ad = 343
	ae = bQ
	af = u
	goto N
bd:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bf
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bO, ej)
	a = m.M
	if ek == 0 {
		ab = p
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bP = Fn2454(m, aL)
	a = m.M
	if bP == 0 {
		ab = p
		goto i
	}
	u = bP
	goto W
be:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if bR == 0 {
		goto Q
	}
	bW = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[25])))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[27])))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, el, aM, em)
	a = m.M
	if L == 0 {
		goto bg
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		h = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bX + 1
	h = L
	goto t
bg:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Z
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bY, eo)
	a = m.M
	if ep != 0 {
		goto bh
	}
	e = 344
	goto a
Z:
	bZ = Fn2454(m, aM)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto t
	}
	e = 344
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a7:
	et = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	f = et
	goto a8
bc:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		aS = 348
		aT = aO
		goto U
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = G
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aW = N
		aX = 348
		aY = c
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(ez))) = N
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bk:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	y = m.Env.PyObject_VectorcallMethod(m, eB, b+80, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if y == 0 {
		al = 348
		am = c
		an = q
		goto aD
	}
	eC = m.Env.PyList_Extend(m, q, y)
	a = m.M
	if !(0 <= eC) {
		ag = y
		ah = 348
		ai = c
		aj = q
		goto aC
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cm = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[25])))
	aP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[36])))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aP, eE)
	a = m.M
	if O == 0 {
		goto bl
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		k = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cn + 1
	k = O
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = m.G12
	if eI == eJ {
		goto bm
	}
	cu = b + 84
	P = k
	z = 0
	cv = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	cw = Fn2440(m, P, cu, cv)
	a = m.M
	if z == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if cw != 0 {
		a1 = cw
		F = q
		T = c
		goto G
	}
af:
	aS = 349
	aT = q
	goto U
bl:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bo
	}
	eF = m.G22
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, co, eG)
	a = m.M
	if eH == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cp = Fn2454(m, aP)
	a = m.M
	if cp == 0 {
		goto af
	}
	k = cp
	goto ad
bm:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cq {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq + 1
bp:
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cr + 1
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	cu = b + 80
	P = aQ
	z = aR
	cv = 2
	goto bn
a1:
	eN = m.Env.PyObject_GetAttr(m, h, cC)
	a = m.M
	l = eN
	goto a2
a3:
	if 1073741823 < Z {
		goto ah
	}
	cS = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	cT = m.G1
	Fn2451(m, cT+60338, 344, cT+3214)
	a = m.M
	goto J
a4:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cF + 1
br:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cG + 1
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	A = aV
	Q = aU
	cJ = b + 80
	cK = 2
	goto a5
a6:
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
	i = d
	goto b
az:
	eV = m.Env.PyObject_GetAttr(m, n, cW)
	a = m.M
	o = eV
	goto aA
aR:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3 + 1
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
bu:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	B = a0
	R = aZ
	c7 = b + 80
	c8 = 4
	goto aS
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	i = d
	goto b
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aw, dV, ax, ay, a6, az, a7, aA, a8, aB, a9, aC, dW, dX int32
	var ba, dY, bb, dZ, bc, V, bd, d0, be, d1, bf, W, d2, aD, d3, aE int32
	var X, bg, bh, Y, bi, aF, aG, aH, bj, aI, bk, d4, bl, d5, bm, aJ int32
	var d6, bn, d7, bo, L, d8, bp, bq, d9, ea, eb, p, k, ec, h, d int32
	var ed, ee, ef, br, bs, bt, eg, bu, eh, bv, ei, ej, l, bw, bx, aK int32
	var ek, el, q, by, aL, bz, bA, bB, bC, em, en, eo, ep, bD, bE, bF int32
	var bG, bH, bI, eq, er, bJ, Z, bK, bL, bM, bN, N, es, bO, et, bP int32
	var eu, ev, n, bQ, bR, aM, ew, ex, r, bS, aN, bT, bU, bV, bW, ey int32
	var ez, eA, eB, bX, bY, bZ, b0, b1, b2, O, eC, eD, c, b3, b4, b5 int32
	var eE, aO, eF, P, b6, b7, eG, eH, eI, b8, b9, eJ, eK, ca, aa, cb int32
	var cc, cd, ce, ab, t, eL, cf, eM, cg, eN, eO, u, ch, ci, eP, eQ int32
	var aP, aQ, cj, ck, cl, cm, F, Q, cn, co, cp, ac, cq, cr, cs, ct int32
	var cu, cv, cw, cx, eR, eS, cy, cz, cA, ad, eT, cB, j, aR, ae, i int32
	var v, eU, eV, cC, eW, aS, cD, aT, cE, aU, cF, aV, cG, cH, eX, eY int32
	var eZ, cI, cJ, e0, e1, e2, e3, cK, cL, e4, e5, w, e6, cM, e7, cN int32
	var e8, e9, G, fa, fb, R, S, cO, cP, aW, aX, cQ, cR, af, D, T int32
	var ag, ah, cS, cT, cU, cV, cW, cX, o, ai, cY, cZ, c0, fc, c1, fd int32
	var c2, fe, ff, H, aY, fg, fh, s, c3, c4, c5, c6, c7, c8, fi, fj int32
	var aj, c9, aZ, da, db, dc, dd, de, a0, a1, a2, ak, al, am, df, dg int32
	var dh, x, y, di, dj, dk, a3, a4, a5, dl, z, E, A, B, C, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, e, f, g, dw, I, J, K int32
	var dx, dy, dz, dA, an, dB, dC, ao, dD, dE, ap, dF, dG, aq, dH, dI int32
	var dJ, ar, fk, fl, fm, as, dK, dL, at, dM, dN, au, dO, dP, av, dQ int32
	var dR, dS, U int32
	var dT, fn, fo int64
	_, _, _ = d8, eb, fm
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	aw = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fn = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	if l3 == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto h
	}
	if ax == 0 {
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
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 50602
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27635
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bp = L + 6745
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto ap
	}
	bq = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, L+124861, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at == 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	dS = m.G1
	Fn3457(m, dS+50589, 1320, dS+4472)
	a = m.M
	U = 0
f:
	m.G0 = b + 112
	return U
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 50602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27635
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, ar+124861, b+32)
	a = m.M
	goto h
c:
	ec = m.G18
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == ec {
		goto G
	}
	ed = m.G17
	if p == ed {
		goto G
	}
	ee = m.G5
	if p != ee {
		goto ar
	}
G:
	ef = m.G18
	bt = base.B2i32(p == ef)
as:
	if bt != 0 {
		goto H
	}
	eg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[40])))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bv == 0 {
		goto at
	}
	ei = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	l = ei
au:
	bw = 1324
	if l == 0 {
		du = bw
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
av:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	q = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), aK)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto l
	}
	aL = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		bA = aL
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz
aw:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	bC = 0
	if q == bC {
		e = bC
		f = aK
		g = bw
		goto a
	}
	em = m.G18
	if q == em {
		goto J
	}
	en = m.G17
	if q == en {
		goto J
	}
	eo = m.G5
	if q != eo {
		goto ax
	}
J:
	ep = m.G18
	bF = base.B2i32(q == ep)
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if bF == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bJ = 0
	Z = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if Z != 0 {
		goto aA
	}
	e = 0
	f = bJ
	g = 1325
a:
	dw = m.G1
	Fn3457(m, dw+50589, g, dw+4472)
	a = m.M
	I = e
	J = 0
	K = f
M:
	if K == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		U = J
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		U = J
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		U = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	U = J
	goto f
A:
	aE = 0
	switch l2 + -2 {
	case 0:
		aF = aE
		aG = aE
		goto N
	case 1:
		bh = aE
		goto O
	case 2:
		goto aB
	default:
		goto am
	}
B:
	aC = 0
	dW = m.G1
	dX = Fn3584(m, l3, l1+l2<<2, b+64, aC, b+96, l2, ax, dW+50602, aC)
	a = m.M
	if dX < aC {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba != 0 {
		V = ba
		goto aC
	}
	dY = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bb {
		goto aD
	}
	dZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb + 1
aD:
	bc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	V = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd != 0 {
		W = bd
		goto aE
	}
	d0 = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < be {
		goto aF
	}
	d1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(d1))) = be + 1
aF:
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	W = bf
aE:
	if 1 < uint32(l2) {
		p = V
		k = W
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d2 == 0 {
		dJ = l2
		goto F
	}
	aD = l2 + 1
	if aD == 2 {
		p = V
		k = W
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+96+aD<<2)))
	if d3 == 0 {
		dJ = aD
		goto F
	}
	p = V
	k = W
	goto c
C:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto B
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto C
E:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto D
al:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto E
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aF != 0 {
		aJ = aF
		goto aM
	}
	d4 = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bl {
		goto aN
	}
	d5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d5))) = bl + 1
aN:
	bm = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	aJ = bm
aM:
	if aG != 0 {
		p = aJ
		k = aG
		goto c
	}
	d6 = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bn {
		goto aO
	}
	d7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(d7))) = bn + 1
aO:
	bo = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	p = aJ
	k = bo
	goto c
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aF = Y
	aG = bh
	goto N
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bh = X
	goto O
an:
	bp = L + 7219
	goto ao
ap:
	bq = 2
	goto aq
ar:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if br <= bs {
		bt = bs
		goto as
	}
	e = 0
	f = br
	g = 1324
	goto a
I:
	dv = 0
	e = dv
	f = dv
	g = du
	goto a
P:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	e = dq
	f = dr
	g = ds
	goto a
d:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if C == 0 {
		e = z
		f = A
		g = B
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		e = z
		f = A
		g = B
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dq = z
	dr = A
	ds = B
	dt = C
	goto P
r:
	dl = 0
	z = dl
	E = a3
	A = a4
	B = a5
	C = dl
	goto d
b:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < dj {
		I = x
		J = di
		K = y
		goto M
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = x
	J = dk
	K = y
	goto M
R:
	dh = 0
	x = dh
	y = dh
	goto b
S:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		e = ak
		f = c
		g = al
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg == 0 {
		dq = ak
		dr = c
		ds = al
		dt = am
		goto P
	}
	e = ak
	f = c
	g = al
	goto a
s:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = a0
	y = a2
	goto b
H:
	es = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[40])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bP == 0 {
		goto aR
	}
	eu = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, h, bO)
	a = m.M
	n = eu
aS:
	bQ = 1326
	if n == 0 {
		du = bQ
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bR + 1
aT:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	r = m.Env.PyObject_VectorcallMethod(m, ex, b+64, int32(-2147483647), aM)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto t
	}
	aN = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		bU = aN
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT
aU:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bW = 0
	if r == bW {
		e = bW
		f = aM
		g = bQ
		goto a
	}
	ey = m.G18
	if r == ey {
		goto T
	}
	ez = m.G17
	if r == ez {
		goto T
	}
	eA = m.G5
	if r != eA {
		goto aV
	}
T:
	eB = m.G18
	bZ = base.B2i32(r == eB)
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bZ == 0 {
		goto aX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
aY:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483647), O)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if c != 0 {
		goto aZ
	}
	e = O
	f = 0
	g = 1327
	goto a
at:
	ej = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	l = ej
	goto au
ax:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bD <= bE {
		bF = bE
		goto ay
	}
	a3 = q
	a4 = bD
	a5 = 1324
	goto r
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	N = 0
	if bN == N {
		a0 = N
		a1 = Z
		a2 = N
		goto s
	}
	x = N
	y = N
	goto b
aR:
	ev = m.Env.PyObject_GetAttr(m, h, bO)
	a = m.M
	n = ev
	goto aS
aV:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aW
	}
	a3 = r
	a4 = bX
	a5 = 1326
	goto r
u:
	eL = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[45])))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cg == 0 {
		goto a0
	}
	eN = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, t, cf)
	a = m.M
	u = eN
a1:
	if u != 0 {
		goto a2
	}
	ak = 0
	al = 1328
	am = t
	goto S
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ca = 0
	aa = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483645), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if aa != 0 {
		goto a4
	}
	e = 0
	f = ca
	g = 1335
	goto a
aZ:
	b5 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	eF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aO, eF)
	a = m.M
	if P == 0 {
		goto a5
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		t = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b6 + 1
	t = P
	goto u
a5:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto X
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b7, eH)
	a = m.M
	if eI != 0 {
		goto a6
	}
	e = O
	f = c
	g = 1328
	goto a
X:
	b8 = Fn3476(m, aO)
	a = m.M
	if b8 != 0 {
		t = b8
		goto u
	}
	e = O
	f = c
	g = 1328
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	ab = 0
	if ce != 0 {
		x = ab
		y = ab
		goto b
	}
	a0 = ab
	a1 = aa
	a2 = ab
	goto s
a0:
	eO = m.Env.PyObject_GetAttr(m, t, cf)
	a = m.M
	u = eO
	goto a1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = m.G12
	if eP == eQ {
		goto a7
	}
	F = 0
	Q = u
	cn = b + 68
	co = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cp = 0
	ac = Fn3468(m, Q, cn, co, cp)
	a = m.M
	if F == cp {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cu = 0
	if ac != 0 {
		goto a9
	}
	e = cu
	f = c
	g = 1328
	goto a
a7:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj + 1
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
bb:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	F = aQ
	Q = aP
	cn = b + 64
	co = 2
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G14
	if cx == eR {
		goto bc
	}
	eS = m.G13
	if cx != eS {
		goto bd
	}
bc:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		j = c
		aR = cy
		ae = cy
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
	cA = 0
	j = c
	aR = cA
	ae = cA
ac:
	i = 0
	v = aR
w:
	if ae != 0 {
		goto be
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G14
	cC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eU != eV {
		goto bf
	}
	if cC <= v {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(eW+v<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cD < 1073741824 {
		aU = aS
		cF = cD
		goto ad
	}
	aV = aS
ae:
	o = aV
	ai = v + 1
bg:
	if i == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bh:
	fc = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[49])))
	fd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if c2 == 0 {
		goto bi
	}
	fe = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, o, c1)
	a = m.M
	H = fe
bj:
	aY = 1330
	if H != 0 {
		goto bk
	}
	z = o
	E = j
	A = c
	B = aY
	C = d
	goto d
bd:
	ad = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ad == 0 {
		e = cu
		f = c
		g = 1329
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cB != 0 {
		j = ad
		aR = -1
		ae = cB
		goto ac
	}
	a3 = ad
	a4 = c
	a5 = 1329
	goto r
g:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	e0 = m.G18
	if k == e0 {
		goto ag
	}
	e1 = m.G17
	if k == e1 {
		goto ag
	}
	e2 = m.G5
	if k != e2 {
		goto bl
	}
ag:
	e3 = m.G18
	cL = base.B2i32(k == e3)
bm:
	if cL == 0 {
		x = i
		y = c
		goto b
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[50])))
	w = Fn3465(m, e5)
	a = m.M
	if w != 0 {
		goto bn
	}
	e = i
	f = c
	g = 1333
	goto a
be:
	cG = m.T0[ae].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cG != 0 {
		o = cG
		ai = v
		goto bg
	}
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto g
	}
	eX = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn3495(m, cH, eY)
	a = m.M
	if eZ != 0 {
		goto bo
	}
	z = i
	E = j
	A = c
	B = 1329
	C = 0
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
	aV = aU
	goto ae
bf:
	if cC <= v {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+16+v<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cE {
		aV = aT
		goto ae
	}
	aU = aT
	cF = cE
	goto ad
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bl:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bm
	}
	e = i
	f = c
	g = 1332
	goto a
bn:
	e6 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[40])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cN == 0 {
		goto bp
	}
	e8 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, h, cM)
	a = m.M
	G = e8
bq:
	if G != 0 {
		goto br
	}
	ak = i
	al = 1333
	am = w
	goto S
bp:
	e9 = m.Env.PyObject_GetAttr(m, h, cM)
	a = m.M
	G = e9
	goto bq
br:
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fb = m.G12
	if fa == fb {
		goto bs
	}
	af = -2147483646
	D = w
	T = 0
	ag = b + 68
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ah = Fn3468(m, D, ag, af, 0)
	a = m.M
	Fn3438(m, T)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if ah != 0 {
		goto bt
	}
	e = i
	f = c
	g = 1333
	goto a
bs:
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cO + 1
bu:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cP + 1
bv:
	aW = 3
	aX = b + 64
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	af = aW
	D = R
	T = S
	ag = aX
	goto y
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		x = i
		y = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX == 0 {
		a0 = i
		a1 = ah
		a2 = c
		goto s
	}
	x = i
	y = c
	goto b
bi:
	ff = m.Env.PyObject_GetAttr(m, o, c1)
	a = m.M
	H = ff
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c7 = 0
	if s == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aj = m.Env.PyObject_VectorcallMethod(m, fj, b+64, int32(-2147483644), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto z
	}
	aZ = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		db = aZ
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto z
	}
	db = da
bx:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aj == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		i = o
		v = ai
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		i = o
		v = ai
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = o
	v = ai
	goto w
}
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dF, b, dG, aA, aB, bm, dH, dI, C, ai, dJ, dK, dL, aj, bn int32
	var aC, D, dM, aD, E, dN, bo, aE, ak, dO, dP, dQ, bp, bq, br, aF int32
	var bs, dR, F, i, j, bt, dS, aG, dT, N, bu, bv, dU, dV, dW, bw int32
	var o, dX, bx, dY, by, dZ, d0, r, al, bz, d1, d2, aH, aI, bA, bB int32
	var bC, bD, O, bE, J, bF, s, bG, bH, bI, bJ, d3, bK, d4, bL, d5 int32
	var d6, f, am, bM, h, d7, aJ, bN, d8, P, aK, bO, aL, bP, bQ, bR int32
	var bS, Q, bT, aM, aN, aO, d9, ea, aP, bU, eb, ec, ed, ee, aQ, bV int32
	var bW, bX, bY, ef, eg, R, bZ, an, S, b0, b1, b2, eh, b3, b4, aR int32
	var t, b5, T, w, b6, b7, b8, b9, ca, cb, cc, cd, aS, U, ei, G int32
	var x, ej, ce, ek, el, em, en, eo, aT, cf, cg, aU, ep, ch, aV, ci int32
	var eq, er, aW, es, ao, cj, ap, ck, cl, et, aX, cm, eu, ev, V, cn int32
	var aq, co, cp, cq, cr, cs, ct, cu, ar, cv, cw, cx, cy, cz, cA, cB int32
	var cC, c, k, cD, ew, aY, ex, W, cE, cF, ey, ez, eA, cG, p, eB int32
	var cH, eC, cI, eD, eE, d, as, cJ, X, eF, eG, e, cK, eH, eI, aZ int32
	var cL, eJ, cM, cN, a0, u, eK, eL, eM, eN, eO, at, cO, cP, eP, cQ int32
	var eQ, Y, a1, cR, a2, cS, cT, cU, cV, Z, a3, cW, a4, a5, a6, eR int32
	var eS, a7, cX, eT, eU, eV, eW, eX, cY, eY, eZ, cZ, e0, e1, e2, e3 int32
	var e4, c0, e5, e6, e7, e8, a8, v, e9, fa, fb, fc, fd, au, c1, c2 int32
	var y, c3, c4, c5, fe, ff, aa, c6, av, aw, g, c7, c8, c9, da, a9 int32
	var l, fg, ba, db, fh, ab, bb, dc, bc, dd, de, df, dg, ac, dh, bd int32
	var be, bf, fi, fj, bg, di, fk, fl, fm, fn, bh, fo, fp, ad, dj, ax int32
	var ae, dk, dl, dm, fq, dn, do, bi, z, dp, af, dq, dr, A, ds, dt int32
	var K, H, I, du, dv, dw, dx, dy, dz, B, dA, fr, bj, ay, bk, dB int32
	var q, n, az, dC, dD, dE, ag, ah int32
	var fs int64
	var ft, fu, L float64
	_, _ = dL, dQ
	bl = 0
	dF = m.G0
	b = dF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	dG = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	if l3 == bl {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 58146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 125320
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ak+124861, b)
	a = m.M
f:
	dE = m.G1
	Fn3790(m, dE+58134, 23, dE+1905)
	a = m.M
	ag = 0
	ah = b
k:
	m.G0 = ah + 64
	return ag
L:
	bt = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[54])))
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[55])))
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aG, dT)
	a = m.M
	if N == 0 {
		goto ap
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		o = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bu + 1
	o = N
M:
	dX = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[56])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if by == 0 {
		goto aq
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, o, bx)
	a = m.M
	r = dZ
ar:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto as
	}
	if 1073741823 < al {
		goto N
	}
	bz = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G12
	if d1 == d2 {
		goto at
	}
	O = r
	bE = -2147483647
	J = 0
	bF = b + 60
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	s = Fn3820(m, O, bF, bE)
	a = m.M
	if J == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if s == 0 {
		goto b
	}
	d3 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[57])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bL == 0 {
		goto av
	}
	d5 = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, s, bK)
	a = m.M
	f = d5
aw:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto ax
	}
	if 1073741823 < am {
		goto P
	}
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	h = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if h == 0 {
		goto j
	}
	d7 = m.G5
	if h == d7 {
		goto Q
	}
	aJ = 0
	if h == f {
		S = aJ
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G26
	if bN != d8 {
		goto ay
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != aK {
		goto az
	}
	Q = int32(uint32(P) >> 3)
aA:
	if Q == 0 {
		S = aJ
		goto l
	}
	if Q == 1 {
		goto aB
	}
	bT = Q<<2 + 8
	aM = h + bT
	aN = Q
	aO = f + bT
aC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = d9 - ea
	if uint32(aN) < 2 {
		R = aP
		goto R
	}
	bU = -4
	if aP == 0 {
		aM = aM + bU
		aN = aN + -1
		aO = aO + bU
		goto aC
	}
	R = aP
R:
	if R == 0 {
		S = aJ
		goto l
	}
	if P&2 != 0 {
		goto aD
	}
	bZ = R
aE:
	an = bZ
u:
	S = base.B2i32(0 < an)
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if S == 0 {
		goto aF
	}
	b2 = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if b2 == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = eh
	t = b2
aG:
	if 1073741823 < aR {
		goto T
	}
	b5 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	if T == 1073741823 {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		w = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = t
m:
	if i == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if j == 0 {
		c = w
		k = b
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		c = w
		k = b
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		c = w
		k = b
		goto g
	}
	cC = w
aH:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = cC
	k = b
g:
	cD = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[54])))
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	ex = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aY, ex)
	a = m.M
	if W == 0 {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		p = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cE + 1
	p = W
U:
	eB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[59])))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cI == 0 {
		goto aJ
	}
	eD = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, p, cH)
	a = m.M
	d = eD
aK:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto aL
	}
	if 1073741823 < as {
		goto V
	}
	cJ = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G10
	eG = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[60])))
	if X != eF {
		goto aM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G10
	if cK != eH {
		goto aN
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(ft, fu) == 0 {
		goto c
	}
	g = 1
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if g != 0 {
		goto aO
	}
	A = c
x:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if ds <= 1073741823 {
		goto aP
	}
	q = A
	n = k
h:
	az = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if az == 0 {
		ag = q
		ah = n
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		ag = q
		ah = n
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		ag = q
		ah = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ag = q
	ah = n
	goto k
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aS:
	dR = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	i = aF
	j = dR
	goto L
aT:
	if C == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
y:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aD = dM
aU:
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	if E == 0 {
		goto aV
	}
	dN = m.G5
	if E != dN {
		goto aQ
	}
aV:
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bo != 0 {
		aD = bo
		goto aU
	}
	aE = 0
	F = aE
	i = aE
	j = aE
	goto L
J:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aC = aj
	goto y
K:
	dH = m.G1
	dI = Fn3872(m, l3, l1+l2<<2, b+56, b+52, l2, aA, dH+58146)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dI < 0 {
		goto aT
	}
	if l2 != 0 {
		aC = C
		goto y
	}
	if C != 0 {
		aC = C
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 58146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 125320
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ai+124861, b+32)
	a = m.M
	goto f
an:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	goto K
b:
	U = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ei = m.G42
	if U == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(U)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ei)))
	if G != x {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = 0
	ap = U
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	et = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[61])))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		V = aX
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[61])))
	V = ev
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = F
	if aq == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if j == 0 {
		c = V
		k = b
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		c = V
		k = b
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct == 0 {
		cC = V
		goto aH
	}
	c = V
	k = b
	goto g
ap:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a1
	}
	dU = m.G22
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bv, dV)
	a = m.M
	if dW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bw = Fn3802(m, aG)
	a = m.M
	if bw == 0 {
		goto b
	}
	o = bw
	goto M
aq:
	d0 = m.Env.PyObject_GetAttr(m, o, bx)
	a = m.M
	r = d0
	goto ar
C:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto b
j:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto b
	}
	aS = f
	goto C
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ef - eg
	goto R
as:
	if 1073741823 < al {
		goto b
	}
	bY = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto b
	}
	aS = o
	goto C
at:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bA + 1
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
a3:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	O = aH
	bE = 2
	J = aI
	bF = b + 56
	goto au
av:
	d6 = m.Env.PyObject_GetAttr(m, s, bK)
	a = m.M
	f = d6
	goto aw
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ax:
	if 1073741823 < am {
		goto b
	}
	bV = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV == 0 {
		aS = s
		goto C
	}
	goto b
Y:
	if aQ < 0 {
		goto a4
	}
	S = aQ
	goto l
Q:
	ed = m.Env.PyObject_RichCompare(m, h, f, int32(4))
	a = m.M
	ee = Fn3874(m, ed)
	a = m.M
	aQ = ee
	goto Y
ay:
	eb = m.G10
	if bN != eb {
		goto Q
	}
	ec = Fn3873(m, h, f)
	a = m.M
	aQ = ec
	goto Y
az:
	bO = 3
	aL = P & bO
	bP = aK & bO
	if !(uint32(aL) <= uint32(bP)) {
		an = -1
		goto u
	}
	if !(uint32(bP) <= uint32(aL)) {
		an = 1
		goto u
	}
	bQ = 3
	bR = int32(uint32(P) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aK)>>(uint(bQ)%32))) * (1 - aL)
	if bS != 0 {
		an = bS
		goto u
	}
	Q = bR
	goto aA
aD:
	bZ = 0 - R
	goto aE
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b3 <= 1073741823) {
		w = f
		goto m
	}
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	aR = b4
	t = f
	goto aG
n:
	cu = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = F
	if ar == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cB = m.G1
	Fn3790(m, cB+58134, 32, cB+1905)
	a = m.M
	q = 0
	n = b
	goto h
aY:
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if ce&67108864 == 0 {
		goto a5
	}
	ek = Fn3796(m, G, x)
	a = m.M
	aW = ek
Z:
	if aW == 0 {
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ao = es
aa:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cj
	if ao == cj {
		goto z
	}
	ap = ao
	goto aZ
a5:
	el = *(*int32)(unsafe.Add(a, uint32(G)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto o
	}
	if -1 < ce {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if en&1073741824 == 0 {
		goto o
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if eo&64 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if aT == 0 {
		goto a6
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cf < 1 {
		goto n
	}
	cg = cf
	aU = aT + 16
a7:
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ep == x {
		ao = U
		goto aa
	}
	ch = cg + -1
	if ch == 0 {
		goto n
	}
	cg = ch
	aU = aU + 4
	goto a7
o:
	er = m.Env.PyErr_GivenExceptionMatches(m, G, x)
	a = m.M
	aW = er
	goto Z
a6:
	aV = G
a8:
	if aV == 0 {
		goto a9
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if ci != x {
		aV = ci
		goto a8
	}
	ao = U
	goto aa
a9:
	eq = m.G24
	aW = base.B2i32(x == eq)
	goto Z
ab:
	if 1073741823 < bj {
		q = ay
		n = k
		goto h
	}
	dB = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dB
	if dB != 0 {
		q = ay
		n = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	q = ay
	n = k
	goto h
d:
	dA = m.G1
	Fn3790(m, dA+58134, B, dA+1905)
	a = m.M
	if c != 0 {
		goto ba
	}
	q = 0
	n = k
	goto h
aI:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ac
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cF, ez)
	a = m.M
	if eA != 0 {
		goto bb
	}
	B = 37
	goto d
ac:
	cG = Fn3802(m, aY)
	a = m.M
	if cG != 0 {
		p = cG
		goto U
	}
	B = 37
	goto d
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aJ:
	eE = m.Env.PyObject_GetAttr(m, p, cH)
	a = m.M
	d = eE
	goto aK
ad:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	B = dz
	goto d
p:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if H == 0 {
		B = I
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		B = I
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		B = I
		goto d
	}
	dy = H
	dz = I
	goto ad
c:
	g = 0
	goto a
q:
	K = d
	H = aw
	I = 37
	goto p
r:
	g = int32(uint32(av) >> 31)
	goto a
G:
	if aa == 0 {
		g = a3
		goto a
	}
	if Y&2 != 0 {
		goto bc
	}
	c6 = aa
bd:
	av = c6
	goto r
be:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = fe - ff
	goto G
aL:
	if as <= 1073741823 {
		goto bf
	}
	B = 37
	goto d
af:
	g = int32(uint32(cY) >> 31)
	goto a
e:
	c3 = 0
	if y < c3 {
		aw = c3
		goto q
	}
	g = y
	goto a
i:
	a8 = 0
	v = m.Env.PyObject_RichCompare(m, d, e, a8)
	a = m.M
	if v == a8 {
		aw = a8
		goto q
	}
	e9 = m.G18
	if v == e9 {
		goto ag
	}
	fa = m.G17
	if v == fa {
		goto ag
	}
	fb = m.G5
	if v != fb {
		goto bg
	}
ag:
	fc = m.G18
	au = base.B2i32(v == fc)
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		y = au
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		y = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	y = au
	goto e
aM:
	eP = m.G26
	if X != eP {
		goto bi
	}
	if d == e {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G26
	if cQ != eQ {
		goto bj
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != a1 {
		goto bk
	}
	Z = int32(uint32(Y) >> 3)
bl:
	a3 = 0
	if Z == a3 {
		g = a3
		goto a
	}
	if Z == 1 {
		goto be
	}
	cW = Z<<2 + 8
	a4 = Z
	a5 = e + cW
	a6 = d + cW
bm:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = eR - eS
	if uint32(a4) < 2 {
		aa = a7
		goto G
	}
	cX = -4
	if a7 == 0 {
		a4 = a4 + -1
		a5 = a5 + cX
		a6 = a6 + cX
		goto bm
	}
	aa = a7
	goto G
aN:
	eI = m.G26
	if cK != eI {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aZ) {
		goto bn
	}
	cL = 1
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(eJ*(cL-aZ&3))) != 0 {
		g = cL
		goto a
	}
	goto c
bn:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bo
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto c
	}
	g = 1
	goto a
bo:
	cM = aZ & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bp
	}
	cN = 1
	if uint32(cN) < uint32(cM) {
		goto c
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		g = cN
		goto a
	}
bq:
	a0 = 0
	u = m.Env.PyObject_RichCompare(m, d, e, a0)
	a = m.M
	if u == a0 {
		aw = a0
		goto q
	}
	eK = m.G18
	if u == eK {
		goto ah
	}
	eL = m.G17
	if u == eL {
		goto ah
	}
	eM = m.G5
	if u != eM {
		goto br
	}
ah:
	eN = m.G18
	at = base.B2i32(u == eN)
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		y = at
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		y = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = at
	goto e
bp:
	if cM == 0 {
		g = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bq
br:
	eO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	at = eO
	goto bs
bi:
	eV = m.G27
	if X != eV {
		goto bt
	}
	if d == e {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = m.G27
	if eW != eX {
		goto i
	}
	cY = m.Env.PyUnicode_Compare(m, d, e)
	a = m.M
	if cY != -1 {
		goto af
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto af
	}
	aw = 0
	goto q
bj:
	eT = m.G10
	if cQ != eT {
		goto i
	}
	eU = Fn3875(m, d, e)
	a = m.M
	y = eU
	goto e
bk:
	cR = 3
	a2 = Y & cR
	cS = a1 & cR
	if !(uint32(a2) <= uint32(cS)) {
		av = -1
		goto r
	}
	if !(uint32(cS) <= uint32(a2)) {
		av = 1
		goto r
	}
	cT = 3
	cU = int32(uint32(Y) >> (uint(cT) % 32))
	cV = (cU - int32(uint32(a1)>>(uint(cT)%32))) * (1 - a2)
	if cV != 0 {
		av = cV
		goto r
	}
	Z = cU
	goto bl
bt:
	eZ = m.G31
	if X != eZ {
		goto bu
	}
	if d == e {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G31
	if cZ != e0 {
		goto bv
	}
	e1 = Fn3876(m, d, e)
	a = m.M
	g = e1
	goto a
bu:
	e4 = m.G32
	if X != e4 {
		goto i
	}
	if d == e {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = m.G32
	if c0 != e5 {
		goto bw
	}
	e6 = Fn3878(m, d, e)
	a = m.M
	g = e6
	goto a
bv:
	e2 = m.G32
	if cZ != e2 {
		goto i
	}
	e3 = Fn3877(m, d, e)
	a = m.M
	g = e3
	goto a
bw:
	e7 = m.G31
	if c0 != e7 {
		goto i
	}
	e8 = Fn3879(m, d, e)
	a = m.M
	g = e8
	goto a
bg:
	fd = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fd
	goto bh
bf:
	c4 = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	c5 = 37
	if c4 != 0 {
		B = c5
		goto d
	}
	dy = p
	dz = c5
	goto ad
bc:
	c6 = 0 - aa
	goto bd
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bx:
	da = 0
	a9 = 38
	l = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if l == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fg = m.G5
	if l == fg {
		goto ai
	}
	ba = 0
	if l == c {
		ae = ba
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G26
	if db != fh {
		goto by
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != bb {
		goto bz
	}
	ac = int32(uint32(ab) >> 3)
bA:
	if ac == 0 {
		ae = ba
		goto s
	}
	if ac == 1 {
		goto bB
	}
	dh = ac<<2 + 8
	bd = ac
	be = l + dh
	bf = c + dh
bC:
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	fj = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = fi - fj
	if uint32(bd) < 2 {
		ad = bg
		goto aj
	}
	di = -4
	if bg == 0 {
		bd = bd + -1
		be = be + di
		bf = bf + di
		goto bC
	}
	ad = bg
aj:
	if ad == 0 {
		ae = ba
		goto s
	}
	if ab&2 != 0 {
		goto bD
	}
	dj = ad
bE:
	ax = dj
H:
	ae = int32(uint32(ax) >> 31)
s:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	if ae == 0 {
		goto bF
	}
	dm = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if dm == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = fq
	z = dm
bG:
	if 1073741823 < bi {
		goto al
	}
	dp = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	if af == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		A = z
		goto x
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		A = z
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = z
	goto x
bB:
	fo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = fo - fp
	goto aj
am:
	if 0 <= bh {
		ae = bh
		goto s
	}
	K = c
	H = l
	I = a9
	goto p
ai:
	fm = m.Env.PyObject_RichCompare(m, l, c, int32(0))
	a = m.M
	fn = Fn3874(m, fm)
	a = m.M
	bh = fn
	goto am
by:
	fk = m.G10
	if db != fk {
		goto ai
	}
	fl = Fn3875(m, l, c)
	a = m.M
	bh = fl
	goto am
bz:
	dc = 3
	bc = ab & dc
	dd = bb & dc
	if !(uint32(bc) <= uint32(dd)) {
		ax = -1
		goto H
	}
	if !(uint32(dd) <= uint32(bc)) {
		ax = 1
		goto H
	}
	de = 3
	df = int32(uint32(ab) >> (uint(de) % 32))
	dg = (df - int32(uint32(bb)>>(uint(de)%32))) * (1 - bc)
	if dg != 0 {
		ax = dg
		goto H
	}
	ac = df
	goto bA
bD:
	dj = 0 - ad
	goto bE
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dn <= 1073741823) {
		q = c
		n = k
		goto h
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	bi = do
	z = c
	goto bG
aP:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	bj = dt
	ay = A
	bk = A
	goto ab
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = fr
	ay = 0
	bk = c
	goto ab
}
func Fn6120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dB, b, aV, d, dC, as, dD, N, aW, aX, dE, dF, dG, aY, r, dH int32
	var dI, at, au, aZ, a0, a1, a2, O, a3, A, a4, e, a5, a6, a7, a8 int32
	var P, av, dJ, dK, dL, dM, aw, a9, ba, bb, bc, aj, bd, dN, dO, dP int32
	var be, dQ, f, ax, ak, dR, bf, dS, bg, dT, dU, j, bh, bi, bj, bk int32
	var dV, dW, dX, dY, h, bl, bm, dZ, d0, d1, ay, az, bn, bo, bp, bq int32
	var B, Q, br, bs, d2, R, bt, bu, bv, bw, bx, d3, d4, aA, aB, by int32
	var bz, bA, bB, C, bC, bD, S, bE, bF, bG, bH, bI, bJ, bK, bL, d5 int32
	var aC, d6, T, bM, bN, d7, d8, d9, bO, s, ea, eb, aD, aE, bP, bQ int32
	var bR, bS, D, bT, U, bU, c, bV, bW, bX, bY, E, ec, bZ, ed, ee int32
	var k, b0, ef, eg, eh, ei, b1, b2, ej, ek, b3, aF, b4, b5, b6, el int32
	var b7, em, b8, en, eo, y, b9, ep, eq, er, es, ca, et, eu, cb, al int32
	var cc, cd, ev, ew, ce, ex, cf, ey, i, cg, ez, aG, eA, V, ch, ci int32
	var eB, eC, eD, cj, t, eE, ck, cl, cm, aH, F, eF, eG, aI, aJ, cn int32
	var co, cp, cq, G, cr, W, cs, w, ct, cu, cv, cw, cx, cy, eH, cz int32
	var eI, aK, eJ, X, cA, cB, eK, eL, eM, cC, g, am, cD, eN, eO, eP int32
	var eQ, cE, eR, cF, eS, eT, H, eU, eV, aL, aM, cG, cH, cI, cJ, cK int32
	var Y, I, cL, Z, cM, cN, cO, cP, cQ, cR, cS, z, cT, eW, eX, eY int32
	var cU, eZ, e0, an, cV, cW, cX, cY, ao, ap, cZ, e1, e2, e3, c0, e4 int32
	var x, e5, e6, aN, aO, c1, c2, c3, c4, aa, c5, J, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, e7, e8, e9, K, L, dg, dh, di, dj, ab int32
	var aq, dk, dl, dm, fa, fb, fc, dn, fd, aP, do, fe, ff, ac, ar, dp int32
	var dq, aQ, aR, u, v, aS, aT, aU, dr, l, n, o, p, q, ds, ad int32
	var ae, af, ag, ah, dt, du, dv, dw, dx, dy, dz, dA, ai int32
	_, _, _, _, _, _, _, _ = dP, eh, er, eP, eY, e3, e9, fc
	dB = m.G0
	b = dB - 128
	m.G0 = b
	aV = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[62])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[63])))
	dD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dC, as, dD)
	a = m.M
	if N == 0 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		r = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
	r = N
v:
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G12
	if dH == dI {
		goto an
	}
	O = r
	a3 = b + 120
	A = 0
	a4 = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	e = Fn5687(m, O, a3, a4)
	a = m.M
	if A == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = 0
	av = 2358
	if e == P {
		u = P
		v = av
		goto b
	}
	dJ = m.G18
	if e == dJ {
		goto x
	}
	dK = m.G17
	if e == dK {
		goto x
	}
	dL = m.G5
	if e != dL {
		goto ap
	}
x:
	dM = m.G18
	ba = base.B2i32(e == dM)
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if ba == 0 {
		goto ar
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto as
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd + 78638
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, bd+62705, b+96)
	a = m.M
	u = P
	v = 2359
b:
	aS = u
	aT = 0
	aU = v
z:
	dr = 0
	l = aS
	n = dr
	o = aT
	p = dr
	q = aU
a:
	ds = m.G1
	Fn5700(m, ds+42257, q, ds+3818)
	a = m.M
	ad = l
	ae = 0
	af = n
	ag = o
	ah = p
at:
	if af == 0 {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = du
	if du != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	if ah == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	if ag == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if ad == 0 {
		ai = ae
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		ai = ae
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ai = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ai = ae
c:
	m.G0 = b + 128
	return ai
A:
	u = 0
	v = 2358
	goto b
am:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto au
	}
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, aX, dF)
	a = m.M
	if dG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aY = Fn5703(m, as)
	a = m.M
	if aY == 0 {
		goto A
	}
	r = aY
	goto v
an:
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	O = at
	a3 = b + 116
	A = au
	a4 = 2
	goto ao
j:
	u = aR
	v = 2361
	goto b
k:
	l = aQ
	n = c
	o = 0
	p = i
	q = 2372
	goto a
l:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
C:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	l = 0
	n = c
	o = w
	p = i
	q = 2374
	goto a
E:
	l = ao
	n = c
	o = w
	p = i
	q = 2377
	goto a
F:
	aS = 0
	aT = aw
	aU = av
	goto z
d:
	l = E
	n = ac
	o = 0
	p = ac
	q = ar
	goto a
ax:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm + 61986
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dm+62705, b+16)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	fd = m.G5
	aP = 2366
	if 1073741823 < dn {
		ac = fd
		ar = aP
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	fe = m.G5
	if do != 0 {
		ac = fe
		ar = aP
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ff = m.G5
	ac = ff
	ar = aP
	goto d
m:
	if f == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	ab = 0
	aq = 2359
	if K == ab {
		u = ab
		v = aq
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		u = ab
		v = aq
		goto b
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		u = ab
		v = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = ab
	v = aq
	goto b
G:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = df + 57040
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, df+62705, b+112)
	a = m.M
	K = de
	L = ax
	goto m
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aS = 0
	aT = aw
	aU = av
	goto z
ap:
	aw = 0
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a9 < aw {
		goto ay
	}
	ba = a9
	goto aq
ar:
	bL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[62])))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[64])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aC, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		s = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	s = T
H:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G12
	if ea == eb {
		goto aA
	}
	D = 0
	bT = b + 120
	U = s
	bU = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	c = Fn5687(m, U, bT, bU)
	a = m.M
	if D == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	E = 0
	if c == E {
		aR = E
		goto j
	}
	ec = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bZ {
		goto aC
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bZ + 1
aC:
	ee = m.G5
	if c != ee {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto aD
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 57040
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, b0+62705, b)
	a = m.M
	ei = m.G5
	ac = ei
	ar = 2366
	goto d
as:
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		f = aj
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = dQ
aE:
	ax = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == ax {
		de = ax
		goto G
	}
	dR = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[65])))
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bg == 0 {
		goto aF
	}
	dT = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, ak, bf)
	a = m.M
	j = dT
aG:
	if j == 0 {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bj == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto L
	}
	dV = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	h = dV
M:
	if h != 0 {
		goto aH
	}
	K = 0
	L = j
	goto m
aF:
	dU = m.Env.PyObject_GetAttr(m, ak, bf)
	a = m.M
	j = dU
	goto aG
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G12
	if d3 == d4 {
		goto aJ
	}
	C = 0
	bC = -2147483647
	bD = b + 120
	S = f
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bE = Fn5687(m, S, bD, bC)
	a = m.M
	if C == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	if bE != 0 {
		ai = bE
		goto c
	}
	u = 0
	v = 2359
	goto b
K:
	bx = 0
	K = bx
	L = bx
	goto m
L:
	if bi == 0 {
		goto aL
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if dW != 0 {
		dX = Fn5704(m, j, l1)
		a = m.M
		h = dX
		goto M
	}
aL:
	dY = Fn5705(m, j, l1)
	a = m.M
	h = dY
	goto M
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ == 0 {
		de = h
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aM
	}
	B = 0
	Q = h
	br = b + 120
	bs = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	R = Fn5687(m, Q, br, bs)
	a = m.M
	if B == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R != 0 {
		goto aI
	}
	goto K
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	B = az
	Q = ay
	br = b + 116
	bs = 3
	goto aN
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	C = aB
	bC = 2
	bD = b + 116
	S = aA
	goto aK
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aS
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bN, d8)
	a = m.M
	if d9 == 0 {
		aR = P
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bO = Fn5703(m, aC)
	a = m.M
	if bO == 0 {
		aR = P
		goto j
	}
	s = bO
	goto H
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ + 1
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	D = aE
	bT = b + 116
	U = aD
	bU = 2
	goto aB
e:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[62])))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[66])))
	eA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aG, eA)
	a = m.M
	if V == 0 {
		goto aV
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
	t = V
U:
	eE = m.G5
	if c == eE {
		goto aW
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck < 1073741824 {
		cm = ck
		aH = c
		goto V
	}
	F = c
W:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eG = m.G12
	if eF == eG {
		goto aX
	}
	G = 0
	cr = b + 120
	W = t
	cs = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	w = Fn5687(m, W, cr, cs)
	a = m.M
	if G == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	if w != 0 {
		goto aZ
	}
	aQ = 0
	goto k
J:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto a0
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9 + 57040
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+62705, b+32)
	a = m.M
	es = m.G5
	l = E
	n = c
	o = 0
	p = es
	q = 2369
	goto a
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b2 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	b3 = 0
	aF = m.Env.PyObject_VectorcallMethod(m, ek, b+116, int32(-2147483645), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	b6 = m.G5
	if aF == 0 {
		l = 0
		n = b6
		o = b3
		p = b6
		q = 2366
		goto a
	}
	el = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < b7 {
		goto aa
	}
	em = m.G5
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = b8
	if b8 != 0 {
		goto aa
	}
	en = m.G5
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aa:
	eo = m.G5
	if aF != eo {
		i = aF
		goto e
	}
	goto J
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cb = 0
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+116, int32(-2147483645), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	ev = m.G5
	if al == 0 {
		l = 0
		n = c
		o = cb
		p = ev
		q = 2369
		goto a
	}
	ew = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ce {
		i = al
		goto e
	}
	ex = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = cf
	if cf != 0 {
		i = al
		goto e
	}
	ey = m.G5
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	i = al
	goto e
aV:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a3
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		aQ = E
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cj = Fn5703(m, aG)
	a = m.M
	if cj == 0 {
		aQ = E
		goto k
	}
	t = cj
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
	F = aH
	goto W
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		F = l1
		goto W
	}
	cm = cl
	aH = l1
	goto V
aX:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn + 1
a4:
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	G = aJ
	cr = b + 116
	W = aI
	cs = 2
	goto aY
aZ:
	eH = m.G5
	if w != eH {
		goto a6
	}
	ao = 0
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto a7
	}
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ + 78638
	e1 = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, cZ+62705, b+48)
	a = m.M
	goto E
a6:
	cz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[62])))
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[69])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aK, eJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		g = X
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cA + 1
	g = X
ae:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am != 0 {
		goto a9
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD + 57040
	eN = m.G11
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, cD+62705, b+64)
	a = m.M
	goto C
a8:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ba
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cB, eL)
	a = m.M
	if eM == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cC = Fn5703(m, aK)
	a = m.M
	if cC == 0 {
		goto l
	}
	g = cC
	goto ae
a9:
	eQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[70])))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cF == 0 {
		goto bb
	}
	eS = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, am, cE)
	a = m.M
	H = eS
bc:
	if H == 0 {
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G12
	if eU == eV {
		goto bd
	}
	cK = b + 120
	Y = g
	I = 0
	cL = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	Z = Fn5687(m, Y, cK, cL)
	a = m.M
	if I == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if Z == 0 {
		goto l
	}
	cS = m.G5
	if Z == cS {
		ao = cS
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 0 {
		goto bf
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT + 57040
	eW = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, cT+62705, b+80)
	a = m.M
bg:
	l = Z
	n = c
	o = w
	p = i
	q = 2376
	goto a
bb:
	eT = m.Env.PyObject_GetAttr(m, am, cE)
	a = m.M
	H = eT
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cG + 1
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH + 1
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cK = b + 116
	Y = aL
	I = aM
	cL = 3
	goto be
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	ao = Z
	goto ad
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	an = m.Env.PyObject_VectorcallMethod(m, e0, b+116, int32(-2147483645), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto aj
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if an != 0 {
		goto bj
	}
	goto bg
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		x = ap
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = e4
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = m.G12
	if e5 == e6 {
		goto bm
	}
	aa = x
	c5 = b + 120
	J = 0
	c6 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	c7 = Fn5687(m, aa, c5, c6)
	a = m.M
	if J == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto u
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	if c7 == 0 {
		goto E
	}
	ad = ao
	ae = c7
	af = c
	ag = w
	ah = i
	goto at
bm:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c2 + 1
bp:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	aa = aN
	c5 = b + 116
	J = aO
	c6 = 2
	goto bn
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, aO, dJ, am, bj, aP, bk, aQ, bl, aR, bm, aS, bn, dK, dL int32
	var aT, bo, aU, bp, aV, bq, aW, br, an, dM, dN, dO, dP, dQ, bs, bt int32
	var aX, bu, aY, dR, bv, bw, aZ, B, C, dS, dT, dU, dV, bx, by, dW int32
	var f, s, bz, bA, bB, bC, bD, dX, dY, dZ, d0, e, ao, bE, d1, d2 int32
	var bF, d3, d4, d5, g, bG, bH, bI, d6, S, d7, d8, a0, d9, ea, eb int32
	var bJ, l, bK, ec, ed, ee, ef, eg, a1, bL, bM, bN, eh, T, bO, bP int32
	var bQ, bR, bS, bT, j, bU, bV, c, k, bW, ei, ej, bX, ek, el, em int32
	var h, en, U, eo, ep, a2, eq, er, es, bY, n, et, eu, ev, ew, ex int32
	var a3, bZ, b0, ey, V, b1, b2, b3, ez, a4, eA, W, b4, b5, eB, eC int32
	var eD, b6, o, eE, eF, a5, a6, b7, b8, b9, ca, cb, D, X, cc, i int32
	var cd, ce, cf, cg, eG, Y, eH, eI, a7, eJ, eK, eL, ch, p, eM, eN int32
	var eO, eP, eQ, a8, ci, cj, eR, Z, ck, cl, cm, eS, eT, cn, eU, eV int32
	var eW, d, co, cp, cq, cr, cs, eX, eY, eZ, e0, e1, e2, e3, ct, cu int32
	var e4, cv, ap, e5, e6, e7, cw, cx, cy, aa, e8, e9, q, a9, fa, cz int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aq, fm, cA, cB, cC int32
	var cD, fn, fo, fp, fq, E, cE, cF, fr, fs, ft, fu, fv, fw, fx, cG int32
	var cH, fy, cI, ar, fz, fA, fB, cJ, cK, ab, ac, F, G, H, I, J int32
	var cL, cM, fC, fD, K, ba, cN, cO, cP, fE, fF, cQ, ad, ae, cR, cS int32
	var bb, bc, cT, cU, t, L, as, at, cV, fG, af, cW, fH, cX, ag, cY int32
	var cZ, bd, c0, c1, c2, c3, c4, N, c5, c6, au, ah, ai, aj, c7, c8 int32
	var c9, da, u, v, av, aw, ax, ay, az, x, db, dc, dd, de, df, O int32
	var P, Q, r, R, aA, dg, dh, di, dj, dk, be, aB, bf, bg, fI, aC int32
	var bh, bi, aD, aE, dl, y, z, A, dm, dn, do, dp, w, aF, dq, dr int32
	var aG, ds, dt, aH, du, dv, aI, dw, dx, ak, aJ, fJ, fK, fL, aK, dy int32
	var dz, aL, dA, dB, aM, dC, dD, aN, dE, dF, dG, al int32
	var dH, fM, fN int64
	_, _ = dO, fL
	dI = m.G0
	b = dI - 128
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	aO = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	fM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto H
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27635
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+124861, b)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	dG = m.G1
	Fn5700(m, dG+47837, 2987, dG+3818)
	a = m.M
	al = 0
h:
	m.G0 = b + 128
	return al
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dz
	if dz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 27635
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aJ+124861, b+32)
	a = m.M
	goto f
az:
	ak = C + 2
	goto c
aA:
	ak = C + 3
	goto c
i:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == bz {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto L
	}
	dX = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, s, f)
	a = m.M
	e = dX
M:
	ao = 0
	if e != 0 {
		goto aB
	}
	bG = 0
	bH = 2988
aC:
	bI = 0
	O = bG
	P = bI
	Q = bH
	r = ao
	R = bI
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dk = m.G1
	Fn5700(m, dk+47837, Q, dk+3818)
	a = m.M
	be = 0
	aB = O
	bf = P
	bg = R
aD:
	if aB == 0 {
		y = be
		z = bf
		A = bg
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = be
	bh = aB
	bi = fI
	aD = bf
	aE = bg
aE:
	if 1073741823 < bi {
		y = aC
		z = aD
		A = aE
		goto z
	}
	dl = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dl
	if dl != 0 {
		y = aC
		z = aD
		A = aE
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	y = aC
	z = aD
	A = aE
z:
	if A == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if z == 0 {
		w = y
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		w = y
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		w = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = y
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		al = w
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		al = w
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		al = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = w
	goto h
N:
	bs = 0
	bt = (bs - l2) & 3
	if bt == bs {
		aZ = l2
		goto aF
	}
	aX = b + 96 + l2<<2
	bu = bt
	aY = l2
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dR == 0 {
		ak = aY
		goto c
	}
	bv = aY + 1
	bw = bu + -1
	if bw != 0 {
		aX = aX + 4
		bu = bw
		aY = bv
		goto aG
	}
	aZ = bv
aF:
	if uint32(l2+-1) < 3 {
		goto i
	}
	B = b + 96 + aZ<<2
	C = aZ
aH:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		ak = C
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dT != 0 {
		goto aI
	}
	ak = C + 1
	goto c
aw:
	dP = m.G1
	dQ = Fn5903(m, l3, bj, b+64, b+96, l2, am, dP+47886)
	a = m.M
	if dQ < 0 {
		goto f
	}
	goto N
H:
	if l2 != 4 {
		goto ay
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto i
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	dK = m.G1
	dL = Fn5903(m, l3, bj, b+64, b+96, l2, am, dK+47886)
	a = m.M
	if dL < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto N
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto I
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	goto J
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	goto K
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dU == 0 {
		goto az
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dV == 0 {
		goto aA
	}
	bx = 4
	by = C + bx
	if by != bx {
		B = B + 16
		C = by
		goto aH
	}
	goto i
L:
	if bB == 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if dY != 0 {
		dZ = Fn5704(m, s, f)
		a = m.M
		e = dZ
		goto M
	}
aR:
	d0 = Fn5705(m, s, f)
	a = m.M
	e = d0
	goto M
aS:
	d6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[75])))
	d7 = m.G5
	if S != d7 {
		goto aT
	}
	d8 = m.G5
	if g != d8 {
		goto k
	}
	T = 0
l:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if T == 0 {
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ <= 1073741823 {
		goto aV
	}
	w = e
	goto j
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = m.G16
	d2 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
	if bE == d1 {
		goto aW
	}
	d3 = m.G35
	if bE != d3 {
		goto aX
	}
aW:
	d4 = Fn5686(m, e, bF)
	a = m.M
	g = d4
aY:
	if g != 0 {
		goto aS
	}
	bG = e
	bH = 2989
	goto aC
aX:
	d5 = m.Env.PyObject_GetItem(m, e, bF)
	a = m.M
	g = d5
	goto aY
m:
	O = c
	P = k
	Q = 2995
	r = 0
	R = j
	goto d
P:
	O = de
	P = k
	Q = df
	r = 0
	R = j
	goto d
Q:
	de = c
	df = dd
	goto P
R:
	O = db
	P = d
	Q = dc
	r = 0
	R = j
	goto d
b:
	db = c
	dc = x
	goto R
S:
	x = 3004
	goto b
n:
	O = av
	P = aw
	Q = ax
	r = ay
	R = az
	goto d
a:
	av = c
	aw = d
	ax = u
	ay = v
	az = j
	goto n
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	if ah == 0 {
		u = ai
		v = aj
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		u = ai
		v = aj
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		u = ai
		v = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ai
	v = aj
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	af = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af == 0 {
		goto aZ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		cX = af
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cW + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = fH
a0:
	ag = m.Env.PyObject_Vectorcall(m, t, at, as, cX)
	a = m.M
	Fn5650(m, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if ag == 0 {
		u = aa
		v = c2
		goto a
	}
	N = 0
	Fn5735(m, ag, N, N, N)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		u = aa
		v = N
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		u = aa
		v = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = aa
	v = N
	goto a
a1:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS + 1
a3:
	bb = 2
	bc = b + 64
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = ad
	L = ae
	as = bb
	at = bc
	goto o
Y:
	cQ = 0
	au = q
	ah = cQ
	ai = 3007
	aj = cQ
	goto T
Z:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[79])))
	K = Fn6025(m, b+124, fD)
	a = m.M
	if K == 0 {
		goto Y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cN {
		goto aa
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO
	if cO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fF = m.G12
	if fE == fF {
		goto a1
	}
	t = q
	L = cP
	as = -2147483647
	at = bV
	goto o
ab:
	dd = 3011
	goto Q
p:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	av = G
	aw = H
	ax = I
	ay = ao
	az = J
	goto n
a4:
	eh = m.Env.PyUnicode_Equal(m, g, S)
	a = m.M
	T = base.B2i32(eh == 0)
	goto l
k:
	bJ = 2989
	l = m.Env.PyObject_RichCompare(m, g, S, int32(3))
	a = m.M
	if l != 0 {
		goto a5
	}
	bK = 0
	F = g
	G = e
	H = bK
	I = bJ
	J = bK
	goto p
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = m.G10
	if a0 == d9 {
		goto k
	}
	ea = m.G26
	if a0 != ea {
		goto a6
	}
	if g != S {
		goto k
	}
	T = 0
	goto l
a6:
	eb = m.G27
	if a0 != eb {
		goto k
	}
	if g != S {
		goto a4
	}
	T = 0
	goto l
a5:
	ec = m.G18
	if l == ec {
		goto ac
	}
	ed = m.G17
	if l == ed {
		goto ac
	}
	ee = m.G5
	if l != ee {
		goto a7
	}
ac:
	ef = m.G18
	a1 = base.B2i32(l == ef)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	bN = 0
	if bN <= a1 {
		T = a1
		goto l
	}
	F = g
	G = e
	H = 0
	I = bJ
	J = bN
	goto p
a7:
	eg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a1 = eg
	goto a8
aU:
	bT = 0
	j = m.Env.PySet_New(m, bT)
	a = m.M
	if j != 0 {
		goto a9
	}
	bU = 0
	O = e
	P = bU
	Q = 2994
	r = bU
	R = bT
	goto d
aV:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	bS = 0
	aC = e
	bh = e
	bi = bR
	aD = bS
	aE = bS
	goto aE
a9:
	bV = b + 68
	c = e
	k = 0
E:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = m.G16
	ej = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	if bW == ei {
		goto ba
	}
	ek = m.G35
	if bW != ek {
		goto bb
	}
ba:
	el = Fn5686(m, c, bX)
	a = m.M
	h = el
bc:
	if h == 0 {
		goto m
	}
	en = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[75])))
	eo = m.G5
	if U != eo {
		goto bd
	}
	ep = m.G5
	if h != ep {
		goto q
	}
	V = 1
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if V == 0 {
		goto af
	}
	b3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[62])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[80])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if W == 0 {
		goto be
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		o = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	o = W
ag:
	eE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eF = m.G12
	if eE == eF {
		goto bf
	}
	cb = -2147483647
	D = 0
	X = o
	cc = bV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	i = Fn5687(m, X, cc, cb)
	a = m.M
	if D == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto ah
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	if i == 0 {
		goto m
	}
	eG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[81])))
	eH = m.G5
	if Y != eH {
		goto bh
	}
	eI = m.G5
	if i != eI {
		goto s
	}
	Z = 1
t:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	if Z == 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = m.G16
	eT = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[82])))
	if cm == eS {
		goto bi
	}
	eU = m.G35
	if cm != eU {
		goto bj
	}
bi:
	eV = Fn5686(m, c, cn)
	a = m.M
	d = eV
bk:
	if d != 0 {
		goto bl
	}
	dd = 2996
	goto Q
e:
	F = ab
	G = c
	H = k
	I = ac
	J = j
	goto p
bm:
	ab = ar
	ac = 3011
	goto e
aj:
	be = cJ
	aB = c
	bf = cK
	bg = j
	goto aD
bn:
	fr = m.G5
	if c != fr {
		goto bo
	}
	fs = m.G1
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetString(m, fu, fs+62604)
	a = m.M
	fv = m.G5
	de = fv
	df = 3011
	goto P
bb:
	em = m.Env.PyObject_GetItem(m, c, bX)
	a = m.M
	h = em
	goto bc
bp:
	ey = m.Env.PyUnicode_Equal(m, h, U)
	a = m.M
	V = base.B2i32(ey != 0)
	goto r
q:
	bY = 2995
	n = m.Env.PyObject_RichCompare(m, h, U, int32(2))
	a = m.M
	if n == 0 {
		ab = h
		ac = bY
		goto e
	}
	et = m.G18
	if n == et {
		goto ak
	}
	eu = m.G17
	if n == eu {
		goto ak
	}
	ev = m.G5
	if n != ev {
		goto bq
	}
ak:
	ew = m.G18
	a3 = base.B2i32(n == ew)
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto al
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if 0 <= a3 {
		V = a3
		goto r
	}
	ab = h
	ac = bY
	goto e
bd:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G10
	if a2 == eq {
		goto q
	}
	er = m.G26
	if a2 != er {
		goto bs
	}
	if h != U {
		goto q
	}
	V = 1
	goto r
bs:
	es = m.G27
	if a2 != es {
		goto q
	}
	if h != U {
		goto bp
	}
	V = 1
	goto r
bq:
	ex = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	a3 = ex
	goto br
af:
	goto bn
be:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bt
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b5, eC)
	a = m.M
	if eD == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	b6 = Fn5703(m, a4)
	a = m.M
	if b6 == 0 {
		goto m
	}
	o = b6
	goto ag
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b7 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b7 + 1
bu:
	b8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cb = 2
	D = a6
	X = a5
	cc = b + 64
	goto bg
bw:
	eR = m.Env.PyUnicode_Equal(m, i, Y)
	a = m.M
	Z = base.B2i32(eR != 0)
	goto t
s:
	ch = 2995
	p = m.Env.PyObject_RichCompare(m, i, Y, int32(2))
	a = m.M
	if p == 0 {
		ab = i
		ac = ch
		goto e
	}
	eM = m.G18
	if p == eM {
		goto an
	}
	eN = m.G17
	if p == eN {
		goto an
	}
	eO = m.G5
	if p != eO {
		goto bx
	}
an:
	eP = m.G18
	a8 = base.B2i32(p == eP)
by:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ao
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if 0 <= a8 {
		Z = a8
		goto t
	}
	ab = i
	ac = ch
	goto e
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eJ = m.G10
	if a7 == eJ {
		goto s
	}
	eK = m.G26
	if a7 != eK {
		goto bz
	}
	if i != Y {
		goto s
	}
	Z = 1
	goto t
bz:
	eL = m.G27
	if a7 != eL {
		goto s
	}
	if i != Y {
		goto bw
	}
	Z = 1
	goto t
bx:
	eQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a8 = eQ
	goto by
bj:
	eW = m.Env.PyObject_GetItem(m, c, cn)
	a = m.M
	d = eW
	goto bk
bl:
	if k == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cq = 2997
	cr = m.Env.PySequence_Contains(m, dW, d)
	a = m.M
	if cr < 0 {
		x = cq
		goto b
	}
	if cr != 1 {
		goto ap
	}
	cs = Fn6099(m, d, f)
	a = m.M
	if cs < 0 {
		x = cq
		goto b
	}
	if cs == 0 {
		goto ap
	}
	eX = m.G5
	if c != eX {
		goto bA
	}
	eY = m.G1
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+62604)
	a = m.M
	e1 = m.G5
	db = e1
	dc = 3004
	goto R
ap:
	cw = m.Env.PySet_Contains(m, j, d)
	a = m.M
	if -1 < cw {
		cy = cw
		goto aq
	}
	cx = Fn6159(m, j, d)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto aq
	}
	x = 3005
	goto b
bA:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G16
	if e2 != e3 {
		goto bB
	}
	ct = m.Env.PyDict_Copy(m, c)
	a = m.M
	if ct != 0 {
		ap = ct
		goto ar
	}
	goto S
ar:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[83])))
	e7 = m.Env.PyDict_SetItem(m, ap, e6, f)
	a = m.M
	if e7 < 0 {
		goto bC
	}
	cJ = ap
	cK = d
	goto aj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	e4 = m.G16
	cv = Fn5687(m, e4, b+68, -2147483647)
	a = m.M
	if cv == cu {
		goto S
	}
	ap = cv
	goto ar
bC:
	F = ap
	G = c
	H = d
	I = 3004
	J = j
	goto p
aq:
	if cy != 1 {
		goto bD
	}
	aa = 3006
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[84])))
	q = Fn5681(m, e9)
	a = m.M
	if q == 0 {
		x = aa
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G27
	if a9 != fa {
		goto bE
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	goto Z
bD:
	fm = m.Env.PySet_Add(m, j, d)
	a = m.M
	if fm != -1 {
		goto bG
	}
	x = 3009
	goto b
bE:
	fb = m.G26
	if a9 != fb {
		goto bH
	}
	fc = m.G26
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aq = fe
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	if aq != 0 {
		goto Z
	}
	goto Y
bH:
	ff = m.G10
	if a9 == ff {
		fg = m.G10
		fh = *(*int32)(unsafe.Add(a, uint32(fg)+44))
		fi = m.T0[fh].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aq = fi
		goto as
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[85])))
	fl = m.Env.PyObject_Format(m, f, fk)
	a = m.M
	aq = fl
	goto as
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+56))
	if cC == 0 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto at
	}
	fn = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	E = fn
au:
	if E != 0 {
		goto bI
	}
	x = 3010
	goto b
at:
	if cB == 0 {
		goto bJ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if fo != 0 {
		fp = Fn5704(m, s, d)
		a = m.M
		E = fp
		goto au
	}
bJ:
	fq = Fn5705(m, s, d)
	a = m.M
	E = fq
	goto au
bI:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		c = E
		k = d
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		c = E
		k = d
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = E
	k = d
	goto E
bo:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G16
	if fw != fx {
		goto bK
	}
	cG = m.Env.PyDict_Copy(m, c)
	a = m.M
	if cG != 0 {
		ar = cG
		goto av
	}
	goto ab
av:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[83])))
	fB = m.Env.PyDict_SetItem(m, ar, fA, f)
	a = m.M
	if fB <= -1 {
		goto bm
	}
	cJ = ar
	cK = k
	goto aj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	fy = m.G16
	cI = Fn5687(m, fy, b+68, -2147483647)
	a = m.M
	if cI == cH {
		goto ab
	}
	ar = cI
	goto av
aZ:
	au = t
	ah = L
	ai = 3006
	aj = K
	goto T
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bt, d0, ai, bu, aL, bv, aM, bw, d1, d2, aN, bx, aO, by int32
	var aj, d3, d4, d5, d6, d7, bz, aP, aQ, bA, d8, bB, bC, aR, C, D int32
	var d9, ea, eb, ec, bD, h, i, ak, al, x, ed, aS, y, ee, bE, aT int32
	var bF, aU, bG, ef, E, j, k, bH, eg, eh, F, G, bI, bJ, aV, aW int32
	var bK, bL, z, p, am, an, bM, l, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, N, q, aX, bX, H, bY, I, bZ, n, c, b0, ei, aY, ej int32
	var O, b1, b2, ek, el, em, b3, d, en, eo, ep, eq, b4, er, b5, aZ int32
	var b6, a0, a1, b7, b8, a2, b9, es, P, ca, a3, a4, cb, et, cc, a5 int32
	var J, eu, ev, ew, ao, a6, cd, a7, ce, ex, cf, a8, cg, ey, ch, Q int32
	var a9, ez, ap, ci, cj, eA, eB, aq, ck, cl, cm, cn, co, cp, ba, cq int32
	var e, ar, bb, eC, eD, K, cr, cs, bc, as, r, ct, cu, cv, eE, eF int32
	var cw, eG, eH, eI, A, bd, cx, cy, cz, eJ, eK, cA, cB, cC, s, cD int32
	var eL, eM, eN, be, eO, cE, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, R, f, bf, e1, cF, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, at, bg, g, t, cG, fd, fe, ff, bh, fg, cH, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, S, u, au, ft, fu, fv, fw int32
	var cI, av, fx, fy, fz, cJ, bi, bj, bk, cK, T, cL, cM, cN, cO, cP int32
	var cQ, bl, fA, fB, U, cR, cS, aw, V, cT, cU, v, w, bm, bn, bo int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bp, W, X, Y, Z int32
	var aa, ab, ac, ax, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, o int32
	var bq, fC, dh, di, br, dj, ad, dk, bs, dl, ae, af, dm, dn, do, dp int32
	var ay, dq, dr, ds, dt, du, dv, L, az, aA, fD, fE, aB, dw, dx, dy int32
	var dz, dA, dB, B, dC, aC, dD, dE, dF, dG, dH, dI, aD, dJ, dK, aE int32
	var dL, dM, aF, dN, dO, dP, aG, dQ, dR, aH, dS, dT, ag, aI, fF, fG int32
	var fH, aJ, dU, dV, aK, dW, dX, dY, ah int32
	var fI int64
	_, _, _, _, _, _ = d5, eB, eN, ff, fE, fH
	dZ = m.G0
	b = dZ - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d0
	fI = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fI
	if l3 == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto g
	}
	if ai == 0 {
		goto T
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto U
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 46343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27635
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+124861, b+32)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	dY = m.G1
	Fn6245(m, dY+46277, 236, dY+3732)
	a = m.M
	ah = 0
i:
	m.G0 = b + 176
	return ah
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 46343
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 27635
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aI+124861, b+64)
	a = m.M
	goto g
ax:
	ag = C + 2
	goto c
ay:
	ag = C + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aS = ed
az:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if y == 0 {
		goto aA
	}
	ee = m.G5
	if y != ee {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto az
	}
	aT = 0
	E = aT
	j = aT
	k = aT
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G12
	if eg == eh {
		goto aE
	}
	z = h
	p = 0
	am = -2147483647
	an = b + 132
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bM = 0
	l = Fn6238(m, z, an, am, bM)
	a = m.M
	if p == bM {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if l == 0 {
		goto aF
	}
	if j == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		ah = l
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		ah = l
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		ah = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ah = l
	goto i
W:
	bz = (2 - l2) & 3
	if bz == 0 {
		aR = l2
		goto aG
	}
	aP = l2
	aQ = b + 96 + l2<<2
	bA = bz
aH:
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d8 == 0 {
		ag = aP
		goto c
	}
	bB = aP + 1
	bC = bA + -1
	if bC != 0 {
		aP = bB
		aQ = aQ + 4
		bA = bC
		goto aH
	}
	aR = bB
aG:
	if uint32(l2+1) < 3 {
		goto j
	}
	C = aR
	D = b + 96 + aR<<2
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d9 == 0 {
		ag = C
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ea != 0 {
		goto aJ
	}
	ag = C + 1
	goto c
au:
	d6 = m.G1
	d7 = Fn6341(m, l3, bu, b+128, b+96, l2, ai, d6+46343)
	a = m.M
	if d7 < 0 {
		goto g
	}
	goto W
T:
	if l2 != 2 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto j
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	d1 = m.G1
	d2 = Fn6341(m, l3, bu, b+128, b+96, l2, ai, d1+46343)
	a = m.M
	if d2 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto U
aJ:
	eb = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eb == 0 {
		goto ax
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ec == 0 {
		goto ay
	}
	bD = C + 4
	if bD != 2 {
		C = bD
		D = D + 16
		goto aI
	}
	goto j
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bF + 1
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aP:
	ef = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	E = y
	j = aU
	k = ef
	goto aC
aE:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	aV = 2
	aW = b + 128
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = G
	p = F
	am = aV
	an = aW
	goto m
aF:
	q = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	if q != 0 {
		goto aS
	}
	bX = 0
	n = bX
	c = bX
s:
	b0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[88])))
	aY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[89])))
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aY, ej)
	a = m.M
	if O == 0 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		d = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	d = O
X:
	if c == d {
		ap = 1
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto u
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ep&64 == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < b4 {
		goto Y
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if er&64 == 0 {
		goto Y
	}
	b5 = 1
	if c == d {
		P = b5
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aZ == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if 1 <= b6 {
		goto aV
	}
	ca = 0
aW:
	ap = ca
t:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eA == n {
		goto aa
	}
	eB = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = q
	if aq == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	if ap != 0 {
		goto aX
	}
	B = 240
b:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	if aC == 0 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		goto y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	if dE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto A
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aD == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF == 0 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	dP = m.G1
	Fn6245(m, dP+46277, B, dP+3732)
	a = m.M
	goto k
aS:
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bY + 1
aY:
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	if I == 0 {
		n = 0
		c = H
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		n = I
		c = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ + 1
	n = I
	c = H
	goto s
aT:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ab
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b2, el)
	a = m.M
	if em != 0 {
		goto aZ
	}
	B = 241
	goto b
ab:
	b3 = Fn6248(m, aY)
	a = m.M
	if b3 != 0 {
		d = b3
		goto X
	}
	B = 241
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
u:
	ez = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ap = ez
	goto t
Y:
	if b4&67108864 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= a3 {
		goto a0
	}
	a9 = 0
ac:
	ap = a9
	goto t
d:
	ca = P
	goto aW
aU:
	a2 = c
a1:
	if a2 == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if b9 != d {
		a2 = b9
		goto a1
	}
	P = b5
	goto d
aV:
	a0 = aZ + 16
	a1 = b6 + -1
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b8 = base.B2i32(b7 == d)
	if b7 == d {
		P = b8
		goto d
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto a3
	}
	P = b8
	goto d
a2:
	es = m.G24
	P = base.B2i32(d == es)
	goto d
a0:
	a4 = d + 16
	cb = a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == et {
		goto a5
	}
	cc = cb + -1
	if cc != 0 {
		a4 = a4 + 4
		cb = cc
		goto a4
	}
	a5 = 0
a6:
	J = *(*int32)(unsafe.Add(a, uint32(d+16+a5<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ew&64 == 0 {
		goto e
	}
	ao = 1
	if c == J {
		Q = ao
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto a7
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cd < 1 {
		goto e
	}
	a7 = a6 + 16
	ce = cd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ex == J {
		Q = ao
		goto f
	}
	cf = ce + -1
	if cf == 0 {
		goto e
	}
	a7 = a7 + 4
	ce = cf
	goto a8
a5:
	a9 = 1
	goto ac
f:
	a9 = Q
	goto ac
a9:
	Q = 0
	goto f
e:
	ch = a5 + 1
	if ch != a3 {
		a5 = ch
		goto a6
	}
	goto a9
a7:
	a8 = c
ba:
	if a8 == 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cg != J {
		a8 = cg
		goto ba
	}
	Q = ao
	goto f
bb:
	ey = m.G24
	if J == ey {
		Q = ao
		goto f
	}
	goto e
aX:
	cq = m.G1
	Fn6245(m, cq+46277, 240, cq+3732)
	a = m.M
	Fn6350(m, x, b+168, b+164, b+172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	if ar == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 2
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	K = m.Env.PyObject_VectorcallMethod(m, eD, b+128, int32(-2147483647), bb)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	bc = 247
	if K == 0 {
		v = bb
		w = bc
		goto a
	}
	as = 0
	r = Fn6336(m, K, as, as)
	a = m.M
	if r == as {
		c4 = K
		c5 = as
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = m.G16
	eF = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[91])))
	if cv == eE {
		goto bc
	}
	eG = m.G35
	if cv != eG {
		goto bd
	}
bc:
	eH = Fn6355(m, r, cw)
	a = m.M
	A = eH
be:
	if A != 0 {
		goto bf
	}
	bd = 0
	cZ = bd
	c0 = r
	c1 = bd
	c2 = bc
	c3 = bd
bg:
	W = 0
	X = cZ
	Y = c0
	Z = c1
	aa = c2
	ab = c3
bh:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if Y == ax {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto G
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dg)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = bq
	if o == bq {
		goto bi
	}
	fC = m.G5
	if o != fC {
		goto bj
	}
bi:
	if o == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dl = 0
	ae = dl
	af = dl
	dm = bq
bk:
	Fn6350(m, ac, b+124, b+120, b+116)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if ay == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if af == 0 {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fD == L {
		goto ai
	}
	fE = m.Env.PyException_SetTraceback(m, aA, L)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = aA
	if aB == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	if az == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if L == 0 {
		B = aa
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		B = aa
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		B = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = aa
	goto b
af:
	bp = 0
	W = c4
	X = bp
	Y = bp
	Z = c5
	aa = bc
	ab = bp
	goto bh
aj:
	cZ = cV
	c0 = 0
	c1 = cW
	c2 = cX
	c3 = cY
	goto bg
P:
	cV = bm
	cW = bn
	cX = bo
	cY = 0
	goto aj
a:
	bm = 0
	bn = v
	bo = w
	goto P
bd:
	eI = m.Env.PyObject_GetItem(m, r, cw)
	a = m.M
	A = eI
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cz = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[91])))
	cA = m.Env.PySequence_Contains(m, A, eK)
	a = m.M
	if cA < cz {
		c4 = A
		c5 = cz
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if cA != 1 {
		goto bl
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if s != 0 {
		goto bm
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 7645
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cD+62705, b)
	a = m.M
bn:
	v = 0
	w = 249
	goto a
Q:
	t = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if t != 0 {
		goto bo
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG + 62381
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cG+62705, b+16)
	a = m.M
	bm = g
	bn = f
	bo = 249
	goto P
bl:
	bg = 0
	Fn6282(m, e, bg, bg)
	a = m.M
	v = bg
	w = 251
	goto a
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = m.G27
	if bf != e1 {
		goto bp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cF + 1
	g = i
	goto Q
bm:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eO = m.G27
	if be != eO {
		goto bq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		f = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + 1
	eP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = eP
R:
	if R != 0 {
		f = R
		goto am
	}
	goto bn
bq:
	eQ = m.G26
	if be == eQ {
		eR = m.G26
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eT
		goto R
	}
	eU = m.G10
	if be == eU {
		eV = m.G10
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[92])))
	e0 = m.Env.PyObject_Format(m, s, eZ)
	a = m.M
	R = e0
	goto R
bp:
	e2 = m.G26
	if bf != e2 {
		goto br
	}
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	at = e5
an:
	if at != 0 {
		g = at
		goto Q
	}
	v = f
	w = 249
	goto a
br:
	e6 = m.G10
	if bf == e6 {
		e7 = m.G10
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		at = e9
		goto an
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[92])))
	fc = m.Env.PyObject_Format(m, i, fb)
	a = m.M
	at = fc
	goto an
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G27
	if bh != fg {
		goto bs
	}
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		u = t
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cH + 1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+20))
	S = fh
S:
	if S != 0 {
		u = S
		goto ao
	}
	bm = g
	bn = f
	bo = 249
	goto P
ao:
	au = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	av = 7
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = 25
	bj = 31
	bk = 2
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	T = Fn6364(m, b+128, av, fx+fy+fz+70, cJ<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cJ)>>(uint(bk)%32))&av|(cI<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cI)>>(uint(bk)%32))&av)|(cK<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cK)>>(uint(bk)%32))&av))
	a = m.M
	if T != 0 {
		goto bt
	}
	cV = g
	cW = f
	cX = 249
	cY = u
	goto aj
bs:
	fi = m.G26
	if bh == fi {
		fj = m.G26
		fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
		fl = m.T0[fk].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fl
		goto S
	}
	fm = m.G10
	if bh == fm {
		fn = m.G10
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fp
		goto S
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[92])))
	fs = m.Env.PyObject_Format(m, t, fr)
	a = m.M
	S = fs
	goto S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ap
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aq
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ar
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	U = Fn6238(m, fB, b+112, -2147483647, bl)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aw = 248
	if U == 0 {
		v = bl
		w = aw
		goto a
	}
	V = 0
	Fn6282(m, U, V, V)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		v = V
		w = aw
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		v = V
		w = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = aw
	goto a
bj:
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dj + 1
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ad != 0 {
		goto bv
	}
	bs = 0
at:
	ae = bs
	af = br
	dm = o
	goto bk
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		bs = ad
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk + 1
	bs = ad
	goto at
}
func Fn7629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, a4, c5, W, a5, au, a6, av, a7, c6, c7, aw, a8, ax, a9 int32
	var X, c8, c9, da, db, dc, ba, ay, az, bb, dd, bc, bd, aA, z, A int32
	var de, df, dg, dh, be, d, c, aB, bf, H, di, aC, u, dj, bg, aD int32
	var bh, aE, bi, dk, aF, j, k, I, dl, bj, dm, dn, aG, do, bk, l int32
	var dp, dq, dr, ds, dt, Y, bl, bm, du, bn, dv, J, aH, bo, aI, bp int32
	var bq, br, bs, K, bt, aJ, aK, aL, dw, dx, aM, bu, dy, aN, dz, bv int32
	var n, dA, dB, dC, dD, dE, Z, bw, bx, dF, dG, dH, by, dI, dJ, bz int32
	var dK, aa, aO, ab, dL, dM, aP, bA, dN, ac, bB, dO, dP, dQ, bC, dR int32
	var dS, dT, dU, o, dV, dW, dX, dY, dZ, ad, bD, bE, aQ, aR, r, d0 int32
	var d1, L, bF, ae, B, bG, d2, aS, d3, N, bH, bI, d4, d5, d6, bJ int32
	var f, h, bK, d7, aT, d8, O, bL, bM, d9, ea, eb, bN, p, ec, ed int32
	var aU, aV, bO, bP, bQ, bR, P, bS, C, bT, v, bU, bV, bW, bX, ee int32
	var ef, eg, af, bY, eh, ei, ag, aW, bZ, b0, b1, b2, b3, aX, b4, Q int32
	var ej, ek, D, b5, b6, b7, b8, ah, aY, b9, ca, g, cb, cc, cd, ce int32
	var cf, ai, cg, ch, q, w, ci, el, x, s, em, cj, en, eo, ep, eq int32
	var er, aZ, ck, a0, cl, es, cm, a1, cn, et, eu, a2, co, a3, ev, cp int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aj, y, R, eH, eI int32
	var S, cq, cr, cs, eJ, eK, T, ct, cu, E, cv, cw, e, i, cx, ak int32
	var cy, cz, cA, cB, cC, cD, al, cE, cF, am, cG, cH, an, cI, cJ, cK int32
	var cL, cM, cN, cO, ao, cP, cQ, cR, cS, cT, cU, t, ap, cV, cW, aq int32
	var cX, cY, U, ar, eL, eM, eN, as, cZ, c0, at, c1, c2, c3, V int32
	var eO int64
	var eP, eQ, F, G float64
	_, _ = da, eN
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	if l3 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto j
	}
	if W == 0 {
		goto G
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto H
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 37974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27635
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+124861, b)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	c3 = m.G1
	Fn7487(m, c3+37943, 294, c3+1676)
	a = m.M
	V = 0
l:
	m.G0 = b + 96
	return V
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 37974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27635
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ar+124861, b+32)
	a = m.M
	goto j
ag:
	U = z + 2
	goto i
ah:
	U = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bf = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = di
ai:
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	if u == 0 {
		goto aj
	}
	dj = m.G5
	if u != dj {
		goto ak
	}
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bg != 0 {
		aC = bg
		goto ai
	}
	aD = 0
	aF = aD
	j = aD
	k = aD
al:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G10
	if I != dl {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G10
	if bj != dm {
		goto an
	}
	eP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(eP, eQ) != 0 {
		goto a
	}
b:
	bG = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[99])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[100])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aS, d3)
	a = m.M
	if N == 0 {
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		f = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bH + 1
	f = N
I:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[99])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aT, d8)
	a = m.M
	if O == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		p = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	p = O
J:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G12
	if ec == ed {
		goto aq
	}
	P = p
	bS = bf
	C = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn7484(m, P, bS, bT)
	a = m.M
	if C == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if v == 0 {
		goto e
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[102])))
	eg = m.Env.PyDict_SetItem(m, h, ef, v)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if eg < 0 {
		goto as
	}
	if 1073741823 < af {
		goto L
	}
	bY = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = m.G12
	if eh == ei {
		goto at
	}
	b3 = -2147483646
	aX = 0
	b4 = bf
	Q = f
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = Fn7484(m, Q, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	Fn7470(m, aX)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	ah = 297
	if D == 0 {
		g = ah
		goto c
	}
	aY = 0
	Fn7520(m, D, aY, aY, aY)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = ah
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		g = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = ah
c:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ci = *(*int32)(unsafe.Add(a, uint32(H)+88))
	el = m.G15
	if ci == w {
		e = w
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	if x == s {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(em)+84))
	if cj&67108864 == 0 {
		goto av
	}
	en = Fn7585(m, x, s)
	a = m.M
	a2 = en
O:
	if a2 == 0 {
		e = w
		i = q
		goto d
	}
t:
	co = m.G1
	Fn7487(m, co+37943, q, co+1676)
	a = m.M
	Fn7586(m, H, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = m.G27
	if a3 != ev {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		y = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
	y = c
P:
	R = 300
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[104])))
	S = m.Env.PyUnicode_Concat(m, eI, y)
	a = m.M
	if S != 0 {
		goto ax
	}
	e = y
	i = R
d:
	cx = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aF
	if ak == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cM = m.G1
	Fn7487(m, cM+37943, i, cM+1676)
	a = m.M
	t = 0
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		V = t
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = t
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = t
	goto l
Q:
	ba = (2 - l2) & 3
	if ba == 0 {
		aA = l2
		goto ay
	}
	ay = l2
	az = b + 64 + l2<<2
	bb = ba
az:
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if dd == 0 {
		U = ay
		goto i
	}
	bc = ay + 1
	bd = bb + -1
	if bd != 0 {
		ay = bc
		az = az + 4
		bb = bd
		goto az
	}
	aA = bc
ay:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aA
	A = b + 64 + aA<<2
aA:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de == 0 {
		U = z
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if df != 0 {
		goto aB
	}
	U = z + 1
	goto i
ad:
	db = m.G1
	dc = Fn7579(m, l3, a5, b+72, b+64, l2, W, db+37974)
	a = m.M
	if dc < 0 {
		goto j
	}
	goto Q
G:
	if l2 != 2 {
		goto af
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto m
H:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	c6 = m.G1
	c7 = Fn7579(m, l3, a5, b+72, b+64, l2, W, c6+37974)
	a = m.M
	if c7 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
ae:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto H
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dg == 0 {
		goto ag
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dh == 0 {
		goto ah
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aA
	}
	goto m
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
aH:
	dk = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aF = u
	j = aE
	k = dk
	goto al
a:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	if ao == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		t = c
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		t = c
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	ai = 297
	if h == cf {
		q = ai
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		q = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		q = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = ai
	goto n
as:
	if 1073741823 < af {
		goto e
	}
	cc = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto a
	}
	goto b
p:
	B = base.B2i32(ae < 1)
	goto g
E:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto aJ
	}
	bF = L
aK:
	ae = bF
	goto p
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d0 - d1
	goto E
S:
	B = base.B2i32(by < 1)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 296
	goto c
F:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aR
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if o != 0 {
		goto aM
	}
	g = 296
	goto c
am:
	du = m.G26
	if I != du {
		goto aN
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G26
	if bn != dv {
		goto aO
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aH {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto aL
	}
	bt = K<<2 + 8
	aJ = K
	aK = c + bt
	aL = d + bt
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dw - dx
	if uint32(aJ) < 2 {
		L = aM
		goto E
	}
	bu = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + bu
		aL = aL + bu
		goto aR
	}
	L = aM
	goto E
an:
	dn = m.G26
	if bj != dn {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto aS
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(F, base.F64_convert_i32_s(do*(1-aG&3))) != 0 {
		goto a
	}
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aT
	}
	if base.F64_le(F, float64(0)) != 0 {
		goto a
	}
	goto b
aT:
	bk = aG & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(bk) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aV:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if l != 0 {
		goto aW
	}
	g = 296
	goto c
aU:
	if bk == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aV
aW:
	dp = m.G18
	if l == dp {
		goto T
	}
	dq = m.G17
	if l == dq {
		goto T
	}
	dr = m.G5
	if l != dr {
		goto aX
	}
T:
	ds = m.G18
	Y = base.B2i32(l == ds)
aY:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aQ = l
		aR = Y
		goto F
	}
	r = Y
	goto f
aX:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dt
	goto aY
aN:
	dF = m.G27
	if I != dF {
		goto aZ
	}
	if c == d {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G27
	if dG != dH {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto S
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto S
	}
	g = 296
	goto c
aO:
	dy = m.G10
	if bn != dy {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aN) {
		goto a0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(G, base.F64_convert_i32_s(dz*(1-aN&3))) != 0 {
		goto a
	}
	goto b
aP:
	bo = 3
	aI = J & bo
	bp = aH & bo
	if !(uint32(aI) <= uint32(bp)) {
		ae = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aI)) {
		ae = 1
		goto p
	}
	bq = 3
	br = int32(uint32(J) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aH)>>(uint(bq)%32))) * (1 - aI)
	if bs != 0 {
		ae = bs
		goto p
	}
	K = br
	goto aQ
a0:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto a1
	}
	if base.F64_ge(G, float64(0)) != 0 {
		goto a
	}
	goto b
a1:
	bv = aN & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto a2
	}
	if 1 < uint32(bv) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
a3:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if n != 0 {
		goto a4
	}
	g = 296
	goto c
a2:
	if bv == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto a3
a4:
	dA = m.G18
	if n == dA {
		goto U
	}
	dB = m.G17
	if n == dB {
		goto U
	}
	dC = m.G5
	if n != dC {
		goto a5
	}
U:
	dD = m.G18
	Z = base.B2i32(n == dD)
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = Z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aQ = n
		aR = Z
		goto F
	}
	r = Z
	goto f
a5:
	dE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	Z = dE
	goto a6
aZ:
	dJ = m.G31
	if I != dJ {
		goto a7
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G31
	if bz != dK {
		goto a8
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa < aO {
		goto a9
	}
	ab = aO
ba:
	if ab != 0 {
		goto bb
	}
	if aa == 0 {
		goto a
	}
	goto b
a7:
	dQ = m.G32
	if I != dQ {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G32
	if bC != dR {
		goto bc
	}
	dS = Fn7631(m, c, d)
	a = m.M
	B = dS
	goto g
a8:
	dO = m.G32
	if bz != dO {
		goto h
	}
	dP = Fn7630(m, c, d)
	a = m.M
	B = dP
	goto g
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aP = dL - dM
	if ab < 2 {
		ac = aP
		goto V
	}
	if aP != 0 {
		ac = aP
		goto V
	}
	bA = 16
	dN = m.Env.Memcmp(m, c+bA, d+bA, ab)
	a = m.M
	ac = dN
V:
	if ac != 0 {
		goto bd
	}
	bB = aa - aO
be:
	if 1 <= bB {
		goto b
	}
	goto a
a9:
	ab = aa
	goto ba
bd:
	bB = ac
	goto be
bc:
	dT = m.G31
	if bC != dT {
		goto h
	}
	dU = Fn7632(m, c, d)
	a = m.M
	B = dU
	goto g
aM:
	dV = m.G18
	if o == dV {
		goto W
	}
	dW = m.G17
	if o == dW {
		goto W
	}
	dX = m.G5
	if o != dX {
		goto bf
	}
W:
	dY = m.G18
	ad = base.B2i32(o == dY)
bg:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ad
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ad
		goto f
	}
	aQ = o
	aR = ad
	goto F
bf:
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ad = dZ
	goto bg
aJ:
	bF = 0 - L
	goto aK
ao:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto X
	}
	d4 = m.G22
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bI, d5)
	a = m.M
	if d6 != 0 {
		goto bh
	}
	g = 297
	goto c
X:
	bJ = Fn7494(m, aS)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto I
	}
	g = 297
	goto c
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bi
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bM, ea)
	a = m.M
	if eb == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	bN = Fn7494(m, aT)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto J
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	P = aU
	bS = b + 72
	C = aV
	bT = 2
	goto ar
at:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ + 1
bl:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b3 = 3
	aX = aW
	b4 = b + 72
	Q = ag
	goto au
av:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if -1 < ep {
		goto q
	}
	if -1 < cj {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eq&1073741824 == 0 {
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if er&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ck < 1 {
		e = w
		i = q
		goto d
	}
	a0 = aZ + 16
	cl = ck
bo:
	es = *(*int32)(unsafe.Add(a, uint32(a0)))
	if es == s {
		goto t
	}
	cm = cl + -1
	if cm == 0 {
		e = w
		i = q
		goto d
	}
	a0 = a0 + 4
	cl = cm
	goto bo
q:
	eu = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = eu
	goto O
bn:
	a1 = x
bp:
	if a1 == 0 {
		goto bq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cn != s {
		a1 = cn
		goto bp
	}
	goto t
bq:
	et = m.G24
	a2 = base.B2i32(s == et)
	goto O
aw:
	ew = m.G26
	if a3 != ew {
		goto br
	}
	ex = m.G26
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = ez
aa:
	if aj == 0 {
		e = w
		i = 300
		goto d
	}
	y = aj
	goto P
br:
	eA = m.G10
	if a3 == eA {
		eB = m.G10
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aj = eD
		goto aa
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[105])))
	eG = m.Env.PyObject_Format(m, c, eF)
	a = m.M
	aj = eG
	goto aa
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	T = Fn7484(m, eK, b+76, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if T == 0 {
		e = cs
		i = R
		goto d
	}
	E = 0
	Fn7520(m, T, E, E, E)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		e = E
		i = R
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		e = E
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = E
	i = R
	goto d
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ea, b, bA, aK, aL, bB, aM, bC, aN, bD, eb, ec, bE, ed, bF int32
	var ee, bG, aO, bH, ef, ab, bI, aP, eg, ac, eh, ei, ej, ad, bJ, bK int32
	var ae, bL, bM, af, bN, aQ, aR, aS, bO, ek, bP, el, bQ, aT, em, ag int32
	var bR, x, d, en, ah, eo, ep, eq, I, er, bS, bT, bU, es, et, eu int32
	var ai, bV, bW, aj, bX, bY, bZ, b0, b1, b2, b3, ev, aU, b4, ew, ex int32
	var aV, ey, aW, b5, ez, eA, aX, b6, aY, b7, eB, aZ, b8, eC, eD, a0 int32
	var eE, a1, b9, eF, eG, a2, ca, a3, cb, cc, cd, ce, cf, cg, eH, f int32
	var e, g, ch, eI, eJ, eK, a4, ci, cj, eL, ck, J, a5, cl, c, cm int32
	var cn, eM, eN, co, eO, eP, eQ, eR, a6, cp, cq, K, cr, p, eS, eT int32
	var a7, cs, eU, ct, a8, q, eV, eW, eX, eY, eZ, ak, cu, cv, e0, e1 int32
	var T, cw, cx, cy, L, cz, cA, e2, e3, e4, e5, U, a9, cB, cC, e6 int32
	var cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, V, al, N, fe, ff, r int32
	var cG, cH, cI, ba, fg, cJ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, am, an, O, fs, ft, s, cK, cL, bb, fu, cM, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, ao, bc, P, y, cN, cO, fG, fH, fI int32
	var cP, cQ, cR, cS, fJ, fK, bd, Q, cT, R, cU, cV, fL, fM, t, be int32
	var cW, cX, bf, fN, cY, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var ap, bg, u, cZ, c0, fZ, f0, f1, bh, bi, bj, bk, c1, c2, c3, c4 int32
	var c5, c6, c7, bl, bm, v, f2, f3, f4, n, c8, c9, da, f5, f6, f7 int32
	var bn, bo, bp, bq, db, aq, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, w, f8, f9, ga, o, dn, do, dp, gb, gc, gd, br, bs, bt, bu int32
	var dq, ar, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, z, A, B, C, D, E, as, W, at, au, av, aw, ax, dG, dH int32
	var ay, az, aA, aB, aC, aD, dI, dJ, F, aE, aF, G, H, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, bv, bw, bx, by, bz, dU, h, i, j int32
	var k, l, dV, dW, dX, dY, dZ, d0, d1, d2, aG, d3, d4, aH, d5, d6 int32
	var aI, d7, d8, X int32
	var ge, gf int64
	var gg, gh, gi, Y, Z, S, gj, gk, aJ, d9 float64
	_, _, _, _ = ej, er, eu, eR
	aa = 0
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bA = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gf
	if l3 == aa {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto j
	}
	if aK == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 65905
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bS = I + 6745
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto ax
	}
	bT = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto az
	}
	bU = I + 27635
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, I+124861, b)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	bZ = m.G1
	Fn9657(m, bZ+65881, 2182, bZ+2429)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
a:
	if h == 0 {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto m
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto o
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		X = j
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		X = j
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		X = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	X = j
	goto e
s:
	dU = m.G1
	Fn9657(m, dU+65881, bx, dU+2429)
	a = m.M
	h = bv
	i = bw
	j = 0
	k = by
	l = bz
	goto a
H:
	bv = dQ
	bw = 0
	bx = dR
	by = dS
	bz = dT
	goto s
I:
	if b3 == 0 {
		goto aB
	}
	ev = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[108])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		aV = aU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	aV = ex
aC:
	ey = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[109])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		aX = aW
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b5 + 1
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[109])))
	aX = eA
aD:
	b6 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[110])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= b7 {
		f = aV
		e = aX
		g = aY
		goto J
	}
	cc = aV
	cd = b7
	ce = b6 + 1045424
	cf = aX
	cg = aY
aE:
	*(*int32)(unsafe.Add(a, uint32(cg))) = cd + 1
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cc
	e = cf
	g = eH
J:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eI = m.G10
	if ch != eI {
		goto aF
	}
	gg = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	Y = gg
K:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto L
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto L
	}
	dQ = f
	dR = 2202
	dS = e
	dT = g
	goto H
aG:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto I
	}
	b2 = 0
	dQ = b0
	dR = 2193
	dS = b2
	dT = b2
	goto H
f:
	en = m.G18
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == en {
		goto M
	}
	eo = m.G17
	if x == eo {
		goto M
	}
	ep = m.G5
	if x != ep {
		goto aG
	}
M:
	eq = m.G18
	b3 = base.B2i32(x == eq)
	goto I
D:
	switch l2 + -1 {
	case 0:
		aQ = 0
		aR = aa
		goto N
	case 1:
		bM = aa
		goto O
	case 2:
		goto aH
	default:
		goto au
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
E:
	eb = m.G1
	ec = Fn9762(m, l3, l1+l2<<2, b+80, b+96, l2, aK, eb+65905)
	a = m.M
	if ec < 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE != 0 {
		aO = bE
		goto aI
	}
	ed = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto aJ
	}
	ee = m.G17
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
aJ:
	bG = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aO = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		aP = bH
		goto aK
	}
	ef = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[111])))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	aP = ab
aK:
	if l2 != 0 {
		x = aO
		d = aP
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg != 0 {
		x = aO
		d = aP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 65905
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 125320
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ac+124861, b+48)
	a = m.M
	goto j
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto E
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto F
at:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto G
N:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	if aQ != 0 {
		aT = aQ
		goto aQ
	}
	ek = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bP {
		goto aR
	}
	el = m.G17
	*(*int32)(unsafe.Add(a, uint32(el))) = bP + 1
aR:
	bQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	aT = bQ
aQ:
	if aR != 0 {
		x = aT
		d = aR
		goto f
	}
	em = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[111])))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	x = aT
	d = ag
	goto f
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	aQ = af
	aR = bM
	goto N
aH:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bM = ae
	goto O
av:
	bS = I + 7219
	goto aw
ax:
	bT = 1
	goto ay
az:
	bU = I + 125320
	goto aA
aB:
	eB = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[112])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		a0 = aZ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[112])))
	a0 = eD
aV:
	eE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[113])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		a2 = a1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[113])))
	a2 = eG
aW:
	ca = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[114])))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		f = a0
		e = a2
		g = a3
		goto J
	}
	cc = a0
	cd = cb
	ce = ca + 1045428
	cf = a2
	cg = a3
	goto aE
aF:
	eJ = m.G26
	if ch == eJ {
		gh = m.Env.PyLong_AsDouble(m, ah)
		a = m.M
		Y = gh
		goto K
	}
	gi = Fn9869(m, ah)
	a = m.M
	Y = gi
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		cj = a4
		goto aX
	}
	ci = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	cj = ci
aX:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= eL {
		goto aY
	}
	bd = cj
	Q = 0
	d9 = Y
aZ:
	if 1073741823 < bd {
		goto P
	}
	cT = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	R = m.Env.PyFloat_FromDouble(m, d9)
	a = m.M
	if R != 0 {
		goto a0
	}
	bv = f
	bw = Q
	bx = 2211
	by = e
	bz = g
	goto s
g:
	if F == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bv = f
	bw = aE
	bx = aF
	by = e
	bz = g
	goto s
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	F = az
	aE = aA
	aF = aB
	G = aC
	H = aD
	goto g
w:
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if as == 0 {
		F = at
		aE = au
		aF = av
		G = aw
		H = ax
		goto g
	}
	ay = as
	az = at
	aA = au
	aB = av
	aC = aw
	aD = ax
	goto Q
b:
	as = z
	W = e
	at = A
	au = B
	av = C
	aw = D
	ax = E
	goto w
S:
	dF = 0
	z = dF
	A = dF
	B = c
	C = dC
	D = dD
	E = dE
	goto b
T:
	dC = dA
	dD = dB
	dE = 0
	goto S
U:
	dA = dz
	dB = 0
	goto T
x:
	f8 = m.G5
	if c != f8 {
		o = c
		goto a1
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[115])))
	o = ga
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	do = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	dp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = 25
	bs = 31
	bt = 2
	bu = 7
	dq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ar = Fn9783(m, b+80, 3, gb+gc+gd, dp<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dp)>>(uint(bt)%32))&bu|(do<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(do)>>(uint(bt)%32))&bu)|(dq<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dq)>>(uint(bt)%32))&bu))
	a = m.M
	if ar != 0 {
		goto a3
	}
	z = w
	A = r
	B = c
	C = al
	D = 0
	E = o
	goto b
V:
	dm = 0
	z = dm
	A = dk
	B = c
	C = dl
	D = dm
	E = K
	goto b
y:
	f2 = m.G5
	if c != f2 {
		n = c
		goto a4
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[115])))
	n = f4
a4:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	da = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	db = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aq = Fn9783(m, b+80, 3, f5+f6+f7, da<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(da)>>(uint(bp)%32))&bq|(c9<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(c9)>>(uint(bp)%32))&bq)|(db<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(db)>>(uint(bp)%32))&bq))
	a = m.M
	if aq != 0 {
		goto a6
	}
	z = n
	A = 0
	B = c
	C = an
	D = v
	E = s
	goto b
z:
	dC = bl
	dD = 0
	dE = bm
	goto S
aY:
	ck = 0
	J = ck
	a5 = e + 16
	Z = Y
	cl = ck
a7:
	c = *(*int32)(unsafe.Add(a, uint32(a5)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G27
	if cn == eM {
		goto W
	}
	eN = m.G5
	if c == eN {
		goto W
	}
	co = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 28075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, co+27530, b+32)
	a = m.M
	a6 = 0
	z = c
	A = a6
	B = J
	C = 2203
	D = a6
	E = a6
	goto b
a9:
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = fK
	Q = c
	d9 = aJ
	goto aZ
W:
	if J == 0 {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	K = 0
	cr = 2204
	p = m.Env.PyFloat_FromDouble(m, base.F64_abs(Z))
	a = m.M
	if p == K {
		dz = cr
		goto U
	}
	eS = m.G5
	if f == eS {
		goto X
	}
	eT = m.G5
	if p == eT {
		goto X
	}
	S = *(*float64)(unsafe.Add(a, uint32(p)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a7) {
		goto ba
	}
	cs = 1
	eU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_lt(S, base.F64_convert_i32_s(eU*(cs-a7&3))) != 0 {
		L = cs
		goto c
	}
B:
	L = 0
c:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if L == 0 {
		goto bb
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[116])))
	if c == e3 {
		goto bc
	}
	e4 = m.G5
	if c == e4 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e5 != 1 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = U & 32
	cB = int32(uint32(U)>>2) & 7
	if cB == 1 {
		goto bd
	}
	if cB != 2 {
		goto be
	}
	if a9 == 0 {
		goto bf
	}
	if U&64 != 0 {
		goto bg
	}
	cC = 28
bh:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cC))))
	V = e6
h:
	if V != 66 {
		goto C
	}
bc:
	al = 2206
	N = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if N == 0 {
		bl = al
		bm = K
		goto z
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[117])))
	r = m.Env.PyObject_Format(m, N, ff)
	a = m.M
	if r != 0 {
		goto bi
	}
	cG = 0
	z = N
	A = cG
	B = c
	C = al
	D = cG
	E = K
	goto b
Z:
	cy = 0
	z = p
	A = cy
	B = c
	C = cr
	D = cx
	E = cy
	goto b
i:
	cw = 0
	if cw <= T {
		L = T
		goto c
	}
	cx = cw
	goto Z
X:
	e0 = m.Env.PyObject_RichCompare(m, p, f, int32(0))
	a = m.M
	e1 = Fn9785(m, e0)
	a = m.M
	T = e1
	goto i
ba:
	if uint64(base.I64_reinterpret_f64(S)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(S, float64(0)) == 0 {
		goto B
	}
	L = 1
	goto c
bj:
	ct = a7 & 3
	if base.F64_ge(S, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(ct) {
		goto B
	}
	if base.F64_lt(S, float64(1.073741824e+09)) != 0 {
		L = 1
		goto c
	}
bl:
	a8 = 0
	q = m.Env.PyObject_RichCompare(m, p, f, a8)
	a = m.M
	if q == a8 {
		cx = a8
		goto Z
	}
	eV = m.G18
	if q == eV {
		goto aa
	}
	eW = m.G17
	if q == eW {
		goto aa
	}
	eX = m.G5
	if q != eX {
		goto bm
	}
aa:
	eY = m.G18
	ak = base.B2i32(q == eY)
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		T = ak
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		T = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = ak
	goto i
bk:
	if ct == 0 {
		L = 1
		goto c
	}
	if base.F64_gt(S, float64(-1.073741824e+09)) != 0 {
		goto B
	}
	goto bl
bm:
	eZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ak = eZ
	goto bn
bb:
	bc = 2209
	P = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if P == 0 {
		bl = bc
		bm = K
		goto z
	}
	y = m.Env.PyNumber_InPlaceTrueDivide(m, P, f)
	a = m.M
	if y == 0 {
		dk = P
		dl = bc
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	fG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fH = m.G10
	if fG != fH {
		goto bo
	}
	gj = *(*float64)(unsafe.Add(a, uint32(y)+8))
	aJ = gj
bp:
	if base.F64_ne(aJ, float64(-1)) != 0 {
		goto ac
	}
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto ac
	}
	cP = 0
	z = y
	A = cP
	B = c
	C = bc
	D = cP
	E = K
	goto b
C:
	an = 2208
	O = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if O == 0 {
		dz = an
		goto U
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[118])))
	s = m.Env.PyObject_Format(m, O, ft)
	a = m.M
	if s != 0 {
		goto bq
	}
	dA = an
	dB = O
	goto T
be:
	if a9 == 0 {
		goto br
	}
	if U&64 != 0 {
		goto bs
	}
	cE = 28
bt:
	cF = c + cE
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	V = fd
	goto h
bf:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	V = fb
	goto h
bd:
	if a9 == 0 {
		goto bv
	}
	if U&64 != 0 {
		goto bw
	}
	cD = 28
bx:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+cD))))
	V = e7
	goto h
bg:
	cC = 20
	goto bh
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	V = e9
	goto h
bw:
	cD = 20
	goto bx
br:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fc
	goto bu
bs:
	cE = 20
	goto bt
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G27
	if ba != fg {
		goto by
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		w = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
	w = d
	goto x
by:
	fh = m.G26
	if ba != fh {
		goto bz
	}
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = fk
ae:
	if am != 0 {
		w = am
		goto x
	}
	dk = r
	dl = al
	goto V
bz:
	fl = m.G10
	if ba == fl {
		fm = m.G10
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = fo
		goto ae
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[119])))
	fr = m.Env.PyObject_Format(m, d, fq)
	a = m.M
	am = fr
	goto ae
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G27
	if bb != fu {
		goto bA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		v = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
	v = d
	goto y
bA:
	fv = m.G26
	if bb != fv {
		goto bB
	}
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = fy
ag:
	if ao != 0 {
		v = ao
		goto y
	}
	bl = an
	bm = s
	goto z
bB:
	fz = m.G10
	if bb == fz {
		fA = m.G10
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ao = fC
		goto ag
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[119])))
	fF = m.Env.PyObject_Format(m, d, fE)
	a = m.M
	ao = fF
	goto ag
bo:
	gk = m.Env.PyFloat_AsDouble(m, y)
	a = m.M
	aJ = gk
	goto bp
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cl + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS < fJ {
		J = c
		a5 = a5 + 4
		Z = aJ
		cl = cS
		goto a7
	}
	goto a9
a0:
	cU = 0
	cV = 2211
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[118])))
	t = m.Env.PyObject_Format(m, R, fM)
	a = m.M
	if t == 0 {
		be = 0
		as = be
		W = R
		at = be
		au = Q
		av = cV
		aw = cU
		ax = be
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G27
	if bf != fN {
		goto bC
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		u = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
	u = d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = 25
	bi = 31
	bj = 2
	bk = 7
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c2 = Fn9783(m, b+80, 3, fZ+f0+f1, c0<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c0)>>(uint(bj)%32))&bk|(cZ<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(cZ)>>(uint(bj)%32))&bk)|(c1<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c1)>>(uint(bj)%32))&bk))
	a = m.M
	if c2 != 0 {
		goto bD
	}
	c3 = 0
	as = t
	W = u
	at = c3
	au = Q
	av = cV
	aw = cU
	ax = c3
	goto w
bC:
	fO = m.G26
	if bf != fO {
		goto bE
	}
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ap = fR
ak:
	if ap != 0 {
		u = ap
		goto aj
	}
	bg = 0
	ay = t
	az = bg
	aA = Q
	aB = 2211
	aC = bg
	aD = bg
	goto Q
bE:
	fS = m.G10
	if bf == fS {
		fT = m.G10
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ap = fV
		goto ak
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[119])))
	fY = m.Env.PyObject_Format(m, d, fX)
	a = m.M
	ap = fY
	goto ak
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto am
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	h = f
	i = Q
	j = c2
	k = e
	l = g
	goto a
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < de {
		goto ao
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = df
	if df != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto ap
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = aq
	k = e
	l = g
	goto a
a3:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = ar
	k = e
	l = g
	goto a
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 20786
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27635
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+124861, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn10060(m, c5+20757, 288, c5+1596)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 20786
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27635
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+124861, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[123]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+1049380+a8<<2)+1564))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[124])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 291
a:
	cO = m.G1
	Fn10060(m, cO+20757, e, cO+1596)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn10181(m, l3, aV, c+80, c+56, l2, ad, dc+20786)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn10181(m, l3, aV, c+80, c+56, l2, ad, c7+20786)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn10060(m, bb+20757, 288, bb+1596)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 293
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 295
	goto a
av:
	bh = 293
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[124])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 295
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn10063(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G18
	if o == dA {
		goto G
	}
	dB = m.G17
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G18
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 296
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[128])))
	n = Fn10053(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G27
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 297
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 295
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn10200(m, c+80, 5, fi+fj+132, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 297
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	bD = Fn10055(m, R+920568, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G27
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G26
	if aD == dI {
		dJ = m.G26
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G10
	if aD == dM {
		dN = m.G10
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[135])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G26
	if aE != dU {
		goto aI
	}
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 297
	goto d
aI:
	dY = m.G10
	if aE == dY {
		dZ = m.G10
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[135])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 303
	goto a
aG:
	d = b
	e = 302
	goto a
aJ:
	bE = 303
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G18
	if t == d9 {
		goto K
	}
	ea = m.G17
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G18
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[132])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	bJ = Fn10055(m, S+920584, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 305
	goto a
aN:
	d = b
	e = 304
	goto a
aO:
	aG = 305
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[137])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G18
	if v == el {
		goto N
	}
	em = m.G17
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G18
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	bO = Fn10055(m, T+920600, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 307
	goto a
aS:
	d = b
	e = 306
	goto a
aT:
	bP = 307
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[139])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn10208(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[132])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	bT = Fn10055(m, U+920616, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 309
	goto a
aV:
	d = b
	e = 308
	goto a
aW:
	bU = 309
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[141])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn10208(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[132])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[142])))
	bY = Fn10055(m, V+920632, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 311
	goto a
aY:
	d = b
	e = 310
	goto a
aZ:
	aI = 311
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[137])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[139])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn10208(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[132])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143])))
	b2 = Fn10055(m, W+920648, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 313
	goto a
a1:
	d = b
	e = 312
	goto a
a2:
	aJ = 313
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[137])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[141])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn10208(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[132])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	b6 = Fn10055(m, X+920664, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 315
	goto a
a4:
	d = b
	e = 314
	goto a
a5:
	aK = 315
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[141])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn10208(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[125])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[133])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[132])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[145])))
	ce = Fn10055(m, cd+920680, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[146])))
	cg = Fn10055(m, cf+920696, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 316
	goto a
a8:
	d = b
	e = 319
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G12
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn10059(m, Z, cv, cw)
	a = m.M
	Fn10036(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn10095(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 296
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn10235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 73669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27635
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+124861, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn10060(m, c5+73640, 322, c5+1596)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 73669
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27635
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+124861, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[147])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[148])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[148]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+1049380+a8<<2)+1600))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[124])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 324
a:
	cO = m.G1
	Fn10060(m, cO+73640, e, cO+1596)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn10181(m, l3, aV, c+80, c+56, l2, ad, dc+73669)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn10181(m, l3, aV, c+80, c+56, l2, ad, c7+73669)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn10060(m, bb+73640, 322, bb+1596)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 326
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 328
	goto a
av:
	bh = 326
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[124])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 328
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn10063(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G18
	if o == dA {
		goto G
	}
	dB = m.G17
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G18
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 329
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[128])))
	n = Fn10053(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G27
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 330
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 328
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn10200(m, c+80, 5, fi+fj+127, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 330
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	bD = Fn10055(m, R+920736, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G27
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G26
	if aD == dI {
		dJ = m.G26
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G10
	if aD == dM {
		dN = m.G10
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[135])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G26
	if aE != dU {
		goto aI
	}
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 330
	goto d
aI:
	dY = m.G10
	if aE == dY {
		dZ = m.G10
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[135])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 336
	goto a
aG:
	d = b
	e = 335
	goto a
aJ:
	bE = 336
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G18
	if t == d9 {
		goto K
	}
	ea = m.G17
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G18
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[150])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[152])))
	bJ = Fn10055(m, S+920752, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 338
	goto a
aN:
	d = b
	e = 337
	goto a
aO:
	aG = 338
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[137])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G18
	if v == el {
		goto N
	}
	em = m.G17
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G18
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[153])))
	bO = Fn10055(m, T+920768, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 340
	goto a
aS:
	d = b
	e = 339
	goto a
aT:
	bP = 340
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[139])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn10208(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	bT = Fn10055(m, U+920784, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 342
	goto a
aV:
	d = b
	e = 341
	goto a
aW:
	bU = 342
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[141])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn10208(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	bY = Fn10055(m, V+920800, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 344
	goto a
aY:
	d = b
	e = 343
	goto a
aZ:
	aI = 344
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[137])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[139])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn10208(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[150])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	b2 = Fn10055(m, W+920816, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 346
	goto a
a1:
	d = b
	e = 345
	goto a
a2:
	aJ = 346
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[137])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[141])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn10208(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
	b6 = Fn10055(m, X+920832, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 348
	goto a
a4:
	d = b
	e = 347
	goto a
a5:
	aK = 348
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[141])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn10208(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[125])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[133])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[158])))
	ce = Fn10055(m, cd+920848, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[159])))
	cg = Fn10055(m, cf+920864, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 349
	goto a
a8:
	d = b
	e = 352
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G12
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn10059(m, Z, cv, cw)
	a = m.M
	Fn10036(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn10095(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 329
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn10858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, d2, c, d3, a3, a4, by, d4, d5, x, aA, d6, d7, d8, aB, bz int32
	var b, bA, bB, d9, a5, ea, O, bC, aC, eb, ec, ed, bD, bE, bF, ee int32
	var ef, eg, bG, bH, y, aD, bI, bJ, bK, eh, bL, ei, a6, ej, P, bM int32
	var bN, ek, el, em, bO, en, a7, eo, Q, bP, bQ, ep, eq, er, bR, z int32
	var e, bS, bT, R, es, bU, et, eu, a8, bV, ev, bW, bX, a9, n, ew int32
	var ex, ey, ez, eA, aE, bY, bZ, eB, b0, eC, S, ba, b1, bb, b2, b3 int32
	var b4, b5, T, bc, b6, bd, be, bf, eD, eE, bg, b7, eF, bh, b8, eG int32
	var b9, ca, eH, eI, eJ, cb, eK, eL, cc, eM, eN, eO, eP, eQ, cd, eR int32
	var eS, eT, eU, bi, o, eV, eW, eX, eY, eZ, aF, ce, cf, e0, e1, bj int32
	var p, e2, e3, e4, e5, e6, aG, cg, ch, bk, bl, v, ci, U, cj, aH int32
	var f, ck, cl, d, e7, e8, e9, cm, fa, fb, bm, w, cn, fc, bn, fd int32
	var V, co, cp, fe, ff, fg, cq, A, cr, cs, ct, cu, cv, cw, cx, fh int32
	var fi, cy, cz, cA, cB, fj, fk, fl, fm, fn, fo, fp, fq, B, cC, cD int32
	var cE, fr, bo, fs, W, cF, cG, ft, fu, fv, cH, q, cI, fw, bp, fx int32
	var X, cJ, cK, fy, fz, fA, cL, r, fB, fC, bq, br, cM, cN, cO, cP int32
	var cQ, C, cR, J, fD, D, cS, K, cT, cU, cV, cW, cX, cY, bs, cZ int32
	var c0, h, c1, c2, c3, c4, c5, c6, fE, bt, fF, Y, c7, c8, fG, fH int32
	var fI, c9, s, fJ, da, fK, db, fL, fM, E, dc, dd, fN, F, de, fO int32
	var fP, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bu, dq, fQ, bv int32
	var fR, Z, dr, ds, fS, fT, fU, dt, t, fV, du, fW, dv, fX, fY, aa int32
	var dw, dx, aI, dy, dz, dA, aJ, u, fZ, dB, f0, dC, f1, f2, ab, dD int32
	var dE, k, l, dF, ac, ad, ae, dG, dH, dI, dJ, dK, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, dL, dM, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, dN, dO, av, aw, ax int32
	var G, H, aX, I, dP, dQ, dR, dS, dT, dU, dV, bw, aY, aZ, a0, a1 int32
	var dW, dX, i, j, g, dY, dZ, a2, d0, d1, ay, az int32
	var f3 int64
	var f4, f5, L, N, f6 float64
	_, _ = d8, ed
	bx = 0
	d2 = m.G0
	c = d2 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	d3 = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f3
	if l3 == bx {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto f
	}
	if a3 == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 25942
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 125320
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+124861, c)
	a = m.M
f:
	bH = m.G1
	Fn10791(m, bH+25915, 77, bH+3429)
	a = m.M
	ay = 0
	az = c
i:
	m.G0 = az + 64
	return ay
c:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a2 == 0 {
		ay = i
		az = g
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d0 {
		ay = i
		az = g
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1
	if d1 != 0 {
		ay = i
		az = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ay = i
	az = g
	goto i
C:
	dW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dW {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dX
	if dX != 0 {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	i = aY
	j = aZ
	g = a0
	goto c
j:
	if G == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	dV = m.G1
	Fn10791(m, dV+25915, aX, dV+3429)
	a = m.M
	bw = 0
	if ax == bw {
		i = bw
		j = av
		g = aw
		goto c
	}
	aY = bw
	aZ = av
	a0 = aw
	a1 = ax
	goto C
r:
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	av = ao
	aw = ap
	ax = aq
	G = ar
	H = as
	aX = at
	I = au
	goto j
k:
	if af == 0 {
		av = ag
		aw = ah
		ax = ai
		G = aj
		H = ak
		aX = al
		I = am
		goto j
	}
	an = af
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
	goto r
D:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	af = aQ
	ag = aS
	ah = c
	ai = aT
	aj = aU
	ak = aD
	al = aV
	am = aW
	goto k
l:
	aQ = aK
	aR = aL
	aS = aM
	aT = 0
	aU = aN
	aV = aO
	aW = aP
	goto D
E:
	dK = 0
	aK = dK
	aL = dG
	aM = dH
	aN = dI
	aO = dJ
	aP = dK
	goto l
h:
	dG = ac
	dH = ad
	dI = 0
	dJ = ae
	goto E
d:
	dF = m.G1
	Fn10791(m, dF+25915, k, dF+3429)
	a = m.M
	i = 0
	j = l
	g = c
	goto c
s:
	aD = 0
	bI = Fn10859(m, b, y)
	a = m.M
	if aD <= bI {
		goto aq
	}
	ac = y
	ad = b
	ae = 78
	goto h
ar:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto as
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bG = Fn10793(m, a5)
	a = m.M
	if bG != 0 {
		y = bG
		goto s
	}
at:
	k = 78
	l = b
	goto d
au:
	if x == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
av:
	bB = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[161])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d9, a5, ea)
	a = m.M
	if O == 0 {
		goto ar
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		y = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bC + 1
	y = O
	goto s
z:
	if l2 != 1 {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	b = aB
	goto t
A:
	d4 = m.G1
	d5 = Fn10838(m, l3, l1+l2<<2, c+56, c+52, l2, a3, d4+25942)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d5 < 0 {
		goto au
	}
	if l2 != 0 {
		b = x
		goto t
	}
	if x != 0 {
		b = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 25942
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 125320
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aA+124861, c+32)
	a = m.M
	goto f
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	goto A
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	eh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[161])))
	if bI == 0 {
		goto ay
	}
	ei = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[163])))
	ej = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a6, ej)
	a = m.M
	if P == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		u = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bM + 1
	u = P
G:
	fZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[164])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dC == 0 {
		goto aA
	}
	f1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, u, dB)
	a = m.M
	ab = f1
aB:
	if ab != 0 {
		goto aC
	}
	ac = u
	ad = b
	ae = 79
	goto h
ay:
	en = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[162])))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a7, eo)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		z = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
	z = Q
H:
	e = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if e != 0 {
		goto aE
	}
	dy = z
	dz = b
	dA = 80
aF:
	aJ = 0
	an = dy
	ao = dz
	ap = c
	aq = aJ
	ar = aJ
	as = aJ
	at = dA
	au = aJ
	goto r
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto I
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bN, el)
	a = m.M
	if em != 0 {
		goto aG
	}
	k = 79
	l = b
	goto d
I:
	bO = Fn10793(m, a6)
	a = m.M
	if bO != 0 {
		u = bO
		goto G
	}
	k = 79
	l = b
	goto d
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto J
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bQ, eq)
	a = m.M
	if er != 0 {
		goto aH
	}
	k = 80
	l = b
	goto d
J:
	bR = Fn10793(m, a7)
	a = m.M
	if bR != 0 {
		z = bR
		goto H
	}
	k = 80
	l = b
	goto d
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	es = m.G10
	if R != es {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G10
	if bU != et {
		goto aJ
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(f4, f5) == 0 {
		goto b
	}
	f = 1
a:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if f != 0 {
		goto aK
	}
	d = b
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G26
	if e7 != e8 {
		goto aL
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e9&2 != 0 {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		w = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	w = d
M:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[161])))
	bn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[165])))
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bn, fd)
	a = m.M
	if V == 0 {
		goto aN
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		A = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = co + 1
	A = V
N:
	cr = 0
	cs = Fn10859(m, w, A)
	a = m.M
	if cr <= cs {
		goto aO
	}
	aK = w
	aL = A
	aM = d
	aN = cr
	aO = 83
	aP = 0
	goto l
m:
	dG = e
	dH = b
	dI = aI
	dJ = 80
	goto E
n:
	f = int32(uint32(aH) >> 31)
	goto a
v:
	if U == 0 {
		f = bc
		goto a
	}
	if S&2 != 0 {
		goto aP
	}
	cj = U
aQ:
	aH = cj
	goto n
b:
	f = 0
	goto a
e:
	ci = 0
	if v < ci {
		aI = ci
		goto m
	}
	f = v
	goto a
w:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	v = bl
	goto e
O:
	bj = 0
	p = m.Env.PyObject_RichCompare(m, b, e, bj)
	a = m.M
	if p == bj {
		aI = bj
		goto m
	}
	e2 = m.G18
	if p == e2 {
		goto P
	}
	e3 = m.G17
	if p == e3 {
		goto P
	}
	e4 = m.G5
	if p != e4 {
		goto aR
	}
P:
	e5 = m.G18
	aG = base.B2i32(p == e5)
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		v = aG
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		v = aG
		goto e
	}
	bk = p
	bl = aG
	goto w
aT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = e0 - e1
	goto v
Q:
	f = int32(uint32(cb) >> 31)
	goto a
g:
	bi = 0
	o = m.Env.PyObject_RichCompare(m, b, e, bi)
	a = m.M
	if o == bi {
		aI = bi
		goto m
	}
	eV = m.G18
	if o == eV {
		goto R
	}
	eW = m.G17
	if o == eW {
		goto R
	}
	eX = m.G5
	if o != eX {
		goto aU
	}
R:
	eY = m.G18
	aF = base.B2i32(o == eY)
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		v = aF
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		v = aF
		goto e
	}
	bk = o
	bl = aF
	goto w
aI:
	eB = m.G26
	if R != eB {
		goto aW
	}
	if b == e {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G26
	if b0 != eC {
		goto aX
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != ba {
		goto aY
	}
	T = int32(uint32(S) >> 3)
aZ:
	bc = 0
	if T == bc {
		f = bc
		goto a
	}
	if T == 1 {
		goto aT
	}
	b6 = T<<2 + 8
	bd = T
	be = b + b6
	bf = e + b6
a0:
	eD = *(*int32)(unsafe.Add(a, uint32(be)))
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = eD - eE
	if uint32(bd) < 2 {
		U = bg
		goto v
	}
	b7 = -4
	if bg == 0 {
		bd = bd + -1
		be = be + b7
		bf = bf + b7
		goto a0
	}
	U = bg
	goto v
aJ:
	eu = m.G26
	if bU != eu {
		goto g
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a8) {
		goto a1
	}
	bV = 1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(ev*(bV-a8&3))) == 0 {
		goto b
	}
	f = bV
	goto a
a1:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto a2
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a2:
	bW = a8 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto a3
	}
	bX = 1
	if uint32(bX) < uint32(bW) {
		goto b
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		f = bX
		goto a
	}
a4:
	a9 = 0
	n = m.Env.PyObject_RichCompare(m, b, e, a9)
	a = m.M
	if n == a9 {
		aI = a9
		goto m
	}
	ew = m.G18
	if n == ew {
		goto S
	}
	ex = m.G17
	if n == ex {
		goto S
	}
	ey = m.G5
	if n != ey {
		goto a5
	}
S:
	ez = m.G18
	aE = base.B2i32(n == ez)
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		v = aE
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ == 0 {
		bk = n
		bl = aE
		goto w
	}
	v = aE
	goto e
a3:
	if bW == 0 {
		f = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto a4
a5:
	eA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aE = eA
	goto a6
aW:
	eH = m.G27
	if R != eH {
		goto a7
	}
	if b == e {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eJ = m.G27
	if eI != eJ {
		goto g
	}
	cb = m.Env.PyUnicode_Compare(m, b, e)
	a = m.M
	if cb != -1 {
		goto Q
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto Q
	}
	ac = e
	ad = b
	ae = 80
	goto h
aX:
	eF = m.G10
	if b0 != eF {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bh) {
		goto a8
	}
	b8 = 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(N, base.F64_convert_i32_s(eG*(b8-bh&3))) != 0 {
		f = b8
		goto a
	}
	goto b
aY:
	b1 = 3
	bb = S & b1
	b2 = ba & b1
	if !(uint32(bb) <= uint32(b2)) {
		aH = -1
		goto n
	}
	if !(uint32(b2) <= uint32(bb)) {
		aH = 1
		goto n
	}
	b3 = 3
	b4 = int32(uint32(S) >> (uint(b3) % 32))
	b5 = (b4 - int32(uint32(ba)>>(uint(b3)%32))) * (1 - bb)
	if b5 != 0 {
		aH = b5
		goto n
	}
	T = b4
	goto aZ
a8:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto a9
	}
	if base.F64_gt(N, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a9:
	b9 = bh & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto ba
	}
	ca = 1
	if uint32(ca) < uint32(b9) {
		f = ca
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto O
ba:
	if b9 == 0 {
		goto b
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto O
	}
	f = 1
	goto a
a7:
	eL = m.G31
	if R != eL {
		goto bb
	}
	if b == e {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G31
	if cc != eM {
		goto bc
	}
	eN = Fn10860(m, b, e)
	a = m.M
	f = eN
	goto a
bb:
	eQ = m.G32
	if R != eQ {
		goto g
	}
	if b == e {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G32
	if cd != eR {
		goto bd
	}
	eS = Fn10862(m, b, e)
	a = m.M
	f = eS
	goto a
bc:
	eO = m.G32
	if cc != eO {
		goto g
	}
	eP = Fn10861(m, b, e)
	a = m.M
	f = eP
	goto a
bd:
	eT = m.G31
	if cd != eT {
		goto g
	}
	eU = Fn10863(m, b, e)
	a = m.M
	f = eU
	goto a
aU:
	eZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = eZ
	goto aV
aR:
	e6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aG = e6
	goto aS
aP:
	cj = 0 - U
	goto aQ
aK:
	dq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[161])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[163])))
	fR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bv, fR)
	a = m.M
	if Z == 0 {
		goto be
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		t = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr + 1
	t = Z
T:
	fV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[166])))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dv == 0 {
		goto bf
	}
	fX = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	aa = fX
bg:
	if aa != 0 {
		goto bh
	}
	ac = t
	ad = b
	ae = 81
	goto h
U:
	dy = w
	dz = d
	dA = 83
	goto aF
bi:
	cE = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[161])))
	bo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[167])))
	fs = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fr, bo, fs)
	a = m.M
	if W == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cF + 1
	q = W
V:
	cI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[161])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[168])))
	fx = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bp, fx)
	a = m.M
	if X == 0 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		r = X
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	r = X
W:
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G12
	if fB == fC {
		goto bl
	}
	cQ = -2147483648
	C = 0
	cR = c + 60
	J = r
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	fD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[169])))
	if D == 0 {
		cZ = C
		c0 = J
		goto bn
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cS + 1
bo:
	K = m.Env.PyObject_Vectorcall(m, J, cR, cQ, D)
	a = m.M
	if C == 0 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	bs = 0
	if K != 0 {
		goto bp
	}
	cZ = bs
	c0 = 0
bn:
	aK = 0
	aL = q
	aM = d
	aN = cZ
	aO = 85
	aP = c0
	goto l
Z:
	if bm != 0 {
		w = bm
		goto M
	}
	k = 83
	l = d
	goto d
aL:
	fb = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	bm = fb
	goto Z
aM:
	fa = Fn10864(m, d)
	a = m.M
	bm = fa
	goto Z
aN:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn10793(m, bn)
	a = m.M
	if cq == 0 {
		goto U
	}
	A = cq
	goto N
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if cs == 0 {
		goto bi
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G26
	fi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[170])))
	if cx != fh {
		goto br
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz&-8 != 8 {
		goto bs
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cz&3 != 0 {
		goto bt
	}
	cB = cA
bu:
	fj = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(cB), float64(1000)))
	a = m.M
	B = fj
y:
	if B != 0 {
		goto bv
	}
	k = 84
	l = d
	goto d
br:
	fo = m.G10
	if cx != fo {
		goto bw
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fp = m.Env.PyFloat_FromDouble(m, base.F64_div(f6, float64(1000)))
	a = m.M
	B = fp
	goto y
bs:
	fk = m.G26
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+120))
	fn = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	B = fn
	goto y
bt:
	cB = 0 - cA
	goto bu
bw:
	fq = m.Env.PyNumber_InPlaceTrueDivide(m, d, cy)
	a = m.M
	B = fq
	goto y
bv:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		d = B
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		d = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = B
	goto u
bj:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	ft = m.G22
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cG, fu)
	a = m.M
	if fv != 0 {
		goto bx
	}
	k = 85
	l = d
	goto d
ac:
	cH = Fn10793(m, bo)
	a = m.M
	if cH != 0 {
		q = cH
		goto V
	}
	k = 85
	l = d
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	ac = q
	ad = d
	ae = 85
	goto h
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto by
	}
	fy = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cK, fz)
	a = m.M
	if fA == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cL = Fn10793(m, bp)
	a = m.M
	if cL == 0 {
		goto ad
	}
	r = cL
	goto W
bl:
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cM + 1
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cN + 1
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cQ = 1
	C = br
	cR = c + 56
	J = bq
	goto bm
bp:
	h = Fn10865(m, q, K)
	a = m.M
	if h == 0 {
		aK = K
		aL = q
		aM = d
		aN = bs
		aO = 85
		aP = 0
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + 1
bB:
	c6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[161])))
	bt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[171])))
	fF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bt, fF)
	a = m.M
	if Y == 0 {
		goto bC
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		s = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7 + 1
	s = Y
ah:
	fJ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[172])))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if db == 0 {
		goto bD
	}
	fL = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	E = fL
bE:
	if E != 0 {
		goto bF
	}
	aQ = h
	aR = s
	aS = d
	aT = h
	aU = bs
	aV = 86
	aW = 0
	goto D
ai:
	bu = 0
	an = h
	ao = d
	ap = c
	aq = h
	ar = bu
	as = bu
	at = 86
	au = bu
	goto r
bC:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	fG = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, c8, fH)
	a = m.M
	if fI == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn10793(m, bt)
	a = m.M
	if c9 == 0 {
		goto ai
	}
	s = c9
	goto ah
bD:
	fM = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	E = fM
	goto bE
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	fN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[173])))
	if F != 0 {
		goto bH
	}
	dn = h
	do = E
bI:
	dp = 0
	af = dn
	ag = d
	ah = c
	ai = h
	aj = dp
	ak = do
	al = 86
	am = dp
	goto k
bH:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = de + 1
bJ:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[174])))
	df = m.Env.PyObject_VectorcallMethod(m, fP, c+56, int32(-2147483647), F)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto al
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	if df != 0 {
		aY = df
		aZ = d
		a0 = c
		a1 = h
		goto C
	}
	dm = 0
	dn = dm
	do = dm
	goto bI
be:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto an
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ds, fT)
	a = m.M
	if fU != 0 {
		goto bK
	}
	k = 81
	l = b
	goto d
an:
	dt = Fn10793(m, bv)
	a = m.M
	if dt != 0 {
		t = dt
		goto T
	}
	k = 81
	l = b
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bf:
	fY = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	aa = fY
	goto bg
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		i = aa
		j = b
		g = c
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		i = aa
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = aa
	j = b
	g = c
	goto c
aA:
	f2 = m.Env.PyObject_GetAttr(m, u, dB)
	a = m.M
	ab = f2
	goto aB
aC:
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		i = ab
		j = b
		g = c
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		i = ab
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = ab
	j = b
	g = c
	goto c
}
