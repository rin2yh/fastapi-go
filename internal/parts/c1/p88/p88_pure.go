//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p87"
	"unsafe"
)

func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dX, b, dY, aF, aG, a9, aH, dZ, d0, v, aj, d1, d2, d3, ak int32
	var ba, J, bb, bc, d4, aI, d5, R, bd, al, d6, d7, d8, be, bf, bg int32
	var d9, ea, eb, bh, r, ec, ed, aJ, aK, bi, bj, bk, bl, K, S, bm int32
	var bn, bo, j, bp, bq, br, bs, bt, c, d, ee, ef, eg, eh, bu, bv int32
	var bw, w, bx, ei, aL, ej, T, by, bz, ek, el, em, bA, x, bB, bC int32
	var bD, bE, bF, bG, y, bH, en, aM, eo, U, bI, bJ, ep, eq, er, bK int32
	var z, bL, bM, bN, bO, bP, es, bQ, et, aN, eu, V, bR, bS, ev, ew int32
	var ex, bT, ey, aO, ez, W, bU, bV, eA, eB, eC, bW, am, bX, bY, s int32
	var eD, eE, aP, aQ, bZ, b0, b1, b2, X, b3, L, b4, e, b5, b6, b7 int32
	var b8, b9, eF, eG, ca, cb, an, cc, eH, cd, aR, ce, cf, Y, eI, eJ int32
	var eK, eL, aS, cg, ch, ci, eM, eN, eO, ao, cj, aT, ck, aU, cl, cm int32
	var Z, aa, cn, co, l, cp, cq, eP, aV, A, ab, eQ, eR, cr, cs, ct int32
	var cu, cv, B, C, cw, cx, cy, cz, cA, cB, cC, cD, eS, t, eT, eU int32
	var aW, aX, cE, cF, cG, cH, ac, cI, N, cJ, f, cK, cL, cM, cN, cO int32
	var eV, eW, cP, cQ, ap, cR, eX, cS, aY, cT, cU, ad, eY, eZ, e0, e1 int32
	var aZ, cV, cW, cX, e2, e3, e4, aq, cY, a0, cZ, a1, c0, c1, ae, af int32
	var c2, c3, n, c4, c5, e5, a2, D, ag, e6, e7, c6, c7, c8, c9, da int32
	var db, dc, dd, de, E, F, df, dg, dh, di, dj, dk, a3, a4, u, k int32
	var e8, e9, dl, ar, dm, fa, fb, fc, fd, dn, as, do, dp, dq, dr, ds int32
	var dt, du, fe, dv, a5, dw, dx, dy, ff, fg, fh, at, au, dz, av, aw int32
	var ax, ay, dA, dB, o, p, q, dC, dD, dE, dF, dG, dH, dI, O, P int32
	var Q, az, aA, aB, dJ, dK, G, H, dL, dM, g, h, i, dN, a6, a7 int32
	var ah, dO, dP, dQ, dR, aC, aD, dS, dT, I, aE, dU, dV, dW, ai int32
	var fi int64
	_, _, _, _, _, _, _ = d3, d8, eL, eO, e1, e4, fh
	a8 = 0
	dX = m.G0
	b = dX - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	dY = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fi
	if l3 == a8 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 14968
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 107542
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, al+106922, b+80)
	a = m.M
c:
	dW = m.G1
	Fn780(m, dW+14941, 1311, dW+2244)
	a = m.M
	ai = 0
g:
	m.G0 = b + 144
	return ai
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		ai = I
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dU {
		ai = I
		goto g
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	if dV != 0 {
		ai = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = I
	goto g
A:
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		I = aD
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	I = aD
	goto h
B:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if ah == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if a6 == 0 {
		I = a7
		goto h
	}
	aC = a6
	aD = a7
	goto A
a:
	dN = m.G1
	Fn780(m, dN+14941, i, dN+2244)
	a = m.M
	a6 = g
	a7 = 0
	ah = h
	goto B
i:
	if H == 0 {
		g = c
		h = d
		i = G
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		g = c
		h = d
		i = G
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dM
	if dM != 0 {
		g = c
		h = d
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = c
	h = d
	i = G
	goto a
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		G = aA
		H = aB
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		G = aA
		H = aB
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	G = aA
	H = aB
	goto i
d:
	if O == 0 {
		G = P
		H = Q
		goto i
	}
	az = O
	aA = P
	aB = Q
	goto D
E:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	O = dF
	P = dH
	Q = dI
	goto d
b:
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		O = o
		P = q
		Q = 0
		goto d
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	dE = 0
	if dD != 0 {
		O = o
		P = q
		Q = dE
		goto d
	}
	dF = o
	dG = p
	dH = q
	dI = dE
	goto E
F:
	o = 0
	p = w
	q = 1316
	goto b
G:
	az = y
	aA = 1317
	aB = 0
	goto D
H:
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		O = av
		P = ax
		Q = ay
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		O = av
		P = ax
		Q = ay
		goto d
	}
	dF = av
	dG = aw
	dH = ax
	dI = ay
	goto E
l:
	if at == 0 {
		g = c
		h = d
		i = au
		goto a
	}
	dz = 0
	av = dz
	aw = at
	ax = au
	ay = dz
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	dx = m.G1
	if a5 == 0 {
		goto av
	}
	dy = 107542
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	ff = m.G34
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dx+55781, b+32)
	a = m.M
	at = a5
	au = dw
	goto l
J:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto K
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	du = 1318
	fe = Fn1035(m)
	a = m.M
	if fe != 0 {
		at = D
		au = du
		goto l
	}
	dv = dr
	a5 = D
	dw = du
	goto I
L:
	g = u
	h = k
	i = 1321
	goto a
m:
	dq = m.G1
	Fn780(m, dq+14941, 1315, dq+2244)
	a = m.M
	aC = J
	aD = 0
	goto A
n:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ed = m.G32
	if ec == ed {
		goto ax
	}
	K = 0
	S = r
	bm = b + 140
	bn = -2147483648
ay:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	j = Fn772(m, S, bm, bn)
	a = m.M
	if K == bo {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if j == 0 {
		goto m
	}
	bt = b + 140
	c = J
	d = 0
e:
	ee = m.G26
	if c == ee {
		goto N
	}
	ef = m.G14
	if c == ef {
		goto N
	}
	eg = m.G5
	if c != eg {
		goto az
	}
N:
	eh = m.G26
	bv = base.B2i32(c == eh)
aA:
	if bv == 0 {
		goto O
	}
	bw = 0
	w = Fn948(m, c, bw, bw)
	a = m.M
	if w != 0 {
		goto aB
	}
	g = c
	h = d
	i = 1316
	goto a
aC:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aD
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bg, ea)
	a = m.M
	if eb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bh = Fn783(m, aI)
	a = m.M
	if bh == 0 {
		goto m
	}
	r = bh
	goto n
aE:
	if v == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
aF:
	bc = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aI, d5)
	a = m.M
	if R == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		r = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
	r = R
	goto n
y:
	if l2 != 1 {
		goto au
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	J = ak
	goto p
z:
	aH = 0
	dZ = m.G1
	d0 = Fn927(m, l3, l1+l2<<2, b+136, aH, b+132, l2, aF, dZ+14968, aH)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 < aH {
		goto aE
	}
	if l2 != 0 {
		J = v
		goto p
	}
	if v != 0 {
		J = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj + 14968
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj + 107542
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aj+106922, b+112)
	a = m.M
	goto c
at:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	goto z
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	K = aK
	S = aJ
	bm = b + 136
	bn = 1
	goto ay
az:
	bu = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aA
	}
	g = c
	h = d
	i = 1316
	goto a
q:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e9 = m.G11
	if e8 != e9 {
		goto aK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dl <= ar {
		goto Q
	}
	if ar <= dl>>1 {
		goto Q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dm + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+ar<<2))) = k
	c = u
	d = k
	goto e
r:
	u = a3
	k = a4
	goto q
R:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = dj
	a4 = dk
	goto r
f:
	if d == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		a3 = E
		a4 = F
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		u = E
		k = F
		goto q
	}
	dj = E
	dk = F
	goto R
S:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	E = dc
	F = de
	goto f
aM:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		E = ag
		F = D
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		E = ag
		F = D
		goto f
	}
	dc = ag
	dd = n
	de = D
	goto S
T:
	av = c6
	aw = c7
	ax = c8
	ay = c9
	goto H
t:
	eT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eU = m.G32
	if eT == eU {
		goto aN
	}
	ac = t
	cI = -2147483647
	N = 0
	cJ = bt
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	f = Fn772(m, ac, cJ, cI)
	a = m.M
	if N == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	if f != 0 {
		goto aP
	}
	g = c
	h = d
	i = 1318
	goto a
v:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G32
	if eD == eE {
		goto aQ
	}
	X = s
	b3 = -2147483647
	L = 0
	b4 = bt
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	e = Fn772(m, X, b4, b3)
	a = m.M
	if L == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto V
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if e != 0 {
		goto aS
	}
	g = c
	h = d
	i = 1320
	goto a
O:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto aT
	}
	g = c
	h = d
	i = 1322
	goto a
aB:
	bx = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	aL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	ej = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aL, ej)
	a = m.M
	if T == 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		x = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	x = T
W:
	bB = m.Env.PySequence_Contains(m, x, w)
	a = m.M
	if 0 <= bB {
		goto aV
	}
	o = x
	p = w
	q = 1316
	goto b
aU:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aW
	}
	ek = m.G20
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bz, el)
	a = m.M
	if em == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bA = Fn783(m, aL)
	a = m.M
	if bA == 0 {
		goto F
	}
	x = bA
	goto W
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if bB != 1 {
		goto O
	}
	bG = 0
	y = Fn948(m, c, bG, bG)
	a = m.M
	if y == 0 {
		g = c
		h = d
		i = 1317
		goto a
	}
	bH = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	aM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	eo = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, en, aM, eo)
	a = m.M
	if U == 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		z = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	z = U
Z:
	bL = m.Env.PySequence_Contains(m, z, y)
	a = m.M
	if 0 <= bL {
		goto aY
	}
	o = y
	p = z
	q = 1317
	goto b
aX:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aZ
	}
	ep = m.G20
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bJ, eq)
	a = m.M
	if er == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bK = Fn783(m, aM)
	a = m.M
	if bK == 0 {
		goto G
	}
	z = bK
	goto Z
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto ab
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	es = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	if bL != 1 {
		goto a0
	}
	et = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[5])))
	eu = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aN, eu)
	a = m.M
	if V == 0 {
		goto a1
	}
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		t = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
	t = V
	goto t
a0:
	ey = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[6])))
	ez = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, aO, ez)
	a = m.M
	if W == 0 {
		goto a2
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		s = W
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bU + 1
	s = W
	goto v
a1:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	ev = m.G20
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bS, ew)
	a = m.M
	if ex != 0 {
		goto a3
	}
	g = c
	h = d
	i = 1318
	goto a
ac:
	bT = Fn783(m, aN)
	a = m.M
	if bT != 0 {
		t = bT
		goto t
	}
	g = c
	h = d
	i = 1318
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
a2:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto ad
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bV, eB)
	a = m.M
	if eC != 0 {
		goto a4
	}
	g = c
	h = d
	i = 1320
	goto a
ad:
	bW = Fn783(m, aO)
	a = m.M
	if bW != 0 {
		s = bW
		goto v
	}
	g = c
	h = d
	i = 1320
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bX + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = j
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = c
	a6 = c
	a7 = am
	ah = d
	goto B
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ + 1
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	X = aP
	b3 = 2
	L = aQ
	b4 = b + 136
	goto aR
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eF = m.G13
	if b9 == eF {
		goto a9
	}
	eG = m.G11
	if b9 != eG {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ca != 2 {
		Y = ca
		goto af
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cc {
		cd = cb
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cc + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = eH
bb:
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ce <= 1073741823 {
		aU = aR
		cl = an
		cm = ce
		goto ag
	}
	Z = aR
	aa = an
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		B = Z
		C = aa
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co == 0 {
		ct = Z
		cu = e
		cv = aa
		goto ai
	}
	B = Z
	C = aa
j:
	if d == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		a3 = B
		a4 = C
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		u = B
		k = C
		goto q
	}
	dj = B
	dk = C
	goto R
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto ak
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cD = 1320
	eS = Fn1035(m)
	a = m.M
	if eS == 0 {
		dv = cA
		a5 = A
		dw = cD
		goto I
	}
	at = A
	au = cD
	goto l
ai:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	B = ct
	C = cv
	goto j
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto al
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	A = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if A != 0 {
		goto bd
	}
	cA = 0
	goto aj
am:
	o = 0
	p = e
	q = 1320
	goto b
ba:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bc
	}
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm + 1
	Z = aU
	aa = cl
	goto ah
be:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cj + 1
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= ck {
		Z = aT
		aa = ao
		goto ah
	}
	aU = aT
	cl = ao
	cm = ck
	goto ag
af:
	if Y < 3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	eI = m.G1
	eJ = m.G34
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+107006, b+48)
	a = m.M
	goto am
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf == 2 {
		goto be
	}
	Y = cf
	goto af
bg:
	aS = 0
	cg = 1320
	if Y < aS {
		o = aS
		p = e
		q = cg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	ch = m.G1
	if Y == 1 {
		goto bh
	}
	ci = 29282
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch + ci
	eM = m.G34
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, ch+55781, b+64)
	a = m.M
	o = aS
	p = e
	q = cg
	goto b
bh:
	ci = 107542
	goto bi
bd:
	ab = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab == 0 {
		cA = 1
		goto aj
	}
	eQ = m.T0[aV].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	eR = Fn1038(m, eQ, 2)
	a = m.M
	if !(0 <= eR) {
		c6 = ab
		c7 = A
		c8 = 1320
		c9 = l
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		B = ab
		C = A
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		B = ab
		C = A
		goto j
	}
	ct = ab
	cu = l
	cv = A
	goto ai
aN:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cE + 1
bj:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF + 1
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto an
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	ac = aW
	cI = 2
	N = aX
	cJ = b + 136
	goto aO
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = m.G13
	if cO == eV {
		goto bl
	}
	eW = m.G11
	if cO != eW {
		goto bm
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP != 2 {
		ad = cP
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		cS = cQ
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR + 1
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = eX
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cT <= 1073741823 {
		a1 = aY
		c0 = ap
		c1 = cT
		goto ap
	}
	ae = aY
	af = ap
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		E = ae
		F = af
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 == 0 {
		dc = ae
		dd = f
		de = af
		goto S
	}
	E = ae
	F = af
	goto f
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	D = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if D != 0 {
		goto bp
	}
	dr = 0
	goto J
as:
	o = 0
	p = f
	q = 1318
	goto b
bm:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bo
	}
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(a1))) = c1 + 1
	ae = a1
	af = c0
	goto aq
bq:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY + 1
br:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cZ {
		ae = a0
		af = aq
		goto aq
	}
	a1 = a0
	c0 = aq
	c1 = cZ
	goto ap
ao:
	if ad < 3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eY = m.G1
	eZ = m.G34
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+107006, b)
	a = m.M
	goto as
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cU == 2 {
		goto bq
	}
	ad = cU
	goto ao
bs:
	aZ = 0
	cV = 1318
	if ad < aZ {
		o = aZ
		p = f
		q = cV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	cW = m.G1
	if ad == 1 {
		goto bt
	}
	cX = 29282
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW + cX
	e2 = m.G34
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cW+55781, b+16)
	a = m.M
	o = aZ
	p = f
	q = cV
	goto b
bt:
	cX = 107542
	goto bu
bp:
	ag = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag == 0 {
		dr = 1
		goto J
	}
	e6 = m.T0[a2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e7 = Fn1038(m, e6, 2)
	a = m.M
	if 0 <= e7 {
		goto aM
	}
	c6 = ag
	c7 = D
	c8 = 1318
	c9 = n
	goto T
aK:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	dn = 0
	as = m.Env.PyObject_VectorcallMethod(m, fd, b+136, int32(-2147483646), dn)
	a = m.M
	if as == dn {
		goto L
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		c = u
		d = k
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		c = u
		d = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = u
	d = k
	goto e
Q:
	fb = m.Env.PyList_Append(m, j, k)
	a = m.M
	if 0 <= fb {
		c = u
		d = k
		goto e
	}
	goto L
av:
	dy = 29282
	goto aw
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aL, eb, aM, aN, bl, aO, bm, aP, bn, aQ, bo, ec, ed, bp int32
	var ee, bq, ef, br, aR, bs, eg, bt, eh, bu, aS, bv, ei, ak, bw, aT int32
	var ej, al, ek, el, em, am, bx, by, I, an, bz, bA, ao, bB, bC, bD int32
	var ap, bE, aU, aV, aW, aX, bF, en, bG, eo, bH, aY, ep, bI, eq, bJ int32
	var aZ, er, aq, bK, ar, as, at, bL, N, es, a0, et, O, bM, J, eu int32
	var bN, bO, bP, ev, ew, ex, au, bQ, bR, av, bS, bT, aw, bU, bV, bW int32
	var bX, ey, ez, eA, bY, l, eB, eC, a1, a2, bZ, b0, b1, b2, K, b3 int32
	var A, b4, eD, B, b5, e, b6, b7, b8, b9, ca, cb, cc, cd, ce, P int32
	var cf, eE, eF, cg, ch, ax, ci, cj, eG, ck, cl, cm, cn, c, a3, co int32
	var f, n, g, eH, eI, cp, eJ, a4, cq, a5, cr, a6, cs, a7, ct, cu int32
	var eK, eL, eM, cv, cw, cx, cy, d, ay, cz, eN, eO, cA, cB, az, cC int32
	var eP, cD, a8, cE, cF, Q, eQ, eR, eS, eT, a9, cG, cH, cI, eU, eV int32
	var eW, aA, cJ, ba, cK, cL, bb, cM, R, S, cN, cO, bc, i, cP, cQ int32
	var eX, bd, C, T, cR, eY, eZ, cS, cT, cU, cV, cW, k, h, cX, cY int32
	var cZ, c0, c1, c2, e0, be, e1, U, c3, c4, e2, e3, e4, c5, D, c6 int32
	var c7, c8, c9, e5, bf, e6, V, da, db, e7, e8, e9, dc, o, fa, fb int32
	var bg, bh, dd, de, df, dg, W, dh, L, di, aB, dj, dk, dl, dm, dn int32
	var do, p, dp, fc, fd, aC, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var fe, dA, dB, ff, fg, fh, dC, dD, dE, dF, dG, dH, q, r, s, t int32
	var u, v, dI, X, Y, Z, aa, ab, ac, ad, ae, dJ, dK, E, af, F int32
	var ag, G, ah, H, aD, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bi, dU int32
	var dV, fi, aE, bj, bk, aF, aG, dW, w, x, y, dX, dY, dZ, d0, z int32
	var j, aH, d1, d2, aI, d3, d4, aJ, d5, d6, aK, d7, d8, ai, aj int32
	var d9, fj, fk int64
	_, _, _, _, _, _ = em, eu, ex, eT, eW, fh
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	aL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	if l3 == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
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
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 44145
	eu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	bN = J + 7868
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 1 {
		goto aq
	}
	bO = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	if l2 < 1 {
		goto as
	}
	bP = J + 29282
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, J+106922, b)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if au == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if av == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aw == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	bW = m.G1
	Fn2071(m, bW+44132, 159, bW+2406)
	a = m.M
	ai = 0
	aj = b
f:
	m.G0 = aj + 160
	return ai
b:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if aH == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if aI == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+152))
	if aJ == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if aK == 0 {
		ai = z
		aj = j
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		ai = z
		aj = j
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		ai = z
		aj = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = z
	aj = j
	goto f
c:
	if y == 0 {
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		z = w
		j = b
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		z = w
		j = b
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		z = w
		j = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = w
	j = b
	goto b
J:
	if 1073741823 < bk {
		w = aE
		x = aF
		y = aG
		goto c
	}
	dW = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dW
	if dW != 0 {
		w = aE
		x = aF
		y = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	w = aE
	x = aF
	y = aG
	goto c
K:
	fi = *(*int32)(unsafe.Add(a, uint32(bi)))
	aE = 0
	bj = bi
	bk = fi
	aF = dU
	aG = dV
	goto J
g:
	if G == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto t
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	dT = m.G1
	Fn2071(m, dT+44132, aD, dT+2406)
	a = m.M
	if af != 0 {
		bi = af
		dU = ag
		dV = ah
		goto K
	}
	w = 0
	x = ag
	y = ah
	goto c
w:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dJ {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dK
	if dK != 0 {
		E = X
		af = e
		F = Y
		ag = Z
		G = aa
		ah = ac
		H = ad
		aD = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	E = X
	af = e
	F = Y
	ag = Z
	G = aa
	ah = ac
	H = ad
	aD = ae
	goto g
a:
	dI = 0
	X = q
	Y = dI
	Z = r
	aa = s
	ab = t
	ac = u
	ad = dI
	ae = v
	goto w
L:
	dH = 0
	q = dH
	r = dD
	s = dH
	t = dE
	u = dF
	v = dG
	goto a
M:
	co = 0
	f = co
	n = cn
	g = co
x:
	if a3 != 0 {
		goto au
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eH != eI {
		goto av
	}
	if cp <= n {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ+n<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cq < 1073741824 {
		a6 = a4
		cs = cq
		goto N
	}
	a7 = a4
O:
	d = a7
	ay = n + 1
aw:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G13
	if cz == eN {
		goto ax
	}
	eO = m.G11
	if cz != eO {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA != 2 {
		Q = cA
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		cD = cB
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cC + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = eP
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cE <= 1073741823 {
		cL = az
		bb = a8
		cM = cE
		goto Q
	}
	R = az
	S = a8
R:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = R
		h = S
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO == 0 {
		cU = d
		cV = R
		cW = S
		goto S
	}
	k = R
	h = S
i:
	if g == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c1 = m.G5
	if h == c1 {
		p = c1
		goto d
	}
	c2 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[11])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[12])))
	e1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e0, be, e1)
	a = m.M
	if U == 0 {
		goto aA
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		D = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c3 + 1
	D = U
T:
	c6 = m.Env.PyObject_IsInstance(m, h, D)
	a = m.M
	if c6 != -1 {
		goto aB
	}
	q = D
	r = h
	s = 0
	t = c
	u = k
	v = 178
	goto a
U:
	cm = m.G1
	Fn2071(m, cm+44132, 174, cm+2406)
	a = m.M
	z = 0
	j = b
	goto b
A:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G32
	if eB == eC {
		goto aC
	}
	K = l
	b3 = b + 112 | 4
	A = 0
	b4 = -2147483648
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eD = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[13])))
	if B == 0 {
		cd = K
		ce = A
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b5 + 1
aF:
	e = m.Env.PyObject_Vectorcall(m, K, b3, b4, B)
	a = m.M
	if A == 0 {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if e != 0 {
		goto aG
	}
	cc = 0
	cd = cc
	ce = cc
aE:
	P = 0
	E = cd
	af = P
	F = P
	ag = P
	G = ce
	ah = P
	H = P
	aD = 174
	goto g
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aI
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bY = Fn2074(m, a0)
	a = m.M
	if bY == 0 {
		goto U
	}
	l = bY
	goto A
j:
	bL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[11])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
	et = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, a0, et)
	a = m.M
	if O == 0 {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		l = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bM + 1
	l = O
	goto A
E:
	I = 0
	switch l2 + -1 {
	case 0:
		aU = I
		aV = I
		aW = I
		goto X
	case 1:
		bC = I
		bD = I
		goto Y
	case 2:
		bA = I
		goto Z
	case 3:
		goto aJ
	default:
		goto an
	}
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if am == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
F:
	ec = m.G1
	ed = Fn2161(m, l3, l1+l2<<2, b+112, b+144, l2, aM, ec+44145)
	a = m.M
	if ed < 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bp != 0 {
		aR = bp
		goto aK
	}
	ee = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bq {
		goto aL
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bq + 1
aL:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	aR = br
aK:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs != 0 {
		aS = bs
		goto aM
	}
	eg = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bt {
		goto aN
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	aS = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv != 0 {
		aT = bv
		goto aO
	}
	ei = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[15])))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	aT = ak
aO:
	if l2 != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ar = aT
		as = aR
		at = aS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 44145
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 107542
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, al+106922, b+80)
	a = m.M
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	goto H
am:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	goto I
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if aV != 0 {
		aY = aV
		goto aV
	}
	en = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bG {
		goto aW
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bG + 1
aW:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	aY = bH
aV:
	if aW != 0 {
		aZ = aW
		goto aX
	}
	ep = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bI {
		goto aY
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	aZ = bJ
aX:
	if aU != 0 {
		ar = aU
		as = aY
		at = aZ
		goto j
	}
	er = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ar = aq
	as = aY
	at = aZ
	goto j
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	aU = bC
	aV = ap
	aW = bD
	goto X
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	bC = bA
	bD = ao
	goto Y
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	bA = an
	goto Z
ao:
	bN = J + 8549
	goto ap
aq:
	bO = 1
	goto ar
as:
	bP = J + 107542
	goto at
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b0 + 1
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	K = a1
	b3 = b + 112
	A = a2
	b4 = 1
	goto aD
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eE = m.G11
	if cf == eE {
		goto a5
	}
	eF = m.G13
	if cf != eF {
		goto a6
	}
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		ch = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cg + 1
	ch = 0
a7:
	cn = 0
	c = N
	a3 = ch
	goto M
a6:
	ax = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if ax == 0 {
		ci = m.G1
		Fn2071(m, ci+44132, 176, ci+2406)
		a = m.M
		cj = 0
		bi = e
		dU = cj
		dV = cj
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if ck != 0 {
		cn = -1
		c = ax
		a3 = ck
		goto M
	}
	cl = 0
	dD = cl
	dE = ax
	dF = cl
	dG = 176
	goto L
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fe = Fn2165(m)
	a = m.M
	if fe != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	dA = m.G1
	if C != 0 {
		goto a9
	}
	dB = 29282
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA + dB
	ff = m.G34
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dA+55781, b+64)
	a = m.M
a8:
	dC = 0
	X = dC
	Y = C
	Z = f
	aa = 0
	ab = c
	ac = g
	ad = dC
	ae = bc
	goto w
ad:
	dw = 0
	q = dw
	r = h
	s = dw
	t = c
	u = k
	v = dv
	goto a
ae:
	dv = 178
	goto ad
bb:
	dv = 179
	goto ad
h:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if cx <= 1073741823 {
		goto bc
	}
	w = e
	x = f
	y = g
	goto c
au:
	ct = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ct != 0 {
		d = ct
		ay = n
		goto aw
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto h
	}
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn2093(m, cu, eL)
	a = m.M
	if eM != 0 {
		goto bd
	}
	dD = f
	dE = c
	dF = g
	dG = 176
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cs + 1
	a7 = a6
	goto O
av:
	if cp <= n {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cr {
		a7 = a5
		goto O
	}
	a6 = a5
	cs = cr
	goto N
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bc:
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	aE = e
	bj = e
	bk = cy
	aF = f
	aG = g
	goto J
S:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	k = cV
	h = cW
	goto i
ay:
	bc = 176
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto be
	}
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = bc
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cM + 1
	R = cL
	S = bb
	goto R
bf:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
bg:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= cK {
		R = aA
		S = ba
		goto R
	}
	cL = aA
	bb = ba
	cM = cK
	goto Q
P:
	if Q < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eQ = m.G1
	eR = m.G34
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+107006, b+32)
	a = m.M
	q = d
	r = f
	s = 0
	t = c
	u = g
	v = 176
	goto a
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 2 {
		goto bf
	}
	Q = cF
	goto P
bh:
	a9 = 0
	cG = 176
	if Q < a9 {
		q = d
		r = f
		s = a9
		t = c
		u = g
		v = cG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	cH = m.G1
	if Q == 1 {
		goto bi
	}
	cI = 29282
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH + cI
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cH+55781, b+48)
	a = m.M
	q = d
	r = f
	s = a9
	t = c
	u = g
	v = cG
	goto a
bi:
	cI = 107542
	goto bj
be:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	C = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if C == 0 {
		dx = 0
		goto ab
	}
	T = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if T == 0 {
		dx = 1
		goto ab
	}
	cR = 0
	eY = m.T0[bd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eZ = Fn2166(m, eY, 2)
	a = m.M
	if !(cR <= eZ) {
		X = cR
		Y = C
		Z = f
		aa = T
		ab = c
		ac = g
		ad = i
		ae = bc
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		k = C
		h = T
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		k = C
		h = T
		goto i
	}
	cU = i
	cV = C
	cW = T
	goto S
C:
	goto bb
d:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aC = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483645), int32(0))
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if aC != 0 {
		goto bl
	}
	ds = 0
	q = ds
	r = p
	s = ds
	t = c
	u = k
	v = 180
	goto a
aA:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bm
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, c4, e3)
	a = m.M
	if e4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c5 = Fn2074(m, be)
	a = m.M
	if c5 == 0 {
		goto ae
	}
	D = c5
	goto T
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if c6 != 0 {
		p = h
		goto d
	}
	c9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[11])))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[12])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bf, e6)
	a = m.M
	if V == 0 {
		goto bn
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		o = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
	o = V
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G32
	if fa == fb {
		goto bo
	}
	W = o
	dh = -2147483647
	L = 0
	di = b + 116
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aB = Fn2063(m, W, di, dh)
	a = m.M
	if L == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if aB == 0 {
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		p = aB
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		p = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aB
	goto d
bn:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bq
	}
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, db, e8)
	a = m.M
	if e9 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dc = Fn2074(m, bf)
	a = m.M
	if dc == 0 {
		goto C
	}
	o = dc
	goto aj
bo:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dd + 1
br:
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = de + 1
bs:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	W = bg
	dh = 2
	L = bh
	di = b + 112
	goto bp
bl:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		f = p
		n = ay
		g = k
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = du
	if du != 0 {
		f = p
		n = ay
		g = k
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = p
	n = ay
	g = k
	goto x
a9:
	dB = 107542
	goto ba
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, cZ, b, D, ad, ae, aC, af, aD, ag, aE, ah, aF, ai, aG, aj int32
	var aH, ak, aI, c0, c1, c2, c3, aJ, c4, c5, c6, c7, aK, c8, c9, da int32
	var db, aL, dc, dd, de, df, aM, dg, dh, di, dj, al, aN, aO, dk, E int32
	var aP, am, dl, F, dm, dn, do, G, aQ, aR, an, aS, ao, aT, ap, aU int32
	var aq, aV, ar, aW, H, aX, aY, as, aZ, dp, a0, dq, a1, dr, ds, dt int32
	var du, a2, dv, dw, dx, dy, a3, dz, dA, dB, dC, a4, dD, dE, dF, dG int32
	var at, a5, a6, dH, I, a7, J, a8, a9, h, ba, c, i, bb, bc, dI int32
	var dJ, bd, dK, au, dL, r, be, p, dM, bf, bg, bh, dN, dO, dP, K int32
	var bi, bj, L, bk, bl, N, bm, bn, O, bo, bp, P, bq, br, Q, bs int32
	var bt, bu, bv, dQ, dR, dS, dT, dU, bw, dV, av, dW, s, bx, by, dX int32
	var dY, dZ, bz, l, bA, bB, bC, bD, d0, aw, d1, t, bE, bF, d2, d3 int32
	var d4, bG, j, d5, d6, ax, ay, bH, bI, bJ, bK, u, bL, q, bM, R int32
	var bN, bO, bP, bQ, bR, bS, v, d7, bT, bU, bV, bW, bX, d, d8, bY int32
	var d9, bZ, ea, eb, b0, ec, b1, ed, b2, ee, ef, b3, n, eg, b4, eh int32
	var b5, ei, ej, b6, b7, b8, ek, b9, el, em, S, ca, cb, cc, cd, en int32
	var ce, eo, az, ep, w, cf, cg, eq, er, es, et, eu, ch, aA, ev, ci int32
	var ew, cj, ex, k, ey, ck, ez, cl, eA, eB, cm, eC, cn, co, cp, eD int32
	var cq, eE, eF, cr, cs, ct, o, eG, cu, eH, cv, eI, eJ, cw, cx, cy int32
	var cz, cA, cB, cC, cD, x, y, z, A, cE, cF, e, f, g, cG, T int32
	var U, B, cH, cI, cJ, cK, V, cL, cM, W, cN, cO, X, cP, cQ, Y int32
	var cR, cS, Z, cT, cU, aa, cV, cW, ab, cX, cY, C int32
	var aB, eK, eL, eM, eN int64
	_, _, _ = do, dM, dP
	ac = 0
	cZ = m.G0
	b = cZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	D = m.G1
	eK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == ac {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87399
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bf = p + 7868
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto ag
	}
	bg = 7
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto ai
	}
	bh = p + 29282
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, p+106922, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bu = m.G1
	Fn2071(m, bu+85214, 185, bu+2406)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
F:
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		C = B
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		C = B
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	C = B
	goto d
a:
	cG = m.G1
	Fn2071(m, cG+85214, g, cG+2406)
	a = m.M
	T = e
	U = f
	B = 0
	goto F
t:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		e = x
		f = z
		g = A
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		e = x
		f = z
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	f = z
	g = A
	goto a
b:
	d8 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[22])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if bZ == 0 {
		goto ak
	}
	ea = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, d)
	a = m.M
	b0 = ea
al:
	if 0 <= b0 {
		goto am
	}
	e = d
	f = h
	g = 218
	goto a
I:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto b
u:
	d7 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bT {
		d = v
		goto b
	}
	bU = m.G5
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		d = v
		goto b
	}
	bW = bU
	bX = v
	goto I
an:
	dV = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[12])))
	dW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bd, av, dW)
	a = m.M
	if s == 0 {
		goto ao
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		l = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
	l = s
J:
	bA = m.Env.PyObject_IsInstance(m, i, l)
	a = m.M
	if bA != -1 {
		goto ap
	}
	x = i
	y = l
	z = h
	A = 216
	goto t
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto K
	}
	dQ = m.G20
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.G5
	dT = m.Env.PyErr_GivenExceptionMatches(m, bv, dR)
	a = m.M
	if dT != 0 {
		goto ar
	}
	e = dS
	f = h
	g = 215
	goto a
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
at:
	dI = m.G5
	dJ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[11])))
	if i != dI {
		goto an
	}
	dK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[27])))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, au, dL)
	a = m.M
	if r == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		v = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	v = r
	goto u
x:
	switch l2 + -1 {
	case 0:
		aY = ac
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto au
	default:
		goto ad
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
y:
	c0 = m.G1
	c1 = Fn2161(m, l3, l1+l2<<2, b+64, b+96, l2, ad, c0+87399)
	a = m.M
	if c1 < 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto av
	}
	c3 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aJ {
		goto aw
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aJ + 1
aw:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto ax
	}
	c7 = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aK {
		goto ay
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aK + 1
ay:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
ax:
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if da != 0 {
		goto az
	}
	db = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aL {
		goto aA
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aL + 1
aA:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
az:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if de != 0 {
		goto aB
	}
	df = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aM {
		goto aC
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM + 1
aC:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
aB:
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if di != 0 {
		goto aD
	}
	dj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[15])))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO != 0 {
		am = aO
		goto aF
	}
	dk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	am = E
aF:
	if l2 != 0 {
		J = am
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dl != 0 {
		J = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107542
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, F+106922, b+32)
	a = m.M
	goto g
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto y
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto B
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto D
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	goto E
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aZ {
		a0 = aY
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = dp
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if a0 != 0 {
		goto aP
	}
	dq = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a1 {
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = a1 + 1
aQ:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
aP:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dt != 0 {
		goto aR
	}
	du = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a2 {
		goto aS
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = a2 + 1
aS:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dx != 0 {
		goto aT
	}
	dy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < a3 {
		goto aU
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = a3 + 1
aU:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dB != 0 {
		goto aV
	}
	dC = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a4 {
		goto aW
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4 + 1
aW:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dF != 0 {
		goto aX
	}
	dG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 != 0 {
		J = a6
		goto e
	}
	dH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[21])))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a7 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = I
	goto e
M:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	aY = H
	goto L
N:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	goto M
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto N
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	goto O
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	goto P
au:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	goto Q
ae:
	bf = p + 8549
	goto af
ag:
	bg = 1
	goto ah
ai:
	bh = p + 107542
	goto aj
K:
	dU = m.G5
	bw = Fn2074(m, au)
	a = m.M
	if bw != 0 {
		v = bw
		goto u
	}
	e = dU
	f = h
	g = 215
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ao:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto R
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, by, dY)
	a = m.M
	if dZ != 0 {
		goto a6
	}
	e = i
	f = h
	g = 216
	goto a
R:
	bz = Fn2074(m, av)
	a = m.M
	if bz != 0 {
		l = bz
		goto J
	}
	e = i
	f = h
	g = 216
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bA != 0 {
		d = i
		goto b
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[11])))
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[12])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aw, d1)
	a = m.M
	if t == 0 {
		goto a7
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		j = t
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
	j = t
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = m.G32
	if d5 == d6 {
		goto a8
	}
	u = j
	bL = b + 68
	q = 0
	bM = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	R = Fn2063(m, u, bL, bM)
	a = m.M
	if q == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if R != 0 {
		goto ba
	}
	e = i
	f = h
	g = 217
	goto a
a7:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto V
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bF, d3)
	a = m.M
	if d4 != 0 {
		goto bb
	}
	e = i
	f = h
	g = 217
	goto a
V:
	bG = Fn2074(m, aw)
	a = m.M
	if bG != 0 {
		j = bG
		goto T
	}
	e = i
	f = h
	g = 217
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a8:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH + 1
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
bd:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	u = ax
	bL = b + 64
	q = ay
	bM = 2
	goto a9
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		d = R
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		d = R
		goto b
	}
	bW = i
	bX = R
	goto I
ak:
	eb = m.Env.PyObject_SetAttr(m, c, bY, d)
	a = m.M
	b0 = eb
	goto al
am:
	ec = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[23])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if b2 == 0 {
		goto be
	}
	ee = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, b1, a8)
	a = m.M
	b3 = ee
bf:
	if 0 <= b3 {
		goto bg
	}
	e = d
	f = h
	g = 219
	goto a
be:
	ef = m.Env.PyObject_SetAttr(m, c, b1, a8)
	a = m.M
	b3 = ef
	goto bf
bg:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	if n == 0 {
		e = d
		f = h
		g = 220
		goto a
	}
	eg = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[24])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b5 == 0 {
		goto bh
	}
	ei = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, n)
	a = m.M
	b6 = ei
bi:
	if 0 <= b6 {
		goto bj
	}
	x = d
	y = n
	z = h
	A = 220
	goto t
bh:
	ej = m.Env.PyObject_SetAttr(m, c, b4, n)
	a = m.M
	b6 = ej
	goto bi
bj:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	ek = m.G5
	if ba == ek {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483644), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if S != 0 {
		goto bl
	}
	e = d
	f = h
	g = 222
	goto a
f:
	en = m.G5
	if h != en {
		k = h
		goto bm
	}
	ce = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, eo, az, ep)
	a = m.M
	if w == 0 {
		goto bn
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		aA = w
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cf + 1
	aA = w
Z:
	ev = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ci {
		goto aa
	}
	ew = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = cj
	if cj != 0 {
		goto aa
	}
	ex = m.G5
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aa:
	k = aA
bm:
	ey = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[25])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if cl == 0 {
		goto bo
	}
	eA = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, k)
	a = m.M
	cm = eA
bp:
	if 0 <= cm {
		goto bq
	}
	e = d
	f = k
	g = 225
	goto a
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
ab:
	e = d
	f = cD
	g = 224
	goto a
bn:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto br
	}
	eq = m.G20
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.G5
	et = m.Env.PyErr_GivenExceptionMatches(m, cg, er)
	a = m.M
	if et == 0 {
		cD = es
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	eu = m.G5
	ch = Fn2074(m, az)
	a = m.M
	if ch == 0 {
		cD = eu
		goto ab
	}
	aA = ch
	goto Z
bo:
	eB = m.Env.PyObject_SetAttr(m, c, ck, k)
	a = m.M
	cm = eB
	goto bp
bq:
	eC = m.G5
	if a9 != eC {
		goto bs
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[29])))
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if cq == 0 {
		goto bt
	}
	eE = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, co)
	a = m.M
	cr = eE
bu:
	if !(0 <= cr) {
		e = d
		f = k
		g = 227
		goto a
	}
w:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		cC = cz
		goto bv
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	cC = cB
bv:
	T = d
	U = k
	B = cC
	goto F
bs:
	cs = 230
	ct = m.Env.PyObject_Size(m, a9)
	a = m.M
	if ct != -1 {
		goto bw
	}
	e = d
	f = k
	g = cs
	goto a
bt:
	eF = m.Env.PyObject_SetAttr(m, c, cp, co)
	a = m.M
	cr = eF
	goto bu
bw:
	o = m.Env.PyLong_FromSsize_t(m, ct+2)
	a = m.M
	if o == 0 {
		e = d
		f = k
		g = cs
		goto a
	}
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[26])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if cv == 0 {
		goto bx
	}
	eI = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, o)
	a = m.M
	cw = eI
by:
	if 0 <= cw {
		goto bz
	}
	x = d
	y = o
	z = k
	A = 230
	goto t
bx:
	eJ = m.Env.PyObject_SetAttr(m, c, cu, o)
	a = m.M
	cw = eJ
	goto by
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, el, b, aS, aT, aU, bs, aV, bt, aW, bu, aX, bv, aY, bw, aZ int32
	var em, en, bx, eo, by, ep, bz, af, bA, eq, ag, bB, ah, bC, er, bD int32
	var es, bE, ai, et, a0, eu, a1, aj, bF, bG, ak, bH, bI, bJ, al, bK int32
	var a2, a3, a4, a5, bL, a6, bM, ev, bN, ew, bO, a7, ex, am, bP, a8 int32
	var ey, bQ, ez, bR, O, eA, bS, bT, eB, eC, eD, n, x, i, y, bU int32
	var r, bV, bW, bX, eE, eF, bY, j, bZ, b0, b1, eG, eH, b2, b3, b4 int32
	var b5, b6, an, a9, eI, b7, b8, eJ, ba, ao, ap, aq, b9, ar, c, P int32
	var ca, g, s, h, eK, eL, cb, eM, bb, cc, bc, cd, bd, ce, be, cf int32
	var cg, eN, eO, eP, bf, ch, ci, cj, d, ck, cl, eQ, eR, cm, cn, as int32
	var co, eS, cp, bg, cq, cr, Q, eT, eU, eV, eW, bh, cs, ct, cu, eX int32
	var eY, eZ, at, cv, bi, cw, cx, cy, bj, R, S, cz, cA, k, cB, cC int32
	var e0, bk, p, T, e1, e2, cD, cE, cF, cG, cH, e, f, cI, cJ, cK int32
	var cL, cM, cN, e3, e4, z, cO, cP, cQ, cR, e5, e6, A, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, e7, e8, e9, fa, c0, c1, c2, c3, fb, bl, fc int32
	var U, c4, c5, fd, fe, ff, c6, o, fg, fh, bm, bn, c7, c8, c9, da int32
	var V, db, B, dc, au, dd, de, df, dg, dh, di, dj, dk, dl, dm, bo int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fi, dw, dx, fj, fk, fl, q int32
	var C, D, E, F, G, dy, dz, dA, dB, dC, dD, dE, dF, W, X, Y int32
	var Z, aa, ab, ac, av, aw, ax, ay, az, aA, aB, dG, dH, t, u, v int32
	var aC, aD, aE, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bp int32
	var bq, br, H, I, J, K, dU, dV, aF, w, aG, dW, dX, l, L, aH int32
	var dY, dZ, aI, d0, d1, aJ, d2, d3, aK, d4, d5, aL, d6, d7, d8, aM int32
	var fm, fn, fo, aN, d9, ea, aO, eb, ec, aP, ed, ee, aQ, ef, eg, aR int32
	var eh, ei, ej, ad, ae int32
	var ek, fp, fq, fr int64
	_, _, _, _, _, _ = eA, eD, eW, eZ, fl, fo
	N = 0
	el = m.G0
	b = el - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	aS = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fr
	if l3 == N {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto g
	}
	if aT == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 52032
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29282
	eA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bS = O + 7868
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 2 {
		goto ap
	}
	bT = 5
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, O+106922, b)
	a = m.M
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO == 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto i
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aR == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	ej = m.G1
	Fn2591(m, ej+52010, 711, ej+2886)
	a = m.M
	ad = b
	ae = 0
d:
	m.G0 = ad + 176
	return ae
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN == 0 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM + 52032
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM + 29282
	fm = m.G16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aM+106922, b+80)
	a = m.M
	goto g
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bU = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bV = m.Env.PySequence_Contains(m, r, x)
	a = m.M
	if bU <= bV {
		goto ar
	}
	dO = 0
	dP = 735
as:
	dQ = dO
	dR = 0
	dS = dP
at:
	dT = m.G1
	Fn2591(m, dT+52010, dS, dT+2886)
	a = m.M
	bp = dQ
	bq = dR
	br = bU
au:
	if bp == 0 {
		aF = b
		w = bq
		aG = br
		goto l
	}
	H = bp
	I = b
	J = bq
	K = br
m:
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		aF = I
		w = J
		aG = K
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		aF = I
		w = J
		aG = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aF = I
	w = J
	aG = K
l:
	if w == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	l = aF
	L = aG
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if aH == 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if aI == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if aJ == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if aK == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if aL == 0 {
		ad = l
		ae = L
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d6 {
		ad = l
		ae = L
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d7
	if d7 != 0 {
		ad = l
		ae = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ad = l
	ae = L
	goto d
C:
	a1 = 0
	switch l2 + -2 {
	case 0:
		a2 = N
		a3 = a1
		a4 = a1
		goto K
	case 1:
		bI = a1
		bJ = N
		goto L
	case 2:
		bG = N
		goto M
	case 3:
		goto av
	default:
		goto am
	}
D:
	aZ = 0
	em = m.G1
	en = Fn2694(m, l3, l1+l2<<2, b+112, aZ, b+144, l2, aT, em+52032, aZ)
	a = m.M
	if en < aZ {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		af = bx
		goto aw
	}
	eo = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < by {
		goto ax
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	af = bz
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		ah = bA
		goto ay
	}
	eq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	ah = ag
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bC != 0 {
		ai = bC
		goto aA
	}
	er = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bD {
		goto aB
	}
	es = m.G26
	*(*int32)(unsafe.Add(a, uint32(es))) = bD + 1
aB:
	bE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	ai = bE
aA:
	if 1 < uint32(l2) {
		n = ai
		x = ah
		i = af
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if et == 0 {
		d8 = l2
		goto I
	}
	a0 = l2 + 1
	if a0 == 2 {
		n = ai
		x = ah
		i = af
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+144+a0<<2)))
	if eu == 0 {
		d8 = a0
		goto I
	}
	n = ai
	x = ah
	i = af
	goto b
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bw + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto D
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bv + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto F
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	goto G
al:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	goto H
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bL + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	if a4 != 0 {
		a7 = a4
		goto aJ
	}
	ev = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < bN {
		goto aK
	}
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(ew))) = bN + 1
aK:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	a7 = bO
aJ:
	if a3 != 0 {
		a8 = a3
		goto aL
	}
	ex = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	a8 = am
aL:
	if a2 != 0 {
		n = a2
		x = a8
		i = a7
		goto b
	}
	ey = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bQ {
		goto aN
	}
	ez = m.G26
	*(*int32)(unsafe.Add(a, uint32(ez))) = bQ + 1
aN:
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	n = bR
	x = a8
	i = a7
	goto b
L:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	a2 = bJ
	a3 = bI
	a4 = al
	goto K
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	bI = ak
	bJ = bG
	goto L
av:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bG = aj
	goto M
an:
	bS = O + 8549
	goto ao
ap:
	bT = 2
	goto aq
ar:
	if bV != 0 {
		goto aR
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		l = b
		L = i
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bW + 1
	l = b
	L = i
	goto J
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	bY = 0
	j = m.Env.PyObject_VectorcallMethod(m, eF, b+112, int32(-2147483645), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if j == 0 {
		dO = bY
		dP = 737
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G11
	if b1 == eG {
		goto aT
	}
	eH = m.G13
	if b1 != eH {
		goto aU
	}
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b2 <= 1073741823 {
		goto aV
	}
	ar = 0
	c = j
	P = 0
s:
	ca = 0
	g = ca
	s = ar
	h = ca
aW:
	if P != 0 {
		goto aX
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eK != eL {
		goto aY
	}
	if cb <= s {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eM+s<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cc < 1073741824 {
		bd = bb
		ce = cc
		goto O
	}
	be = bb
P:
	d = be
	ck = s + 1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G13
	if cl == eQ {
		goto a0
	}
	eR = m.G11
	if cl != eR {
		goto a1
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 2 {
		Q = cm
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < co {
		cp = cn
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = eS
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cq <= 1073741823 {
		cx = as
		cy = cq
		bj = bg
		goto R
	}
	R = as
	S = bg
S:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		e = R
		f = S
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA == 0 {
		cF = d
		cG = R
		cH = S
		goto T
	}
	e = R
	f = S
f:
	if g == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cM + 1
a3:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, e4, b+112, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if z != 0 {
		goto a4
	}
	dn = 738
a5:
	do = 0
	dp = dn
a6:
	dq = 0
	W = dq
	X = do
	Y = dq
	Z = dp
	aa = c
	ab = e
	ac = f
v:
	if aa == 0 {
		t = W
		u = X
		v = Y
		aC = Z
		aD = ab
		aE = ac
		goto w
	}
	av = W
	aw = X
	ax = Y
	ay = Z
	az = aa
	aA = ab
	aB = ac
a7:
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		t = av
		u = aw
		v = ax
		aC = ay
		aD = aA
		aE = aB
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	u = aw
	v = ax
	aC = ay
	aD = aA
	aE = aB
w:
	if t == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	dQ = aD
	dR = aE
	dS = aC
	goto at
V:
	W = dA
	X = 0
	Y = dB
	Z = dC
	aa = dD
	ab = dE
	ac = dF
	goto v
a:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dA = 0
	dB = C
	dC = D
	dD = E
	dE = F
	dF = G
	goto V
X:
	if 1073741823 < ba {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	b9 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		ar = ao
		c = ap
		P = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ar = ao
	c = ap
	P = aq
	goto s
aU:
	b5 = 737
	b6 = 0
	an = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if an != 0 {
		goto a8
	}
	a9 = 0
	q = j
	C = a9
	D = b5
	E = a9
	F = b6
	G = a9
	goto a
aV:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	b4 = 0
	ba = b3
	ao = b4
	ap = j
	aq = b4
	goto X
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	if b7 == 0 {
		b8 = 0
		q = j
		C = b8
		D = b5
		E = an
		F = b6
		G = b8
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = eJ
	ao = -1
	ap = an
	aq = b7
	goto X
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	du = 737
	dv = 0
	fi = Fn2729(m)
	a = m.M
	if fi != 0 {
		dA = p
		dB = dv
		dC = du
		dD = c
		dE = g
		dF = h
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	dw = m.G1
	if p != 0 {
		goto a9
	}
	dx = 29282
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw + dx
	fj = m.G34
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, dw+55781, b+64)
	a = m.M
	W = p
	X = 0
	Y = dv
	Z = du
	aa = c
	ab = g
	ac = h
	goto v
bb:
	e7 = m.G26
	if n == e7 {
		goto aa
	}
	e8 = m.G14
	if n == e8 {
		goto aa
	}
	e9 = m.G5
	if n != e9 {
		goto bc
	}
aa:
	fa = m.G26
	c2 = base.B2i32(n == fa)
bd:
	if c2 == 0 {
		goto be
	}
	c3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[37])))
	fc = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bl, fc)
	a = m.M
	if U == 0 {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		o = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
	o = U
ab:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fh = m.G32
	if fg == fh {
		goto bg
	}
	V = o
	db = -2147483647
	B = 0
	dc = b + 116
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	au = Fn2583(m, V, dc, db)
	a = m.M
	if B == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if au == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		bo = au
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		bo = au
		goto ad
	}
	dm = au
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bo = dm
ad:
	H = e
	I = b
	J = f
	K = bo
	goto m
e:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ae
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
bj:
	bp = g
	bq = h
	br = i
	goto au
aX:
	cf = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cf != 0 {
		d = cf
		ck = s
		goto aZ
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto e
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = Fn2615(m, cg, eO)
	a = m.M
	if eP != 0 {
		goto bk
	}
	bf = 0
	av = bf
	aw = bf
	ax = bf
	ay = 737
	az = c
	aA = g
	aB = h
	goto a7
O:
	*(*int32)(unsafe.Add(a, uint32(bd))) = ce + 1
	be = bd
	goto P
aY:
	if cb <= s {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cd {
		be = bc
		goto P
	}
	bd = bc
	ce = cd
	goto O
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
T:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	e = cG
	f = cH
	goto f
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	p = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if p != 0 {
		goto bm
	}
	dr = 0
	goto Y
ag:
	q = d
	C = 0
	D = 737
	E = c
	F = g
	G = h
	goto a
a1:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bl
	}
	goto ag
R:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cy + 1
	R = cx
	S = bj
	goto S
bn:
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cv + 1
bo:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cw {
		R = at
		S = bi
		goto S
	}
	cx = at
	cy = cw
	bj = bi
	goto R
Q:
	if Q < 3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+107006, b+32)
	a = m.M
	goto ag
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr == 2 {
		goto bn
	}
	Q = cr
	goto Q
bp:
	bh = 0
	cs = 737
	if Q < bh {
		q = d
		C = bh
		D = cs
		E = c
		F = g
		G = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	ct = m.G1
	if Q == 1 {
		goto bq
	}
	cu = 29282
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct + cu
	eX = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ct+55781, b+48)
	a = m.M
	q = d
	C = bh
	D = cs
	E = c
	F = g
	G = h
	goto a
bq:
	cu = 107542
	goto br
bm:
	T = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		dr = 1
		goto Y
	}
	e1 = m.T0[bk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e2 = Fn2728(m, e1, 2)
	a = m.M
	if !(0 <= e2) {
		W = p
		X = k
		Y = T
		Z = 737
		aa = c
		ab = g
		ac = h
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		e = p
		f = T
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		e = p
		f = T
		goto f
	}
	cF = k
	cG = p
	cH = T
	goto T
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
bs:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	A = m.Env.PyObject_VectorcallMethod(m, e6, b+112, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	if A != 0 {
		goto bt
	}
	cV = 0
bu:
	q = z
	C = cV
	D = 738
	E = c
	F = e
	G = f
	goto a
bv:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto aj
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if cU == 0 {
		g = e
		s = ck
		h = f
		goto aW
	}
	goto bb
bt:
	cU = Fn2716(m, z, A)
	a = m.M
	if 0 <= cU {
		goto bv
	}
	cV = A
	goto bu
bc:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto bd
	}
	do = c0
	dp = 739
	goto a6
B:
	dn = 740
	goto a5
be:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dj + 1
bw:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bx
	}
	H = e
	I = b
	J = f
	K = f
	goto m
bf:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto by
	}
	fd = m.G20
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, c5, fe)
	a = m.M
	if ff == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c6 = Fn2594(m, bl)
	a = m.M
	if c6 == 0 {
		goto B
	}
	o = c6
	goto ab
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	V = bm
	db = 2
	B = bn
	dc = b + 112
	goto bh
bx:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		dm = f
		goto bi
	}
	H = e
	I = b
	J = f
	K = f
	goto m
a9:
	dx = 107542
	goto ba
}
func Fn2800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eu, c, bY, ev, bc, bd, bZ, be, b0, bf, ew, ex, b1, ey, ar, b2 int32
	var bg, ez, as, eA, eB, eC, at, b3, b4, au, b5, bh, bi, b6, eD, av int32
	var b7, I, v, b8, w, b9, bj, B, eE, ca, cb, cc, eF, eG, eH, aw int32
	var cd, ce, cf, J, K, eI, cg, eJ, ch, ci, eK, eL, n, cj, ck, eM int32
	var cl, cm, cn, co, cp, eN, eO, cq, cr, cs, ct, eP, ax, cu, eQ, cv int32
	var eR, eS, bk, ay, az, aA, cw, aB, i, L, eT, cx, e, f, h, l int32
	var d, eU, eV, cy, eW, bl, cz, bm, cA, cB, bn, bo, cC, cD, eX, eY int32
	var eZ, bp, cE, cF, k, j, cG, e0, e1, cH, cI, aC, cJ, e2, cK, bq int32
	var cL, cM, N, e3, e4, e5, e6, cN, cO, e7, e8, e9, aD, cP, br, cQ int32
	var bs, cR, cS, O, P, cT, cU, o, cV, cW, fa, bt, r, Q, fb, fc int32
	var cX, cY, cZ, c0, c1, g, b, c2, c3, c4, c5, R, fd, c6, fe, ff int32
	var fg, fh, c7, fi, S, bu, c8, bv, c9, da, db, dc, T, dd, de, bw int32
	var bx, by, fj, fk, bz, df, fl, bA, fm, dg, bB, p, fn, fo, fp, fq int32
	var fr, aE, dh, di, fs, ft, fu, dj, fv, fw, dk, fx, aF, bC, aG, fy int32
	var fz, bD, dl, fA, aH, dm, fB, aI, bE, aJ, fC, dn, fD, bF, fE, aK int32
	var do, fF, dp, fG, aL, bG, aM, dq, fH, dr, fI, bH, fJ, aN, ds, fK int32
	var aO, bI, aP, dt, fL, fM, bJ, fN, aQ, du, bK, q, fO, fP, fQ, fR int32
	var fS, aR, dv, dw, s, dx, fT, fU, bL, U, dy, dz, V, dA, dB, dC int32
	var dD, dE, dF, fV, dG, dH, fW, fX, fY, dI, fZ, dJ, bM, dK, dL, dM int32
	var dN, dO, dP, W, X, t, Y, dQ, bN, bO, bP, bQ, dR, dS, dT, dU int32
	var dV, dW, f0, dX, dY, f1, f2, f3, u, C, D, E, F, G, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, d9, ea int32
	var x, y, a3, a4, a5, a6, a7, a8, a9, z, eb, ec, ed, ee, ef, eg int32
	var bR, bS, bT, bU, bV, bW, bX, eh, ak, A, al, am, an, ao, ei, ej int32
	var ek, el, em, en, eo, ep, ba, eq, er, bb, es, et, ap, aq int32
	var f4 int64
	var f5, f6, H, f7 float64
	_, _, _, _, _, _ = eC, eE, eH, e6, e9, f3
	eu = m.G0
	c = eu - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	bY = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	f4 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f4
	if l3 == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto o
	}
	if bc == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 4120
	eE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto an
	}
	ca = B + 7868
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	if l2 < 1 {
		goto ap
	}
	cb = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	if l2 < 1 {
		goto ar
	}
	cc = B + 29282
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	eF = m.G16
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, B+106922, c)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aw == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cf = m.G1
	Fn2591(m, cf+4097, 1050, cf+2886)
	a = m.M
	ap = c
	aq = 0
h:
	m.G0 = ap + 128
	return aq
I:
	if ak == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ao == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if ba == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(A)+108))
	if bb == 0 {
		ap = A
		aq = an
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < es {
		ap = A
		aq = an
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = et
	if et != 0 {
		ap = A
		aq = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ap = A
	aq = an
	goto h
v:
	eh = m.G1
	Fn2591(m, eh+4097, bV, eh+2886)
	a = m.M
	ak = bR
	A = bS
	al = bT
	am = bU
	an = bW
	ao = bX
	goto I
at:
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = m.G11
	if cp == eN {
		goto au
	}
	eO = m.G13
	if cp != eO {
		goto av
	}
au:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if cq <= 1073741823 {
		goto aw
	}
	aB = 0
	i = n
	L = 0
w:
	eT = m.G5
	cx = 0
	e = cx
	f = cx
	h = aB
	l = eT
	d = K
a:
	if L != 0 {
		goto ax
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eV = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eU != eV {
		goto ay
	}
	if cy <= h {
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(eW+h<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cz < 1073741824 {
		cB = cz
		bn = bl
		goto J
	}
	bo = bl
K:
	k = bo
	j = h + 1
az:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e0 = m.G13
	if cG == e0 {
		goto aA
	}
	e1 = m.G11
	if cG != e1 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cH != 2 {
		N = cH
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cJ {
		cK = cI
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = e2
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cL <= 1073741823 {
		bs = bq
		cR = aC
		cS = cL
		goto M
	}
	O = bq
	P = aC
N:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		g = O
		b = P
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU == 0 {
		cZ = O
		c0 = P
		c1 = k
		goto O
	}
	g = O
	b = P
j:
	if e == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = m.G25
	if R != fd {
		goto aD
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = m.G25
	if c6 != fe {
		goto aE
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(f5, f6) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dA + 1
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dD + 1
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[40])))
	if b == dG {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fW = m.G27
	if dH != fW {
		goto aI
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = fX & 1
R:
	if bM == 0 {
		e = b
		f = g
		h = j
		l = g
		d = b
		goto a
	}
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if dK <= 1073741823 {
		goto aJ
	}
	W = b
	X = g
	t = g
	Y = b
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ + 1
aK:
	ak = Y
	A = c
	al = W
	am = X
	an = t
	ao = t
	goto I
S:
	bR = cl
	bS = c
	bT = cm
	bU = 0
	bV = cn
	bW = w
	bX = co
	goto v
aL:
	J = 0
	K = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if K == J {
		bR = J
		bS = c
		bT = J
		bU = J
		bV = b8
		bW = w
		bX = J
		goto v
	}
	eI = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < cg {
		goto aM
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cg + 1
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	ci = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[41])))
	n = m.Env.PyObject_VectorcallMethod(m, eL, c+112, int32(-2147483645), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	eM = m.G5
	if n != 0 {
		goto at
	}
	cl = K
	cm = ci
	cn = 1062
	co = eM
	goto S
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b8 = 1060
	w = 0
	b9 = m.Env.PyObject_Size(m, I)
	a = m.M
	if b9 != -1 {
		goto aL
	}
	bj = 0
	cl = bj
	cm = bj
	cn = b8
	co = bj
	goto S
F:
	switch l2 + -1 {
	case 0:
		bh = 0
		goto U
	case 1:
		goto aO
	default:
		goto am
	}
o:
	at = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if at == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto g
G:
	bf = 0
	ew = m.G1
	ex = Fn2694(m, l3, l1+l2<<2, c+112, bf, c+104, l2, bc, ew+4120, bf)
	a = m.M
	if ex < bf {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if b1 != 0 {
		bg = b1
		goto aP
	}
	ey = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[42])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ar
	bg = ar
aP:
	if l2 != 0 {
		I = bg
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ez != 0 {
		I = bg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as + 4120
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as + 8549
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = as + 107542
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+106922, c+80)
	a = m.M
	goto o
H:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = be
	goto G
al:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd
	goto H
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bi
	if bh != 0 {
		I = bh
		goto l
	}
	eD = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[42])))
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = av
	I = av
	goto l
aO:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au
	bh = au
	goto U
an:
	ca = B + 8549
	goto ao
ap:
	cb = 1
	goto aq
ar:
	cc = B + 107542
	goto as
m:
	if y == 0 {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if z == 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	bR = a9
	bS = a3
	bT = a4
	bU = a5
	bV = a6
	bW = a7
	bX = a8
	goto v
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		x = aS
		y = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		z = a2
		goto m
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = aS
	y = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	z = a2
	goto m
n:
	if ai == 0 {
		x = Z
		y = aa
		a3 = ab
		a4 = ac
		a5 = ad
		a6 = ae
		a7 = af
		a8 = ag
		a9 = ah
		z = aj
		goto m
	}
	aS = Z
	aT = aa
	aU = ab
	aV = ac
	aW = ad
	aX = ae
	aY = af
	aZ = ag
	a0 = ah
	a1 = ai
	a2 = aj
	goto V
W:
	Z = 0
	aa = d1
	ab = c
	ac = d2
	ad = d3
	ae = d4
	af = w
	ag = d5
	ah = d6
	ai = d7
	aj = d8
	goto n
d:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto X
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	d1 = 0
	d2 = C
	d3 = D
	d4 = 1062
	d5 = E
	d6 = F
	d7 = G
	d8 = 0
	goto W
Y:
	if 1073741823 < bk {
		aB = ay
		i = az
		L = aA
		goto w
	}
	cw = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		aB = ay
		i = az
		L = aA
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aB = ay
	i = az
	L = aA
	goto w
av:
	ct = 0
	eP = m.G5
	ax = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ax != 0 {
		goto aW
	}
	cu = 0
	u = n
	C = ct
	D = cu
	E = eP
	F = K
	G = cu
	goto d
aw:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	cs = 0
	bk = cr
	ay = cs
	az = n
	aA = cs
	goto Y
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eQ)+112))
	eR = m.G5
	if cv == 0 {
		u = n
		C = ct
		D = 0
		E = eR
		F = K
		G = ax
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = eS
	ay = -1
	az = ax
	aA = cv
	goto Y
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto aa
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	dV = 0
	dW = 1062
	f0 = Fn2729(m)
	a = m.M
	if f0 != 0 {
		d1 = r
		d2 = e
		d3 = f
		d4 = dW
		d5 = l
		d6 = d
		d7 = i
		d8 = dV
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dS
	dX = m.G1
	if r != 0 {
		goto aX
	}
	dY = 29282
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dX + dY
	f1 = m.G34
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, dX+55781, c+64)
	a = m.M
	Z = 0
	aa = r
	ab = c
	ac = e
	ad = f
	ae = dW
	af = w
	ag = l
	ah = d
	ai = i
	aj = dV
	goto n
C:
	dR = 0
	Z = dR
	aa = dR
	ab = c
	ac = b
	ad = g
	ae = bN
	af = w
	ag = bO
	ah = bP
	ai = i
	aj = bQ
	goto n
ab:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = dM
	X = dN
	t = dO
	Y = dP
	goto k
i:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		W = e
		X = f
		t = l
		Y = d
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF == 0 {
		dM = e
		dN = f
		dO = l
		dP = d
		goto ab
	}
	W = e
	X = f
	t = l
	Y = d
	goto k
ax:
	cC = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cC != 0 {
		k = cC
		j = h
		goto az
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto i
	}
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn2615(m, cD, eY)
	a = m.M
	if eZ != 0 {
		goto aZ
	}
	bp = 0
	aS = bp
	aT = bp
	aU = c
	aV = e
	aW = f
	aX = 1062
	aY = w
	aZ = l
	a0 = d
	a1 = i
	a2 = bp
	goto V
J:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cB + 1
	bo = bn
	goto K
ay:
	if cy <= h {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+16+h<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		bo = bm
		goto K
	}
	cB = cA
	bn = bm
	goto J
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
O:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	g = cZ
	b = c0
	goto j
aB:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o == 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	r = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if r != 0 {
		goto a0
	}
	dS = 0
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cS + 1
	O = bs
	P = cR
	goto N
a1:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cP + 1
a2:
	br = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cQ {
		O = br
		P = aD
		goto N
	}
	bs = br
	cR = aD
	cS = cQ
	goto M
L:
	if N < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	e3 = m.G1
	e4 = m.G34
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, e3+107006, c+32)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cM == 2 {
		goto a1
	}
	N = cM
	goto L
a3:
	if N < 0 {
		u = k
		C = e
		D = f
		E = l
		F = d
		G = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	cN = m.G1
	if N == 1 {
		goto a4
	}
	cO = 29282
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cN + cO
	e7 = m.G34
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cN+55781, c+48)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
a4:
	cO = 107542
	goto a5
a0:
	Q = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		dS = 1
		goto Z
	}
	fb = m.T0[bt].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fc = Fn2728(m, fb, 2)
	a = m.M
	if !(0 <= fc) {
		Z = Q
		aa = r
		ab = c
		ac = e
		ad = f
		ae = 1062
		af = w
		ag = l
		ah = d
		ai = i
		aj = o
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		g = Q
		b = r
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY != 0 {
		g = Q
		b = r
		goto j
	}
	cZ = Q
	c0 = r
	c1 = o
	goto O
f:
	if V == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
ad:
	V = int32(uint32(dz) >> 31)
	goto f
D:
	if U == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if S&2 != 0 {
		goto a6
	}
	dy = U
a7:
	dz = dy
	goto ad
E:
	bN = 1063
	bO = l
	bP = d
	bQ = bL
	goto C
a8:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = fT - fU
	goto D
ae:
	V = int32(uint32(dj) >> 31)
	goto f
c:
	dx = 0
	if s < dx {
		bL = dx
		goto E
	}
	V = s
	goto f
e:
	bK = 0
	q = m.Env.PyObject_RichCompare(m, b, d, bK)
	a = m.M
	if q == bK {
		bL = bK
		goto E
	}
	fO = m.G26
	if q == fO {
		goto af
	}
	fP = m.G14
	if q == fP {
		goto af
	}
	fQ = m.G5
	if q != fQ {
		goto a9
	}
af:
	fR = m.G26
	aR = base.B2i32(q == fR)
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dv {
		s = aR
		goto c
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	if dw != 0 {
		s = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = aR
	goto c
aD:
	fh = m.G27
	if R != fh {
		goto bb
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = m.G27
	if c7 != fi {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != bu {
		goto bd
	}
	T = int32(uint32(S) >> 3)
be:
	if T == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if T == 1 {
		goto a8
	}
	dd = T << 2
	de = 8
	bw = T
	bx = b + dd + de
	by = d + dd + de
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(bx)))
	fk = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = fj - fk
	if uint32(bw) < 2 {
		U = bz
		goto D
	}
	df = -4
	if bz == 0 {
		bw = bw + -1
		bx = bx + df
		by = by + df
		goto bf
	}
	U = bz
	goto D
aE:
	ff = m.G27
	if c6 != ff {
		goto e
	}
	fg = Fn2719(m, b, d)
	a = m.M
	s = fg
	goto c
bb:
	fs = m.G33
	if R != fs {
		goto bg
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G33
	if ft != fu {
		goto e
	}
	dj = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if dj != -1 {
		goto ae
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ae
	}
	bN = 1063
	bO = l
	bP = d
	bQ = 0
	goto C
bc:
	fl = m.G25
	if c7 != fl {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bA) {
		goto bh
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(H, base.F64_convert_i32_s(fm*(1-bA&3))) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bd:
	c8 = 3
	bv = S & c8
	c9 = bu & c8
	if !(uint32(bv) <= uint32(c9)) {
		V = 1
		goto f
	}
	if !(uint32(c9) <= uint32(bv)) {
		V = 0
		goto f
	}
	da = 3
	db = int32(uint32(S) >> (uint(da) % 32))
	dc = (db - int32(uint32(bu)>>(uint(da)%32))) * (1 - bv)
	if dc != 0 {
		dz = dc
		goto ad
	}
	T = db
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(H)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_gt(H, float64(0)) == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bi:
	dg = bA & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(dg) {
		goto b
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		e = b
		f = g
		h = j
		goto a
	}
bk:
	bB = 0
	p = m.Env.PyObject_RichCompare(m, b, d, bB)
	a = m.M
	if p == bB {
		bL = bB
		goto E
	}
	fn = m.G26
	if p == fn {
		goto ag
	}
	fo = m.G14
	if p == fo {
		goto ag
	}
	fp = m.G5
	if p != fp {
		goto bl
	}
ag:
	fq = m.G26
	aE = base.B2i32(p == fq)
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		s = aE
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = aE
	goto c
bj:
	if dg == 0 {
		e = b
		f = g
		h = j
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bk
bl:
	fr = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aE = fr
	goto bm
bg:
	fw = m.G42
	if R != fw {
		goto bn
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G42
	if dk != fx {
		goto bo
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF < bC {
		goto bp
	}
	aG = bC
bq:
	if aG != 0 {
		goto br
	}
	if aF != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bn:
	fF = m.G38
	if R != fF {
		goto e
	}
	if b == d {
		e = b
		f = g
		h = j
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = m.G38
	if dp != fG {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL < bG {
		goto bt
	}
	aM = bG
bu:
	if aM != 0 {
		goto bv
	}
	if aL != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bo:
	fB = m.G38
	if dk != fB {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI < bE {
		goto bw
	}
	aJ = bE
bx:
	if aJ != 0 {
		goto by
	}
	if aI != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
br:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bD = fy - fz
	if aG < 2 {
		aH = bD
		goto ah
	}
	if bD != 0 {
		aH = bD
		goto ah
	}
	dl = 16
	fA = m.Env.Memcmp(m, b+dl, d+dl, aG)
	a = m.M
	aH = fA
ah:
	if aH != 0 {
		goto bz
	}
	dm = aF - bC
bA:
	if 0 <= dm {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bp:
	aG = aF
	goto bq
bz:
	dm = aH
	goto bA
by:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	bF = fC - fD
	if aJ < 2 {
		aK = bF
		goto ai
	}
	if bF != 0 {
		aK = bF
		goto ai
	}
	fE = m.Env.Memcmp(m, b+16, dn, aJ)
	a = m.M
	aK = fE
ai:
	if aK != 0 {
		goto bB
	}
	do = aI - bE
bC:
	if 0 <= do {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bw:
	aJ = aI
	goto bx
bB:
	do = aK
	goto bC
bs:
	fK = m.G42
	if dp != fK {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO < bI {
		goto bD
	}
	aP = bI
bE:
	if aP != 0 {
		goto bF
	}
	if aO != 0 {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	bH = fH - fI
	if aM < 2 {
		aN = bH
		goto aj
	}
	if bH != 0 {
		aN = bH
		goto aj
	}
	fJ = m.Env.Memcmp(m, dq, dr, aM)
	a = m.M
	aN = fJ
aj:
	if aN != 0 {
		goto bG
	}
	ds = aL - bG
bH:
	if 0 <= ds {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bt:
	aM = aL
	goto bu
bG:
	ds = aN
	goto bH
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bJ = fL - fM
	if aP < 2 {
		aQ = bJ
		goto ak
	}
	if bJ != 0 {
		aQ = bJ
		goto ak
	}
	fN = m.Env.Memcmp(m, dt, d+16, aP)
	a = m.M
	aQ = fN
ak:
	if aQ != 0 {
		goto bI
	}
	du = aO - bI
bJ:
	if 0 <= du {
		e = b
		f = g
		h = j
		goto a
	}
	goto b
bD:
	aP = aO
	goto bE
bI:
	du = aQ
	goto bJ
a9:
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aR = fS
	goto ba
a6:
	dy = 0 - U
	goto a7
aI:
	fY = m.G25
	if dH == fY {
		f7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bM = base.F64_eq(f7, float64(0))
		goto R
	}
	dI = 0
	fZ = m.Env.PyObject_RichCompare(m, b, dG, int32(2))
	a = m.M
	dJ = Fn2717(m, fZ)
	a = m.M
	if dI <= dJ {
		bM = dJ
		goto R
	}
	bN = 1066
	bO = g
	bP = b
	bQ = dI
	goto C
aJ:
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		W = b
		X = g
		t = g
		Y = b
		goto k
	}
	dM = b
	dN = g
	dO = g
	dP = b
	goto ab
aX:
	dY = 107542
	goto aY
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn4184(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn4199(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G35
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn4187(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 11586
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G23
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G23
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G23
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 11580
	goto r
s:
	ad = 11618
	goto t
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aW, b, aX, aY, c, R, aZ, d, a0, a1, a2, a3, S, a4, T, C int32
	var U, D, E, V, W, F, X, a5, l, Y, G, H, Z, a6, aa, I int32
	var g, a7, a8, a9, t, J, ab, K, ac, ba, ad, L, ae, bb, af, n int32
	var N, bc, u, bd, ag, ah, ai, v, aj, ak, be, al, bf, am, bg, bh int32
	var bi, an, bj, bk, bl, e, ao, ap, bm, aq, bn, ar, bo, bp, bq, as int32
	var br, bs, bt, bu, at, bv, f, au, av, h, aw, ax, bw, O, w, ay int32
	var az, bx, by, o, aA, bz, aB, aC, bA, i, bB, bC, bD, aD, aE, aF int32
	var bE, aG, bF, bG, bH, bI, bJ, x, bK, P, aH, aI, bL, bM, bN, bO int32
	var y, aJ, aK, bP, bQ, bR, bS, aL, aM, bT, Q, j, p, aN, aO, aP int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, q, r, z, b2, A, aQ, aR, B int32
	var b3, k, b4, b5, b6, aS, aT, aU, aV, s int32
	_, _, _, _ = bl, by, bY, b2
	aW = m.G0
	b = aW - 64
	m.G0 = b
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aY)
	if aX == 0 {
		goto D
	}
	Fn4184(m, l0)
	a = m.M
b:
	s = 0
f:
	m.G0 = b + 64
	return s
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		u = 1
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto r
	}
	T = 1
	if l1 == d {
		l = T
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if C == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 <= U {
		goto G
	}
	Y = 0
H:
	u = Y
i:
	if l5 == 0 {
		goto s
	}
	if u == 0 {
		goto s
	}
	bd = Fn4199(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == ai {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if 0 <= bd {
		goto h
	}
a:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	b3 = Fn4187(m, l0, B, b+32, B)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch b3 {
	case 0:
		goto I
	case 1:
		s = k
		goto f
	default:
		goto b
	}
u:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto b
h:
	bE = m.G5
	if l3 == bE {
		x = 0
		goto l
	}
	aG = 0
	if l3 == aG {
		x = aG
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bG = m.G28
	if bF == bG {
		x = l3
		goto l
	}
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+68227)
	a = m.M
	goto a
j:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	u = bc
	goto i
r:
	if S&67108864 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= G {
		goto J
	}
	N = 0
v:
	u = N
	goto i
c:
	Y = l
	goto H
F:
	F = l1
K:
	if F == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if X != d {
		F = X
		goto K
	}
	l = T
	goto c
G:
	D = C + 16
	E = U + -1
M:
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	W = base.B2i32(V == d)
	if V == d {
		l = W
		goto c
	}
	if E != 0 {
		D = D + 4
		E = E + -1
		goto M
	}
	l = W
	goto c
L:
	a5 = m.G23
	l = base.B2i32(d == a5)
	goto c
J:
	H = d + 16
	Z = G
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if l1 == a6 {
		goto O
	}
	aa = Z + -1
	if aa != 0 {
		H = H + 4
		Z = aa
		goto N
	}
	I = 0
P:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+I<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a9&64 == 0 {
		goto d
	}
	t = 1
	if l1 == g {
		n = t
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if J == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ab < 1 {
		goto d
	}
	K = J + 16
	ac = ab
R:
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if ba == g {
		n = t
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	K = K + 4
	ac = ad
	goto R
O:
	N = 1
	goto v
e:
	N = n
	goto v
S:
	n = 0
	goto e
d:
	af = I + 1
	if af != G {
		I = af
		goto P
	}
	goto S
Q:
	L = l1
T:
	if L == 0 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if ae != g {
		L = ae
		goto T
	}
	n = t
	goto e
U:
	bb = m.G23
	if g == bb {
		n = t
		goto e
	}
	goto d
s:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	if al != bf {
		goto V
	}
	am = Fn4193(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	h = am
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if h == 0 {
		goto W
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bw)
	s = h
	goto f
X:
	Fn4188(m, l0)
	a = m.M
	goto h
V:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4193(m, bi, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		h = an
		goto g
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto X
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	s = aq
	goto f
Y:
	if l4 == 0 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if ar != 0 {
		goto aa
	}
	bo = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		h = f
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		h = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto ab
	}
	at = 1
ac:
	bv = Fn4163(m, e, b+32|4, at+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = bv
	goto m
aa:
	bp = m.G1
	bq = m.Env.Py_EnterRecursiveCall(m, bp+14230)
	a = m.M
	if bq != 0 {
		goto y
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		f = as
		goto m
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br != 0 {
		goto y
	}
	bs = m.G1
	bt = m.G24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+53211)
	a = m.M
y:
	f = 0
	goto m
ab:
	at = 2
	goto ac
W:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	by = Fn4200(m, bx, b+32)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = 0
	bz = Fn4187(m, l0, o, b+60, aA)
	a = m.M
	if o == aA {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bA)
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch bz {
	case 0:
	case 1:
		s = i
		goto f
	default:
		goto b
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[43])))
	aD = 0
	Fn4191(m, i, base.B2i32(bC == bD), aD)
	a = m.M
	if i == aD {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF == 0 {
		aV = i
		goto u
	}
	goto b
l:
	bK = m.G5
	if l2 == bK {
		goto ad
	}
	P = l2
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if aI&1073741824 == 0 {
		goto af
	}
	if P != 0 {
		goto ag
	}
	q = l1
	r = 0
	z = aH
p:
	m.Env.PyErr_SetObject(m, z, q)
	a = m.M
	if x == 0 {
		goto ah
	}
	b2 = m.Env.PyException_SetTraceback(m, q, x)
	a = m.M
ah:
	if r == 0 {
		goto a
	}
	A = r
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
ad:
	P = 0
	goto ae
af:
	if -1 < aI {
		goto z
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bO&64 == 0 {
		goto z
	}
	if P == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if aJ&1073741824 == 0 {
		aL = aJ
		goto A
	}
	aK = 0
	if y != l1 {
		goto ak
	}
	q = l2
	r = aK
	z = l1
	goto p
ag:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+61735)
	a = m.M
	goto a
z:
	bZ = m.G1
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+48074)
	a = m.M
	goto a
q:
	p = m.Env.PyObject_Call(m, l1, j, int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if p == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if bU&64 == 0 {
		goto al
	}
	q = p
	r = p
	z = l1
	goto p
C:
	if Q == 0 {
		goto a
	}
	j = Q
	goto q
A:
	if aL&67108864 == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aM {
		j = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM + 1
	j = l2
	goto q
an:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	aL = bS
	goto A
aj:
	bQ = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	Q = bQ
	goto C
ak:
	bP = m.Env.PyObject_IsSubclass(m, y, l1)
	a = m.M
	switch bP + 1 {
	case 0:
		goto a
	case 1:
		goto an
	default:
		q = l2
		r = aK
		z = y
		goto p
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bT = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	Q = bT
	goto C
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	bV = m.G1
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, bV+97092, b)
	a = m.M
	A = p
	goto ai
I:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	aS = 0
	Fn4191(m, k, base.B2i32(b5 == b6), aS)
	a = m.M
	if k == aS {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto b
	}
	aV = k
	goto u
}
func Fn4199(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	if h != A {
		goto e
	}
	B = Fn4182(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn4182(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	if h == H {
		I = Fn4202(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	if h == K {
		L = Fn4203(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn4163(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G35
	k = Fn4207(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G15
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G35
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+11618)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G23
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G23
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G23
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G23
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G23
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G35
	k = Fn4208(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G15
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G35
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+11618)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G23
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G23
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G23
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G23
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G23
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+16658)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn4209(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7271
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+59296, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+107133)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn4193(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+16658)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn4209(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 65178
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+59296, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+107047)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 5348
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G63
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G35
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+11580)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn4193(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G23
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G23
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G23
	c = base.B2i32(d == aI)
	goto a
}
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, dy, b, c, dz, dA, au, a0, dB, dC, dD, a1, dE, av, dF, F int32
	var a2, a3, dG, dH, dI, a4, s, a5, dJ, a6, a7, a8, C, a9, aw, dK int32
	var dL, ba, bb, bc, bd, dM, ax, dN, G, be, bf, dO, dP, dQ, bg, t int32
	var dR, bh, bi, bj, p, bk, ay, dS, dT, bl, bm, bn, bo, dU, dV, bp int32
	var bq, W, dW, br, bs, az, dX, dY, bt, bu, bv, H, bw, dZ, d0, bx int32
	var by, X, d1, bz, bA, aA, d2, d3, d4, i, aB, d5, d6, bB, Y, d7 int32
	var aC, bC, aD, bD, bE, aE, aF, d8, bF, Z, bG, d9, ea, eb, bH, bI int32
	var aa, ec, bJ, d, bK, ed, ee, bL, bM, ab, bN, ef, bO, aG, bP, bQ int32
	var I, ac, eg, eh, ei, ej, bR, bS, bT, ek, el, em, ad, bU, aH, bV int32
	var aI, bW, bX, J, K, bY, bZ, b0, n, b1, b2, en, aJ, r, L, b3 int32
	var b4, b5, b6, b7, b8, eo, b9, ca, ep, eq, er, cb, es, et, cc, cd int32
	var ce, cf, cg, N, O, ae, ch, ci, af, cj, ck, cl, eu, ev, cm, aK int32
	var aL, D, ew, ex, ey, o, cn, co, ez, eA, P, cp, ag, cq, eB, cr int32
	var eC, eD, eE, cs, ah, ct, cu, cv, cw, cx, aM, q, aN, cy, eF, ai int32
	var eG, cz, cA, aj, eH, ak, cB, cC, cD, aO, eI, eJ, aP, eK, aQ, aR int32
	var cE, eL, al, Q, aS, cF, eM, cG, eN, am, cH, cI, cJ, cK, cL, cM int32
	var cN, R, S, T, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, U, eO int32
	var eP, cX, an, eQ, aT, cY, aU, cZ, aV, c0, aW, eR, c1, c2, eS, eT int32
	var eU, c3, c4, c5, c6, c7, c8, c9, ao, da, db, dc, eV, eW, dd, u int32
	var de, eX, eY, eZ, aX, aY, df, dg, dh, V, aZ, di, e0, dj, e1, ap int32
	var dk, dl, e, f, g, h, v, w, x, y, dm, dn, z, A, B, do int32
	var dp, j, l, aq, dq, dr, ar, ds, dt, du, dv, e2, dw, dx, E, as int32
	_, _, _, _ = ej, em, er, ey
	at = 0
	dy = m.G0
	b = dy - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		as = at
	}
l:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	as = E
	goto l
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e2 != 0 {
		goto af
	}
	E = 0
	goto c
x:
	j = 0
	l = 983
	goto b
y:
	j = 0
	l = 986
	goto b
g:
	if B == 0 {
		j = z
		l = A
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		j = z
		l = A
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		j = z
		l = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = z
	l = A
	goto b
e:
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		z = v
		A = w
		B = y
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		z = v
		A = w
		B = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = v
	A = w
	B = y
	goto g
a:
	if g == 0 {
		z = e
		A = f
		B = h
		goto g
	}
	v = e
	w = f
	x = g
	y = h
	goto e
h:
	if U != 0 {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eO != eP {
		goto ah
	}
	if cX <= an {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eQ+an<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cY < 1073741824 {
		aV = aT
		c0 = cY
		goto z
	}
	aW = aT
A:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + 1
	c9 = aW
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	if ao == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dc = 0
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = m.Env.PySequence_Contains(m, eV, eW)
	a = m.M
	if dc <= dd {
		goto aj
	}
	e = dc
	f = 991
	g = k
	h = 0
	goto a
B:
	cW = 0
	v = cW
	w = cU
	x = cV
	y = cW
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	e = cR
	f = cS
	g = i
	h = cT
	goto a
f:
	cO = 0
	cP = R
	cQ = S
	cR = cO
	cS = T
	cT = cO
	goto C
D:
	cy = 0
	eF = Fn4957(m, q, aM, b+52, b+44, b+48, aN)
	a = m.M
	switch eF + 1 {
	case 0:
		e = cy
		f = 1000
		g = q
		h = cy
		goto a
	case 1:
		goto ak
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eG
	if ai == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	if aj == ak {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	aO = 1001
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eJ = m.Env.PyObject_Size(m, eI)
	a = m.M
	switch eJ + 1 {
	case 0:
		e = ak
		f = aO
		g = q
		h = cD
		goto a
	default:
	case 2:
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cE {
		al = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cE + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = eL
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		goto am
	}
	e = ak
	f = aO
	g = q
	h = 0
	goto a
d:
	if aB != 0 {
		goto an
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d5 != d6 {
		goto ao
	}
	if bB <= Y {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d7+Y<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bC < 1073741824 {
		bE = bC
		aE = aC
		goto G
	}
	aF = aC
H:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8 + 1
	d = aF
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G13
	if bK == ed {
		goto aq
	}
	ee = m.G11
	if bK != ee {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		I = bL
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		bO = bM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = ef
as:
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP <= 1073741823 {
		aI = aG
		bW = bP
		bX = ab
		goto J
	}
	J = aG
	K = ab
K:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		N = J
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		ce = J
		cf = d
		cg = K
		goto L
	}
	N = J
	O = K
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if ae == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	if af == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cl = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = m.Env.PySequence_Contains(m, eu, ev)
	a = m.M
	if cl <= cm {
		goto at
	}
	R = cl
	S = 0
	T = 998
	goto f
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	if l2 == aA {
		goto au
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = d4
	q = bA
	aN = d3
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = 0
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto av
	}
	j = bu
	l = 996
	goto b
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	if l2 == az {
		goto aw
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = bs
	U = dY
	goto h
ac:
	dA = m.G5
	if l2 == dA {
		goto ax
	}
	au = 0
	a0 = 980
	if l2 == au {
		j = au
		l = a0
		goto b
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+38944)
	a = m.M
	j = au
	l = a0
	goto b
ax:
	a1 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	dF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dE, av, dF)
	a = m.M
	if F == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		s = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	s = F
N:
	a5 = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = m.Env.PyObject_IsInstance(m, dJ, s)
	a = m.M
	if a6 != -1 {
		goto az
	}
	v = 0
	w = 983
	x = s
	y = a5
	goto e
ay:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a3, dH)
	a = m.M
	if dI == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn4666(m, av)
	a = m.M
	if a4 == 0 {
		goto x
	}
	s = a4
	goto N
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if a6 == 0 {
		goto aB
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	ba = m.Env.PyObject_VectorcallMethod(m, dL, b+56, int32(-2147483647), aw)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if ba != 0 {
		bt = ba
		goto M
	}
	j = aw
	l = 985
	goto b
aB:
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[51])))
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[54])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if G == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		t = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	t = G
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = m.Env.PyObject_IsInstance(m, dR, t)
	a = m.M
	if bh != -1 {
		goto aE
	}
	v = 0
	w = 986
	x = t
	y = a5
	goto e
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bf, dP)
	a = m.M
	if dQ == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn4666(m, ax)
	a = m.M
	if bg == 0 {
		goto y
	}
	t = bg
	goto Q
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
aH:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bl = m.Env.PyObject_VectorcallMethod(m, dT, b+56, int32(-2147483647), ay)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto S
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bl != 0 {
		bt = bl
		goto M
	}
	j = ay
	l = 988
	goto b
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G11
	if bo == dU {
		goto aI
	}
	dV = m.G13
	if bo != dV {
		goto aJ
	}
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aK:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	k = p
	U = bq
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	W = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if W == 0 {
		j = 0
		l = 990
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if br != 0 {
		k = W
		U = br
		goto h
	}
	cU = 990
	cV = W
	goto B
aw:
	e = az
	f = 992
	g = bs
	h = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = m.G11
	if bw == dZ {
		goto aL
	}
	d0 = m.G13
	if bw != d0 {
		goto aM
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
aN:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	i = H
	aB = by
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	X = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if X == 0 {
		j = bu
		l = 997
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	if bz != 0 {
		i = X
		aB = bz
		goto d
	}
	cU = 997
	cV = X
	goto B
au:
	e = aA
	f = 1001
	g = bA
	h = 0
	goto a
u:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = m.Env.PyDict_Size(m, aa)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aM = ec
	q = aa
	aN = 1
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto u
an:
	bF = m.T0[aB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bF != 0 {
		d = bF
		goto ap
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == Z {
		goto u
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn4694(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aP
	}
	v = 0
	w = 997
	x = i
	y = Z
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
	aF = aE
	goto H
ao:
	if bB <= Y {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+16+Y<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		aF = aD
		goto H
	}
	bE = bD
	aE = aD
	goto G
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	N = ce
	O = cg
	goto j
ar:
	b0 = 997
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aQ
	}
	R = 0
	S = d
	T = b0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
	J = aI
	K = bX
	goto K
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		J = aH
		K = ad
		goto K
	}
	aI = aH
	bW = bV
	bX = ad
	goto J
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if I < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eg = m.G1
	eh = m.G34
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+107006, b)
	a = m.M
	e = ac
	f = 997
	g = i
	h = 0
	goto a
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aR
	}
	I = bQ
	goto I
aT:
	bR = 997
	if !(0 <= I) {
		e = ac
		f = bR
		g = i
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bS = m.G1
	if I == 1 {
		goto aU
	}
	bT = 29282
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G34
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+55781, b+16)
	a = m.M
	e = ac
	f = bR
	g = i
	h = 0
	goto a
aU:
	bT = 107542
	goto aV
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(en)+112))
	r = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if r != 0 {
		goto aW
	}
	b3 = 0
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	b7 = 0
	b8 = 997
	eo = Fn4931(m)
	a = m.M
	if eo != 0 {
		e = b7
		f = b8
		g = i
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b9 = m.G1
	if r != 0 {
		goto aY
	}
	ca = 29282
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+55781, b+32)
	a = m.M
	e = b7
	f = b8
	g = i
	h = r
	goto a
a0:
	cb = 0
	es = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	et = Fn4934(m, es, 2)
	a = m.M
	if et < cb {
		cP = L
		cQ = cb
		cR = n
		cS = b0
		cT = r
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		N = L
		O = r
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		N = L
		O = r
		goto j
	}
	ce = L
	cf = n
	cg = r
	goto L
aW:
	L = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if L != 0 {
		goto a0
	}
	b3 = 1
	goto aX
aY:
	ca = 107542
	goto aZ
at:
	if cm != 0 {
		goto d
	}
	aK = 999
	aL = 0
	D = m.Env.PyList_New(m, aL)
	a = m.M
	if D == 0 {
		R = aL
		S = 0
		T = aK
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = m.Env.PyDict_SetDefaultRef(m, ew, ex, D, b+56)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		R = aL
		S = D
		T = aK
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G11
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ez != eA {
		goto a1
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cp <= ag {
		goto X
	}
	if ag <= cp>>1 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag + 1
	eB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+ag<<2))) = P
k:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto k
Y:
	R = o
	S = ct
	T = aK
	goto f
a1:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cs = 0
	ah = m.Env.PyObject_VectorcallMethod(m, eE, b+56, int32(-2147483646), cs)
	a = m.M
	if ah != 0 {
		goto a3
	}
	ct = cs
	goto Y
X:
	cr = 0
	eC = m.Env.PyList_Append(m, o, P)
	a = m.M
	if eC < cr {
		ct = cr
		goto Y
	}
	goto k
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		E = cL
		goto c
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	E = cN
	goto c
al:
	aP = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = Fn4965(m, eK, aP, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	if aQ != 0 {
		al = aQ
		goto E
	}
	e = 0
	f = aO
	g = q
	h = aP
	goto a
am:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cF {
		cG = aS
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF + 1
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = eM
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	as = Q
	goto l
a5:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = de + 1
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eX
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, eZ, b+56, int32(-2147483646), aX)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dh = 992
	if aY != 0 {
		goto a7
	}
	e = aX
	f = dh
	g = k
	h = 0
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		E = c6
		goto c
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	E = c8
	goto c
ag:
	c1 = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if c1 != 0 {
		c9 = c1
		goto ai
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto i
	}
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = Fn4694(m, c2, eT)
	a = m.M
	if eU != 0 {
		goto a8
	}
	c3 = 0
	e = c3
	f = 990
	g = k
	h = c3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
	aW = aV
	goto A
ah:
	if cX <= an {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+16+an<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		aW = aU
		goto A
	}
	aV = aU
	c0 = cZ
	goto z
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aj:
	if dd != 0 {
		goto h
	}
	goto a5
a7:
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	if V == 0 {
		e = aX
		f = dh
		g = k
		h = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		dj = aZ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = e0
a9:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = V
	goto l
af:
	dw = 0
	Fn4949(m, dw)
	a = m.M
	dx = m.G1
	Fn4659(m, dx+28632, l, dx+1823)
	a = m.M
	E = dw
	goto c
}
func Fn6313(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6314(m, b)
	a = m.M
	return c
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, bj, dI, ac, bk, aJ, bl, aK, bm, dJ, dK, aL, bn, aM, bo int32
	var ad, dL, dM, dN, dO, dP, bp, aN, aO, bq, dQ, br, bs, aP, K, L int32
	var dR, dS, dT, dU, bt, T, l, bu, bv, bw, dV, dW, bx, by, ae, bz int32
	var dX, bA, aQ, bB, d, aR, bC, af, ag, ah, h, c, p, o, dY, dZ int32
	var bD, d0, aS, bE, aT, bF, aU, bG, aV, bH, bI, d1, d2, d3, bJ, bK int32
	var bL, bM, e, x, bN, bO, bP, d4, aW, d5, U, bQ, bR, d6, d7, d8 int32
	var bS, q, d9, bT, ea, bU, eb, ec, y, bV, bW, bX, bY, bZ, b0, N int32
	var V, g, b1, ed, b2, aX, ee, b3, ef, eg, i, eh, b4, ei, ej, ek int32
	var b5, el, em, b6, en, b7, b8, b9, z, ca, cb, eo, ep, aY, aZ, cc int32
	var cd, eq, ai, aj, W, a0, a1, v, er, a2, A, es, ce, a3, cf, a4 int32
	var cg, et, B, C, D, ch, ci, cj, ck, eu, ev, ew, ex, E, ey, cl int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ak, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, O, cA, cB, cC, cD, a5, j int32
	var k, al, eJ, r, cE, cF, F, cG, cH, cI, eK, cJ, eL, cK, eM, eN int32
	var f, eO, eP, eQ, eR, cL, cM, G, cN, cO, X, eS, a6, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, a7, cZ, c0, c1, c2, c3, w, c4, eT int32
	var eU, eV, c5, eW, eX, Y, c6, c7, c8, c9, da, db, dc, am, an, dd int32
	var de, H, df, dg, P, Q, R, a8, a9, ao, ap, aq, ar, as, at, I int32
	var J, au, S, av, aw, ax, dh, di, dj, dk, dl, dm, ba, bb, dn, bc int32
	var ay, do, dp, az, dq, dr, ds, bd, be, aA, bf, bg, eY, aB, bh, bi int32
	var aC, aD, dt, s, n, t, u, du, dv, dw, dx, aE, dy, dz, aF, dA int32
	var dB, Z, aG, eZ, e0, e1, aH, dC, dD, aI, dE, dF, dG, aa, ab int32
	var e2 int64
	_, _, _ = dN, ek, e1
	dH = m.G0
	b = dH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bj = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	e2 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	if l3 == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto d
	}
	if ac == 0 {
		goto K
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto L
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 14795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 29282
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+106922, b+16)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI == 0 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dG = m.G1
	Fn8164(m, dG+14779, 365, dG+1010)
	a = m.M
	aa = b
	ab = 0
f:
	m.G0 = aa + 112
	return ab
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 14795
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 29282
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aG+106922, b+48)
	a = m.M
	goto d
ar:
	Z = K + 2
	goto a
as:
	Z = K + 3
	goto a
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 1
at:
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dV = m.G11
	if bw == dV {
		goto au
	}
	dW = m.G13
	if bw != dW {
		goto av
	}
au:
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		by = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	by = 0
aw:
	bB = 0
	d = T
	aR = by
ax:
	bC = 0
	af = bB
	ag = bC
	ah = l
	h = bC
m:
	c = ah
	p = af
	o = ag
n:
	if aR != 0 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY != dZ {
		goto az
	}
	if bD <= p {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d0+p<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bE < 1073741824 {
		aU = aS
		bG = bE
		goto M
	}
	aV = aS
N:
	e = aV
	x = p + 1
aA:
	if o == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bP = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[60])))
	aW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aW, d5)
	a = m.M
	if U == 0 {
		goto aB
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		q = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ + 1
	q = U
O:
	d9 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[62])))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bU == 0 {
		goto aC
	}
	eb = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, q, bT)
	a = m.M
	y = eb
aD:
	bV = 369
	if y != 0 {
		goto aE
	}
	P = 0
	Q = q
	R = bV
b:
	I = P
	J = Q
	au = e
	S = d
	av = c
	aw = R
	ax = h
p:
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dh {
		goto P
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = di
	if di != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if J == 0 {
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	ba = au
	bb = av
	dn = aw
	bc = ax
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto t
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	ds = m.G1
	Fn8164(m, ds+14779, dn, ds+1010)
	a = m.M
	bd = 0
	if bb == bd {
		s = ba
		n = b
		t = bd
		u = bc
		goto c
	}
	be = ba
	aA = bb
	bf = bd
	bg = bc
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = be
	bh = eY
	bi = aA
	aC = bf
	aD = bg
aG:
	if 1073741823 < bh {
		s = aB
		n = b
		t = aC
		u = aD
		goto c
	}
	dt = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dt
	if dt != 0 {
		s = aB
		n = b
		t = aC
		u = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	s = aB
	n = b
	t = aC
	u = aD
c:
	if s == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aE == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if aF == 0 {
		aa = n
		ab = t
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		aa = n
		ab = t
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		aa = n
		ab = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aa = n
	ab = t
	goto f
R:
	bp = (2 - l2) & 3
	if bp == 0 {
		aP = l2
		goto aH
	}
	aN = l2
	aO = b + 88 + l2<<2
	bq = bp
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dQ == 0 {
		Z = aN
		goto a
	}
	br = aN + 1
	bs = bq + -1
	if bs != 0 {
		aN = br
		aO = aO + 4
		bq = bs
		goto aI
	}
	aP = br
aH:
	if uint32(l2+1) < 3 {
		goto g
	}
	K = aP
	L = b + 88 + aP<<2
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if dR == 0 {
		Z = K
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if dS != 0 {
		goto aK
	}
	Z = K + 1
	goto a
ao:
	dO = m.G1
	dP = Fn8358(m, l3, bk, b+72, b+88, l2, ac, dO+14795)
	a = m.M
	if dP < 0 {
		goto d
	}
	goto R
K:
	if l2 != 2 {
		goto aq
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	goto g
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	dJ = m.G1
	dK = Fn8358(m, l3, bk, b+72, b+88, l2, ac, dJ+14795)
	a = m.M
	if dK < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto R
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bl + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	goto L
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if dT == 0 {
		goto ar
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dU == 0 {
		goto as
	}
	bt = K + 4
	if bt != 2 {
		K = bt
		L = L + 16
		goto aJ
	}
	goto g
i:
	I = 0
	J = ao
	au = ap
	S = aq
	av = ar
	aw = as
	ax = at
	goto p
av:
	ae = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ae == 0 {
		bz = 0
		ba = bz
		bb = l
		dn = 368
		bc = bz
		goto aF
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if bA != 0 {
		bB = -1
		d = ae
		aR = bA
		goto ax
	}
	aQ = 0
	ao = aQ
	ap = aQ
	aq = ae
	ar = l
	as = 368
	at = aQ
	goto i
x:
	ao = a8
	ap = e
	aq = d
	ar = c
	as = a9
	at = h
	goto i
S:
	a8 = 0
	a9 = 369
	goto x
j:
	if H == 0 {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	I = g
	J = O
	au = e
	S = d
	av = c
	aw = N
	ax = h
	goto p
T:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		H = am
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = de
	if de != 0 {
		H = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	H = am
	goto j
aP:
	am = r
	an = F
	goto T
z:
	goto aP
U:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	af = x
	ag = e
	ah = dc
	h = da
	goto m
V:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	j = a5
	k = a5
	al = b + 100
A:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	eJ = Fn8439(m, O, cA, b+108, b+100, b+104, cB)
	a = m.M
	switch eJ + 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto C
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	eK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[63])))
	eL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cK == cI {
		goto aS
	}
	eM = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, F, cJ)
	a = m.M
	f = eM
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	if f == 0 {
		goto z
	}
	eO = m.G26
	if f == eO {
		goto X
	}
	eP = m.G14
	if f == eP {
		goto X
	}
	eQ = m.G5
	if f != eQ {
		goto aU
	}
X:
	eR = m.G26
	cM = base.B2i32(f == eR)
aV:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM != 0 {
		goto aW
	}
	if 1073741823 < G {
		goto Y
	}
	cN = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	X = r
aY:
	eS = m.Env.PyDict_SetItem(m, g, X, r)
	a = m.M
	if eS != 0 {
		goto z
	}
	a6 = b + 104
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		j = r
		k = F
		al = a6
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		j = r
		k = F
		al = a6
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	j = r
	k = F
	al = a6
	goto A
Z:
	O = z
	cA = 0
	cB = 0
	goto V
aZ:
	Fn8371(m, v, C, B, D)
	a = m.M
	a8 = 0
	a9 = 376
	goto x
a0:
	da = h
	db = D
	dc = E
	goto U
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aa
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto a1
	}
	s = o
	n = b
	t = c
	u = h
	goto c
ay:
	bH = m.T0[aR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bH != 0 {
		e = bH
		x = p
		goto aA
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto h
	}
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = Fn8198(m, bI, d2)
	a = m.M
	if d3 != 0 {
		goto a2
	}
	ao = 0
	ap = o
	aq = d
	ar = c
	as = 368
	at = h
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
	aV = aU
	goto N
az:
	if bD <= p {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		aV = aT
		goto N
	}
	aU = aT
	bG = bF
	goto M
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a1:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	aB = o
	bh = bM
	bi = c
	aC = c
	aD = h
	goto aG
aB:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto a3
	}
	d6 = m.G20
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bR, d7)
	a = m.M
	if d8 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bS = Fn8167(m, aW)
	a = m.M
	if bS == 0 {
		goto S
	}
	q = bS
	goto O
aC:
	ec = m.Env.PyObject_GetAttr(m, q, bT)
	a = m.M
	y = ec
	goto aD
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	bY = m.Env.PyObject_IsInstance(m, c, y)
	a = m.M
	if bY == -1 {
		P = y
		Q = 0
		R = bV
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto ac
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if bY == 0 {
		goto a4
	}
	N = 370
	V = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == V {
		a8 = V
		a9 = N
		goto x
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	ed = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b3 == b1 {
		goto a5
	}
	ef = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aX, b2)
	a = m.M
	i = ef
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i == 0 {
		P = g
		Q = V
		R = N
		goto b
	}
	eh = m.G5
	if i != eh {
		goto a7
	}
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4 + 21364
	ei = m.G4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, b4+107182, b)
	a = m.M
	P = g
	Q = V
	R = N
	goto b
a4:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a2 = er
a8:
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	if A == 0 {
		goto a9
	}
	es = m.G5
	if A != es {
		goto ba
	}
a9:
	ce = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ce != 0 {
		a2 = ce
		goto a8
	}
	a3 = 0
	B = a3
	C = a3
	D = a3
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if cj == 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto ad
	}
	eu = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	E = eu
ae:
	if E != 0 {
		goto bc
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, ey)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	eA = m.G21
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn8370(m, v, eB)
	a = m.M
	if eC != 0 {
		goto af
	}
	eD = m.G19
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = Fn8370(m, v, eE)
	a = m.M
	if eF != 0 {
		goto af
	}
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn8370(m, v, eH)
	a = m.M
	if eI == 0 {
		goto aZ
	}
af:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cm
	if ak == cm {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	Fn8371(m, v, C, B, D)
	a = m.M
	be = e
	aA = c
	bf = l
	bg = h
	goto Q
a5:
	eg = m.Env.PyObject_GetAttr(m, aX, b2)
	a = m.M
	i = eg
	goto a6
a7:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G9
	em = m.G1
	if b5 == el {
		goto be
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[65])))
	en = m.G10
	if b5 != en {
		goto bf
	}
be:
	b7 = m.Env.PyDict_Size(m, i)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b8 <= 1073741823 {
		goto bg
	}
	W = i
	a0 = b7
	a1 = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W == 0 {
		P = g
		Q = V
		R = N
		goto b
	}
	O = W
	cA = a0
	cB = a1
	goto V
bf:
	if b6 == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	z = m.Env.PyObject_VectorcallMethod(m, b6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if z != 0 {
		goto bi
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	P = g
	Q = ca
	R = N
	goto b
bg:
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + b9
	W = i
	a0 = b7
	a1 = b9
	goto ah
k:
	W = ai
	a0 = aj
	a1 = 0
	goto ah
bh:
	eq = m.Env.PyObject_GetIter(m, i)
	a = m.M
	ai = eq
	aj = 0
	goto k
bi:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eo = m.G13
	if cb == eo {
		goto Z
	}
	ep = m.G11
	if cb == ep {
		goto Z
	}
	aY = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aZ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		ai = aY
		aj = aZ
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		ai = aY
		aj = aZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ai = aY
	aj = aZ
	goto k
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cf + 1
bj:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + 1
bk:
	et = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	C = a4
	D = et
	goto bb
ad:
	if ci == 0 {
		goto bl
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if ev != 0 {
		ew = Fn8437(m, c, e)
		a = m.M
		E = ew
		goto ae
	}
bl:
	ex = Fn8438(m, c, e)
	a = m.M
	E = ex
	goto ae
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if C == 0 {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if D == 0 {
		c = E
		p = x
		o = e
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		c = E
		p = x
		o = e
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		c = E
		p = x
		o = e
		goto n
	}
	goto a0
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+87)))
	if eU&16 == 0 {
		goto aj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if c5 == 0 {
		goto aj
	}
	eW = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	Y = eW
bn:
	if Y != 0 {
		goto bo
	}
	I = w
	J = a7
	au = e
	S = d
	av = c
	aw = c3
	ax = g
	goto p
ak:
	ao = a7
	ap = e
	aq = d
	ar = c
	as = c4
	at = g
	goto i
bp:
	if cZ != 0 {
		goto bq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c0 + 1
br:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	if c != 0 {
		be = e
		aA = c
		bf = l
		bg = g
		goto Q
	}
	s = e
	n = b
	t = l
	u = g
	goto c
aQ:
	if k == 0 {
		H = j
		goto j
	}
	am = j
	an = k
	goto T
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if k == 0 {
		goto G
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto G
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a7 = 0
	cZ = m.Env.PyDict_Contains(m, g, e)
	a = m.M
	if a7 <= cZ {
		goto bp
	}
	c4 = 371
	goto ak
aS:
	eN = m.Env.PyObject_GetAttr(m, F, cJ)
	a = m.M
	f = eN
	goto aT
aU:
	cL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cL < 0 {
		goto z
	}
	cM = cL
	goto aV
aW:
	if G < 1073741824 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	X = f
	goto aY
bs:
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if G == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto J
bq:
	c3 = 373
	w = Fn8390(m, g, e)
	a = m.M
	if w != 0 {
		goto bm
	}
	c4 = c3
	goto ak
aj:
	eX = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	Y = eX
	goto bn
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		af = x
		ag = e
		ah = Y
		h = g
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		af = x
		ag = e
		ah = Y
		h = g
		goto m
	}
	da = g
	db = c
	dc = Y
	goto U
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, b, bD, dZ, aD, bE, bb, bF, bc, bG, d0, d1, bd, bH, be, bI int32
	var aE, d2, d3, d4, d5, d6, bJ, bf, bg, bK, d7, bL, bM, bh, S, T int32
	var d8, d9, ea, eb, bN, ec, bO, U, V, ed, bP, ee, ef, d, bQ, eg int32
	var bR, eh, bS, ei, ej, g, H, ek, bT, bU, el, em, en, bV, eo, bW int32
	var bi, ep, bj, eq, bX, er, es, et, eu, W, bk, bl, ev, ew, ah, bY int32
	var bZ, bm, b0, b1, v, b2, ex, b3, ey, b4, ez, eA, w, eB, b5, eC int32
	var b6, eD, eE, i, b7, b8, eF, bn, eG, ai, b9, ca, eH, eI, eJ, cb int32
	var A, eK, cc, eL, cd, eM, eN, B, aF, ce, cf, eO, eP, bo, bp, cg int32
	var ch, ci, cj, ck, aj, cl, X, c, cm, cn, co, cp, aG, eQ, eR, cq int32
	var bq, cr, cs, ct, cu, cv, e, f, cw, eS, br, eT, ak, cx, cy, eU int32
	var eV, eW, cz, C, eX, cA, eY, cB, eZ, e0, D, cC, cD, e1, e2, bs int32
	var bt, cE, cF, cG, cH, Y, cI, cJ, al, h, cK, cL, cM, cN, aH, e3 int32
	var e4, cO, bu, cP, cQ, cR, cS, cT, t, u, cU, cV, x, bv, y, e5 int32
	var e6, cW, bw, cX, cY, cZ, c0, c1, E, F, c2, e7, bx, e8, am, c3 int32
	var c4, e9, fa, fb, c5, c6, c7, an, c8, z, fc, c9, fd, da, fe, ff int32
	var G, aI, db, fg, fh, by, bz, dc, dd, de, df, dg, Z, ao, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, aJ, aK, aL, aM, aN, dr, ds, dt int32
	var aa, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ap, aq, bA, ab, ac int32
	var ad, ae, af, ag, du, j, k, l, n, o, p, q, r, s, dv, aY int32
	var aZ, a0, a1, a2, a3, a4, bB, ar, a5, dw, dx, dy, bC, as, at, au int32
	var av, aw, ax, ay, az, aA, dz, dA, J, K, L, N, O, P, Q, R int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, I, a6 int32
	var dP, dQ, a7, dR, dS, aB, a8, fi, fj, fk, a9, dT, dU, ba, dV, dW int32
	var dX, aC int32
	var fl int64
	var fm float64
	_, _ = d4, fk
	dY = m.G0
	b = dY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bD = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fl = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fl
	if l3 == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto y
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto z
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 5743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 29282
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aE+106922, b)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ba == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	dX = m.G1
	Fn8618(m, dX+5724, 842, dX+1614)
	a = m.M
	aC = 0
g:
	m.G0 = b + 80
	return aC
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a9 == 0 {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU
	if dU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 5743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 29282
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, a8+106922, b+32)
	a = m.M
	goto e
ae:
	aB = S + 2
	goto c
af:
	aB = S + 3
	goto c
h:
	ec = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[68])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bP == 0 {
		goto ag
	}
	ee = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, V, bO)
	a = m.M
	d = ee
ah:
	if d != 0 {
		goto ai
	}
	bQ = m.G1
	Fn8618(m, bQ+5724, 845, bQ+1614)
	a = m.M
	I = 0
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aC = I
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dR {
		aC = I
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dS
	if dS != 0 {
		aC = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aC = I
	goto g
A:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		bh = l2
		goto aj
	}
	bf = l2
	bg = b + 56 + l2<<2
	bK = bJ
ak:
	d7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if d7 == 0 {
		aB = bf
		goto c
	}
	bL = bf + 1
	bM = bK + -1
	if bM != 0 {
		bf = bL
		bg = bg + 4
		bK = bM
		goto ak
	}
	bh = bL
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	S = bh
	T = b + 56 + bh<<2
al:
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d8 == 0 {
		aB = S
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d9 != 0 {
		goto am
	}
	aB = S + 1
	goto c
ab:
	d5 = m.G1
	d6 = Fn8719(m, l3, bE, b+64, b+56, l2, aD, d5+5743)
	a = m.M
	if d6 < 0 {
		goto e
	}
	goto A
y:
	if l2 != 2 {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	goto h
z:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bG {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bG + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	d0 = m.G1
	d1 = Fn8719(m, l3, bE, b+64, b+56, l2, aD, d0+5743)
	a = m.M
	if d1 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	goto z
am:
	ea = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ea == 0 {
		goto ae
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if eb == 0 {
		goto af
	}
	bN = S + 4
	if bN != 2 {
		S = bN
		T = T + 16
		goto al
	}
	goto h
ag:
	ef = m.Env.PyObject_GetAttr(m, V, bO)
	a = m.M
	d = ef
	goto ah
ai:
	eg = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[69])))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bS == 0 {
		goto ar
	}
	ei = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, V, bR)
	a = m.M
	g = ei
as:
	if g != 0 {
		goto at
	}
	H = 0
	aY = H
	aZ = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	a4 = H
	bB = 845
	ar = d
	a5 = H
B:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	dy = m.G1
	Fn8618(m, dy+5724, bB, dy+1614)
	a = m.M
	bC = 0
	if aY == bC {
		J = aZ
		K = bC
		L = a0
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto m
	}
	as = aY
	at = aZ
	au = bC
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	aA = a5
D:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		J = at
		K = au
		L = av
		N = aw
		O = ax
		P = ay
		Q = az
		R = aA
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		J = at
		K = au
		L = av
		N = aw
		O = ax
		P = ay
		Q = az
		R = aA
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	J = at
	K = au
	L = av
	N = aw
	O = ax
	P = ay
	Q = az
	R = aA
m:
	if L == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if R == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if Q == 0 {
		I = K
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		I = K
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		I = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = K
	goto i
ar:
	ej = m.Env.PyObject_GetAttr(m, V, bR)
	a = m.M
	g = ej
	goto as
at:
	ek = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[70])))
	if d == bT {
		goto au
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G27
	if bU != el {
		goto av
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = em & 1
E:
	if bi == 0 {
		goto aw
	}
au:
	ep = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[71])))
	eq = m.G5
	if bj == eq {
		goto ax
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	es = m.G33
	if bX == es {
		goto F
	}
	if er&268435456 == 0 {
		goto F
	}
ax:
	et = m.Env.PyNumber_Remainder(m, bj, g)
	a = m.M
	W = et
ay:
	bk = 847
	bl = 0
	if W == bl {
		ap = bk
		aq = bl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ev = m.G74
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ah = Fn8604(m, ew, b+68, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if ah == 0 {
		ap = bk
		aq = bl
		goto d
	}
	bm = 0
	Fn8650(m, ah, bm, bm)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		ap = bk
		aq = bm
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	v = 0
	b2 = 847
	if b1 == v {
		aO = d
		aP = v
		aQ = ah
		aR = g
		aS = v
		aT = v
		aU = v
		aV = v
		aW = b2
		aX = v
		goto j
	}
	j = d
	k = v
	l = g
	n = v
	o = v
	p = v
	q = v
	r = b2
	s = v
a:
	dv = m.G1
	Fn8618(m, dv+5724, r, dv+1614)
	a = m.M
	as = j
	at = k
	au = 0
	av = l
	aw = n
	ax = o
	ay = p
	az = q
	aA = s
	goto D
b:
	du = 0
	j = ab
	k = ac
	l = g
	n = ad
	o = du
	p = ae
	q = du
	r = af
	s = ag
	goto a
d:
	bA = 0
	ab = d
	ac = bA
	ad = bA
	ae = bA
	af = ap
	ag = aq
	goto b
j:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	j = aO
	k = aP
	l = aR
	n = aS
	o = aT
	p = aU
	q = aV
	r = aW
	s = aX
	goto a
aw:
	ex = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[68])))
	ey = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b4 == 0 {
		goto az
	}
	ez = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, U, b3)
	a = m.M
	w = ez
aA:
	if w != 0 {
		goto aB
	}
	ap = 848
	aq = 0
	goto d
av:
	en = m.G25
	if bU == en {
		fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bi = base.F64_eq(fm, float64(0))
		goto E
	}
	bV = 0
	eo = m.Env.PyObject_RichCompare(m, d, bT, int32(2))
	a = m.M
	bW = Fn8726(m, eo)
	a = m.M
	if bV <= bW {
		bi = bW
		goto E
	}
	ap = 846
	aq = bV
	goto d
F:
	eu = m.Env.PyUnicode_Format(m, bj, g)
	a = m.M
	W = eu
	goto ay
az:
	eA = m.Env.PyObject_GetAttr(m, U, b3)
	a = m.M
	w = eA
	goto aA
aB:
	eB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[69])))
	eC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if b6 == 0 {
		goto aC
	}
	eD = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, U, b5)
	a = m.M
	i = eD
aD:
	if i != 0 {
		goto aE
	}
	b7 = 0
	aJ = d
	aK = w
	aL = b7
	aM = 848
	aN = b7
aF:
	dr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dr <= 1073741823 {
		goto aG
	}
	ds = 0
	j = aJ
	k = i
	l = g
	n = aL
	o = 0
	p = ds
	q = ds
	r = aM
	s = aN
	goto a
aC:
	eE = m.Env.PyObject_GetAttr(m, U, b5)
	a = m.M
	i = eE
	goto aD
aE:
	b8 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	eG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bn, eG)
	a = m.M
	if ai == 0 {
		goto aH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		A = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	A = ai
H:
	eK = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[74])))
	eL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cd == 0 {
		goto aI
	}
	eM = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, A, cc)
	a = m.M
	B = eM
aJ:
	if B != 0 {
		goto aK
	}
	aF = 0
	aY = d
	aZ = i
	a0 = g
	a1 = aF
	a2 = aF
	a3 = aF
	a4 = aF
	bB = 849
	ar = A
	a5 = w
	goto B
t:
	dq = 0
	ab = d
	ac = i
	ad = dq
	ae = dq
	af = 849
	ag = w
	goto b
aH:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aL
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, ca, eI)
	a = m.M
	if eJ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	cb = Fn8614(m, bn)
	a = m.M
	if cb == 0 {
		goto t
	}
	A = cb
	goto H
aI:
	eN = m.Env.PyObject_GetAttr(m, A, cc)
	a = m.M
	B = eN
	goto aJ
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	eO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eP = m.G32
	if eO == eP {
		goto aM
	}
	ck = b + 68
	aj = B
	cl = -2147483646
	X = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	c = Fn8604(m, aj, ck, cl)
	a = m.M
	if X == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto J
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if c == 0 {
		goto t
	}
	aG = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[75])))
	cq = Fn8780(m, c, eR)
	a = m.M
	if aG <= cq {
		goto aO
	}
	dp = 850
aP:
	ab = d
	ac = i
	ad = c
	ae = aG
	af = dp
	ag = w
	goto b
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto K
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ck = b + 64
	aj = bo
	cl = 3
	X = bp
	goto aN
aO:
	if cq != 0 {
		goto aS
	}
	e = d
	f = w
aT:
	cw = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[73])))
	eT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eS, br, eT)
	a = m.M
	if ak == 0 {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		C = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx + 1
	C = ak
L:
	eX = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[74])))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cB == 0 {
		goto aV
	}
	eZ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, C, cA)
	a = m.M
	D = eZ
aW:
	if D != 0 {
		goto aX
	}
	aJ = e
	aK = C
	aL = c
	aM = 853
	aN = f
	goto aF
aS:
	bq = m.Env.PyNumber_InPlaceFloorDivide(m, w, c)
	a = m.M
	if bq == 0 {
		dp = 851
		goto aP
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	ct = m.Env.PyNumber_InPlaceFloorDivide(m, d, c)
	a = m.M
	if ct == 0 {
		ab = d
		ac = i
		ad = c
		ae = aG
		af = 852
		ag = bq
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e = ct
	f = bq
	goto aT
O:
	ab = e
	ac = i
	ad = c
	ae = aG
	af = 853
	ag = f
	goto b
aU:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aY
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cy, eV)
	a = m.M
	if eW == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cz = Fn8614(m, br)
	a = m.M
	if cz == 0 {
		goto O
	}
	C = cz
	goto L
aV:
	e0 = m.Env.PyObject_GetAttr(m, C, cA)
	a = m.M
	D = e0
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e2 = m.G32
	if e1 == e2 {
		goto aZ
	}
	Y = 0
	cI = b + 68
	cJ = -2147483646
	al = D
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	h = Fn8604(m, al, cI, cJ)
	a = m.M
	if Y == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if h != 0 {
		goto a1
	}
	ab = e
	ac = i
	ad = c
	ae = 0
	af = 853
	ag = f
	goto b
aZ:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cE {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cE + 1
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cF + 1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	Y = bt
	cI = b + 64
	cJ = 3
	al = bs
	goto a0
a1:
	aH = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[75])))
	cO = Fn8780(m, h, e4)
	a = m.M
	if !(aH <= cO) {
		j = e
		k = i
		l = g
		n = c
		o = aH
		p = h
		q = 0
		r = 854
		s = f
		goto a
	}
	if cO == 0 {
		t = i
		u = g
		goto S
	}
	bu = m.Env.PyNumber_InPlaceFloorDivide(m, i, h)
	a = m.M
	if bu != 0 {
		goto a4
	}
	j = e
	k = i
	l = g
	n = c
	o = aH
	p = h
	q = 0
	r = 855
	s = f
	goto a
S:
	cU = 0
	cV = 857
	x = Fn8735(m, f, u, cU)
	a = m.M
	if x != 0 {
		goto a5
	}
	j = e
	k = t
	l = u
	n = c
	o = cU
	p = h
	q = 0
	r = cV
	s = f
	goto a
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cR = m.Env.PyNumber_InPlaceFloorDivide(m, g, h)
	a = m.M
	if cR == 0 {
		j = e
		k = bu
		l = g
		n = c
		o = aH
		p = h
		q = 0
		r = 856
		s = f
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto U
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	t = bu
	u = cR
	goto S
a5:
	bv = 0
	y = Fn8735(m, e, t, bv)
	a = m.M
	if y == bv {
		goto a6
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[70])))
	cW = Fn8749(m, y, e6)
	a = m.M
	if 0 <= cW {
		goto a7
	}
	j = e
	k = t
	l = u
	n = c
	o = x
	p = h
	q = y
	r = 858
	s = f
	goto a
w:
	fc = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[76])))
	fd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if da == 0 {
		goto a8
	}
	fe = m.T0[da].(func(*base.Module, int32, int32) int32)(m, z, c9)
	a = m.M
	G = fe
a9:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if G == 0 {
		goto ba
	}
	if 1073741823 < aI {
		goto V
	}
	db = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	fg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fh = m.G32
	if fg == fh {
		goto bb
	}
	dg = b + 68
	Z = 0
	ao = G
	dh = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	di = Fn8604(m, ao, dg, dh)
	a = m.M
	if Z == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if di != 0 {
		as = e
		at = t
		au = di
		av = u
		aw = c
		ax = E
		ay = h
		az = F
		aA = f
		goto D
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c6 <= 1073741823 {
		goto bd
	}
	j = e
	k = t
	l = u
	n = c
	o = bv
	p = h
	q = 0
	r = cV
	s = f
	goto a
a7:
	if cW != 0 {
		goto be
	}
	E = x
	F = y
bf:
	c2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[77])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bx, e8)
	a = m.M
	if am == 0 {
		goto bg
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		z = am
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c3 + 1
	z = am
	goto w
be:
	bw = m.Env.PyNumber_Negative(m, x)
	a = m.M
	if bw == 0 {
		j = e
		k = t
		l = u
		n = c
		o = x
		p = h
		q = y
		r = 859
		s = f
		goto a
	}
	cX = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if cX == 0 {
		aY = e
		aZ = t
		a0 = u
		a1 = c
		a2 = x
		a3 = h
		a4 = y
		bB = 859
		ar = bw
		a5 = f
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	E = bw
	F = cX
	goto bf
bg:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto Z
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, c4, fa)
	a = m.M
	if fb != 0 {
		goto bh
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
Z:
	c5 = Fn8614(m, bx)
	a = m.M
	if c5 != 0 {
		z = c5
		goto w
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bd:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	an = 0
	c8 = 857
	if c7 == an {
		aO = e
		aP = t
		aQ = x
		aR = u
		aS = c
		aT = an
		aU = h
		aV = an
		aW = c8
		aX = f
		goto j
	}
	j = e
	k = t
	l = u
	n = c
	o = an
	p = h
	q = an
	r = c8
	s = f
	goto a
a8:
	ff = m.Env.PyObject_GetAttr(m, z, c9)
	a = m.M
	G = ff
	goto a9
ba:
	if aI <= 1073741823 {
		goto bi
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
bb:
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dc + 1
bj:
	dd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dd + 1
bk:
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dg = b + 64
	Z = bz
	ao = by
	dh = 3
	goto bc
bi:
	dn = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	do = 860
	if dn == 0 {
		aO = e
		aP = t
		aQ = z
		aR = u
		aS = c
		aT = E
		aU = h
		aV = F
		aW = do
		aX = f
		goto j
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = do
	s = f
	goto a
aG:
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt
	aa = 0
	if dt != 0 {
		j = aJ
		k = i
		l = g
		n = aL
		o = aa
		p = aa
		q = aa
		r = aM
		s = aN
		goto a
	}
	aO = aJ
	aP = i
	aQ = aK
	aR = g
	aS = aL
	aT = aa
	aU = aa
	aV = aa
	aW = aM
	aX = aN
	goto j
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, c6, b, c7, aq, ar, aT, as, c8, c9, x, Y, da, db, dc, Z int32
	var aU, n, at, dd, aV, de, aW, df, aa, dg, dh, di, aX, aY, dj, d int32
	var dk, au, av, aZ, a0, dl, aw, dm, N, a1, a2, dn, do, dp, dq, dr int32
	var a3, a4, a5, e, a6, ds, dt, G, ax, a7, a8, a9, du, dv, dw, dx int32
	var dy, dz, dA, dB, ba, bb, dC, y, dD, O, bc, bd, dE, dF, c, be int32
	var bf, bg, bh, bi, bj, bk, dG, bl, bm, ay, az, dH, bn, bo, H, dI int32
	var bp, dJ, aA, dK, P, bq, br, dL, dM, dN, bs, dO, aB, dP, Q, dQ int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, dR, p, dS, dT, ab, aC, bC int32
	var bD, bE, bF, bG, R, aD, bH, dU, dV, bI, I, bJ, bK, bL, dW, bM int32
	var ac, bN, bO, dX, bP, bQ, dY, dZ, bR, f, bS, bT, d0, bU, ad, bV int32
	var d1, bW, bX, aE, d2, bY, S, d3, aF, bZ, b0, d4, d5, d6, d7, d8 int32
	var d9, aG, ea, b1, b2, z, b3, T, eb, aH, A, ec, b4, aI, b5, aJ int32
	var b6, ed, aK, q, r, b7, ee, b8, ef, eg, aL, eh, ei, b9, ej, ca int32
	var ek, el, em, en, s, eo, cb, cc, ae, cd, ce, cf, cg, ch, ci, cj int32
	var ck, aM, ep, cl, eq, af, ag, B, t, er, cm, es, et, eu, ev, ew int32
	var aN, ex, cn, co, aO, ey, cp, aP, cq, ez, eA, aQ, eB, cr, cs, eC int32
	var eD, ah, ct, cu, eE, cv, cw, cx, J, ai, aj, eF, eG, ak, cy, cz int32
	var cA, cB, cC, cD, aR, eH, K, L, cE, al, cF, cG, cH, cI, cJ, cK int32
	var cL, U, V, W, cM, g, h, i, j, k, l, am, cN, cO, cP, cQ int32
	var C, o, D, E, F, an, cR, cS, cT, cU, ao, cV, cW, eI, u, v int32
	var w, cX, cY, cZ, c0, ap, c1, c2, c3, X int32
	var eJ, eK, eL, c4, c5 int64
	var eM float64
	_, _, _, _ = dc, di, d9, eG
	aS = 0
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c7 = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	if l3 == aS {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 59803
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa + 107542
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+106922, b+16)
	a = m.M
b:
	c3 = m.G1
	Fn10062(m, c3+59778, 561, c3+1036)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	dk = m.G1
	au = 563
	av = 0
	if d != 0 {
		goto aa
	}
	bl = av
	bm = dk + 1036
ab:
	ay = 0
	g = ay
	h = ay
	i = ay
	j = bl
	k = bm
	l = au
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	if i == 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = g
	o = h
	D = j
	E = k
	F = l
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	eI = m.G1
	Fn10062(m, eI+59778, F, E)
	a = m.M
	u = C
	v = 0
	w = D
g:
	if u == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		X = v
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		X = v
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		X = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	X = v
	goto f
ac:
	dj = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	d = dj
	goto B
ad:
	if x == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	dd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aW == at {
		goto ac
	}
	df = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	d = df
	goto B
z:
	if l2 != 1 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	n = Z
	goto q
A:
	as = 0
	c8 = m.G1
	c9 = Fn10163(m, l3, l1+l2<<2, b+72, as, b+68, l2, aq, c8+59803, as)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c9 < as {
		goto ad
	}
	if l2 != 0 {
		n = x
		goto q
	}
	if x != 0 {
		n = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 59803
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107542
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+106922, b+48)
	a = m.M
	goto b
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
ag:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dH = m.G1
	bn = 564
	bo = m.Env.PyObject_Size(m, c)
	a = m.M
	if bo != -1 {
		goto ah
	}
	C = c
	o = 0
	D = az
	E = dH + 1036
	F = bn
	goto c
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
ai:
	a0 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[80])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[81])))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aw, dm)
	a = m.M
	if N == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		e = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	e = N
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G27
	dt = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[82])))
	if a6 != ds {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	O = G
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dF, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dG = m.G1
	if c != 0 {
		goto ag
	}
	bl = bi
	bm = dG + 1036
	goto ab
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	dn = m.G1
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, a2, dp)
	a = m.M
	if dq != 0 {
		goto ao
	}
	a4 = dn + 1036
ap:
	a5 = 0
	g = a5
	h = a5
	i = d
	j = av
	k = a4
	l = au
	goto a
H:
	dr = m.G1
	a3 = Fn10065(m, aw)
	a = m.M
	if a3 != 0 {
		e = a3
		goto C
	}
	a4 = dr + 1036
	goto ap
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dD = m.G1
	if y != 0 {
		O = y
		goto an
	}
	g = 0
	h = e
	i = d
	j = av
	k = dD + 1036
	l = au
	goto a
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 != 0 {
		goto ar
	}
	bb = ba
as:
	dC = m.Env.PyLong_FromLong(m, bb+1)
	a = m.M
	y = dC
	goto d
ak:
	dz = m.G25
	if a6 != dz {
		goto at
	}
	eM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(eM, float64(1)))
	a = m.M
	y = dA
	goto d
al:
	a8 = ax & 2
	a9 = int32(uint32(ax) >> 3)
	if a9 == 1 {
		goto aq
	}
	if a9 != 2 {
		goto au
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c4 = eK<<30 | eL
	if a8 != 0 {
		goto av
	}
	c5 = c4
aw:
	du = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	y = du
	goto d
au:
	dv = m.G27
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	y = dy
	goto d
av:
	c5 = 0 - c4
	goto aw
at:
	dB = m.Env.PyNumber_Add(m, e, G)
	a = m.M
	y = dB
	goto d
ar:
	bb = 0 - ba
	goto as
ah:
	H = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	dI = m.G1
	if H == 0 {
		C = c
		o = 0
		D = az
		E = dI + 1036
		F = bn
		goto c
	}
	bp = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80])))
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[81])))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aA, dK)
	a = m.M
	if P == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = P
az:
	dQ = m.G1
	bt = 0
	bu = Fn10184(m, H, Q)
	a = m.M
	if bt <= bu {
		goto aA
	}
	U = bt
	V = dQ + 1036
	W = 564
h:
	cM = 0
	g = c
	h = cM
	i = cM
	j = U
	k = V
	l = W
	goto a
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	dL = m.G20
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, br, dM)
	a = m.M
	if dN != 0 {
		goto aB
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	dO = m.G1
	U = bs
	V = dO + 1036
	W = 564
	goto h
I:
	aB = Fn10065(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dP = m.G1
	if aB != 0 {
		Q = aB
		goto az
	}
	U = 0
	V = dP + 1036
	W = 564
	goto h
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bu == bz {
		goto aC
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[84])))
	p = Fn10043(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	if p != 0 {
		goto aD
	}
	C = c
	o = 0
	D = bA
	E = bB + 1036
	F = 565
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aE:
	bQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bR = 0
	f = m.Env.PyObject_VectorcallMethod(m, dZ, b+72, int32(-2147483646), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d0 = m.G1
	if f != 0 {
		goto aF
	}
	bU = 0
	g = c
	h = bR
	i = bU
	j = bU
	k = d0 + 1036
	l = 566
	goto a
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dT = m.G32
	if dS == dT {
		goto aG
	}
	bG = b + 76
	R = p
	aD = 0
	bH = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	bI = 0
	I = Fn10046(m, R, bG, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	Fn10029(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	dW = m.G1
	bM = 565
	if I != 0 {
		goto aI
	}
	U = bL
	V = dW + 1036
	W = bM
	goto h
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bG = b + 72
	R = ab
	aD = aC
	bH = 2
	goto aH
aI:
	ac = 0
	Fn10099(m, I, ac, ac, ac)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dX = m.G1
	U = ac
	V = dX + 1036
	W = bM
	goto h
aF:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	bW = Fn10215(m, f, d1)
	a = m.M
	if !(ad <= bW) {
		g = c
		h = 0
		i = ad
		j = f
		k = bV + 1036
		l = 567
		goto a
	}
	if bW != 0 {
		goto aL
	}
	z = c
aM:
	if f != 0 {
		goto aN
	}
	b3 = 566
aO:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aH = eb
aP:
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto aQ
	}
	ec = m.G5
	if A != ec {
		goto aR
	}
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if b4 != 0 {
		aH = b4
		goto aP
	}
	aI = 0
	aK = aI
	q = aI
	r = aI
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b7 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	b8 = b + 76
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[90])))
	eg = m.G27
	aL = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ef != aL {
		goto aT
	}
	b9 = 24
aU:
	ej = m.G27
	ca = *(*int32)(unsafe.Add(a, uint32(ej+b9)))
	if ca == 0 {
		goto P
	}
	ek = m.G27
	el = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, ek, b8, -2147483646, 0)
	a = m.M
	s = el
aV:
	eo = m.G1
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if s == cb {
		goto aW
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	if ae == cd {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r != 0 {
		goto aX
	}
	u = z
	v = s
	w = f
	goto g
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if aE == 0 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if d2 == 0 {
		goto Q
	}
	bY = m.G5
	S = m.Env.PySlice_New(m, bY, f, bY)
	a = m.M
	if S == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	d4 = m.G1
	if aF == 0 {
		g = c
		h = 0
		i = ad
		j = f
		k = d4 + 1036
		l = 568
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = aF
	goto aM
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ea = m.G1
	g = c
	h = aG
	i = aG
	j = f
	k = ea + 1036
	l = 568
	goto a
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = m.G1
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+71878, b)
	a = m.M
	goto R
aN:
	b3 = 0
	goto aO
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b5 + 1
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b6 + 1
aZ:
	ed = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aK = A
	q = aJ
	r = ed
	goto aS
P:
	em = m.G27
	en = m.Env.PyObject_VectorcallDict(m, em, b8, int32(-2147483646), int32(0))
	a = m.M
	s = en
	goto aV
aT:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+85)))
	if eh&8 == 0 {
		goto P
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	b9 = ei
	goto aU
aW:
	ck = 570
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	ep = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(T)+88))
	eq = m.G34
	if cl != 0 {
		goto a0
	}
	K = ep + 1036
	L = ck
e:
	cE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK
	if al == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cJ = 0
	if r == cJ {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	g = z
	h = cJ
	i = 0
	j = f
	k = K
	l = L
	goto a
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(ci <= 1073741823) {
		u = z
		v = s
		w = f
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		u = z
		v = s
		w = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = z
	v = s
	w = f
	goto g
a0:
	if s != 0 {
		goto a1
	}
	af = 570
a2:
	if s != 0 {
		goto a3
	}
	ag = eo + 1036
a4:
	B = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eq)))
	if B == t {
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if cm&67108864 == 0 {
		goto a5
	}
	es = Fn10073(m, B, t)
	a = m.M
	aQ = es
U:
	if aQ != 0 {
		goto i
	}
	K = ag
	L = af
	goto e
a1:
	af = b3
	goto a2
a3:
	ag = 0
	goto a4
i:
	eB = m.G1
	Fn10062(m, eB+59778, af, ag)
	a = m.M
	Fn10164(m, T, b+88, b+84, b+92)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cr + 1
a6:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	ah = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eE = m.G1
	if ah != 0 {
		goto a7
	}
	K = eE + 1036
	L = 574
	goto e
a5:
	et = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	if -1 < eu {
		goto j
	}
	if -1 < cm {
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ev&1073741824 == 0 {
		goto j
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ew&64 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aN == 0 {
		goto a8
	}
	ex = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= cn {
		goto a9
	}
	K = ex + 1036
	L = ck
	goto e
j:
	eA = m.Env.PyErr_GivenExceptionMatches(m, B, t)
	a = m.M
	aQ = eA
	goto U
a8:
	aP = B
ba:
	if aP == 0 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cq == t {
		goto i
	}
	aP = cq
	goto ba
a9:
	co = cn
	aO = aN + 16
bc:
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ey == t {
		goto i
	}
	cp = co + -1
	if cp != 0 {
		co = cp
		aO = aO + 4
		goto bc
	}
	K = ag
	L = af
	goto e
bb:
	ez = m.G23
	aQ = base.B2i32(t == ez)
	goto U
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if eF == J {
		goto X
	}
	eG = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
X:
	ak = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = aj
	if ak == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eH = m.G1
	K = eH + 1036
	L = 575
	goto e
}
func Fn10490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aI, dV, aJ, aK, bj, aL, bk, aM, bl, aN, bm, dW, dX, bn int32
	var dY, bo, dZ, bp, aO, bq, d0, ac, br, aP, bs, d1, ad, bt, aQ, d2 int32
	var ae, d3, d4, d5, af, bu, bv, C, ag, bw, bx, ah, by, bz, bA, ai int32
	var bB, aR, aS, aT, aU, bC, d6, bD, d7, bE, aV, d8, aj, bF, aW, d9 int32
	var ak, bG, al, am, n, D, bH, h, bI, E, ea, bJ, bK, bL, eb, ec int32
	var ed, an, bM, bN, ao, bO, bP, ap, bQ, bR, bS, bT, aX, ee, ef, F int32
	var bU, bV, aY, d, aZ, bW, bX, bY, eg, G, a0, bZ, b0, eh, a1, b1 int32
	var J, i, j, a2, g, b2, ei, c, b3, b4, ej, ek, b5, b6, aq, b7 int32
	var el, b8, a3, b9, ca, K, em, en, eo, ep, cb, cc, cd, eq, er, es int32
	var ar, ce, a4, cf, a5, cg, ch, L, N, ci, cj, f, ck, cl, et, a6 int32
	var H, O, eu, ev, cm, cn, co, cp, cq, e, p, cr, cs, ct, cu, cv int32
	var ew, ex, k, cw, cx, a7, cy, cz, cA, cB, ey, a8, ez, P, cC, cD int32
	var eA, eB, eC, cE, o, eD, eE, a9, ba, cF, cG, cH, cI, cJ, Q, I int32
	var cK, l, cL, cM, cN, cO, as, eF, eG, eH, eI, cP, cQ, cR, cS, R int32
	var eJ, eK, q, eL, eM, bb, bc, cT, cU, cV, cW, S, cX, bd, cY, eN int32
	var eO, T, cZ, c0, U, c1, c2, c3, c4, at, c5, eP, eQ, c6, eR, eS int32
	var be, bf, bg, bh, c7, c8, eT, eU, c9, da, db, bi, t, u, dc, dd int32
	var de, df, dg, dh, di, dj, dk, eV, dl, dm, eW, eX, eY, dn, do, dp int32
	var r, v, w, x, y, dq, dr, V, z, au, av, aw, A, ax, ay, B int32
	var ds, dt, du, dv, dw, dx, dy, dz, az, aA, aB, aC, aD, dA, W, X int32
	var Y, Z, aa, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, aE, dL int32
	var dM, aF, dN, dO, aG, dP, dQ, aH, dR, dS, ab int32
	var dT, eZ, e0 int64
	_, _, _, _, _, _ = d5, ea, ed, ep, es, eY
	dU = m.G0
	b = dU - 160
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	aI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	eZ = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 7657
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bJ = E + 7868
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	if l2 < 1 {
		goto am
	}
	bK = 4
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	if l2 < 1 {
		goto ao
	}
	bL = E + 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, E+106922, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ao == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	bS = m.G1
	Fn10343(m, bS+7633, 532, bS+2132)
	a = m.M
	ab = 0
e:
	m.G0 = b + 160
	return ab
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH == 0 {
		ab = s
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		ab = s
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		ab = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ab = s
	goto e
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	F = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), aX)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if F != 0 {
		goto as
	}
	aY = 0
	az = aY
	aA = aY
	aB = aX
	aC = 535
	aD = aY
o:
	dA = m.G1
	Fn10343(m, dA+7633, aC, dA+2132)
	a = m.M
	W = 0
	X = az
	Y = aA
	Z = aB
	aa = aD
at:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if Z == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if aa == 0 {
		s = W
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		s = W
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK
	if dK != 0 {
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	s = W
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bH = 0
	h = m.Env.PyList_New(m, bH)
	a = m.M
	if h != 0 {
		goto aq
	}
	bI = m.G1
	Fn10343(m, bI+7633, 534, bI+2132)
	a = m.M
	s = bH
	goto b
B:
	C = 0
	switch l2 + -1 {
	case 0:
		aR = C
		aS = C
		aT = C
		goto I
	case 1:
		bz = C
		bA = C
		goto J
	case 2:
		bx = C
		goto K
	case 3:
		goto au
	default:
		goto aj
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if af == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
C:
	dW = m.G1
	dX = Fn10435(m, l3, l1+l2<<2, b+112, b+144, l2, aJ, dW+7657)
	a = m.M
	if dX < 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn != 0 {
		aO = bn
		goto av
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto aw
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
aw:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	aO = bp
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bq != 0 {
		aP = bq
		goto ax
	}
	d0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[96])))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aP = ac
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bs != 0 {
		aQ = bs
		goto az
	}
	d1 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[97])))
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	aQ = ad
az:
	if l2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae + 7657
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae + 107542
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ae+106922, b+80)
	a = m.M
	goto h
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	goto C
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto D
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bk + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto E
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	goto F
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	if aR != 0 {
		aV = aR
		goto aG
	}
	d6 = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bD {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bD + 1
aH:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	aV = bE
aG:
	if aS != 0 {
		aW = aS
		goto aI
	}
	d8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[96])))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	aW = aj
aI:
	if aT != 0 {
		al = aV
		am = aW
		n = aT
		goto f
	}
	d9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[97])))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	al = aV
	am = aW
	n = ak
	goto f
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	aR = ai
	aS = bz
	aT = bA
	goto I
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	bz = ah
	bA = bx
	goto J
au:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	bx = ag
	goto K
ak:
	bJ = E + 8549
	goto al
am:
	bK = 1
	goto an
ao:
	bL = E + 107542
	goto ap
as:
	d = m.Env.PySequence_List(m, F)
	a = m.M
	if d != 0 {
		goto aO
	}
	aZ = 0
	r = F
	v = aZ
	w = aZ
	x = 535
	y = aZ
c:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	V = 0
	if d == V {
		az = v
		aA = w
		aB = V
		aC = x
		aD = y
		goto o
	}
	z = V
	au = d
	av = v
	aw = w
	A = V
	ax = x
	ay = y
	B = V
s:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if B == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	az = av
	aA = aw
	aB = au
	aC = ax
	aD = ay
	goto o
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bY = 0
	eg = m.Env.PyList_Sort(m, d)
	a = m.M
	if !(bY <= eg) {
		G = 0
		z = G
		au = G
		av = G
		aw = G
		A = bY
		ax = 535
		ay = G
		B = G
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		b0 = a0
		goto aP
	}
	bZ = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	b0 = bZ
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= eh {
		goto aQ
	}
	a1 = 0
	be = b0
	bf = a1
	bg = a1
	bh = a1
aR:
	if 1073741823 < be {
		goto O
	}
	c7 = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	c9 = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if c9 == 0 {
		goto aT
	}
	W = c9
	X = bh
	Y = bf
	Z = d
	aa = bg
	goto at
Q:
	z = dn
	au = d
	av = i
	aw = j
	A = do
	ax = dp
	ay = g
	B = H
	goto s
R:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto S
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	eV = Fn10455(m)
	a = m.M
	if eV != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	dl = m.G1
	if H != 0 {
		goto aV
	}
	dm = 29282
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl + dm
	eW = m.G34
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dl+55781, b+64)
	a = m.M
aU:
	dn = 0
	do = 0
	dp = 536
	goto Q
T:
	z = dd
	au = d
	av = p
	aw = e
	A = de
	ax = df
	ay = dg
	B = dh
	goto s
a:
	dc = 0
	dd = dc
	de = t
	df = u
	dg = k
	dh = dc
	goto T
w:
	t = bi
	u = 538
	goto a
aQ:
	b1 = b + 116
	J = 0
	i = J
	j = J
	a2 = J
	g = J
	b2 = J
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(ei+a2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G13
	if b4 == ej {
		goto aZ
	}
	ek = m.G11
	if b4 != ek {
		goto a0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 2 {
		K = b5
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		b8 = b6
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7 + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = el
a1:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		a5 = a3
		cg = b9
		ch = aq
		goto V
	}
	L = a3
	N = aq
W:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		e = L
		p = N
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj == 0 {
		co = c
		cp = L
		cq = N
		goto X
	}
	e = L
	p = N
g:
	if i == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	k = m.Env.PyObject_VectorcallMethod(m, ex, b+112, int32(-2147483645), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	a7 = 0
	if k != 0 {
		goto a3
	}
	cy = 0
	dd = cy
	de = a7
	df = 537
	dg = g
	dh = cy
	goto T
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eS
	bf = e
	bg = k
	bh = p
	goto aR
X:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	e = cp
	p = cq
	goto g
a0:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto a5
	}
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cg + 1
	L = a5
	N = ch
	goto W
a6:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce + 1
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cf {
		L = a4
		N = ar
		goto W
	}
	a5 = a4
	cg = cf
	ch = ar
	goto V
U:
	if K < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	em = m.G1
	en = m.G34
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+107006, b+32)
	a = m.M
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 2 {
		goto a6
	}
	K = ca
	goto U
a8:
	cb = 536
	if K < 0 {
		r = c
		v = i
		w = j
		x = cb
		y = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	cc = m.G1
	if K == 1 {
		goto a9
	}
	cd = 29282
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + cd
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, cc+55781, b+48)
	a = m.M
	r = c
	v = i
	w = j
	x = cb
	y = g
	goto c
a9:
	cd = 107542
	goto ba
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	H = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		di = 0
		goto R
	}
	O = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		di = 1
		goto R
	}
	eu = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ev = Fn10450(m, eu, 2)
	a = m.M
	if !(0 <= ev) {
		dn = O
		do = f
		dp = 536
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		e = O
		p = H
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		e = O
		p = H
		goto g
	}
	co = f
	cp = O
	cq = H
	goto X
a3:
	if g == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cB = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[100])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	ez = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ey, a8, ez)
	a = m.M
	if P == 0 {
		goto bb
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		o = P
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cC + 1
	o = P
aa:
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eE = m.G32
	if eD == eE {
		goto bc
	}
	cJ = -2147483647
	Q = o
	I = 0
	cK = b1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	l = Fn10335(m, Q, cK, cJ)
	a = m.M
	if I == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	as = 0
	if l == as {
		bi = as
		goto w
	}
	eF = m.G26
	if l == eF {
		goto ac
	}
	eG = m.G14
	if l == eG {
		goto ac
	}
	eH = m.G5
	if l != eH {
		goto be
	}
ac:
	eI = m.G26
	cQ = base.B2i32(l == eI)
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	if cQ == 0 {
		goto bg
	}
	R = 539
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[102])))
	q = Fn10333(m, eK)
	a = m.M
	if q == 0 {
		t = as
		u = R
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G32
	if eL == eM {
		goto bh
	}
	S = q
	cX = -2147483647
	bd = 0
	cY = b1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	T = Fn10335(m, S, cY, cX)
	a = m.M
	Fn10317(m, bd)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cZ {
		goto ae
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	if c0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	U = 0
	if T == U {
		t = U
		u = R
		goto a
	}
	c1 = 0
	Fn10374(m, T, c1, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		t = U
		u = R
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		t = U
		u = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = U
	u = R
	goto a
bb:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bj
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cD, eB)
	a = m.M
	if eC == 0 {
		bi = a7
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cE = Fn10336(m, a8)
	a = m.M
	if cE == 0 {
		bi = a7
		goto w
	}
	o = cE
	goto aa
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cJ = 2
	Q = a9
	I = ba
	cK = b + 112
	goto bd
be:
	cP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bf
	}
	r = l
	v = p
	w = e
	x = 538
	y = k
	goto c
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c4 <= at {
		goto ag
	}
	if at <= c4>>1 {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c5 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at + 1
	eP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eP+at<<2))) = k
bn:
	c6 = b2 + 1
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 < eR {
		i = p
		j = e
		a2 = a2 + 4
		g = k
		b2 = c6
		goto aX
	}
	goto a4
bh:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cU + 1
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto ah
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = bb
	cX = 2
	bd = bc
	cY = b + 112
	goto bi
ag:
	eQ = m.Env.PyList_Append(m, h, k)
	a = m.M
	if eQ != -1 {
		goto bn
	}
	t = as
	u = 540
	goto a
aT:
	az = bh
	aA = bf
	aB = d
	aC = 541
	aD = bg
	goto o
aV:
	dm = 107542
	goto aW
}
func Fn11084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, db, b, dc, ao, ap, aH, aq, dd, de, q, Q, df, dg, dh, R int32
	var aI, l, S, aJ, di, ar, dj, G, aK, T, dk, dl, dm, aL, aM, aN int32
	var dn, do, dp, aO, aP, j, dq, dr, U, as, aQ, aR, aS, aT, aU, aV int32
	var H, aW, ds, dt, aX, du, V, aY, aZ, a0, a1, n, dv, a2, a3, r int32
	var dw, a4, a5, a6, c, a7, dx, a8, a9, s, ba, bb, bc, W, dy, t int32
	var bd, dz, X, Y, be, bf, bg, bh, I, y, bi, bj, at, Z, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, J, dA, au, u, dB, bt, av, bu, aw int32
	var bv, dC, aa, d, e, bw, dD, ax, dE, K, bx, by, dF, dG, dH, ay int32
	var v, dI, bz, dJ, bA, dK, dL, i, bB, bC, dM, bD, dN, bE, dO, dP int32
	var w, dQ, dR, z, L, bF, bG, az, aA, bH, bI, o, x, ab, ac, bJ int32
	var p, bK, bL, bM, bN, bO, bP, bQ, dS, bR, dT, bS, dU, dV, A, bT int32
	var bU, bV, ad, aB, bW, bX, bY, bZ, b0, b1, dW, b2, dX, b3, dY, dZ int32
	var d0, b4, d1, d2, d3, d4, B, b5, b6, b7, b8, d5, d6, aC, b9, ca int32
	var d7, d8, ae, cb, cc, af, cd, ce, ag, cf, cg, ch, C, D, E, F int32
	var d9, ci, ea, eb, ec, cj, ed, ee, ef, eg, h, ck, cl, cm, cn, eh int32
	var ei, ej, ek, el, aD, co, cp, em, aE, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, ah, cz, cA, cB, cC, cD, cE, cF, en, cG, eo, cH, ep, eq int32
	var g, cI, cJ, cK, er, es, N, cL, aF, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, ai, cW, cX, cY, cZ, aj, c0, c1, f, ak, c2, c3, O int32
	var al, c4, c5, am, c6, c7, c8, k, an, c9, da, P int32
	var et int64
	_, _ = dh, dm
	aG = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dc = m.G1
	et = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	if l3 == aG {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 69057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107542
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, T+106922, b)
	a = m.M
b:
	aP = m.G1
	Fn10774(m, aP+69029, 865, aP+3421)
	a = m.M
	P = 0
g:
	m.G0 = b + 80
	return P
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == 0 {
		P = k
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		P = k
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		P = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	P = k
	goto g
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	c8 = m.G1
	Fn10774(m, c8+69029, O, c8+3421)
	a = m.M
	k = 0
	goto c
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		O = f
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		O = f
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		O = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = f
	goto e
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	ch = m.G1
	Fn10774(m, ch+69029, 868, ch+3421)
	a = m.M
	Fn10976(m, J, b+72, b+76, b+68)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if ci != 0 {
		goto ag
	}
	ea = m.Env.PyObject_Call(m, c, F, int32(0))
	a = m.M
	h = ea
I:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto K
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if h == 0 {
		goto m
	}
	eh = m.G26
	if h == eh {
		goto L
	}
	ei = m.G14
	if h == ei {
		goto L
	}
	ej = m.G5
	if h != ej {
		goto ah
	}
L:
	ek = m.G26
	aD = base.B2i32(h == ek)
ai:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aD < 0 {
		goto m
	}
	if aD != 0 {
		goto aj
	}
	em = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10798(m, em, C, D, E)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
m:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aa
	if ai == 0 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto n
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aj = 867
	if e == 0 {
		f = aj
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		f = aj
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aj
	goto a
f:
	f = 867
	goto a
p:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dr = m.G32
	if dq == dr {
		goto ak
	}
	aU = b + 60
	aV = 0
	H = j
	aW = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ds = m.G71
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	aX = 0
	du = Fn10766(m, H, aU, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == aX {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n != 0 {
		goto am
	}
	O = 867
	goto e
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ao
	}
	dn = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aN, do)
	a = m.M
	if dp == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aO = Fn10781(m, ar)
	a = m.M
	if aO != 0 {
		j = aO
		goto p
	}
	goto f
ap:
	if q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	aJ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	ar = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, di, ar, dj)
	a = m.M
	if G == S {
		goto an
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		j = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	j = G
	goto p
G:
	if l2 != 1 {
		goto af
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	l = R
	goto r
H:
	aq = 0
	dd = m.G1
	de = Fn10963(m, l3, l1+l2<<2, b+56, aq, b+52, l2, ao, dd+69057, aq)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if de < aq {
		goto ap
	}
	if l2 != 0 {
		l = q
		goto r
	}
	if q != 0 {
		l = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 69057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107542
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+106922, b+32)
	a = m.M
	goto b
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	goto H
ak:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
as:
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = b + 56
	aV = U
	H = as
	aW = 2
	goto al
am:
	dv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	r = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if r == 0 {
		goto au
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+136))
	if a4 != 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		c = r
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	c = r
P:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	dx = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[108])))
	s = m.Env.X_PyType_Lookup(m, a8, a9)
	a = m.M
	if s == a7 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if bb != 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	t = s
	bd = ba
az:
	dz = m.G32
	if bd == dz {
		goto aA
	}
	I = t
	y = 0
	bi = b + 60
	bj = -2147483648
aB:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	Z = Fn10766(m, I, bi, bj, at)
	a = m.M
	if y == at {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	if Z == bo {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(J)+92))
	au = dA
aC:
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	if u == 0 {
		goto aD
	}
	dB = m.G5
	if u != dB {
		goto aE
	}
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aC
	}
	av = 0
	aa = av
	d = av
	e = av
aF:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dD, ax, dE)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	v = K
aI:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[110])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aJ
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, v, bz)
	a = m.M
	i = dK
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dM = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[111])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bE == 0 {
		goto aL
	}
	dO = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	w = dO
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if w == 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = m.G32
	if dQ == dR {
		goto aN
	}
	o = 0
	x = i
	ab = b + 60
	ac = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bJ = 0
	p = Fn10766(m, x, ab, ac, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if o == bJ {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	if p == bQ {
		goto d
	}
	dS = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[112])))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bS == 0 {
		goto aO
	}
	dU = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, p, bR)
	a = m.M
	A = dU
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	if ad == aB {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dW = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[113])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	if b3 != 0 {
		goto aQ
	}
	dY = m.Env.PyObject_Call(m, c, b2, int32(0))
	a = m.M
	B = dY
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if B == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		k = A
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		k = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = A
	goto c
au:
	d7 = m.G4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetObject(m, d8, a3)
	a = m.M
	goto f
av:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, r, n, a2)
	a = m.M
	if a6 == 0 {
		goto f
	}
	c = a6
	goto P
t:
	aC = 867
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		f = aC
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		f = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aC
	goto a
aw:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto t
ax:
	W = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, s, n, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	if W == 0 {
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = W
	bd = dy
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto Z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	I = Y
	y = X
	bi = b + 56
	bj = 1
	goto aB
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aU:
	dC = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aa = u
	d = aw
	e = dC
	goto aF
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aa
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto d
aa:
	ay = Fn10781(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if ay == 0 {
		goto d
	}
	v = ay
	goto aI
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aJ:
	dL = m.Env.PyObject_GetAttr(m, v, bz)
	a = m.M
	i = dL
	goto aK
aL:
	dP = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	w = dP
	goto aM
aN:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	az = 2
	aA = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = L
	x = z
	ab = aA
	ac = az
	goto u
aO:
	dV = m.Env.PyObject_GetAttr(m, p, bR)
	a = m.M
	A = dV
	goto aP
aQ:
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+14230)
	a = m.M
	if d0 != 0 {
		goto ab
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		B = b4
		goto X
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	d2 = m.G1
	d3 = m.G24
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+53211)
	a = m.M
ab:
	B = 0
	goto X
ag:
	eb = m.G1
	ec = m.Env.Py_EnterRecursiveCall(m, eb+14230)
	a = m.M
	if ec != 0 {
		goto ac
	}
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, F, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		h = cj
		goto I
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed != 0 {
		goto ac
	}
	ee = m.G1
	ef = m.G24
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+53211)
	a = m.M
ac:
	h = 0
	goto I
ah:
	el = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aD = el
	goto ai
aj:
	if C == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	if D == cs {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if E == cv {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cy = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aa
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	if ah == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	en = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[114])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cH == 0 {
		goto aY
	}
	ep = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	g = ep
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	cI = 869
	if g == 0 {
		f = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
a0:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	N = m.Env.PyObject_VectorcallMethod(m, es, b+56, int32(-2147483647), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
F:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	if N == cP {
		f = cI
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		k = cS
		goto c
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	k = cU
	goto c
aY:
	eq = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	g = eq
	goto aZ
a1:
	aF = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cN = aF
a3:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto F
a2:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM
	goto a3
}
func Fn12170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, di, b, aK, as, at, aL, au, aM, av, aN, dj, dk, aO, dl, V int32
	var aP, aw, aQ, dm, aR, dn, aS, ax, do, W, dp, dq, dr, X, aT, aU int32
	var Y, aV, aW, Z, aX, ay, az, aA, aY, ds, aa, aZ, aB, dt, a0, du int32
	var a1, d, A, c, a2, dv, a3, dw, a4, dx, B, dy, a5, a6, a7, dz int32
	var dA, dB, ab, a8, a9, ac, ba, bb, bc, dC, k, dD, bd, be, dE, dF int32
	var dG, dH, bf, ad, bg, bh, bi, dI, dJ, bj, dK, bk, dL, dM, u, bl int32
	var bm, bn, bo, dN, dO, bp, dP, dQ, G, aC, bq, br, bs, dR, bt, bu int32
	var dS, dT, dU, dV, dW, bv, aD, bw, dX, dY, bx, dZ, d0, H, aE, by int32
	var bz, bA, d1, bB, d2, bC, d3, d4, v, ae, bD, bE, bF, bG, l, d5 int32
	var bH, d6, bI, d7, d8, w, n, bJ, bK, bL, d9, ea, bM, eb, bN, ec int32
	var bO, ed, ee, x, ef, eg, eh, o, bP, bQ, bR, ei, ej, ek, q, bS int32
	var el, em, bT, en, eo, bU, bV, bW, bX, bY, I, bZ, b0, b1, b2, ep int32
	var eq, J, b3, b4, af, aF, b5, b6, b7, er, b8, es, b9, et, eu, g int32
	var ev, ew, ca, cb, cc, ex, ag, aG, cd, f, ey, ce, ez, cf, eA, eB int32
	var h, cg, eC, eD, ch, ci, cj, eE, ah, aH, ck, r, e, cl, cm, eF int32
	var cn, eG, co, eH, cp, cq, cr, eI, cs, ct, cu, eJ, cv, eK, cw, cx int32
	var cy, cz, cA, eL, cB, eM, cC, eN, cD, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, ai, C, aj, ak, K, al, cE, cF, cG, cH, cI, cJ int32
	var s, cK, cL, cM, cN, y, cO, eZ, e0, cP, cQ, cR, cS, cT, z, cU int32
	var D, L, N, O, cV, cW, P, Q, R, cX, cY, E, F, am, an, cZ int32
	var c0, ao, c1, aI, c2, c3, c4, c5, i, j, c6, S, aJ, c7, c8, c9 int32
	var p, t, da, db, ap, dc, dd, aq, de, df, ar, dg, dh, T int32
	var e1, e2 int64
	var e3, e4 float64
	_, _, _, _ = dr, dy, dB, eW
	U = 0
	di = m.G0
	b = di - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	if l3 == U {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto k
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 13123
	dy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	a5 = B + 7868
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 1 {
		goto al
	}
	a6 = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if l2 < 1 {
		goto an
	}
	a7 = B + 29282
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, B+106922, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	bc = m.G1
	Fn11831(m, bc+13100, 974, bc+1278)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
D:
	if k != 0 {
		goto ap
	}
	i = 995
	j = d
a:
	c6 = m.G1
	Fn11831(m, c6+13100, i, c6+1278)
	a = m.M
	p = 0
	t = j
d:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		T = p
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		T = p
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		T = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	T = p
	goto g
aq:
	dC = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = dC
	goto D
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ar:
	dv = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[119])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if a4 == 0 {
		goto aq
	}
	dx = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = dx
	goto D
z:
	switch l2 + -1 {
	case 0:
		ay = 0
		az = U
		goto F
	case 1:
		aW = U
		goto G
	case 2:
		goto as
	default:
		goto ai
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
A:
	dj = m.G1
	dk = Fn12017(m, l3, l1+l2<<2, b+96, b+72, l2, as, dj+13123)
	a = m.M
	if dk < 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		aw = aO
		goto at
	}
	dl = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[118])))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	aw = V
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		ax = aQ
		goto av
	}
	dm = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aR {
		goto aw
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aR + 1
aw:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	ax = aS
av:
	if l2 != 0 {
		d = aw
		A = ax
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do != 0 {
		d = aw
		A = ax
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 13123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 107542
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+106922, b+48)
	a = m.M
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	goto A
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto B
ah:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto C
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if ay != 0 {
		aB = ay
		goto aB
	}
	ds = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[118])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	aB = aa
aB:
	if az != 0 {
		d = aB
		A = az
		goto h
	}
	dt = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a0 {
		goto aD
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a0 + 1
aD:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	d = aB
	A = a1
	goto h
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	ay = Z
	az = aW
	goto F
as:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	aW = Y
	goto G
aj:
	a5 = B + 8549
	goto ak
al:
	a6 = 1
	goto am
an:
	a7 = B + 107542
	goto ao
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	c9 = m.G1
	Fn11831(m, c9+13100, aJ, c9+1278)
	a = m.M
	p = 0
	t = d
	goto d
ap:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
	if k != bd {
		goto aG
	}
	ad = 1
q:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if ad == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		p = c
		t = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	p = c
	t = d
	goto d
aG:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = m.G27
	if be == dE {
		dF = *(*int32)(unsafe.Add(a, uint32(k)+8))
		ad = dF & 1
		goto q
	}
	dG = m.G25
	if be == dG {
		e3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
		ad = base.F64_eq(e3, float64(0))
		goto q
	}
	dH = m.Env.PyObject_RichCompare(m, k, bd, int32(2))
	a = m.M
	bf = Fn12046(m, dH)
	a = m.M
	if 0 <= bf {
		ad = bf
		goto q
	}
	S = k
	aJ = 995
	goto p
aH:
	dI = m.G5
	if A != dI {
		goto aI
	}
	l = d
r:
	d5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bI == 0 {
		goto aJ
	}
	d7 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	w = d7
aK:
	if w != 0 {
		goto aL
	}
	i = 1005
	j = l
	goto a
J:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	i = c4
	j = d
	goto a
aI:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[119])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bk == 0 {
		goto aM
	}
	dL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	u = dL
aN:
	if u != 0 {
		goto aO
	}
	i = 999
	j = d
	goto a
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	u = dM
	goto aN
aO:
	bl = Fn12062(m, A, u)
	a = m.M
	if !(0 <= bl) {
		S = u
		aJ = 999
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bl == 0 {
		goto aP
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	bp = 1000
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	G = Fn11824(m, dQ, b+100, -2147483647)
	a = m.M
	if G == bo {
		i = bp
		j = d
		goto a
	}
	aC = 0
	Fn11865(m, G, aC, aC, aC)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		i = bp
		j = d
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	bs = 1000
	if br != 0 {
		i = bs
		j = d
		goto a
	}
	c4 = bs
	c5 = G
	goto J
aP:
	dR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[118])))
	if d == bt {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G27
	if bu != dS {
		goto aQ
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT&-6 != 8 {
		goto aR
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = base.B2i32(dU != 1)
M:
	if aD == 0 {
		goto L
	}
aR:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dY
	bx = 1002
	dZ = m.G34
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	H = Fn11824(m, d0, b+100, -2147483647)
	a = m.M
	if H == bw {
		i = bx
		j = d
		goto a
	}
	aE = 0
	Fn11865(m, H, aE, aE, aE)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		i = bx
		j = d
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	bA = 1002
	if bz == 0 {
		c4 = bA
		c5 = H
		goto J
	}
	i = bA
	j = d
	goto a
L:
	d1 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[119])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bC == 0 {
		goto aS
	}
	d3 = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	v = d3
aT:
	if v != 0 {
		goto aU
	}
	i = 1003
	j = d
	goto a
aQ:
	dV = m.G25
	if bu == dV {
		e4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aD = base.F64_ne(e4, float64(1))
		goto M
	}
	dW = m.Env.PyObject_RichCompare(m, d, bt, int32(3))
	a = m.M
	bv = Fn12046(m, dW)
	a = m.M
	if 0 <= bv {
		aD = bv
		goto M
	}
	i = 1001
	j = d
	goto a
aS:
	d4 = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	v = d4
	goto aT
aU:
	ae = Fn12064(m, v, A)
	a = m.M
	if ae == 0 {
		S = v
		aJ = 1003
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		l = ae
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		l = ae
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ae
	goto r
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	w = d8
	goto aK
aL:
	n = Fn12064(m, w, l)
	a = m.M
	if n != 0 {
		goto aV
	}
	bJ = 0
	aj = bJ
	ak = bJ
	K = w
	al = 1005
O:
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if aj == 0 {
		E = ak
		F = al
		goto i
	}
	cG = aj
	cH = ak
	cI = al
aW:
	D = cG
	L = cH
	N = 0
	O = cI
s:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if N == 0 {
		E = L
		F = O
		goto i
	}
	P = L
	Q = N
	R = O
R:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		E = P
		F = R
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		E = P
		F = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = P
	F = R
i:
	if E == 0 {
		ao = F
		goto t
	}
	am = E
	an = F
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		ao = an
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		ao = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = an
t:
	c1 = m.G1
	Fn11831(m, c1+13100, ao, c1+1278)
	a = m.M
	if n != 0 {
		aI = 0
		goto u
	}
	p = 0
	t = l
	goto d
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	p = aI
	t = l
	goto d
b:
	cU = m.G1
	Fn11831(m, cU+13100, z, cU+1278)
	a = m.M
	aI = 0
	goto u
c:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto aY
	}
	P = c
	Q = s
	R = 1011
	goto R
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
	s = e
	goto c
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[120])))
	bM = Fn12101(m, n, ea)
	a = m.M
	if !(0 <= bM) {
		z = 1006
		goto b
	}
	if bM == 0 {
		goto aZ
	}
	eb = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[121])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bO == 0 {
		goto a0
	}
	ed = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	x = ed
a1:
	if x != 0 {
		goto a2
	}
	z = 1009
	goto b
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
a3:
	er = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[122])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b9 == 0 {
		goto a4
	}
	et = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	g = et
a5:
	if g != 0 {
		goto a6
	}
	am = c
	an = 1011
	goto aX
a0:
	ee = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	x = ee
	goto a1
a2:
	ef = m.G1
	eg = Fn12144(m, x)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[126])))
	o = Fn12018(m, eg, eh)
	a = m.M
	if o == 0 {
		bP = 0
		D = x
		L = bP
		N = bP
		O = 1009
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ei = m.G1
	ej = Fn12144(m, l)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[126])))
	q = Fn12018(m, ej, ek)
	a = m.M
	if q == 0 {
		P = 0
		Q = o
		R = 1009
		goto R
	}
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bV = 25
	bW = 31
	bX = 2
	bY = 7
	I = Fn12061(m, b+96, 4, en+eo+55, bU<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bU)>>(uint(bX)%32))&bY|(bT<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bT)>>(uint(bX)%32))&bY))
	a = m.M
	if I == 0 {
		D = q
		L = 0
		N = o
		O = 1008
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	J = Fn11824(m, eq, b+92, -2147483647)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	af = 1007
	if J == 0 {
		z = af
		goto b
	}
	aF = 0
	Fn11865(m, J, aF, aF, aF)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		z = af
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		z = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = af
	goto b
a4:
	eu = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	g = eu
	goto a5
a6:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = m.G27
	if ev != ew {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca <= 1073741823 {
		goto a8
	}
	f = g
v:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[123])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto a9
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	h = eA
ba:
	cg = 1011
	if h == 0 {
		cG = f
		cH = c
		cI = cg
		goto aW
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = m.G27
	if eC != eD {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto bc
	}
	r = h
w:
	e = m.Env.PyNumber_Lshift(m, r, l)
	a = m.M
	if e == 0 {
		D = f
		L = c
		N = r
		O = cg
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	eF = m.G5
	if f == eF {
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G27
	if cn != eG {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(co) {
		goto be
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cp = eH * (1 - co&3)
	if cp != 0 {
		goto bf
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		ai = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
	if f != 0 {
		s = f
		goto c
	}
	C = e
e:
	aj = f
	ak = c
	K = C
	al = 1011
	goto O
ac:
	if 1073741823 < aG {
		f = ag
		goto v
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		f = ag
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = ag
	goto v
a7:
	cc = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cc != 0 {
		goto bg
	}
	aj = 0
	ak = c
	K = g
	al = 1011
	goto O
a8:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	ag = g
	aG = cb
	goto ac
bg:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = cc
	aG = ex
	goto ac
a9:
	eB = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	h = eB
	goto ba
ad:
	if 1073741823 < aH {
		r = ah
		goto w
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		r = ah
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = ah
	goto w
bb:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj == 0 {
		C = h
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = cj
	aH = eE
	goto ad
bc:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ah = h
	aH = ci
	goto ad
y:
	if ai != 0 {
		s = ai
		goto c
	}
	C = e
	goto e
bd:
	eX = m.G5
	eY = m.Env.PyNumber_And(m, eX, e)
	a = m.M
	ai = eY
	goto y
x:
	cz = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if cz == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+52))
	if cA == 0 {
		goto j
	}
	eL = m.G39
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if eL != cB {
		ai = cB
		goto y
	}
	eM = m.G39
	cC = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < cC {
		goto j
	}
	eN = m.G39
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = cD
	if cD != 0 {
		goto j
	}
	eO = m.G39
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 38
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+107322, b+32)
	a = m.M
	C = e
	goto e
ae:
	eK = m.G27
	cw = *(*int32)(unsafe.Add(a, uint32(eK)+48))
	if cw == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if cx == 0 {
		goto x
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if cy != 0 {
		s = cy
		goto c
	}
	C = e
	goto e
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eJ&1 == 0 {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv < 1073741824 {
		cJ = cv
		goto V
	}
	s = e
	goto c
bf:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cr) {
		goto ae
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = eI * (1 - cr&3)
	if cs != 0 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ct {
		s = e
		goto c
	}
	cJ = ct
	goto V
bh:
	cu = m.Env.PyLong_FromSsize_t(m, cs&cp)
	a = m.M
	if cu != 0 {
		s = cu
		goto c
	}
	C = e
	goto e
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cO + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cP = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ag
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if cP != 0 {
		aI = cP
		goto u
	}
	z = 1010
	goto b
}
