//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p81"
	"unsafe"
)

func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 13528
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 99017
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, al+98397, b+80)
	a = m.M
c:
	dW = m.G1
	Fn1009(m, dW+13501, 1311, dW+2354)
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
	Fn1009(m, dN+13501, i, dN+2354)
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
	dy = 99017
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dx + dy
	ff = m.G39
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dx+49410, b+32)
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
	fe = Fn1263(m)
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
	Fn1009(m, dq+13501, 1315, dq+2354)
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
	j = Fn1001(m, S, bm, bn)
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
	ee = m.G33
	if c == ee {
		goto N
	}
	ef = m.G34
	if c == ef {
		goto N
	}
	eg = m.G5
	if c != eg {
		goto az
	}
N:
	eh = m.G33
	bv = base.B2i32(c == eh)
aA:
	if bv == 0 {
		goto O
	}
	bw = 0
	w = Fn1176(m, c, bw, bw)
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
	d9 = m.G8
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bg, ea)
	a = m.M
	if eb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bh = Fn1012(m, aI)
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
	d0 = Fn1155(m, l3, l1+l2<<2, b+136, aH, b+132, l2, aF, dZ+13528, aH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj + 13528
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj + 99017
	d1 = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aj+98397, b+112)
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
	e9 = m.G22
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
	f = Fn1001(m, ac, cJ, cI)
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
	e = Fn1001(m, X, b4, b3)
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
	ek = m.G8
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bz, el)
	a = m.M
	if em == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bA = Fn1012(m, aL)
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
	y = Fn1176(m, c, bG, bG)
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
	ep = m.G8
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bJ, eq)
	a = m.M
	if er == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bK = Fn1012(m, aM)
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
	ev = m.G8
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
	bT = Fn1012(m, aN)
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
	eA = m.G8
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
	bW = Fn1012(m, aO)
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
	eF = m.G16
	if b9 == eF {
		goto a9
	}
	eG = m.G22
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
	eS = Fn1263(m)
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
	eJ = m.G39
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+98481, b+48)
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
	ci = 26280
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch + ci
	eM = m.G39
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, ch+49410, b+64)
	a = m.M
	o = aS
	p = e
	q = cg
	goto b
bh:
	ci = 99017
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
	eR = Fn1266(m, eQ, 2)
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
	eV = m.G16
	if cO == eV {
		goto bl
	}
	eW = m.G22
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
	eZ = m.G39
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+98481, b)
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
	cX = 26280
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW + cX
	e2 = m.G39
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cW+49410, b+16)
	a = m.M
	o = aZ
	p = f
	q = cV
	goto b
bt:
	cX = 99017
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
	e7 = Fn1266(m, e6, 2)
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
	dy = 26280
	goto aw
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 40080
	eu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ao
	}
	bN = J + 7019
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
	bP = J + 26280
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	ev = m.G26
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, J+98397, b)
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
	Fn2297(m, bW+40067, 159, bW+2516)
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
	Fn2297(m, dT+40067, aD, dT+2516)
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
	eI = m.G22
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
	eN = m.G16
	if cz == eN {
		goto ax
	}
	eO = m.G22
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
	Fn2297(m, cm+40067, 174, cm+2516)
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
	ey = m.G8
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bY = Fn2300(m, a0)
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
	ed = Fn2386(m, l3, l1+l2<<2, b+112, b+144, l2, aM, ec+40080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al + 40080
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al + 99017
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, al+98397, b+80)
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
	bN = J + 7679
	goto ap
aq:
	bO = 1
	goto ar
as:
	bP = J + 99017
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
	eE = m.G22
	if cf == eE {
		goto a5
	}
	eF = m.G16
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
		Fn2297(m, ci+40067, 176, ci+2516)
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
	fe = Fn2390(m)
	a = m.M
	if fe != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	dA = m.G1
	if C != 0 {
		goto a9
	}
	dB = 26280
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA + dB
	ff = m.G39
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dA+49410, b+64)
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
	eK = m.G37
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn2319(m, cu, eL)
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
	eR = m.G39
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+98481, b+32)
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
	cI = 26280
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH + cI
	eU = m.G39
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cH+49410, b+48)
	a = m.M
	q = d
	r = f
	s = a9
	t = c
	u = g
	v = cG
	goto a
bi:
	cI = 99017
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
	eZ = Fn2391(m, eY, 2)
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
	e2 = m.G8
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, c4, e3)
	a = m.M
	if e4 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c5 = Fn2300(m, be)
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
	aB = Fn2289(m, W, di, dh)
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
	e7 = m.G8
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, db, e8)
	a = m.M
	if e9 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dc = Fn2300(m, bf)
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
	dB = 99017
	goto ba
}
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77850
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bf = p + 7019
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
	bh = p + 26280
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	dN = m.G26
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, p+98397, b)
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
	Fn2297(m, bu+75944, 185, bu+2516)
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
	Fn2297(m, cG+75944, g, cG+2516)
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
	dQ = m.G8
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
	c1 = Fn2386(m, l3, l1+l2<<2, b+64, b+96, l2, ad, c0+77850)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 99017
	dm = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, F+98397, b+32)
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
	bf = p + 7679
	goto af
ag:
	bg = 1
	goto ah
ai:
	bh = p + 99017
	goto aj
K:
	dU = m.G5
	bw = Fn2300(m, au)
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
	dX = m.G8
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
	bz = Fn2300(m, av)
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
	R = Fn2289(m, u, bL, bM)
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
	d2 = m.G8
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
	bG = Fn2300(m, aw)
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
	eq = m.G8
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
	ch = Fn2300(m, az)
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
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ev = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	f4 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 4353
	eE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto an
	}
	ca = B + 7019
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
	cc = B + 26280
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	eF = m.G26
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, B+98397, c)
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
	Fn2814(m, cf+4330, 1050, cf+3024)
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
	Fn2814(m, eh+4330, bV, eh+3024)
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
	eN = m.G22
	if cp == eN {
		goto au
	}
	eO = m.G16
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
	eV = m.G22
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
	e0 = m.G16
	if cG == e0 {
		goto aA
	}
	e1 = m.G22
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
	fd = m.G12
	if R != fd {
		goto aD
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = m.G12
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
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[32])))
	if b == dG {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fW = m.G11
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[33])))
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
	ex = Fn2916(m, l3, l1+l2<<2, c+112, bf, c+104, l2, bc, ew+4353, bf)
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
	ar = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as + 4353
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as + 7679
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = as + 99017
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+98397, c+80)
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
	av = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[34])))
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
	ca = B + 7679
	goto ao
ap:
	cb = 1
	goto aq
ar:
	cc = B + 99017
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
	f0 = Fn2951(m)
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
	dY = 26280
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dX + dY
	f1 = m.G39
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, dX+49410, c+64)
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
	eX = m.G37
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn2838(m, cD, eY)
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
	e4 = m.G39
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, e3+98481, c+32)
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
	cO = 26280
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cN + cO
	e7 = m.G39
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cN+49410, c+48)
	a = m.M
	u = k
	C = e
	D = f
	E = l
	F = d
	G = i
	goto d
a4:
	cO = 99017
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
	fc = Fn2950(m, fb, 2)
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
	fO = m.G33
	if q == fO {
		goto af
	}
	fP = m.G34
	if q == fP {
		goto af
	}
	fQ = m.G5
	if q != fQ {
		goto a9
	}
af:
	fR = m.G33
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
	fh = m.G11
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
	fi = m.G11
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
	ff = m.G11
	if c6 != ff {
		goto e
	}
	fg = Fn2941(m, b, d)
	a = m.M
	s = fg
	goto c
bb:
	fs = m.G15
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
	fu = m.G15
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
	fl = m.G12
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
	fn = m.G33
	if p == fn {
		goto ag
	}
	fo = m.G34
	if p == fo {
		goto ag
	}
	fp = m.G5
	if p != fp {
		goto bl
	}
ag:
	fq = m.G33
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
	fw = m.G17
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
	fx = m.G17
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
	fF = m.G25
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
	fG = m.G25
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
	fB = m.G25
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
	fK = m.G17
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
	fY = m.G12
	if dH == fY {
		f7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bM = base.F64_eq(f7, float64(0))
		goto R
	}
	dI = 0
	fZ = m.Env.PyObject_RichCompare(m, b, dG, int32(2))
	a = m.M
	dJ = Fn2939(m, fZ)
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
	dY = 99017
	goto aY
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4135(m, l0)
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
	ag = Fn4150(m, e)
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
	ah = m.G48
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn4138(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 10497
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
	ak = m.G48
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G37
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
	ap = m.G30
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
	aq = m.G30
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
	ar = m.G30
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 10491
	goto r
s:
	ad = 10529
	goto t
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn4135(m, l0)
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
	aZ = m.G48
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
	bd = Fn4150(m, c)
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
	b3 = Fn4138(m, l0, B, b+32, B)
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
	bG = m.G44
	if bF == bG {
		x = l3
		goto l
	}
	bH = m.G1
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+59738)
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
	a5 = m.G30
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
	bb = m.G30
	if g == bb {
		n = t
		goto e
	}
	goto d
s:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36])))
	if al != bf {
		goto V
	}
	am = Fn4144(m, c, l1, l2, l3, l4, l5)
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
	Fn4139(m, l0)
	a = m.M
	goto h
V:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4144(m, bi, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		h = an
		goto g
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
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
	bv = Fn4114(m, e, b+32|4, at+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = bv
	goto m
aa:
	bp = m.G1
	bq = m.Env.Py_EnterRecursiveCall(m, bp+12836)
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
	bt = m.G28
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+47128)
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
	by = Fn4151(m, bx, b+32)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = 0
	bz = Fn4138(m, l0, o, b+60, aA)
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
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[35])))
	aD = 0
	Fn4142(m, i, base.B2i32(bC == bD), aD)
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
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+54897)
	a = m.M
	goto a
z:
	bZ = m.G1
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+42924)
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
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, bV+88304, b)
	a = m.M
	A = p
	goto ai
I:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
	aS = 0
	Fn4142(m, k, base.B2i32(b5 == b6), aS)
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
func Fn4150(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	if h != A {
		goto e
	}
	B = Fn4133(m, l0, b+4)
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
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn4133(m, F, b+8)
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	if h == H {
		I = Fn4153(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	if h == K {
		L = Fn4154(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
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
	l = Fn4114(m, f, b+8|4, -2147483648)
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
func Fn4153(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G48
	k = Fn4158(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G37
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G48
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
	aA = m.G65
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
	m.Env.PyErr_SetString(m, aR, aP+10529)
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
	av = m.G30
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
	aw = m.G30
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
	ax = m.G30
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
	aG = m.G30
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
	aM = m.G30
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4154(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G48
	k = Fn4159(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G37
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G48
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
	aA = m.G65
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
	m.Env.PyErr_SetString(m, aR, aP+10529)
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
	av = m.G30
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
	aw = m.G30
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
	ax = m.G30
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
	aG = m.G30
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
	aM = m.G30
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+14653)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn4160(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6697
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+52035, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+98608)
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
	B = Fn4144(m, g, A, i, j, 0, 1)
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
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+14653)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn4160(m, au, G, 0)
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
	z = 57271
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+52035, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+98522)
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
	z = 5447
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G65
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G48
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
	aL = m.G37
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
	m.Env.PyErr_SetString(m, az, ax+10491)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn4144(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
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
	aG = m.G30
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
	aH = m.G30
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
	aI = m.G30
	c = base.B2i32(d == aI)
	goto a
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, dV, b, c, dW, dX, a8, dY, dZ, d0, a9, d1, aB, d2, U, ba int32
	var bb, d3, d4, d5, aC, aD, aE, bc, bd, be, bf, bg, d6, d7, bh, d8 int32
	var aF, aG, aH, bi, bj, bk, t, d9, ea, ag, aI, bl, bm, bn, bo, I int32
	var V, bp, bq, br, y, bs, bt, bu, bv, bw, aJ, eb, bx, by, z, ec int32
	var bz, bA, bB, u, ed, bC, bD, A, bE, bF, bG, ah, ee, bH, B, ef int32
	var ai, aK, bI, bJ, bK, bL, J, W, bM, bN, bO, K, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, eg, eh, aj, bX, bY, aL, X, l, bZ, b0, ei, aM int32
	var C, ej, b1, aN, b2, aO, b3, ek, o, p, q, b4, el, b5, aP, em int32
	var b6, en, eo, v, ak, ep, eq, er, al, b7, D, b8, es, et, eu, L int32
	var b9, ca, cb, cc, cd, ce, cf, aQ, cg, ch, Y, Z, aa, ab, ci, cj int32
	var ck, cl, cm, cn, am, co, cp, cq, i, j, f, k, E, cr, ev, ew int32
	var ex, N, ey, cs, ez, eA, eB, ct, eC, eD, eE, eF, F, cu, cv, cw int32
	var cx, cy, cz, cA, eG, cB, eH, cC, eI, eJ, n, w, ac, O, x, eK int32
	var eL, eM, eN, eO, aR, cD, cE, eP, eQ, eR, eS, aS, r, P, s, cF int32
	var an, cG, cH, cI, cJ, ao, cK, cL, ap, cM, cN, cO, aq, cP, cQ, cR int32
	var ar, cS, cT, cU, as, cV, cW, cX, cY, cZ, c0, c1, c2, c3, e, eT int32
	var c4, eU, c5, eV, eW, eX, c6, eY, eZ, e0, e1, G, c7, c8, c9, da int32
	var db, dc, dd, e2, at, de, df, aT, aU, dg, dh, di, e3, e4, e5, H int32
	var aV, dj, dk, e6, e7, d, au, dl, dm, av, dn, do, aw, dp, dq, e8 int32
	var dr, ds, e9, g, fa, h, fb, fc, fd, fe, dt, ff, du, aW, dv, aX int32
	var aY, dw, dx, aZ, dy, fg, ad, dz, a0, a1, dA, fh, dB, a2, Q, fi int32
	var fj, fk, ax, a3, dC, a4, dD, fl, dE, a5, dF, fm, dG, ae, a6, fn int32
	var a7, ay, dH, dI, az, dJ, dK, dL, fo, fp, R, af, dM, dN, fq, fr int32
	var dO, dP, dQ, dR, S, fs, dS, dT int32
	var dU, aA, ft int64
	T = 0
	dV = m.G0
	b = dV - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dW {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		dS = b
		dT = T
	}
as:
	m.G0 = dS + 64
	return dT
f:
	fs = *(*int32)(unsafe.Add(a, uint32(S)+52))
	dS = S
	dT = fs
	goto as
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5346(m, l0)
	a = m.M
	S = b
	goto f
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e8 == 0 {
		goto l
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+88))
	if ds != 0 {
		goto at
	}
	g = 0
au:
	fa = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	if g == h {
		goto av
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if -1 < fc {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fd&64 == 0 {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fe)+84))
	if -1 < dt {
		goto I
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ff&64 == 0 {
		goto I
	}
	du = 1
	if g == h {
		ad = du
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aW == 0 {
		goto aw
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= dv {
		goto ax
	}
	dz = 0
ay:
	a7 = dz
J:
	if a7 == 0 {
		goto d
	}
av:
	Fn5432(m, dr, b+16, b+60, b+56)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL + 43988
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	R = m.Env.PyObject_CallFunction(m, fp, dL+26280, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		goto az
	}
	if af == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dN
	if dN == 0 {
		dQ = af
		goto K
	}
d:
	dR = m.G1
	Fn5337(m, dR+85870, d, dR+2695)
	a = m.M
	goto l
aA:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, by)
	a = m.M
	d = aJ
	goto a
h:
	aV = 16
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		d = aV
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		d = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto a
aB:
	e4 = m.G4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetObject(m, e5, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = u
	goto h
i:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < di {
		goto l
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = di + 1
	goto l
L:
	if 1073741823 < aU {
		goto i
	}
	dg = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
b:
	if e == 0 {
		goto i
	}
	eT = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[43])))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eU)+64))
	if c5 != 0 {
		goto aC
	}
	eV = m.Env.PyObject_Call(m, e, c4, int32(0))
	a = m.M
	G = eV
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	c9 = 16
	if G == 0 {
		d = c9
		goto a
	}
	da = Fn5431(m, l0, G, b+52)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if da == 1 {
		goto aD
	}
	if da != 0 {
		d = c9
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	aT = dd
	aU = e2
	goto L
P:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	e = c2
	goto b
aE:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == cO {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == cR {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ac
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	if as == cV {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		e = O
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		e = O
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		e = O
		goto b
	}
	c2 = O
	c3 = x
	goto P
e:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	if an == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	ao = 16
	if s == 0 {
		d = ao
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		d = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ao
	goto a
z:
	eK = m.G33
	if n == eK {
		goto Q
	}
	eL = m.G34
	if n == eL {
		goto Q
	}
	eM = m.G5
	if n != eM {
		goto aF
	}
Q:
	eN = m.G33
	aR = base.B2i32(n == eN)
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if aR < 0 {
		r = w
		P = ac
		s = x
		goto e
	}
	if aR != 0 {
		goto aE
	}
	eP = m.Env.PyThreadState_Get(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5363(m, eP, eQ, eR, eS)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	r = w
	P = ac
	s = x
	goto e
c:
	cr = m.G1
	Fn5337(m, cr+85683, E, cr+2695)
	a = m.M
	Fn5432(m, l1, b+40, b+48, b+44)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	N = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if N == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cs != 0 {
		goto aH
	}
	ez = m.Env.PyObject_Call(m, f, N, int32(0))
	a = m.M
	F = ez
S:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if F == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	cy = Fn5431(m, l0, F, b+52)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if cy == 1 {
		goto aI
	}
	if cy != 0 {
		r = i
		P = j
		s = k
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	n = eG
	w = i
	ac = j
	O = cB
	x = k
	goto z
aJ:
	if 1073741823 < al {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	cq = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = o
	j = p
	f = l
	k = q
	E = ak
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto f
W:
	if Y == 0 {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto C
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if ab == 0 {
		e = aa
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		e = aa
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn == 0 {
		c2 = aa
		c3 = ab
		goto P
	}
	e = aa
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = ei
aL:
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C == 0 {
		goto aM
	}
	ej = m.G5
	if C != ej {
		goto aN
	}
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b1 != 0 {
		aM = b1
		goto aL
	}
	aN = 0
	o = aN
	p = aN
	q = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[44])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if b6 == b4 {
		goto aP
	}
	en = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aP, b5)
	a = m.M
	v = en
aQ:
	ak = 17
	if v == 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	er = m.Env.PyObject_SetItem(m, ep, v, eq)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if er < 0 {
		goto aJ
	}
	if 1073741823 < al {
		goto Y
	}
	b7 = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b8 + 1
aR:
	ft = *(*int64)(unsafe.Add(a, uint32(c)+8))
	es = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(ft, int64(32))
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+16, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = 18
	if L == cb {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	cd = Fn5431(m, l0, L, b+52)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if cd == 1 {
		goto aK
	}
	if cd != 0 {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Y = o
	Z = p
	aa = l
	ab = q
	goto W
ac:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ea = m.G32
	if d9 == ea {
		goto aS
	}
	I = 0
	V = t
	bp = b + 20
	bq = -2147483648
aT:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	y = Fn5362(m, V, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if I == br {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto ad
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	aJ = 16
	if y == bw {
		d = aJ
		goto a
	}
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[46])))
	z = m.Env.X_PyType_Lookup(m, bx, by)
	a = m.M
	if z == 0 {
		goto aA
	}
	ec = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if bz != 0 {
		goto aU
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		u = z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bA + 1
	u = z
ae:
	ed = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[47])))
	A = m.Env.X_PyType_Lookup(m, bC, bD)
	a = m.M
	if A == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+136))
	if bF != 0 {
		goto aV
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	bH = bE
	B = A
aX:
	ef = m.G32
	if bH == ef {
		goto aY
	}
	J = 0
	W = B
	bM = b + 20
	bN = -2147483648
aZ:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = Fn5362(m, W, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if J == bO {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto af
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	if K == bT {
		H = u
		goto h
	}
	bU = Fn5431(m, l0, K, b+52)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto ag
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if bU == 1 {
		goto a0
	}
	if bU != 0 {
		H = u
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = eg
	X = eh
	l = u
	goto D
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto a1
	}
	d = 16
	goto a
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aA
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	if l2 == 0 {
		r = aG
		P = aF
		s = aH
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		n = l2
		w = aG
		ac = aF
		O = bh
		x = aH
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	n = l2
	w = aG
	ac = aF
	O = bh
	x = aH
	goto z
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dU
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dU
	if l2 != 0 {
		Y = bd
		Z = bg
		aa = be
		ab = bf
		goto W
	}
	i = bd
	j = bg
	f = be
	k = bf
	E = 18
	goto c
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if l2 == 0 {
		H = aD
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bc {
		aL = l2
		X = aE
		l = aD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc + 1
	aL = l2
	X = aE
	l = aD
	goto D
an:
	dX = m.G5
	if l2 == dX {
		goto a2
	}
	a8 = 15
	if l2 == 0 {
		d = a8
		goto a
	}
	dY = m.G1
	dZ = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+60006)
	a = m.M
	d = a8
	goto a
a2:
	a9 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	aB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if U == 0 {
		goto a3
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	t = U
	goto ac
a3:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto ah
	}
	d3 = m.G8
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bb, d4)
	a = m.M
	if d5 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 16
	goto a
ah:
	aC = Fn5377(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if aC != 0 {
		t = aC
		goto ac
	}
	d = 16
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a1:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	aT = l2
	aU = bk
	goto L
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto ai
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	I = aI
	V = ag
	bp = b + 16
	bq = 1
	goto aT
aU:
	bB = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, z, y, bx)
	a = m.M
	if bB == 0 {
		d = aJ
		goto a
	}
	u = bB
	goto ae
aV:
	ah = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, A, y, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah == 0 {
		H = u
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = ee
	B = ah
	goto aX
aY:
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bI {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bI + 1
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aj
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	J = aK
	W = ai
	bM = b + 16
	bN = 1
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto f
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
bb:
	ek = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = aO
	p = C
	q = ek
	goto aO
aP:
	eo = m.Env.PyObject_GetAttr(m, aP, b5)
	a = m.M
	v = eo
	goto aQ
aH:
	eA = m.G1
	eB = m.Env.Py_EnterRecursiveCall(m, eA+12836)
	a = m.M
	if eB != 0 {
		goto ak
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, f, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		F = ct
		goto S
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto ak
	}
	eD = m.G1
	eE = m.G28
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+47128)
	a = m.M
ak:
	F = 0
	goto S
aI:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eH
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cC
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto f
aF:
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = eO
	goto aG
aC:
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+12836)
	a = m.M
	if eX != 0 {
		goto al
	}
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, e, c4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		G = c6
		goto M
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto al
	}
	eZ = m.G1
	e0 = m.G28
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+47128)
	a = m.M
al:
	G = 0
	goto M
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto f
at:
	e9 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	g = e9
	goto au
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a7 = fn
	goto J
I:
	if dt&67108864 == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= a0 {
		goto bc
	}
	a6 = 0
am:
	a7 = a6
	goto J
g:
	dz = ad
	goto ay
aw:
	aZ = g
bd:
	if aZ == 0 {
		goto be
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if dy != h {
		aZ = dy
		goto bd
	}
	ad = du
	goto g
ax:
	aX = aW + 16
	aY = dv + -1
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(aX)))
	dx = base.B2i32(dw == h)
	if dw == h {
		ad = dx
		goto g
	}
	if aY != 0 {
		aX = aX + 4
		aY = aY + -1
		goto bf
	}
	ad = dx
	goto g
be:
	fg = m.G30
	ad = base.B2i32(h == fg)
	goto g
bc:
	a1 = h + 16
	dA = a0
bg:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if g == fh {
		goto bh
	}
	dB = dA + -1
	if dB != 0 {
		a1 = a1 + 4
		dA = dB
		goto bg
	}
	a2 = 0
bi:
	Q = *(*int32)(unsafe.Add(a, uint32(h+16+a2<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if -1 < fj {
		goto j
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if fk&64 == 0 {
		goto j
	}
	ax = 1
	if g == Q {
		ae = ax
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if a3 == 0 {
		goto bj
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if dC < 1 {
		goto j
	}
	a4 = a3 + 16
	dD = dC
bk:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fl == Q {
		ae = ax
		goto k
	}
	dE = dD + -1
	if dE == 0 {
		goto j
	}
	a4 = a4 + 4
	dD = dE
	goto bk
bh:
	a6 = 1
	goto am
k:
	a6 = ae
	goto am
bl:
	ae = 0
	goto k
j:
	dG = a2 + 1
	if dG != a0 {
		a2 = dG
		goto bi
	}
	goto bl
bj:
	a5 = g
bm:
	if a5 == 0 {
		goto bn
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if dF != Q {
		a5 = dF
		goto bm
	}
	ae = ax
	goto k
bn:
	fm = m.G30
	if Q == fm {
		ae = ax
		goto k
	}
	goto j
K:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	goto d
az:
	m.Env.PyException_SetCause(m, R, af)
	a = m.M
	fq = m.G6
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, R)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dP
	if dP != 0 {
		goto d
	}
	dQ = R
	goto K
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fl = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 5746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 26280
	d2 = m.G26
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aE+98397, b)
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
	Fn7660(m, dX+5727, 842, dX+1735)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 5746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 26280
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, a8+98397, b+32)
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
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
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
	Fn7660(m, bQ+5727, 845, bQ+1735)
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
	d6 = Fn7760(m, l3, bE, b+64, b+56, l2, aD, d5+5746)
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
	d1 = Fn7760(m, l3, bE, b+64, b+56, l2, aD, d0+5746)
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
	bR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[53])))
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
	Fn7660(m, dy+5727, bB, dy+1735)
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
	bT = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[54])))
	if d == bT {
		goto au
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G11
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
	bj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	eq = m.G5
	if bj == eq {
		goto ax
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	es = m.G15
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
	ev = m.G73
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ah = Fn7646(m, ew, b+68, -2147483647)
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
	Fn7692(m, ah, bm, bm)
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
	Fn7660(m, dv+5727, r, dv+1735)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[52])))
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
	en = m.G12
	if bU == en {
		fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bi = base.F64_eq(fm, float64(0))
		goto E
	}
	bV = 0
	eo = m.Env.PyObject_RichCompare(m, d, bT, int32(2))
	a = m.M
	bW = Fn7767(m, eo)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[53])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[58])))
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
	eH = m.G8
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, ca, eI)
	a = m.M
	if eJ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	cb = Fn7656(m, bn)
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
	c = Fn7646(m, aj, ck, cl)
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[59])))
	cq = Fn7821(m, c, eR)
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
	eS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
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
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cy, eV)
	a = m.M
	if eW == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cz = Fn7656(m, br)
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
	h = Fn7646(m, al, cI, cJ)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[59])))
	cO = Fn7821(m, h, e4)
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
	x = Fn7776(m, f, u, cU)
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
	y = Fn7776(m, e, t, bv)
	a = m.M
	if y == bv {
		goto a6
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[54])))
	cW = Fn7790(m, y, e6)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[60])))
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
	di = Fn7646(m, ao, dg, dh)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[56])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[61])))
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
	e9 = m.G8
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
	c5 = Fn7656(m, bx)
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
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eJ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 52700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa + 99017
	dg = m.G26
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+98397, b+16)
	a = m.M
b:
	c3 = m.G1
	Fn9099(m, c3+52675, 561, c3+1117)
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
	bm = dk + 1117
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
	Fn9099(m, eI+52675, F, E)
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
	aV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[63])))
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
	c9 = Fn9199(m, l3, l1+l2<<2, b+72, as, b+68, l2, aq, c8+52700, as)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 52700
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 99017
	da = m.G26
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+98397, b+48)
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
	E = dH + 1117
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
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[64])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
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
	ds = m.G11
	dt = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[66])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[67])))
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
	bm = dG + 1117
	goto ab
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	dn = m.G1
	do = m.G8
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, a2, dp)
	a = m.M
	if dq != 0 {
		goto ao
	}
	a4 = dn + 1117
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
	a3 = Fn9102(m, aw)
	a = m.M
	if a3 != 0 {
		e = a3
		goto C
	}
	a4 = dr + 1117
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
	k = dD + 1117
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
	dz = m.G12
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
	dv = m.G11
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
		E = dI + 1117
		F = bn
		goto c
	}
	bp = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[64])))
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65])))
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
	bu = Fn9220(m, H, Q)
	a = m.M
	if bt <= bu {
		goto aA
	}
	U = bt
	V = dQ + 1117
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
	dL = m.G8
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
	V = dO + 1117
	W = 564
	goto h
I:
	aB = Fn9102(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dP = m.G1
	if aB != 0 {
		Q = aB
		goto az
	}
	U = 0
	V = dP + 1117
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
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	p = Fn9080(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	if p != 0 {
		goto aD
	}
	C = c
	o = 0
	D = bA
	E = bB + 1117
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
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[70])))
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
	k = d0 + 1117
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	bI = 0
	I = Fn9083(m, R, bG, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	Fn9066(m, aD)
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
	V = dW + 1117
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
	Fn9136(m, I, ac, ac, ac)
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
	V = dX + 1117
	W = bM
	goto h
aF:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[72])))
	bW = Fn9251(m, f, d1)
	a = m.M
	if !(ad <= bW) {
		g = c
		h = 0
		i = ad
		j = f
		k = bV + 1117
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
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	b8 = b + 76
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[74])))
	eg = m.G11
	aL = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ef != aL {
		goto aT
	}
	b9 = 24
aU:
	ej = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(ej+b9)))
	if ca == 0 {
		goto P
	}
	ek = m.G11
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
		k = d4 + 1117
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
	k = ea + 1117
	l = 568
	goto a
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = m.G1
	d7 = m.G26
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+62991, b)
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
	em = m.G11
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
	eq = m.G39
	if cl != 0 {
		goto a0
	}
	K = ep + 1117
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
	ag = eo + 1117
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
	es = Fn9110(m, B, t)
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
	Fn9099(m, eB+52675, af, ag)
	a = m.M
	Fn9200(m, T, b+88, b+84, b+92)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[75])))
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
	K = eE + 1117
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
	K = ex + 1117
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
	ez = m.G30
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
	K = eH + 1117
	L = 575
	goto e
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aw, cJ, ae, af, ax, ag, ay, ah, cK, cL, az, cM, L, aA int32
	var ai, cN, N, cO, cP, cQ, O, aB, aC, P, aD, aj, ak, aE, cR, Q int32
	var aF, d, c, aG, cS, aH, cT, aI, cU, C, cV, aJ, aK, aL, cW, cX int32
	var cY, R, aM, aN, aO, cZ, D, aP, aQ, aR, c0, c1, aS, c2, aT, c3 int32
	var c4, i, c5, I, c6, c7, al, c8, c9, da, aU, t, db, dc, dd, de int32
	var df, am, aV, aW, aX, dg, J, aY, aZ, dh, an, a0, di, dj, dk, a1 int32
	var dl, a2, dm, dn, o, do, dp, dq, dr, a3, a4, a5, a6, a7, v, ds int32
	var dt, du, a8, a9, ba, S, ao, dv, dw, dx, bb, bc, dy, dz, p, bd int32
	var be, bf, bg, dA, dB, bh, bi, ap, bj, bk, bl, dC, bm, dD, bn, dE int32
	var dF, E, aq, bo, bp, dG, dH, dI, bq, dJ, br, dK, bs, dL, dM, w int32
	var bt, bu, bv, bw, dN, bx, dO, by, dP, dQ, ar, bz, bA, e, dR, bB int32
	var dS, bC, dT, dU, q, bD, bE, dV, dW, f, bF, as, bG, bH, bI, dX int32
	var dY, dZ, d0, bJ, bK, d1, d2, d3, d4, bL, bM, bN, bO, d5, d6, T int32
	var bP, bQ, bR, bS, d7, bT, d8, bU, d9, ea, F, bV, bW, eb, ec, bX int32
	var ed, bY, ee, ef, u, bZ, at, b0, G, x, b1, b2, b3, b4, eg, b5 int32
	var eh, b6, ei, ej, b7, b8, b9, ek, ca, el, cb, em, en, r, eo, ep int32
	var eq, er, cc, cd, ce, cf, cg, ch, es, et, U, ci, cj, ck, cl, cm int32
	var cn, co, V, W, cp, cq, k, l, cr, X, Y, Z, y, H, z, A int32
	var B, cs, ct, cu, cv, cw, cx, cy, cz, h, g, j, cA, eu, au, aa int32
	var ab, av, cB, n, s, cC, cD, ac, cE, cF, ad, cG, cH, K int32
	var ev int64
	_, _, _ = cQ, cV, cY
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto l
	}
	if ae == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 60314
	cV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aJ = C + 7019
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ad
	}
	aK = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto af
	}
	aL = C + 26280
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cW = m.G26
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, C+98397, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	aO = m.G1
	Fn9099(m, aO+60247, 733, aO+1117)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
u:
	aP = 734
	if D == 0 {
		k = d
		l = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	c0 = m.G5
	if D == c0 {
		goto ah
	}
	c1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[80])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aT == 0 {
		goto ai
	}
	c3 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	i = c3
aj:
	if i == 0 {
		k = d
		l = aP
		goto b
	}
	c5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	c6 = m.G5
	if I != c6 {
		goto ak
	}
	c7 = m.G5
	if i != c7 {
		goto g
	}
	J = 1
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if J == 0 {
		goto al
	}
ah:
	dh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[79])))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		n = an
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[79])))
	n = dj
	s = d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		K = n
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		K = n
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	K = n
	goto f
am:
	cZ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	D = cZ
	goto u
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
an:
	cS = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[63])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aI == 0 {
		goto am
	}
	cU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	D = cU
	goto u
r:
	switch l2 + -1 {
	case 0:
		aj = 0
		goto y
	case 1:
		goto ao
	default:
		goto aa
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
s:
	ah = 0
	cK = m.G1
	cL = Fn9199(m, l3, l1+l2<<2, b+64, ah, b+56, l2, ae, cK+60314, ah)
	a = m.M
	if cL < ah {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		ai = az
		goto ap
	}
	cM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[78])))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ai = L
ap:
	if l2 != 0 {
		d = ai
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cN != 0 {
		d = ai
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 60314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 99017
	cO = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+98397, b+32)
	a = m.M
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto s
Z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if aj != 0 {
		d = aj
		goto i
	}
	cR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[78])))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto i
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aj = P
	goto y
ab:
	aJ = C + 7679
	goto ac
ad:
	aK = 1
	goto ae
af:
	aL = C + 99017
	goto ag
z:
	if 1073741823 < au {
		n = aa
		s = ab
		goto c
	}
	cB = au + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cB
	if cB != 0 {
		n = aa
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	n = aa
	s = ab
	goto c
a:
	cA = m.G1
	Fn9099(m, cA+60247, j, cA+1117)
	a = m.M
	if g != 0 {
		goto aw
	}
	n = 0
	s = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	h = cx
	g = cy
	j = cz
	goto a
j:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if y == 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		h = z
		g = A
		j = B
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cw = y
	cx = z
	cy = A
	cz = B
	goto A
k:
	y = 0
	H = X
	z = d
	A = Y
	B = Z
	goto j
b:
	cr = m.G1
	Fn9099(m, cr+60247, l, cr+1117)
	a = m.M
	n = 0
	s = k
	goto c
al:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[82])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a2 == 0 {
		goto ax
	}
	dm = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	o = dm
ay:
	if o != 0 {
		goto az
	}
	k = d
	l = 736
	goto b
ai:
	c4 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	i = c4
	goto aj
aA:
	dg = m.Env.PyUnicode_Equal(m, i, I)
	a = m.M
	J = base.B2i32(dg != 0)
	goto h
g:
	aU = 734
	t = m.Env.PyObject_RichCompare(m, i, I, int32(2))
	a = m.M
	if t != 0 {
		goto aB
	}
	X = i
	Y = 0
	Z = aU
	goto k
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = m.G12
	if al == c8 {
		goto g
	}
	c9 = m.G11
	if al != c9 {
		goto aC
	}
	if i != I {
		goto g
	}
	J = 1
	goto h
aC:
	da = m.G15
	if al != da {
		goto g
	}
	if i != I {
		goto aA
	}
	J = 1
	goto h
aB:
	db = m.G33
	if t == db {
		goto C
	}
	dc = m.G34
	if t == dc {
		goto C
	}
	dd = m.G5
	if t != dd {
		goto aD
	}
C:
	de = m.G33
	am = base.B2i32(t == de)
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if am < aX {
		X = i
		Y = aX
		Z = aU
		goto k
	}
	J = am
	goto h
aD:
	df = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	am = df
	goto aE
ax:
	dn = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	o = dn
	goto ay
az:
	do = m.G33
	if o == do {
		goto E
	}
	dp = m.G34
	if o == dp {
		goto E
	}
	dq = m.G5
	if o != dq {
		goto aF
	}
E:
	dr = m.G33
	a5 = base.B2i32(o == dr)
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if a5 == 0 {
		goto aH
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto aI
	}
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+46945)
	a = m.M
	k = d
	l = 738
	goto b
aF:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto aG
	}
	X = o
	Y = a3
	Z = 736
	goto k
aH:
	dC = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[83])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bn == 0 {
		goto aJ
	}
	dE = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	E = dE
aK:
	aq = 739
	if E == 0 {
		k = d
		l = aq
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	dG = m.G5
	if E == dG {
		e = d
		goto o
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[72])))
	bq = Fn9230(m, d, dI)
	a = m.M
	if bq < 0 {
		k = d
		l = aq
		goto b
	}
	if bq != 0 {
		goto H
	}
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[83])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bs == 0 {
		goto aL
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = dL
aM:
	if w == 0 {
		k = d
		l = aq
		goto b
	}
	bt = 0
	bu = Fn9252(m, d, w)
	a = m.M
	if bt <= bu {
		goto aN
	}
	X = w
	Y = bt
	Z = 739
	goto k
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9 = b + 68
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[84])))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[74])))
	if ao != dv {
		goto aP
	}
	bb = 24
aQ:
	bc = *(*int32)(unsafe.Add(a, uint32(S+bb)))
	if bc == 0 {
		goto I
	}
	dy = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, a9, -2147483646, 0)
	a = m.M
	p = dy
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bf = 738
	if p == 0 {
		k = d
		l = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bh = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto p
	}
	ap = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		bk = ap
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj
aT:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if bh != 0 {
		n = bh
		s = d
		goto c
	}
	k = d
	l = bf
	goto b
I:
	dz = m.Env.PyObject_VectorcallDict(m, S, a9, int32(-2147483646), int32(0))
	a = m.M
	p = dz
	goto aR
aP:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+85)))
	if dw&8 == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	bb = dx
	goto aQ
aJ:
	dF = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	E = dF
	goto aK
o:
	dR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[63])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bC == 0 {
		goto aU
	}
	dT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	q = dT
aV:
	bD = 741
	if q == 0 {
		k = e
		l = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bE + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto q
	}
	as = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		bH = as
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG
aX:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f == 0 {
		k = e
		l = bD
		goto b
	}
	dX = m.G33
	if f == dX {
		goto K
	}
	dY = m.G34
	if f == dY {
		goto K
	}
	dZ = m.G5
	if f != dZ {
		goto aY
	}
K:
	d0 = m.G33
	bK = base.B2i32(f == d0)
aZ:
	if bK != 0 {
		goto L
	}
	d1 = m.G33
	if e == d1 {
		goto M
	}
	d2 = m.G34
	if e == d2 {
		goto M
	}
	d3 = m.G5
	if e != d3 {
		goto a0
	}
M:
	d4 = m.G33
	bM = base.B2i32(e == d4)
a1:
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a2:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if T != 0 {
		goto a3
	}
	h = e
	g = f
	j = 743
	goto a
H:
	dN = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[83])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if by == 0 {
		goto a4
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	ar = dP
a5:
	if ar != 0 {
		goto a6
	}
	k = d
	l = 740
	goto b
aL:
	dM = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = dM
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if bu == 0 {
		e = d
		goto o
	}
	goto H
a4:
	dQ = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	ar = dQ
	goto a5
a6:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	e = ar
	goto o
aU:
	dU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	q = dU
	goto aV
aY:
	bJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aZ
	}
	h = e
	g = f
	j = 742
	goto a
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		h = e
		g = f
		j = W
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		h = e
		g = f
		j = W
		goto a
	}
	cw = V
	cx = e
	cy = f
	cz = W
	goto A
d:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn <= 1073741823 {
		goto a7
	}
	n = f
	s = e
	goto c
R:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto d
L:
	d7 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[83])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bU == 0 {
		goto a8
	}
	d9 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	F = d9
a9:
	if F != 0 {
		goto ba
	}
	h = e
	g = f
	j = 744
	goto a
a0:
	bL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bL {
		bM = bL
		goto a1
	}
	h = e
	g = f
	j = 742
	goto a
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS == 0 {
		cm = T
		goto R
	}
	goto d
a8:
	ea = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	F = ea
	goto a9
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	eb = m.G5
	if F == eb {
		goto d
	}
	ec = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[83])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bY == 0 {
		goto bb
	}
	ee = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	u = ee
bc:
	if u != 0 {
		goto bd
	}
	h = e
	g = f
	j = 745
	goto a
bb:
	ef = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	u = ef
	goto bc
bd:
	bZ = 0
	at = 745
	b0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if b0 == -1 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	G = m.Env.PyLong_FromSsize_t(m, b0)
	a = m.M
	if G == 0 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	x = Fn9253(m, u, G, 1)
	a = m.M
	if x == 0 {
		y = G
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	eg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[83])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b6 == 0 {
		goto be
	}
	ei = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, c, b5, x)
	a = m.M
	b7 = ei
bf:
	if 0 <= b7 {
		goto bg
	}
	V = x
	W = 745
	goto Q
be:
	ej = m.Env.PyObject_SetAttr(m, c, b5, x)
	a = m.M
	b7 = ej
	goto bf
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ek = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[83])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cb == 0 {
		goto bh
	}
	em = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = em
bi:
	if r != 0 {
		goto bj
	}
	h = e
	g = f
	j = 746
	goto a
bh:
	en = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = en
	goto bi
bj:
	eo = m.G33
	if r == eo {
		goto W
	}
	ep = m.G34
	if r == ep {
		goto W
	}
	eq = m.G5
	if r != eq {
		goto bk
	}
W:
	er = m.G33
	cd = base.B2i32(r == er)
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if cd != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bm:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if U != 0 {
		goto bn
	}
	h = e
	g = f
	j = 747
	goto a
bk:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto bl
	}
	V = r
	W = 746
	goto Q
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto d
	}
	cm = U
	goto R
a7:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	au = co
	aa = f
	ab = e
	av = f
	goto z
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	au = eu
	aa = 0
	ab = h
	av = g
	goto z
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	eZ = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 6936
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bJ = E + 7019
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
	bL = E + 26280
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	eb = m.G26
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, E+98397, b)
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
	Fn9379(m, bS+6912, 532, bS+2242)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88])))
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
	Fn9379(m, dA+6912, aC, dA+2242)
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
	Fn9379(m, bI+6912, 534, bI+2242)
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
	dX = Fn9470(m, l3, l1+l2<<2, b+112, b+144, l2, aJ, dW+6936)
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
	ac = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[89])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae + 6936
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae + 99017
	d3 = m.G26
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ae+98397, b+80)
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
	aj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[89])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[90])))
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
	bJ = E + 7679
	goto al
am:
	bK = 1
	goto an
ao:
	bL = E + 99017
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[91])))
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
	eV = Fn9490(m)
	a = m.M
	if eV != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	dl = m.G1
	if H != 0 {
		goto aV
	}
	dm = 26280
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl + dm
	eW = m.G39
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dl+49410, b+64)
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
	ej = m.G16
	if b4 == ej {
		goto aZ
	}
	ek = m.G22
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[92])))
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
	en = m.G39
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+98481, b+32)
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
	cd = 26280
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + cd
	eq = m.G39
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, cc+49410, b+48)
	a = m.M
	r = c
	v = i
	w = j
	x = cb
	y = g
	goto c
a9:
	cd = 99017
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
	ev = Fn9485(m, eu, 2)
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
	ey = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[93])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94])))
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
	l = Fn9371(m, Q, cK, cJ)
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
	eF = m.G33
	if l == eF {
		goto ac
	}
	eG = m.G34
	if l == eG {
		goto ac
	}
	eH = m.G5
	if l != eH {
		goto be
	}
ac:
	eI = m.G33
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[95])))
	q = Fn9369(m, eK)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	T = Fn9371(m, S, cY, cX)
	a = m.M
	Fn9353(m, bd)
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
	Fn9410(m, T, c1, c1)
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
	eA = m.G8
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
	cE = Fn9372(m, a8)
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
	dm = 99017
	goto aW
}
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	et = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 60509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 99017
	dk = m.G26
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, T+98397, b)
	a = m.M
b:
	aP = m.G1
	Fn9809(m, aP+60481, 865, aP+3661)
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
	Fn9809(m, c8+60481, O, c8+3661)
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
	Fn9809(m, ch+60481, 868, ch+3661)
	a = m.M
	Fn10010(m, J, b+72, b+76, b+68)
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
	eh = m.G33
	if h == eh {
		goto L
	}
	ei = m.G34
	if h == ei {
		goto L
	}
	ej = m.G5
	if h != ej {
		goto ah
	}
L:
	ek = m.G33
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
	Fn9833(m, em, C, D, E)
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
	ds = m.G74
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	aX = 0
	du = Fn9801(m, H, aU, aW, aX)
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
	dn = m.G8
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aN, do)
	a = m.M
	if dp == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aO = Fn9816(m, ar)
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
	di = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98])))
	ar = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[99])))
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
	de = Fn9997(m, l3, l1+l2<<2, b+56, aq, b+52, l2, ao, dd+60509, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 60509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 99017
	df = m.G26
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+98397, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[100])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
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
	Z = Fn9801(m, I, bi, bj, at)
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
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[98])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[102])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[103])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[104])))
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
	p = Fn9801(m, x, ab, ac, bJ)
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
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[105])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[106])))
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
	dF = m.G8
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto d
aa:
	ay = Fn9816(m, ax)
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
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+12836)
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
	d3 = m.G28
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+47128)
	a = m.M
ab:
	B = 0
	goto X
ag:
	eb = m.G1
	ec = m.Env.Py_EnterRecursiveCall(m, eb+12836)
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
	ef = m.G28
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+47128)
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
	cG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[107])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[108])))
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
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e1 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 12020
	dy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	a5 = B + 7019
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
	a7 = B + 26280
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, B+98397, b)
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
	Fn10864(m, bc+11997, 974, bc+1359)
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
	Fn10864(m, c6+11997, i, c6+1359)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[112])))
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
	dk = Fn11049(m, l3, l1+l2<<2, b+96, b+72, l2, as, dj+12020)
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
	V = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 12020
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 99017
	dp = m.G26
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+98397, b+48)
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
	aa = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[111])))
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
	a5 = B + 7679
	goto ak
al:
	a6 = 1
	goto am
an:
	a7 = B + 99017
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
	Fn10864(m, c9+11997, aJ, c9+1359)
	a = m.M
	p = 0
	t = d
	goto d
ap:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[113])))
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
	dE = m.G11
	if be == dE {
		dF = *(*int32)(unsafe.Add(a, uint32(k)+8))
		ad = dF & 1
		goto q
	}
	dG = m.G12
	if be == dG {
		e3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
		ad = base.F64_eq(e3, float64(0))
		goto q
	}
	dH = m.Env.PyObject_RichCompare(m, k, bd, int32(2))
	a = m.M
	bf = Fn11078(m, dH)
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
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[114])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[112])))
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
	bl = Fn11094(m, A, u)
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	bp = 1000
	dP = m.G39
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	G = Fn10857(m, dQ, b+100, -2147483647)
	a = m.M
	if G == bo {
		i = bp
		j = d
		goto a
	}
	aC = 0
	Fn10898(m, G, aC, aC, aC)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[111])))
	if d == bt {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G11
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dY
	bx = 1002
	dZ = m.G39
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	H = Fn10857(m, d0, b+100, -2147483647)
	a = m.M
	if H == bw {
		i = bx
		j = d
		goto a
	}
	aE = 0
	Fn10898(m, H, aE, aE, aE)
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
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[112])))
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
	dV = m.G12
	if bu == dV {
		e4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aD = base.F64_ne(e4, float64(1))
		goto M
	}
	dW = m.Env.PyObject_RichCompare(m, d, bt, int32(3))
	a = m.M
	bv = Fn11078(m, dW)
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
	ae = Fn11096(m, v, A)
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
	n = Fn11096(m, w, l)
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
	Fn10864(m, c1+11997, ao, c1+1359)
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
	Fn10864(m, cU+11997, z, cU+1359)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[113])))
	bM = Fn11133(m, n, ea)
	a = m.M
	if !(0 <= bM) {
		z = 1006
		goto b
	}
	if bM == 0 {
		goto aZ
	}
	eb = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[114])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[115])))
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
	eg = Fn11176(m, x)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[119])))
	o = Fn11050(m, eg, eh)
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
	ej = Fn11176(m, l)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[119])))
	q = Fn11050(m, ej, ek)
	a = m.M
	if q == 0 {
		P = 0
		Q = o
		R = 1009
		goto R
	}
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[121])))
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
	I = Fn11093(m, b+96, 4, en+eo+55, bU<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bU)>>(uint(bX)%32))&bY|(bT<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bT)>>(uint(bX)%32))&bY))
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
	ep = m.G39
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	J = Fn10857(m, eq, b+92, -2147483647)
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
	Fn10898(m, J, aF, aF, aF)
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
	ew = m.G11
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
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[116])))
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
	eD = m.G11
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
	eG = m.G11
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
	eL = m.G43
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if eL != cB {
		ai = cB
		goto y
	}
	eM = m.G43
	cC = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < cC {
		goto j
	}
	eN = m.G43
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = cD
	if cD != 0 {
		goto j
	}
	eO = m.G43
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
	eU = m.G26
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+98797, b+32)
	a = m.M
	C = e
	goto e
ae:
	eK = m.G11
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[122])))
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
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, dr, b, a0, aw, ax, a1, ay, a2, az, a3, ds, dt, a4, du, T int32
	var a5, U, dv, aA, dw, V, a6, aB, aC, a7, aD, a8, dx, W, a9, y int32
	var dy, ba, bb, dz, dA, dB, z, bc, p, A, X, dC, aE, q, dD, bd int32
	var aF, be, aG, bf, dE, u, g, h, bg, dF, dG, c, bh, bi, bj, dH int32
	var dI, bk, bl, Y, bm, dJ, bn, Z, bo, bp, B, dK, dL, dM, dN, bq int32
	var br, dO, dP, dQ, C, bs, D, bt, aH, aI, bu, bv, d, bw, bx, aJ int32
	var dR, aK, i, E, by, bz, bA, dS, bB, bC, dT, dU, dV, aL, dW, dX int32
	var F, G, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, l, n, bN, bO int32
	var bP, bQ, bR, bS, bT, H, bU, bV, bW, bX, bY, bZ, dY, aa, r, o int32
	var dZ, b0, d0, d1, d2, d3, d4, aM, b1, aN, b2, d5, b3, aO, b4, d6 int32
	var d7, aP, b5, j, b6, b7, d8, aQ, d9, I, b8, b9, ea, eb, ec, ca int32
	var e, cb, ed, ab, cc, ee, cd, ce, ef, eg, aR, v, eh, ei, aS, aT int32
	var cf, cg, ch, ci, J, cj, w, ck, ej, ek, K, cl, cm, cn, co, cp int32
	var cq, L, el, cr, cs, f, N, ac, ct, cu, cv, k, cw, em, cx, cy int32
	var cz, aU, cA, O, cB, aV, cC, P, Q, cD, cE, cF, cG, ad, cH, cI int32
	var cJ, cK, cL, cM, x, ae, af, en, eo, ag, cN, cO, cP, cQ, cR, cS int32
	var aW, R, cT, ah, cU, cV, cW, cX, cY, cZ, c0, aX, aY, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, c8, aZ, al, am, an, c9, da, s, t int32
	var db, dc, ao, dd, de, ap, df, dg, aq, dh, di, dj, ar, ep, eq, er int32
	var as, dk, dl, at, dm, dn, au, do, dp, dq, S int32
	var es, et int64
	_, _, _, _, _, _, _ = dy, dB, dN, dQ, dV, eo, er
	av = 0
	dr = m.G0
	b = dr - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a0 = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	if l3 == av {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64823
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 26280
	dy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	ba = y + 7019
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 2 {
		goto ao
	}
	bb = 3
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, y+98397, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	dq = m.G1
	Fn11411(m, dq+64798, 364, dq+2493)
	a = m.M
	S = 0
e:
	m.G0 = b + 176
	return S
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dk {
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dl
	if dl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 64823
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 26280
	ep = m.G26
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ar+98397, b+80)
	a = m.M
	goto j
b:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aE = dC
aq:
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	if q == 0 {
		goto ar
	}
	dD = m.G5
	if q != dD {
		goto as
	}
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bd != 0 {
		aE = bd
		goto aq
	}
	aF = 0
	u = aF
	g = aF
	h = aF
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	c = m.Env.PyObject_VectorcallMethod(m, dG, b+128, int32(-2147483645), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if c == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = m.G16
	if bj == dH {
		goto av
	}
	dI = m.G22
	if bj != dI {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk != 2 {
		B = bk
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		bn = bl
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = dJ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aH = Z
	aI = Y
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	l = aH
	n = aI
m:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if g == bN {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	if H != 0 {
		goto az
	}
	aX = l
	aY = n
	c1 = 377
aA:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aj == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ak == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	c8 = m.G1
	Fn11411(m, c8+64798, c1, c8+2493)
	a = m.M
	aZ = 0
	if aY == aZ {
		s = aZ
		t = aX
		goto t
	}
	al = aZ
	am = aX
	an = aY
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		s = al
		t = am
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		s = al
		t = am
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = al
	t = am
t:
	if t == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		S = s
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		S = s
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	if di != 0 {
		S = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = s
	goto e
L:
	switch l2 + -2 {
	case 0:
		aB = av
		goto U
	case 1:
		goto aC
	default:
		goto al
	}
M:
	ds = m.G1
	dt = Fn11489(m, l3, l1+l2<<2, b+128, b+112, l2, aw, ds+64823)
	a = m.M
	if dt < 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		U = a4
		goto aD
	}
	du = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[126])))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	U = T
aD:
	if 1 < uint32(l2) {
		z = U
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dv == 0 {
		dj = l2
		goto P
	}
	aA = l2 + 1
	if aA == 2 {
		z = U
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b+112+aA<<2)))
	if dw == 0 {
		dj = aA
		goto P
	}
	z = U
	goto b
N:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	goto M
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	goto N
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	goto O
U:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	if aB != 0 {
		z = aB
		goto b
	}
	dx = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[126])))
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a9 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	z = W
	goto b
aC:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	aB = V
	goto U
am:
	ba = y + 7679
	goto an
ao:
	bb = 2
	goto ap
as:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aN:
	dE = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	g = aG
	h = dE
	goto at
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+88))
	dY = m.G37
	aa = 374
	if bZ == 0 {
		R = aa
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	if r == o {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if b0&67108864 == 0 {
		goto aO
	}
	d0 = Fn11431(m, r, o)
	a = m.M
	aP = d0
V:
	if aP == 0 {
		R = aa
		goto g
	}
x:
	b5 = m.G1
	Fn11411(m, b5+64798, 374, b5+2493)
	a = m.M
	Fn11412(m, X, b+172, b+164, b+168)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b6 + 1
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[127])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[128])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aQ, d9)
	a = m.M
	if I == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		e = I
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b8 + 1
	e = I
W:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G37
	if cb != ed {
		goto aR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		v = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
	v = ab
X:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G32
	if eh == ei {
		goto aS
	}
	J = e
	cj = b + 128 | 4
	w = 0
	ck = -2147483645
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ek
	K = Fn11423(m, J, cj, ck)
	a = m.M
	if w == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = 0
	if K == L {
		f = L
		goto a
	}
	el = m.G5
	Fn11498(m, K, el)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		f = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
a:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	if f == ac {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(N)+92))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if k == cw {
		goto aU
	}
	em = m.G5
	if k != em {
		goto aV
	}
aU:
	cx = 0
	if k == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cC = 0
	P = cC
	Q = cC
	cD = cx
aW:
	Fn11412(m, N, b+160, b+156, b+152)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if ad == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if P == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto ab
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if en == x {
		goto ab
	}
	eo = m.Env.PyException_SetTraceback(m, af, x)
	a = m.M
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if ag == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if x == 0 {
		goto G
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	R = 376
g:
	cT = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	if ah == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cY = 0
	if h == cY {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	aX = 0
	aY = cY
	c1 = R
	goto aA
ac:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto ac
h:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aw:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ad
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	i = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i == aJ {
		by = aJ
		goto aX
	}
	E = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if E != 0 {
		goto aY
	}
	by = 1
aX:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto ae
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dS = Fn11501(m)
	a = m.M
	if dS != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bB = m.G1
	if i != 0 {
		goto a0
	}
	bC = 26280
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + bC
	dT = m.G39
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bB+49410, b+64)
	a = m.M
aZ:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if i != 0 {
		F = aL
		G = aL
		goto af
	}
	goto ac
a2:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
a3:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		aH = D
		aI = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	aH = D
	aI = C
	goto S
R:
	if B < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dK = m.G1
	dL = m.G39
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+98481, b+32)
	a = m.M
	goto h
av:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 2 {
		goto a2
	}
	B = bp
	goto R
a4:
	if B < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	bq = m.G1
	if B != 0 {
		goto a5
	}
	br = 26280
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + br
	dO = m.G39
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, bq+49410, b+48)
	a = m.M
	goto h
a5:
	br = 99017
	goto a6
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		l = E
		n = i
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		l = E
		n = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = E
	n = i
	goto m
af:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto ag
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	if F == bF {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	if G == bI {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
aY:
	dW = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dX = Fn11502(m, dW)
	a = m.M
	if -1 < dX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	F = E
	G = d
	goto af
a0:
	bC = 99017
	goto a1
az:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	al = H
	am = l
	an = n
	goto aB
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto i
	}
	if -1 < b0 {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if d3&1073741824 == 0 {
		goto i
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if d4&64 == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aM == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if b1 < 1 {
		R = aa
		goto g
	}
	aN = aM + 16
	b2 = b1
bb:
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d5 == o {
		goto x
	}
	b3 = b2 + -1
	if b3 == 0 {
		R = aa
		goto g
	}
	aN = aN + 4
	b2 = b3
	goto bb
i:
	d7 = m.Env.PyErr_GivenExceptionMatches(m, r, o)
	a = m.M
	aP = d7
	goto V
ba:
	aO = r
bc:
	if aO == 0 {
		goto bd
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if b4 != o {
		aO = b4
		goto bc
	}
	goto x
bd:
	d6 = m.G30
	aP = base.B2i32(o == d6)
	goto V
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto ah
	}
	ea = m.G8
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b9, eb)
	a = m.M
	if ec != 0 {
		goto be
	}
	f = 0
	goto a
ah:
	ca = Fn11433(m, aQ)
	a = m.M
	if ca != 0 {
		e = ca
		goto W
	}
	f = 0
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aR:
	ee = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == 0 {
		goto bf
	}
	ef = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, j, cd)
	a = m.M
	aR = ef
bg:
	if aR == 0 {
		f = e
		goto a
	}
	v = aR
	goto X
bf:
	eg = m.Env.PyObject_GetAttr(m, j, cd)
	a = m.M
	aR = eg
	goto bg
aS:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cf {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cf + 1
bh:
	cg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg + 1
bi:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	J = aS
	cj = b + 128
	w = aT
	ck = 4
	goto aT
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
bj:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if O != 0 {
		goto bk
	}
	aV = 0
aj:
	P = aV
	Q = aU
	cD = k
	goto aW
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		aV = O
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cB + 1
	aV = O
	goto aj
}
