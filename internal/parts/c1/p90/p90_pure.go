//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p89"
	"unsafe"
)

func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, e, b, dx, dy, bc, dz, dA, dB, bd, dC, aK, dD, G, be, bf int32
	var dE, dF, dG, bg, bh, aL, dH, dI, l, bi, dJ, dK, bj, dL, dM, dN int32
	var j, bk, bl, bm, bn, dO, aM, dP, H, bo, bp, dQ, dR, dS, bq, n int32
	var br, dT, dU, bs, dV, dW, dX, o, bt, bu, bv, B, bw, dY, bx, by int32
	var bz, dZ, bA, bB, d0, bC, aN, d1, bD, d2, d3, aO, bE, d4, aP, d5 int32
	var I, bF, bG, d6, d7, d8, bH, k, d9, bI, aQ, ea, bJ, eb, ec, C int32
	var ed, ee, aR, aS, bK, bL, bM, bN, bO, J, bP, D, bQ, g, bR, bS int32
	var bT, bU, bV, bW, bX, ef, eg, bY, bZ, b0, b1, b2, X, eh, b3, ei int32
	var Y, Z, aa, aT, b4, K, d, s, t, ej, ek, b5, el, aU, b6, aV int32
	var b7, aW, b8, aX, b9, ca, em, en, eo, cb, cc, cd, ce, cf, aY, c int32
	var cg, ep, eq, ch, ci, ab, cj, er, aZ, ac, ck, es, a0, ad, cl, et int32
	var cm, a1, cn, co, L, eu, ev, ew, ex, a2, cp, cq, cr, ey, ez, eA int32
	var ae, cs, af, ct, ag, cu, a3, cv, cw, cx, cy, a4, cz, N, O, P int32
	var Q, cA, cB, f, cC, cD, eB, eC, R, E, a5, eD, cE, u, eE, F int32
	var eF, S, eG, eH, cF, cG, cH, cI, cJ, cK, cL, T, U, V, W, ah int32
	var cM, cN, a6, cO, cP, ai, cQ, cR, aj, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, a7, ak, c0, c1, c2, c3, eI, eJ, eK, eL, al, am, c4, c5, an int32
	var ao, ap, aq, c6, c7, eM, eN, eO, eP, eQ, i, p, q, r, c8, c9 int32
	var da, db, ar, as, at, au, a8, av, aw, ax, ay, az, aA, aB, dc, dd int32
	var de, df, dg, dh, di, a9, aC, aD, aE, aF, aG, aH, aI, dj, dk, v int32
	var w, x, y, z, A, dl, dm, dn, do, dp, dq, dr, ds, dt, du, h int32
	var ba, eR, dv, aJ, bb int32
	_, _, _ = ex, eA, eQ
	dw = m.G0
	e = dw - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dx {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		bb = 0
	}
u:
	m.G0 = e + 48
	return bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn525(m, l0)
	a = m.M
	bb = aJ
	goto u
a:
	ba = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eR == ba {
		aJ = ba
		goto d
	}
	dv = m.G1
	Fn705(m)
	a = m.M
	Fn508(m, dv+23929, h, dv+2099)
	a = m.M
	aJ = ba
	goto d
e:
	if x == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if A == 0 {
		h = v
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		h = v
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		h = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = v
	goto a
v:
	dj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dj {
		v = aC
		w = aE
		x = aF
		y = aG
		z = aH
		A = aI
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dk
	if dk != 0 {
		v = aC
		w = aE
		x = aF
		y = aG
		z = aH
		A = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	v = aC
	w = aE
	x = aF
	y = aG
	z = aH
	A = aI
	goto e
w:
	a9 = 0
	aC = df
	aD = dg
	aE = dh
	aF = di
	aG = a9
	aH = a9
	aI = a9
	goto v
x:
	de = 0
	df = dc
	dg = dd
	dh = de
	di = de
	goto w
y:
	dc = 1040
	dd = j
	goto x
n:
	if aw == 0 {
		v = av
		w = ax
		x = ay
		y = az
		z = aA
		A = aB
		goto e
	}
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = aB
	goto v
f:
	a8 = 0
	av = ar
	aw = as
	ax = at
	ay = au
	az = a8
	aA = a8
	aB = a8
	goto n
z:
	db = 0
	ar = da
	as = d
	at = db
	au = db
	goto f
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ar = p
	as = q
	at = 0
	au = r
	goto f
c:
	t = K
ad:
	if s != 0 {
		goto ae
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != ek {
		goto af
	}
	if b5 <= t {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(el+t<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b6 < 1073741824 {
		aW = aU
		b8 = b6
		goto B
	}
	aX = aU
C:
	aY = t + 1
	c = aX
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G16
	if cg == ep {
		goto ah
	}
	eq = m.G22
	if cg != eq {
		goto ai
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != 4 {
		L = ch
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		aZ = ci
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj + 1
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = er
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		a0 = aZ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = es
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		cm = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl + 1
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = et
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cn <= 1073741823 {
		cw = ab
		cx = ac
		cy = ad
		a4 = a1
		cz = cn
		goto E
	}
	N = ab
	O = ac
	P = ad
	Q = a1
F:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		T = N
		U = O
		V = P
		W = Q
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB == 0 {
		cH = c
		cI = N
		cJ = O
		cK = P
		cL = Q
		goto G
	}
	T = N
	U = O
	V = P
	W = Q
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if ah == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if ai == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if aj == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cW = m.Env.PySet_Contains(m, cU, cV)
	a = m.M
	if -1 < cW {
		cZ = cW
		goto I
	}
	cX = 0
	cY = Fn759(m, cU, cV)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto I
	}
	ar = 1045
	as = d
	at = cX
	au = 0
	goto f
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dJ = m.G23
	dK = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[0])))
	if bi == dJ {
		goto am
	}
	dL = m.G18
	if bi != dL {
		goto an
	}
am:
	dM = Fn491(m, l, bj)
	a = m.M
	j = dM
ao:
	bk = 0
	if j != 0 {
		goto ap
	}
	i = l
	p = 1039
	q = 0
	r = bk
	goto b
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	if l2 == aL {
		goto aq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = dI
	d = bh
	s = dH
	goto c
ab:
	dy = m.G5
	if l2 == dy {
		goto ar
	}
	bc = 1033
	if l2 == 0 {
		h = bc
		goto a
	}
	dz = m.G1
	dA = m.G26
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+35711)
	a = m.M
	h = bc
	goto a
ar:
	bd = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	aK = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	dD = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aK, dD)
	a = m.M
	if G == 0 {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		l = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	l = G
	goto r
as:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	dE = m.G8
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bf, dF)
	a = m.M
	if dG != 0 {
		goto at
	}
	h = 1039
	goto a
J:
	bg = Fn509(m, aK)
	a = m.M
	if bg != 0 {
		l = bg
		goto r
	}
	h = 1039
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aq:
	ar = 1046
	as = bh
	at = aL
	au = 0
	goto f
an:
	dN = m.Env.PyObject_GetItem(m, l, bj)
	a = m.M
	j = dN
	goto ao
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	dP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aM, dP)
	a = m.M
	if H == 0 {
		goto au
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		n = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	n = H
L:
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dT = m.G23
	dU = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[3])))
	if br == dT {
		goto av
	}
	dV = m.G18
	if br != dV {
		goto aw
	}
av:
	dW = Fn491(m, n, bs)
	a = m.M
	o = dW
ax:
	if o != 0 {
		goto ay
	}
	i = n
	p = 1040
	q = j
	r = bk
	goto b
au:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto az
	}
	dQ = m.G8
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bp, dR)
	a = m.M
	if dS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bq = Fn509(m, aM)
	a = m.M
	if bq == 0 {
		goto y
	}
	n = bq
	goto L
aw:
	dX = m.Env.PyObject_GetItem(m, n, bs)
	a = m.M
	o = dX
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bv = 0
	B = m.Env.PySet_New(m, bv)
	a = m.M
	if B == 0 {
		df = 1039
		dg = j
		dh = bv
		di = o
		goto w
	}
	bw = 1039
	dY = m.Env.PySet_Add(m, B, j)
	a = m.M
	if !(0 <= dY) {
		i = B
		p = bw
		q = j
		r = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bz = 0
	dZ = m.Env.PySet_Add(m, B, o)
	a = m.M
	if !(bz <= dZ) {
		i = B
		p = bw
		q = bz
		r = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	d0 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[4])))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bD == 0 {
		goto aA
	}
	d2 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aN, bC)
	a = m.M
	aO = d2
aB:
	if aO != 0 {
		goto aC
	}
	h = 1043
	goto a
aA:
	d3 = m.Env.PyObject_GetAttr(m, aN, bC)
	a = m.M
	aO = d3
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	bE = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	aP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aP, d5)
	a = m.M
	if I == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		k = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	k = I
P:
	d9 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[6])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bJ == 0 {
		goto aE
	}
	eb = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aQ, bI)
	a = m.M
	C = eb
aF:
	if C != 0 {
		goto aG
	}
	dc = 1044
	dd = k
	goto x
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	d6 = m.G8
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bG, d7)
	a = m.M
	if d8 != 0 {
		goto aH
	}
	h = 1044
	goto a
Q:
	bH = Fn509(m, aP)
	a = m.M
	if bH != 0 {
		k = bH
		goto P
	}
	h = 1044
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aE:
	ec = m.Env.PyObject_GetAttr(m, aQ, bI)
	a = m.M
	C = ec
	goto aF
aG:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ee = m.G32
	if ed == ee {
		goto aI
	}
	bO = e + 44
	J = k
	bP = -2147483647
	D = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	bQ = 0
	g = Fn492(m, J, bO, bP, bQ)
	a = m.M
	if D == bQ {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if g != 0 {
		goto aK
	}
	h = 1044
	goto a
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	bO = e + 40
	J = aR
	bP = 2
	D = aS
	goto aJ
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = m.G22
	if bX == ef {
		goto aN
	}
	eg = m.G16
	if bX != eg {
		goto aO
	}
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if bY <= 1073741823 {
		goto aP
	}
	K = 0
	d = g
	s = 0
	goto c
U:
	if 1073741823 < aT {
		K = Y
		d = Z
		s = aa
		goto c
	}
	b4 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		K = Y
		d = Z
		s = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	K = Y
	d = Z
	s = aa
	goto c
aO:
	b1 = 1044
	b2 = 0
	X = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if X != 0 {
		goto aQ
	}
	i = g
	p = b1
	q = 0
	r = b2
	goto b
aP:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	b0 = 0
	Y = b0
	Z = g
	aa = b0
	aT = bZ
	goto U
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	if b3 == 0 {
		i = g
		p = b1
		q = X
		r = b2
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = -1
	Z = X
	aa = b3
	aT = ei
	goto U
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	eM = Fn512(m)
	a = m.M
	if eM != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	eN = m.G1
	eO = m.G39
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, eN+49410, e+32)
	a = m.M
aR:
	av = 1044
	aw = d
	ax = E
	ay = ap
	az = aq
	aA = 0
	aB = 0
	goto n
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c2 == 0 {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if c3 == 0 {
		goto W
	}
	eI = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, ak, a7)
	a = m.M
	al = eI
X:
	if al != 0 {
		goto aT
	}
	da = 1046
	goto z
g:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		aJ = cd
		goto d
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	aJ = cf
	goto d
ae:
	b9 = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b9 != 0 {
		aY = t
		c = b9
		goto ag
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto g
	}
	em = m.G37
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = Fn507(m, ca, en)
	a = m.M
	if eo != 0 {
		goto aU
	}
	da = 1044
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(aW))) = b8 + 1
	aX = aW
	goto C
af:
	if b5 <= t {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b7 {
		aX = aV
		goto C
	}
	aW = aV
	b8 = b7
	goto B
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
G:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	T = cI
	U = cJ
	V = cK
	W = cL
	goto h
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	E = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E != 0 {
		goto aW
	}
	a5 = 0
	an = a5
	ao = eB + 26280
	ap = a5
	aq = a5
	goto i
aa:
	i = c
	p = 1044
	q = d
	r = 0
	goto b
ai:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aV
	}
	goto aa
E:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cz + 1
	N = cw
	O = cx
	P = cy
	Q = a4
	goto F
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs + 1
aY:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
aZ:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu + 1
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= cv {
		N = ae
		O = af
		P = ag
		Q = a3
		goto F
	}
	cw = ae
	cx = af
	cy = ag
	a4 = a3
	cz = cv
	goto E
D:
	if L < 5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	eu = m.G1
	ev = m.G39
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+98481, e)
	a = m.M
	goto aa
ah:
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if co == 4 {
		goto aX
	}
	L = co
	goto D
a1:
	a2 = 0
	cp = 1044
	if L < a2 {
		i = c
		p = cp
		q = d
		r = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	cq = m.G1
	if L == 1 {
		goto a2
	}
	cr = 26280
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cq + cr
	ey = m.G39
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cq+49410, e+16)
	a = m.M
	i = c
	p = cp
	q = d
	r = a2
	goto b
a2:
	cr = 99017
	goto a3
aW:
	eD = m.G1
	cE = 0
	u = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if u == 0 {
		an = 1
		ao = eD + 99017
		ap = 0
		aq = cE
		goto i
	}
	eE = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		an = 2
		ao = eE + 26280
		ap = u
		aq = cE
		goto i
	}
	eF = m.G1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if S == 0 {
		an = 3
		ao = eF + 26280
		ap = u
		aq = F
		goto i
	}
	eG = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eH = Fn639(m, eG, 4)
	a = m.M
	if !(0 <= eH) {
		av = 1044
		aw = d
		ax = E
		ay = u
		az = F
		aA = S
		aB = f
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		T = E
		U = u
		V = F
		W = S
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		T = E
		U = u
		V = F
		W = S
		goto h
	}
	cH = f
	cI = E
	cJ = u
	cK = F
	cL = S
	goto G
I:
	if cZ != 1 {
		t = aY
		goto ad
	}
	goto aS
W:
	if c1 == 0 {
		goto a4
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if eJ != 0 {
		eK = Fn660(m, ak, a7)
		a = m.M
		al = eK
		goto X
	}
a4:
	eL = Fn661(m, ak, a7)
	a = m.M
	al = eL
	goto X
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bb = al
	goto u
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cA, b, cB, ak, al, aD, am, cC, cD, t, aa, cE, cF, cG, ab int32
	var aE, j, aF, cH, an, cI, B, aG, ac, cJ, cK, cL, aH, aI, aJ, cM int32
	var cN, cO, aK, l, cP, cQ, ao, ap, aL, aM, aN, aO, C, aP, v, aQ int32
	var c, aR, aS, aT, aU, cR, cS, cT, cU, aV, aW, cV, aX, cW, aY, cX int32
	var cY, d, aZ, cZ, aq, c0, D, a0, a1, c1, c2, c3, a2, n, c4, a3 int32
	var c5, a4, c6, c7, o, a5, a6, c8, c9, ar, as, a7, a8, a9, ba, bb int32
	var w, E, bc, g, bd, be, bf, bg, da, db, bh, ad, bi, dc, bj, dd int32
	var de, df, at, ae, bk, bl, bm, bn, bo, bp, bq, dg, au, dh, F, br int32
	var bs, di, dj, dk, bt, p, dl, bu, dm, bv, dn, do, q, bw, bx, dp int32
	var dq, av, aw, by, bz, bA, bB, bC, x, G, bD, k, bE, bF, bG, bH int32
	var dr, ds, dt, du, bI, bJ, bK, bL, bM, dv, bN, dw, bO, dx, dy, e int32
	var bP, dz, ax, dA, H, bQ, bR, dB, dC, dD, bS, r, dE, bT, dF, bU int32
	var dG, dH, s, I, bV, bW, dI, dJ, ay, az, bX, bY, bZ, b0, b1, J int32
	var y, b2, dK, dL, f, b3, b4, b5, b6, K, dM, dN, b7, af, b8, dO int32
	var dP, dQ, b9, ag, ca, cb, dR, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var L, N, cl, O, P, aA, cm, cn, Q, R, S, aB, T, U, V, W int32
	var co, cp, X, Y, u, cq, cr, ah, ai, cs, ct, h, i, cu, z, A int32
	var cv, cw, aj, cx, cy, cz, Z int32
	var dS int64
	_, _ = cG, cL
	aC = 0
	cA = m.G0
	b = cA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	cB = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	if l3 == aC {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 5803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 99017
	cJ = m.G26
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+98397, b)
	a = m.M
b:
	cz = m.G1
	Fn1009(m, cz+5776, 1026, cz+2354)
	a = m.M
	Z = 0
d:
	m.G0 = b + 64
	return Z
k:
	if A == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == 0 {
		Z = z
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		Z = z
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		Z = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = z
	goto d
a:
	cu = m.G1
	Fn1009(m, cu+5776, h, cu+2354)
	a = m.M
	z = 0
	A = i
	goto k
m:
	h = 1029
	i = 0
	goto a
n:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cQ = m.G32
	if cP == cQ {
		goto ab
	}
	C = l
	aP = b + 60
	v = 0
	aQ = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	c = Fn1001(m, C, aP, aQ)
	a = m.M
	if v == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if c == 0 {
		goto m
	}
	cR = m.G33
	if c == cR {
		goto A
	}
	cS = m.G34
	if c == cS {
		goto A
	}
	cT = m.G5
	if c != cT {
		goto ad
	}
A:
	cU = m.G33
	aW = base.B2i32(c == cU)
ae:
	if aW == 0 {
		goto e
	}
	cV = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[10])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aY == 0 {
		goto af
	}
	cX = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	d = cX
ag:
	if d != 0 {
		goto ah
	}
	h = 1031
	i = c
	goto a
ai:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aj
	}
	cM = m.G8
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aJ, cN)
	a = m.M
	if cO == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn1012(m, an)
	a = m.M
	if aK == 0 {
		goto m
	}
	l = aK
	goto n
ak:
	if t == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	aF = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	an = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cH, an, cI)
	a = m.M
	if B == 0 {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	l = B
	goto n
x:
	if l2 != 1 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	j = ab
	goto p
y:
	am = 0
	cC = m.G1
	cD = Fn1155(m, l3, l1+l2<<2, b+56, am, b+52, l2, ak, cC+5803, am)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cD < am {
		goto ak
	}
	if l2 != 0 {
		j = t
		goto p
	}
	if t != 0 {
		j = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 5803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 99017
	cE = m.G26
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, aa+98397, b+32)
	a = m.M
	goto b
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	goto y
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	C = ao
	aP = b + 56
	v = ap
	aQ = 2
	goto ac
ad:
	aV = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto ae
	}
	h = 1030
	i = c
	goto a
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		h = ah
		i = c
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		h = ah
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = ah
	i = c
	goto a
f:
	if u == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if Y == 0 {
		h = X
		i = c
		goto a
	}
	ah = X
	ai = Y
	goto C
r:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		X = T
		Y = V
		u = W
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		X = T
		Y = V
		u = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = T
	Y = V
	u = W
	goto f
g:
	aB = 0
	if R == aB {
		X = Q
		Y = aB
		u = S
		goto f
	}
	T = Q
	U = R
	V = aB
	W = S
	goto r
s:
	aA = 1031
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		Q = aA
		R = O
		S = P
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		Q = aA
		R = O
		S = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = aA
	R = O
	S = P
	goto g
D:
	O = 0
	P = cl
	goto s
t:
	cl = 0
	goto D
e:
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if F == 0 {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		p = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	p = F
E:
	dl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bv == 0 {
		goto aq
	}
	dn = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, p, bu)
	a = m.M
	q = dn
ar:
	if q != 0 {
		goto as
	}
	ah = 1032
	ai = p
	goto C
af:
	cY = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	d = cY
	goto ag
ah:
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[8])))
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[13])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, aq, c0)
	a = m.M
	if D == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
F:
	c4 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[14])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a4 == 0 {
		goto au
	}
	c6 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	o = c6
av:
	if o == 0 {
		cl = n
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = m.G32
	if c8 == c9 {
		goto aw
	}
	bb = b + 60
	w = 0
	E = o
	bc = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	g = Fn1001(m, E, bb, bc)
	a = m.M
	if w == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if g == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G22
	if da != db {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh <= ad {
		goto I
	}
	if ad <= bh>>1 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+ad<<2))) = g
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
at:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aA
	}
	c1 = m.G8
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a2 = Fn1012(m, aq)
	a = m.M
	if a2 == 0 {
		goto t
	}
	n = a2
	goto F
au:
	c7 = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	o = c7
	goto av
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bb = b + 56
	w = as
	E = ar
	bc = 2
	goto ax
ay:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	at = 0
	ae = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483646), at)
	a = m.M
	if ae == at {
		O = g
		P = at
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
I:
	bj = 0
	dd = m.Env.PyList_Append(m, d, g)
	a = m.M
	if dd < bj {
		O = g
		P = bj
		goto s
	}
	goto h
ap:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto L
	}
	di = m.G8
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bs, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	h = 1032
	i = c
	goto a
L:
	bt = Fn1012(m, au)
	a = m.M
	if bt != 0 {
		p = bt
		goto E
	}
	h = 1032
	i = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	do = m.Env.PyObject_GetAttr(m, p, bu)
	a = m.M
	q = do
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	bC = b + 60
	x = 0
	G = q
	bD = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	k = Fn1001(m, G, bC, bD)
	a = m.M
	if x == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if k != 0 {
		goto aG
	}
	h = 1032
	i = c
	goto a
aE:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bC = b + 56
	x = aw
	G = av
	bD = 2
	goto aF
aG:
	dr = m.G33
	if k == dr {
		goto P
	}
	ds = m.G34
	if k == ds {
		goto P
	}
	dt = m.G5
	if k != dt {
		goto aJ
	}
P:
	du = m.G33
	bK = base.B2i32(k == du)
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if bK == 0 {
		goto i
	}
	dv = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[10])))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bO == 0 {
		goto aL
	}
	dx = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	e = dx
aM:
	if e != 0 {
		goto aN
	}
	h = 1033
	i = c
	goto a
aJ:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aK
	}
	Q = 1032
	R = k
	S = bI
	goto g
c:
	T = L
	U = e
	V = 0
	W = N
	goto r
R:
	L = 1033
	N = 0
	goto c
i:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		z = ci
		A = c
		goto k
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	z = ck
	A = c
	goto k
aL:
	dy = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	e = dy
	goto aM
aN:
	bP = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[13])))
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ax, dA)
	a = m.M
	if H == 0 {
		goto aO
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		r = H
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
	r = H
S:
	dE = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bU == 0 {
		goto aP
	}
	dG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, r, bT)
	a = m.M
	s = dG
aQ:
	I = 1033
	if s != 0 {
		goto aR
	}
	T = I
	U = e
	V = r
	W = 0
	goto r
aO:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aS
	}
	dB = m.G8
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bR, dC)
	a = m.M
	if dD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bS = Fn1012(m, ax)
	a = m.M
	if bS == 0 {
		goto R
	}
	r = bS
	goto S
aP:
	dH = m.Env.PyObject_GetAttr(m, r, bT)
	a = m.M
	s = dH
	goto aQ
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = m.G32
	if dI == dJ {
		goto aT
	}
	b1 = b + 60
	J = s
	y = 0
	b2 = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	f = Fn1001(m, J, b1, b2)
	a = m.M
	if y == 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	K = 0
	if f == K {
		L = I
		N = K
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G22
	if dM != dN {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto V
	}
	if af <= b7>>1 {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dO+af<<2))) = f
j:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto i
aT:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bX + 1
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	b1 = b + 56
	J = ay
	y = az
	b2 = 2
	goto aU
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		L = I
		N = K
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		L = I
		N = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = I
	N = K
	goto c
V:
	dR = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= dR {
		goto j
	}
	goto Y
aV:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	b9 = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), b9)
	a = m.M
	if ag == b9 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto j
}
func Fn1678(m *base.Module, l0 int32) int32 {
	a := m.M
	var bX, d, bY, al, bZ, b0, b1, am, an, E, N, ao, ap, aq, ar, as int32
	var at, O, b2, b3, b4, b5, P, au, Q, av, b6, aw, R, b7, ax, b8 int32
	var ay, az, aA, aB, S, aC, aD, T, F, U, V, aE, b9, aF, aG, G int32
	var ca, H, cb, aH, aI, aJ, I, aK, j, l, cc, aL, cd, aM, ce, aN int32
	var W, cf, cg, ch, aO, ci, aP, cj, aQ, ck, aR, cl, aS, z, aT, aU int32
	var aV, aW, cm, cn, aX, co, cp, cq, cr, X, cs, ct, cu, cv, Y, cw int32
	var cx, aY, cy, cz, k, Z, cA, cB, cC, r, cD, aa, s, ab, aZ, cE int32
	var cF, cG, a0, a1, a2, cH, cI, o, a3, cJ, a4, t, cK, cL, cM, a5 int32
	var a6, a7, a8, ac, cN, cO, cP, i, a9, ba, J, bb, u, cQ, cR, cS int32
	var bc, bd, v, cT, cU, cV, be, bf, bg, bh, ad, cW, cX, cY, cZ, ae int32
	var c0, c1, c2, c3, af, c4, c5, c6, c7, ag, c8, c9, da, db, A, dc int32
	var dd, de, df, p, dg, bi, bj, dh, di, dj, bk, bl, B, dk, dl, dm int32
	var dn, n, do, dp, ah, bm, bn, bo, dq, dr, ds, bp, bq, C, dt, du int32
	var dv, dw, h, dx, K, dy, dz, br, ai, dA, dB, bs, dC, dD, bt, bu int32
	var dE, dF, dG, bv, bw, D, dH, dI, dJ, dK, q, dL, bx, by, dM, dN int32
	var dO, bz, bA, dP, dQ, w, bB, bC, dR, dS, dT, bD, bE, dU, dV, x int32
	var bF, bG, dW, dX, dY, bH, bI, y, bJ, bK, dZ, d0, d1, bL, bM, g int32
	var e, f, bN, bO, bP, bQ, bR, b, c, d2, bS, d3, d4, aj, bT, L int32
	var d5, bU, bV, d6, d7, d8, d9, ea, eb, bW, ak int32
	var ec, ed, ee int64
	_, _, _, _, _ = b6, dg, do, dx, dL
	bX = m.G0
	d = bX - 256
	m.G0 = d
	bY = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[18])))
	if al == 0 {
		goto u
	}
	if al != l0 {
		goto v
	}
	ak = 0
e:
	m.G0 = d + 256
	return ak
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < am {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
w:
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19]))) = E
	N = 0
	if E != 0 {
		goto x
	}
	b = N
	c = 1
a:
	d2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[18])))
	if bS == 0 {
		goto y
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[19])))
	if b^1|base.B2i32(d4 == 0) != 0 {
		L = bS
		goto z
	}
	aj = m.G1
	Fn1690(m, aj+60654, c, aj+2980)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	if bT == 0 {
		goto c
	}
	L = bT
z:
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[18]))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c:
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[18])))
	if eb != 0 {
		goto A
	}
	bW = -1
B:
	ak = bW
	goto e
v:
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+96884)
	a = m.M
	ak = -1
	goto e
x:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
C:
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20]))) = aq
	if aq == 0 {
		b = N
		c = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21]))) = as
	if as == 0 {
		b = N
		c = 1
		goto a
	}
	at = 0
	O = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	b4 = m.Env.PyObject_SetAttrString(m, b2, O+79331, b3)
	a = m.M
	if !(at <= b4) {
		b = at
		c = 1
		goto a
	}
	b5 = m.G7
	P = *(*int32)(unsafe.Add(a, uint32(b5)))
	if P&-65536 == 51314688 {
		goto D
	}
	au = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(P) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(P)>>(uint(au)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q + 60659
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q + 50919
	av = d + 48
	b6 = m.Env.PyOS_snprintf(m, av, int32(200), Q+70480, d+au)
	a = m.M
	aw = 1
	R = 0
	b7 = m.Env.PyErr_WarnEx(m, R, av, aw)
	a = m.M
	if b7 < R {
		b = R
		c = aw
		goto a
	}
D:
	ax = 0
	b8 = m.G1
	ay = m.Env.PyTuple_New(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[22]))) = ay
	if ay == 0 {
		b = ax
		c = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+99017, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23]))) = aB
	if aB == 0 {
		b = az
		c = 1
		goto a
	}
	S = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+99017, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[24]))) = aD
	if aD == S {
		b = S
		c = 1
		goto a
	}
	T = 0
	F = T
	U = T
	V = T
E:
	aE = m.G1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+184224+F))))
	aF = b9 & 31
	aG = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aE+184480+U, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	if G == aG {
		H = G
		goto f
	}
	if uint32(V) < 15 {
		H = G
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)+48))
	H = ca
f:
	if H != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aJ = m.G1
	I = aJ + 184480 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, I, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25]))) = aK
	j = 0
	l = 1
	if aK == j {
		b = j
		c = l
		goto a
	}
	cc = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, I+43, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[26]))) = aL
	if aL == 0 {
		b = j
		c = l
		goto a
	}
	cd = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, I+94, int32(96))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27]))) = aM
	if aM == 0 {
		b = j
		c = l
		goto a
	}
	ce = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, I+190, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28]))) = aN
	if aN == 0 {
		b = j
		c = l
		goto a
	}
	W = 120
H:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+891380+W)))
	ch = m.Env.PyObject_Hash(m, cg)
	a = m.M
	if ch == -1 {
		b = j
		c = l
		goto a
	}
	aO = W + 4
	if aO != 392 {
		W = aO
		goto H
	}
	ci = m.G1
	aP = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[29]))) = aP
	if aP == 0 {
		b = j
		c = l
		goto a
	}
	cj = m.G1
	aQ = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[30]))) = aQ
	if aQ == 0 {
		b = j
		c = l
		goto a
	}
	ck = m.G1
	aR = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[31]))) = aR
	if aR == 0 {
		b = j
		c = l
		goto a
	}
	cl = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	aS = 1
	z = m.Env.PyTuple_Pack(m, aS, d)
	a = m.M
	if z == 0 {
		goto I
	}
	aT = m.G1
	aU = Fn1679(m, 0, aT+712144, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		aX = aU
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[32])))
	aX = cn
J:
	if aX != 0 {
		goto g
	}
I:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto g
	}
	b = 1
	c = aS
	goto a
F:
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb+891380+F+120))) = H
	aH = U + aF
	aI = V + 1
	if aI != 64 {
		F = F + 4
		U = aH
		V = aI
		goto E
	}
	goto G
g:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp != 0 {
		goto d
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33])))
	if cr == 0 {
		goto L
	}
	X = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	cv = m.Env.PyObject_SetAttr(m, cs, ct, cu)
	a = m.M
	if cv < 0 {
		goto d
	}
L:
	Y = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	cw = m.G1
	cx = m.Env.PyDict_GetItemString(m, Y, cw+60659)
	a = m.M
	if cx != 0 {
		goto M
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	cz = m.Env.PyDict_SetItemString(m, Y, aY+60659, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
M:
	k = m.G1
	Z = m.G23
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = k + 891748
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = k + 891728
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = k + 891708
	cA = Fn1680(m)
	a = m.M
	if cA < 0 {
		goto d
	}
	cB = Fn1681(m)
	a = m.M
	if cB < 0 {
		goto d
	}
	cC = Fn1682(m)
	a = m.M
	if cC < 0 {
		goto d
	}
	r = 1
	cD = Fn1683(m)
	a = m.M
	if 0 <= cD {
		goto N
	}
	b = r
	c = 1
	goto a
d:
	bR = 1
	b = bR
	c = bR
	goto a
N:
	aa = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ee
	s = Fn1684(m, d+48, 6)
	a = m.M
	if s == 0 {
		b = r
		c = 27
		goto a
	}
	ab = 0
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[45])))
	cG = m.Env.PyDict_SetItem(m, cE, cF, s)
	a = m.M
	if ab <= cG {
		goto O
	}
	g = s
	e = 27
	f = ab
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = r
		c = e
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		b = r
		c = e
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		b = r
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = r
	c = e
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	a2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	o = Fn1685(m, cI, d+48, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 37
		goto a
	}
	a3 = 37
	cJ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[46])))
	t = Fn1686(m, o, a4)
	a = m.M
	if t == 0 {
		g = o
		e = a3
		f = ab
		goto b
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[19])))
	cM = m.Env.PyDict_SetItem(m, cL, a4, t)
	a = m.M
	if !(0 <= cM) {
		g = o
		e = a3
		f = t
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	ac = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	i = Fn1685(m, cP, d+48, 2)
	a = m.M
	if i == 0 {
		b = 1
		c = 38
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	J = 38
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	u = Fn1686(m, i, bb)
	a = m.M
	if u == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[19])))
	cS = m.Env.PyDict_SetItem(m, cR, bb, u)
	a = m.M
	if cS < 0 {
		g = i
		e = J
		f = u
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = Fn1686(m, i, ba)
	a = m.M
	if v == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[19])))
	cV = m.Env.PyDict_SetItem(m, cU, ba, v)
	a = m.M
	if cV < 0 {
		g = i
		e = J
		f = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	cZ = m.Env.PyDict_SetItem(m, cW, cX, cY)
	a = m.M
	if !(0 <= cZ) {
		b = 1
		c = 40
		goto a
	}
	ae = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
	c3 = m.Env.PyDict_SetItem(m, c0, c1, c2)
	a = m.M
	if !(0 <= c3) {
		b = 1
		c = 41
		goto a
	}
	af = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[56])))
	c7 = m.Env.PyDict_SetItem(m, c4, c5, c6)
	a = m.M
	if !(0 <= c7) {
		b = 1
		c = 42
		goto a
	}
	ag = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	db = m.Env.PyDict_SetItem(m, c8, c9, da)
	a = m.M
	if !(0 <= db) {
		b = 1
		c = 45
		goto a
	}
	A = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	p = Fn1687(m, A+712080, dc, dd, de, df)
	a = m.M
	if p == 0 {
		b = 1
		c = 49
		goto a
	}
	dg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	bi = 0
	bj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	dj = m.Env.PyDict_SetItem(m, dh, di, p)
	a = m.M
	if !(bi <= dj) {
		g = p
		e = 49
		f = bi
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	B = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	n = Fn1687(m, B+712096, dk, dl, dm, dn)
	a = m.M
	if n == 0 {
		b = 1
		c = 59
		goto a
	}
	do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dp = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
P:
	bn = 0
	bo = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[19])))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[44])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, n)
	a = m.M
	if !(bn <= ds) {
		g = n
		e = 59
		f = bn
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	C = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	h = Fn1687(m, C+712112, dt, du, dv, dw)
	a = m.M
	if h == 0 {
		b = 1
		c = 73
		goto a
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	K = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[65])))
	br = m.Env.PyObject_CallObject(m, dz, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = br
	ai = 73
	if br == K {
		g = h
		e = ai
		f = K
		goto b
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[53])))
	bs = Fn1688(m, dB)
	a = m.M
	if bs == 0 {
		g = h
		e = ai
		f = K
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = bs
	dD = m.G2
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = dD + 794
	bt = 0
	bu = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[19])))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[63])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, h)
	a = m.M
	if dG < bt {
		g = h
		e = ai
		f = bt
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	D = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	q = Fn1687(m, D+712128, dH, dI, dJ, dK)
	a = m.M
	if q == 0 {
		b = 1
		c = 97
		goto a
	}
	dL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bx = 0
	by = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[19])))
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, q)
	a = m.M
	if !(bx <= dO) {
		g = q
		e = 97
		f = bx
		goto b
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
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[43])))
	w = Fn1688(m, dQ)
	a = m.M
	if w == 0 {
		b = 1
		c = 113
		goto a
	}
	bB = 0
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, w)
	a = m.M
	if !(bB <= dT) {
		g = w
		e = 113
		f = bB
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto s
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[43])))
	x = Fn1688(m, dV)
	a = m.M
	if x == 0 {
		b = 1
		c = 114
		goto a
	}
	bF = 0
	bG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[19])))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[67])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, x)
	a = m.M
	if !(bF <= dY) {
		g = x
		e = 114
		f = bF
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bJ = 0
	bK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[19])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[68])))
	d1 = m.Env.PyDict_SetItem(m, dZ, d0, y)
	a = m.M
	if !(bJ <= d1) {
		g = y
		e = 1
		f = bJ
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
y:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 != 0 {
		goto c
	}
	d7 = m.G1
	d8 = m.G3
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+60654)
	a = m.M
	goto c
A:
	bW = 0
	goto B
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cw, b, ab, D, aL, ac, aM, ad, aN, ae, aO, af, aP, ag, aQ int32
	var ah, cx, cy, ai, aR, aj, aS, ak, aT, al, aU, am, aV, E, cz, cA int32
	var cB, an, cC, cD, aW, ao, aX, ap, cE, aY, aZ, aq, p, q, cF, cG int32
	var cH, cI, a0, i, a1, ar, c, u, a2, a3, cJ, cK, cL, as, a4, cM int32
	var cN, F, cO, a5, cP, a6, cQ, h, cR, a7, cS, cT, cU, cV, a8, cW int32
	var at, cX, cY, j, a9, cZ, c0, G, ba, bb, bc, bd, be, bf, c1, bg int32
	var c2, c3, c4, c5, bh, bi, c6, c7, bj, c8, bk, bl, bm, bn, k, bo int32
	var bp, c9, da, au, av, bq, br, db, H, I, v, aw, ax, d, bs, bt int32
	var ay, e, f, dc, dd, de, df, dg, az, bu, dh, bv, aA, bw, di, bx int32
	var by, dj, aB, dk, aC, bz, dl, aD, dm, dn, aE, bA, aF, bB, bC, do int32
	var J, bD, bE, g, dp, dq, bF, aG, bG, aH, bH, bI, bJ, bK, dr, aI int32
	var bL, bM, aJ, bN, bO, bP, ds, dt, w, bQ, bR, l, n, o, bS, bT int32
	var bU, bV, x, y, bW, bX, bY, z, A, K, L, N, O, bZ, b0, P int32
	var b1, b2, b3, r, s, t, b4, b5, b6, b7, b8, b9, Q, ca, cb, R int32
	var cc, cd, S, ce, cf, T, cg, ch, U, ci, cj, B, V, du, dv, dw int32
	var W, ck, cl, X, cm, cn, Y, co, cp, Z, cq, cr, aa, cs, ct, cu int32
	var C int32
	var cv, dx, dy, dz int64
	_, _ = cB, dw
	aK = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	ab = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == aK {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto E
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 11895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 26280
	cz = m.G26
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, E+98397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	cu = m.G1
	Fn1886(m, cu+11874, 115, cu+2462)
	a = m.M
	C = 0
d:
	m.G0 = b + 144
	return C
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 11895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 26280
	du = m.G26
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, V+98397, b+32)
	a = m.M
	goto b
aa:
	B = q + 2
	goto a
ab:
	B = q + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
ac:
	cJ = m.G5
	if u != cJ {
		h = u
		goto f
	}
	cK = m.G5
	if ar == cK {
		h = u
		goto f
	}
	cL = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		F = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[72])))
	F = cN
ad:
	cO = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a5 {
		h = F
		goto f
	}
	cP = m.G5
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = a6
	if a6 != 0 {
		h = F
		goto f
	}
	cQ = m.G5
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	h = F
f:
	cR = m.G5
	if h == cR {
		goto J
	}
	a7 = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[73])))
	cU = m.Env.PyObject_SetItem(m, c, cT, h)
	a = m.M
	if a7 <= cU {
		goto J
	}
	z = a7
	A = 119
g:
	K = z
	L = 0
	N = A
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	b3 = m.G1
	Fn1886(m, b3+11874, N, b3+2462)
	a = m.M
	r = 0
	s = K
	t = L
K:
	if s == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		C = r
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		C = r
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		C = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = r
	goto d
L:
	aW = (1 - l2) & 3
	if aW == 0 {
		aq = l2
		goto ae
	}
	ao = b + 96 + l2<<2
	aX = aW
	ap = l2
af:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE == 0 {
		B = ap
		goto a
	}
	aY = ap + 1
	aZ = aX + -1
	if aZ != 0 {
		ao = ao + 4
		aX = aZ
		ap = aY
		goto af
	}
	aq = aY
ae:
	if uint32(l2+-2) < 3 {
		goto e
	}
	p = b + 96 + aq<<2
	q = aq
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if cF == 0 {
		B = q
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cG != 0 {
		goto ah
	}
	B = q + 1
	goto a
X:
	an = 0
	cC = m.G1
	cD = Fn1932(m, l3, aL, b+64, an, b+96, l2, D, cC+11895, an)
	a = m.M
	if cD < an {
		goto b
	}
	goto L
E:
	if l2 != 5 {
		goto Z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = 0
	cx = m.G1
	cy = Fn1932(m, l3, aL, b+64, ah, b+96, l2, D, cx+11895, ah)
	a = m.M
	if cy < ah {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto L
G:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto F
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto G
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	goto H
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto I
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cI == 0 {
		goto ab
	}
	a0 = q + 4
	if a0 != 5 {
		p = p + 16
		q = a0
		goto ag
	}
	goto e
J:
	cV = m.G5
	if ar == cV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cW = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	at = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	if j == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
au:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[76])))
	G = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), j)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto N
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if G != 0 {
		goto av
	}
at:
	z = 0
	A = 121
	goto g
h:
	c1 = m.G5
	if a1 == c1 {
		goto O
	}
	bg = 0
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[77])))
	c4 = m.Env.PyObject_SetItem(m, c, c3, a1)
	a = m.M
	if bg <= c4 {
		goto O
	}
	z = bg
	A = 126
	goto g
av:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
O:
	c5 = m.G5
	if i != c5 {
		goto aw
	}
	bh = 0
	x = bh
	y = bh
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		r = bW
		s = x
		t = y
		goto K
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	r = bY
	s = x
	t = y
	goto K
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G23
	c7 = m.G1
	if bi == c6 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[78])))
	c8 = m.G18
	if bi != c8 {
		goto ay
	}
ax:
	bk = m.Env.PyDict_Size(m, i)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		v = i
		aw = bk
		ax = 1
		goto P
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + bm
	v = i
	aw = bk
	ax = bm
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v != 0 {
		d = v
		bs = aw
		bt = ax
		goto Q
	}
	z = 0
	A = 128
	goto g
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	e = ay
	f = ay
az:
	if bt == 0 {
		goto aA
	}
	dc = m.Env.PyDict_Size(m, d)
	a = m.M
	if bs == dc {
		goto aB
	}
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+43941)
	a = m.M
	J = -1
A:
	switch J + 1 {
	case 0:
		l = e
		n = f
		o = 128
		goto i
	case 1:
		goto B
	default:
	}
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if w != 0 {
		goto aD
	}
	l = aI
	n = aJ
	o = 129
i:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		K = l
		L = n
		N = o
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		K = l
		L = n
		N = o
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = l
	L = n
	N = o
	goto p
T:
	d = k
	bs = 0
	bt = bn
	goto Q
ay:
	if bj == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bn = 0
	k = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483647), bn)
	a = m.M
	if k != 0 {
		goto aF
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	z = bo
	A = 128
	goto g
j:
	v = H
	aw = I
	ax = 0
	goto P
aE:
	db = m.Env.PyObject_GetIter(m, i)
	a = m.M
	H = db
	I = 0
	goto j
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = m.G16
	if bp == c9 {
		goto T
	}
	da = m.G22
	if bp == da {
		goto T
	}
	au = m.Env.PyObject_GetIter(m, k)
	a = m.M
	av = 0
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		H = au
		I = av
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		H = au
		I = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = au
	I = av
	goto j
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e = aI
	f = aJ
	goto az
k:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&4 == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF != 2 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	goto R
B:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		x = e
		y = f
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		x = e
		y = f
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = e
	y = f
	goto z
aA:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G16
	if by != dj {
		goto aK
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk <= aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(d+16+aB<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bz < 1073741824 {
		aF = aC
		bB = bz
		goto W
	}
	g = aC
	goto k
aB:
	dg = m.Env.PyDict_Next(m, d, b+128, b+64, b+140)
	a = m.M
	if dg == 0 {
		J = 0
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bu {
		bv = az
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bu + 1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = dh
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bw {
		bx = aA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bw + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bx = di
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	J = 1
	goto A
aN:
	bC = m.Env.PyIter_Next(m, d)
	a = m.M
	if bC != 0 {
		g = bC
		goto k
	}
	do = Fn1965(m)
	a = m.M
	J = do
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	g = aF
	goto k
aK:
	dl = m.G22
	if by != dl {
		goto aN
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm <= aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dn+aD<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bA {
		g = aE
		goto k
	}
	aF = aE
	bB = bA
	goto W
aG:
	dr = Fn1967(m, g, b+132, b+136)
	a = m.M
	if dr == 0 {
		goto R
	}
	l = e
	n = f
	o = 128
	goto i
aH:
	bK = 128
	if bF < 0 {
		l = e
		n = f
		o = bK
		goto i
	}
	Fn1966(m, g)
	a = m.M
	l = e
	n = f
	o = bK
	goto i
}
func Fn2280(m *base.Module) int32 {
	a := m.M
	var ax, b, K, c, B, ay, az, aA, aB, aC, L, r, aD, aE, aF, aG int32
	var aH, aI, N, s, aJ, aK, aL, aM, aN, aO, O, d, aP, aQ, aR, aS int32
	var aT, aU, P, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, Q, h, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, R, i, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, S int32
	var j, bz, bA, bB, bC, bD, bE, bF, bG, bH, T, t, bI, bJ, bK, bL int32
	var bM, bN, U, k, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, V, u int32
	var bY, bZ, b0, b1, b2, b3, W, e, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, X, n, cn, co, cp int32
	var cq, cr, cs, ct, cu, Y, o, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var Z, v, cE, cF, cG, cH, cI, cJ, aa, C, cK, cL, cM, cN, cO, ab int32
	var w, cP, cQ, cR, cS, cT, cU, ac, D, cV, cW, cX, cY, cZ, ad, f int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, ae, l, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, af, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, ag, x, dy, dz, dA, dB, dC, dD, ah, p int32
	var dE, dF, dG, dH, dI, dJ, dK, ai, q, dL, dM, dN, dO, dP, dQ, dR int32
	var aj, E, dS, dT, dU, dV, dW, ak, y, dX, al, dY, dZ, d0, d1, am int32
	var z, d2, an, d3, d4, d5, d6, ao, A, d7, d8, d9, ea, eb, ec, ap int32
	var F, ed, ee, ef, eg, eh, aq, G, ei, ej, ek, el, em, ar, as, at int32
	var I, au, J, av, aw, H int32
	var en, eo, ep int64
	ax = m.G0
	b = ax - 224
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	B = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	L = Fn2298(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	N = Fn2298(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	O = Fn2298(m, b+116, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	Q = Fn2298(m, b+112, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	R = Fn2298(m, b+108, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	S = Fn2298(m, b+104, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	en = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	eo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	T = Fn2298(m, b+100, b+128, bG, bF, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	U = Fn2298(m, b+96, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	V = Fn2298(m, b+92, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	W = Fn2298(m, b+88, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	X = Fn2298(m, b+84, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	ep = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	Y = Fn2298(m, b+80, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	Z = Fn2298(m, b+76, b+128, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	aa = Fn2298(m, b+72, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	ab = Fn2298(m, b+68, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184]))) = ab
	if ab == 0 {
		goto a
	}
	w = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	ac = Fn2298(m, b+64, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189]))) = ac
	if ac == 0 {
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	ad = Fn2298(m, b+60, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ae = Fn2298(m, b+56, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	af = Fn2298(m, b+52, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	ag = Fn2298(m, b+48, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	ah = Fn2298(m, b+44, b+128, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	ai = Fn2298(m, b+40, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	aj = Fn2298(m, b+36, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	ak = Fn2298(m, b+32, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[232])))
	am = Fn2298(m, b+28, b+128, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233]))) = am
	if am == 0 {
		goto a
	}
	z = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235])))
	ao = Fn2298(m, b+24, b+128, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[236]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	ap = Fn2298(m, b+20, b+128, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[81])))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[243])))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	aq = Fn2298(m, b+16, b+128, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[247])))
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	ar = Fn2298(m, b+12, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[249]))) = ar
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		H = 0
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = 0
	if at == I {
		aw = I
		goto c
	}
	H = I
b:
	m.G0 = b + 224
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto b
a:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		H = K
		goto b
	}
	J = -1
	av = au + J
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		H = J
		goto b
	}
	aw = J
	goto c
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cx, b, cy, ah, ai, aC, aj, cz, cA, t, V, cB, cC, cD, W int32
	var aD, c, cE, aE, cF, aF, cG, X, cH, cI, cJ, aG, aH, cK, B, aI int32
	var aJ, aK, aL, cL, cM, aM, cN, aN, cO, cP, u, ak, aO, aP, aQ, cQ int32
	var aR, cR, aS, cS, cT, v, al, j, aT, aU, cU, cV, aV, aW, aX, cW int32
	var am, Y, aY, cX, aZ, cY, a0, cZ, c0, d, a1, a2, c1, an, c2, F int32
	var a3, a4, c3, c4, c5, a5, o, c6, a6, c7, a7, c8, c9, k, a8, a9 int32
	var ba, da, db, Z, l, bb, ao, bc, bd, be, dc, dd, de, df, bf, bg int32
	var bh, bi, bj, dg, ap, dh, G, bk, bl, di, dj, dk, bm, p, dl, bn int32
	var dm, bo, dn, do, q, bp, bq, dp, dq, aq, ar, br, bs, bt, bu, H int32
	var C, bv, bw, bx, aa, by, bz, bA, bB, bC, bD, h, dr, bE, ds, bF int32
	var dt, du, r, bG, ab, bH, dv, bI, bJ, I, dw, dx, bK, bL, bM, bN int32
	var w, bO, dy, J, dz, dA, dB, dC, dD, s, bP, bQ, bR, bS, dE, dF int32
	var as, dG, dH, dI, K, bT, bU, bV, bW, dJ, dK, bX, D, bY, bZ, b0 int32
	var dL, dM, i, b1, b2, dN, dO, dP, b3, dQ, dR, dS, dT, at, dU, b4 int32
	var b5, au, ac, b6, x, dV, E, b7, dW, dX, L, b8, b9, ca, dY, cb int32
	var cc, dZ, d0, d1, d2, N, O, P, Q, cd, ce, cf, ad, ae, af, cg int32
	var ch, av, y, z, A, ci, cj, ck, aw, ax, ay, az, aA, cl, e, f int32
	var g, cm, R, S, T, cn, co, cp, cq, cr, cs, n, ag, ct, cu, cv int32
	var U int32
	var d3, cw int64
	_, _, _, _, _ = cD, cJ, dw, dK, d2
	aB = 0
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	cy = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	if l3 == aB {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 99017
	cH = m.G26
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+98397, b+16)
	a = m.M
b:
	cv = m.G1
	Fn2491(m, cv+80354, 135, cv+843)
	a = m.M
	U = 0
e:
	m.G0 = b + 96
	return U
q:
	aI = 136
	aJ = 0
	if B == aJ {
		aA = aI
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cL = m.G5
	if B != cL {
		goto s
	}
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[252])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aN == 0 {
		goto U
	}
	cO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	u = cO
V:
	ak = 0
	if u == ak {
		e = ak
		f = ak
		g = aI
		goto a
	}
	aO = m.Env.PyObject_Size(m, u)
	a = m.M
	if aO != -1 {
		goto W
	}
	y = u
	z = 0
	A = 136
f:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if ci <= 1073741823 {
		goto X
	}
	e = 0
	f = z
	g = A
a:
	cm = m.G1
	Fn2491(m, cm+80354, g, cm+843)
	a = m.M
	R = e
	S = f
	T = aJ
Y:
	if S == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	if R == 0 {
		n = T
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		n = T
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		n = T
		goto c
	}
	cr = R
	cs = T
Z:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	n = cs
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		U = n
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		U = n
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		U = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = n
	goto e
aa:
	cK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	B = cK
	goto q
ab:
	if t == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	cE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[251])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aF == 0 {
		goto aa
	}
	cG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	B = cG
	goto q
o:
	if l2 != 1 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto j
p:
	aj = 0
	cz = m.G1
	cA = Fn2580(m, l3, l1+l2<<2, b+80, aj, b+76, l2, ah, cz+80712, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA < aj {
		goto ab
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 99017
	cB = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, V+98397, b+48)
	a = m.M
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
h:
	cl = 0
	e = cl
	f = cl
	g = aA
	goto a
k:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = aw
	f = ay
	g = az
	goto a
t:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cg <= 1073741823 {
		goto ae
	}
	e = 0
	f = ae
	g = af
	goto a
s:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[251])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if a0 == 0 {
		goto af
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	d = cZ
ag:
	if d != 0 {
		goto ah
	}
	aA = 138
	goto h
U:
	cP = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	u = cP
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if aO != 1 {
		goto s
	}
	cQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[252])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aS == 0 {
		goto ai
	}
	cS = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	v = cS
aj:
	if v != 0 {
		goto ak
	}
	aA = 137
	goto h
ai:
	cT = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	v = cT
	goto aj
ak:
	al = 0
	j = Fn2582(m, v, al, al)
	a = m.M
	if j == 0 {
		y = v
		z = al
		A = 137
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G15
	if cU != cV {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV <= 1073741823 {
		goto am
	}
	n = j
	goto c
w:
	if 1073741823 < am {
		n = Y
		goto c
	}
	aY = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY == 0 {
		cr = j
		cs = Y
		goto Z
	}
	n = Y
	goto c
al:
	aX = m.Env.PyObject_Str(m, j)
	a = m.M
	if aX != 0 {
		goto an
	}
	ad = j
	ae = 0
	af = 137
	goto t
am:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	am = aW
	Y = j
	goto w
an:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	am = cW
	Y = aX
	goto w
af:
	c0 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	d = c0
	goto ag
ah:
	a1 = m.G5
	if d == a1 {
		h = a1
		goto d
	}
	a2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[260])))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[261])))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, an, c2)
	a = m.M
	if F == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	o = F
x:
	c6 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[262])))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a7 == 0 {
		goto ap
	}
	c8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, o, a6)
	a = m.M
	k = c8
aq:
	if k != 0 {
		goto ar
	}
	N = 0
	O = o
	P = d
	Q = 139
y:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		e = N
		f = P
		g = Q
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		e = N
		f = P
		g = Q
		goto a
	}
	aw = N
	ax = O
	ay = P
	az = Q
	goto k
z:
	e = 0
	f = d
	g = 139
	goto a
A:
	R = x
	S = h
	T = cf
	goto Y
d:
	dr = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[252])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bF == 0 {
		goto as
	}
	dt = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	r = dt
at:
	if r != 0 {
		goto au
	}
	e = 0
	f = h
	g = 141
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto av
	}
	c3 = m.G8
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn2498(m, an)
	a = m.M
	if a5 == 0 {
		goto z
	}
	o = a5
	goto x
ap:
	c9 = m.Env.PyObject_GetAttr(m, o, a6)
	a = m.M
	k = c9
	goto aq
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, db, b+80, int32(-2147483646), Z)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto l
	}
	ao = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		bd = ao
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		e = Z
		f = d
		g = 139
		goto a
	}
	dc = m.G33
	if l == dc {
		goto C
	}
	dd = m.G34
	if l == dd {
		goto C
	}
	de = m.G5
	if l != de {
		goto ay
	}
C:
	df = m.G33
	bg = base.B2i32(l == df)
az:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bg == 0 {
		goto aA
	}
	h = d
	goto d
ay:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto az
	}
	y = l
	z = d
	A = 139
	goto f
aA:
	bj = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[260])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[261])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ap, dh)
	a = m.M
	if G == 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		p = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	p = G
E:
	dl = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[264])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bo == 0 {
		goto aC
	}
	dn = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	q = dn
aD:
	if q != 0 {
		goto aE
	}
	ad = p
	ae = d
	af = 140
	goto t
aB:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto F
	}
	di = m.G8
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bl, dj)
	a = m.M
	if dk != 0 {
		goto aF
	}
	e = Z
	f = d
	g = 140
	goto a
F:
	bm = Fn2498(m, ap)
	a = m.M
	if bm != 0 {
		p = bm
		goto E
	}
	e = Z
	f = d
	g = 140
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aC:
	do = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	q = do
	goto aD
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G32
	if dp == dq {
		goto aG
	}
	H = q
	C = 0
	bv = b + 84
	bw = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	bx = 0
	aa = Fn2482(m, H, bv, bw, bx)
	a = m.M
	if C == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if aa != 0 {
		goto aI
	}
	e = 0
	f = d
	g = 140
	goto a
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	H = aq
	C = ar
	bv = b + 80
	bw = 2
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		h = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = aa
	goto d
as:
	du = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	r = du
	goto at
au:
	bG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[253])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[254])))
	if bH < 1 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dv != 16 {
		goto J
	}
	bI = m.G1
	bJ = bH + -1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[254]))) = bJ
	I = *(*int32)(unsafe.Add(a, uint32(bI+897956+bJ<<2)+1668))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(I))) = cw
	dw = m.Env.PyObject_Init(m, I, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	w = I
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bO + 1
aM:
	dy = m.G2
	J = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	s = Fn2611(m, dz, dy+1203, dA, w, dB, dC, dD)
	a = m.M
	if s == 0 {
		K = w
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+60)))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(dF)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if dE == as {
		goto aN
	}
	dG = m.G1
	dH = m.G39
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+51096)
	a = m.M
	bY = as
aO:
	N = bY
	O = s
	P = h
	Q = 141
	goto y
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[265])))
	i = m.Env.PyUnicode_Join(m, dM, D)
	a = m.M
	if i != 0 {
		goto aQ
	}
	y = D
	z = h
	A = 141
	goto f
aN:
	dJ = m.G5
	dK = Fn2507(m, s, dJ, b+80)
	a = m.M
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(bX)
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D != 0 {
		goto aP
	}
	bY = bX
	goto aO
n:
	bT = 141
	bU = m.G1
	Fn2491(m, bU+34360, bT, bU+843)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	y = r
	z = h
	A = bT
	goto f
J:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	bK = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if bK != 0 {
		w = bK
		goto aL
	}
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		K = bL
		goto n
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	K = bN
	goto n
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	dN = m.G5
	if i == dN {
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dO == 0 {
		goto P
	}
	dP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[266])))
	dQ = m.G5
	if b3 != dQ {
		goto aR
	}
	dR = m.G5
	dS = m.Env.PyNumber_Add(m, dR, i)
	a = m.M
	at = dS
aS:
	if at != 0 {
		goto aT
	}
	e = i
	f = h
	g = 142
	goto a
g:
	dV = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[267])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	L = m.Env.PyObject_VectorcallMethod(m, dX, b+80, int32(-2147483645), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if L != 0 {
		goto aV
	}
	e = x
	f = h
	g = 143
	goto a
R:
	if 1073741823 < au {
		x = ac
		goto g
	}
	b6 = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		x = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = ac
	goto g
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 <= 1073741823 {
		goto aW
	}
	x = i
	goto g
aR:
	dT = m.Env.PyUnicode_Concat(m, b3, i)
	a = m.M
	at = dT
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	au = dU
	ac = at
	goto R
aW:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	au = b5
	ac = i
	goto R
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dY = m.G15
	if ca == dY {
		cf = L
		goto A
	}
	cb = m.G5
	if L == cb {
		cf = cb
		goto A
	}
	cc = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.G26
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, cc+26051, b)
	a = m.M
	N = x
	O = L
	P = h
	Q = 143
	goto y
ae:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	av = 0
	if ch == av {
		aw = av
		ax = ad
		ay = ae
		az = af
		goto k
	}
	e = av
	f = ae
	g = af
	goto a
X:
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	ck = 0
	if cj != 0 {
		e = ck
		f = z
		g = A
		goto a
	}
	aw = ck
	ax = y
	ay = z
	az = A
	goto k
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aK, cJ, ah, ai, aL, cK, cL, aM, cM, aN, cN, aO, aj, cO int32
	var U, cP, cQ, cR, V, aP, aQ, ak, aR, cS, aS, cT, aT, u, c, aU int32
	var cU, cV, cW, cX, W, cY, cZ, c0, X, aV, aW, aX, aY, aZ, a0, a1 int32
	var c1, al, c2, F, a2, a3, c3, c4, c5, a4, n, c6, c7, am, an, a5 int32
	var a6, a7, a8, x, G, a9, ba, q, bb, bc, bd, be, c8, bf, c9, bg int32
	var da, db, h, bh, bi, dc, dd, de, df, bj, dg, dh, ao, bk, bl, bm int32
	var d, di, dj, dk, ap, bn, dl, dm, bo, dn, aq, do, H, bp, bq, dp int32
	var dq, dr, br, j, y, bs, ds, dt, du, I, J, bt, bu, ar, as, bv int32
	var bw, r, v, Y, Z, w, bx, by, bz, bA, bB, bC, bD, K, l, aa int32
	var bE, bF, bG, bH, dv, at, dw, L, bI, bJ, dx, dy, dz, bK, k, bL int32
	var dA, au, dB, N, bM, bN, dC, dD, dE, bO, o, dF, dG, av, aw, bP int32
	var bQ, bR, bS, z, O, bT, bU, s, bV, bW, bX, bY, dH, bZ, dI, b0 int32
	var dJ, dK, A, b1, b2, dL, dM, ax, ay, b3, b4, b5, b6, P, b7, B int32
	var b8, i, b9, ca, cb, cc, cd, ce, dN, dO, dP, dQ, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, dR, az, co, dS, dT, aA, cp, cq, dU, aB, cr int32
	var dV, dW, cs, ct, aC, aD, ab, aE, cu, cv, ac, ad, ae, cw, cx, cy int32
	var aF, aG, aH, aI, aJ, e, f, g, cz, C, D, E, Q, R, S, cA int32
	var cB, p, t, cC, cD, af, cE, cF, ag, cG, cH, T int32
	var dX int64
	_, _ = cR, c0
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	dX = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 40487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 99017
	cY = m.G26
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, W+98397, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	aX = m.G1
	Fn3282(m, aX+40475, 329, aX+1950)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
b:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		T = p
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		T = p
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		T = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = p
	goto e
i:
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		p = Q
		t = S
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		p = Q
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = Q
	t = S
	goto b
c:
	if D == 0 {
		p = C
		t = E
		goto b
	}
	Q = C
	R = D
	S = E
	goto i
a:
	cz = m.G1
	Fn3282(m, cz+40475, g, cz+1950)
	a = m.M
	C = 0
	D = e
	E = f
	goto c
v:
	if a0 != 0 {
		goto ab
	}
	a1 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[271])))
	al = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[273])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if F == 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	n = F
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ad
	}
	x = 0
	G = n
	a9 = b + 60
	ba = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	q = Fn3280(m, G, a9, ba)
	a = m.M
	if x == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	c8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[274])))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bg == 0 {
		goto af
	}
	da = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	h = da
ag:
	if h != 0 {
		goto ah
	}
	aC = 0
	aD = c
	ab = q
	aE = 339
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if aC == 0 {
		aI = aD
		aJ = aE
		goto z
	}
	ac = aC
	ad = aD
	ae = aE
aj:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		e = cw
		f = ad
		g = ae
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		e = cw
		f = ad
		g = ae
		goto a
	}
	aF = ac
	aG = ad
	aH = ae
A:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = aG
	aJ = aH
z:
	e = 0
	f = aI
	g = aJ
	goto a
ak:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto v
	}
	e = aY
	f = c
	g = 338
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
al:
	cU = m.G33
	if u == cU {
		goto B
	}
	cV = m.G34
	if u == cV {
		goto B
	}
	cW = m.G5
	if u != cW {
		goto ak
	}
B:
	cX = m.G33
	a0 = base.B2i32(u == cX)
	goto v
s:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cS = m.G33
	aS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aS {
		goto an
	}
	cT = m.G33
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS + 1
an:
	aT = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	u = aT
	goto l
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	cK = m.G1
	cL = Fn3370(m, l3, l1+l2<<2, b+56, b+72, l2, ah, cK+40487)
	a = m.M
	if cL < 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		aj = aM
		goto ao
	}
	cM = m.G33
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto ap
	}
	cN = m.G33
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
ap:
	aO = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aj = aO
ao:
	if l2 != 0 {
		u = aj
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO != 0 {
		u = aj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 40487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 99017
	cP = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, U+98397, b+32)
	a = m.M
	goto f
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
k:
	e = 0
	f = c
	g = 339
	goto a
C:
	if cq != 0 {
		goto ar
	}
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[275])))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		C = aB
		D = h
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[275])))
	C = dW
	D = h
	E = c
	goto c
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+87)))
	if dh&2 == 0 {
		d = c
		goto D
	}
	ao = 0
	bk = Fn3402(m, c, ao, ao)
	a = m.M
	if bk != 0 {
		goto as
	}
	e = ao
	f = c
	g = 345
	goto a
ac:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	c3 = m.G8
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a3, c4)
	a = m.M
	if c5 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn3285(m, al)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = a4
	goto w
ad:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	x = an
	G = am
	a9 = b + 56
	ba = 2
	goto ae
af:
	db = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	h = db
	goto ag
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	dc = m.G33
	if h == dc {
		goto G
	}
	dd = m.G34
	if h == dd {
		goto G
	}
	de = m.G5
	if h != de {
		goto aw
	}
G:
	df = m.G33
	cq = base.B2i32(h == df)
	goto C
aw:
	bj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bj {
		cq = bj
		goto C
	}
	e = h
	f = c
	g = 340
	goto a
D:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+87)))
	if dj&16 != 0 {
		goto ax
	}
	dk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[275])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		p = ap
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[275])))
	p = dm
	t = d
	goto b
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	d = bk
	goto D
ax:
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[271])))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[272])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aq, do)
	a = m.M
	if H == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	j = H
I:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = d
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G32
	if dt == du {
		goto aB
	}
	r = 0
	v = j
	Y = b + 60
	Z = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	w = Fn3280(m, v, Y, Z)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bD = 350
	if w == 0 {
		aI = d
		aJ = bD
		goto z
	}
	K = 0
	l = Fn3402(m, w, K, K)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == K {
		goto aC
	}
	if 1073741823 < aa {
		goto L
	}
	bE = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bH = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[271])))
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[276])))
	dw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, at, dw)
	a = m.M
	if L == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		k = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	k = L
N:
	bL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[271])))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[273])))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, au, dB)
	a = m.M
	if N == 0 {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		o = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	o = N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dG = m.G32
	if dF == dG {
		goto aF
	}
	z = 0
	O = o
	bT = b + 60
	bU = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	s = Fn3280(m, O, bT, bU)
	a = m.M
	if z == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if s == 0 {
		goto p
	}
	dH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[274])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if b0 == 0 {
		goto aH
	}
	dJ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, s, bZ)
	a = m.M
	A = dJ
aI:
	if A != 0 {
		goto aJ
	}
	aC = k
	aD = l
	ab = s
	aE = 351
	goto ai
Q:
	e = 0
	f = d
	g = 350
	goto a
ay:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dp = m.G8
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bq, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn3285(m, aq)
	a = m.M
	if br == 0 {
		goto Q
	}
	j = br
	goto I
q:
	e = 0
	f = l
	g = 351
	goto a
p:
	ac = k
	ad = l
	ae = 351
	goto aj
aL:
	aA = 0
	cp = Fn3402(m, i, aA, aA)
	a = m.M
	if cp == aA {
		goto aM
	}
	Q = cp
	R = i
	S = l
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(az))) = co + 1
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[275])))
	C = dT
	D = i
	E = l
	goto c
R:
	e = i
	f = l
	g = 353
	goto a
S:
	if cm == 0 {
		goto aO
	}
	cn = m.Env.PyObject_Size(m, i)
	a = m.M
	if cn == -1 {
		goto R
	}
	if cn < 2 {
		goto aL
	}
aO:
	dR = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[275])))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	if co <= 1073741823 {
		goto aN
	}
	C = az
	D = i
	E = l
	goto c
aC:
	if 1073741823 < aa {
		e = K
		f = d
		g = bD
		goto a
	}
	ck = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 350
	if ck != 0 {
		e = K
		f = d
		g = cl
		goto a
	}
	aF = w
	aG = d
	aH = cl
	goto A
az:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch <= 1073741823 {
		goto aP
	}
	e = cg
	f = d
	g = 350
	goto a
aB:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
aR:
	ar = 2
	as = b + 56
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = J
	v = I
	Y = as
	Z = ar
	goto m
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aS
	}
	dx = m.G8
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bJ, dy)
	a = m.M
	if dz == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bK = Fn3285(m, at)
	a = m.M
	if bK == 0 {
		goto q
	}
	k = bK
	goto N
aE:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	dC = m.G8
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bN, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn3285(m, au)
	a = m.M
	if bO == 0 {
		goto p
	}
	o = bO
	goto O
aF:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	z = aw
	O = av
	bT = b + 56
	bU = 2
	goto aG
aH:
	dK = m.Env.PyObject_GetAttr(m, s, bZ)
	a = m.M
	A = dK
	goto aI
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = m.G32
	if dL == dM {
		goto aW
	}
	P = k
	b7 = b + 60
	B = 0
	b8 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	i = Fn3280(m, P, b7, b8)
	a = m.M
	if B == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if i == 0 {
		goto q
	}
	dN = m.G33
	if i == dN {
		goto X
	}
	dO = m.G34
	if i == dO {
		goto X
	}
	dP = m.G5
	if i != dP {
		goto aY
	}
X:
	dQ = m.G33
	cm = base.B2i32(i == dQ)
	goto S
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	P = ax
	b7 = b + 56
	B = ay
	b8 = 2
	goto aX
aY:
	cf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cf {
		cm = cf
		goto S
	}
	goto R
aP:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	cj = 350
	if ci == 0 {
		aF = j
		aG = d
		aH = cj
		goto A
	}
	e = cg
	f = d
	g = cj
	goto a
aM:
	e = i
	f = l
	g = 356
	goto a
ar:
	cs = 0
	ct = Fn3402(m, h, cs, cs)
	a = m.M
	if ct != 0 {
		Q = ct
		R = h
		S = c
		goto i
	}
	e = h
	f = c
	g = 342
	goto a
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cN, b, cO, am, an, aO, cP, cQ, w, Y, cR, cS, cT, Z, aP int32
	var D, aQ, cU, ao, cV, E, aR, aa, cW, cX, cY, aS, aT, aU, cZ, c0 int32
	var c1, aV, k, c2, c3, ap, aq, aW, aX, aY, aZ, z, F, a0, a1, c4 int32
	var i, a2, a3, a4, a5, ab, c5, c6, c7, c8, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, c9, ar, da, G, bf, bg, db, dc, dd, bh, l, de, df int32
	var as, at, bi, bj, bk, bl, bm, A, H, bn, c, bo, bp, bq, br, u int32
	var bs, dg, au, dh, I, bt, bu, bv, di, dj, dk, av, dl, J, aw, bw int32
	var bx, dm, ax, dn, K, by, bz, bA, do, dp, dq, ay, dr, L, az, bB int32
	var bC, ds, aA, dt, N, bD, bE, du, dv, dw, bF, n, dx, dy, aB, aC int32
	var bG, bH, bI, bJ, B, bK, O, bL, h, bM, bN, bO, bP, bQ, dz, dA int32
	var bR, bS, bT, bU, aD, ac, dB, bV, dC, aE, ad, ae, af, bW, ag, d int32
	var P, x, o, dD, dE, bX, dF, aF, bY, aG, bZ, b0, aH, aI, b1, b2 int32
	var dG, dH, dI, b3, b4, b5, v, b6, b7, b8, dJ, aJ, dK, Q, b9, ca int32
	var dL, dM, dN, cb, p, dO, dP, aK, aL, cc, cd, ce, cf, R, cg, C int32
	var ch, dQ, j, ci, cj, ck, cl, dR, dS, dT, dU, cm, cn, co, cp, dV int32
	var cq, dW, cr, dX, cs, dY, dZ, y, ct, cu, cv, aM, cw, cx, cy, cz int32
	var ah, ai, S, aj, ak, cA, cB, T, U, V, W, cC, cD, cE, e, f int32
	var g, cF, q, r, s, cG, cH, cI, cJ, t, al, cK, cL, cM, X int32
	var d0 int64
	_, _ = cT, cY
	aN = 0
	cN = m.G0
	b = cN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cO = m.G1
	d0 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	if l3 == aN {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 43562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 99017
	cW = m.G26
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aa+98397, b)
	a = m.M
b:
	cM = m.G1
	Fn3615(m, cM+43539, 134, cM+3112)
	a = m.M
	X = 0
g:
	m.G0 = b + 80
	return X
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = t
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		X = t
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		X = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = t
	goto g
d:
	if q == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		t = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		t = s
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
	goto c
a:
	cF = m.G1
	Fn3615(m, cF+43539, g, cF+3112)
	a = m.M
	q = e
	r = f
	s = 0
	goto d
y:
	e = 0
	f = cE
	g = 135
	goto a
z:
	cE = 0
	goto y
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = m.G32
	if c2 == c3 {
		goto ad
	}
	z = 0
	F = k
	a0 = b + 68
	a1 = -2147483646
ae:
	c4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn3612(m, F, a0, a1)
	a = m.M
	if z == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	ab = 0
	if i == ab {
		cE = ab
		goto y
	}
	c5 = m.G33
	if i == c5 {
		goto B
	}
	c6 = m.G34
	if i == c6 {
		goto B
	}
	c7 = m.G5
	if i != c7 {
		goto af
	}
B:
	c8 = m.G33
	a8 = base.B2i32(i == c8)
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if a8 == 0 {
		goto ah
	}
	bb = m.G33
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		t = bb
		goto c
	}
	bd = m.G33
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	t = bd
	goto c
ai:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aj
	}
	cZ = m.G8
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aU, c0)
	a = m.M
	if c1 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aV = Fn3618(m, ao)
	a = m.M
	if aV == 0 {
		goto z
	}
	k = aV
	goto j
ak:
	if w == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[278])))
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ao, cV)
	a = m.M
	if E == 0 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		k = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aR + 1
	k = E
	goto j
w:
	if l2 != 1 {
		goto ac
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	D = Z
	goto l
x:
	cP = m.G1
	cQ = Fn3716(m, l3, l1+l2<<2, b+64, b+60, l2, am, cP+43562)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cQ < 0 {
		goto ak
	}
	if l2 != 0 {
		D = w
		goto l
	}
	if w != 0 {
		D = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 43562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 99017
	cR = m.G26
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Y+98397, b+32)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	z = aq
	F = ap
	a0 = b + 64
	a1 = 3
	goto ae
m:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		e = T
		f = U
		g = V
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		e = T
		f = U
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = T
	f = U
	g = V
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ak == 0 {
		e = ah
		f = ai
		g = aj
		goto a
	}
	T = ah
	U = ai
	V = aj
	W = ak
	goto m
F:
	ah = cw
	ai = cx
	S = cy
	aj = cz
	ak = 0
	goto n
af:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ag
	}
	cw = a6
	cx = 0
	cy = i
	cz = 135
	goto F
ah:
	be = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[278])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[280])))
	da = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ar, da)
	a = m.M
	if G == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		l = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	l = G
G:
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	df = m.G32
	if de == df {
		goto aq
	}
	bm = b + 68
	A = 0
	H = l
	bn = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c = Fn3612(m, H, bm, bn)
	a = m.M
	if A == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	u = 0
	if c == u {
		aM = u
		goto p
	}
	bs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[278])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[281])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if I == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if bt < 1073741824 {
		goto at
	}
	if c != I {
		goto q
	}
f:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[278])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[282])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if N == 0 {
		goto au
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
I:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G32
	if dx == dy {
		goto av
	}
	B = 0
	bK = b + 68
	O = n
	bL = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	h = Fn3612(m, O, bK, bL)
	a = m.M
	if B == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if h != 0 {
		goto ax
	}
	e = c
	f = 0
	g = 139
	goto a
p:
	e = 0
	f = aM
	g = 137
	goto a
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto ay
	}
	db = m.G8
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bg, dc)
	a = m.M
	if dd == 0 {
		aM = ab
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bh = Fn3618(m, ar)
	a = m.M
	if bh == 0 {
		aM = ab
		goto p
	}
	l = bh
	goto G
aq:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bm = b + 64
	A = at
	H = as
	bn = 2
	goto ar
s:
	T = c
	U = v
	V = 140
	W = d
	goto m
e:
	ct = m.G34
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		q = c
		r = y
		s = ct
		goto d
	}
	cv = m.G34
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	q = c
	r = y
	s = cv
	goto d
q:
	bx = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[278])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[283])))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ax, dn)
	a = m.M
	if K == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by < 1073741824 {
		goto aC
	}
	if c == K {
		goto f
	}
	y = 0
	goto e
L:
	if 1073741823 < aw {
		goto M
	}
	bw = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if c == J {
		goto f
	}
	goto q
as:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto N
	}
	di = m.G8
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bv, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	e = c
	f = u
	g = 138
	goto a
at:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	J = I
	aw = bu
	goto L
N:
	av = Fn3618(m, au)
	a = m.M
	if av != 0 {
		goto aE
	}
	e = c
	f = u
	g = 138
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aE:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	J = av
	aw = dl
	goto L
M:
	if c == J {
		goto f
	}
	goto q
O:
	if 1073741823 < az {
		goto P
	}
	bB = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto f
	}
	y = 0
	goto e
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto Q
	}
	do = m.G8
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bA, dp)
	a = m.M
	if dq != 0 {
		goto aF
	}
	e = c
	f = u
	g = 138
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	L = K
	az = bz
	goto O
Q:
	ay = Fn3618(m, ax)
	a = m.M
	if ay != 0 {
		goto aG
	}
	e = c
	f = u
	g = 138
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aG:
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	L = ay
	az = dr
	goto O
P:
	if c == L {
		goto f
	}
	y = 0
	goto e
au:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto R
	}
	du = m.G8
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw != 0 {
		goto aH
	}
	e = c
	f = u
	g = 139
	goto a
R:
	bF = Fn3618(m, aA)
	a = m.M
	if bF != 0 {
		n = bF
		goto I
	}
	e = c
	f = u
	g = 139
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
av:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	B = aC
	bK = b + 64
	O = aB
	bL = 2
	goto aw
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dz = m.G22
	if bQ == dz {
		goto aK
	}
	dA = m.G16
	if bQ != dA {
		goto aL
	}
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bR <= 1073741823 {
		goto aM
	}
	ag = 0
	d = h
	P = 0
t:
	x = ag
	o = 0
aN:
	if P != 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G22
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != dE {
		goto aP
	}
	if bX <= x {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dF+x<<2)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bY < 1073741824 {
		b0 = bY
		aH = aF
		goto T
	}
	aI = aF
U:
	b5 = x + 1
	v = aI
aQ:
	if o == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[278])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[279])))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aJ, dK)
	a = m.M
	if Q == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		p = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9 + 1
	p = Q
V:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dP = m.G32
	if dO == dP {
		goto aS
	}
	R = p
	cg = -2147483646
	C = 0
	ch = b + 68
aT:
	dQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn3612(m, R, ch, cg)
	a = m.M
	if C == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto W
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if j == 0 {
		goto s
	}
	dR = m.G33
	if j == dR {
		goto X
	}
	dS = m.G34
	if j == dS {
		goto X
	}
	dT = m.G5
	if j != dT {
		goto aU
	}
X:
	dU = m.G33
	cn = base.B2i32(j == dU)
aV:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if cn == 0 {
		x = b5
		o = v
		goto aN
	}
	dV = m.G33
	cq = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < cq {
		goto aW
	}
	dW = m.G33
	*(*int32)(unsafe.Add(a, uint32(dW))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = m.G33
	if cr <= 1073741823 {
		goto aX
	}
	q = c
	r = v
	s = dX
	goto d
Z:
	if 1073741823 < aE {
		ag = ad
		d = ae
		P = af
		goto t
	}
	bW = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		ag = ad
		d = ae
		P = af
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ag = ad
	d = ae
	P = af
	goto t
aL:
	bU = 139
	aD = 0
	ac = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ac == aD {
		cw = c
		cx = aD
		cy = h
		cz = bU
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+112))
	if bV == 0 {
		ah = c
		ai = aD
		S = h
		aj = bU
		ak = ac
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = dC
	ad = -1
	ae = ac
	af = bV
	goto Z
aM:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	bT = 0
	aE = bS
	ad = bT
	ae = h
	af = bT
	goto Z
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		y = o
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = o
	goto e
aO:
	b1 = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b1 != 0 {
		b5 = x
		v = b1
		goto aQ
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto h
	}
	dG = m.G37
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = Fn3639(m, b2, dH)
	a = m.M
	if dI != 0 {
		goto aY
	}
	T = c
	U = o
	V = 139
	W = d
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0 + 1
	aI = aH
	goto U
aP:
	if bX <= x {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bZ {
		aI = aG
		goto U
	}
	b0 = bZ
	aH = aG
	goto T
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aZ
	}
	dL = m.G8
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cb = Fn3618(m, aJ)
	a = m.M
	if cb == 0 {
		goto s
	}
	p = cb
	goto V
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cc + 1
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	R = aK
	cg = 3
	C = aL
	ch = b + 64
	goto aT
aU:
	cm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto aV
	}
	ah = c
	ai = v
	S = j
	aj = 140
	ak = d
	goto n
aX:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	dY = m.G33
	if cs != 0 {
		q = c
		r = v
		s = dY
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dZ = m.G33
	q = c
	r = v
	s = dZ
	goto d
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, aA, cF, ai, aB, cG, cH, o, aC, aD, aj, aE, V, aF, i int32
	var cI, cJ, d, aG, aH, aI, ak, cK, cL, cM, cN, aJ, cO, al, cP, H int32
	var aK, aL, cQ, cR, cS, aM, am, W, cT, cU, cV, p, cW, cX, X, an int32
	var aN, aO, aP, aQ, I, aR, F, aS, aT, c, aU, aV, aW, aX, aY, ao int32
	var aZ, a0, a1, cY, ap, cZ, J, a2, a3, c0, c1, c2, a4, aq, q, c3 int32
	var c4, Y, ar, a5, a6, a7, a8, a9, K, G, ba, bb, r, bc, bd, be int32
	var bf, Z, bg, bh, c5, c6, bi, c7, c8, c9, e, bj, bk, bl, da, bm int32
	var db, dc, dd, bn, de, df, bo, dg, bp, bq, br, bs, y, bt, bu, dh int32
	var di, as, at, bv, bw, dj, aa, ab, L, au, av, aw, z, bx, by, bz int32
	var bA, ac, f, g, dk, ax, bB, bC, bD, ay, bE, bF, dl, bG, bH, dm int32
	var bI, dn, bJ, do, dp, h, bK, bL, bM, dq, dr, A, bN, az, bO, bP int32
	var bQ, bR, ds, bS, dt, bT, du, dv, bU, bV, bW, dw, bX, dx, bY, dy int32
	var dz, s, dA, bZ, dB, b0, dC, dD, b1, b2, b3, dE, b4, dF, b5, dG int32
	var dH, t, dI, b6, dJ, b7, dK, dL, b8, b9, ca, cb, B, C, D, E int32
	var cc, cd, N, O, P, j, k, l, n, ad, ce, cf, u, v, w, x int32
	var ae, cg, ch, ci, Q, R, S, T, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, af, ct, cu, ag, cv, cw, cx, cy, dM, dN, dO, dP, dQ, cz int32
	var cA, ah, cB, cC, cD, U int32
	var dR int64
	_, _, _, _ = cN, cV, dd, dQ
	cE = m.G0
	b = cE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	dR = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	if l3 == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	aB = 0
	cG = m.G1
	cH = Fn3867(m, l3, l1+l2<<2, b+72, b+88, aB, ai, cG+42169)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH < aB {
		goto R
	}
	if o != 0 {
		goto S
	}
	cx = b + 72
T:
	cy = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(cx)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy + 42169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = m.G26
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cy+88246, b+48)
	a = m.M
R:
	if o == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cD = m.G1
	Fn3770(m, cD+42150, 384, cD+3699)
	a = m.M
	U = 0
e:
	m.G0 = b + 112
	return U
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if d == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if T == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	if Q == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		U = R
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		U = R
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		U = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = R
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	ci = m.G1
	Fn3770(m, ci+42150, v, ci+3699)
	a = m.M
	Q = u
	R = 0
	S = w
	T = x
	goto w
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	u = j
	v = k
	w = l
	x = n
	goto a
d:
	j = 0
	k = N
	l = O
	n = P
	goto c
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[286])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[287])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ap, cZ)
	a = m.M
	if J == a0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	q = J
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c4 = m.G32
	if c3 == c4 {
		goto Y
	}
	a9 = b + 76
	K = q
	G = 0
	ba = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bb = 0
	r = Fn3766(m, K, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if G == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	bg = 388
	if r == Z {
		N = bg
		O = c
		P = Z
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = m.G23
	c6 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[288])))
	if bh == c5 {
		goto aa
	}
	c7 = m.G18
	if bh != c7 {
		goto ab
	}
aa:
	c8 = Fn3883(m, r, bi)
	a = m.M
	e = c8
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		N = bg
		O = c
		P = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	da = m.G5
	if e != da {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 19215
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bm+98657, b+64)
	a = m.M
	aw = bl
A:
	u = aw
	v = 388
	w = c
	x = 0
	goto a
p:
	aZ = 0
	u = ao
	v = 387
	w = aZ
	x = aZ
	goto a
B:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G32
	if cW == cX {
		goto ae
	}
	I = p
	aR = b + 76
	F = 0
	aS = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aT = 0
	c = Fn3766(m, I, aR, aS, aT)
	a = m.M
	if F == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if c != 0 {
		goto U
	}
	ao = aY
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W + 42169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W + 26280
	cT = m.G26
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, W+98397, b+16)
	a = m.M
	goto b
ag:
	aJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[286])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[289])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if H == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	p = H
	goto B
u:
	if l2 != 0 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 42169
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G26
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ak+88246, b)
	a = m.M
	goto b
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		cx = b + 72 | 4
		goto T
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aE {
		i = aj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		i = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
	i = V
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aI = 0
	N = 386
	O = aI
	P = aI
	goto d
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto F
	}
	cQ = m.G8
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aL, cR)
	a = m.M
	if cS != 0 {
		goto aj
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ao = aM
	goto p
F:
	am = Fn3773(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		p = am
		goto B
	}
	ao = 0
	goto p
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ae:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	I = X
	aR = b + 72
	F = an
	aS = 2
	goto af
V:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto H
	}
	c0 = m.G8
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a3, c1)
	a = m.M
	if c2 != 0 {
		goto am
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	N = 388
	O = c
	P = a4
	goto d
H:
	aq = Fn3773(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		q = aq
		goto X
	}
	N = 388
	O = c
	P = 0
	goto d
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	a9 = b + 72
	K = Y
	G = ar
	ba = 2
	goto Z
ab:
	c9 = m.Env.PyObject_GetItem(m, r, bi)
	a = m.M
	e = c9
	goto ac
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	f = ac
	g = ac
ap:
	dk = Fn3894(m, z, bx, b+104, b+108, b+100, by)
	a = m.M
	switch dk + 1 {
	case 0:
		B = f
		C = 388
		D = g
		E = z
		goto f
	case 1:
		goto aq
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == bD {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = m.Env.PyObject_SetAttr(m, c, ax, ay)
	a = m.M
	if dl != -1 {
		f = ay
		g = ax
		goto ap
	}
	B = ay
	C = 389
	D = ax
	E = z
f:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = B
	k = C
	l = c
	n = D
	goto c
L:
	z = y
	bx = 0
	by = bs
	goto J
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G23
	df = m.G1
	if bn == de {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[292])))
	dg = m.G18
	if bn != dg {
		goto as
	}
ar:
	bp = m.Env.PyDict_Size(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto at
	}
	L = e
	au = bp
	av = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		z = L
		bx = au
		by = av
		goto J
	}
	aw = 0
	goto A
as:
	if bo == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto av
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	aw = bt
	goto A
at:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + br
	L = e
	au = bp
	av = br
	goto M
g:
	L = aa
	au = ab
	av = 0
	goto M
au:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aa = dj
	ab = 0
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = m.G16
	if bu == dh {
		goto L
	}
	di = m.G22
	if bu == di {
		goto L
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		aa = as
		ab = at
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		aa = as
		ab = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = as
	ab = at
	goto g
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	dm = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[293])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bJ == 0 {
		goto aw
	}
	do = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	h = do
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bK = 390
	if h == 0 {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
ay:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	A = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
t:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if A == bR {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	ds = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[293])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if bT == 0 {
		goto aA
	}
	du = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, A)
	a = m.M
	bU = du
aB:
	if 0 <= bU {
		goto aC
	}
	B = f
	C = 390
	D = g
	E = A
	goto f
aw:
	dp = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	h = dp
	goto ax
az:
	az = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bP = az
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
aD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO
	goto aE
aA:
	dv = m.Env.PyObject_SetAttr(m, c, bS, A)
	a = m.M
	bU = dv
	goto aB
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	dw = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[294])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bY == 0 {
		goto aF
	}
	dy = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	s = dy
aG:
	if s != 0 {
		goto aH
	}
	j = f
	k = 391
	l = c
	n = g
	goto c
aF:
	dz = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	s = dz
	goto aG
aH:
	dA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[294])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if b0 == 0 {
		goto aI
	}
	dC = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, s)
	a = m.M
	b1 = dC
aJ:
	if 0 <= b1 {
		goto aK
	}
	B = f
	C = 391
	D = g
	E = s
	goto f
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bZ, s)
	a = m.M
	b1 = dD
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	dE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[295])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if b5 == 0 {
		goto aL
	}
	dG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = dG
aM:
	if t != 0 {
		goto aN
	}
	j = f
	k = 392
	l = c
	n = g
	goto c
aL:
	dH = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = dH
	goto aM
aN:
	dI = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[295])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if b7 == 0 {
		goto aO
	}
	dK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, t)
	a = m.M
	b8 = dK
aP:
	if 0 <= b8 {
		goto aQ
	}
	B = f
	C = 392
	D = g
	E = t
	goto f
aO:
	dL = m.Env.PyObject_SetAttr(m, c, b6, t)
	a = m.M
	b8 = dL
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aR:
	Q = f
	R = c
	S = c
	T = g
	goto w
}
func Fn5314(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, e, cx, aH, cy, cz, cA, aI, aJ, N, ac, aK, aL, aM, aN, aO int32
	var aP, ad, cB, cC, cD, cE, ae, aQ, af, aR, cF, aS, ag, cG, aT, cH int32
	var aU, aV, aW, aX, ah, aY, aZ, ai, a0, cI, a1, cJ, O, aj, a2, cK int32
	var a3, a4, a5, a6, cL, a7, g, h, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, ak, do int32
	var dp, dq, dr, al, ds, dt, a8, du, dv, a9, dw, P, l, ba, dx, bb int32
	var bc, bd, be, B, bf, bg, Q, dy, bh, R, bi, bj, p, C, bk, bl int32
	var bm, bn, am, bo, dz, an, ao, v, bp, dA, dB, dC, bq, br, D, E int32
	var dD, dE, j, dF, bs, dG, bt, dH, dI, w, S, bu, dJ, dK, x, bv int32
	var bw, bx, dL, dM, dN, by, bz, y, bA, dO, dP, dQ, bB, bC, bD, F int32
	var G, bE, bF, bG, c, b, dR, dS, dT, dU, dV, H, I, dW, T, bH int32
	var dX, U, ap, J, aq, ar, as, dY, dZ, d0, d1, d2, bI, bJ, at, bK int32
	var d3, V, bL, k, au, q, bM, i, bN, bO, av, bP, bQ, bR, bS, bT int32
	var bU, d4, d5, bV, bW, bX, z, d, A, W, bY, bZ, b0, b1, b2, b3 int32
	var d6, r, X, b4, b5, d7, n, b6, d8, Y, aw, K, ax, ay, az, d9 int32
	var b7, b8, L, aA, ea, aB, b9, ca, cb, s, eb, ec, cc, aC, aD, ed int32
	var o, Z, aE, aa, cd, ce, aF, t, cf, cg, ch, ci, cj, ee, ef, ck int32
	var eg, cl, cm, f, eh, ei, cn, u, ej, co, cp, cq, cr, cs, ek, ab int32
	var el, ct, cu, em, en, cv, aG int32
	var eo, ep, eq, er, es int64
	_, _, _ = cF, d5, ej
	cw = m.G0
	e = cw - 240
	m.G0 = e
	cx = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[296])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
o:
	m.G0 = e + 240
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[296]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[297]))) = N
	ac = 0
	if N != 0 {
		goto H
	}
	c = ac
	b = 1
a:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[296])))
	if dS == 0 {
		goto I
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[297])))
	if c^1|base.B2i32(dU == 0) != 0 {
		goto c
	}
	dV = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[298])))
	if I == 0 {
		goto f
	}
	dW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[299])))
	if T < 1 {
		goto p
	}
	bH = T + -1
	dX = *(*int32)(unsafe.Add(a, uint32(I+bH<<3)+4))
	if dX < b {
		goto f
	}
	if T == 1 {
		goto p
	}
	U = 0
	ap = bH
J:
	J = int32(uint32(ap-U)>>1) + U
	aq = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aq {
		ar = U
		as = J
		goto K
	}
	if b <= aq {
		at = J
		goto L
	}
	ar = J + 1
	as = ap
K:
	if ar < as {
		U = ar
		ap = as
		goto J
	}
	bI = J
	bJ = aq
M:
	at = bI + base.B2i32(bJ < b)
L:
	if T <= at {
		goto f
	}
	bK = I + at<<3
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if d3 != b {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		f = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bL + 1
	f = V
b:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[297])))
	cn = 0
	u = m.Env.PyFrame_New(m, H, f, ei, cn)
	a = m.M
	if u == cn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ej = m.Env.PyTraceBack_Here(m, u)
	a = m.M
N:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if u == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto c
	}
	cs = u
O:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
c:
	ek = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[296])))
	if ab == 0 {
		goto d
	}
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[296]))) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
d:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[296])))
	if en != 0 {
		goto P
	}
	cv = -1
Q:
	aG = cv
	goto o
F:
	cy = m.G1
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+94957)
	a = m.M
	aG = -1
	goto o
H:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
R:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[300]))) = aM
	if aM == 0 {
		c = ac
		b = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[301]))) = aO
	if aO == 0 {
		c = ac
		b = 1
		goto a
	}
	aP = 0
	ad = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[296])))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	cD = m.Env.PyObject_SetAttrString(m, cB, ad+79331, cC)
	a = m.M
	if !(aP <= cD) {
		c = aP
		b = 1
		goto a
	}
	cE = m.G7
	ae = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ae&-65536 == 51314688 {
		goto S
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(e+aQ))) = int32(uint32(ae) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ae)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 39397
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af + 50919
	aR = e + 32
	cF = m.Env.PyOS_snprintf(m, aR, int32(200), af+70480, e)
	a = m.M
	aS = 1
	ag = 0
	cG = m.Env.PyErr_WarnEx(m, ag, aR, aS)
	a = m.M
	if cG < ag {
		c = ag
		b = aS
		goto a
	}
S:
	aT = 0
	cH = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[302]))) = aU
	if aU == 0 {
		c = aT
		b = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+99017, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[303]))) = aX
	if aX == 0 {
		c = aV
		b = 1
		goto a
	}
	ah = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+99017, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[304]))) = aZ
	if aZ == ah {
		c = ah
		b = 1
		goto a
	}
	ai = 0
	a0 = 1
	cI = m.G1
	a1 = m.Env.PyUnicode_DecodeUTF8(m, cI+319808, a0, ai)
	a = m.M
	if a1 == ai {
		goto g
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[305]))) = a1
	O = 28
	aj = a0
T:
	a2 = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a2+319760+O+-24))))
	a3 = cK & 31
	a4 = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, a2+319808+aj, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	if a5 == a4 {
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a6 == 0 {
		goto g
	}
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL+921780+O))) = a6
	a7 = O + 4
	if a7 != 72 {
		O = a7
		aj = aj + a3
		goto T
	}
	g = 0
	h = 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[305])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[306])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[307])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[308])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[309])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[310])))
	c3 = m.Env.PyObject_Hash(m, c2)
	a = m.M
	if c3 == -1 {
		c = g
		b = h
		goto a
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[311])))
	c6 = m.Env.PyObject_Hash(m, c5)
	a = m.M
	if c6 == -1 {
		c = g
		b = h
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[312])))
	c9 = m.Env.PyObject_Hash(m, c8)
	a = m.M
	if c9 == -1 {
		c = g
		b = h
		goto a
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[313])))
	dc = m.Env.PyObject_Hash(m, db)
	a = m.M
	if dc == -1 {
		c = g
		b = h
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[314])))
	df = m.Env.PyObject_Hash(m, de)
	a = m.M
	if df == -1 {
		c = g
		b = h
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[315])))
	di = m.Env.PyObject_Hash(m, dh)
	a = m.M
	if di == -1 {
		c = g
		b = h
		goto a
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[316])))
	dl = m.Env.PyObject_Hash(m, dk)
	a = m.M
	if dl == -1 {
		c = g
		b = h
		goto a
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[317])))
	if dn == 0 {
		goto U
	}
	ak = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[296])))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[306])))
	dr = m.Env.PyObject_SetAttr(m, do, dp, dq)
	a = m.M
	if dr < 0 {
		goto e
	}
U:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto e
	}
	ds = m.G1
	dt = m.Env.PyDict_GetItemString(m, al, ds+39397)
	a = m.M
	if dt != 0 {
		goto V
	}
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[296])))
	dv = m.Env.PyDict_SetItemString(m, al, a8+39397, du)
	a = m.M
	if dv < 0 {
		goto e
	}
V:
	a9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[297])))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[315])))
	l = m.Env.PyImport_GetModule(m, P)
	a = m.M
	if l != 0 {
		goto W
	}
	ba = 0
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto X
	}
	bb = ba
Y:
	p = ba
	C = bb
h:
	bk = 1
	if C == bk {
		ao = p
		goto r
	}
	if C != -1 {
		goto Z
	}
	c = 1
	b = bk
	goto a
e:
	bG = 1
	c = bG
	b = bG
	goto a
i:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if bE <= 1073741823 {
		goto aa
	}
	c = 1
	b = F
	goto a
g:
	c = ai
	b = 1
	goto a
s:
	bp = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[297])))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[315])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, v)
	a = m.M
	if 0 <= dC {
		goto ab
	}
	F = 1
	G = v
	goto i
r:
	if ao == 0 {
		goto e
	}
	v = ao
	goto s
Z:
	am = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if p != 0 {
		an = p
		goto t
	}
	if am == 0 {
		an = p
		goto t
	}
	bo = 0
	dz = m.Env.PyImport_ImportModuleLevelObject(m, P, dw, am, bo, bo)
	a = m.M
	an = dz
t:
	Fn5313(m, am)
	a = m.M
	ao = an
	goto r
u:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		c = 1
		b = bc
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = 1
	if bm != 0 {
		c = bn
		b = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
W:
	bc = 1
	bd = m.Env.PyUnicode_FindChar(m, P, int32(46), int32(0), int32(2147483647), bc)
	a = m.M
	switch bd + 2 {
	case 0:
		goto u
	case 1:
		v = l
		goto s
	default:
	}
	be = 0
	B = m.Env.PyUnicode_Substring(m, P, be, bd)
	a = m.M
	if B == be {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = m.Env.PyImport_GetModule(m, B)
	a = m.M
	if Q != 0 {
		R = 1
		goto ac
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		goto ad
	}
	bh = 0
ae:
	R = bh
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		p = Q
		C = R
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		p = Q
		C = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = Q
	C = R
	goto h
X:
	bb = -1
	goto Y
ad:
	bh = -1
	goto ae
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	D = 1
	E = 3
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[315])))
	j = Fn5315(m, dE)
	a = m.M
	if j == 0 {
		c = D
		b = E
		goto a
	}
	dF = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[313])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bt == 0 {
		goto af
	}
	dH = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, bs)
	a = m.M
	w = dH
ag:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ah
	}
	if 1073741823 < S {
		goto x
	}
	bu = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dK
	x = Fn5316(m, w, e+36)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if x == 0 {
		c = D
		b = E
		goto a
	}
	bx = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[297])))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[314])))
	dN = m.Env.PyDict_SetItem(m, dL, dM, x)
	a = m.M
	if 0 <= dN {
		goto ai
	}
	F = 3
	G = x
	goto i
af:
	dI = m.Env.PyObject_GetAttr(m, j, bs)
	a = m.M
	w = dI
	goto ag
ah:
	if 1073741823 < S {
		c = D
		b = E
		goto a
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		c = D
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = D
	b = E
	goto a
ai:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[297])))
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[310])))
	dQ = m.Env.PyDict_SetItem(m, dO, dP, y)
	a = m.M
	if !(0 <= dQ) {
		F = 1
		G = y
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
aa:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		c = 1
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = 1
	b = F
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(H)+88))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = au
	if k == au {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bM + 1
ak:
	i = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if i == 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
A:
	bO = m.G1
	av = m.Env.PyCode_NewEmpty(m, bO+2437, bO+39392, b)
	a = m.M
	if av != 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		cs = i
		goto O
	}
	goto c
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bI = 0
	bJ = d2
	goto M
I:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY != 0 {
		goto d
	}
	dZ = m.G1
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+39392)
	a = m.M
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = k
	if W == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	d6 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[298])))
	if r != 0 {
		goto am
	}
	X = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if X == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[298]))) = X
	*(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[299]))) = 274877906945
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	f = d
	goto b
aj:
	bV = 0
	bW = m.G1
	bX = m.Env.PyCode_NewEmpty(m, bW+2437, bW+39392, b)
	a = m.M
	if bX == bV {
		goto c
	}
	z = bV
	d = bX
	A = au
	goto j
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if d4 == i {
		z = i
		d = av
		A = q
		goto j
	}
	d5 = m.Env.PyException_SetTraceback(m, k, i)
	a = m.M
	z = i
	d = av
	A = q
	goto j
am:
	d7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[299])))
	if n < 1 {
		goto D
	}
	b6 = n + -1
	d8 = *(*int32)(unsafe.Add(a, uint32(r+b6<<3)+4))
	if d8 < b {
		s = n
		goto n
	}
	if n == 1 {
		goto D
	}
	Y = 0
	aw = b6
an:
	K = int32(uint32(aw-Y)>>1) + Y
	ax = *(*int32)(unsafe.Add(a, uint32(r+K<<3)+4))
	if b < ax {
		ay = Y
		az = K
		goto ao
	}
	if b <= ax {
		L = K
		goto ap
	}
	ay = K + 1
	az = aw
ao:
	if ay < az {
		Y = ay
		aw = az
		goto an
	}
	b7 = K
	b8 = ax
aq:
	L = b7 + base.B2i32(b8 < b)
ap:
	if n <= L {
		s = L
		goto n
	}
	aA = r + L<<3
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if ea != b {
		s = L
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		f = d
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cb
	if cb != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = d
	goto b
n:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[318])))
	if n != ec {
		o = n
		Z = r
		goto as
	}
	cc = n + 64
	aC = m.Env.PyMem_Realloc(m, r, cc<<3)
	a = m.M
	if aC == 0 {
		f = d
		goto b
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[318]))) = cc
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[298]))) = aC
	ed = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[299])))
	o = ed
	Z = aC
as:
	if o <= s {
		ck = o
		goto at
	}
	aE = (o - s) & 3
	if aE == 0 {
		aF = o
		goto au
	}
	aa = o<<3 + Z + -8
	cd = aE
av:
	eo = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = eo
	ce = cd + -1
	if ce != 0 {
		aa = aa + -8
		cd = ce
		goto av
	}
	aF = o - aE
au:
	if 4294967292 < uint32(s-o) {
		goto aw
	}
	t = aF<<3 + Z + -32
	cf = aF
ax:
	cg = t + 24
	ep = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ep
	ch = t + 16
	eq = *(*int64)(unsafe.Add(a, uint32(ch)))
	ci = t + 8
	er = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = er
	*(*int64)(unsafe.Add(a, uint32(cg))) = eq
	es = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = es
	cj = cf + -4
	if s < cj {
		t = t + -32
		cf = cj
		goto ax
	}
aw:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[299])))
	ck = ef
at:
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[299]))) = ck + 1
	cl = Z + s<<3
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = b
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	f = d
	goto b
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b7 = 0
	b8 = d9
	goto aq
P:
	cv = 0
	goto Q
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, r, cG, aC, an, ao, aD, ap, aE, aq, aF, ar, cH, cI, aG int32
	var cJ, aH, cK, aI, y, aJ, z, aK, A, aL, cL, aM, cM, aN, B, aO int32
	var cN, aP, cO, aQ, C, aR, cP, D, aS, E, aT, cQ, aU, cR, aV, F int32
	var cS, as, cT, G, aW, at, au, aX, av, aY, cU, aZ, cV, a0, a1, H int32
	var a2, cW, I, cX, a3, cY, cZ, c0, J, a4, c1, a5, c2, K, s, c3 int32
	var a6, a7, c4, c5, c6, d, L, N, O, P, Q, c7, i, a8, a9, c8 int32
	var aw, c9, t, ba, bb, da, db, dc, bc, k, bd, be, R, ax, dd, de int32
	var df, bf, bg, dg, dh, c, bh, bi, S, bj, di, j, bk, dj, dk, T int32
	var bl, bm, bn, bo, bp, bq, br, bs, dl, bt, dm, ay, dn, u, bu, bv int32
	var do, dp, dq, dr, ds, bw, bx, az, by, bz, bA, bB, e, dt, bC, du int32
	var bD, dv, dw, l, dx, dy, aA, aB, bE, bF, bG, bH, bI, n, v, bJ int32
	var bK, U, bL, bM, bN, bO, bP, bQ, dz, dA, bR, dB, bS, dC, f, dD int32
	var bT, dE, bU, dF, dG, bV, bW, bX, bY, bZ, dH, b0, dI, b1, b2, b3 int32
	var g, h, o, p, b4, w, q, b5, b6, V, b7, b8, W, b9, ca, X int32
	var cb, cc, Y, cd, ce, Z, cf, cg, aa, ch, ci, ab, cj, ck, ac, cl int32
	var cm, cn, ad, dJ, dK, dL, ae, co, cp, af, cq, cr, ag, cs, ct, ah int32
	var cu, cv, ai, cw, cx, aj, cy, cz, ak, cA, cB, al, cC, cD, cE, x int32
	var am, dM, dN, dO, dP int64
	_, _, _ = c3, c6, dL
	cF = m.G0
	b = cF - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	r = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dM = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 26280
	c3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a6 = s + 7019
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 2 {
		goto X
	}
	a7 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, s+98397, b)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if af == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cE = m.G1
	Fn9099(m, cE+76311, 1521, cE+1117)
	a = m.M
	x = 0
d:
	m.G0 = b + 144
	return x
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < co {
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 26280
	dJ = m.G26
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ad+98397, b+32)
	a = m.M
	goto g
e:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
Z:
	a9 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[325])))
	aw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[326])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aw, c9)
	a = m.M
	if t == 0 {
		goto aa
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		k = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ba + 1
	k = t
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bd = b + 68
	be = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[327])))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[328])))
	if ax != dd {
		goto ab
	}
	bf = 24
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(R+bf)))
	if bg == 0 {
		goto C
	}
	dg = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, bd, -2147483646, 0)
	a = m.M
	c = dg
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	S = 1525
	if c == 0 {
		g = d
		h = S
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	di = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[329])))
	if j == 0 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
ag:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[330])))
	T = m.Env.PyObject_VectorcallMethod(m, dk, b+64, int32(-2147483643), j)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if T == 0 {
		g = d
		h = S
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	dl = m.G5
	if d != dl {
		f = d
		goto f
	}
	bt = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[325])))
	ay = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[331])))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ay, dn)
	a = m.M
	if u == 0 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		e = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
	e = u
I:
	dt = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[332])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bD == 0 {
		goto ai
	}
	dv = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, i, bC)
	a = m.M
	l = dv
aj:
	if l == 0 {
		goto ak
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = m.G32
	if dx == dy {
		goto al
	}
	bI = b + 68
	n = 0
	v = e
	bJ = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bK = 0
	U = Fn9083(m, v, bI, bJ, bK)
	a = m.M
	if n == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	dz = m.G5
	if U != 0 {
		goto an
	}
	o = dz
	p = 1530
b:
	b4 = m.G1
	Fn9099(m, b4+76311, p, b4+1117)
	a = m.M
	w = o
	q = 0
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ac == 0 {
		x = q
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		x = q
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		x = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	x = q
	goto d
w:
	switch l2 + -2 {
	case 0:
		at = 0
		goto N
	case 1:
		goto ao
	default:
		goto U
	}
x:
	ar = 0
	cH = m.G1
	cI = Fn9199(m, l3, l1+l2<<2, b+64, ar, b+112, l2, an, cH+77850, ar)
	a = m.M
	if cI < ar {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		y = aG
		goto ap
	}
	cJ = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aH {
		goto aq
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aH + 1
aq:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	y = aI
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		A = aJ
		goto ar
	}
	z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL != 0 {
		B = aL
		goto at
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto au
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
au:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	B = aN
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO != 0 {
		C = aO
		goto av
	}
	cN = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aP {
		goto aw
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aP + 1
aw:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	C = aQ
av:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		E = aR
		goto ax
	}
	cP = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[324])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aT != 0 {
		F = aT
		goto az
	}
	cQ = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aU {
		goto aA
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aU + 1
aA:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	F = aV
az:
	if 1 < uint32(l2) {
		d = C
		L = y
		N = A
		O = E
		P = B
		Q = F
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cS == 0 {
		cn = l2
		goto A
	}
	as = l2 + 1
	if as == 2 {
		d = C
		L = y
		N = A
		O = E
		P = B
		Q = F
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+112+as<<2)))
	if cT == 0 {
		cn = as
		goto A
	}
	d = C
	L = y
	N = A
	O = E
	P = B
	Q = F
	goto e
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	goto y
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	goto z
N:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	if at != 0 {
		a1 = at
		goto aG
	}
	cU = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aZ {
		goto aH
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aZ + 1
aH:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = a0
aG:
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	cW = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(cW)))
	if I < 1073741824 {
		goto aJ
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
O:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[324])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	c1 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < a5 {
		goto aL
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = a5 + 1
aL:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	d = K
	L = a1
	N = H
	O = J
	P = K
	Q = K
	goto e
ao:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	at = G
	goto N
aJ:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	if I == 1073741823 {
		goto O
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = I + 2
	goto O
V:
	a6 = s + 7679
	goto W
X:
	a7 = 2
	goto Y
a:
	o = g
	p = h
	goto b
P:
	g = d
	h = 1525
	goto a
aa:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aN
	}
	da = m.G8
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bb, db)
	a = m.M
	if dc == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bc = Fn9102(m, aw)
	a = m.M
	if bc == 0 {
		goto P
	}
	k = bc
	goto B
C:
	dh = m.Env.PyObject_VectorcallDict(m, R, bd, int32(-2147483646), int32(0))
	a = m.M
	c = dh
	goto ad
ab:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if de&8 == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bf = df
	goto ac
Q:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	g = d
	h = b3
	goto a
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = m.G5
	if bZ <= 1073741823 {
		goto aO
	}
	o = dH
	p = 1530
	goto b
f:
	dD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[333])))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bU == 0 {
		goto aP
	}
	dF = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, i, bT, f)
	a = m.M
	bV = dF
aQ:
	if 0 <= bV {
		goto aR
	}
	g = f
	h = 1531
	goto a
af:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		g = d
		h = S
		goto a
	}
	az = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		bz = az
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		g = d
		h = S
		goto a
	}
	bz = by
aS:
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	bB = 1525
	if bA == 0 {
		b2 = c
		b3 = bB
		goto Q
	}
	g = d
	h = bB
	goto a
ah:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto R
	}
	do = m.G8
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.G5
	dr = m.Env.PyErr_GivenExceptionMatches(m, bv, dp)
	a = m.M
	if dr != 0 {
		goto aT
	}
	o = dq
	p = 1530
	goto b
R:
	ds = m.G5
	bw = Fn9102(m, ay)
	a = m.M
	if bw != 0 {
		e = bw
		goto I
	}
	o = ds
	p = 1530
	goto b
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ai:
	dw = m.Env.PyObject_GetAttr(m, i, bC)
	a = m.M
	l = dw
	goto aj
al:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bI = b + 64
	n = aB
	v = aA
	bJ = 2
	goto am
an:
	dA = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bR {
		f = U
		goto f
	}
	dB = m.G5
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = bS
	if bS != 0 {
		f = U
		goto f
	}
	dC = m.G5
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	f = U
	goto f
aP:
	dG = m.Env.PyObject_SetAttr(m, i, bT, f)
	a = m.M
	bV = dG
	goto aQ
aR:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if !(bX <= 1073741823) {
		w = f
		q = bW
		goto L
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	w = f
	q = bY
	goto L
aO:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	dI = m.G5
	b1 = 1530
	if b0 != 0 {
		o = dI
		p = b1
		goto b
	}
	b2 = e
	b3 = b1
	goto Q
}
func Fn10082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cH, b, cI, an, ao, aJ, ap, cJ, cK, q, ac, cL, cM, cN, ad int32
	var aK, H, aL, ae, aM, cO, aN, aO, I, cP, af, cQ, cR, cS, aP, aQ int32
	var cT, aR, aS, aT, aU, aV, aW, d, aX, J, cU, cV, cW, cX, aq, cY int32
	var ar, aY, aZ, cZ, as, c0, K, a0, a1, c1, c2, c3, a2, i, at, L int32
	var c4, c5, c6, c7, N, c8, c9, au, av, a3, a4, a5, a6, O, a7, x int32
	var a8, a9, g, ba, bb, bc, bd, be, bf, bg, da, aw, db, P, bh, bi int32
	var dc, dd, de, bj, j, ag, Q, df, dg, dh, di, R, dj, dk, ax, ay int32
	var bk, bl, bm, bn, S, bo, y, bp, bq, c, br, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, az, dl, dm, e, bA, bB, bC, dn, do, dp, dq, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, r, bM, A, bN, aA, dr, ds, f int32
	var bO, bP, bQ, dt, du, dv, dw, bR, bS, s, bT, B, bU, aB, dx, dy int32
	var l, bV, bW, aC, aD, T, ah, h, dz, dA, U, V, bX, bY, aE, aF int32
	var bZ, b0, n, t, ai, aj, b1, W, b2, b3, b4, b5, b6, b7, b8, dB int32
	var dC, X, Y, b9, ca, aG, aH, cb, cc, ak, o, u, al, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, C, D, E, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, v, w, cw, Z, aa, cx, cy, cz, cA, F, G, cB, k int32
	var p, cC, cD, am, cE, cF, ab int32
	var dD, cG int64
	_, _, _ = cN, cP, cS
	aI = 0
	cH = m.G0
	b = cH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	cI = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	if l3 == aI {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 24245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 99017
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+98397, b)
	a = m.M
c:
	aW = m.G1
	Fn9809(m, aW+24188, 583, aW+3661)
	a = m.M
	ab = 0
f:
	m.G0 = b + 64
	return ab
d:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		ab = k
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		ab = k
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		ab = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ab = k
	goto f
e:
	cB = m.G1
	Fn9809(m, cB+24188, F, cB+3661)
	a = m.M
	k = 0
	p = G
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
aa:
	J = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[337])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[338])))
	cW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[339])))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[340])))
	aq = Fn9800(m, J+844852, 0, cU, d, cV, cW, cX)
	a = m.M
	if aq != 0 {
		goto ab
	}
	F = 599
	G = d
	goto e
w:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+152))
	aR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, ae, 0)
	a = m.M
	if aR != 0 {
		d = aR
		goto v
	}
	aS = 583
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		F = aS
		G = aT
		goto e
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	F = aS
	G = aV
	goto e
ac:
	if q == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	aL = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[335])))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[336])))
	if aM < 1 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cO != 16 {
		goto w
	}
	aN = m.G1
	aO = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[336]))) = aO
	I = *(*int32)(unsafe.Add(a, uint32(aN+977540+aO<<2)+3832))
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(I))) = cG
	cP = m.Env.PyObject_Init(m, I, ae)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	d = I
	goto v
s:
	if l2 != 1 {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	H = ad
	goto h
t:
	ap = 0
	cJ = m.G1
	cK = Fn9997(m, l3, l1+l2<<2, b+56, ap, b+52, l2, an, cJ+24245, ap)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cK < ap {
		goto ac
	}
	if l2 != 0 {
		H = q
		goto h
	}
	if q != 0 {
		H = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 24245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 99017
	cL = m.G26
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ac+98397, b+32)
	a = m.M
	goto c
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto t
ab:
	cY = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = ar
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[339])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[342])))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, as, c0)
	a = m.M
	if K == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
x:
	at = 0
	L = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[343])))
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[338])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[339])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[344])))
	N = Fn9800(m, L+844868, at, c4, d, c5, c6, c7)
	a = m.M
	if N == at {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G32
	if c8 == c9 {
		goto ai
	}
	O = i
	a7 = b + 60
	x = at
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	a9 = 0
	g = Fn9801(m, O, a7, a8, a9)
	a = m.M
	if x == a9 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if g != 0 {
		goto ak
	}
	F = 606
	G = d
	goto e
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	c1 = m.G8
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 != 0 {
		goto al
	}
	F = 606
	G = d
	goto e
A:
	a2 = Fn9816(m, as)
	a = m.M
	if a2 != 0 {
		i = a2
		goto x
	}
	F = 606
	G = d
	goto e
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
B:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aa == 0 {
		k = Z
		p = d
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		k = Z
		p = d
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		k = Z
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = Z
	p = d
	goto d
b:
	cw = m.G1
	Fn9809(m, cw+24188, w, cw+3661)
	a = m.M
	Z = 0
	aa = v
	goto B
g:
	v = 0
	w = 614
	goto b
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	v = cu
	w = cv
	goto b
j:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if C == 0 {
		v = c
		w = D
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		v = c
		w = D
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		v = c
		w = D
		goto b
	}
	ct = C
	cu = c
	cv = D
	goto D
F:
	C = cl
	D = cm
	E = g
	goto j
a:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G32
	if dz == dA {
		goto am
	}
	n = 0
	t = g
	ai = b + 60
	aj = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	b1 = 0
	W = Fn9801(m, t, ai, aj, b1)
	a = m.M
	if n == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if W != 0 {
		goto an
	}
	b8 = 0
	C = b8
	D = 619
	E = b8
	goto j
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = ah
	goto a
ao:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		h = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = l
		goto a
	}
	ah = l
	goto n
ap:
	if 1073741823 < s {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	if s == 1073741823 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		ah = f
		goto n
	}
	h = f
	goto a
o:
	C = aC
	D = aD
	E = g
	goto j
I:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if bL != 0 {
		goto aq
	}
	if 1073741823 < r {
		goto J
	}
	bM = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	f = m.Env.PyObject_VectorcallMethod(m, ds, b+56, int32(-2147483647), aA)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bQ = 621
	if f == 0 {
		aC = aA
		aD = bQ
		goto o
	}
	dt = m.G33
	if f == dt {
		goto L
	}
	du = m.G34
	if f == du {
		goto L
	}
	dv = m.G5
	if f != dv {
		goto as
	}
L:
	dw = m.G33
	bS = base.B2i32(f == dw)
at:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS != 0 {
		goto ap
	}
	if 1073741823 < s {
		goto M
	}
	bT = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	l = m.Env.PyObject_VectorcallMethod(m, dy, b+56, int32(-2147483647), aB)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if l != 0 {
		goto ao
	}
	aC = aB
	aD = 622
	goto o
av:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	bJ = 0
	bK = 614
	if bI != 0 {
		v = bJ
		w = bK
		goto b
	}
	ct = j
	cu = bJ
	cv = bK
	goto D
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bG = m.G1
	Fn9809(m, bG+24188, 606, bG+3661)
	a = m.M
	k = 0
	p = d
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	O = au
	a7 = b + 56
	x = av
	a8 = 2
	goto aj
ak:
	bg = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[339])))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[342])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if P == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		j = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bh + 1
	j = P
Q:
	ag = 0
	Q = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[345])))
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[338])))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[339])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[346])))
	R = Fn9800(m, Q+844884, ag, df, ag, dg, dh, di)
	a = m.M
	if R == ag {
		goto av
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G32
	if dj == dk {
		goto az
	}
	S = j
	bo = b + 60
	y = ag
	bp = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bq = 0
	c = Fn9801(m, S, bo, bp, bq)
	a = m.M
	if y == bq {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if c == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by + 1
aC:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+56, int32(-2147483647), az)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bC = 620
	if e == 0 {
		aC = az
		aD = bC
		goto o
	}
	dn = m.G33
	if e == dn {
		goto U
	}
	do = m.G34
	if e == do {
		goto U
	}
	dp = m.G5
	if e != dp {
		goto aE
	}
U:
	dq = m.G33
	bL = base.B2i32(e == dq)
	goto I
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aF
	}
	dc = m.G8
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bi, dd)
	a = m.M
	if de == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bj = Fn9816(m, aw)
	a = m.M
	if bj == 0 {
		goto g
	}
	j = bj
	goto Q
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto V
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	S = ax
	bo = b + 56
	y = ay
	bp = 2
	goto aA
aE:
	bD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bD {
		bL = bD
		goto I
	}
	cl = e
	cm = bC
	goto F
as:
	bR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bR < 0 {
		cl = f
		cm = bQ
		goto F
	}
	bS = bR
	goto at
aq:
	if 1073741823 < r {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto n
	}
	h = e
	goto a
am:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bX + 1
aI:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aJ:
	aE = 2
	aF = b + 56
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		n = V
		t = U
		ai = aF
		aj = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = V
	t = U
	ai = aF
	aj = aE
	goto l
an:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G32
	if dB == dC {
		goto aK
	}
	ak = b + 60
	o = 0
	u = c
	al = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cd = 0
	ce = Fn9801(m, u, ak, al, cd)
	a = m.M
	if o == cd {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ce != 0 {
		Z = ce
		aa = c
		goto B
	}
	v = c
	w = 618
	goto b
aK:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ca + 1
aM:
	aG = 2
	aH = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		ak = aH
		o = Y
		u = X
		al = aG
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aH
	o = Y
	u = X
	al = aG
	goto q
}
func Fn11273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b7, b, b8, aa, ab, av, b9, ca, n, O, cb, cc, cd, P, aw int32
	var g, ax, ay, ce, cf, c, az, aA, Q, cg, ch, ci, aB, aC, aD, cj int32
	var ck, aE, aF, R, aG, cl, ac, S, aH, cm, aI, ad, aJ, aK, v, cn int32
	var co, cp, cq, aL, aM, cr, cs, ct, T, aN, U, aO, ae, aP, aQ, af int32
	var aR, aS, w, x, y, aT, aU, e, aV, aW, cu, cv, V, j, aX, cw int32
	var s, cx, z, cy, cz, aY, aZ, a0, a1, a2, a3, f, d, h, cA, cB int32
	var cC, cD, a4, a5, cE, a6, cF, a7, cG, a8, cH, cI, cJ, cK, cL, cM int32
	var a9, ba, cN, cO, bb, bc, cP, ag, cQ, A, bd, be, cR, cS, cT, bf int32
	var i, cU, ah, cV, bg, cW, cX, cY, cZ, t, bh, c0, c1, ai, aj, bi int32
	var bj, bk, bl, u, B, bm, bn, C, bo, bp, bq, br, bs, bt, ak, bu int32
	var bv, k, W, D, E, bw, bx, by, al, am, X, bz, bA, c2, c3, c4 int32
	var c5, c6, F, bB, bC, bD, bE, bF, an, ao, ap, bG, o, bH, bI, bJ int32
	var Y, bK, bL, bM, bN, bO, aq, ar, G, as, H, bP, bQ, bR, bS, bT int32
	var bU, at, I, J, K, L, bV, bW, p, q, r, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, l, Z, b5, b6, N int32
	var c7 int64
	_, _, _, _, _ = cd, ci, cq, ct, c6
	au = 0
	b7 = m.G0
	b = b7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	b8 = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	if l3 == au {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 67850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 99017
	cg = m.G26
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+98397, b+48)
	a = m.M
a:
	b3 = m.G1
	Fn10864(m, b3+67832, 1895, b3+1359)
	a = m.M
	N = 0
c:
	m.G0 = b + 112
	return N
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		N = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		N = l
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		N = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = l
	goto c
d:
	b4 = m.G1
	Fn10864(m, b4+67832, 1908, b4+1359)
	a = m.M
	l = 0
	goto b
R:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G16
	if aD == cj {
		goto S
	}
	ck = m.G22
	if aD != ck {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 3 {
		v = aE
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		ac = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cl
U:
	S = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		aI = ac
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = cm
V:
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ <= 1073741823 {
		aQ = S
		af = ad
		aR = R
		aS = aJ
		goto t
	}
	w = S
	x = ad
	y = R
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = w
		d = x
		h = y
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a0 = w
		a1 = c
		a2 = x
		a3 = y
		goto v
	}
	f = w
	d = x
	h = y
e:
	cA = m.G33
	if f == cA {
		goto w
	}
	cB = m.G34
	if f == cB {
		goto w
	}
	cC = m.G5
	if f != cC {
		goto W
	}
w:
	cD = m.G33
	a5 = base.B2i32(f == cD)
X:
	if a5 != 0 {
		goto Y
	}
	cE = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a6 {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a6 + 1
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = m.G5
	if 1073741823 < a7 {
		k = cG
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	cH = m.G5
	if a8 != 0 {
		k = cH
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cI = m.G5
	k = cI
h:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aa
	}
	D = k
	E = 1913
f:
	bw = m.G1
	Fn10864(m, bw+67832, E, bw+1359)
	a = m.M
	I = f
	J = D
	K = 0
	L = h
x:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		p = I
		q = J
		r = K
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		p = I
		q = J
		r = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = I
	q = J
	r = K
i:
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		l = r
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto b
ab:
	if n == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ac:
	ay = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+104, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if c != 0 {
		goto R
	}
	goto d
q:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	g = P
	goto k
r:
	b9 = m.G1
	ca = Fn11049(m, l3, l1+l2<<2, b+104, b+100, l2, aa, b9+67850)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca < 0 {
		goto ab
	}
	if l2 != 0 {
		g = n
		goto k
	}
	if n != 0 {
		g = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 67850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 99017
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, O+98397, b+80)
	a = m.M
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto r
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
z:
	if H == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bU = m.G1
	Fn10864(m, bU+67832, bP, bU+1359)
	a = m.M
	at = 0
	if as == at {
		p = aq
		q = ar
		r = at
		goto i
	}
	I = aq
	J = ar
	K = at
	L = as
	goto x
A:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	aq = bM
	ar = bI
	G = bH
	as = bJ
	H = bK
	bP = bL
	goto z
C:
	bG = 1908
	o = 0
	if ao == o {
		aq = o
		ar = o
		G = an
		as = o
		H = ap
		bP = bG
		goto z
	}
	bH = an
	bI = o
	bJ = o
	Y = ao
	bK = ap
	bL = bG
	bM = o
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	an = bD
	ao = bC
	ap = bB
	goto C
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c2 = Fn11124(m)
	a = m.M
	if c2 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	c3 = m.G1
	c4 = m.G39
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+49410, b+32)
	a = m.M
af:
	F = 0
	if j == F {
		an = F
		ao = X
		ap = F
		goto C
	}
	bB = F
	bC = X
	bD = F
	goto D
v:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f = a0
	d = a2
	h = a3
	goto e
T:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	aX = 0
	al = cu + 26280
	am = aX
	X = aX
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	w = aQ
	x = af
	y = aR
	goto u
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
ai:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aP {
		w = U
		x = ae
		y = T
		goto u
	}
	aQ = U
	af = ae
	aR = T
	aS = aP
	goto t
s:
	if v < 4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cn = m.G1
	co = m.G39
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+98481, b)
	a = m.M
	goto g
S:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 3 {
		goto ah
	}
	v = aK
	goto s
ak:
	if v < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aL = m.G1
	if v == 1 {
		goto al
	}
	aM = 26280
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + aM
	cr = m.G39
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aL+49410, b+16)
	a = m.M
	goto g
al:
	aM = 99017
	goto am
ag:
	cw = m.G1
	s = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s == 0 {
		al = cw + 99017
		am = 1
		X = 0
		goto n
	}
	cx = m.G1
	z = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		al = cx + 26280
		am = 2
		X = s
		goto n
	}
	cy = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn11125(m, cy, 3)
	a = m.M
	if !(0 <= cz) {
		bB = z
		bC = s
		bD = e
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		f = s
		d = z
		h = j
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		f = s
		d = z
		h = j
		goto e
	}
	a0 = s
	a1 = e
	a2 = z
	a3 = j
	goto v
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
an:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = by + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = k
	I = f
	J = k
	K = W
	L = h
	goto x
W:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto X
	}
	D = d
	E = 1909
	goto f
Y:
	cJ = m.G33
	if d == cJ {
		goto H
	}
	cK = m.G34
	if d == cK {
		goto H
	}
	cL = m.G5
	if d != cL {
		goto ap
	}
H:
	cM = m.G33
	ba = base.B2i32(d == cM)
aq:
	if ba == 0 {
		goto ar
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[351])))
	bb = m.Env.PySequence_Contains(m, d, cO)
	a = m.M
	if bb < 0 {
		goto I
	}
	if bb != 1 {
		k = d
		goto h
	}
ar:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[353])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[354])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		i = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	i = A
J:
	cU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[355])))
	cV = m.G5
	if ah == cV {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	cX = m.G15
	if bg == cX {
		goto K
	}
	if cW&268435456 == 0 {
		goto K
	}
at:
	cY = m.Env.PyNumber_Remainder(m, ah, g)
	a = m.M
	t = cY
au:
	if t != 0 {
		goto av
	}
	bh = 0
	bH = bh
	bI = d
	bJ = h
	Y = i
	bK = bh
	bL = 1912
	bM = f
	goto A
I:
	D = d
	E = 1911
	goto f
ap:
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a9 < 0 {
		goto I
	}
	ba = a9
	goto aq
L:
	D = d
	E = 1912
	goto f
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aw
	}
	cR = m.G8
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bf = Fn10871(m, ag)
	a = m.M
	if bf == 0 {
		goto L
	}
	i = bf
	goto J
K:
	cZ = m.Env.PyUnicode_Format(m, ah, g)
	a = m.M
	t = cZ
	goto au
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G32
	if c0 == c1 {
		goto ax
	}
	u = 0
	B = i
	bm = b + 108
	bn = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = Fn10857(m, B, bm, bn)
	a = m.M
	if u == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if C == 0 {
		goto p
	}
	ak = 0
	Fn10898(m, C, ak, ak, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = d
	E = 1912
	goto f
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	u = aj
	B = ai
	bm = b + 104
	bn = 2
	goto ay
}
func Fn11790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aW, cT, ai, aX, ax, aY, ay, aZ, cU, cV, az, a0, aA, a1 int32
	var aj, cW, cX, cY, cZ, c0, a2, aB, aC, a3, c1, a4, a5, aD, B, C int32
	var c2, c3, c4, c5, a6, c, a7, p, c6, F, c7, a8, aE, c8, c9, da int32
	var db, a9, l, ba, dc, dd, de, df, dg, aF, bb, bc, bd, be, aG, aH int32
	var dh, di, bf, dj, dk, bg, bh, bi, dl, dm, bj, e, bk, bl, bm, dn int32
	var do, bn, bo, ak, bp, dp, aI, al, bq, dq, br, aJ, bs, bt, G, dr int32
	var ds, dt, du, bu, bv, bw, dv, dw, dx, am, bx, an, by, aK, bz, bA int32
	var bB, aL, bC, H, I, J, bD, bE, k, bF, bG, bH, dy, dz, ao, q int32
	var bI, dA, D, dB, K, dC, dD, bJ, bK, bL, bM, bN, bO, u, j, d int32
	var bP, bQ, dE, L, dF, dG, aM, dH, dI, dJ, dK, bR, bS, n, dL, dM int32
	var dN, dO, dP, aN, bT, bU, bV, bW, dQ, N, dR, dS, aO, dT, dU, dV int32
	var dW, bX, o, dX, dY, dZ, d0, d1, aP, bY, bZ, b0, b1, d2, d3, r int32
	var d4, d5, aQ, aR, b2, b3, b4, b5, O, aS, b6, b7, d6, d7, b8, b9 int32
	var ca, cb, cc, aT, v, s, w, d8, d9, E, ap, P, Q, R, S, T int32
	var cd, ce, cf, cg, aq, aU, aV, ch, ci, ea, eb, ec, ed, ee, U, cj int32
	var ck, cl, cm, cn, V, W, X, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var ar, cx, cy, cz, cA, cB, f, g, h, i, cC, Y, Z, aa, ab, ac int32
	var ad, ae, af, cD, cE, x, y, z, cF, cG, t, A, cH, cI, as, cJ int32
	var cK, at, cL, cM, ag, au, ef, eg, eh, av, cN, cO, aw, cP, cQ, cR int32
	var ah int32
	var ei int64
	_, _, _, _, _ = cY, du, dx, ee, eh
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	ei = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ei
	if l3 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto x
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 39242
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 26280
	cW = m.G26
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aj+98397, b+48)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cR = m.G1
	Fn11639(m, cR+39235, 375, cR+3007)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au + 39242
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au + 26280
	ef = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, au+98397, b+80)
	a = m.M
	goto c
af:
	ag = B + 2
	goto b
ag:
	ag = B + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ah:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c6 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[358])))
	c7 = m.G5
	if F != c7 {
		goto ai
	}
	a8 = m.G5
	if p == a8 {
		aG = a8
		goto z
	}
m:
	a9 = 376
	l = m.Env.PyObject_RichCompare(m, p, F, int32(2))
	a = m.M
	if l != 0 {
		goto aj
	}
	ba = 0
	f = ba
	g = c
	h = ba
	i = a9
a:
	cC = m.G1
	Fn11639(m, cC+39235, i, cC+3007)
	a = m.M
	Y = 0
	Z = f
	aa = g
	ab = h
n:
	if Z == 0 {
		x = Y
		y = aa
		z = ab
		goto o
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
A:
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		x = ac
		y = ae
		z = af
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		x = ac
		y = ae
		z = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = ac
	y = ae
	z = af
o:
	if z == 0 {
		t = x
		A = y
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		t = x
		A = y
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		t = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = x
	A = y
g:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ah = t
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		ah = t
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		ah = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ah = t
	goto e
C:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ak
	}
	aB = l2
	aC = b + 104 + l2<<2
	a3 = a2
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c1 == 0 {
		ag = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto al
	}
	aD = a4
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aD
	C = b + 104 + aD<<2
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c2 == 0 {
		ag = B
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c3 != 0 {
		goto an
	}
	ag = B + 1
	goto b
ac:
	cZ = m.G1
	c0 = Fn11735(m, l3, aX, b+112, b+104, l2, ai, cZ+39242)
	a = m.M
	if c0 < 0 {
		goto c
	}
	goto C
x:
	if l2 != 2 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto f
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	cU = m.G1
	cV = Fn11735(m, l3, aX, b+112, b+104, l2, ai, cU+39242)
	a = m.M
	if cV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto y
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c4 == 0 {
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c5 == 0 {
		goto ag
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto am
	}
	goto f
D:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	f = cx
	g = cy
	h = cA
	i = cB
	goto a
E:
	if V == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if X == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	cs = 381
	ct = 0
	if W != 0 {
		goto as
	}
	f = ct
	g = c
	h = 0
	i = cs
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	V = cj
	W = cl
	X = ck
	goto E
s:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto H
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ea = Fn11646(m)
	a = m.M
	if ea != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	eb = m.G1
	ec = m.G39
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+49410, b+32)
	a = m.M
at:
	U = 0
	if q == U {
		V = aq
		W = U
		X = U
		goto E
	}
	cj = aq
	ck = U
	cl = U
	goto F
au:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		Y = ap
		Z = v
		aa = s
		ab = w
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Y = ap
	Z = v
	aa = s
	ab = w
	goto n
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		f = P
		g = Q
		h = S
		i = T
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce == 0 {
		cx = P
		cy = Q
		cz = R
		cA = S
		cB = T
		goto D
	}
	f = P
	g = Q
	h = S
	i = T
	goto a
u:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[359])))
	E = m.Env.PyNumber_Add(m, s, d9)
	a = m.M
	if E != 0 {
		goto av
	}
	f = v
	g = s
	h = w
	i = 386
	goto a
aw:
	dQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[360])))
	dR = m.G5
	if N != dR {
		goto ax
	}
	dS = m.G5
	if d != dS {
		goto h
	}
v:
	b1 = 385
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[361])))
	r = Fn11642(m, d3)
	a = m.M
	if r == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d5 = m.G32
	if d4 == d5 {
		goto ay
	}
	O = r
	aS = 0
	b6 = b + 116
	b7 = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	b8 = Fn11643(m, O, b6, b7)
	a = m.M
	Fn11623(m, aS)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if b8 == 0 {
		f = j
		g = c
		h = d
		i = b1
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	aT = aG
	v = j
	s = b8
	w = d
	goto u
i:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW <= 1073741823 {
		goto aA
	}
	ac = c
	ad = j
	ae = c
	af = d
	goto A
K:
	if bV == 0 {
		goto aw
	}
	goto i
j:
	bS = 382
	n = m.Env.PyObject_RichCompare(m, d, L, int32(2))
	a = m.M
	if n == 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	dL = m.G33
	if n == dL {
		goto L
	}
	dM = m.G34
	if n == dM {
		goto L
	}
	dN = m.G5
	if n != dN {
		goto aB
	}
L:
	dO = m.G33
	aN = base.B2i32(n == dO)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if aN < 0 {
		f = j
		g = c
		h = d
		i = bS
		goto a
	}
	bV = aN
	goto K
aD:
	bR = 0
	aT = p
	v = bR
	s = c
	w = bR
	goto u
z:
	aH = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[363])))
	bf = m.Env.PySequence_Contains(m, c, di)
	a = m.M
	if aH <= bf {
		goto aE
	}
	f = aH
	g = c
	h = 0
	i = 377
	goto a
w:
	aG = p
	goto z
N:
	if be == 0 {
		goto aD
	}
	goto w
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = m.G12
	if aE == c8 {
		goto m
	}
	c9 = m.G11
	if aE != c9 {
		goto aF
	}
	if p != F {
		goto m
	}
	goto w
aF:
	da = m.G15
	if aE != da {
		goto m
	}
	if p == F {
		goto w
	}
	db = m.Env.PyUnicode_Equal(m, p, F)
	a = m.M
	be = base.B2i32(db != 0)
	goto N
aj:
	dc = m.G33
	if l == dc {
		goto O
	}
	dd = m.G34
	if l == dd {
		goto O
	}
	de = m.G5
	if l != de {
		goto aG
	}
O:
	df = m.G33
	aF = base.B2i32(l == df)
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bd = 0
	if bd <= aF {
		be = aF
		goto N
	}
	f = bd
	g = c
	h = 0
	i = a9
	goto a
aG:
	dg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aF = dg
	goto aH
aE:
	if bf != 0 {
		goto aI
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[364])))
	bg = m.Env.PyNumber_Add(m, c, dk)
	a = m.M
	if bg != 0 {
		t = bg
		A = c
		goto g
	}
	f = aH
	g = c
	h = 0
	i = 380
	goto a
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aJ:
	bi = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bj = 0
	e = m.Env.PyObject_VectorcallMethod(m, dm, b+112, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if e == 0 {
		f = bj
		g = c
		h = 0
		i = 381
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = m.G16
	if bm == dn {
		goto aK
	}
	do = m.G22
	if bm != do {
		goto aL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn != 3 {
		G = bn
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		aI = bo
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = dp
aM:
	al = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		br = aI
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = dq
aN:
	aJ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs <= 1073741823 {
		bA = ak
		bB = al
		aL = aJ
		bC = bs
		goto S
	}
	H = ak
	I = al
	J = aJ
T:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		u = H
		j = I
		d = J
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE == 0 {
		bL = H
		bM = I
		bN = e
		bO = J
		goto U
	}
	u = H
	j = I
	d = J
k:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	dE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[366])))
	dF = m.G5
	if L != dF {
		goto aO
	}
	dG = m.G5
	if d != dG {
		goto j
	}
	goto i
U:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	u = bL
	j = bM
	d = bO
	goto k
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	q = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if q != 0 {
		goto aQ
	}
	bI = 0
	aq = bI
	aU = dy + 26280
	aV = bI
	goto s
X:
	bF = 0
	P = bF
	Q = c
	R = e
	S = bF
	T = 381
	goto t
aL:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto aP
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
	H = bA
	I = bB
	J = aL
	goto T
aR:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
aS:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bz {
		H = am
		I = an
		J = aK
		goto T
	}
	bA = am
	bB = an
	aL = aK
	bC = bz
	goto S
R:
	if G < 4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dr = m.G1
	ds = m.G39
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+98481, b)
	a = m.M
	goto X
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt == 3 {
		goto aR
	}
	G = bt
	goto R
aU:
	bu = 0
	if G < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bv = m.G1
	if G == 1 {
		goto aW
	}
	bw = 26280
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv + bw
	dv = m.G39
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bv+49410, b+16)
	a = m.M
aV:
	P = bu
	Q = c
	R = e
	S = 0
	T = 381
	goto t
aW:
	bw = 99017
	goto aX
aQ:
	dA = m.G1
	D = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D == 0 {
		aq = 0
		aU = dA + 99017
		aV = 1
		goto s
	}
	dB = m.G1
	K = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if K == 0 {
		aq = D
		aU = dB + 26280
		aV = 2
		goto s
	}
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dD = Fn11647(m, dC, 3)
	a = m.M
	if dD < 0 {
		cj = D
		ck = K
		cl = k
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		u = q
		j = D
		d = K
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		u = q
		j = D
		d = K
		goto k
	}
	bL = q
	bM = D
	bN = k
	bO = K
	goto U
aO:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G12
	if aM == dH {
		goto j
	}
	dI = m.G11
	if aM != dI {
		goto aY
	}
	if d == L {
		goto i
	}
	goto j
aY:
	dJ = m.G15
	if aM != dJ {
		goto j
	}
	if d == L {
		goto i
	}
	dK = m.Env.PyUnicode_Equal(m, d, L)
	a = m.M
	bV = base.B2i32(dK != 0)
	goto K
aB:
	dP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = dP
	goto aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
	ac = c
	ad = j
	ae = c
	af = d
	goto A
Y:
	if b0 != 0 {
		goto v
	}
	aT = aG
	v = j
	s = c
	w = d
	goto u
h:
	bX = 384
	o = m.Env.PyObject_RichCompare(m, d, N, int32(2))
	a = m.M
	if o == 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	dX = m.G33
	if o == dX {
		goto Z
	}
	dY = m.G34
	if o == dY {
		goto Z
	}
	dZ = m.G5
	if o != dZ {
		goto aZ
	}
Z:
	d0 = m.G33
	aP = base.B2i32(o == d0)
a0:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if aP < 0 {
		f = j
		g = c
		h = d
		i = bX
		goto a
	}
	b0 = aP
	goto Y
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G12
	if aO == dT {
		goto h
	}
	dU = m.G11
	if aO != dU {
		goto a1
	}
	if d == N {
		goto v
	}
	goto h
a1:
	dV = m.G15
	if aO != dV {
		goto h
	}
	if d == N {
		goto v
	}
	dW = m.Env.PyUnicode_Equal(m, d, N)
	a = m.M
	b0 = base.B2i32(dW != 0)
	goto Y
aZ:
	d1 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = d1
	goto a0
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b2 + 1
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3 + 1
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto ab
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	O = aQ
	aS = aR
	b6 = b + 112
	b7 = 3
	goto az
av:
	ap = Fn11768(m, E, aT, 0)
	a = m.M
	if ap != 0 {
		goto au
	}
	P = v
	Q = s
	R = E
	S = w
	T = 386
	goto t
as:
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(cu <= 1073741823) {
		f = ct
		g = c
		h = 0
		i = cs
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	cw = 381
	ar = 0
	if cv != 0 {
		f = ar
		g = c
		h = ar
		i = cw
		goto a
	}
	cx = ar
	cy = c
	cz = W
	cA = ar
	cB = cw
	goto D
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ct, b, aq, ab, ac, ar, ad, as, ae, at, cu, cv, au, cw, av int32
	var cx, aw, H, cy, af, cz, I, ax, ag, ah, ay, ai, az, cA, aA, cB int32
	var aB, D, cC, aC, aD, cD, cE, cF, E, l, cG, u, aj, k, cH, cI int32
	var aE, cJ, cK, h, aF, aG, aH, cL, aI, aJ, n, cM, aK, aL, cN, cO int32
	var aM, c, cP, aN, aO, o, aP, aQ, aR, J, cQ, p, aS, cR, K, ak int32
	var aT, aU, aV, aW, F, v, aX, aY, aZ, g, a0, a1, a2, a3, a4, a5 int32
	var a6, L, cS, al, q, cT, a7, am, a8, an, a9, cU, r, d, e, ba int32
	var cV, cW, N, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, cX int32
	var bn, cY, bo, cZ, bp, i, w, x, y, c0, bq, c1, c2, c3, br, c4 int32
	var c5, c6, c7, f, bs, bt, bu, bv, c8, c9, da, db, dc, ao, bw, bx int32
	var dd, O, s, by, P, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, Q, bO, bP, bQ, bR, bS, bT, bU, de, df, bV, dg int32
	var dh, di, dj, z, bW, bX, bY, bZ, b0, dk, dl, ap, b1, b2, t, A int32
	var j, R, b3, b4, S, b5, b6, b7, b8, b9, ca, cb, cc, B, C, cd int32
	var ce, T, cf, cg, U, ch, ci, V, cj, ck, cl, W, dm, dn, do, X int32
	var cm, cn, Y, co, cp, Z, cq, cr, cs, G int32
	var dp, dq int64
	_, _, _ = cC, cF, do
	aa = 0
	ct = m.G0
	b = ct - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	if l3 == aa {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto g
	}
	if ab == 0 {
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
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 70475
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 26280
	cC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	aC = D + 7019
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto ae
	}
	aD = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	cD = m.G26
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, D+98397, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	cs = m.G1
	Fn11824(m, cs+70352, 247, cs+2174)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 70475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 26280
	dm = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, W+98397, b+32)
	a = m.M
	goto g
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	aj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	if k == u {
		t = u
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
ag:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[372])))
	h = m.Env.PyObject_Vectorcall(m, cK, b+80|4, int32(-2147483647), k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto H
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if h == aH {
		t = u
		goto a
	}
	cL = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[373])))
	n = m.Env.X_PyType_Lookup(m, aI, aJ)
	a = m.M
	if n == 0 {
		goto ah
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cM)+136))
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
	c = n
I:
	cP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[374])))
	o = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if o == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+136))
	if aQ != 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	p = o
	aS = aP
am:
	cR = m.G32
	if aS == cR {
		goto an
	}
	F = p
	v = 0
	aX = b + 84
	aY = -2147483648
ao:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	g = Fn11834(m, F, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if v == aZ {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	if g == a4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	al = cS
ap:
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	if q == 0 {
		goto aq
	}
	cT = m.G5
	if q != cT {
		goto ar
	}
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a7 != 0 {
		al = a7
		goto ap
	}
	am = 0
	r = am
	d = am
	e = am
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	N = m.Env.PyObject_VectorcallMethod(m, cW, b+80, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if N == bd {
		goto au
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	if e == bg {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	cX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[376])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	if bo != 0 {
		goto av
	}
	cZ = m.Env.PyObject_Call(m, c, bn, int32(0))
	a = m.M
	z = cZ
N:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if z != 0 {
		goto aw
	}
	A = g
	j = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	b9 = m.G1
	Fn11824(m, b9+70352, 255, b9+2174)
	a = m.M
	B = 0
	C = A
P:
	if C == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		G = B
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		G = B
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		G = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = B
	goto f
C:
	switch l2 + -2 {
	case 0:
		ag = aa
		goto Q
	case 1:
		goto ax
	default:
		goto ab
	}
D:
	cu = m.G1
	cv = Fn11928(m, l3, l1+l2<<2, b+80, b+64, l2, ab, cu+70475)
	a = m.M
	if cv < 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		H = au
		goto ay
	}
	cw = m.G33
	av = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < av {
		goto az
	}
	cx = m.G33
	*(*int32)(unsafe.Add(a, uint32(cx))) = av + 1
az:
	aw = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	H = aw
ay:
	if 1 < uint32(l2) {
		E = H
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cy == 0 {
		cl = l2
		goto G
	}
	af = l2 + 1
	if af == 2 {
		E = H
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+64+af<<2)))
	if cz == 0 {
		cl = af
		goto G
	}
	E = H
	goto c
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto D
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto E
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ar {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto F
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < az {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = az + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		E = ag
		goto c
	}
	cA = m.G33
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aA {
		goto aF
	}
	cB = m.G33
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA + 1
aF:
	aB = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	E = aB
	goto c
ax:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ag = I
	goto Q
ac:
	aC = D + 7679
	goto ad
ae:
	aD = 2
	goto af
b:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		B = ca
		C = g
		goto P
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	B = cc
	C = g
	goto P
a:
	A = 0
	j = t
	goto d
ai:
	aM = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, n, h, aI)
	a = m.M
	if aM != 0 {
		c = aM
		goto I
	}
	t = 0
	goto a
ah:
	cN = m.G4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetObject(m, cO, aJ)
	a = m.M
	t = 0
	goto a
k:
	ap = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		t = ap
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		t = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ap
	goto a
aj:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto k
ak:
	J = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if J == 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = J
	aS = cQ
	goto am
an:
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
aH:
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto R
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	F = K
	v = ak
	aX = b + 80
	aY = 1
	goto ao
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a8 + 1
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
aK:
	cU = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = cU
	e = an
	goto as
S:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto b
av:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+12836)
	a = m.M
	if df != 0 {
		goto T
	}
	bV = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		z = bV
		goto N
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto T
	}
	dh = m.G1
	di = m.G28
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+47128)
	a = m.M
T:
	z = 0
	goto N
au:
	bp = m.G1
	Fn11824(m, bp+70352, 256, bp+2174)
	a = m.M
	Fn11825(m, L, b+100, b+108, b+104)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if y == 0 {
		s = i
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bq != 0 {
		goto aL
	}
	c1 = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	f = c1
U:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto V
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if f == 0 {
		s = i
		goto u
	}
	c8 = m.G33
	if f == c8 {
		goto X
	}
	c9 = m.G34
	if f == c9 {
		goto X
	}
	da = m.G5
	if f != da {
		goto aM
	}
X:
	db = m.G33
	ao = base.B2i32(f == db)
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto Y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if ao < 0 {
		s = i
		goto u
	}
	if ao != 0 {
		goto aO
	}
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11863(m, dd, i, w, x)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	s = O
u:
	by = *(*int32)(unsafe.Add(a, uint32(L)+92))
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = r
	if P == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if d == 0 {
		A = g
		j = s
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		A = g
		j = s
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		A = g
		j = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = g
	j = s
	goto d
aO:
	if i == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	if w == bH {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	if x == bK {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(L)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = r
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if Q == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if d == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = d
		goto S
	}
	goto b
aL:
	c2 = m.G1
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+12836)
	a = m.M
	if c3 != 0 {
		goto Z
	}
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if br != 0 {
		f = br
		goto U
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto Z
	}
	c5 = m.G1
	c6 = m.G28
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+47128)
	a = m.M
Z:
	f = 0
	goto U
aM:
	dc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ao = dc
	goto aN
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto b
	}
	b0 = z
	goto S
}
func Fn11956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, cG, b, aJ, ar, as, aK, at, aL, au, aM, cH, cI, aN, cJ, aO int32
	var cK, aP, X, cL, av, cM, Y, aQ, aw, ax, aR, ay, aS, cN, aT, cO int32
	var aU, C, cP, aV, aW, cQ, cR, cS, D, z, w, E, e, Z, aa, g int32
	var f, A, t, aX, aY, cT, cU, c, aZ, a0, a1, a2, a3, cV, cW, cX int32
	var cY, a4, a5, a6, a7, a8, a9, ba, cZ, c0, d, bb, bc, bd, be, az int32
	var ab, B, aA, h, bf, bg, bh, c1, bi, c2, c3, c4, c5, F, aB, bj int32
	var bk, c6, bl, c7, c8, c9, da, db, bm, dc, bn, dd, G, de, bo, ac int32
	var bp, bq, br, aC, df, aD, H, bs, I, bt, bu, dg, dh, bv, bw, bx int32
	var di, dj, dk, dl, by, dm, dn, do, dp, dq, bz, bA, bB, bC, bD, bE int32
	var s, bF, bG, bH, dr, ds, dt, du, dv, dw, dx, p, bI, bJ, bK, bL int32
	var bM, dy, dz, bN, bO, bP, ad, dA, bQ, q, aE, ae, u, r, dB, dC int32
	var bR, dD, aF, bS, aG, bT, bU, aH, aI, bV, bW, dE, dF, dG, bX, bY int32
	var af, x, bZ, b0, b1, b2, dH, dI, J, dJ, dK, ag, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ah, ai, cb, cc, y, K, v, L, N, O, P, cd int32
	var ce, cf, cg, i, j, k, l, n, o, ch, Q, R, S, T, U, V int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aj, cs, ct, ak, cu, cv int32
	var al, cw, cx, cy, am, dL, dM, dN, an, cz, cA, ao, cB, cC, ap, cD int32
	var cE, cF, W int32
	var dO, dP int64
	_, _, _, _, _ = cP, cS, dq, dv, dN
	aq = 0
	cG = m.G0
	b = cG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aJ = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	if l3 == aq {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto h
	}
	if ar == 0 {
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
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 41415
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 26280
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aV = C + 7019
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto ag
	}
	aW = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+98397, b)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	cF = m.G1
	Fn11824(m, cF+41395, 258, cF+2174)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 41415
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am + 26280
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, am+98397, b+64)
	a = m.M
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = 0
	e = E
	Z = E
	aa = E
	g = E
	f = E
k:
	A = aa
	t = Z
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	c = m.Env.PyObject_VectorcallMethod(m, cU, b+112, int32(-2147483647), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if c != 0 {
		goto ak
	}
	i = t
	j = A
	k = g
	l = e
	n = f
	o = 266
a:
	ch = m.G1
	Fn11824(m, ch+41395, o, ch+2174)
	a = m.M
	Q = 0
	R = i
	S = j
	T = k
	U = l
	V = n
al:
	if R == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if V == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		W = Q
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		W = Q
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		W = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = Q
	goto e
B:
	switch l2 + -2 {
	case 0:
		aw = aq
		goto H
	case 1:
		goto am
	default:
		goto ad
	}
C:
	cH = m.G1
	cI = Fn11928(m, l3, l1+l2<<2, b+112, b+96, l2, ar, cH+41415)
	a = m.M
	if cI < 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		X = aN
		goto an
	}
	cJ = m.G33
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aO {
		goto ao
	}
	cK = m.G33
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO + 1
ao:
	aP = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	X = aP
an:
	if 1 < uint32(l2) {
		D = X
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cy = l2
		goto F
	}
	av = l2 + 1
	if av == 2 {
		D = X
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+av<<2)))
	if cM == 0 {
		cy = av
		goto F
	}
	D = X
	goto b
D:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto C
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	goto D
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	goto E
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	if aw != 0 {
		D = aw
		goto b
	}
	cN = m.G33
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aT {
		goto au
	}
	cO = m.G33
	*(*int32)(unsafe.Add(a, uint32(cO))) = aT + 1
au:
	aU = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	D = aU
	goto b
am:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aw = Y
	goto H
ae:
	aV = C + 7679
	goto af
ag:
	aW = 2
	goto ah
c:
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto I
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if v == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	i = K
	j = c
	k = L
	l = N
	n = O
	o = P
	goto a
J:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = ai
	goto a
K:
	ah = s
	ai = 274
	goto J
aw:
	y = b9
	K = d
	v = 0
	L = ca
	N = s
	O = p
	P = 275
	goto c
ax:
	bE = 0
	s = Fn11944(m, d, bE, bE)
	a = m.M
	if s != 0 {
		goto ay
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 274
	goto a
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
az:
	if A == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cV = m.G33
	if c == cV {
		goto L
	}
	cW = m.G34
	if c == cW {
		goto L
	}
	cX = m.G5
	if c != cX {
		goto aA
	}
L:
	cY = m.G33
	a6 = base.B2i32(c == cY)
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto M
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if a6 == 0 {
		goto aC
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aD:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, c0, b+112, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d != 0 {
		goto aE
	}
	i = t
	j = c
	k = g
	l = e
	n = f
	o = 267
	goto a
aA:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto aB
	}
	y = c
	K = t
	v = a4
	L = g
	N = e
	O = f
	P = 266
	goto c
O:
	if bD == 0 {
		A = c
		t = d
		goto ai
	}
	goto ax
aC:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		bC = bz
		goto aF
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	bC = bB
aF:
	Q = bC
	R = t
	S = c
	T = g
	U = e
	V = f
	goto al
aE:
	if t == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.Env.PyObject_Size(m, d)
	a = m.M
	if az == -1 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = 268
		goto a
	}
	if az < 1 {
		goto v
	}
	ab = 0
aG:
	B = Fn11944(m, d, ab, 1)
	a = m.M
	if B != 0 {
		goto aH
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 269
	goto a
P:
	dm = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = m.G1
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+43224, b+48)
	a = m.M
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 270
	goto a
v:
	di = m.G33
	if d == di {
		goto Q
	}
	dj = m.G34
	if d == dj {
		goto Q
	}
	dk = m.G5
	if d != dk {
		goto aI
	}
Q:
	dl = m.G33
	bD = base.B2i32(d == dl)
	goto O
aH:
	aA = 0
	h = Fn11944(m, B, aA, aA)
	a = m.M
	if h == 0 {
		y = B
		K = d
		v = aA
		L = g
		N = e
		O = f
		P = 269
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto R
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bh = 1
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[381])))
	if h == bi {
		ac = bh
		goto w
	}
	c2 = m.G5
	if h == c2 {
		goto S
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G15
	if c3 != c4 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = F & 32
	bj = int32(uint32(F)>>2) & 7
	if bj == 1 {
		goto aK
	}
	if bj != 2 {
		goto aL
	}
	if aB == 0 {
		goto aM
	}
	if F&64 != 0 {
		goto aN
	}
	bk = 28
aO:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h+bk))))
	G = c6
f:
	if G == 35 {
		ac = bh
		goto w
	}
S:
	ac = 0
w:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if ac == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if aC == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if df == 0 {
		goto P
	}
	aD = 270
	H = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	if H == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	bs = m.G5
	I = m.Env.PySlice_New(m, H, bs, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if I == 0 {
		i = d
		j = c
		k = g
		l = e
		n = f
		o = aD
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, d, I, 0)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if 0 <= dh {
		goto v
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = aD
	goto a
aJ:
	de = m.Env.PyObject_RichCompare(m, h, bi, int32(2))
	a = m.M
	bo = Fn11926(m, de)
	a = m.M
	if 0 <= bo {
		ac = bo
		goto w
	}
	ah = h
	ai = 269
	goto J
aL:
	if aB == 0 {
		goto aQ
	}
	if F&64 != 0 {
		goto aR
	}
	bm = 28
aS:
	bn = h + bm
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	G = dd
	goto f
aM:
	da = *(*int32)(unsafe.Add(a, uint32(h)+28))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	G = db
	goto f
aK:
	if aB == 0 {
		goto aU
	}
	if F&64 != 0 {
		goto aV
	}
	bl = 28
aW:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	G = c7
	goto f
aN:
	bk = 20
	goto aO
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	G = c9
	goto f
aV:
	bl = 20
	goto aW
aQ:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bn = dc
	goto aT
aR:
	bm = 20
	goto aS
aP:
	bx = ab + 1
	if az != bx {
		ab = bx
		goto aG
	}
	goto v
aI:
	by = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= by {
		bD = by
		goto O
	}
	i = d
	j = c
	k = g
	l = e
	n = f
	o = 272
	goto a
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if bG == 0 {
		goto aX
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH != 0 {
		goto aY
	}
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = m.G1
	dt = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+62991, b+32)
	a = m.M
	goto K
aY:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[382])))
	p = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, dx)
	a = m.M
	if p == 0 {
		goto K
	}
	if e == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = m.G22
	if bM == dy {
		goto aZ
	}
	dz = m.G16
	if bM != dz {
		goto a0
	}
aZ:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		q = p
		aE = bN
		ae = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
	bP = 0
	q = p
	aE = bP
	ae = bP
W:
	u = aE
	r = g
z:
	if ae != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dB != dC {
		goto a2
	}
	if bR <= u {
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dD+u<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bS < 1073741824 {
		bU = bS
		aH = aF
		goto X
	}
	aI = aF
Y:
	af = u + 1
	x = aI
a3:
	if r == 0 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b1 + 1
a4:
	b2 = 276
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[383])))
	J = m.Env.PyNumber_Add(m, dI, x)
	a = m.M
	if J != 0 {
		goto a5
	}
	y = q
	K = d
	v = w
	L = x
	N = s
	O = p
	P = b2
	goto c
Z:
	goto aw
a0:
	ad = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if ad == 0 {
		i = d
		j = c
		k = g
		l = s
		n = p
		o = 275
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bQ == 0 {
		b9 = ad
		ca = g
		goto Z
	}
	q = ad
	aE = -1
	ae = bQ
	goto W
g:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		e = s
		Z = d
		aa = c
		g = r
		f = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = s
	Z = d
	aa = c
	g = r
	f = p
	goto k
a1:
	bV = m.T0[ae].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV != 0 {
		af = u
		x = bV
		goto a3
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto g
	}
	dE = m.G37
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn11862(m, bW, dF)
	a = m.M
	if dG == 0 {
		b9 = q
		ca = r
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
	aI = aH
	goto Y
a2:
	if bR <= u {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+16+u<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		aI = aG
		goto Y
	}
	bU = bT
	aH = aG
	goto X
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	ag = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483644), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if ag == 0 {
		y = q
		K = d
		v = 0
		L = x
		N = s
		O = p
		P = b2
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		u = af
		r = x
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8
	if b8 != 0 {
		u = af
		r = x
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = af
	r = x
	goto z
}
