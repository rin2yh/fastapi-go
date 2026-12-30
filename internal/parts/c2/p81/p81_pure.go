//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p80"
	"unsafe"
)

func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 122704
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+122245, b)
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
	Fn646(m, bi+91890, 111, bi+3939)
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
	el = m.G22
	if d == el {
		goto o
	}
	em = m.G21
	if d == em {
		goto o
	}
	en = m.G5
	if d != en {
		goto T
	}
o:
	eo = m.G22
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
	eC = m.G27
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
	k = Fn639(m, D, bQ, bR)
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
	Fn646(m, dh+91890, t, dh+3939)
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
	du = Fn692(m, l3, l1+l2<<2, b+64, b+112, l2, ab, dt+92332, aH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122704
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, J+122245, b+32)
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
	ev = m.G27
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
	V = Fn639(m, B, bz, bA)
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
	er = m.G13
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
	bu = Fn648(m, au)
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
	ey = m.G13
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bK, ez)
	a = m.M
	if eA == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bL = Fn648(m, ax)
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
	Fn646(m, de+91890, g, de+3939)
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
	eS = m.G27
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
	ci = Fn639(m, F, cf, cg)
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
	eM = m.G13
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
	ca = Fn648(m, aB)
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
	Fn646(m, dd+91890, aE, dd+3939)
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
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 59474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27185
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+122245, b)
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
	Fn1707(m, dE+59438, 313, dE+3009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 59474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27185
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, at+122245, b+32)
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
	dY = m.G27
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
	g = Fn1696(m, I, bm, bn)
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
	dZ = m.G22
	if g == dZ {
		goto C
	}
	d0 = m.G21
	if g == d0 {
		goto C
	}
	d1 = m.G5
	if g != d1 {
		goto av
	}
C:
	d2 = m.G22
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
	Fn1707(m, dm+59438, ao, dm+3009)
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
	dM = Fn1792(m, l3, a4, b+80, b+64, l2, W, dL+59474)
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
	dH = Fn1792(m, l3, a4, b+80, b+64, l2, W, dG+59474)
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
	Fn1707(m, dr+59438, e, dr+3009)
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
	dU = m.G13
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bh = Fn1710(m, aH)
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
	eX = m.G27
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
	ak = Fn1696(m, R, c7, c8)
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
	d5 = m.G13
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bz, d6)
	a = m.M
	if d7 != 0 {
		goto aX
	}
	e = 338
	goto a
O:
	bA = Fn1710(m, aK)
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
	eP = m.G27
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
	aa = Fn1696(m, Q, cJ, cK)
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
	Fn1707(m, cB+59438, aS, cB+3009)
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
	bR = Fn1832(m, p, u)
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
	ei = m.G13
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
	bP = Fn1710(m, aL)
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
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bY, eo)
	a = m.M
	if ep != 0 {
		goto bh
	}
	e = 344
	goto a
Z:
	bZ = Fn1710(m, aM)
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
	eJ = m.G27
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
	cw = Fn1696(m, P, cu, cv)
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
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, co, eG)
	a = m.M
	if eH == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cp = Fn1710(m, aP)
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
	Fn1707(m, cT+59438, 344, cT+3009)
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
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, av, dV, aw, ax, a0, ay, a1, az, a2, aA, a3, aB, dW, dX int32
	var a4, dY, a5, dZ, a6, aC, a7, d0, a8, d1, a9, aD, ba, d2, bb, d3 int32
	var bc, aE, d4, S, d5, d6, d7, T, bd, be, B, U, bf, bg, V, bh int32
	var bi, bj, W, bk, aF, aG, aH, aI, bl, d8, bm, d9, bn, aJ, ea, bo int32
	var eb, bp, aK, ec, bq, ed, br, h, X, Y, u, bs, bt, bu, ee, aL int32
	var ef, K, bv, C, eg, bw, bx, by, eh, ei, ej, Z, bz, bA, aa, bB int32
	var bC, ab, bD, bE, bF, bG, ek, el, em, bH, aM, v, en, bI, eo, bJ int32
	var ep, eq, j, bK, bL, er, es, ac, aN, bM, bN, bO, bP, bQ, bR, L int32
	var bS, bT, et, ad, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, eu, l int32
	var b3, ev, ew, k, b4, b5, b6, b7, b8, b9, ex, ca, cb, w, ey, cc int32
	var cd, ez, eA, ce, d, eB, cf, cg, x, ch, ci, cj, ae, eC, ck, y int32
	var eD, af, aO, cl, cm, cn, co, D, N, cp, cq, aP, c, cr, cs, ct int32
	var cu, cv, cw, cx, O, eE, aQ, z, eF, cy, aR, cz, aS, cA, eG, ag int32
	var f, g, cB, cC, eH, eI, ah, cD, cE, cF, cG, ai, cH, cI, cJ, cK int32
	var cL, cM, cN, eJ, cO, eK, cP, eL, cQ, E, F, G, H, eM, cR, eN int32
	var eO, eP, cS, eQ, eR, eS, eT, i, cT, cU, cV, cW, eU, eV, eW, eX int32
	var eY, aT, cX, cY, eZ, aU, cZ, aj, c0, c1, c2, c3, P, ak, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, al, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, e0, e1, do, e2, e3, e4, e5, I, dp, dq, dr, ds, e6 int32
	var e7, aV, aW, dt, du, am, an, dv, dw, n, o, p, q, ao, dx, dy int32
	var aX, Q, aY, dz, ap, dA, dB, aq, dC, dD, dE, dF, dG, aZ, r, s int32
	var t, dH, dI, A, J, dJ, dK, ar, dL, dM, as, dN, dO, at, dP, dQ int32
	var au, dR, dS, R int32
	var dT, e8, e9 int64
	_, _, _ = d7, eg, ej
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	av = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	e8 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e9
	if l3 == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto h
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
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 6266
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	bw = C + 6388
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 1 {
		goto au
	}
	bx = 4
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	if l2 < 1 {
		goto aw
	}
	by = C + 27185
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, C+122245, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bF = m.G1
	Fn2709(m, bF+6253, 979, bF+4148)
	a = m.M
	R = 0
d:
	m.G0 = b + 112
	return R
e:
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto M
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		R = A
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		R = A
		goto d
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		R = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	R = A
	goto d
b:
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		A = s
		J = t
		goto e
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		A = s
		J = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = s
	J = t
	goto e
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto p
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	dG = m.G1
	Fn2709(m, dG+6253, dz, dG+4148)
	a = m.M
	aZ = 0
	if aX == aZ {
		A = aZ
		J = aY
		goto e
	}
	r = aX
	s = aZ
	t = aY
	goto b
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	aX = n
	Q = o
	aY = q
	dz = p
	goto N
O:
	n = 0
	o = dw
	p = 985
	q = h
	goto a
P:
	dw = 0
	goto O
Q:
	en = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	eo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bJ == 0 {
		goto ay
	}
	ep = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, v, bI)
	a = m.M
	j = ep
az:
	if j == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = m.G27
	if er == es {
		goto aA
	}
	bQ = 0
	bR = b + 84
	L = j
	bS = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bT = 0
	et = Fn2720(m, L, bR, bS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = et
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == bT {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e != 0 {
		goto aC
	}
	aX = bW
	Q = 0
	aY = h
	dz = 985
	goto N
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto T
	}
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bG, el)
	a = m.M
	if em != 0 {
		goto aE
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	dw = bH
	goto O
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aF:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[42])))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aL, ef)
	a = m.M
	if K == bt {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto Q
H:
	B = 0
	switch l2 + -1 {
	case 0:
		aF = B
		aG = B
		aH = B
		goto U
	case 1:
		bi = B
		bj = B
		goto V
	case 2:
		bg = B
		goto W
	case 3:
		goto aH
	default:
		goto ar
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
I:
	aB = 0
	dW = m.G1
	dX = Fn2835(m, l3, l1+l2<<2, b+80, aB, b+64, l2, aw, dW+6266, aB)
	a = m.M
	if dX < aB {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 != 0 {
		aC = a4
		goto aI
	}
	dY = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < a5 {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a5 + 1
aJ:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	aC = a6
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 != 0 {
		aD = a7
		goto aK
	}
	d0 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < a8 {
		goto aL
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = a8 + 1
aL:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	aD = a9
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ba != 0 {
		aE = ba
		goto aM
	}
	d2 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bb {
		goto aN
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bb + 1
aN:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	aE = bc
aM:
	if l2 != 0 {
		h = aC
		X = aD
		Y = aE
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d4 != 0 {
		h = aC
		X = aD
		Y = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 6266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 122704
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, S+122245, b+32)
	a = m.M
	goto h
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	goto J
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	goto K
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto L
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if aF != 0 {
		aJ = aF
		goto aT
	}
	d8 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bm {
		goto aU
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm + 1
aU:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	aJ = bn
aT:
	if aG != 0 {
		aK = aG
		goto aV
	}
	ea = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bo {
		goto aW
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bo + 1
aW:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	aK = bp
aV:
	if aH != 0 {
		h = aJ
		X = aK
		Y = aH
		goto f
	}
	ec = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bq {
		goto aX
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bq + 1
aX:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	h = aJ
	X = aK
	Y = br
	goto f
V:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bk {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bk + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aF = W
	aG = bi
	aH = bj
	goto U
W:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bh {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bh + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bi = V
	bj = bg
	goto V
aH:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bg = U
	goto W
as:
	bw = C + 6849
	goto at
au:
	bx = 1
	goto av
aw:
	by = C + 122704
	goto ax
T:
	aM = Fn2728(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	if aM == 0 {
		goto P
	}
	v = aM
	goto Q
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ay:
	eq = m.Env.PyObject_GetAttr(m, v, bI)
	a = m.M
	j = eq
	goto az
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM + 1
a1:
	bN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bN + 1
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	bQ = ac
	bR = b + 80
	L = aN
	bS = 2
	goto aB
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b1 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	b2 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		b9 = u
		goto a4
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
a5:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[45])))
	k = m.Env.PyObject_VectorcallMethod(m, ew, b+80, int32(-2147483647), l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if k != 0 {
		goto a6
	}
	b9 = b8
a4:
	n = 0
	o = b9
	p = 986
	q = e
	goto a
a6:
	ex = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[46])))
	w = m.Env.X_PyType_Lookup(m, ca, cb)
	a = m.M
	if w == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+136))
	if cc != 0 {
		goto a8
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		d = w
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cd + 1
	d = w
ab:
	eB = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[47])))
	x = m.Env.X_PyType_Lookup(m, cf, cg)
	a = m.M
	if x == 0 {
		goto a9
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+136))
	if ci != 0 {
		goto ba
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	ck = ch
	y = x
bc:
	eD = m.G27
	if ck == eD {
		goto bd
	}
	D = 0
	N = y
	cp = b + 84
	cq = -2147483648
be:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	c = Fn2720(m, N, cp, cq, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if D == aP {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	if c == cv {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aQ = eE
bf:
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == 0 {
		goto bg
	}
	eF = m.G5
	if z != eF {
		goto bh
	}
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cy != 0 {
		aQ = cy
		goto bf
	}
	aR = 0
	ag = aR
	f = aR
	g = aR
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bj:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483647), cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ae
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if ah == cF {
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ag
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	if ai == cH {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	eJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[49])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cP != 0 {
		goto bl
	}
	eL = m.Env.PyObject_Call(m, d, cO, int32(0))
	a = m.M
	I = eL
af:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if I != 0 {
		goto bm
	}
	n = c
	o = 0
	p = 986
	q = e
	goto a
bn:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = dn + 1
	r = c
	s = dv
	t = e
	goto b
g:
	n = 0
	o = am
	p = an
	q = e
	goto a
ah:
	am = 0
	an = 986
	goto g
a8:
	ce = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, w, k, ca)
	a = m.M
	if ce != 0 {
		d = ce
		goto ab
	}
	goto ah
a7:
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, cb)
	a = m.M
	goto ah
u:
	aV = 0
	aW = 986
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		am = aV
		an = aW
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		am = aV
		an = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = aV
	an = aW
	goto g
a9:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto u
ba:
	ae = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, x, k, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if ae == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ck = eC
	y = ae
	goto bc
bd:
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cm + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	D = aO
	N = af
	cp = b + 80
	cq = 1
	goto be
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cz + 1
bq:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cA + 1
br:
	eG = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	ag = z
	f = aS
	g = eG
	goto bi
bl:
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12537)
	a = m.M
	if e1 != 0 {
		goto aj
	}
	do = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		I = do
		goto af
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto aj
	}
	e3 = m.G1
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+50997)
	a = m.M
aj:
	I = 0
	goto af
bk:
	cQ = m.G1
	Fn2709(m, cQ+6253, 987, cQ+4148)
	a = m.M
	Fn2710(m, O, b+100, b+108, b+104)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if H == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+64))
	if cR != 0 {
		goto bs
	}
	eN = m.Env.PyObject_Call(m, d, H, int32(0))
	a = m.M
	i = eN
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	if i == 0 {
		goto y
	}
	eU = m.G22
	if i == eU {
		goto an
	}
	eV = m.G21
	if i == eV {
		goto an
	}
	eW = m.G5
	if i != eW {
		goto bt
	}
an:
	eX = m.G22
	aT = base.B2i32(i == eX)
bu:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if aT < 0 {
		goto y
	}
	if aT != 0 {
		goto bv
	}
	eZ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2748(m, eZ, E, F, G)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ag
	if aj == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	P = 0
	ak = 986
	if g == P {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		n = c
		o = P
		p = ak
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = c
	o = P
	p = ak
	q = e
	goto a
bv:
	if E == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	if F == c8 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if G == db {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	de = *(*int32)(unsafe.Add(a, uint32(O)+92))
	al = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ag
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	if al == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn <= 1073741823 {
		goto bn
	}
	r = c
	s = dm
	t = e
	goto b
bs:
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+12537)
	a = m.M
	if eP != 0 {
		goto ap
	}
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, d, H, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cS != 0 {
		i = cS
		goto ak
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto ap
	}
	eR = m.G1
	eS = m.G16
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+50997)
	a = m.M
ap:
	i = 0
	goto ak
bt:
	eY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aT = eY
	goto bu
bm:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(dr <= 1073741823) {
		r = c
		s = ah
		t = e
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		r = c
		s = ah
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = c
	s = ah
	t = e
	goto b
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fn = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 50126
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27185
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bp = L + 6388
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto ap
	}
	bq = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, L+122245, b)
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
	Fn2709(m, dS+50113, 1320, dS+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 50126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27185
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, ar+122245, b+32)
	a = m.M
	goto h
c:
	ec = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == ec {
		goto G
	}
	ed = m.G21
	if p == ed {
		goto G
	}
	ee = m.G5
	if p != ee {
		goto ar
	}
G:
	ef = m.G22
	bt = base.B2i32(p == ef)
as:
	if bt != 0 {
		goto H
	}
	eg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[53])))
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[54])))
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
	em = m.G22
	if q == em {
		goto J
	}
	en = m.G21
	if q == en {
		goto J
	}
	eo = m.G5
	if q != eo {
		goto ax
	}
J:
	ep = m.G22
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
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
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
	Fn2709(m, dw+50113, g, dw+4148)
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
	dX = Fn2835(m, l3, l1+l2<<2, b+64, aC, b+96, l2, ax, dW+50126, aC)
	a = m.M
	if dX < aC {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba != 0 {
		V = ba
		goto aC
	}
	dY = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bb {
		goto aD
	}
	dZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb + 1
aD:
	bc = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	V = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd != 0 {
		W = bd
		goto aE
	}
	d0 = m.G21
	be = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < be {
		goto aF
	}
	d1 = m.G21
	*(*int32)(unsafe.Add(a, uint32(d1))) = be + 1
aF:
	bf = m.G21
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
	d4 = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bl {
		goto aN
	}
	d5 = m.G22
	*(*int32)(unsafe.Add(a, uint32(d5))) = bl + 1
aN:
	bm = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	aJ = bm
aM:
	if aG != 0 {
		p = aJ
		k = aG
		goto c
	}
	d6 = m.G21
	bn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bn {
		goto aO
	}
	d7 = m.G21
	*(*int32)(unsafe.Add(a, uint32(d7))) = bn + 1
aO:
	bo = m.G21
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
	bp = L + 6849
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
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[53])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[56])))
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
	ey = m.G22
	if r == ey {
		goto T
	}
	ez = m.G21
	if r == ez {
		goto T
	}
	eA = m.G5
	if r != eA {
		goto aV
	}
T:
	eB = m.G22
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[57])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[58])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[59])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[41])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60])))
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
	eG = m.G13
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
	b8 = Fn2728(m, aO)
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
	eQ = m.G27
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
	ac = Fn2720(m, Q, cn, co, cp)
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
	eR = m.G28
	if cx == eR {
		goto bc
	}
	eS = m.G29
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
	eV = m.G28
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
	c1 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[61])))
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
	e0 = m.G22
	if k == e0 {
		goto ag
	}
	e1 = m.G21
	if k == e1 {
		goto ag
	}
	e2 = m.G5
	if k != e2 {
		goto bl
	}
ag:
	e3 = m.G22
	cL = base.B2i32(k == e3)
bm:
	if cL == 0 {
		x = i
		y = c
		goto b
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[62])))
	w = Fn2717(m, e5)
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
	eX = m.G18
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn2747(m, cH, eY)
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
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[53])))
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
	fb = m.G27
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
	ah = Fn2720(m, D, ag, af, 0)
	a = m.M
	Fn2690(m, T)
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[63])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[64])))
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
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	fM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27185
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+122245, b)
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
	Fn4944(m, dG+47351, 2987, dG+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 27185
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aJ+122245, b+32)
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
	Fn4944(m, dk+47351, Q, dk+3579)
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
	dQ = Fn5146(m, l3, bj, b+64, b+96, l2, am, dP+47400)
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
	dL = Fn5146(m, l3, bj, b+64, b+96, l2, am, dK+47400)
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
		dZ = Fn4948(m, s, f)
		a = m.M
		e = dZ
		goto M
	}
aR:
	d0 = Fn4949(m, s, f)
	a = m.M
	e = d0
	goto M
aS:
	d6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[68])))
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
	d1 = m.G9
	d2 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[69])))
	if bE == d1 {
		goto aW
	}
	d3 = m.G33
	if bE != d3 {
		goto aX
	}
aW:
	d4 = Fn4930(m, e, bF)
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
	fG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	af = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[71])))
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
	Fn4894(m, L)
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
	Fn4979(m, ag, N, N, N)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[72])))
	K = Fn5268(m, b+124, fD)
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
	fF = m.G27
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
	d9 = m.G25
	if a0 == d9 {
		goto k
	}
	ea = m.G24
	if a0 != ea {
		goto a6
	}
	if g != S {
		goto k
	}
	T = 0
	goto l
a6:
	eb = m.G26
	if a0 != eb {
		goto k
	}
	if g != S {
		goto a4
	}
	T = 0
	goto l
a5:
	ec = m.G22
	if l == ec {
		goto ac
	}
	ed = m.G21
	if l == ed {
		goto ac
	}
	ee = m.G5
	if l != ee {
		goto a7
	}
ac:
	ef = m.G22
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
	ei = m.G9
	ej = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[69])))
	if bW == ei {
		goto ba
	}
	ek = m.G33
	if bW != ek {
		goto bb
	}
ba:
	el = Fn4930(m, c, bX)
	a = m.M
	h = el
bc:
	if h == 0 {
		goto m
	}
	en = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[68])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[73])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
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
	eF = m.G27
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
	i = Fn4931(m, X, cc, cb)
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
	Y = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[75])))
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
	eS = m.G9
	eT = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[76])))
	if cm == eS {
		goto bi
	}
	eU = m.G33
	if cm != eU {
		goto bj
	}
bi:
	eV = Fn4930(m, c, cn)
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
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetString(m, fu, fs+61584)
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
	et = m.G22
	if n == et {
		goto ak
	}
	eu = m.G21
	if n == eu {
		goto ak
	}
	ev = m.G5
	if n != ev {
		goto bq
	}
ak:
	ew = m.G22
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
	eq = m.G25
	if a2 == eq {
		goto q
	}
	er = m.G24
	if a2 != er {
		goto bs
	}
	if h != U {
		goto q
	}
	V = 1
	goto r
bs:
	es = m.G26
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
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b5, eC)
	a = m.M
	if eD == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	b6 = Fn4947(m, a4)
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
	eM = m.G22
	if p == eM {
		goto an
	}
	eN = m.G21
	if p == eN {
		goto an
	}
	eO = m.G5
	if p != eO {
		goto bx
	}
an:
	eP = m.G22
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
	eJ = m.G25
	if a7 == eJ {
		goto s
	}
	eK = m.G24
	if a7 != eK {
		goto bz
	}
	if i != Y {
		goto s
	}
	Z = 1
	goto t
bz:
	eL = m.G26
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
	cs = Fn5342(m, d, f)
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
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+61584)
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
	cx = Fn5402(m, j, d)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto aq
	}
	x = 3005
	goto b
bA:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G9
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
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
	e4 = m.G9
	cv = Fn4931(m, e4, b+68, -2147483647)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[78])))
	q = Fn4925(m, e9)
	a = m.M
	if q == 0 {
		x = aa
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G26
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
	fb = m.G24
	if a9 != fb {
		goto bH
	}
	fc = m.G24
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
	ff = m.G25
	if a9 == ff {
		fg = m.G25
		fh = *(*int32)(unsafe.Add(a, uint32(fg)+44))
		fi = m.T0[fh].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aq = fi
		goto as
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[79])))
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
		fp = Fn4948(m, s, d)
		a = m.M
		E = fp
		goto au
	}
bJ:
	fq = Fn4949(m, s, d)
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
	fx = m.G9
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[77])))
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
	fy = m.G9
	cI = Fn4931(m, fy, b+68, -2147483647)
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
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, co, b, cp, c, g, n, aT, cq, cr, o, aU, p, q, r, aV int32
	var aW, s, t, aX, cs, aY, aZ, ct, cu, u, a0, v, a1, cv, a2, cw int32
	var cx, cy, w, a3, cz, x, a4, cA, y, a5, cB, z, a6, cC, A, a7 int32
	var cD, B, a8, cE, C, a9, cF, D, ba, cG, E, bb, cH, F, bc, cI int32
	var G, bd, cJ, H, be, cK, I, bf, cL, J, bg, cM, K, bh, cN, L int32
	var bi, cO, N, bj, cP, O, bk, cQ, P, bl, cR, Q, bm, cS, R, bn int32
	var cT, S, bo, cU, T, bp, cV, U, bq, cW, V, br, cX, W, bs, cY int32
	var X, bt, cZ, Y, bu, c0, Z, bv, c1, aa, bw, c2, ab, bx, c3, ac int32
	var by, c4, ad, bz, c5, ae, bA, bB, bC, af, ag, c6, bD, bE, ah, d int32
	var e, c7, c8, c9, da, bF, h, bG, db, ai, bH, dc, aj, bI, dd, ak int32
	var bJ, de, al, bK, df, am, bL, dg, an, bM, dh, ao, bN, di, ap, bO int32
	var dj, aq, bP, dk, ar, bQ, dl, as, bR, dm, at, bS, dn, au, bT, do int32
	var av, bU, dp, aw, bV, dq, ax, bW, dr, ay, bX, ds, az, bY, dt, aA int32
	var bZ, du, aB, b0, dv, aC, b1, dw, aD, b2, dx, aE, b3, dy, aF, b4 int32
	var dz, aG, b5, dA, aH, b6, dB, aI, b7, dC, aJ, b8, dD, aK, b9, dE int32
	var aL, ca, dF, aM, cb, dG, aN, cc, dH, aO, cd, dI, aP, ce, i, dJ int32
	var dK, dL, dM, cf, dN, aQ, j, cg, ch, dO, ci, f, k, dP, dQ, dR int32
	var aR, l, cj, ck, cl, cm, cn int32
	_, _ = dL, dR
	aS = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aS, int32(140))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+843568, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aS {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, i+122245, b)
	a = m.M
c:
	aR = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aR)))
	if l == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cl = aR + 4
	if cl != 140 {
		aR = cl
		goto l
	}
	cm = m.G1
	Fn7562(m, cm+69279, 1082, cm+2283)
	a = m.M
	cn = 0
m:
	m.G0 = b + 352
	return cn
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, k+122245, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dM = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < cf {
		goto p
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = cf + 1
p:
	aQ = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aQ)))
	if j == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dO = m.G5
	ci = aQ + 4
	if ci != 140 {
		aQ = ci
		goto q
	}
	cn = dO
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
t:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dc != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
u:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dd != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
w:
	de = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if de != 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if df != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bL + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dg != 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
C:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dh != 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
E:
	di = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if di != 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
G:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dj != 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
I:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
K:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dl != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bR {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bR + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
M:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dm != 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
O:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dn != 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bT + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if do != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
S:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dp != 0 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
U:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dq != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
W:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dr != 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ds != 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
aa:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dt != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
ac:
	du = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if du != 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
ae:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dv != 0 {
		goto ag
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dw != 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
ai:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dx != 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dy != 0 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
am:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dz != 0 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dA != 0 {
		goto aq
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dB != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
as:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dC != 0 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
au:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dD != 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dE != 0 {
		goto ay
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dF != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aM
aA:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dG != 0 {
		goto aC
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aN
aC:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dH != 0 {
		goto aE
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aO
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dI != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ce {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aP
	goto b
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aU = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aV = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if aW == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aX = aW
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cs == aV {
		goto aL
	}
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aZ != 0 {
		s = s + aY
		t = t + aY
		aX = aZ
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ct = m.G1
	cu = Fn7689(m, aV, b+64, p, b+348, ct+69320)
	a = m.M
	switch cu + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a2 = q + 1
	if a2 != g {
		q = a2
		goto aI
	}
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cy != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cz != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cA != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cI != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cJ != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cK != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cL != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bg + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bg
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
bg:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cN != 0 {
		goto bi
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = L
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cO != 0 {
		goto bk
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bj + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = N
bk:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cP != 0 {
		goto bm
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cQ != 0 {
		goto bo
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR != 0 {
		goto bq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = Q
bq:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS != 0 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT != 0 {
		goto bu
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = S
bu:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU != 0 {
		goto bw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = T
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV != 0 {
		goto by
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = U
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW != 0 {
		goto bA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = V
bA:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX != 0 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = W
bC:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cY != 0 {
		goto bE
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = X
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cZ != 0 {
		goto bG
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Y
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c0 != 0 {
		goto bI
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c1 != 0 {
		goto bK
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aa
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c2 != 0 {
		goto bM
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ab
bM:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c3 != 0 {
		goto bO
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ac
bO:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c4 != 0 {
		goto bQ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ad
bQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c5 != 0 {
		goto bS
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ae
bS:
	if 0 < l2 {
		goto b
	}
	bB = (1 - l2) & 3
	if bB == 0 {
		ah = l2
		goto bU
	}
	bC = bB
	af = l2
	ag = b + 208 + l2<<2
bV:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c6 == 0 {
		f = af
		goto a
	}
	bD = af + 1
	bE = bC + -1
	if bE != 0 {
		bC = bE
		af = bD
		ag = ag + 4
		goto bV
	}
	ah = bD
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ah
	e = b + 208 + ah<<2
bW:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c7 == 0 {
		f = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c8 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cw = m.G1
	cx = Fn7691(m, l3, b+64, b+208, l2, g, cw+69320, 1)
	a = m.M
	if cx < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a1 + 1
bZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+cv<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if c9 == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if da == 0 {
		goto o
	}
	bF = d + 4
	if bF != 1 {
		d = bF
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	db = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if db != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dM, b, bb, ag, bc, aC, bd, aD, be, aE, bf, dN, dO, aF, bg int32
	var aG, bh, aH, bi, ah, dP, dQ, dR, dS, dT, bj, bk, aI, aJ, dU, aK int32
	var aL, H, I, dV, dW, dX, dY, bl, d, e, bm, r, bn, dZ, d0, bo int32
	var d1, d2, d3, i, d4, O, d5, d6, aM, d7, d8, d9, bp, v, ea, eb int32
	var ec, ed, ee, aN, bq, br, bs, ef, P, bt, bu, bv, bw, eg, eh, bx int32
	var by, bz, bA, ei, bB, ej, bC, ek, el, j, em, Q, en, eo, aO, ep int32
	var eq, er, bD, w, es, et, eu, ev, ew, aP, bE, bF, bG, ex, R, bH int32
	var bI, ey, bJ, ez, bK, eA, eB, J, aQ, bL, bM, eC, eD, ai, eE, bN int32
	var eF, eG, u, eH, bO, eI, bP, eJ, eK, S, aj, bQ, eL, bR, eM, eN int32
	var aR, ak, s, eO, eP, eQ, eR, bS, bT, bU, bV, eS, eT, bW, bX, bY int32
	var bZ, b0, aS, b1, K, b2, b3, b4, b5, eU, eV, b6, b7, b8, b9, ca int32
	var cb, c, k, eW, cc, cd, ce, cf, aT, eX, cg, eY, aU, eZ, T, ch int32
	var ci, e0, e1, e2, cj, x, e3, e4, aV, aW, ck, cl, cm, cn, U, co int32
	var L, cp, e5, e6, f, cq, cr, cs, ct, cu, cv, cw, cx, e7, e8, cy int32
	var cz, cA, al, e9, cB, fa, aX, fb, V, cC, cD, fc, fd, fe, cE, y int32
	var ff, fg, aY, aZ, cF, cG, cH, cI, cJ, N, W, cK, am, cL, cM, cN int32
	var cO, cP, cQ, cR, g, a0, an, z, t, fh, fi, cS, fj, a1, cT, a2 int32
	var cU, a3, cV, a4, cW, cX, fk, fl, fm, cY, cZ, ao, h, c0, c1, fn int32
	var fo, c2, fp, a5, X, fq, fr, c3, c4, c5, ap, c6, c7, c8, c9, aq int32
	var ar, as, at, l, A, B, da, db, Y, Z, dc, dd, de, df, dg, dh int32
	var di, a6, a7, a8, a9, C, D, E, F, G, dj, dk, dl, dm, dn, do int32
	var dp, n, o, p, q, dq, aa, au, ab, ac, ad, dr, ds, dt, du, dv int32
	var dw, dx, dy, av, dz, dA, aw, dB, dC, ax, dD, dE, ae, ay, fs, ft int32
	var fu, az, dF, dG, aA, dH, dI, aB, dJ, dK, dL, af int32
	var fv, fw int64
	_, _ = dR, fu
	ba = 0
	dM = m.G0
	b = dM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bb = m.G1
	fv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	if l3 == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto e
	}
	if ag == 0 {
		goto E
	}
	bc = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 62999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27185
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ah+122245, b)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	dL = m.G1
	Fn8000(m, dL+62959, 1688, dL+3548)
	a = m.M
	af = 0
g:
	m.G0 = b + 96
	return af
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 62999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27185
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, ay+122245, b+32)
	a = m.M
	goto e
as:
	ae = I + 2
	goto c
at:
	ae = I + 3
	goto c
au:
	ae = l2 + aJ
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
av:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = m.G9
	d0 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[82])))
	if bn == dZ {
		goto aw
	}
	d1 = m.G33
	if bn != d1 {
		goto ax
	}
aw:
	d2 = Fn8158(m, d, bo)
	a = m.M
	i = d2
ay:
	if i != 0 {
		goto az
	}
	Y = 0
	Z = 1689
i:
	dc = 0
	n = Y
	o = Z
	p = dc
	q = dc
a:
	dq = m.G1
	Fn8000(m, dq+62959, o, dq+3548)
	a = m.M
	aa = n
	au = e
	ab = 0
	ac = p
	ad = q
aA:
	if ac == 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		af = ab
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		af = ab
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		af = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	af = ab
	goto g
I:
	bj = 3
	bk = l2 & bj
	if bk == bj {
		aL = l2
		goto aB
	}
	aI = b + 80 + l2<<2
	aJ = 0
aC:
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dU == 0 {
		goto au
	}
	aK = aJ + 1
	if bk^aK != 3 {
		aI = aI + 4
		aJ = aK
		goto aC
	}
	aL = l2 + aK
aB:
	if uint32(l2) < 3 {
		goto h
	}
	H = b + 80 + aL<<2
	I = aL
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if dV == 0 {
		ae = I
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dW != 0 {
		goto aE
	}
	ae = I + 1
	goto c
ap:
	dS = m.G1
	dT = Fn8137(m, l3, bc, b+64, b+80, l2, ag, dS+62999)
	a = m.M
	if dT < 0 {
		goto e
	}
	goto I
E:
	if l2 != 3 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	goto h
F:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	dN = m.G1
	dO = Fn8137(m, l3, bc, b+64, b+80, l2, ag, dN+62999)
	a = m.M
	if dO < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto I
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	goto F
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto G
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dX == 0 {
		goto as
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dY == 0 {
		goto at
	}
	bl = I + 4
	if bl != 3 {
		H = H + 16
		I = bl
		goto aD
	}
	goto h
ax:
	d3 = m.Env.PyObject_GetItem(m, d, bo)
	a = m.M
	i = d3
	goto ay
J:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	n = dm
	o = dn
	p = do
	q = dp
	goto a
d:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dl = C
	dm = D
	dn = E
	do = F
	dp = G
	goto J
w:
	C = a6
	D = 0
	E = a7
	F = a8
	G = a9
	goto d
K:
	di = 0
	a6 = dg
	a7 = dh
	a8 = di
	a9 = di
	goto w
L:
	a6 = dd
	a7 = de
	a8 = df
	a9 = 0
	goto w
az:
	d4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[83])))
	d5 = m.G5
	if O != d5 {
		goto aL
	}
	d6 = m.G5
	if i != d6 {
		goto j
	}
	P = 1
k:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if P == 0 {
		goto aM
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bw = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = 0
	by = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), bx)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto N
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if by != 0 {
		b0 = by
		goto O
	}
	Y = bx
	Z = 1690
	goto i
aO:
	ef = m.Env.PyUnicode_Equal(m, i, O)
	a = m.M
	P = base.B2i32(ef != 0)
	goto k
j:
	bp = 1689
	v = m.Env.PyObject_RichCompare(m, i, O, int32(2))
	a = m.M
	if v == 0 {
		dg = i
		dh = bp
		goto K
	}
	ea = m.G22
	if v == ea {
		goto P
	}
	eb = m.G21
	if v == eb {
		goto P
	}
	ec = m.G5
	if v != ec {
		goto aP
	}
P:
	ed = m.G22
	aN = base.B2i32(v == ed)
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bs = 0
	if bs <= aN {
		P = aN
		goto k
	}
	dd = i
	de = bp
	df = bs
	goto L
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d7 = m.G25
	if aM == d7 {
		goto j
	}
	d8 = m.G24
	if aM != d8 {
		goto aR
	}
	if i != O {
		goto j
	}
	P = 1
	goto k
aR:
	d9 = m.G26
	if aM != d9 {
		goto j
	}
	if i != O {
		goto aO
	}
	P = 1
	goto k
aP:
	ee = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aN = ee
	goto aQ
R:
	Y = 0
	Z = aQ
	goto i
x:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if cc&268435456 == 0 {
		goto aS
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if ce <= 1073741823 {
		goto aU
	}
	l = c
	A = 0
	B = c
b:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = da + 1
aV:
	aa = A
	au = l
	ab = l
	ac = B
	ad = k
	goto aA
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
aX:
	c = e
	k = s
	goto x
S:
	n = ca
	o = 1693
	p = 0
	q = s
	goto a
T:
	if b3 == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	b5 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b6 = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, eV, b+64, int32(-2147483645), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if b7 == 0 {
		ca = b6
		goto S
	}
	c = b7
	k = s
	goto x
aZ:
	Y = bW
	Z = 1695
	goto i
a0:
	aS = 0
	if 1073741823 < aj {
		n = aS
		o = aQ
		p = aS
		q = aS
		goto a
	}
	b1 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	K = 0
	b2 = 1692
	if b1 != 0 {
		n = K
		o = b2
		p = K
		q = K
		goto a
	}
	dl = u
	dm = K
	dn = b2
	do = K
	dp = K
	goto J
O:
	c = b0
	k = 0
	goto x
aM:
	ei = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[87])))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bC == 0 {
		goto a1
	}
	ek = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, r, bB)
	a = m.M
	j = ek
a2:
	if j != 0 {
		goto a3
	}
	Y = 0
	Z = 1691
	goto i
a1:
	el = m.Env.PyObject_GetAttr(m, r, bB)
	a = m.M
	j = el
	goto a2
a3:
	em = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[88])))
	en = m.G5
	if Q != en {
		goto a4
	}
	eo = m.G5
	if j != eo {
		goto l
	}
	R = 1
m:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if R == 0 {
		goto a5
	}
	ey = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[89])))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bK == 0 {
		goto a6
	}
	eA = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, r, bJ)
	a = m.M
	J = eA
a7:
	aQ = 1692
	if J == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if J != eC {
		goto a8
	}
	eE = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[90])))
	if ai == 0 {
		goto a9
	}
	eF = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	u = eF
ba:
	if u == 0 {
		goto R
	}
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[91])))
	eI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto bb
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, u, bO)
	a = m.M
	S = eJ
bc:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if S == 0 {
		goto a0
	}
	if 1073741823 < aj {
		s = S
		goto y
	}
	bQ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		s = S
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	s = S
y:
	eO = m.G22
	if s == eO {
		goto X
	}
	eP = m.G21
	if s == eP {
		goto X
	}
	eQ = m.G5
	if s != eQ {
		goto bd
	}
X:
	eR = m.G22
	b3 = base.B2i32(s == eR)
	goto T
be:
	ex = m.Env.PyUnicode_Equal(m, j, Q)
	a = m.M
	R = base.B2i32(ex != 0)
	goto m
l:
	bD = 1691
	w = m.Env.PyObject_RichCompare(m, j, Q, int32(2))
	a = m.M
	if w == 0 {
		dg = j
		dh = bD
		goto K
	}
	es = m.G22
	if w == es {
		goto Y
	}
	et = m.G21
	if w == et {
		goto Y
	}
	eu = m.G5
	if w != eu {
		goto bf
	}
Y:
	ev = m.G22
	aP = base.B2i32(w == ev)
bg:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto Z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	bG = 0
	if aP < bG {
		dd = j
		de = bD
		df = bG
		goto L
	}
	R = aP
	goto m
a4:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G25
	if aO == ep {
		goto l
	}
	eq = m.G24
	if aO != eq {
		goto bh
	}
	if j != Q {
		goto l
	}
	R = 1
	goto m
bh:
	er = m.G26
	if aO != er {
		goto l
	}
	if j != Q {
		goto be
	}
	R = 1
	goto m
bf:
	ew = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aP = ew
	goto bg
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bV = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = 0
	bX = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), bW)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if bX == 0 {
		goto aZ
	}
	b0 = bX
	goto O
a6:
	eB = m.Env.PyObject_GetAttr(m, r, bJ)
	a = m.M
	J = eB
	goto a7
a8:
	eL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[89])))
	if ai == 0 {
		goto bj
	}
	eM = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bR)
	a = m.M
	aR = eM
bk:
	ak = 0
	if aR == ak {
		n = ak
		o = aQ
		p = ak
		q = ak
		goto a
	}
	s = aR
	goto y
a9:
	eG = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	u = eG
	goto ba
bb:
	eK = m.Env.PyObject_GetAttr(m, u, bO)
	a = m.M
	S = eK
	goto bc
bj:
	eN = m.Env.PyObject_GetAttr(m, r, bR)
	a = m.M
	aR = eN
	goto bk
bd:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bS <= bT {
		b3 = bT
		goto T
	}
	ca = bS
	goto S
ab:
	n = 0
	o = db
	p = c
	q = k
	goto a
ac:
	db = 1699
	goto ab
n:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	l = ar
	A = as
	B = at
	goto b
aS:
	eX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[93])))
	if cc&33554432 == 0 {
		goto bl
	}
	eY = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[94])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aU, eZ)
	a = m.M
	if T == 0 {
		goto bm
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		x = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ch + 1
	x = T
ad:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e4 = m.G27
	if e3 == e4 {
		goto bn
	}
	U = x
	co = b + 68
	L = 0
	cp = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	f = Fn7993(m, U, co, cp)
	a = m.M
	if L == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	cu = 0
	if f != 0 {
		goto bp
	}
	n = cu
	o = 1699
	p = c
	q = k
	goto a
aU:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	aT = 0
	if cf == aT {
		aq = e
		ar = c
		as = aT
		at = c
		goto n
	}
	l = c
	A = aT
	B = c
	goto b
A:
	z = a0
	t = 0
B:
	if an != 0 {
		goto bq
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G28
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto br
	}
	if cS <= z {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj+z<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cT < 1073741824 {
		a3 = a1
		cV = cT
		goto af
	}
	a4 = a1
ag:
	ao = z + 1
	h = a4
bs:
	if t == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+87)))
	if fo&2 == 0 {
		z = ao
		t = h
		goto B
	}
	c2 = 1701
	fp = m.Env.PyObject_Size(m, h)
	a = m.M
	switch fp + 1 {
	case 0:
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	default:
		z = ao
		t = h
		goto B
	case 2:
		goto bt
	}
bl:
	fa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aX, fb)
	a = m.M
	if V == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		y = V
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	y = V
ah:
	ff = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fg = m.G27
	if ff == fg {
		goto bv
	}
	cJ = b + 68
	N = 0
	W = y
	cK = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	am = Fn7993(m, W, cJ, cK)
	a = m.M
	if N == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	if am != 0 {
		goto bx
	}
	n = 0
	o = 1707
	p = c
	q = k
	goto a
bm:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto by
	}
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, ci, e1)
	a = m.M
	if e2 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cj = Fn8003(m, aU)
	a = m.M
	if cj == 0 {
		goto ac
	}
	x = cj
	goto ad
bn:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto aj
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	U = aV
	co = b + 64
	L = aW
	cp = 3
	goto bo
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = m.G28
	if cx == e7 {
		goto bB
	}
	e8 = m.G29
	if cx != e8 {
		goto bC
	}
bB:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		g = f
		a0 = cy
		an = cy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
	cA = 0
	g = f
	a0 = cA
	an = cA
	goto A
bC:
	al = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if al == 0 {
		n = cu
		o = 1700
		p = f
		q = k
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	if cB != 0 {
		g = al
		a0 = -1
		an = cB
		goto A
	}
	a6 = al
	a7 = 1700
	a8 = f
	a9 = k
	goto w
al:
	db = 1707
	goto ab
bu:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bD
	}
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cD, fd)
	a = m.M
	if fe == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cE = Fn8003(m, aX)
	a = m.M
	if cE == 0 {
		goto al
	}
	y = cE
	goto ah
bv:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF + 1
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cG + 1
bF:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cJ = b + 64
	N = aZ
	W = aY
	cK = 2
	goto bw
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(cP <= 1073741823) {
		l = e
		A = 0
		B = c
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	cR = 0
	if cQ != 0 {
		l = e
		A = cR
		B = c
		goto b
	}
	aq = am
	ar = e
	as = cR
	at = c
	goto n
bG:
	c5 = 0
	ap = Fn8131(m, h, c5, c5)
	a = m.M
	if ap != 0 {
		goto bH
	}
	C = g
	D = h
	E = 1704
	F = f
	G = k
	goto d
o:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY <= 1073741823 {
		goto bI
	}
	l = e
	A = t
	B = f
	goto b
bq:
	cW = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cW != 0 {
		ao = z
		h = cW
		goto bs
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto o
	}
	fk = m.G18
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8024(m, cX, fl)
	a = m.M
	if fm != 0 {
		goto bJ
	}
	C = g
	D = t
	E = 1700
	F = f
	G = k
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV + 1
	a4 = a3
	goto ag
br:
	if cS <= z {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cU {
		a4 = a2
		goto ag
	}
	a3 = a2
	cV = cU
	goto af
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bI:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ == 0 {
		aq = g
		ar = e
		as = t
		at = f
		goto n
	}
	l = e
	A = t
	B = f
	goto b
bt:
	a5 = 0
	X = Fn8131(m, h, a5, a5)
	a = m.M
	if X == a5 {
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if fr&268435456 == 0 {
		z = ao
		t = h
		goto B
	}
	goto bG
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c8 <= 1073741823) {
		l = ap
		A = h
		B = f
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		l = ap
		A = h
		B = f
		goto b
	}
	aq = g
	ar = ap
	as = h
	at = f
	goto n
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, b, aN, dD, W, aO, au, aP, av, aQ, dE, dF, aw, aR, ax, aS int32
	var X, dG, dH, dI, dJ, dK, aT, ay, az, aU, dL, aV, aW, aA, x, y int32
	var dM, dN, dO, dP, aX, z, c, Y, aY, dQ, aB, dR, I, aZ, a0, dS int32
	var dT, dU, a1, n, a2, dV, dW, a3, dX, dY, dZ, Z, d0, d1, aa, aC int32
	var a4, a5, a6, a7, J, a8, a9, ba, d2, d3, d4, ab, bb, bc, aD, bd int32
	var be, bf, bg, o, d5, bh, d6, bi, d7, d8, p, bj, bk, bl, bm, d9 int32
	var bn, ea, bo, eb, ec, g, h, bp, ed, ee, r, q, bq, aE, br, bs int32
	var bt, bu, ef, bv, bw, s, eg, bx, by, bz, d, eh, bA, bB, t, bC int32
	var bD, bE, ac, ei, u, bF, ej, ad, aF, bG, bH, bI, bJ, K, A, bK int32
	var bL, bM, L, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ae, ek, aG, v int32
	var el, bW, aH, bX, aI, bY, em, w, e, f, bZ, b0, en, eo, b1, ep int32
	var eq, er, B, es, et, C, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, eu, ce, ev, cf, ew, cg, ch, ci, D, E, F, G, ex, cj int32
	var ey, ez, eA, ck, eB, eC, eD, eE, l, cl, cm, cn, co, eF, eG, eH int32
	var eI, eJ, aJ, cp, cq, eK, aK, cr, af, cs, ct, cu, cv, N, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ag, cH, cI, cJ, cK, cL, aL int32
	var cM, cN, aM, eL, eM, cO, eN, eO, eP, eQ, H, cP, cQ, cR, cS, cT int32
	var cU, eR, eS, cV, cW, eT, eU, i, cX, cY, eV, eW, eX, eY, eZ, cZ int32
	var O, c0, c1, c2, c3, c4, j, k, c5, c6, c7, c8, c9, ah, ai, aj int32
	var ak, al, am, da, db, dc, P, dd, de, df, an, dg, dh, di, dj, ao int32
	var dk, dl, dm, Q, R, S, T, dn, do, dp, dq, dr, ds, ap, dt, du int32
	var aq, dv, dw, U, ar, e0, e1, e2, as, dx, dy, at, dz, dA, dB, V int32
	var e3 int64
	_, _, _ = dI, eX, e2
	dC = m.G0
	b = dC - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	e3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	if l3 == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto H
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto I
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 79728
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 27185
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+122245, b+16)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto i
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	dB = m.G1
	Fn8000(m, dB+79688, 1754, dB+3548)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 79728
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 27185
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+122245, b+48)
	a = m.M
	goto d
am:
	U = x + 2
	goto c
an:
	U = x + 3
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	aY = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[93])))
	aB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94])))
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aB, dR)
	a = m.M
	if I == Y {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		n = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ + 1
	n = I
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = m.G9
	dW = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[99])))
	if a2 == dV {
		goto ap
	}
	dX = m.G33
	if a2 != dX {
		goto aq
	}
ap:
	dY = Fn8158(m, z, a3)
	a = m.M
	Z = dY
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if Z != 0 {
		goto as
	}
	c6 = 0
	c7 = n
	c8 = 1765
at:
	c9 = 0
	ah = c6
	ai = c7
	aj = c9
	ak = c9
	al = c8
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dc = ak
	P = ai
	dd = aj
	de = ah
	df = al
au:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dh
	if dh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto m
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	dm = m.G1
	Fn8000(m, dm+79688, df, dm+3548)
	a = m.M
	Q = dc
	R = 0
	S = dd
	T = de
av:
	if S == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ds
	if ds != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		V = R
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		V = R
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		V = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = R
	goto f
K:
	aT = (2 - l2) & 3
	if aT == 0 {
		aA = l2
		goto aw
	}
	ay = l2
	az = b + 72 + l2<<2
	aU = aT
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if dL == 0 {
		U = ay
		goto c
	}
	aV = ay + 1
	aW = aU + -1
	if aW != 0 {
		ay = aV
		az = az + 4
		aU = aW
		goto ax
	}
	aA = aV
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 72 + aA<<2
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if dM == 0 {
		U = x
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dN != 0 {
		goto az
	}
	U = x + 1
	goto c
aj:
	dJ = m.G1
	dK = Fn8137(m, l3, aO, b+80, b+72, l2, W, dJ+79728)
	a = m.M
	if dK < 0 {
		goto d
	}
	goto K
H:
	if l2 != 2 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	dE = m.G1
	dF = Fn8137(m, l3, aO, b+80, b+72, l2, W, dE+79728)
	a = m.M
	if dF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto K
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto I
az:
	dO = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dO == 0 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dP == 0 {
		goto an
	}
	aX = x + 4
	if aX != 2 {
		x = aX
		y = y + 16
		goto ay
	}
	goto g
L:
	c5 = 0
	c6 = c5
	c7 = c5
	c8 = 1765
	goto at
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aE
	}
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, a0, dT)
	a = m.M
	if dU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a1 = Fn8003(m, aB)
	a = m.M
	if a1 == 0 {
		goto L
	}
	n = a1
	goto J
aq:
	dZ = m.Env.PyObject_GetItem(m, z, a3)
	a = m.M
	Z = dZ
	goto ar
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = m.G27
	if d0 == d1 {
		goto aF
	}
	J = n
	a8 = 0
	a9 = b + 84
	ba = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	d4 = Fn7993(m, J, a9, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		goto aH
	}
	bj = 0
	bk = 1765
aI:
	bl = 0
	dc = 0
	P = bl
	dd = bj
	de = bl
	df = bk
	goto au
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
aJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto O
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	J = aC
	a8 = aa
	a9 = b + 80
	ba = 3
	goto aG
aL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	d9 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[101])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bo == bm {
		goto aM
	}
	eb = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = eb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	h = 1768
	if g != 0 {
		goto aO
	}
	j = 0
	k = h
a:
	ah = 0
	ai = j
	aj = o
	ak = p
	al = k
	goto j
aH:
	d5 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[102])))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bi == 0 {
		goto aP
	}
	d7 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, o, bh)
	a = m.M
	p = d7
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto aL
	}
	bj = o
	bk = 1766
	goto aI
aP:
	d8 = m.Env.PyObject_GetAttr(m, o, bh)
	a = m.M
	p = d8
	goto aQ
aM:
	ec = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = ec
	goto aN
P:
	Q = p
	R = i
	S = o
	T = i
	goto av
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	r = 0
	q = m.Env.PyObject_VectorcallMethod(m, ee, b+80, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto t
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		bs = aE
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aS:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if q == bu {
		j = r
		k = h
		goto a
	}
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[104])))
	s = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if s == 0 {
		goto aT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eg)+136))
	if bx != 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = s
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = by + 1
	d = s
Q:
	eh = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[105])))
	t = m.Env.X_PyType_Lookup(m, bA, bB)
	a = m.M
	if t == 0 {
		goto aV
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+136))
	if bD != 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	u = t
	bF = bC
aY:
	ej = m.G27
	if bF == ej {
		goto aZ
	}
	K = u
	A = 0
	bK = b + 84
	bL = -2147483648
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	L = Fn7993(m, K, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	if A == bM {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	if L == bR {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = ek
a1:
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	if v == 0 {
		goto a2
	}
	el = m.G5
	if v != el {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bW != 0 {
		aG = bW
		goto a1
	}
	aH = 0
	w = aH
	e = aH
	f = aH
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	en = m.G9
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[106])))
	if b0 == en {
		goto a6
	}
	ep = m.G33
	if b0 != ep {
		goto a7
	}
a6:
	eq = Fn8158(m, z, b1)
	a = m.M
	B = eq
a8:
	if B == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	C = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if C == b6 {
		goto h
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if f == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	eu = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[108])))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cf != 0 {
		goto ba
	}
	ew = m.Env.PyObject_Call(m, d, ce, int32(0))
	a = m.M
	H = ew
W:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if H != 0 {
		goto bb
	}
	ah = C
	ai = 0
	aj = o
	ak = p
	al = h
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
bc:
	if i != 0 {
		goto bd
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 78533
	eV = m.G41
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cY+8717, b)
	a = m.M
	j = 0
	k = 1771
	goto a
aT:
	eT = m.G4
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetObject(m, eU, bw)
	a = m.M
	j = r
	k = h
	goto a
aU:
	bz = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, s, q, bv)
	a = m.M
	if bz == 0 {
		j = r
		k = h
		goto a
	}
	d = bz
	goto Q
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		j = r
		k = h
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		j = r
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = r
	k = h
	goto a
aV:
	eR = m.G4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetObject(m, eS, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto v
aW:
	ac = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	if ac == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = ac
	bF = ei
	goto aY
aZ:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bG + 1
be:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	K = ad
	A = aF
	bK = b + 80
	bL = 1
	goto a0
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bX + 1
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY + 1
bh:
	em = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	e = em
	f = aI
	goto a4
a7:
	er = m.Env.PyObject_GetItem(m, z, b1)
	a = m.M
	B = er
	goto a8
Z:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	i = cT
	goto b
ba:
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+12537)
	a = m.M
	if eM != 0 {
		goto aa
	}
	cO = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cO != 0 {
		H = cO
		goto W
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto aa
	}
	eO = m.G1
	eP = m.G16
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+50997)
	a = m.M
aa:
	H = 0
	goto W
h:
	ci = m.G1
	Fn8000(m, ci+79688, 1769, ci+3548)
	a = m.M
	Fn8152(m, ae, b+108, b+104, b+100)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	G = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if G == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cj != 0 {
		goto bi
	}
	ey = m.Env.PyObject_Call(m, d, G, int32(0))
	a = m.M
	l = ey
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if l == 0 {
		goto z
	}
	eF = m.G22
	if l == eF {
		goto ae
	}
	eG = m.G21
	if l == eG {
		goto ae
	}
	eH = m.G5
	if l != eH {
		goto bj
	}
ae:
	eI = m.G22
	aJ = base.B2i32(l == eI)
bk:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	if aJ < 0 {
		goto z
	}
	if aJ != 0 {
		goto bl
	}
	eK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8025(m, eK, D, E, F)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
z:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = w
	if af == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	N = 0
	if e == N {
		j = N
		k = h
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		j = N
		k = h
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		j = N
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = N
	k = h
	goto a
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
bl:
	if D == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if E == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if F == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = w
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	if ag == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aL = 0
	if e == aL {
		i = aL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		i = aL
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	aM = 0
	if cN == aM {
		cT = aM
		cU = e
		goto Z
	}
	i = aM
	goto b
bi:
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+12537)
	a = m.M
	if eA != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, d, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		l = ck
		goto ab
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto ag
	}
	eC = m.G1
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+50997)
	a = m.M
ag:
	l = 0
	goto ab
bj:
	eJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aJ = eJ
	goto bk
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cR {
		i = C
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cS
	if cS != 0 {
		i = C
		goto b
	}
	cT = C
	cU = H
	goto Z
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	O = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483644), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if O == 0 {
		ah = i
		ai = cZ
		aj = o
		ak = p
		al = 1771
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c4 + 1
	goto P
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ge = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 64823
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bS = I + 6388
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
	bU = I + 27185
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, I+122245, b)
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
	Fn8890(m, bZ+64799, 2182, bZ+2197)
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
	Fn8890(m, dU+64799, bx, dU+2197)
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
	aU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[112])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		aV = aU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[112])))
	aV = ex
aC:
	ey = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[113])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		aX = aW
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b5 + 1
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[113])))
	aX = eA
aD:
	b6 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[114])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= b7 {
		f = aV
		e = aX
		g = aY
		goto J
	}
	cc = aV
	cd = b7
	ce = b6 + 985680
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
	eI = m.G25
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
	en = m.G22
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == en {
		goto M
	}
	eo = m.G21
	if x == eo {
		goto M
	}
	ep = m.G5
	if x != ep {
		goto aG
	}
M:
	eq = m.G22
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
	ec = Fn8994(m, l3, l1+l2<<2, b+80, b+96, l2, aK, eb+64823)
	a = m.M
	if ec < 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE != 0 {
		aO = bE
		goto aI
	}
	ed = m.G21
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto aJ
	}
	ee = m.G21
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
aJ:
	bG = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aO = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		aP = bH
		goto aK
	}
	ef = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 64823
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 122704
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ac+122245, b+48)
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
	ek = m.G21
	bP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bP {
		goto aR
	}
	el = m.G21
	*(*int32)(unsafe.Add(a, uint32(el))) = bP + 1
aR:
	bQ = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	aT = bQ
aQ:
	if aR != 0 {
		x = aT
		d = aR
		goto f
	}
	em = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[115])))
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
	bS = I + 6849
	goto aw
ax:
	bT = 1
	goto ay
az:
	bU = I + 122704
	goto aA
aB:
	eB = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[116])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		a0 = aZ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[116])))
	a0 = eD
aV:
	eE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		a2 = a1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[117])))
	a2 = eG
aW:
	ca = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[118])))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		f = a0
		e = a2
		g = a3
		goto J
	}
	cc = a0
	cd = cb
	ce = ca + 985684
	cf = a2
	cg = a3
	goto aE
aF:
	eJ = m.G24
	if ch == eJ {
		gh = m.Env.PyLong_AsDouble(m, ah)
		a = m.M
		Y = gh
		goto K
	}
	gi = Fn9101(m, ah)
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[119])))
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
	ar = Fn9015(m, b+80, 3, gb+gc+gd, dp<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dp)>>(uint(bt)%32))&bu|(do<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(do)>>(uint(bt)%32))&bu)|(dq<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dq)>>(uint(bt)%32))&bu))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[119])))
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
	aq = Fn9015(m, b+80, 3, f5+f6+f7, da<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(da)>>(uint(bp)%32))&bq|(c9<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(c9)>>(uint(bp)%32))&bq)|(db<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(db)>>(uint(bp)%32))&bq))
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
	eM = m.G26
	if cn == eM {
		goto W
	}
	eN = m.G5
	if c == eN {
		goto W
	}
	co = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 27570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO
	eP = m.G10
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, co+27086, b+32)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[120])))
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[121])))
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
	e1 = Fn9017(m, e0)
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
	eV = m.G22
	if q == eV {
		goto aa
	}
	eW = m.G21
	if q == eW {
		goto aa
	}
	eX = m.G5
	if q != eX {
		goto bm
	}
aa:
	eY = m.G22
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
	fH = m.G25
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[122])))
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
	fg = m.G26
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
	fh = m.G24
	if ba != fh {
		goto bz
	}
	fi = m.G24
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
	fl = m.G25
	if ba == fl {
		fm = m.G25
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = fo
		goto ae
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[123])))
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
	fu = m.G26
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
	fv = m.G24
	if bb != fv {
		goto bB
	}
	fw = m.G24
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
	fz = m.G25
	if bb == fz {
		fA = m.G25
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ao = fC
		goto ag
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[123])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[122])))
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
	fN = m.G26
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
	c2 = Fn9015(m, b+80, 3, fZ+f0+f1, c0<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c0)>>(uint(bj)%32))&bk|(cZ<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(cZ)>>(uint(bj)%32))&bk)|(c1<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c1)>>(uint(bj)%32))&bk))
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
	fO = m.G24
	if bf != fO {
		goto bE
	}
	fP = m.G24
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
	fS = m.G25
	if bf == fS {
		fT = m.G25
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ap = fV
		goto ak
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[123])))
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
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 20501
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27185
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+122245, c)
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
	Fn9291(m, c5+20472, 288, c5+1402)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 20501
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27185
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+122245, c+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[126])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[127])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[127]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+989636+a8<<2)+1564))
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[128])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 291
a:
	cO = m.G1
	Fn9291(m, cO+20472, e, cO+1402)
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
	dd = Fn9411(m, l3, aV, c+80, c+56, l2, ad, dc+20501)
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
	c8 = Fn9411(m, l3, aV, c+80, c+56, l2, ad, c7+20501)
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
	Fn9291(m, bb+20472, 288, bb+1402)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[129])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[130])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[131])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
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
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn9294(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G22
	if o == dA {
		goto G
	}
	dB = m.G21
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G22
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[132])))
	n = Fn9284(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G26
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
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135])))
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
	Y = Fn9430(m, c+80, 5, fi+fj+132, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	bD = Fn9286(m, R+870872, d5, f, d6, d7, d8)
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
	dT = m.G26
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
	dI = m.G24
	if aD == dI {
		dJ = m.G24
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G25
	if aD == dM {
		dN = m.G25
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[139])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G24
	if aE != dU {
		goto aI
	}
	dV = m.G24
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
	dY = m.G25
	if aE == dY {
		dZ = m.G25
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[139])))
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
	d9 = m.G22
	if t == d9 {
		goto K
	}
	ea = m.G21
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G22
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
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	bJ = Fn9286(m, S+870888, ee, f, ef, eg, eh)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[141])))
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
	el = m.G22
	if v == el {
		goto N
	}
	em = m.G21
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G22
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
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	bO = Fn9286(m, T+870904, eq, f, er, es, et)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[143])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn9438(m, ex)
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
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	bT = Fn9286(m, U+870920, ey, f, ez, eA, eB)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[145])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn9438(m, eF)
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
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[146])))
	bY = Fn9286(m, V+870936, eG, f, eH, eI, eJ)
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[141])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[143])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn9438(m, eQ)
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
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[137])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	b2 = Fn9286(m, W+870952, eR, f, eS, eT, eU)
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[141])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[145])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn9438(m, e1)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	b6 = Fn9286(m, X+870968, e2, f, e3, e4, e5)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[143])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[145])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn9438(m, fc)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[136])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[149])))
	ce = Fn9286(m, cd+870984, cc, f, cb, ca, fd)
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
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[150])))
	cg = Fn9286(m, cf+871000, cc, f, cb, ca, fe)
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
	fl = m.G27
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
	aa = Fn9290(m, Z, cv, cw)
	a = m.M
	Fn9267(m, aP)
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
	Fn9326(m, aa, cB, cB)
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
func Fn9465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 72324
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 27185
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+122245, c)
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
	Fn9291(m, c5+72295, 322, c5+1402)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 72324
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 27185
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+122245, c+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[151])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[152])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[152]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+989636+a8<<2)+1600))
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[128])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 324
a:
	cO = m.G1
	Fn9291(m, cO+72295, e, cO+1402)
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
	dd = Fn9411(m, l3, aV, c+80, c+56, l2, ad, dc+72324)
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
	c8 = Fn9411(m, l3, aV, c+80, c+56, l2, ad, c7+72324)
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
	Fn9291(m, bb+72295, 322, bb+1402)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[129])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[130])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[131])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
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
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn9294(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G22
	if o == dA {
		goto G
	}
	dB = m.G21
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G22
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[132])))
	n = Fn9284(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G26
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
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135])))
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
	Y = Fn9430(m, c+80, 5, fi+fj+127, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	bD = Fn9286(m, R+871040, d5, f, d6, d7, d8)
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
	dT = m.G26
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
	dI = m.G24
	if aD == dI {
		dJ = m.G24
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G25
	if aD == dM {
		dN = m.G25
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[139])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G24
	if aE != dU {
		goto aI
	}
	dV = m.G24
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
	dY = m.G25
	if aE == dY {
		dZ = m.G25
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[139])))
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
	d9 = m.G22
	if t == d9 {
		goto K
	}
	ea = m.G21
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G22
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
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	bJ = Fn9286(m, S+871056, ee, f, ef, eg, eh)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[141])))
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
	el = m.G22
	if v == el {
		goto N
	}
	em = m.G21
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G22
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
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	bO = Fn9286(m, T+871072, eq, f, er, es, et)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[143])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn9438(m, ex)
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
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	bT = Fn9286(m, U+871088, ey, f, ez, eA, eB)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[145])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn9438(m, eF)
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
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	bY = Fn9286(m, V+871104, eG, f, eH, eI, eJ)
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[141])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[143])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn9438(m, eQ)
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
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[137])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[160])))
	b2 = Fn9286(m, W+871120, eR, f, eS, eT, eU)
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[141])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[145])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn9438(m, e1)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161])))
	b6 = Fn9286(m, X+871136, e2, f, e3, e4, e5)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[143])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[145])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn9438(m, fc)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[154])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[162])))
	ce = Fn9286(m, cd+871152, cc, f, cb, ca, fd)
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
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[163])))
	cg = Fn9286(m, cf+871168, cc, f, cb, ca, fe)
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
	fl = m.G27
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
	aa = Fn9290(m, Z, cv, cw)
	a = m.M
	Fn9267(m, aP)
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
	Fn9326(m, aa, cB, cB)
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
func Fn10086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f3 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 25489
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 122704
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+122245, c)
	a = m.M
f:
	bH = m.G1
	Fn10019(m, bH+25462, 77, bH+3224)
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
	Fn10019(m, dV+25462, aX, dV+3224)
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
	Fn10019(m, dF+25462, k, dF+3224)
	a = m.M
	i = 0
	j = l
	g = c
	goto c
s:
	aD = 0
	bI = Fn10087(m, b, y)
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
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bG = Fn10021(m, a5)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[165])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[166])))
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
	d5 = Fn10066(m, l3, l1+l2<<2, c+56, c+52, l2, a3, d4+25489)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 25489
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 122704
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aA+122245, c+32)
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
	bL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[165])))
	if bI == 0 {
		goto ay
	}
	ei = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[167])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[168])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[166])))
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
	ek = m.G13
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
	bO = Fn10021(m, a6)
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
	ep = m.G13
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
	bR = Fn10021(m, a7)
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
	es = m.G25
	if R != es {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G25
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
	e8 = m.G24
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
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[165])))
	bn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[169])))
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
	cs = Fn10087(m, w, A)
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
	e2 = m.G22
	if p == e2 {
		goto P
	}
	e3 = m.G21
	if p == e3 {
		goto P
	}
	e4 = m.G5
	if p != e4 {
		goto aR
	}
P:
	e5 = m.G22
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
	eV = m.G22
	if o == eV {
		goto R
	}
	eW = m.G21
	if o == eW {
		goto R
	}
	eX = m.G5
	if o != eX {
		goto aU
	}
R:
	eY = m.G22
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
	eB = m.G24
	if R != eB {
		goto aW
	}
	if b == e {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G24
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
	eu = m.G24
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
	ew = m.G22
	if n == ew {
		goto S
	}
	ex = m.G21
	if n == ex {
		goto S
	}
	ey = m.G5
	if n != ey {
		goto a5
	}
S:
	ez = m.G22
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
	eH = m.G26
	if R != eH {
		goto a7
	}
	if b == e {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eJ = m.G26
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
	eF = m.G25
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
	eL = m.G30
	if R != eL {
		goto bb
	}
	if b == e {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G30
	if cc != eM {
		goto bc
	}
	eN = Fn10088(m, b, e)
	a = m.M
	f = eN
	goto a
bb:
	eQ = m.G31
	if R != eQ {
		goto g
	}
	if b == e {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G31
	if cd != eR {
		goto bd
	}
	eS = Fn10090(m, b, e)
	a = m.M
	f = eS
	goto a
bc:
	eO = m.G31
	if cc != eO {
		goto g
	}
	eP = Fn10089(m, b, e)
	a = m.M
	f = eP
	goto a
bd:
	eT = m.G30
	if cd != eT {
		goto g
	}
	eU = Fn10091(m, b, e)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[165])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[167])))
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
	du = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[170])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[165])))
	bo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[171])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[165])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[172])))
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
	fC = m.G27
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
	D = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[173])))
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
	fa = Fn10092(m, d)
	a = m.M
	bm = fa
	goto Z
aN:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	fe = m.G13
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn10021(m, bn)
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
	fh = m.G24
	fi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[174])))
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
	fo = m.G25
	if cx != fo {
		goto bw
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fp = m.Env.PyFloat_FromDouble(m, base.F64_div(f6, float64(1000)))
	a = m.M
	B = fp
	goto y
bs:
	fk = m.G24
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
	ft = m.G13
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
	cH = Fn10021(m, bo)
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
	fy = m.G13
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cK, fz)
	a = m.M
	if fA == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cL = Fn10021(m, bp)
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
	h = Fn10093(m, q, K)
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
	fE = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[165])))
	bt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[175])))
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
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[176])))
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
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, c8, fH)
	a = m.M
	if fI == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn10021(m, bt)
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
	F = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[177])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[178])))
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
	fS = m.G13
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
	dt = Fn10021(m, bv)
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
