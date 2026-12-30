//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p63"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var di, e, bc, dj, aD, dk, R, bd, dl, be, bf, dm, dn, do, aE, dp int32
	var S, aF, bg, dq, dr, bh, ds, aG, dt, T, bi, bj, du, dv, dw, bk int32
	var y, dx, bl, dy, bm, dz, dA, o, bn, bo, bp, bq, dB, aH, dC, U int32
	var br, bs, dD, dE, dF, bt, f, aI, dG, bu, bv, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, ag, dS, aJ, ah, bw, b, bx, dT, aK, dU int32
	var V, by, bz, dV, dW, dX, bA, g, aL, dY, bB, bC, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ai, ea, aM, aj, bD, c, bE, eb, aN int32
	var ec, W, bF, bG, ed, ee, ef, bH, h, aO, eg, bI, bJ, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, ak, es, aP, al, bK, d, bL, et int32
	var aQ, eu, X, bM, bN, ev, ew, ex, bO, i, aR, ey, bP, bQ, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, aS, an, bR, j, bS int32
	var eL, aT, eM, Y, bT, bU, eN, eO, eP, bV, k, aU, eQ, bW, bX, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, ao, e2, aV, ap, bY, p int32
	var bZ, e3, aW, e4, Z, b0, b1, e5, e6, e7, b2, l, aX, e8, b3, b4 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aq, fk, ar, aY, b5 int32
	var q, b6, b7, b8, fl, fm, fn, fo, fp, fq, J, K, L, N, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, fr int32
	var aZ, fs, aa, cp, cq, ft, fu, fv, cr, z, fw, cs, fx, ct, fy, fz int32
	var O, ab, cu, cv, fA, fB, a0, a1, cw, cx, cy, cz, P, ac, cA, cB int32
	var cC, B, cD, cE, cF, cG, cH, cI, cJ, cK, as, cL, fC, fD, fE, at int32
	var cM, cN, fF, a2, fG, ad, cO, cP, fH, fI, fJ, cQ, cR, cS, a3, au int32
	var ae, Q, a4, a5, cT, cU, cV, cW, cX, cY, cZ, c0, a6, a7, a8, a9 int32
	var ba, bb, af, av, aw, ax, ay, az, aA, aB, c1, c2, r, s, t, u int32
	var v, w, x, c3, c4, C, D, E, F, G, H, I, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, n, dh, aC int32
	di = m.G0
	e = di - 48
	m.G0 = e
	bc = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[0])))
	aD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	dk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aD, dk)
	a = m.M
	if R == 0 {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if bd < 1073741824 {
		goto ar
	}
	dl = m.G5
	if R == dl {
		goto e
	}
c:
	cN = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[0])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	fG = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a2, fG)
	a = m.M
	if ad == 0 {
		goto as
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		aC = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	aC = ad
f:
	m.G0 = e + 48
	return aC
a:
	dh = m.G1
	Fn265(m, dh+3710, n, dh+1573)
	a = m.M
	aC = 0
	goto f
d:
	if E == 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto h
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if G == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		goto i
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if H == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	if I == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if D == 0 {
		n = C
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		n = C
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		n = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = C
	goto a
b:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	goto d
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if o == 0 {
		C = av
		D = aw
		E = ax
		F = ay
		G = az
		H = aA
		I = aB
		goto d
	}
	r = av
	s = aw
	t = ax
	u = ay
	v = az
	w = aA
	x = aB
	goto b
m:
	af = a6
	av = a7
	aw = bn
	ax = a8
	ay = a9
	az = ba
	aA = bb
	aB = 0
	goto l
w:
	c0 = 0
	a6 = cW
	a7 = cX
	a8 = cY
	a9 = cZ
	ba = c0
	bb = c0
	goto m
x:
	cW = cT
	cX = cU
	cY = cV
	cZ = 0
	goto w
n:
	cT = a4
	cU = a5
	cV = 0
	goto x
y:
	Q = 0
	r = 117
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	goto b
z:
	ae = 0
	r = 117
	s = ae
	t = b
	u = ae
	v = ae
	w = ae
	x = ae
	goto b
A:
	au = 0
	r = 117
	s = au
	t = b
	u = c
	v = au
	w = au
	x = au
	goto b
B:
	a3 = 0
	r = 117
	s = a3
	t = b
	u = c
	v = d
	w = a3
	x = a3
	goto b
C:
	cS = 0
	r = 117
	s = cS
	t = b
	u = c
	v = d
	w = j
	x = cS
	goto b
D:
	r = 117
	s = 0
	t = b
	u = c
	v = d
	w = j
	x = p
	goto b
E:
	a4 = A
	a5 = 118
	goto n
at:
	if 1073741823 < at {
		n = as
		goto a
	}
	cR = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		n = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = as
	goto a
e:
	bh = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aG, dt)
	a = m.M
	if T == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		y = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
	y = T
F:
	dx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[3])))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bm == 0 {
		goto av
	}
	dz = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, y, bl)
	a = m.M
	o = dz
aw:
	bn = 0
	if o != 0 {
		goto ax
	}
	a4 = y
	a5 = 116
	goto n
G:
	if 1073741823 < aF {
		goto H
	}
	bg = aF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	dq = m.G5
	if S == dq {
		goto e
	}
	goto c
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto I
	}
	dm = m.G18
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bf, dn)
	a = m.M
	if do != 0 {
		goto ay
	}
	n = 115
	goto a
ar:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	S = R
	aF = be
	goto G
I:
	aE = Fn268(m, aD)
	a = m.M
	if aE != 0 {
		goto az
	}
	n = 115
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
az:
	dp = *(*int32)(unsafe.Add(a, uint32(aE)))
	S = aE
	aF = dp
	goto G
H:
	dr = m.G5
	if S != dr {
		goto c
	}
	goto e
au:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto J
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bj, dv)
	a = m.M
	if dw != 0 {
		goto aA
	}
	n = 116
	goto a
J:
	bk = Fn268(m, aG)
	a = m.M
	if bk != 0 {
		y = bk
		goto F
	}
	n = 116
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	dA = m.Env.PyObject_GetAttr(m, y, bl)
	a = m.M
	o = dA
	goto aw
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[0])))
	aH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aH, dC)
	a = m.M
	if U == 0 {
		goto aB
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		f = U
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br + 1
	f = U
L:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G14
	if aI != dG {
		goto aC
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu <= 1073741823 {
		goto aD
	}
	b = f
o:
	bx = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[0])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aK, dU)
	a = m.M
	if V == 0 {
		goto aE
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		g = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = by + 1
	g = V
M:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G14
	if aL != dY {
		goto aF
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB <= 1073741823 {
		goto aG
	}
	c = g
p:
	bE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[0])))
	aN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	ec = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aN, ec)
	a = m.M
	if W == 0 {
		goto aH
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		h = W
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	h = W
N:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G14
	if aO != eg {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if bI <= 1073741823 {
		goto aJ
	}
	d = h
q:
	bL = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[0])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, et, aQ, eu)
	a = m.M
	if X == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		i = X
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	i = X
O:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G14
	if aR != ey {
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP <= 1073741823 {
		goto aM
	}
	j = i
r:
	bS = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[8])))
	eM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aT, eM)
	a = m.M
	if Y == 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		k = Y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
	k = Y
P:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eQ = m.G14
	if aU != eQ {
		goto aO
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if bW <= 1073741823 {
		goto aP
	}
	p = k
s:
	bZ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	aW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[9])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aW, e4)
	a = m.M
	if Z == 0 {
		goto aQ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		l = Z
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	l = Z
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e8 = m.G14
	if aX != e8 {
		goto aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b3 <= 1073741823 {
		goto aS
	}
	q = l
t:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	J = 25
	K = 31
	L = 2
	N = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	A = Fn387(m, e+16, 6, fl+fm+fn+fo+fp+fq, b7<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b7)>>(uint(L)%32))&N|(b6<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b6)>>(uint(L)%32))&N)|(b8<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b8)>>(uint(L)%32))&N)|(b9<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(b9)>>(uint(L)%32))&N)|(ca<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ca)>>(uint(L)%32))&N)|(cb<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(cb)>>(uint(L)%32))&N))
	a = m.M
	if A != 0 {
		goto aT
	}
	r = 117
	s = q
	t = b
	u = c
	v = d
	w = j
	x = p
	goto b
aB:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aU
	}
	dD = m.G18
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bs, dE)
	a = m.M
	if dF == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bt = Fn268(m, aH)
	a = m.M
	if bt == 0 {
		goto y
	}
	f = bt
	goto L
R:
	if 1073741823 < aJ {
		b = ah
		goto o
	}
	bw = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ah
	goto o
aC:
	dH = m.G12
	if aI != dH {
		goto aV
	}
	dI = m.G12
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ag = dK
S:
	if ag != 0 {
		goto aW
	}
	a4 = f
	a5 = 117
	goto n
aD:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	aJ = bv
	ah = f
	goto R
aV:
	dL = m.G34
	if aI == dL {
		dM = m.G34
		dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
		dO = m.T0[dN].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ag = dO
		goto S
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[10])))
	dR = m.Env.PyObject_Format(m, f, dQ)
	a = m.M
	ag = dR
	goto S
aW:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = dS
	ah = ag
	goto R
aE:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aX
	}
	dV = m.G18
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bz, dW)
	a = m.M
	if dX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bA = Fn268(m, aK)
	a = m.M
	if bA == 0 {
		goto z
	}
	g = bA
	goto M
T:
	if 1073741823 < aM {
		c = aj
		goto p
	}
	bD = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		c = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aj
	goto p
aF:
	dZ = m.G12
	if aL != dZ {
		goto aY
	}
	d0 = m.G12
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ai = d2
U:
	if ai != 0 {
		goto aZ
	}
	cT = g
	cU = 117
	cV = b
	goto x
aG:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	aM = bC
	aj = g
	goto T
aY:
	d3 = m.G34
	if aL == d3 {
		d4 = m.G34
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ai = d6
		goto U
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[10])))
	d9 = m.Env.PyObject_Format(m, g, d8)
	a = m.M
	ai = d9
	goto U
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = ea
	aj = ai
	goto T
aH:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto a0
	}
	ed = m.G18
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bG, ee)
	a = m.M
	if ef == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bH = Fn268(m, aN)
	a = m.M
	if bH == 0 {
		goto A
	}
	h = bH
	goto N
V:
	if 1073741823 < aP {
		d = al
		goto q
	}
	bK = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		d = al
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = al
	goto q
aI:
	eh = m.G12
	if aO != eh {
		goto a1
	}
	ei = m.G12
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ak = ek
W:
	if ak != 0 {
		goto a2
	}
	cW = h
	cX = 117
	cY = b
	cZ = c
	goto w
aJ:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	aP = bJ
	al = h
	goto V
a1:
	el = m.G34
	if aO == el {
		em = m.G34
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ak = eo
		goto W
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[10])))
	er = m.Env.PyObject_Format(m, h, eq)
	a = m.M
	ak = er
	goto W
a2:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = es
	al = ak
	goto V
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a3
	}
	ev = m.G18
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bN, ew)
	a = m.M
	if ex == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bO = Fn268(m, aQ)
	a = m.M
	if bO == 0 {
		goto B
	}
	i = bO
	goto O
X:
	if 1073741823 < aS {
		j = an
		goto r
	}
	bR = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		j = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = an
	goto r
aL:
	ez = m.G12
	if aR != ez {
		goto a4
	}
	eA = m.G12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	am = eC
Y:
	if am != 0 {
		goto a5
	}
	a6 = i
	a7 = 117
	a8 = b
	a9 = c
	ba = d
	bb = 0
	goto m
aM:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	aS = bQ
	an = i
	goto X
a4:
	eD = m.G34
	if aR == eD {
		eE = m.G34
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		am = eG
		goto Y
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[10])))
	eJ = m.Env.PyObject_Format(m, i, eI)
	a = m.M
	am = eJ
	goto Y
a5:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = eK
	an = am
	goto X
aN:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto a6
	}
	eN = m.G18
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, bU, eO)
	a = m.M
	if eP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bV = Fn268(m, aT)
	a = m.M
	if bV == 0 {
		goto C
	}
	k = bV
	goto P
Z:
	if 1073741823 < aV {
		p = ap
		goto s
	}
	bY = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		p = ap
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ap
	goto s
aO:
	eR = m.G12
	if aU != eR {
		goto a7
	}
	eS = m.G12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = eU
aa:
	if ao != 0 {
		goto a8
	}
	a6 = k
	a7 = 117
	a8 = b
	a9 = c
	ba = d
	bb = j
	goto m
aP:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	aV = bX
	ap = k
	goto Z
a7:
	eV = m.G34
	if aU == eV {
		eW = m.G34
		eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
		eY = m.T0[eX].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ao = eY
		goto aa
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[10])))
	e1 = m.Env.PyObject_Format(m, k, e0)
	a = m.M
	ao = e1
	goto aa
a8:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = e2
	ap = ao
	goto Z
aQ:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto a9
	}
	e5 = m.G18
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b1, e6)
	a = m.M
	if e7 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b2 = Fn268(m, aW)
	a = m.M
	if b2 == 0 {
		goto D
	}
	l = b2
	goto Q
ab:
	if 1073741823 < aY {
		q = ar
		goto t
	}
	b5 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		q = ar
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = ar
	goto t
aR:
	e9 = m.G12
	if aX != e9 {
		goto ba
	}
	fa = m.G12
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
	fc = m.T0[fb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aq = fc
ac:
	if aq != 0 {
		goto bb
	}
	af = l
	av = 117
	aw = bn
	ax = b
	ay = c
	az = d
	aA = j
	aB = p
	goto l
aS:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	ar = l
	aY = b4
	goto ab
ba:
	fd = m.G34
	if aX == fd {
		fe = m.G34
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aq = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[10])))
	fj = m.Env.PyObject_Format(m, l, fi)
	a = m.M
	aq = fj
	goto ac
bb:
	fk = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = aq
	aY = fk
	goto ab
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto ad
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto ae
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto af
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto ah
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ai
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	co = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[0])))
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fr, aZ, fs)
	a = m.M
	if aa == 0 {
		goto bc
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		z = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp + 1
	z = aa
aj:
	fw = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[11])))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if ct == 0 {
		goto bd
	}
	fy = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, z, cs)
	a = m.M
	O = fy
be:
	if O != 0 {
		goto bf
	}
	ab = 0
	af = A
	av = 118
	aw = z
	ax = ab
	ay = ab
	az = ab
	aA = ab
	aB = ab
	goto l
bc:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bg
	}
	ft = m.G18
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cq, fu)
	a = m.M
	if fv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cr = Fn268(m, aZ)
	a = m.M
	if cr == 0 {
		goto E
	}
	z = cr
	goto aj
bd:
	fz = m.Env.PyObject_GetAttr(m, z, cs)
	a = m.M
	O = fz
	goto be
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cu {
		goto ak
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cv
	if cv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = m.G23
	if fA == fB {
		goto bh
	}
	P = 0
	ac = o
	cA = e + 8
	cB = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	cC = 0
	B = Fn261(m, ac, cA, cB, cC)
	a = m.M
	if P == cC {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto an
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	as = 116
	if B == 0 {
		n = as
		goto a
	}
	cL = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[0])))
	fD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	fE = m.Env.PyDict_SetItem(m, fC, fD, B)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if fE < 0 {
		goto at
	}
	if 1073741823 < at {
		goto c
	}
	cM = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
bh:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cw + 1
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cx + 1
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto ao
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	P = a1
	ac = a0
	cA = e + 4
	cB = 3
	goto bi
as:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto ap
	}
	fH = m.G18
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cP, fI)
	a = m.M
	if fJ != 0 {
		goto bl
	}
	n = 120
	goto a
ap:
	cQ = Fn268(m, a2)
	a = m.M
	if cQ != 0 {
		aC = cQ
		goto f
	}
	n = 120
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, bm, gR, c1, b1, b2, c2, gS, gT, c3, gU, c4, gV, c5, b3 int32
	var c6, gW, c7, gX, c8, b4, c9, gY, da, gZ, db, b5, dc, g0, dd, g1 int32
	var de, b6, df, bn, dg, b7, g2, bo, g3, g4, g5, bp, dh, di, b8, dj int32
	var g6, dk, g7, g8, g9, Y, ha, dl, hb, dm, hc, hd, bq, dn, he, b9 int32
	var ca, z, A, cb, cc, Z, do, c, dp, br, hf, hg, hh, bs, dq, dr int32
	var bt, ds, dt, bu, du, dv, bv, dw, dx, bw, dy, dz, dA, dB, hi, hj int32
	var dC, dD, dE, dF, bx, s, k, hk, dG, cd, q, by, ce, B, r, hl int32
	var hm, dH, hn, cf, dI, cg, dJ, dK, ch, ci, dL, dM, ho, hp, hq, dN int32
	var dO, dP, dQ, dR, hr, cj, hs, ay, dS, dT, ht, hu, hv, dU, dV, t int32
	var u, hw, hx, ck, cl, dW, dX, dY, dZ, d0, aa, az, d1, h, d2, d3 int32
	var d4, d5, cm, d6, C, d7, hy, cn, hz, aA, d8, d9, hA, hB, hC, ea int32
	var v, hD, hE, co, cp, eb, ec, ed, ee, ef, ab, aB, eg, d, eh, ei int32
	var ej, ek, bz, g, ac, f, aC, hF, hG, hH, hI, el, em, en, eo, hJ int32
	var hK, hL, hM, hN, hO, hP, ep, eq, er, es, hQ, hR, hS, et, ad, j int32
	var l, n, H, o, eu, cq, ev, hT, hU, i, ew, ex, ey, ez, hV, cr int32
	var hW, aD, eA, eB, hX, hY, hZ, eC, w, h0, h1, cs, ct, eD, eE, eF int32
	var eG, I, ae, eH, eI, h2, J, eJ, e, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, h3, h4, eV, eW, bA, eX, h5, cu, bB, eY, h6, eZ int32
	var cv, e0, e1, aE, h7, h8, h9, ia, cw, e2, e3, e4, ib, ic, id, bC int32
	var e5, bD, e6, cx, e7, e8, cy, e9, fa, aF, aG, aH, fb, fc, cz, p int32
	var fd, fe, ff, ie, ig, bE, af, fg, ih, ag, ii, aI, fh, ij, ik, fi int32
	var fj, fk, fl, fm, fn, K, D, E, fo, fp, fq, fr, fs, ft, il, bF int32
	var fu, fv, fw, fx, fy, fz, im, in, io, ip, ah, fA, fB, fC, iq, fD int32
	var fE, ir, is, it, iu, fF, fG, cA, cB, cC, fH, fI, iv, iw, ix, iy int32
	var iz, bG, bH, bI, cD, L, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var fJ, cE, F, fK, fL, fM, iA, cF, iB, aJ, fN, fO, iC, iD, iE, fP int32
	var x, iF, iG, cG, cH, fQ, fR, fS, fT, fU, aK, as, fV, N, fW, fX int32
	var fY, fZ, iH, cI, iI, iJ, f0, f1, bJ, f2, bK, f3, f4, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, y, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, f5, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, at, au, av, bL, aw, cY, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ax, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, cZ, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var gj, gk, O, P, Q, R, S, T, U, V, W, X, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, G, bV int32
	var gE, gF, bW, gG, gH, bX, gI, gJ, bY, gK, gL, bZ, gM, gN, b0, gO int32
	var gP, bl int32
	var c0, iK, iL, iM int64
	_, _, _, _, _ = g5, hh, ia, id, iz
	gQ = m.G0
	b = gQ - 176
	m.G0 = b
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	bm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gR
	iK = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto k
	}
	if b1 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br + 69865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br + 100125
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+99579, b+48)
	a = m.M
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bw == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	dA = m.G1
	Fn589(m, dA+69822, 109, dA+2522)
	a = m.M
	bl = 0
f:
	m.G0 = b + 176
	return bl
b:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bV == 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gE {
		goto q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gF
	if gF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW == 0 {
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gG {
		goto r
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gH
	if gH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto s
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gI {
		goto s
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gJ
	if gJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto t
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ == 0 {
		goto u
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gM {
		goto u
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gN
	if gN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 == 0 {
		bl = G
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gO {
		bl = G
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gP
	if gP != 0 {
		bl = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bl = G
	goto f
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hi = m.G31
	if dB == hi {
		goto aW
	}
	hj = m.G32
	if dB != hj {
		goto aX
	}
aW:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dC <= 1073741823 {
		goto aY
	}
	cd = 0
	q = Z
	by = 0
ae:
	ce = b + 116
	B = cd
	r = 0
af:
	if by != 0 {
		goto aZ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G31
	dH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hl != hm {
		goto a0
	}
	if dH <= B {
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(hn+B<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dI < 1073741824 {
		dK = dI
		ch = cf
		goto ag
	}
	ci = cf
ah:
	cE = B + 1
	F = ci
a1:
	if r == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	fM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16])))
	cF = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[17])))
	iB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cF, iB)
	a = m.M
	if aJ == 0 {
		goto a2
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fN {
		x = aJ
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fN + 1
	x = aJ
ai:
	iF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iG = m.G23
	if iF == iG {
		goto a3
	}
	fU = -2147483647
	aK = x
	as = 0
	fV = ce
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	N = Fn599(m, aK, fV, fU)
	a = m.M
	if as == 0 {
		goto w
	}
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto w
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto aj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	if N == 0 {
		bJ = F
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iH <= cI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cI + 1
	iI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cI<<2))) = N
	B = cE
	r = F
	goto af
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	do = 0
	c = m.Env.PyList_New(m, do)
	a = m.M
	if c != 0 {
		goto aV
	}
	dp = m.G1
	Fn589(m, dp+69822, 137, dp+2522)
	a = m.M
	G = do
	goto b
ac:
	if l2 != 1 {
		goto aU
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	g6 = m.G9
	dk = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dk {
		goto a7
	}
	g7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(g7))) = dk + 1
a7:
	g8 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g8
	g9 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(g9)))
	if Y < 1073741824 {
		goto a8
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ha
a9:
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hb
ak:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	bq = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	he = m.G9
	b9 = m.G5
	ca = he
	z = b9
	A = b9
	cb = b9
	cc = bq
	goto x
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bp == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto e
ad:
	gS = m.G1
	gT = Fn729(m, l3, l1+l2<<2, b+112, b+144, l2, b1, gS+69865)
	a = m.M
	if gT < 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c3 != 0 {
		b3 = c3
		goto bb
	}
	gU = m.G9
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c4 {
		goto bc
	}
	gV = m.G9
	*(*int32)(unsafe.Add(a, uint32(gV))) = c4 + 1
bc:
	c5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	b3 = c5
bb:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 != 0 {
		b4 = c6
		goto bd
	}
	gW = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < c7 {
		goto be
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = c7 + 1
be:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	b4 = c8
bd:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c9 != 0 {
		b5 = c9
		goto bf
	}
	gY = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < da {
		goto bg
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = da + 1
bg:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	b5 = db
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dc != 0 {
		b6 = dc
		goto bh
	}
	g0 = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < dd {
		goto bi
	}
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g1))) = dd + 1
bi:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	b6 = de
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if df != 0 {
		b7 = df
		goto bj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	b7 = bn
bj:
	if l2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if g2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 69865
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 100125
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bo+99579, b+80)
	a = m.M
	goto k
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c2 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	goto ad
bm:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	if 1073741821 < Y {
		goto ak
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = Y + 3
	goto ak
a8:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	if Y != 1073741823 {
		goto bm
	}
	goto a9
i:
	if Q == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gs {
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gt
	if gt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gu {
		goto C
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gv
	if gv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gw {
		goto D
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gx
	if gx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if V == 0 {
		goto E
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto E
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if W == 0 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto F
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if X == 0 {
		G = O
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		G = O
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gD
	if gD != 0 {
		G = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = O
	goto b
G:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gj {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gk
	if gk != 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	O = bb
	P = bc
	Q = bd
	R = be
	S = bf
	T = bg
	U = bh
	V = bi
	W = bj
	X = bk
	goto i
H:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto al
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if av == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	if at == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	if aw == 0 {
		goto K
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto K
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto L
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	if ax == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	gi = m.G1
	Fn589(m, gi+69822, cY, gi+2522)
	a = m.M
	cZ = 0
	if bM == cZ {
		O = cZ
		P = bL
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = bU
		goto i
	}
	ba = bM
	bb = cZ
	bc = bL
	bd = bN
	be = bO
	bf = bP
	bg = bQ
	bh = bR
	bi = bS
	bj = bT
	bk = bU
	goto G
N:
	at = cJ
	au = cK
	av = cL
	bL = cM
	aw = cN
	cY = cO
	bM = cP
	bN = cQ
	bO = cR
	bP = cS
	bQ = cT
	bR = cU
	bS = cV
	bT = cW
	bU = cX
	ax = 0
	goto H
c:
	f5 = 0
	cJ = aX
	cK = f5
	cL = aY
	cM = aZ
	cN = f5
	cO = a0
	cP = a1
	cQ = a2
	cR = a3
	cS = a4
	cT = a5
	cU = a6
	cV = a7
	cW = a8
	cX = a9
	goto N
O:
	y = 0
	aX = f2
	aY = q
	aZ = y
	a0 = 137
	a1 = 0
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
	a8 = y
	a9 = y
	goto c
d:
	aX = 0
	aY = aL
	aZ = aM
	a0 = aN
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	goto c
aX:
	dE = 137
	dF = 0
	bx = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if bx != 0 {
		goto bn
	}
	s = 0
	aL = s
	aM = s
	aN = dE
	aO = dF
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	aW = s
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC + 1
	dD = 0
	cd = dD
	q = Z
	by = dD
	goto ae
bn:
	k = 0
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if dG == k {
		at = k
		au = k
		av = bx
		bL = k
		aw = k
		cY = dE
		bM = dF
		bN = k
		bO = k
		bP = k
		bQ = k
		bR = k
		bS = k
		bT = k
		bU = k
		ax = k
		goto H
	}
	cd = -1
	q = bx
	by = dG
	goto ae
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f3 {
		goto O
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f4
	if f4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto O
h:
	f2 = 0
	bK = bJ
	goto am
a:
	fJ = m.G1
	Fn589(m, fJ+69822, ai, fJ+2522)
	a = m.M
	ba = c
	bb = 0
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	goto G
bo:
	d7 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[16])))
	cn = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[18])))
	hz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hy, cn, hz)
	a = m.M
	if aA == 0 {
		goto bp
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		v = aA
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8 + 1
	v = aA
an:
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hE = m.G23
	if hD == hE {
		goto bq
	}
	ef = -2147483647
	ab = 0
	aB = v
	eg = ce
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = Fn599(m, aB, eg, ef)
	a = m.M
	if ab == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	bz = 0
	if d == bz {
		cD = bz
		goto Q
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bs
	}
	ac = 0
	ai = 140
	aj = ac
	ak = h
	al = d
	am = ac
	an = ac
	ao = ac
	ap = ac
	aq = ac
	ar = bz
	goto a
ap:
	C = 0
	ai = 138
	aj = C
	ak = C
	al = C
	am = C
	an = C
	ao = C
	ap = C
	aq = C
	ar = d6
	goto a
R:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = m.G23
	if hw == hx {
		goto bt
	}
	d0 = -2147483647
	aa = 0
	az = u
	d1 = ce
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	h = Fn599(m, az, d1, d0)
	a = m.M
	if aa == 0 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	cm = 0
	if h != 0 {
		goto bo
	}
	d6 = cm
	goto ap
ar:
	d6 = 0
	goto ap
bv:
	dV = 0
	if r == dV {
		goto bw
	}
	bJ = r
	goto h
g:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if r == 0 {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dR = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[16])))
	cj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[19])))
	hs = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hr, cj, hs)
	a = m.M
	if ay == 0 {
		goto bx
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		u = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS + 1
	u = ay
	goto R
aZ:
	dL = m.T0[by].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dL != 0 {
		cE = B
		F = dL
		goto a1
	}
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto g
	}
	ho = m.G27
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = Fn614(m, dM, hp)
	a = m.M
	if hq == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(ch))) = dK + 1
	ci = ch
	goto ah
a0:
	if dH <= B {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q+16+B<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dJ {
		ci = cg
		goto ah
	}
	dK = dJ
	ch = cg
	goto ag
bx:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto by
	}
	ht = m.G18
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dT, hu)
	a = m.M
	if hv == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dU = Fn592(m, cj)
	a = m.M
	if dU != 0 {
		u = dU
		goto R
	}
	goto ar
bw:
	t = 0
	aL = q
	aM = t
	aN = 137
	aO = dV
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	aW = t
	goto d
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dW + 1
bz:
	dX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dX + 1
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto at
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	d0 = 2
	aa = cl
	az = ck
	d1 = b + 112
	goto bu
Q:
	L = 0
	ai = 139
	aj = L
	ak = h
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = cD
	goto a
bp:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto bB
	}
	hA = m.G18
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, d9, hB)
	a = m.M
	if hC == 0 {
		cD = cm
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	ea = Fn592(m, cn)
	a = m.M
	if ea == 0 {
		cD = cm
		goto Q
	}
	v = ea
	goto an
bq:
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eb {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eb + 1
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ec {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ec + 1
bD:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ef = 2
	ab = cp
	aB = co
	eg = b + 112
	goto br
bs:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		aC = 0
		ai = 141
		aj = aC
		ak = h
		al = d
		am = g
		an = aC
		ao = aC
		ap = aC
		aq = aC
		ar = bz
		goto a
	}
	hF = m.G9
	if z == hF {
		goto av
	}
	hG = m.G10
	if z == hG {
		goto av
	}
	hH = m.G5
	if z != hH {
		goto bE
	}
av:
	hI = m.G9
	en = base.B2i32(z == hI)
bF:
	if en == 0 {
		goto aw
	}
	eo = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[20])))
	hL = m.Env.PyDict_SetItem(m, f, hK, z)
	a = m.M
	if eo <= hL {
		goto aw
	}
	bG = 143
	bH = eo
U:
	bI = 0
	ai = bG
	aj = bI
	ak = h
	al = d
	am = g
	an = f
	ao = bI
	ap = bI
	aq = bI
	ar = bH
	goto a
bE:
	el = 0
	em = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if el <= em {
		en = em
		goto bF
	}
	bG = 142
	bH = el
	goto U
aw:
	hM = m.G9
	if A == hM {
		goto ax
	}
	hN = m.G10
	if A == hN {
		goto ax
	}
	hO = m.G5
	if A != hO {
		goto bG
	}
ax:
	hP = m.G9
	er = base.B2i32(A == hP)
bH:
	if er == 0 {
		goto ay
	}
	es = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[21])))
	hS = m.Env.PyDict_SetItem(m, f, hR, A)
	a = m.M
	if es <= hS {
		goto ay
	}
	bG = 145
	bH = es
	goto U
bG:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ep <= eq {
		er = eq
		goto bH
	}
	bG = 144
	bH = ep
	goto U
ay:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bI:
	ad = 0
	j = ad
	l = ad
	n = ad
	H = ad
	o = ad
	eu = -1
	cq = ad
bJ:
	ev = eu + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= ev {
		goto bK
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(hU+cq)))
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ew {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + 1
bL:
	if H == 0 {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	ez = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[16])))
	cr = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[22])))
	hW = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hV, cr, hW)
	a = m.M
	if aD == 0 {
		goto bM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		w = aD
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA + 1
	w = aD
az:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h1 = m.G23
	if h0 == h1 {
		goto bN
	}
	I = 0
	ae = w
	eH = -2147483647
	eI = b + 112 | 4
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	h2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[23])))
	if J == 0 {
		eR = I
		eS = ae
		goto bP
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ + 1
bQ:
	e = m.Env.PyObject_Vectorcall(m, ae, eI, eH, J)
	a = m.M
	if I == 0 {
		goto W
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto W
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eO {
		goto aB
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eP
	if eP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if e != 0 {
		goto bR
	}
	eQ = 0
	eR = eQ
	eS = eQ
bP:
	eT = 0
	cJ = eR
	cK = eS
	cL = eT
	cM = i
	cN = eT
	cO = 147
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aC:
	aL = 0
	aM = i
	aN = 147
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = n
	aU = o
	aV = l
	aW = j
	goto d
X:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aD:
	iv = Fn738(m)
	a = m.M
	if iv != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	iw = m.G1
	ix = m.G26
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, iw+42843, b+32)
	a = m.M
bS:
	cJ = 0
	cK = af
	cL = 0
	cM = i
	cN = cC
	cO = cz
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aE:
	aL = 0
	aM = i
	aN = fG
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = j
	goto d
bK:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto aF
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	ir = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ir == 0 {
		goto aG
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[24])))
	iu = m.Env.PyDict_SetItem(m, f, it, g)
	a = m.M
	if 0 <= iu {
		goto aG
	}
	ai = 158
	aj = H
	ak = h
	al = d
	am = g
	an = f
	ao = n
	ap = o
	aq = l
	ar = j
	goto a
bT:
	aL = fC
	aM = i
	aN = 156
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = ah
	goto d
bM:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bU
	}
	hX = m.G18
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, eB, hY)
	a = m.M
	if hZ == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	eC = Fn592(m, cr)
	a = m.M
	if eC == 0 {
		goto aC
	}
	w = eC
	goto az
bN:
	cs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eD + 1
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eE + 1
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	I = ct
	ae = cs
	eH = 2
	eI = b + 112
	goto bO
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h3 = m.G32
	if eU == h3 {
		goto bX
	}
	h4 = m.G31
	if eU != h4 {
		goto bY
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV != 3 {
		aE = eV
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eX {
		cu = eW
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eX + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = h5
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eY {
		eZ = cu
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eY + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eZ = h6
b0:
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if e0 <= 1073741823 {
		e8 = e0
		cy = cv
		e9 = bA
		fa = bB
		goto aJ
	}
	aF = cv
	aG = bA
	aH = bB
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		K = aF
		D = aG
		E = aH
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc == 0 {
		fk = aF
		fl = aG
		fm = e
		fn = aH
		goto aL
	}
	K = aF
	D = aG
	E = aH
j:
	if n == 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto aa
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	il = m.G1
	bF = Fn737(m, il+837504, g, E)
	a = m.M
	if bF != 0 {
		goto b1
	}
	fG = 154
	goto aE
aL:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	K = fk
	D = fl
	E = fn
	goto j
b2:
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ig)+112))
	af = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if af != 0 {
		goto b3
	}
	fg = 0
	cA = fg
	cB = ie + 20997
	cC = fg
	goto X
aN:
	aX = 0
	aY = e
	aZ = i
	a0 = fd
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
bY:
	cz = 147
	p = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if p != 0 {
		goto b2
	}
	fd = cz
	goto aN
aJ:
	*(*int32)(unsafe.Add(a, uint32(cy))) = e8 + 1
	aF = cy
	aG = e9
	aH = fa
	goto aK
b4:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
b5:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = e6 + 1
b6:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741824 <= e7 {
		aF = cx
		aG = bC
		aH = bD
		goto aK
	}
	e8 = e7
	cy = cx
	e9 = bC
	fa = bD
	goto aJ
aI:
	if aE < 4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	h7 = m.G1
	h8 = m.G26
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, h7+99663, b)
	a = m.M
	fd = 147
	goto aN
bX:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e1 == 3 {
		goto b4
	}
	aE = e1
	goto aI
b7:
	cw = 0
	e2 = 147
	if !(cw <= aE) {
		aX = cw
		aY = e
		aZ = i
		a0 = e2
		a1 = c
		a2 = h
		a3 = d
		a4 = g
		a5 = f
		a6 = n
		a7 = o
		a8 = l
		a9 = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	e3 = m.G1
	if aE == 1 {
		goto b8
	}
	e4 = 20997
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + e4
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, e3+42843, b+16)
	a = m.M
	aX = cw
	aY = e
	aZ = i
	a0 = e2
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
b8:
	e4 = 100125
	goto b9
b3:
	ih = m.G1
	ag = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		cA = 1
		cB = ih + 100125
		cC = 0
		goto X
	}
	ii = m.G1
	aI = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aI == 0 {
		cA = 2
		cB = ii + 20997
		cC = ag
		goto X
	}
	fh = 0
	ij = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ik = Fn736(m, ij, 3)
	a = m.M
	if !(fh <= ik) {
		at = aI
		au = af
		av = fh
		bL = i
		aw = ag
		cY = cz
		bM = c
		bN = h
		bO = d
		bP = g
		bQ = f
		bR = n
		bS = o
		bT = l
		bU = j
		ax = p
		goto H
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		K = aI
		D = af
		E = ag
		goto j
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		K = aI
		D = af
		E = ag
		goto j
	}
	fk = aI
	fl = af
	fm = p
	fn = ag
	goto aL
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+52))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+56))
	if fy == 0 {
		goto aP
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if fz == 0 {
		goto aP
	}
	im = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	ah = im
aQ:
	if ah != 0 {
		goto ca
	}
	fG = 155
	goto aE
aP:
	if fx == 0 {
		goto cb
	}
	in = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if in != 0 {
		io = Fn593(m, d, i)
		a = m.M
		ah = io
		goto aQ
	}
cb:
	ip = Fn594(m, d, i)
	a = m.M
	ah = ip
	goto aQ
ca:
	if j == 0 {
		goto ab
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto ab
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fC = 0
	iq = m.Env.PyDict_SetItem(m, g, ah, D)
	a = m.M
	if fC <= iq {
		j = ah
		l = K
		n = D
		H = i
		o = E
		eu = ev
		cq = cq + 4
		goto bJ
	}
	goto bT
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fF + 1
cc:
	ba = c
	bb = f
	bc = H
	bd = h
	be = d
	bf = g
	bg = f
	bh = n
	bi = o
	bj = l
	bk = j
	goto G
a2:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cd
	}
	iC = m.G18
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, fO, iD)
	a = m.M
	if iE == 0 {
		bJ = F
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	fP = Fn592(m, cF)
	a = m.M
	if fP == 0 {
		bJ = F
		goto h
	}
	x = fP
	goto ai
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fQ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fQ + 1
ce:
	fR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fR {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fR + 1
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	fU = 2
	aK = cG
	as = cH
	fV = b + 112
	goto a4
a5:
	iJ = m.Env.PyList_Append(m, c, N)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	if iJ == 0 {
		B = cE
		r = F
		goto af
	}
	f2 = N
	bK = F
	goto am
}
func Fn1510(m *base.Module) int32 {
	a := m.M
	var bH, b, au, c, X, bI, bJ, bK, bL, bM, av, Y, bN, bO, bP, bQ int32
	var bR, aw, C, bS, bT, bU, bV, bW, bX, ax, j, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ay, q, b7, b8, b9, ca, cb, cc, cd, az, D, ce int32
	var cf, cg, ch, ci, cj, aA, E, ck, cl, cm, cn, co, cp, aB, Z, cq int32
	var cr, cs, ct, cu, aC, F, cv, cw, cx, cy, cz, cA, aD, h, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, aE, G, cL, cM, cN, cO, cP, cQ int32
	var aF, aa, cR, cS, cT, cU, cV, aG, r, cW, cX, cY, cZ, c0, c1, c2 int32
	var aH, H, c3, c4, c5, c6, c7, c8, aI, I, c9, da, db, dc, dd, de int32
	var aJ, aK, aq, df, dg, dh, di, aL, ab, dj, dk, dl, dm, dn, aM, k int32
	var do, dp, dq, dr, ds, dt, du, dv, aN, o, dw, dx, dy, dz, dA, dB int32
	var dC, dD, aO, J, dE, dF, dG, dH, dI, aP, d, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aQ, s, d7, d8, d9, ea, eb, ec, ed, aR, K, ee, aS int32
	var ef, eg, eh, ei, aT, L, ej, ek, el, em, en, eo, aU, l, ep, eq int32
	var er, es, et, eu, ev, ew, aV, ac, ex, ey, ez, eA, eB, aW, n, eC int32
	var eD, aX, eE, eF, eG, eH, eI, eJ, aY, ad, eK, eL, eM, eN, eO, aZ int32
	var t, eP, eQ, a0, eR, eS, eT, eU, a1, ae, eV, eW, eX, eY, eZ, a2 int32
	var af, e0, e1, e2, e3, e4, a3, N, e5, e6, e7, e8, e9, fa, a4, u int32
	var fb, fc, fd, fe, ff, fg, fh, a5, v, fi, fj, fk, fl, fm, fn, fo int32
	var a6, ag, fp, fq, fr, fs, ft, a7, ah, fu, fv, fw, fx, fy, a8, O int32
	var fz, fA, fB, fC, fD, fE, a9, P, fF, ba, fG, fH, fI, fJ, bb, Q int32
	var fK, fL, fM, fN, fO, fP, bc, R, fQ, fR, fS, fT, fU, fV, bd, ai int32
	var fW, fX, fY, fZ, f0, be, aj, f1, f2, f3, f4, f5, bf, w, f6, f7 int32
	var f8, f9, ga, gb, gc, bg, S, gd, ge, gf, gg, gh, gi, bh, T, gj int32
	var gk, gl, gm, gn, gp, bi, x, gq, gr, gs, gt, gu, gv, gw, bj, f int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bk, g, gI, gJ, gK int32
	var gL, ar, gM, gN, gO, gP, gQ, bl, U, gR, gS, gT, gU, gV, gW, bm int32
	var V, gX, gY, gZ, g0, g1, g2, bn, ak, g3, g4, g5, g6, g7, bo, al int32
	var g8, g9, ha, hb, hc, bp, y, hd, he, hf, hg, hh, hi, hj, bq, z int32
	var hk, hl, hm, hn, ho, hp, hq, br, A, hr, hs, ht, hu, hv, hw, hx int32
	var bs, am, hy, hz, hA, hB, bt, an, hC, hD, hE, hF, hG, bu, ao, hH int32
	var hI, hJ, hK, hL, bv, p, hM, hN, hO, hP, hQ, hR, hS, hT, bw, W int32
	var hU, hV, hW, hX, hY, hZ, bx, B, h0, h1, h2, h3, h4, h5, h6, by int32
	var e, h7, h8, h9, ia, ib, ic, id, ie, bz, ig, ih, ii, ij, bA, i int32
	var ik, il, im, in, io, ip, iq, ir, is, it, bB, bC, bD, as, bE, at int32
	var bF, bG, ap int32
	var iu, iv, iw, ix, iy, iz int64
	bH = m.G0
	b = bH - 336
	m.G0 = b
	au = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ap = au
		goto b
	}
	X = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	bM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	av = Fn1536(m, b+252, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30]))) = av
	if av == 0 {
		goto a
	}
	Y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	aw = Fn1536(m, b+248, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34]))) = aw
	if aw == 0 {
		goto a
	}
	C = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	ax = Fn1536(m, b+244, b+256, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	ay = Fn1536(m, b+240, b+256, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = ay
	if ay == 0 {
		goto a
	}
	q = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	az = Fn1536(m, b+236, b+256, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53]))) = az
	if az == 0 {
		goto a
	}
	D = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	aA = Fn1536(m, b+232, b+256, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	aB = Fn1536(m, b+228, b+256, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62]))) = aB
	if aB == 0 {
		goto a
	}
	Z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	aC = Fn1536(m, b+224, b+256, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66]))) = aC
	if aC == 0 {
		goto a
	}
	F = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	aD = Fn1536(m, b+220, b+256, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aE = Fn1536(m, b+216, b+256, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = aE
	if aE == 0 {
		goto a
	}
	G = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	aF = Fn1536(m, b+212, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85]))) = aF
	if aF == 0 {
		goto a
	}
	aa = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	aG = Fn1536(m, b+208, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89]))) = aG
	if aG == 0 {
		goto a
	}
	r = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	aH = Fn1536(m, b+204, b+256, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96]))) = aH
	if aH == 0 {
		goto a
	}
	H = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	aI = Fn1536(m, b+200, b+256, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102]))) = aI
	if aI == 0 {
		goto a
	}
	I = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = da
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	aJ = Fn1536(m, b+196, b+256, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aK
	aq = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[109])))
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	aL = Fn1536(m, b+192, b+256, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[111]))) = aL
	if aL == aK {
		goto a
	}
	ab = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	aM = Fn1536(m, b+188, b+256, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116]))) = aM
	if aM == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	iu = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iu
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	aN = Fn1536(m, b+184, b+256, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123]))) = aN
	if aN == 0 {
		goto a
	}
	o = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	aO = Fn1536(m, b+180, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	iv = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iv
	dE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	dH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	aP = Fn1536(m, b+176, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134]))) = aP
	if aP == 0 {
		goto a
	}
	d = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	aQ = Fn1536(m, b+172, b+256, d5, d4, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	aR = Fn1536(m, b+168, b+256, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163]))) = aR
	if aR == 0 {
		goto a
	}
	K = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ee
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aS
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[166])))
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[167])))
	aT = Fn1536(m, b+164, b+256, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[168]))) = aT
	if aT == 0 {
		goto a
	}
	L = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	aU = Fn1536(m, b+160, b+256, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173]))) = aU
	if aU == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eq
	iw = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iw
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	aV = Fn1536(m, b+156, b+256, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))) = aV
	if aV == 0 {
		goto a
	}
	ac = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[183])))
	eB = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	aW = Fn1536(m, b+152, b+256, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185]))) = aW
	if aW == 0 {
		goto a
	}
	n = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eD
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aX
	eE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	aY = Fn1536(m, b+148, b+256, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190]))) = aY
	if aY == 0 {
		goto a
	}
	ad = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[27])))
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[192])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[193])))
	aZ = Fn1536(m, b+144, b+256, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[194]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eQ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a0
	eR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	eT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	eU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	a1 = Fn1536(m, b+140, b+256, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199]))) = a1
	if a1 == 0 {
		goto a
	}
	ae = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[27])))
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	a2 = Fn1536(m, b+136, b+256, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203]))) = a2
	if a2 == 0 {
		goto a
	}
	af = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[205])))
	a3 = Fn1536(m, b+132, b+256, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	a4 = Fn1536(m, b+128, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	fh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	a5 = Fn1536(m, b+124, b+256, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215]))) = a5
	if a5 == 0 {
		goto a
	}
	v = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[218])))
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219])))
	a6 = Fn1536(m, b+120, b+256, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220]))) = a6
	if a6 == 0 {
		goto a
	}
	ag = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[27])))
	fs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[222])))
	ft = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[223])))
	a7 = Fn1536(m, b+116, b+256, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[224]))) = a7
	if a7 == 0 {
		goto a
	}
	ah = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[226])))
	fy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[227])))
	a8 = Fn1536(m, b+112, b+256, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[228]))) = a8
	if a8 == 0 {
		goto a
	}
	O = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	fD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	fE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[230])))
	a9 = Fn1536(m, b+108, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[231]))) = a9
	if a9 == 0 {
		goto a
	}
	P = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ba
	fG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[233])))
	fJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[234])))
	bb = Fn1536(m, b+104, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[235]))) = bb
	if bb == 0 {
		goto a
	}
	Q = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	fO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[238])))
	fP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[239])))
	bc = Fn1536(m, b+100, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[240]))) = bc
	if bc == 0 {
		goto a
	}
	R = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	fU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[243])))
	fV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244])))
	bd = Fn1536(m, b+96, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245]))) = bd
	if bd == 0 {
		goto a
	}
	ai = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[188])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[247])))
	be = Fn1536(m, b+92, b+256, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[248]))) = be
	if be == 0 {
		goto a
	}
	aj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[192])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[250])))
	bf = Fn1536(m, b+88, b+256, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[251]))) = bf
	if bf == 0 {
		goto a
	}
	w = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	gb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[208])))
	gc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[253])))
	bg = Fn1536(m, b+84, b+256, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[254]))) = bg
	if bg == 0 {
		goto a
	}
	S = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	gh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[256])))
	gi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[257])))
	bh = Fn1536(m, b+80, b+256, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[258]))) = bh
	if bh == 0 {
		goto a
	}
	T = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	gn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[260])))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[261])))
	bi = Fn1536(m, b+76, b+256, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[262]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	bj = Fn1536(m, b+72, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gD
	ix = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = ix
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	bk = Fn1536(m, b+68, b+256, gG, gF, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))) = bk
	if bk == 0 {
		goto a
	}
	g = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gL
	iy = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iy
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ar
	gM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	gP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	bl = Fn1536(m, b+64, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283]))) = bl
	if bl == 0 {
		goto a
	}
	U = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	gV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[285])))
	gW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[286])))
	bm = Fn1536(m, b+60, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[287]))) = bm
	if bm == 0 {
		goto a
	}
	V = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	g1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[289])))
	g2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[290])))
	bn = Fn1536(m, b+56, b+256, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[291]))) = bn
	if bn == 0 {
		goto a
	}
	ak = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[294])))
	bo = Fn1536(m, b+52, b+256, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[295]))) = bo
	if bo == 0 {
		goto a
	}
	al = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
	hb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[188])))
	hc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[297])))
	bp = Fn1536(m, b+48, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[298]))) = bp
	if bp == 0 {
		goto a
	}
	y = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	hj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	bq = Fn1536(m, b+44, b+256, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301]))) = bq
	if bq == 0 {
		goto a
	}
	z = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	hp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[305])))
	hq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[306])))
	br = Fn1536(m, b+40, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[307]))) = br
	if br == 0 {
		goto a
	}
	A = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[311])))
	bs = Fn1536(m, b+36, b+256, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[312]))) = bs
	if bs == 0 {
		goto a
	}
	am = m.G1
	iz = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iz
	hy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[27])))
	hA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[314])))
	hB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[315])))
	bt = Fn1536(m, b+32, b+256, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[316]))) = bt
	if bt == 0 {
		goto a
	}
	an = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27])))
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[318])))
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[319])))
	bu = Fn1536(m, b+28, b+256, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[320]))) = bu
	if bu == 0 {
		goto a
	}
	ao = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	hK = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[322])))
	hL = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[323])))
	bv = Fn1536(m, b+24, b+256, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[324]))) = bv
	if bv == 0 {
		goto a
	}
	p = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[330])))
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	bw = Fn1536(m, b+20, b+256, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332]))) = bw
	if bw == 0 {
		goto a
	}
	W = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	hY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[335])))
	hZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[336])))
	bx = Fn1536(m, b+16, b+256, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[337]))) = bx
	if bx == 0 {
		goto a
	}
	B = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[342])))
	h6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[343])))
	by = Fn1536(m, b+12, b+256, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[344]))) = by
	if by == 0 {
		goto a
	}
	e = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ie
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bz
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	bA = Fn1536(m, b+8, b+256, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354]))) = bA
	if bA == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359])))
	bB = Fn1536(m, b+4, b+256, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360]))) = bB
	if bB == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		ap = 0
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	as = 0
	if bD == as {
		bG = as
		goto c
	}
	ap = as
b:
	m.G0 = b + 336
	return ap
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ap = bG
	goto b
a:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		ap = au
		goto b
	}
	at = -1
	bF = bE + at
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		ap = at
		goto b
	}
	bG = at
	goto c
}
func Fn2234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, hD, c, hE, hF, r, dG, aL, hG, hH, j, dH, hI, cn, hJ, as int32
	var co, cp, cq, dI, hK, hL, f, aM, dJ, dK, al, hM, hN, aN, hO, hP int32
	var e, dL, dM, cr, hQ, hR, dN, hS, at, hT, hU, b, dO, dP, dQ, bC int32
	var aO, dR, dS, dT, d, dU, hV, hW, hX, dV, hY, hZ, h0, dW, h1, h2 int32
	var h3, dX, h4, h5, h6, dY, h7, h8, h9, dZ, ia, ib, ic, d0, id, ie int32
	var ig, cs, g, ih, d1, ii, d2, ij, ik, w, d3, ct, il, im, v, d4 int32
	var cu, d5, d6, d7, d8, in, io, d9, ea, eb, ec, ed, bD, ee, ef, eg int32
	var eh, ei, ej, ek, aP, ip, el, em, iq, cv, bE, bF, bG, en, bH, aQ int32
	var p, eo, ep, i, y, h, ir, is, eq, it, cw, er, cx, es, et, cy int32
	var cz, eu, ev, iu, iv, iw, ew, ex, ey, ix, iy, aR, iz, iA, aS, aT int32
	var ez, eA, cA, cB, eB, eC, am, bI, bJ, aU, aj, eD, eE, eF, eG, iB int32
	var eH, iC, eI, iD, iE, an, cC, eJ, eK, z, bK, eL, eM, aV, eN, eO int32
	var eP, eQ, cD, iF, iG, n, eR, cE, eS, eT, eU, eV, iH, iI, cF, A int32
	var eW, eX, cG, iJ, iK, iL, iM, eY, eZ, e0, e1, e2, e3, cH, iN, iO int32
	var B, e4, e5, iP, iQ, iR, iS, e6, e7, e8, e9, fa, fb, iT, iU, fc int32
	var fd, fe, iV, cI, ff, iW, iX, u, l, bL, iY, iZ, au, fg, i0, i1 int32
	var i2, fh, fi, i3, i4, av, fj, i5, i6, i7, fk, fl, fm, i8, i9, ja int32
	var q, jb, jc, jd, je, fn, fo, fp, ao, fq, jf, fr, jg, fs, jh, ji int32
	var E, aW, cJ, x, ft, jj, jk, jl, fu, fv, fw, fx, jm, jn, ak, jo int32
	var fy, jp, fz, jq, jr, ap, fA, fB, fC, cK, js, jt, ju, fD, fE, fF int32
	var cL, jv, jw, aw, fG, fH, fI, jx, jy, jz, fJ, fK, jA, jB, ax, fL int32
	var jC, jD, jE, fM, fN, cM, jF, jG, jH, ay, az, fO, fP, jI, jJ, fQ int32
	var fR, fS, fT, bM, bN, bO, cN, cO, cP, aX, aY, fU, fV, fW, fX, cQ int32
	var cR, aZ, o, fY, fZ, jK, f0, jL, f1, jM, jN, F, f2, jO, jP, a0 int32
	var jQ, jR, jS, jT, a1, jU, jV, f3, f4, jW, jX, jY, jZ, j0, k, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, cS, j1, gd, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, bP, C, kd, ge, ke, gf, kf, kg, s, cT, kh int32
	var gg, gh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, bQ, gi, kt int32
	var cU, bR, gj, D, ku, kv, gk, kw, kx, gl, gm, gn, gp, gq, G, gr int32
	var gs, gt, gu, gv, gw, gx, bS, gy, ky, kz, gz, gA, gB, gC, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, gD, gE, aq, ar, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, c6, bT, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, gF, gG, di, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, gH, gI, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var gJ, gK, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, dj int32
	var dk, dl, dm, dn, g3, g4, g5, g6, g7, g8, g9, do, dp, dq, dr, ds int32
	var dt, du, dv, ha, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, hb, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, hc, hd int32
	var he, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC int32
	t = 0
	hD = m.G0
	c = hD - 32
	m.G0 = c
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[361])))
	r = Fn2154(m, hF, t, t, t, t)
	a = m.M
	if r != 0 {
		goto aN
	}
	dG = 0
	co = 35
	cp = dG
	cq = dG
L:
	dI = 0
	dj = co
	dk = cp
	dl = cq
	dm = dI
	dn = dI
M:
	g3 = dj
	g4 = dk
	g5 = dl
	g6 = dm
	g7 = dn
	g8 = 0
aO:
	g9 = 0
	do = g3
	dp = g4
	dq = g5
	dr = g6
	ds = g7
	dt = g9
	du = g8
	dv = g9
N:
	ha = 0
	dw = do
	dx = dp
	dy = dq
	dz = dr
	dA = ds
	dB = dt
	dC = du
	dD = dv
	dE = ha
	dF = ha
O:
	hb = 0
	U = c
	V = t
	W = r
	X = dw
	Y = dx
	Z = dy
	aa = dz
	ab = dA
	ac = dB
	ad = dC
	ae = dD
	af = dE
	ag = dF
	ah = hb
	ai = hb
a:
	hc = m.G1
	Fn2157(m, hc+34900, X, hc+2030)
	a = m.M
	hd = U
	he = V
	bq = W
	br = Y
	bs = Z
	bt = aa
	bu = ab
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
	bA = ah
	bB = ai
aP:
	if bq == 0 {
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hf {
		goto m
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hg
	if hg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
m:
	if br == 0 {
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hh {
		goto n
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hi
	if hi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
n:
	if bs == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
o:
	if bt == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	if bu == 0 {
		goto q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hn {
		goto q
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ho
	if ho != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	if bw == 0 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hp {
		goto r
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hq
	if hq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	if bx == 0 {
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto s
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ht {
		goto t
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hu
	if hu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto u
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bz == 0 {
		goto v
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hx {
		goto v
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hy
	if hy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
v:
	if bA == 0 {
		goto w
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hz {
		goto w
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hA
	if hA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
w:
	if bB == 0 {
		goto x
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hB {
		goto x
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hC
	if hC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	m.G0 = hd + 32
	return he
aQ:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[362])))
	f = Fn2155(m, as, hL)
	a = m.M
	if f != 0 {
		goto aR
	}
	dO = 37
	dP = as
	dQ = 0
aS:
	bC = 0
	ee = dO
	ef = dP
	eg = dQ
	eh = bC
	ei = bC
	ej = bC
	ek = bC
aT:
	aP = 0
	a2 = ee
	a3 = ef
	a4 = eg
	a5 = eh
	a6 = ei
	a7 = ej
	a8 = ek
	a9 = aP
	ba = aP
	bb = aP
	bc = aP
	bd = aP
f:
	c6 = a2
	bT = a3
	c7 = a4
	c8 = a5
	c9 = a6
	da = a7
	db = a8
	dc = a9
	dd = ba
	de = bb
	df = bc
	dg = bd
	dh = 0
aU:
	gF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gF {
		goto P
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gG
	if gG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
P:
	di = 0
	if dg == di {
		be = c6
		bf = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		bl = dd
		bm = de
		bn = df
		bo = dh
		bp = di
		goto y
	}
	bU = c6
	bV = c7
	bW = c8
	bX = c9
	bY = da
	bZ = db
	b0 = dc
	b1 = dd
	b2 = de
	b3 = df
	b4 = dg
	b5 = dh
	b6 = di
aV:
	gH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gH {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gI
	if gI != 0 {
		be = bU
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b5
		bp = b6
		goto y
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	be = bU
	bf = bV
	bg = bW
	bh = bX
	bi = bY
	bj = bZ
	bk = b0
	bl = b1
	bm = b2
	bn = b3
	bo = b5
	bp = b6
y:
	if bl == 0 {
		aA = be
		aB = bf
		aC = bg
		aD = bh
		aE = bi
		aF = bj
		aG = bk
		aH = bm
		aI = bn
		aJ = bo
		aK = bp
		goto g
	}
	H = be
	I = bf
	J = bg
	K = bh
	L = bi
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bo
	T = bp
c:
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		aA = H
		aB = I
		aC = J
		aD = K
		aE = L
		aF = N
		aG = O
		aH = Q
		aI = R
		aJ = S
		aK = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aA = H
	aB = I
	aC = J
	aD = K
	aE = L
	aF = N
	aG = O
	aH = Q
	aI = R
	aJ = S
	aK = T
g:
	if aK == 0 {
		U = c
		V = t
		W = r
		X = aA
		Y = j
		Z = f
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		af = aG
		ag = aH
		ah = aI
		ai = aJ
		goto a
	}
	b7 = c
	b8 = t
	b9 = r
	ca = aA
	cb = j
	cc = f
	cd = aB
	ce = aC
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	ck = aI
	cl = aJ
	cm = aK
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gL {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gM
	if gM != 0 {
		U = b7
		V = b8
		W = b9
		X = ca
		Y = cb
		Z = cc
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		goto a
	}
	gN = b7
	gO = b8
	gP = b9
	gQ = ca
	gR = cb
	gS = cc
	gT = cd
	gU = ce
	gV = cf
	gW = cg
	gX = ch
	gY = ci
	gZ = cj
	g0 = ck
	g1 = cl
	g2 = cm
aX:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	U = gN
	V = gO
	W = gP
	X = gQ
	Y = gR
	Z = gS
	aa = gT
	ab = gU
	ac = gV
	ad = gW
	ae = gX
	af = gY
	ag = gZ
	ah = g0
	ai = g1
	goto a
aN:
	aL = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[363])))
	j = Fn2154(m, hH, aL, aL, aL, aL)
	a = m.M
	if j == 0 {
		co = 36
		cp = 0
		cq = aL
		goto L
	}
	dH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	cn = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[364])))
	as = Fn2154(m, hJ, c+20, 1, cn, cn)
	a = m.M
	if as != 0 {
		goto aQ
	}
	co = 37
	cp = j
	cq = cn
	goto L
Q:
	dj = 39
	dk = j
	dl = f
	dm = 0
	dn = al
	goto M
b:
	ar = 0
	a2 = 45
	a3 = d
	a4 = e
	a5 = b
	a6 = ar
	a7 = aq
	a8 = ar
	a9 = ar
	ba = ar
	bb = ar
	bc = ar
	bd = ar
	goto f
R:
	do = 55
	dp = j
	dq = f
	dr = e
	ds = b
	dt = gE
	du = d
	dv = g
	goto N
z:
	gD = 0
	a2 = c0
	a3 = c1
	a4 = e
	a5 = b
	a6 = c2
	a7 = d
	a8 = g
	a9 = c3
	ba = c4
	bb = c5
	bc = gD
	bd = gD
	goto f
h:
	eo = 16
	ep = 0
	i = ep
	y = bH
	h = ep
i:
	if aQ != 0 {
		goto aY
	}
	ir = *(*int32)(unsafe.Add(a, uint32(p)+4))
	is = m.G31
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ir != is {
		goto aZ
	}
	if eq <= y {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(it+y<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(cw)))
	if er < 1073741824 {
		et = er
		cy = cw
		goto S
	}
	cz = cw
T:
	aZ = y + 1
	o = cz
a0:
	if i == 0 {
		goto A
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto A
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	jK = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[365])))
	jL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if f1 == 0 {
		goto a1
	}
	jM = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, o, f0)
	a = m.M
	F = jM
a2:
	if F != 0 {
		goto a3
	}
	cV = 56
	cW = o
	cX = h
	cY = 0
U:
	cZ = 0
	H = cV
	I = e
	J = b
	K = cW
	L = d
	N = g
	O = cX
	P = p
	Q = cY
	R = cZ
	S = cZ
	T = cZ
	goto c
V:
	if 1073741823 < cv {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	en = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		bH = bE
		aQ = bF
		p = bG
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bH = bE
	aQ = bF
	p = bG
	goto h
a4:
	ip = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	if el != 0 {
		goto a5
	}
	em = 0
	c0 = ec
	c1 = v
	c2 = ed
	c3 = em
	c4 = bD
	c5 = em
	goto z
a6:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
	if aO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto W
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dS
	if dS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	dT = 0
	d = m.Env.PySet_New(m, dT)
	a = m.M
	if d != 0 {
		goto a7
	}
	g3 = 45
	g4 = j
	g5 = f
	g6 = e
	g7 = b
	g8 = dT
	goto aO
aR:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
	if aM == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	al = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[366])))
	aN = Fn2154(m, hN, al, al, al, al)
	a = m.M
	if aN == al {
		goto Q
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[367])))
	e = Fn2155(m, aN, hP)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dL {
		goto Y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	if e == 0 {
		goto Q
	}
	cr = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[369])))
	dN = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[370])))
	at = Fn2154(m, hR, c+20, dN, hS, dN)
	a = m.M
	if at == 0 {
		dj = 41
		dk = j
		dl = f
		dm = e
		dn = al
		goto M
	}
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[368])))
	b = Fn2155(m, at, hU)
	a = m.M
	if b != 0 {
		goto a6
	}
	dO = 41
	dP = at
	dQ = e
	goto aS
a7:
	dU = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[371])))
	hX = m.Env.PySet_Add(m, d, hW)
	a = m.M
	if hX < dU {
		aq = dU
		goto b
	}
	dV = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[372])))
	h0 = m.Env.PySet_Add(m, d, hZ)
	a = m.M
	if h0 < dV {
		aq = dV
		goto b
	}
	dW = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[373])))
	h3 = m.Env.PySet_Add(m, d, h2)
	a = m.M
	if h3 < dW {
		aq = dW
		goto b
	}
	dX = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[374])))
	h6 = m.Env.PySet_Add(m, d, h5)
	a = m.M
	if h6 < dX {
		aq = dX
		goto b
	}
	dY = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[375])))
	h9 = m.Env.PySet_Add(m, d, h8)
	a = m.M
	if h9 < dY {
		aq = dY
		goto b
	}
	dZ = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[376])))
	ic = m.Env.PySet_Add(m, d, ib)
	a = m.M
	if ic < dZ {
		aq = dZ
		goto b
	}
	d0 = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[377])))
	ig = m.Env.PySet_Add(m, d, ie)
	a = m.M
	if ig < d0 {
		aq = d0
		goto b
	}
	cs = 0
	g = m.Env.PyList_New(m, cs)
	a = m.M
	if g == 0 {
		do = 53
		dp = j
		dq = f
		dr = e
		ds = b
		dt = cs
		du = d
		dv = 0
		goto N
	}
	ih = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[365])))
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d2 == 0 {
		goto a8
	}
	ij = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, r, d1)
	a = m.M
	w = ij
a9:
	if w == 0 {
		gE = cs
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d3 + 1
ba:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ct
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	v = m.Env.PyObject_VectorcallMethod(m, im, c+20, int32(-2147483647), ct)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		goto D
	}
	cu = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		d6 = cu
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		goto D
	}
	d6 = d5
bb:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if v == 0 {
		gE = ct
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	in = m.G31
	if d8 == in {
		goto bc
	}
	io = m.G32
	if d8 != io {
		goto bd
	}
bc:
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d9 <= 1073741823 {
		goto be
	}
	bH = 0
	aQ = 0
	p = v
	goto h
a8:
	ik = m.Env.PyObject_GetAttr(m, r, d1)
	a = m.M
	w = ik
	goto a9
bd:
	ec = 55
	ed = 0
	bD = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bD != 0 {
		goto a4
	}
	ee = ec
	ef = v
	eg = e
	eh = b
	ei = ed
	ej = d
	ek = g
	goto aT
be:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ea
	eb = 0
	cv = ea
	bE = eb
	bF = eb
	bG = v
	goto V
a5:
	iq = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = iq
	bE = -1
	bF = el
	bG = bD
	goto V
bf:
	cV = gB
	cW = o
	cX = k
	cY = gC
	goto U
j:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ey + 1
bg:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[379])))
	aR = Fn2233(m, iy)
	a = m.M
	if aR == 0 {
		bK = f
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G23
	if iz == iA {
		goto bh
	}
	am = f
	bI = -2147483647
	bJ = c + eo
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	aj = Fn2180(m, am, bJ, bI)
	a = m.M
	Fn2146(m, aU)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eD {
		goto ab
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	if aj == 0 {
		goto ad
	}
	iB = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[380])))
	iC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eI == 0 {
		goto bi
	}
	iD = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, aj, eH)
	a = m.M
	an = iD
bj:
	if an != 0 {
		goto bk
	}
	cC = 0
	b7 = c
	b8 = t
	b9 = r
	ca = 60
	cb = j
	cc = f
	cd = e
	ce = b
	cf = i
	cg = d
	ch = g
	ci = h
	cj = cC
	ck = cC
	cl = cC
	cm = aj
	goto aW
aY:
	eu = m.T0[aQ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eu != 0 {
		aZ = y
		o = eu
		goto a0
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto j
	}
	iu = m.G27
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn2177(m, ev, iv)
	a = m.M
	if iw != 0 {
		goto bl
	}
	cV = 55
	cW = i
	cX = h
	cY = 0
	goto U
S:
	*(*int32)(unsafe.Add(a, uint32(cy))) = et + 1
	cz = cy
	goto T
aZ:
	if eq <= y {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+eo+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < es {
		cz = cx
		goto T
	}
	et = es
	cy = cx
	goto S
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
F:
	dw = cQ
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = cR
	goto O
ad:
	cQ = 60
	cR = 0
	goto F
bm:
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ + 1
bn:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = m.Env.PyObject_VectorcallMethod(m, iG, c+12, int32(-2147483647), cD)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eR {
		goto G
	}
	cE = eR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		eT = cE
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS
bo:
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if n != 0 {
		goto bp
	}
	cQ = 60
	cR = cD
	goto F
aa:
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eL {
		goto ad
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM
	aV = 0
	eN = 60
	if eM == aV {
		gN = c
		gO = t
		gP = r
		gQ = eN
		gR = j
		gS = f
		gT = e
		gU = b
		gV = i
		gW = d
		gX = g
		gY = h
		gZ = aV
		g0 = aV
		g1 = aV
		g2 = bK
		goto aX
	}
	cQ = eN
	cR = aV
	goto F
bh:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
br:
	cA = 2
	cB = c + 12
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eC
	if eC != 0 {
		am = aS
		bI = cA
		bJ = cB
		aU = aT
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = aS
	bI = cA
	bJ = cB
	aU = aT
	goto E
bi:
	iE = m.Env.PyObject_GetAttr(m, aj, eH)
	a = m.M
	an = iE
	goto bj
bk:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	z = Fn2235(m, an, 1)
	a = m.M
	if z != 0 {
		goto bm
	}
	bK = an
	goto aa
bp:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	cF = 0
	A = m.Env.PyObject_VectorcallMethod(m, iI, c+12, int32(-2147483646), cF)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cG = 62
	if A == 0 {
		U = c
		V = t
		W = r
		X = cG
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = 0
		ai = cF
		goto a
	}
	iJ = m.G9
	if A == iJ {
		goto ah
	}
	iK = m.G10
	if A == iK {
		goto ah
	}
	iL = m.G5
	if A != iL {
		goto bt
	}
ah:
	iM = m.G9
	e0 = base.B2i32(A == iM)
bu:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e1 {
		goto ai
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	if e0 == 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e3 + 1
bv:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cH
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	B = m.Env.PyObject_VectorcallMethod(m, iO, c+12, int32(-2147483647), cH)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e4 {
		goto ak
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	if e5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if B != 0 {
		goto bw
	}
	U = c
	V = t
	W = r
	X = cG
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = cH
	ai = 0
	goto a
al:
	aA = 62
	aB = e
	aC = b
	aD = i
	aE = d
	aF = g
	aG = h
	aH = n
	aI = fW
	aJ = 0
	aK = fX
	goto g
bt:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eZ < eY {
		fW = eY
		fX = A
		goto al
	}
	e0 = eZ
	goto bu
H:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto bx
	}
	U = c
	V = t
	W = r
	X = 66
	Y = j
	Z = f
	aa = e
	ab = b
	ac = i
	ad = d
	ae = g
	af = h
	ag = n
	ah = u
	ai = cF
	goto a
aj:
	iV = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[384])))
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		u = cI
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ff + 1
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[384])))
	u = iX
	goto H
bw:
	iP = m.G9
	if B == iP {
		goto am
	}
	iQ = m.G10
	if B == iQ {
		goto am
	}
	iR = m.G5
	if B != iR {
		goto by
	}
am:
	iS = m.G9
	e8 = base.B2i32(B == iS)
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if e8 == 0 {
		goto aj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fc = m.Env.PyObject_VectorcallMethod(m, iU, c+12, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	if fc != 0 {
		u = fc
		goto H
	}
	dw = cG
	dx = j
	dy = f
	dz = e
	dA = b
	dB = i
	dC = d
	dD = g
	dE = h
	dF = n
	goto O
by:
	e6 = 0
	e7 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if e7 < e6 {
		fW = e6
		fX = B
		goto al
	}
	e8 = e7
	goto bz
bx:
	bL = 66
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[386])))
	au = Fn2233(m, iZ)
	a = m.M
	if au != 0 {
		goto bB
	}
	aX = bL
	aY = 0
k:
	fU = aX
	fV = aY
bC:
	H = fU
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = 0
	T = fV
	goto c
bB:
	fg = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[387])))
	i2 = m.Env.PyDict_SetItem(m, l, i1, au)
	a = m.M
	if i2 < fg {
		cN = bL
		cO = fg
		cP = au
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[388])))
	av = Fn2233(m, i4)
	a = m.M
	if av != 0 {
		goto bD
	}
	aX = 67
	aY = 0
	goto k
I:
	H = cN
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = cO
	T = cP
	goto c
bD:
	fj = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[389])))
	i7 = m.Env.PyDict_SetItem(m, l, i6, av)
	a = m.M
	if i7 < fj {
		cN = bL
		cO = fj
		cP = av
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	fm = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[390])))
	ja = m.G5
	q = Fn2236(m, e, i9, ja)
	a = m.M
	if q == fm {
		goto ar
	}
	jb = m.G9
	if q == jb {
		goto as
	}
	jc = m.G10
	if q == jc {
		goto as
	}
	jd = m.G5
	if q != jd {
		goto bE
	}
as:
	je = m.G9
	fp = base.B2i32(q == je)
bF:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if fp != 0 {
		goto bG
	}
	if 1073741823 < ao {
		goto at
	}
	fq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fq
	if fq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	jf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[391])))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if fs == 0 {
		goto bH
	}
	jh = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, e, fr)
	a = m.M
	E = jh
bI:
	if E == 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	if aW == 1073741823 {
		x = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW == 0 {
		cJ = E
		goto au
	}
	x = E
d:
	ft = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[392])))
	jl = m.Env.PyDict_SetItem(m, l, jk, x)
	a = m.M
	if ft <= jl {
		goto bJ
	}
	H = bL
	I = e
	J = b
	K = i
	L = d
	N = g
	O = h
	P = l
	Q = n
	R = u
	S = ft
	T = x
	goto c
ar:
	fU = 68
	fV = fm
	goto bC
l:
	a2 = bM
	a3 = bN
	a4 = e
	a5 = b
	a6 = i
	a7 = d
	a8 = g
	a9 = h
	ba = l
	bb = n
	bc = u
	bd = bO
	goto f
bE:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fn <= fo {
		fp = fo
		goto bF
	}
	bM = 68
	bN = q
	bO = fn
	goto l
au:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	x = cJ
	goto d
bG:
	if 1073741823 < ao {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	if ao == 1073741823 {
		x = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		x = q
		goto d
	}
	cJ = q
	goto au
bH:
	ji = m.Env.PyObject_GetAttr(m, e, fr)
	a = m.M
	E = ji
	goto bI
bJ:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	fw = 0
	fx = 69
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[393])))
	ak = Fn2233(m, jn)
	a = m.M
	if ak == 0 {
		H = fx
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = l
		Q = n
		R = u
		S = fw
		T = 0
		goto c
	}
	jo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[394])))
	jp = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fz == 0 {
		goto bK
	}
	jq = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, ak, fy)
	a = m.M
	ap = jq
bL:
	if ap == 0 {
		cN = fx
		cO = fw
		cP = ak
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto aw
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	fC = 0
	cK = 66
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[395])))
	ju = m.Env.PyDict_SetItem(m, l, jt, ap)
	a = m.M
	if ju < fC {
		bM = cK
		bN = ap
		bO = fC
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto ax
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	fF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fF + 1
bM:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aw = m.Env.PyObject_VectorcallMethod(m, jw, c+12, int32(-2147483647), cL)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fG {
		goto ay
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fH
	if fH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	if aw != 0 {
		goto bN
	}
	aX = 70
	aY = cL
	goto k
bK:
	jr = m.Env.PyObject_GetAttr(m, ak, fy)
	a = m.M
	ap = jr
	goto bL
bN:
	fI = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[363])))
	jz = m.Env.PyDict_SetItem(m, l, jy, aw)
	a = m.M
	if jz < fI {
		bM = cK
		bN = aw
		bO = fI
		goto l
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[396])))
	ax = m.Env.PyUnicode_Join(m, jB, g)
	a = m.M
	if ax == 0 {
		aX = 71
		aY = 0
		goto k
	}
	fL = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[397])))
	jE = m.Env.PyDict_SetItem(m, l, jD, ax)
	a = m.M
	if jE < fL {
		bM = cK
		bN = ax
		bO = fL
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fM {
		goto aA
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fN
	if fN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	cM = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[398])))
	jH = m.Env.PyDict_SetItem(m, l, jG, u)
	a = m.M
	if !(cM <= jH) {
		aX = 66
		aY = cM
		goto k
	}
	ay = Fn2237(m, l)
	a = m.M
	if ay == 0 {
		U = c
		V = t
		W = r
		X = 74
		Y = j
		Z = f
		aa = e
		ab = b
		ac = i
		ad = d
		ae = g
		af = h
		ag = n
		ah = u
		ai = l
		goto a
	}
	az = Fn2238(m, ay)
	a = m.M
	if az == 0 {
		H = 74
		I = e
		J = b
		K = i
		L = d
		N = g
		O = h
		P = ay
		Q = n
		R = u
		S = l
		T = cM
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fO {
		goto aB
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fP
	if fP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[399])))
	fQ = m.Env.PyUnicode_Join(m, jJ, az)
	a = m.M
	if fQ == 0 {
		fR = 0
		c6 = 74
		bT = az
		c7 = e
		c8 = b
		c9 = i
		da = d
		db = g
		dc = h
		dd = fR
		de = n
		df = u
		dg = fR
		dh = l
		goto aU
	}
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	hd = c
	he = fQ
	bq = r
	br = j
	bs = f
	bt = e
	bu = b
	bv = i
	bw = d
	bx = g
	by = h
	bz = n
	bA = u
	bB = l
	goto aP
a1:
	jN = m.Env.PyObject_GetAttr(m, o, f0)
	a = m.M
	F = jN
	goto a2
a3:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jO = m.G11
	jP = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[400])))
	if f2 == jO {
		goto bO
	}
	jQ = m.G33
	if f2 != jQ {
		goto bP
	}
bO:
	jR = m.Env.PyDict_GetItemRef(m, F, a0, c+12)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+87)))
	if jT&4 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = m.Env.PyTuple_Pack(m, int32(1), c)
	a = m.M
	if a1 == 0 {
		goto e
	}
	jU = m.G38
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	m.Env.PyErr_SetObject(m, jV, a1)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jW
aD:
	if k != 0 {
		goto bR
	}
	c0 = 56
	c1 = F
	c2 = o
	c3 = h
	c4 = p
	c5 = 0
	goto z
bP:
	j0 = m.Env.PyObject_GetItem(m, F, a0)
	a = m.M
	k = j0
	goto aD
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = jZ
	goto aD
bQ:
	jX = m.G38
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetObject(m, jY, a0)
	a = m.M
	goto e
bR:
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	if h == 0 {
		goto J
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f7 {
		goto J
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f8
	if f8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	f9 = m.Env.PySet_Contains(m, d, k)
	a = m.M
	if -1 < f9 {
		gc = f9
		goto aF
	}
	ga = 0
	gb = Fn2239(m, d, k)
	a = m.M
	if ga <= gb {
		gc = gb
		goto aF
	}
	gB = 57
	gC = ga
bS:
	goto bf
aF:
	if gc != 1 {
		i = o
		y = aZ
		h = k
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j1 = m.G14
	if cS != j1 {
		goto bT
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		C = k
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
	C = k
aG:
	kd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[394])))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if gf == 0 {
		goto bU
	}
	kf = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, o, ge)
	a = m.M
	s = kf
bV:
	if s != 0 {
		goto bW
	}
	gr = 0
bX:
	gs = 0
	bU = 58
	bV = e
	bW = b
	bX = o
	bY = d
	bZ = g
	b0 = k
	b1 = p
	b2 = gs
	b3 = gs
	b4 = C
	b5 = 0
	b6 = gr
	goto aV
bT:
	j2 = m.G12
	if cS != j2 {
		goto bY
	}
	j3 = m.G12
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
	j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bP = j5
aH:
	if bP != 0 {
		C = bP
		goto aG
	}
	gB = 58
	gC = 0
	goto bS
bY:
	j6 = m.G34
	if cS == j6 {
		j7 = m.G34
		j8 = *(*int32)(unsafe.Add(a, uint32(j7)+44))
		j9 = m.T0[j8].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bP = j9
		goto aH
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[401])))
	kc = m.Env.PyObject_Format(m, k, kb)
	a = m.M
	bP = kc
	goto aH
bU:
	kg = m.Env.PyObject_GetAttr(m, o, ge)
	a = m.M
	s = kg
	goto bV
bZ:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto aI
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto aJ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gx <= bS {
		goto aK
	}
	if bS <= gx>>1 {
		goto aK
	}
	gy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gy + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bS + 1
	ky = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ky+bS<<2))) = G
b1:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		i = o
		y = aZ
		h = k
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		i = o
		y = aZ
		h = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = o
	y = aZ
	h = k
	goto i
bW:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = m.G14
	if cT != kh {
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(s)))
	if gg <= 1073741823 {
		goto b3
	}
	D = s
K:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kv
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	gk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	kw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gm = 25
	gn = 31
	gp = 2
	gq = 7
	G = Fn2240(m, c+20, 3, kw+kx+1, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
	a = m.M
	if G != 0 {
		goto bZ
	}
	gr = D
	goto bX
aL:
	if 1073741823 < cU {
		D = bR
		goto K
	}
	gj = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		D = bR
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = bR
	goto K
b2:
	ki = m.G12
	if cT != ki {
		goto b4
	}
	kj = m.G12
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+44))
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bQ = kl
aM:
	if bQ != 0 {
		goto b5
	}
	gi = 0
	a2 = 58
	a3 = s
	a4 = e
	a5 = b
	a6 = o
	a7 = d
	a8 = g
	a9 = k
	ba = p
	bb = gi
	bc = gi
	bd = C
	goto f
b3:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gh
	cU = gh
	bR = s
	goto aL
b4:
	km = m.G34
	if cT == km {
		kn = m.G34
		ko = *(*int32)(unsafe.Add(a, uint32(kn)+44))
		kp = m.T0[ko].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bQ = kp
		goto aM
	}
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[401])))
	ks = m.Env.PyObject_Format(m, s, kr)
	a = m.M
	bQ = ks
	goto aM
b5:
	kt = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = kt
	bR = bQ
	goto aL
aK:
	kz = m.Env.PyList_Append(m, g, G)
	a = m.M
	if kz != -1 {
		goto b1
	}
	c0 = 58
	c1 = G
	c2 = o
	c3 = k
	c4 = p
	c5 = 0
	goto z
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, ho, b, dv, bi, dw, cs, dx, ct, dy, cu, dz, hp, dA, hq, cv int32
	var dB, cw, dC, cx, dD, bj, hr, hs, ht, hu, dE, hv, dF, dG, cy, cz int32
	var hw, cA, cB, aL, aM, hx, hy, hz, hA, dH, cC, Q, aN, G, hB, hC int32
	var hD, R, dI, dJ, hE, dK, hF, g, aR, d, aS, dL, dM, dN, hG, hH int32
	var aO, hI, hJ, c, dO, aT, dP, dQ, dR, hK, hL, aU, aV, dS, dT, cD int32
	var cE, dU, dV, K, S, bk, bl, dW, f, dX, dY, dZ, d0, d1, e, d2 int32
	var d3, hM, cF, hN, aW, d4, d5, hO, hP, hQ, d6, H, hR, hS, cG, cH int32
	var d7, d8, d9, ea, eb, aX, aP, ec, hT, s, ed, ee, ef, eg, cI, I int32
	var eh, ei, hU, hV, ej, ek, el, bm, hW, em, hX, bn, bo, cJ, bp, en int32
	var bq, h, aY, cK, T, w, hY, hZ, eo, h0, cL, ep, cM, eq, er, cN int32
	var cO, es, et, h1, h2, h3, eu, ev, ew, ex, ey, h4, h5, aZ, a0, ez int32
	var eA, cP, cQ, eB, eC, L, U, br, bs, eD, n, eE, eF, eG, eH, a1 int32
	var eI, h6, h7, a2, a3, eJ, eK, cR, cS, eL, eM, N, V, bt, bu, j int32
	var eN, eO, eP, eQ, bv, eR, h8, h9, a4, a5, eS, eT, cT, cU, eU, eV int32
	var W, a6, bw, bx, l, eW, eX, eY, ia, ib, eZ, i, e0, ic, id, k int32
	var aQ, ie, ig, p, e1, e2, e3, cV, ih, e4, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, by, cW, cX, q, it, e5, iu, e6, iv, iw, o int32
	var cY, a7, cZ, ix, e7, e8, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, bz, iJ, bA, c0, e9, t, iK, bB, iL, iM, iN, fa, O, fb, iO int32
	var iP, fc, iQ, iR, iS, iT, fd, bC, bD, bE, bF, fe, ff, a8, fg, fh int32
	var fi, fj, fk, fl, fm, fn, iU, iV, bG, fo, fp, fq, fr, F, fs, ft int32
	var fu, fv, iW, iX, a9, fw, fx, fy, iY, iZ, bH, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, bI, bJ, bK, fI, fJ, X, fK, fL, i0, i1, fM, fN int32
	var u, i2, fO, i3, i4, fP, i5, i6, i7, i8, fQ, fR, fS, Y, fT, fU int32
	var i9, c1, ja, c2, fV, fW, bL, fX, fY, fZ, f0, ba, bb, bc, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, v, x, y, z, A, B, C int32
	var D, gs, gt, r, gu, gv, gw, gx, bM, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, be int32
	var Z, J, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, gI, gJ int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, gK, gL, b0, am, b1, an int32
	var b2, b3, b4, b5, b6, b7, b8, b9, gM, gN, gO, gP, ca, cb, cc, cd int32
	var ds, ce, cf, cg, ch, ci, cj, ck, gQ, dt, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, gR, gS, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, E, P, cl, hb, hc, cm, hd, he, cn, hf, hg int32
	var bf, co, jb, jc, jd, cp, hh, hi, cq, hj, hk, cr, hl, hm, hn, bg int32
	var bh int32
	var je, jf int64
	_, _ = ht, jd
	du = 0
	ho = m.G0
	b = ho - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dv = m.G1
	je = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jf
	if l3 == du {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto d
	}
	if bi == 0 {
		goto T
	}
	dw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 25685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 20997
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, bj+99579, b)
	a = m.M
e:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cq == 0 {
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hj {
		goto m
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hk
	if hk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
m:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cr == 0 {
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hl {
		goto n
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hm
	if hm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
n:
	hn = m.G1
	Fn3334(m, hn+25678, 971, hn+2103)
	a = m.M
	bg = b
	bh = 0
f:
	m.G0 = bg + 112
	return bh
d:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cp == 0 {
		goto e
	}
	hh = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hh {
		goto e
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hi
	if hi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 25685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 20997
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, co+99579, b+32)
	a = m.M
	goto d
aU:
	bf = aM + 2
	goto c
aV:
	bf = aM + 3
	goto c
aW:
	bf = l2 + cz
	goto c
g:
	cC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[407])))
	R = Fn3316(m, hD, b+80, 2)
	a = m.M
	if R != 0 {
		goto aX
	}
	dI = m.G1
	Fn3334(m, dI+25678, 972, dI+2103)
	a = m.M
	E = b
	P = 0
h:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if cl == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hb {
		goto o
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hc
	if hc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if cm == 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hd {
		goto p
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = he
	if he != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
p:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cn == 0 {
		bg = E
		bh = P
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hf {
		bg = E
		bh = P
		goto f
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hg
	if hg != 0 {
		bg = E
		bh = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bg = E
	bh = P
	goto f
W:
	dF = 3
	dG = l2 & dF
	if dG == dF {
		cB = l2
		goto aY
	}
	cy = b + 56 + l2<<2
	cz = 0
aZ:
	hw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if hw == 0 {
		goto aW
	}
	cA = cz + 1
	if dG^cA != 3 {
		cy = cy + 4
		cz = cA
		goto aZ
	}
	cB = l2 + cA
aY:
	if uint32(l2) < 3 {
		goto g
	}
	aL = b + 56 + cB<<2
	aM = cB
a0:
	hx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hx == 0 {
		bf = aM
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if hy != 0 {
		goto a1
	}
	bf = aM + 1
	goto c
aR:
	hu = m.G1
	dE = 0
	hv = Fn3419(m, l3, dw, b+80, b+56, l2, bi, hu+25685, dE)
	a = m.M
	if hv < dE {
		goto d
	}
	goto W
T:
	if l2 != 3 {
		goto aT
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dD {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dD + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cx
	goto g
U:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dz {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dz + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	hp = m.G1
	dA = 0
	hq = Fn3419(m, l3, dw, b+80, b+56, l2, bi, hp+25685, dA)
	a = m.M
	if hq < dA {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto W
V:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dy + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	goto U
aS:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dx + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	goto V
a1:
	hz = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if hz == 0 {
		goto aU
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if hA == 0 {
		goto aV
	}
	dH = aM + 4
	if dH != 3 {
		aL = aL + 16
		aM = dH
		goto a0
	}
	goto g
aX:
	dJ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[406])))
	dK = 0
	hF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[405])))
	g = Fn3317(m, R, hF)
	a = m.M
	if g == dK {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
	if aR == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	d = Fn3317(m, R, hE)
	a = m.M
	if d == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
	if aS == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto Y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	dN = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[409])))
	aO = Fn3316(m, hH, b+80, 1)
	a = m.M
	if aO != 0 {
		goto a8
	}
	f6 = 973
	f7 = 0
a9:
	f8 = m.G1
	Fn3334(m, f8+25678, f6, f8+2103)
	a = m.M
	f9 = 0
	ga = 0
	gb = f9
	gc = f7
	gd = f9
ba:
	bd = 0
	ao = ga
	ap = bd
	aq = b
	ar = bd
	as = gb
	at = gc
	au = g
	av = d
	aw = gd
	ax = bd
	ay = bd
	az = bd
i:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		aA = ao
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = av
		aH = aw
		aI = ax
		aJ = ay
		aK = az
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		aA = ao
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = av
		aH = aw
		aI = ax
		aJ = ay
		aK = az
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	aF = at
	aG = av
	aH = aw
	aI = ax
	aJ = ay
	aK = az
s:
	if aG == 0 {
		goto t
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gT {
		goto t
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gU
	if gU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	if aF == 0 {
		goto u
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gV {
		goto u
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gW
	if gW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gX {
		goto v
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gY
	if gY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aA == 0 {
		goto w
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto w
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g0
	if g0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if aE == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g1 {
		goto x
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g2
	if g2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	if aI == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g3 {
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g4
	if g4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g5 {
		goto z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g6
	if g6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	if aK == 0 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g7 {
		goto A
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = g8
	if g8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
A:
	if aB == 0 {
		E = aC
		P = aD
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g9 {
		E = aC
		P = aD
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ha
	if ha != 0 {
		E = aC
		P = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	E = aC
	P = aD
	goto h
B:
	gQ = m.G1
	Fn3334(m, gQ+25678, ds, gQ+2103)
	a = m.M
	dt = 0
	if cf == dt {
		aA = ca
		aB = cb
		aC = cc
		aD = dt
		aE = cd
		aF = ce
		aG = cg
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto s
	}
	ao = ca
	ap = cb
	aq = cc
	ar = dt
	as = cd
	at = ce
	au = cf
	av = cg
	aw = ch
	ax = ci
	ay = cj
	az = ck
	goto i
j:
	if am == 0 {
		goto C
	}
	gM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gM {
		goto C
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gN
	if gN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if an == 0 {
		goto D
	}
	gO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gO {
		goto D
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gP
	if gP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	ca = b0
	cb = b9
	cc = b
	cd = b1
	ds = b2
	ce = b3
	cf = g
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	goto B
Z:
	gK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gK {
		b0 = bN
		am = bO
		b1 = bQ
		an = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		b8 = bY
		b9 = bZ
		goto j
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gL
	if gL != 0 {
		b0 = bN
		am = bO
		b1 = bQ
		an = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		b8 = bY
		b9 = bZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	b0 = bN
	am = bO
	b1 = bQ
	an = bR
	b2 = bS
	b3 = bT
	b4 = bU
	b5 = bV
	b6 = bW
	b7 = bX
	b8 = bY
	b9 = bZ
	goto j
aa:
	if dh == 0 {
		b0 = df
		am = dg
		b1 = di
		an = dj
		b2 = dk
		b3 = dl
		b4 = dm
		b5 = dn
		b6 = do
		b7 = dp
		b8 = dq
		b9 = dr
		goto j
	}
	bN = df
	bO = dg
	bP = dh
	bQ = di
	bR = dj
	bS = dk
	bT = dl
	bU = dm
	bV = dn
	bW = do
	bX = dp
	bY = dq
	bZ = dr
	goto Z
b:
	gI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gI {
		goto ab
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gJ
	if gJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	df = Z
	dg = ad
	dh = aa
	di = ab
	dj = ac
	dk = ae
	dl = af
	dm = ag
	dn = ah
	do = ai
	dp = aj
	dq = ak
	dr = al
	goto aa
ac:
	be = 0
	if c4 == be {
		df = c3
		dg = be
		dh = c5
		di = c6
		dj = be
		dk = c7
		dl = c8
		dm = c9
		dn = da
		do = db
		dp = dc
		dq = dd
		dr = de
		goto aa
	}
	Z = c3
	J = c4
	aa = c5
	ab = c6
	ac = be
	ad = be
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	aj = dc
	ak = dd
	al = de
	goto b
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	c3 = gF
	c4 = gv
	c5 = gx
	c6 = gz
	c7 = gA
	c8 = gB
	c9 = gC
	da = gD
	db = gy
	dc = gw
	dd = gu
	de = gE
	goto ac
a:
	gs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gs {
		goto af
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gt
	if gt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	r = 0
	if z == r {
		c3 = r
		c4 = x
		c5 = y
		c6 = r
		c7 = A
		c8 = B
		c9 = C
		da = D
		db = r
		dc = r
		dd = r
		de = r
		goto ac
	}
	gu = r
	gv = x
	gw = r
	gx = y
	bM = z
	gy = r
	gz = r
	gA = A
	gB = B
	gC = C
	gD = D
	gE = r
	gF = r
	goto ad
ag:
	gr = 0
	v = gk
	x = gr
	y = gl
	z = gr
	A = gm
	B = gn
	C = gp
	D = gq
	goto a
ah:
	gk = gf
	gl = 0
	gm = gg
	gn = gh
	gp = gi
	gq = gj
	goto ag
X:
	ge = 0
	gf = R
	gg = 972
	gh = dK
	gi = ge
	gj = ge
	goto ah
a8:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[408])))
	c = Fn3317(m, aO, hJ)
	a = m.M
	if c == 0 {
		dO = 0
		gf = aO
		gg = 973
		gh = dO
		gi = d
		gj = dO
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
	if aT == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bb:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G23
	if hK == hL {
		goto bc
	}
	K = 0
	S = c
	bk = b + 84
	bl = -2147483648
F:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	f = Fn3320(m, S, bk, bl)
	a = m.M
	if K == dW {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto aj
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	if f != 0 {
		goto bd
	}
	f6 = 975
	f7 = c
	goto a9
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dS + 1
be:
	dT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dT + 1
bf:
	cD = 1
	cE = b + 80
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		K = aV
		S = aU
		bk = cE
		bl = cD
		goto F
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		K = aV
		S = aU
		bk = cE
		bl = cD
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aV
	S = aU
	bk = cE
	bl = cD
	goto F
bd:
	d1 = 0
	e = m.Env.PyList_New(m, d1)
	a = m.M
	if e == 0 {
		d2 = m.G1
		Fn3334(m, d2+25678, 976, d2+2103)
		a = m.M
		ga = 0
		gb = d1
		gc = c
		gd = f
		goto ba
	}
	d3 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[410])))
	cF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[411])))
	hN = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hM, cF, hN)
	a = m.M
	if aW == 0 {
		goto bg
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d4 {
		H = aW
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d4 + 1
	H = aW
ak:
	hR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hS = m.G23
	if hR == hS {
		goto bh
	}
	eb = b + 84
	aX = H
	aP = 0
	ec = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	s = Fn3320(m, aX, eb, ec)
	a = m.M
	if aP == 0 {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	ef = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ef {
		goto al
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eg
	if eg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	cI = 0
	I = 976
	if s != 0 {
		goto bj
	}
	eh = 0
	v = e
	x = eh
	y = eh
	z = cI
	A = I
	B = c
	C = d
	D = f
	goto a
am:
	gk = e
	gl = 0
	gm = 976
	gn = c
	gp = d
	gq = f
	goto ag
bg:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bk
	}
	hO = m.G18
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, d5, hP)
	a = m.M
	if hQ == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn3337(m, cF)
	a = m.M
	if d6 == 0 {
		goto am
	}
	H = d6
	goto ak
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < d7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = d7 + 1
bl:
	d8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d8 + 1
bm:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto an
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	eb = b + 80
	aX = cG
	aP = cH
	ec = 3
	goto bi
bj:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G31
	if ei == hU {
		goto bn
	}
	hV = m.G32
	if ei != hV {
		goto bo
	}
bn:
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if ej <= 1073741823 {
		goto bp
	}
	bq = 0
	h = s
	aY = 0
I:
	cK = b + 84
	T = bq
	w = 0
bq:
	if aY != 0 {
		goto br
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hZ = m.G31
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hY != hZ {
		goto bs
	}
	if eo <= T {
		goto k
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(h0+T<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ep < 1073741824 {
		er = ep
		cN = cL
		goto ao
	}
	cO = cL
ap:
	fJ = T + 1
	X = cO
bt:
	if w == 0 {
		goto J
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fK {
		goto J
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fL
	if fL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	i0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i1 = m.G32
	if i0 != i1 {
		goto bu
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		u = Q
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM + 1
	u = Q
aq:
	i2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(i2)+64))
	if fO == 0 {
		goto bv
	}
	i3 = m.G1
	i4 = m.Env.Py_EnterRecursiveCall(m, i3+10430)
	a = m.M
	if i4 == 0 {
		goto bw
	}
	fZ = u
	f0 = 0
bx:
	ba = fZ
	bb = X
	bc = f0
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f1 {
		v = e
		x = ba
		y = h
		z = bc
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f2
	if f2 != 0 {
		v = e
		x = ba
		y = h
		z = bc
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f3 = ba
	f4 = bb
	f5 = bc
by:
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	v = e
	x = f3
	y = h
	z = f5
	A = I
	B = c
	C = d
	D = f
	goto a
as:
	if 1073741823 < cJ {
		bq = bn
		h = bo
		aY = bp
		goto I
	}
	en = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		bq = bn
		h = bo
		aY = bp
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bq = bn
	h = bo
	aY = bp
	goto I
bo:
	bm = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bm != 0 {
		goto bz
	}
	v = e
	x = s
	y = 0
	z = cI
	A = I
	B = c
	C = d
	D = f
	goto a
bp:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	el = 0
	bn = el
	bo = s
	cJ = ek
	bp = el
	goto as
bz:
	hW = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hW)+112))
	if em == 0 {
		v = e
		x = s
		y = bm
		z = cI
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = -1
	bo = bm
	cJ = hX
	bp = em
	goto as
bA:
	fX = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fX
	fY = 0
	if fX != 0 {
		v = e
		x = u
		y = h
		z = fY
		A = I
		B = c
		C = d
		D = f
		goto a
	}
	f3 = u
	f4 = X
	f5 = fY
	goto by
bB:
	fZ = 0
	f0 = Y
	goto bx
l:
	fI = m.G1
	Fn3334(m, fI+25678, bJ, fI+2103)
	a = m.M
	ao = e
	ap = bI
	aq = b
	ar = 0
	as = n
	at = c
	au = g
	av = d
	aw = f
	ax = j
	ay = l
	az = bK
	goto i
at:
	bI = fG
	bJ = fH
	bK = 0
	goto l
au:
	bI = k
	bJ = 984
	bK = i
	goto l
K:
	it = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[412])))
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if e6 == 0 {
		goto bC
	}
	iv = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aN, e5)
	a = m.M
	o = iv
bD:
	cY = 0
	a7 = 984
	if o != 0 {
		goto bE
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = 0
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bF:
	cX = 0
	if w != 0 {
		ba = cX
		bb = w
		bc = cX
		goto ar
	}
	v = e
	x = cX
	y = h
	z = 0
	A = I
	B = c
	C = d
	D = f
	goto a
k:
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if w == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h5 = m.G23
	if h4 != h5 {
		L = 0
		U = c
		br = -2147483648
		bs = cK
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ez {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ez + 1
bH:
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eA + 1
bI:
	cP = 1
	cQ = b + 80
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		L = a0
		U = aZ
		br = cP
		bs = cQ
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		L = a0
		U = aZ
		br = cP
		bs = cQ
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = a0
	U = aZ
	br = cP
	bs = cQ
M:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	n = Fn3320(m, U, bs, br)
	a = m.M
	if L == eD {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eG {
		goto aw
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eH
	if eH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	if n != 0 {
		goto bJ
	}
	a1 = 0
	ca = e
	cb = a1
	cc = b
	cd = a1
	ds = 977
	ce = c
	cf = g
	cg = d
	ch = f
	ci = a1
	cj = a1
	ck = a1
	goto B
br:
	es = m.T0[aY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if es != 0 {
		fJ = T
		X = es
		goto bt
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto k
	}
	h1 = m.G27
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = Fn3356(m, et, h2)
	a = m.M
	if h3 == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(cN))) = er + 1
	cO = cN
	goto ap
bs:
	if eo <= T {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h+16+T<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eq {
		cO = cM
		goto ap
	}
	er = eq
	cN = cM
	goto ao
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eI + 1
bK:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = m.G23
	if h6 == h7 {
		goto bL
	}
	N = 0
	V = d
	bt = -2147483647
	bu = cK
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	j = Fn3320(m, V, bu, bt)
	a = m.M
	if N == 0 {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	if j != 0 {
		goto bM
	}
	bv = 0
	ca = e
	cb = bv
	cc = b
	cd = n
	ds = 979
	ce = c
	cf = g
	cg = d
	ch = f
	ci = bv
	cj = bv
	ck = bv
	goto B
bL:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eJ + 1
bN:
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eK + 1
bO:
	cR = 2
	cS = b + 80
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		N = a3
		V = a2
		bt = cR
		bu = cS
		goto O
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		N = a3
		V = a2
		bt = cR
		bu = cS
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = a3
	V = a2
	bt = cR
	bu = cS
	goto O
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
bP:
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h9 = m.G23
	if h8 == h9 {
		goto bQ
	}
	W = g
	a6 = 0
	bw = -2147483646
	bx = cK
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	l = Fn3320(m, W, bx, bw)
	a = m.M
	Fn3307(m, a6)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto ay
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if l != 0 {
		goto bR
	}
	fG = 0
	fH = 980
	goto at
bQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS + 1
bS:
	eT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eT + 1
bT:
	cT = 3
	cU = b + 80
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eU {
		W = a4
		a6 = a5
		bw = cT
		bx = cU
		goto Q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		W = a4
		a6 = a5
		bw = cT
		bx = cU
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	W = a4
	a6 = a5
	bw = cT
	bx = cU
	goto Q
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[413])))
	eZ = b + 84
	i = Fn3320(m, ib, eZ, -2147483647)
	a = m.M
	if i == 0 {
		fG = eY
		fH = 981
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[414])))
	k = Fn3320(m, id, eZ, -2147483647)
	a = m.M
	if k == 0 {
		bI = e0
		bJ = 982
		bK = i
		goto l
	}
	aQ = Fn3461(m, n, f)
	a = m.M
	if aQ == 0 {
		goto au
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[415])))
	p = m.Env.PyObject_Format(m, aQ, ig)
	a = m.M
	if p == 0 {
		e1 = 0
		bN = e
		bO = e1
		bP = aQ
		bQ = n
		bR = e1
		bS = 984
		bT = c
		bU = d
		bV = f
		bW = j
		bX = l
		bY = i
		bZ = k
		goto Z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto az
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
az:
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ih = m.G14
	if cV != ih {
		goto bU
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		q = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = e4 + 1
	q = G
	goto K
bU:
	ii = m.G12
	if cV != ii {
		goto bV
	}
	ij = m.G12
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+44))
	il = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	by = il
aA:
	if by != 0 {
		q = by
		goto K
	}
	cW = 0
	Z = e
	J = p
	aa = cW
	ab = n
	ac = cW
	ad = cW
	ae = 984
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bV:
	im = m.G34
	if cV == im {
		in = m.G34
		io = *(*int32)(unsafe.Add(a, uint32(in)+44))
		ip = m.T0[io].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		by = ip
		goto aA
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[416])))
	is = m.Env.PyObject_Format(m, G, ir)
	a = m.M
	by = is
	goto aA
bC:
	iw = m.Env.PyObject_GetAttr(m, aN, e5)
	a = m.M
	o = iw
	goto bD
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ix = m.G14
	if cZ != ix {
		goto bW
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if e7 <= 1073741823 {
		goto bX
	}
	t = o
R:
	iK = m.G1
	bB = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if bB != 0 {
		goto bY
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = t
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
aB:
	if 1073741823 < c0 {
		t = bA
		goto R
	}
	e9 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	if e9 != 0 {
		t = bA
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	t = bA
	goto R
bW:
	iy = m.G12
	if cZ != iy {
		goto bZ
	}
	iz = m.G12
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bz = iB
aC:
	if bz != 0 {
		goto b0
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = 0
	ad = o
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
bX:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	bA = o
	c0 = e8
	goto aB
bZ:
	iC = m.G34
	if cZ == iC {
		iD = m.G34
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bz = iF
		goto aC
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[416])))
	iI = m.Env.PyObject_Format(m, o, iH)
	a = m.M
	bz = iI
	goto aC
b0:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = bz
	c0 = iJ
	goto aB
bY:
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[416])))
	iM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	iN = m.G14
	if iM == iN {
		O = bB
		goto aD
	}
	fa = Fn3442(m, bB, iL)
	a = m.M
	if fa != 0 {
		O = fa
		goto aD
	}
	Z = e
	J = p
	aa = q
	ab = n
	ac = t
	ad = cY
	ae = a7
	af = c
	ag = d
	ah = f
	ai = j
	aj = l
	ak = i
	al = k
	goto b
aD:
	fb = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	fc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	fe = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(O)+16))
	a8 = Fn3443(m, b+80, 6, iQ+iR+iS+iT+13, fd<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fd)>>(uint(bE)%32))&bF|(fc<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fc)>>(uint(bE)%32))&bF)|(fe<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(fe)>>(uint(bE)%32))&bF)|(ff<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(ff)>>(uint(bE)%32))&bF))
	a = m.M
	if a8 == 0 {
		Z = e
		J = p
		aa = q
		ab = n
		ac = t
		ad = O
		ae = a7
		af = c
		ag = d
		ah = f
		ai = j
		aj = l
		ak = i
		al = k
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	bG = Fn3320(m, iV, b+76, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aI:
	if bG == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fq {
		goto aJ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fr
	if fr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aJ:
	F = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if F == 0 {
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fs + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	ft = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ft {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ft + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fu + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[420])))
	a9 = m.Env.PyUnicode_Format(m, iX, F)
	a = m.M
	if a9 != 0 {
		goto b5
	}
	fw = 0
	gu = i
	gv = fw
	gw = l
	gx = fw
	bM = F
	gy = j
	gz = n
	gA = 985
	gB = c
	gC = d
	gD = f
	gE = k
	gF = e
	goto ad
aK:
	bI = k
	bJ = 985
	bK = i
	goto l
b5:
	fx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fx {
		goto aL
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fy
	if fy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	bH = Fn3320(m, iZ, b+76, -2147483647)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto aM
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aM:
	if bH == 0 {
		goto aK
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fB {
		goto aN
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fC
	if fC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aN:
	fD = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if !(fE <= 1073741823) {
		ao = e
		ap = k
		aq = b
		ar = fD
		as = n
		at = c
		au = g
		av = d
		aw = f
		ax = j
		ay = l
		az = i
		goto i
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = fE + 1
	ao = e
	ap = k
	aq = b
	ar = fF
	as = n
	at = c
	au = g
	av = d
	aw = f
	ax = j
	ay = l
	az = i
	goto i
aO:
	fT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fT {
		goto aP
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fU
	if fU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 <= c1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c1 + 1
	ja = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ja+c1<<2))) = Y
	bL = 0
S:
	if bL == 0 {
		T = fJ
		w = X
		goto bq
	}
	goto bB
aQ:
	ba = fS
	bb = X
	bc = 0
	goto ar
bu:
	fN = m.Env.PySequence_Tuple(m, Q)
	a = m.M
	if fN != 0 {
		u = fN
		goto aq
	}
	fS = 0
	goto aQ
bv:
	fR = m.Env.PyObject_Call(m, aN, u, int32(0))
	a = m.M
	if fR != 0 {
		Y = fR
		goto aO
	}
	fS = u
	goto aQ
bw:
	fP = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, aN, u, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fP != 0 {
		Y = fP
		goto aO
	}
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto b7
	}
	i6 = m.G1
	i7 = m.G19
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+41256)
	a = m.M
b7:
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if fQ <= 1073741823 {
		goto bA
	}
	v = e
	x = u
	y = h
	z = 0
	A = I
	B = c
	C = d
	D = f
	goto a
b6:
	c2 = m.Env.PyList_Append(m, e, Y)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		bL = c2
		goto S
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		bL = c2
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bL = c2
	goto S
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fH, b, b1, aA, b2, bc, b3, bd, b4, be, b5, fI, fJ, bf, b6 int32
	var bg, b7, bh, b8, aB, fK, fL, fM, fN, fO, b9, ca, bi, bj, fP, bk int32
	var bl, O, P, fQ, fR, fS, fT, cb, ad, n, cc, ae, fU, bm, I, fV int32
	var cd, bn, ce, bo, cf, fW, i, J, j, cg, ch, fX, bp, fY, af, ci int32
	var cj, fZ, f0, f1, ck, y, f2, cl, f3, cm, f4, f5, p, cn, co, f6 int32
	var f7, aC, aD, cp, cq, cr, cs, Q, ag, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, aE, bq, cH, ah, aF, cI, cJ, q int32
	var cK, aG, cL, cM, cN, cO, cP, aH, cQ, cR, B, cS, f8, aI, K, C int32
	var f9, cT, ga, gb, gc, gd, ge, br, cU, bs, cV, gf, cW, bt, cX, gg int32
	var gh, bu, bv, cY, gi, cZ, gj, gk, z, ai, gl, c0, gm, c1, gn, gp int32
	var aj, c2, c3, c4, gq, gr, bw, D, gs, gt, ak, R, S, c5, al, am int32
	var an, ao, c6, aJ, c7, c8, c9, da, db, dc, dd, bx, de, df, by, dg int32
	var dh, bz, di, dj, dk, aK, dl, dm, dn, do, dp, dq, dr, ds, T, gu int32
	var dt, gv, du, gw, gx, L, dv, dw, dx, dy, dz, dA, dB, gy, dC, gz int32
	var dD, gA, gB, f, U, aL, dE, gC, gD, dF, bA, gE, dG, dH, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, dI, dJ, gN, c, dK, dL, gO, gP, gQ, dM int32
	var bB, bC, dN, dO, dP, dQ, gR, gS, gT, gU, gV, gW, dR, bD, dS, gX int32
	var V, gY, bE, dT, dU, aM, bF, dV, dW, bG, dX, dY, bH, ap, bI, dZ int32
	var d0, d1, aN, d2, gZ, bJ, bK, r, d3, aq, d4, g0, d5, g1, d6, g2 int32
	var g3, g, aO, d7, g4, g5, d8, bL, g6, d9, ea, g7, g8, g9, ha, hb int32
	var hc, hd, he, eb, ec, hf, o, ed, ee, s, ef, eg, aP, W, eh, ei int32
	var ej, ek, bM, bN, el, em, en, aQ, hg, bO, h, eo, ar, ep, eq, bP int32
	var hh, er, as, hi, X, es, et, A, aR, hj, eu, hk, ev, hl, hm, hn int32
	var ho, hp, hq, ew, hr, N, Y, ex, ey, Z, ez, eA, eB, d, hs, ht int32
	var hu, eC, eD, hv, eE, eF, hw, hx, hy, eG, hz, eH, eI, hA, hB, hC int32
	var hD, k, eJ, eK, eL, bQ, hE, eM, at, hF, aa, eN, eO, eP, eQ, bR int32
	var eR, eS, eT, eU, eV, eW, bS, bT, ab, eX, hG, hH, hI, hJ, hK, eY int32
	var eZ, t, u, e0, ac, e1, v, w, bU, aS, aT, aU, aV, aW, aX, au int32
	var bV, bW, av, aY, aw, e2, aZ, e3, e4, a0, e5, e6, e7, e8, a1, e9 int32
	var fa, fb, fc, fd, fe, ff, hL, a2, a3, a4, bX, bY, fg, E, F, G int32
	var H, fh, fi, fj, fk, fl, fm, fn, x, l, a5, fo, fp, a6, fq, fr int32
	var a7, fs, ft, ax, a8, hM, hN, hO, a9, fu, fv, ba, fw, fx, bb, fy int32
	var fz, fA, ay, az int32
	var hP, hQ, hR, hS, fB, fC, hT, hU, fD, bZ, fE, hV, hW, fF, fG int64
	var hX, hY float64
	_, _, _, _ = fM, hq, hK, hO
	b0 = 0
	fH = m.G0
	b = fH - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hQ
	if l3 == b0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto k
	}
	if aA == 0 {
		goto U
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aI
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 60270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 20997
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aB+99579, b+32)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ba == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	fA = m.G1
	Fn3569(m, fA+60257, 206, fA+2468)
	a = m.M
	ay = 0
	az = b
m:
	m.G0 = az + 144
	return ay
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fu {
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fv
	if fv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8 + 60270
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8 + 20997
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a8+99579, b+64)
	a = m.M
	goto k
aL:
	ax = P + 2
	goto h
aM:
	ax = P + 3
	goto h
aN:
	ax = l2 + bj
	goto h
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bm = fU
aO:
	I = *(*int32)(unsafe.Add(a, uint32(bm)))
	if I == 0 {
		goto aP
	}
	fV = m.G5
	if I != fV {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cd != 0 {
		bm = cd
		goto aO
	}
	bn = 0
	i = bn
	J = bn
	j = bn
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[423])))
	bp = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[424])))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bp, fY)
	a = m.M
	if af == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		y = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ci + 1
	y = af
X:
	f2 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[425])))
	f3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cm == 0 {
		goto aT
	}
	f4 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, y, cl)
	a = m.M
	p = f4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	if p == 0 {
		q = y
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = m.G23
	if f6 == f7 {
		goto aV
	}
	Q = 0
	ag = p
	ct = b + 100
	cu = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	e = Fn3568(m, ag, ct, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	if Q == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if e == cz {
		goto aX
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	if j == cA {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aE = 213
	bq = 0
	cH = m.Env.PyObject_Size(m, e)
	a = m.M
	if cH != -1 {
		goto aY
	}
	v = bq
	w = aE
b:
	bU = 0
	aS = v
	aT = bU
	aU = bU
	aV = e
	aW = bU
	aX = w
x:
	au = aS
	bV = 0
	bW = aT
	av = aU
	aY = aV
	aw = aW
	e2 = aX
aZ:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fb {
		goto C
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fc
	if fc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ff = m.G1
	Fn3569(m, ff+60257, e2, ff+2468)
	a = m.M
	if aY != 0 {
		goto a0
	}
	E = 0
	F = bV
	G = bW
	H = b
o:
	if G == 0 {
		goto E
	}
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if F == 0 {
		x = E
		l = H
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		x = E
		l = H
		goto e
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		x = E
		l = H
		goto e
	}
	fl = E
	fm = F
	fn = H
a1:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	x = fl
	l = fn
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+120))
	if a5 == 0 {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+124))
	if a6 == 0 {
		goto G
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fq {
		goto G
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr
	if fr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if a7 == 0 {
		ay = x
		az = l
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		ay = x
		az = l
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		ay = x
		az = l
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = x
	az = l
	goto m
aa:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bl = l2
		goto a2
	}
	bi = b + 120 + l2<<2
	bj = 0
a3:
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fP == 0 {
		goto aN
	}
	bk = bj + 1
	if ca^bk != 3 {
		bi = bi + 4
		bj = bk
		goto a3
	}
	bl = l2 + bk
a2:
	if uint32(l2) < 3 {
		goto n
	}
	O = b + 120 + bl<<2
	P = bl
a4:
	fQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if fQ == 0 {
		ax = P
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fR != 0 {
		goto a5
	}
	ax = P + 1
	goto h
aI:
	fN = m.G1
	fO = Fn3624(m, l3, b2, b+96, b+120, l2, aA, fN+60270)
	a = m.M
	if fO < 0 {
		goto k
	}
	goto aa
U:
	if l2 != 3 {
		goto aK
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b6 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b6 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	goto n
V:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	fI = m.G1
	fJ = Fn3624(m, l3, b2, b+96, b+120, l2, aA, fI+60270)
	a = m.M
	if fJ < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto aa
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b4 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	goto V
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	goto W
a5:
	fS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fS == 0 {
		goto aL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fT == 0 {
		goto aM
	}
	cb = P + 4
	if cb != 3 {
		O = O + 16
		P = cb
		goto a4
	}
	goto n
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ce + 1
bc:
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
bd:
	fW = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	i = fW
	J = I
	j = bo
	goto aR
ab:
	if 1073741823 < bY {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	fg = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fg
	if fg != 0 {
		E = a2
		F = a3
		G = a4
		H = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	E = a2
	F = a3
	G = a4
	H = b
	goto o
H:
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
aY:
	T = m.Env.PyLong_FromSsize_t(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	if T == 0 {
		v = bq
		w = aE
		goto b
	}
	gu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[426])))
	gv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if du == 0 {
		goto be
	}
	gw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	L = gw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L == 0 {
		v = bq
		w = aE
		goto b
	}
	dv = 0
	dw = Fn3664(m, T, L)
	a = m.M
	if dw < dv {
		v = dv
		w = aE
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto ac
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto ad
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if dw != 0 {
		goto bg
	}
	bS = 0
	bT = dz
	ab = e
bh:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eX <= 1073741823 {
		goto bi
	}
	E = ab
	F = bS
	G = bT
	H = b
	goto o
c:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cN
	if q == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH == 0 {
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cQ {
		goto K
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR
	if cR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	f8 = m.G18
	aI = 208
	if cS == B {
		R = B
		S = aI
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f8)))
	if K == C {
		goto L
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+84))
	if cT&67108864 == 0 {
		goto bj
	}
	ga = Fn3658(m, K, C)
	a = m.M
	bu = ga
ae:
	if bu == 0 {
		R = B
		S = aI
		goto f
	}
L:
	bv = m.G1
	Fn3569(m, bv+60257, 208, bv+2468)
	a = m.M
	Fn3633(m, ae, b+140, b+132, b+136)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[427])))
	gi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cZ == 0 {
		goto bk
	}
	gj = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, ad, cY)
	a = m.M
	z = gj
bl:
	ai = 212
	if z == 0 {
		R = B
		S = ai
		goto f
	}
	gl = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[428])))
	gm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c1 == 0 {
		goto bm
	}
	gn = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, z, c0)
	a = m.M
	aj = gn
bn:
	if aj != 0 {
		goto bo
	}
	al = z
	am = 0
	an = B
	ao = ai
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aJ == 0 {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	db = 0
	if i != 0 {
		goto bp
	}
	goto H
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fZ = m.G18
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, cj, f0)
	a = m.M
	if f1 != 0 {
		goto bq
	}
	q = 0
	goto c
af:
	ck = Fn3576(m, bp)
	a = m.M
	if ck != 0 {
		y = ck
		goto X
	}
	q = 0
	goto c
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aT:
	f5 = m.Env.PyObject_GetAttr(m, y, cl)
	a = m.M
	p = f5
	goto aU
aV:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cp {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cp + 1
br:
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	Q = aC
	ag = aD
	ct = b + 96
	cu = 2
	goto aW
aX:
	ah = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aF == ah {
		q = ah
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cI {
		q = ah
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cJ
	if cJ != 0 {
		q = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = ah
	goto c
bp:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = al
	aT = 0
	aU = am
	aV = db
	aW = an
	aX = ao
	goto x
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < di {
		goto ak
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dj
	if dj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = J
	if aK == 0 {
		goto P
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto Q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if i == 0 {
		x = ak
		l = b
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		x = ak
		l = b
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		fl = ak
		fm = i
		fn = b
		goto a1
	}
	x = ak
	l = b
	goto e
f:
	c5 = 0
	al = c5
	am = c5
	an = R
	ao = S
	goto M
bj:
	gb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+84))
	if -1 < gc {
		goto p
	}
	if -1 < cT {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if gd&1073741824 == 0 {
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if ge&64 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if br == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cU < 1 {
		R = B
		S = aI
		goto f
	}
	bs = br + 16
	cV = cU
bv:
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gf == C {
		goto L
	}
	cW = cV + -1
	if cW == 0 {
		R = B
		S = aI
		goto f
	}
	bs = bs + 4
	cV = cW
	goto bv
p:
	gh = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	bu = gh
	goto ae
bu:
	bt = K
bw:
	if bt == 0 {
		goto bx
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if cX != C {
		bt = cX
		goto bw
	}
	goto L
bx:
	gg = m.G21
	bu = base.B2i32(C == gg)
	goto ae
bk:
	gk = m.Env.PyObject_GetAttr(m, ad, cY)
	a = m.M
	z = gk
	goto bl
bm:
	gp = m.Env.PyObject_GetAttr(m, z, c0)
	a = m.M
	aj = gp
	goto bn
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[429])))
	bw = Fn3568(m, gr, b+100, -2147483647)
	a = m.M
	if bw == 0 {
		al = c4
		am = aj
		an = 0
		ao = ai
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		al = bw
		am = aj
		an = 0
		ao = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aj
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[430])))
	ak = m.Env.PyUnicode_Format(m, gt, D)
	a = m.M
	if ak != 0 {
		goto bt
	}
	R = D
	S = ai
	goto f
be:
	gx = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	L = gx
	goto bf
g:
	e1 = 0
	aS = ac
	aT = r
	aU = e1
	aV = e
	aW = e1
	aX = 215
	goto x
a:
	e0 = 0
	au = t
	bV = h
	bW = r
	av = e0
	aY = e
	aw = e0
	e2 = u
	goto aZ
bi:
	eZ = eX + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eZ
	a2 = ab
	a3 = bS
	a4 = bT
	bX = ab
	bY = eZ
	goto ab
am:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eY
	t = eY
	u = A
	goto a
an:
	hG = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hG
	hH = m.G1
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+58385, b+16)
	a = m.M
	goto am
bg:
	gy = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[426])))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dD == 0 {
		goto by
	}
	gA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, n, dC)
	a = m.M
	f = gA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	U = 214
	aL = 0
	if f == aL {
		v = aL
		w = U
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G12
	gD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[431])))
	if dE != gC {
		goto bA
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bA&1 == 0 {
		goto bB
	}
	gE = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = gE
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if c == 0 {
		v = aL
		w = U
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G12
	gQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[432])))
	if gO != gP {
		goto bC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB&1 == 0 {
		goto bD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		dO = bC
		goto bE
	}
	dN = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	dO = dN
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bE = dO
	dT = c
bF:
	if 1073741823 < bE {
		goto ap
	}
	dU = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	bF = m.Env.PyLong_FromLong(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	if bF == aM {
		v = aM
		w = U
		goto b
	}
	dV = 0
	dW = Fn3676(m, dT, bF)
	a = m.M
	if dW < dV {
		v = dV
		w = U
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if dW == bH {
		goto bG
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		d0 = bI
		goto bH
	}
	dZ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dZ
	d0 = dZ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	bJ = d0
	bK = ap
	r = ap
bI:
	if 1073741823 < bJ {
		goto ar
	}
	d3 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	g0 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[426])))
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d6 == d4 {
		goto bJ
	}
	g2 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, n, d5)
	a = m.M
	g = g2
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	aO = 0
	if g == aO {
		ac = aO
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g4 = m.G12
	g5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[431])))
	if d7 != g4 {
		goto bL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL&1 == 0 {
		goto bM
	}
	g6 = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	o = g6
j:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	if o == 0 {
		ac = aO
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	s = Fn3654(m, o, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s == 0 {
		ac = aO
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	W = m.Env.PyLong_FromLong(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	if W == aP {
		ac = aP
		goto g
	}
	eh = 0
	ei = Fn3676(m, s, W)
	a = m.M
	if ei < eh {
		ac = eh
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	if ei == bM {
		goto bN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		em = bN
		goto bO
	}
	el = bN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	em = el
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	bO = em
	h = s
bP:
	if 1073741823 < bO {
		goto av
	}
	eo = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	if ar == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if bP == ep {
		goto aw
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if hh == 0 {
		goto aw
	}
	er = m.G5
	as = m.Env.PySlice_New(m, er, r, er)
	a = m.M
	if as == 0 {
		goto ax
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	X = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	A = 216
	aR = 0
	if X == aR {
		t = aR
		u = A
		goto a
	}
	hj = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[433])))
	hk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if ev == 0 {
		goto bQ
	}
	hl = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, n, eu)
	a = m.M
	N = hl
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	if N == 0 {
		t = aR
		u = A
		goto a
	}
	Y = Fn3665(m, X, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	if Y == 0 {
		t = aR
		u = A
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eB = m.Env.PyObject_Size(m, e)
	a = m.M
	if eB == -1 {
		t = Z
		u = A
		goto a
	}
	d = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	if d == 0 {
		t = Z
		u = A
		goto a
	}
	hs = m.G5
	if d == hs {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hu = m.G12
	if ht != hu {
		goto T
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(eC) {
		goto bT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eD) {
		goto aB
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eE = hv * (1 - eD&3)
	if eE != 0 {
		goto bU
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k == 0 {
		t = Z
		u = A
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	if bQ == 0 {
		goto an
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if hE == 0 {
		goto an
	}
	eM = m.G5
	at = m.Env.PySlice_New(m, k, eM, eM)
	a = m.M
	if at == 0 {
		goto am
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aa = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto aD
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	if aa == 0 {
		t = Z
		u = A
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	bR = Fn3665(m, Y, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	if bR == 0 {
		t = Z
		u = A
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto aF
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eS
	if eS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bS = h
	bT = r
	ab = bR
	goto bh
by:
	gB = m.Env.PyObject_GetAttr(m, n, dC)
	a = m.M
	f = gB
	goto bz
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dG != 0 {
		goto bW
	}
	dJ = dI
bX:
	gN = m.Env.PyLong_FromLong(m, dJ+-3)
	a = m.M
	c = gN
	goto i
bA:
	gK = m.G34
	if dE != gK {
		goto bY
	}
	hX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gL = m.Env.PyFloat_FromDouble(m, base.F64_add(hX, float64(-3)))
	a = m.M
	c = gL
	goto i
bB:
	dG = bA & 2
	dH = int32(uint32(bA) >> 3)
	if dH == 1 {
		goto bV
	}
	if dH != 2 {
		goto bZ
	}
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fB = hR<<30 | hS
	if dG != 0 {
		goto b0
	}
	fC = fB
b1:
	gF = m.Env.PyLong_FromLongLong(m, fC+-3)
	a = m.M
	c = gF
	goto i
bZ:
	gG = m.G12
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+48))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	gJ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, f, dF)
	a = m.M
	c = gJ
	goto i
b0:
	fC = 0 - fB
	goto b1
bY:
	gM = m.Env.PyNumber_Subtract(m, f, dF)
	a = m.M
	c = gM
	goto i
bW:
	dJ = 0 - dI
	goto bX
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		v = aL
		w = U
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = gY
	dT = V
	goto bF
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dP != 0 {
		goto b3
	}
	bD = dR
b4:
	dS = base.I32_div_s(bD, int32(2))
	gX = m.Env.PyLong_FromLong(m, dS-base.B2i32(bD < dS<<1))
	a = m.M
	V = gX
	goto q
bC:
	gW = m.Env.PyNumber_FloorDivide(m, c, dM)
	a = m.M
	V = gW
	goto q
bD:
	dP = bB & 2
	dQ = int32(uint32(bB) >> 3)
	if dQ == 1 {
		goto b2
	}
	if dQ != 2 {
		goto b5
	}
	hT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fD = hT<<30 | hU
	if dP != 0 {
		goto b6
	}
	bZ = fD
b7:
	fE = base.I64_div_s(bZ, int64(2))
	gR = m.Env.PyLong_FromLongLong(m, fE-base.I64_extend_i32_u(base.B2i32(bZ < fE<<1)))
	a = m.M
	V = gR
	goto q
b5:
	gS = m.G12
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+116))
	gV = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = gV
	goto q
b6:
	bZ = 0 - fD
	goto b7
b3:
	bD = 0 - dR
	goto b4
bG:
	d1 = 0
	aN = m.Env.PyLong_FromLong(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	if aN == d1 {
		v = bH
		w = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	bJ = gZ
	bK = d2
	r = aN
	goto bI
bJ:
	g3 = m.Env.PyObject_GetAttr(m, n, d5)
	a = m.M
	g = g3
	goto bK
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d9 != 0 {
		goto b9
	}
	ec = eb
ca:
	hf = m.Env.PyLong_FromLong(m, ec+-3)
	a = m.M
	o = hf
	goto j
bL:
	hc = m.G34
	if d7 != hc {
		goto cb
	}
	hY = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hd = m.Env.PyFloat_FromDouble(m, base.F64_add(hY, float64(-3)))
	a = m.M
	o = hd
	goto j
bM:
	d9 = bL & 2
	ea = int32(uint32(bL) >> 3)
	if ea == 1 {
		goto b8
	}
	if ea != 2 {
		goto cc
	}
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fF = hV<<30 | hW
	if d9 != 0 {
		goto cd
	}
	fG = fF
ce:
	g7 = m.Env.PyLong_FromLongLong(m, fG+-3)
	a = m.M
	o = g7
	goto j
cc:
	g8 = m.G12
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	hb = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, g, d8)
	a = m.M
	o = hb
	goto j
cd:
	fG = 0 - fF
	goto ce
cb:
	he = m.Env.PyNumber_Subtract(m, g, d8)
	a = m.M
	o = he
	goto j
b9:
	ec = 0 - eb
	goto ca
bN:
	en = 0
	aQ = m.Env.PyLong_FromLong(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	if aQ == en {
		ac = bM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = hg
	h = aQ
	goto bP
bQ:
	hr = m.Env.PyObject_GetAttr(m, n, eu)
	a = m.M
	N = hr
	goto bR
ax:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	t = ew
	u = 216
	goto a
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = m.G1
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+58385, b)
	a = m.M
	goto ax
bS:
	hC = m.G5
	hD = m.Env.PyNumber_Subtract(m, hC, h)
	a = m.M
	k = hD
	goto d
T:
	hB = Fn3657(m, d, h)
	a = m.M
	k = hB
	goto d
aB:
	hz = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(hz)+48))
	if eH == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto T
	}
	hA = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	k = hA
	goto d
bT:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hy&1 == 0 {
		goto aB
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	k = d
	goto d
bU:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hx = m.Env.PyLong_FromSsize_t(m, hw*(1-eC&3)-eE)
	a = m.M
	k = hx
	goto d
a0:
	hL = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = 0
	a3 = bV
	a4 = bW
	bX = aY
	bY = hL
	goto ab
}
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, fU, b, bR, ba, bb, bS, bc, bT, fV, bU, fW, bV, fX, bW, fY int32
	var bX, aB, fZ, bd, f0, be, bY, bf, bZ, f1, b0, f2, b1, aC, f3, f4 int32
	var f5, A, b2, aD, bg, f6, bh, f7, V, b3, b4, f8, f9, ga, b5, r int32
	var gb, b6, gc, b7, gd, ge, s, b8, b9, ca, gf, gg, bi, bj, cb, cc int32
	var cd, ce, Q, W, cf, cg, gh, gi, ch, aE, ci, cj, ck, cl, cm, cn int32
	var gj, gk, gl, gm, co, cp, cq, gn, bk, gp, X, cr, cs, gq, gr, gs int32
	var ct, t, gt, gu, bl, bm, cu, cv, cw, cx, R, Y, cy, cz, cA, j int32
	var cB, cC, cD, cE, E, gv, gw, gx, gy, cF, cG, cH, cI, cJ, cK, gz int32
	var bn, gA, Z, cL, cM, gB, gC, gD, cN, k, gE, cO, gF, cP, gG, gH int32
	var h, aF, cQ, cR, gI, gJ, l, cS, bo, cT, cU, cV, gK, gL, gM, gN int32
	var cW, cX, cY, cZ, c0, c1, gO, bp, gP, aa, c2, c3, gQ, gR, gS, c4 int32
	var c5, gT, bq, gU, ab, c6, c7, gV, gW, gX, c8, c9, f, da, gY, br int32
	var gZ, ac, db, dc, g0, g1, g2, dd, n, g3, de, g4, df, g5, g6, g int32
	var aG, dg, g7, ad, g8, g9, bs, ha, hb, hc, dh, u, hd, he, hf, hg int32
	var hh, bt, di, dj, dk, hi, ae, dl, dm, dn, hj, bu, hk, af, do, dp int32
	var hl, hm, hn, dq, v, ho, dr, hp, ds, hq, hr, i, dt, du, dv, hs int32
	var ht, dw, o, dx, bv, dy, dz, dA, hu, hv, hw, hx, dB, dC, dD, dE int32
	var dF, dG, dH, bw, ag, hy, hz, hA, hB, dI, dJ, hC, bx, hD, ah, dK int32
	var dL, hE, hF, hG, dM, w, hH, dN, hI, dO, hJ, hK, ai, dP, dQ, dR int32
	var aH, aI, F, by, hL, hM, dS, dT, dU, dV, hN, bz, hO, aj, dW, dX int32
	var hP, hQ, hR, dY, dZ, d0, d1, d, d2, x, hS, d3, hT, d4, hU, hV int32
	var G, d5, d6, d7, d8, hW, bA, hX, ak, d9, ea, hY, hZ, h0, eb, y int32
	var h1, ec, h2, ed, h3, h4, al, ee, ef, eg, eh, ei, e, c, ej, h5 int32
	var h6, am, an, ek, el, bB, bC, em, en, H, B, aJ, aK, eo, C, ep int32
	var eq, er, es, et, eu, h7, bD, h8, ao, ev, ew, h9, ia, ib, ex, z int32
	var ic, ey, id, ez, ie, ig, p, eA, eB, eC, ih, eD, ii, eE, ij, ik int32
	var S, il, im, bE, bF, eF, eG, eH, eI, T, ap, eJ, eK, eL, aq, eM int32
	var eN, eO, eP, eQ, eR, in, io, ar, as, eS, eT, bG, bH, eU, eV, I int32
	var D, aL, aM, eW, aN, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var bI, bJ, bK, bL, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aO, aP int32
	var aQ, aR, fi, fj, fk, fl, fm, fn, fo, fp, aS, aT, aU, aV, aW, aX int32
	var aY, fq, fr, at, au, av, J, aZ, U, K, a0, L, a1, a2, fs, ft int32
	var fu, fv, fw, fx, bM, bN, fy, bO, fz, bP, aw, ax, ay, az, fA, fB int32
	var N, O, P, fC, fD, fE, fF, q, a3, fG, fH, a4, fI, fJ, a5, fK int32
	var fL, fM, a6, ip, iq, ir, a7, fN, fO, a8, fP, fQ, a9, fR, fS, fT int32
	var aA int32
	var is, it int64
	_, _ = f5, ir
	bQ = 0
	fU = m.G0
	b = fU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	is = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = is
	it = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	if l3 == bQ {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto m
	}
	if ba == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 59659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 20997
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aC+99579, b)
	a = m.M
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a8 == 0 {
		goto n
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fP {
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fQ
	if fQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fR {
		goto o
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fS
	if fS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	fT = m.G1
	Fn4056(m, fT+59652, 355, fT+2134)
	a = m.M
	aA = 0
e:
	m.G0 = b + 96
	return aA
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a7 == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 59659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 20997
	ip = m.G15
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a6+99579, b+32)
	a = m.M
	goto m
f:
	b2 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[436])))
	bh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[437])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bh, f7)
	a = m.M
	if V == 0 {
		goto aW
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		r = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b3 + 1
	r = V
O:
	gb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[438])))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if b7 == 0 {
		goto aX
	}
	gd = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, r, b6)
	a = m.M
	s = gd
aY:
	if s != 0 {
		goto aZ
	}
	b8 = 0
	aO = b8
	aP = r
	aQ = b8
	aR = 363
p:
	fi = aO
	fj = aP
	fk = aQ
	fl = aR
	fm = 0
a0:
	fn = 0
	aZ = fi
	U = fj
	K = fn
	a0 = fk
	L = fn
	a1 = fl
	a2 = fm
q:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if K == 0 {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fu {
		goto r
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fv
	if fv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fw {
		goto s
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fx
	if fx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bM = aZ
	bN = a0
	fy = a1
	bO = a2
a1:
	fz = m.G1
	Fn4056(m, fz+59652, fy, fz+2134)
	a = m.M
	bP = 0
	if bM == bP {
		N = bP
		O = bN
		P = bO
		goto t
	}
	aw = bM
	ax = bP
	ay = bN
	az = bO
Q:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		N = ax
		O = ay
		P = az
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		N = ax
		O = ay
		P = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	N = ax
	O = ay
	P = az
t:
	if O == 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fC {
		goto u
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fD
	if fD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	if P == 0 {
		q = N
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fE {
		q = N
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fF
	if fF != 0 {
		q = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = N
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 == 0 {
		goto v
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fG {
		goto v
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fH
	if fH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		aA = q
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fK {
		aA = q
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fL
	if fL != 0 {
		aA = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aA = q
	goto e
K:
	if l2 != 2 {
		goto aV
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bY + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bZ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	f1 = m.G9
	b0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < b0 {
		goto a4
	}
	f2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(f2))) = b0 + 1
a4:
	b1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	A = b1
	goto f
L:
	fV = m.G1
	bU = 0
	fW = Fn4199(m, l3, l1+l2<<2, b+80, b+64, l2, ba, fV+59659, bU)
	a = m.M
	if fW < bU {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV != 0 {
		aB = bV
		goto a5
	}
	fX = m.G9
	bW = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bW {
		goto a6
	}
	fY = m.G9
	*(*int32)(unsafe.Add(a, uint32(fY))) = bW + 1
a6:
	bX = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	aB = bX
a5:
	if 1 < uint32(l2) {
		A = aB
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fZ == 0 {
		fM = l2
		goto N
	}
	bd = l2 + 1
	if bd == 2 {
		A = aB
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+64+bd<<2)))
	if f0 == 0 {
		fM = bd
		goto N
	}
	A = aB
	goto f
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	goto L
aU:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	goto M
g:
	J = 0
	if au == J {
		bM = at
		bN = J
		fy = av
		bO = J
		goto a1
	}
	aZ = at
	U = au
	K = J
	a0 = J
	L = J
	a1 = av
	a2 = J
	goto q
R:
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		at = aV
		au = aW
		av = aY
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		at = aV
		au = aW
		av = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	at = aV
	au = aW
	av = aY
	goto g
h:
	aV = aS
	aW = 0
	aX = aT
	aY = aU
	goto R
S:
	aS = fo
	aT = fp
	aU = 365
	goto h
T:
	fh = 0
	aO = fh
	aP = G
	aQ = fh
	aR = 367
	goto p
U:
	aZ = e
	U = c
	K = 0
	a0 = c
	L = ff
	a1 = fg
	a2 = C
	goto q
V:
	ff = 0
	fg = 379
	goto U
W:
	aZ = e
	U = c
	K = fd
	a0 = c
	L = fe
	a1 = eA
	a2 = C
	goto q
X:
	aw = e
	ax = fc
	ay = c
	az = C
	goto Q
Y:
	aw = e9
	ax = 0
	ay = fa
	az = fb
	goto Q
x:
	e8 = m.G1
	Fn4056(m, e8+59652, bJ, e8+2134)
	a = m.M
	e9 = bI
	fa = bK
	fb = bL
	goto Y
c:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 1
a9:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G23
	if h5 == h6 {
		goto ba
	}
	H = e
	B = 0
	aJ = b + 84
	aK = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	eo = 0
	C = Fn4081(m, H, aJ, aK, eo)
	a = m.M
	if B == eo {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if C != 0 {
		goto bb
	}
	bI = e
	bJ = 378
	bK = c
	bL = 0
	goto x
aa:
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	e = eg
	c = ei
	goto c
A:
	hS = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[443])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if d4 == 0 {
		goto bc
	}
	hU = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, x, d3)
	a = m.M
	G = hU
bd:
	d5 = 367
	if G == 0 {
		aS = by
		aT = x
		aU = d5
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto ab
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	d8 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[436])))
	bA = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[441])))
	hX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bA, hX)
	a = m.M
	if ak == 0 {
		goto be
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d9 {
		y = ak
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = d9 + 1
	y = ak
ac:
	h1 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[444])))
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if ed == 0 {
		goto bf
	}
	h3 = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, y, ec)
	a = m.M
	al = h3
bg:
	if al == 0 {
		aV = by
		aW = G
		aX = y
		aY = d5
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		e = G
		c = al
		goto c
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		e = G
		c = al
		goto c
	}
	eg = G
	eh = y
	ei = al
	goto aa
a:
	d2 = m.G1
	Fn4056(m, d2+59652, d, d2+2134)
	a = m.M
	q = 0
	goto b
aW:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ad
	}
	f8 = m.G18
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, b4, f9)
	a = m.M
	if ga != 0 {
		goto bh
	}
	d = 363
	goto a
ad:
	b5 = Fn4080(m, bh)
	a = m.M
	if b5 != 0 {
		r = b5
		goto O
	}
	d = 363
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aX:
	ge = m.Env.PyObject_GetAttr(m, r, b6)
	a = m.M
	s = ge
	goto aY
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto ae
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gg = m.G23
	if gf == gg {
		goto bi
	}
	Q = 0
	W = s
	cf = b + 80 | 4
	cg = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gi
	ch = 0
	aE = Fn4081(m, W, cf, cg, ch)
	a = m.M
	if Q == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	if aE != 0 {
		goto bk
	}
	d = 363
	goto a
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cb + 1
bl:
	cc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cc + 1
bm:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto ag
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	Q = bj
	W = bi
	cf = b + 80
	cg = 4
	goto bj
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ah:
	gj = m.G9
	if A == gj {
		goto ai
	}
	gk = m.G10
	if A == gk {
		goto ai
	}
	gl = m.G5
	if A != gl {
		goto bn
	}
ai:
	gm = m.G9
	cp = base.B2i32(A == gm)
bo:
	if cp != 0 {
		goto C
	}
	cq = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[436])))
	bk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[445])))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bk, gp)
	a = m.M
	if X == 0 {
		goto bp
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		t = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
	t = X
aj:
	gt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gu = m.G23
	if gt == gu {
		goto bq
	}
	R = 0
	Y = t
	cy = b + 84
	cz = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	cA = 0
	j = Fn4081(m, Y, cy, cz, cA)
	a = m.M
	if R == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	E = 365
	if j == 0 {
		d = E
		goto a
	}
	gv = m.G9
	if j == gv {
		goto al
	}
	gw = m.G10
	if j == gw {
		goto al
	}
	gx = m.G5
	if j != gx {
		goto bs
	}
al:
	gy = m.G9
	cH = base.B2i32(j == gy)
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if cH == 0 {
		goto C
	}
	cK = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[436])))
	bn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[441])))
	gA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bn, gA)
	a = m.M
	if Z == 0 {
		goto bu
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		k = Z
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL + 1
	k = Z
an:
	gE = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[446])))
	gF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cP == 0 {
		goto bv
	}
	gG = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, k, cO)
	a = m.M
	h = gG
bw:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto bx
	}
	if 1073741823 < aF {
		goto ao
	}
	cQ = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	l = m.Env.PyObject_VectorcallMethod(m, gJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto E
	}
	bo = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		cU = bo
		goto bz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT
bz:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if l == 0 {
		d = E
		goto a
	}
	gK = m.G9
	if l == gK {
		goto ap
	}
	gL = m.G10
	if l == gL {
		goto ap
	}
	gM = m.G5
	if l != gM {
		goto bA
	}
ap:
	gN = m.G9
	cY = base.B2i32(l == gN)
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto aq
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if cY == 0 {
		goto C
	}
	c1 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[436])))
	bp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[441])))
	gP = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bp, gP)
	a = m.M
	if aa == 0 {
		goto bC
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		F = aa
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2 + 1
	F = aa
ar:
	by = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[444])))
	dS = m.Env.PyObject_HasAttrWithError(m, F, hM)
	a = m.M
	if dS != -1 {
		goto bD
	}
	aS = by
	aT = F
	aU = 366
	goto h
bn:
	co = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= co {
		cp = co
		goto bo
	}
	d = 365
	goto a
F:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[436])))
	br = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[441])))
	gZ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gY, br, gZ)
	a = m.M
	if ac == 0 {
		goto bE
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		n = ac
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = db + 1
	n = ac
as:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[442])))
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto bF
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, n, de)
	a = m.M
	g = g5
bG:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto bH
	}
	if 1073741823 < aG {
		goto at
	}
	dg = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	g7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[448])))
	g8 = m.G5
	if ad != g8 {
		goto bI
	}
	g9 = m.G5
	if g != g9 {
		goto i
	}
	ae = 1
j:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	if ae == 0 {
		goto av
	}
	dn = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[436])))
	bu = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[441])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if af == 0 {
		goto bJ
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		v = af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = do + 1
	v = af
aw:
	ho = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[446])))
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ds == 0 {
		goto bK
	}
	hq = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, v, dr)
	a = m.M
	i = hq
bL:
	if i != 0 {
		goto bM
	}
	aS = f
	aT = v
	aU = 372
	goto h
bx:
	if 1073741823 < aF {
		d = E
		goto a
	}
	c9 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	if c9 != 0 {
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = E
	goto a
C:
	c5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[436])))
	bq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[440])))
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bq, gU)
	a = m.M
	if ab == 0 {
		goto bN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		f = ab
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6 + 1
	f = ab
	goto F
bp:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ax
	}
	gq = m.G18
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, cs, gr)
	a = m.M
	if gs != 0 {
		goto bO
	}
	d = 365
	goto a
ax:
	ct = Fn4080(m, bk)
	a = m.M
	if ct != 0 {
		t = ct
		goto aj
	}
	d = 365
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bq:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cu + 1
bP:
	cv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
bQ:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto ay
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	R = bm
	Y = bl
	cy = b + 80
	cz = 2
	goto br
bs:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < cF {
		fo = cF
		fp = j
		goto S
	}
	cH = cG
	goto bt
bu:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bR
	}
	gB = m.G18
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, cM, gC)
	a = m.M
	if gD == 0 {
		d = E
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cN = Fn4080(m, bn)
	a = m.M
	if cN == 0 {
		d = E
		goto a
	}
	k = cN
	goto an
bv:
	gH = m.Env.PyObject_GetAttr(m, k, cO)
	a = m.M
	h = gH
	goto bw
bA:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cX < cW {
		fo = cW
		fp = l
		goto S
	}
	cY = cX
	goto bB
bC:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto az
	}
	gQ = m.G18
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, c3, gR)
	a = m.M
	if gS != 0 {
		goto bS
	}
	d = 366
	goto a
az:
	c4 = Fn4080(m, bp)
	a = m.M
	if c4 != 0 {
		F = c4
		goto ar
	}
	d = 366
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bN:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto aA
	}
	gV = m.G18
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, c7, gW)
	a = m.M
	if gX != 0 {
		goto bT
	}
	d = 371
	goto a
aA:
	c8 = Fn4080(m, bq)
	a = m.M
	if c8 != 0 {
		f = c8
		goto F
	}
	d = 371
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
k:
	bI = f
	bJ = aH
	bK = 0
	bL = aI
	goto x
l:
	aH = 372
	aI = 0
	goto k
bE:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bU
	}
	g0 = m.G18
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dd = Fn4080(m, br)
	a = m.M
	if dd == 0 {
		goto l
	}
	n = dd
	goto as
bF:
	g6 = m.Env.PyObject_GetAttr(m, n, de)
	a = m.M
	g = g6
	goto bG
aB:
	aH = 376
	aI = 0
	goto k
bV:
	aH = 373
	aI = bw
	goto k
av:
	dJ = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[436])))
	bx = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[441])))
	hD = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bx, hD)
	a = m.M
	if ah == 0 {
		goto bW
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dK {
		w = ah
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK + 1
	w = ah
aC:
	hH = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[449])))
	hI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dO == 0 {
		goto bX
	}
	hJ = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, w, dN)
	a = m.M
	ai = hJ
bY:
	if ai != 0 {
		goto bZ
	}
	dP = 0
	fi = f
	fj = w
	fk = dP
	fl = 376
	fm = dP
	goto a0
aD:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto aE
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dH
	if dH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	if dF == 0 {
		goto av
	}
	bw = 0
	ag = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[450])))
	hz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[451])))
	hA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[436])))
	hB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[452])))
	dI = Fn4068(m, ag+713768, hy, bw, hz, hA, hB)
	a = m.M
	if dI == bw {
		goto bV
	}
	e = f
	c = dI
	goto c
bH:
	if 1073741823 < aG {
		goto aF
	}
	dC = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aF:
	dD = m.G1
	Fn4056(m, dD+59652, 372, dD+2134)
	a = m.M
	dE = 0
	e9 = f
	fa = dE
	fb = dE
	goto Y
b0:
	hi = m.Env.PyUnicode_Equal(m, g, ad)
	a = m.M
	ae = base.B2i32(hi != 0)
	goto j
i:
	dh = 372
	u = m.Env.PyObject_RichCompare(m, g, ad, int32(2))
	a = m.M
	if u != 0 {
		goto b1
	}
	aO = f
	aP = g
	aQ = 0
	aR = dh
	goto p
bI:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ha = m.G34
	if bs == ha {
		goto i
	}
	hb = m.G12
	if bs != hb {
		goto b2
	}
	if g != ad {
		goto i
	}
	ae = 1
	goto j
b2:
	hc = m.G14
	if bs != hc {
		goto i
	}
	if g != ad {
		goto b0
	}
	ae = 1
	goto j
b1:
	hd = m.G9
	if u == hd {
		goto aG
	}
	he = m.G10
	if u == he {
		goto aG
	}
	hf = m.G5
	if u != hf {
		goto b3
	}
aG:
	hg = m.G9
	bt = base.B2i32(u == hg)
b4:
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		goto aH
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	dk = 0
	if dk <= bt {
		ae = bt
		goto j
	}
	aO = f
	aP = g
	aQ = dk
	aR = dh
	goto p
b3:
	hh = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bt = hh
	goto b4
bJ:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b5
	}
	hl = m.G18
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, dp, hm)
	a = m.M
	if hn == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dq = Fn4080(m, bu)
	a = m.M
	if dq == 0 {
		goto l
	}
	v = dq
	goto aw
bK:
	hr = m.Env.PyObject_GetAttr(m, v, dr)
	a = m.M
	i = hr
	goto bL
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dt {
		goto aI
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = du
	if du != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dv + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	dw = 0
	o = m.Env.PyObject_VectorcallMethod(m, ht, b+80, int32(-2147483646), dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto G
	}
	bv = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		dz = bv
		goto b7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy
b7:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if o == 0 {
		aH = 372
		aI = dw
		goto k
	}
	hu = m.G9
	if o == hu {
		goto aJ
	}
	hv = m.G10
	if o == hv {
		goto aJ
	}
	hw = m.G5
	if o != hw {
		goto b8
	}
aJ:
	hx = m.G9
	dF = base.B2i32(o == hx)
	goto aD
b8:
	dB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= dB {
		dF = dB
		goto aD
	}
	at = f
	au = o
	av = 372
	goto g
bW:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto b9
	}
	hE = m.G18
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dL, hF)
	a = m.M
	if hG == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dM = Fn4080(m, bx)
	a = m.M
	if dM == 0 {
		goto aB
	}
	w = dM
	goto aC
bX:
	hK = m.Env.PyObject_GetAttr(m, w, dN)
	a = m.M
	ai = hK
	goto bY
bZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(dQ <= 1073741823) {
		e = f
		c = ai
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		e = f
		c = ai
		goto c
	}
	eg = f
	eh = w
	ei = ai
	goto aa
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto aK
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if dS == 0 {
		goto ca
	}
	dV = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[436])))
	bz = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[441])))
	hO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bz, hO)
	a = m.M
	if aj == 0 {
		goto cb
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		x = aj
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dW + 1
	x = aj
	goto A
ca:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		q = dZ
		goto b
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	q = d1
	goto b
cb:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aL
	}
	hP = m.G18
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dX, hQ)
	a = m.M
	if hR != 0 {
		goto cc
	}
	d = 367
	goto a
aL:
	dY = Fn4080(m, bz)
	a = m.M
	if dY != 0 {
		x = dY
		goto A
	}
	d = 367
	goto a
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
bc:
	hV = m.Env.PyObject_GetAttr(m, x, d3)
	a = m.M
	G = hV
	goto bd
be:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cd
	}
	hY = m.G18
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, ea, hZ)
	a = m.M
	if h0 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	eb = Fn4080(m, bA)
	a = m.M
	if eb == 0 {
		goto T
	}
	y = eb
	goto ac
bf:
	h4 = m.Env.PyObject_GetAttr(m, y, ec)
	a = m.M
	al = h4
	goto bg
ba:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ek + 1
ce:
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = el + 1
cf:
	bB = 2
	bC = b + 80
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		H = am
		B = an
		aJ = bC
		aK = bB
		goto y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		H = am
		B = an
		aJ = bC
		aK = bB
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = am
	B = an
	aJ = bC
	aK = bB
	goto y
bb:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	eu = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[436])))
	bD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[453])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bD, h8)
	a = m.M
	if ao == 0 {
		goto ch
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ev {
		z = ao
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev + 1
	z = ao
aM:
	ic = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[454])))
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if ez == 0 {
		goto ci
	}
	ie = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, z, ey)
	a = m.M
	p = ie
cj:
	eA = 379
	if p != 0 {
		goto ck
	}
	fd = z
	fe = 0
	goto W
ch:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cl
	}
	h9 = m.G18
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ew, ia)
	a = m.M
	if ib == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ex = Fn4080(m, bD)
	a = m.M
	if ex == 0 {
		goto V
	}
	z = ex
	goto aM
ci:
	ig = m.Env.PyObject_GetAttr(m, z, ey)
	a = m.M
	p = ig
	goto cj
ck:
	eB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eB {
		goto aN
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	ih = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[455])))
	ii = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eE == 0 {
		goto cm
	}
	ij = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, C, eD)
	a = m.M
	S = ij
cn:
	if S != 0 {
		goto co
	}
	fd = 0
	fe = p
	goto W
cm:
	ik = m.Env.PyObject_GetAttr(m, C, eD)
	a = m.M
	S = ik
	goto cn
co:
	il = *(*int32)(unsafe.Add(a, uint32(p)+4))
	im = m.G23
	if il == im {
		goto cp
	}
	T = 0
	ap = p
	eJ = b + 84
	eK = -2147483647
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eL = 0
	aq = Fn4081(m, ap, eJ, eK, eL)
	a = m.M
	if T == eL {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	if aq != 0 {
		goto cr
	}
	ff = 0
	fg = eA
	goto U
cp:
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eF {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eF + 1
cs:
	eG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eG {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eG + 1
ct:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto aQ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	T = bF
	ap = bE
	eJ = b + 80
	eK = 2
	goto cq
cr:
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = m.G23
	if in == io {
		goto cu
	}
	I = c
	D = 0
	aL = b + 84
	aM = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eW = 0
	aN = Fn4081(m, I, aL, aM, eW)
	a = m.M
	if D == eW {
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto J
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eZ {
		goto aR
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e0
	if e0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aR:
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto aS
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	if e2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	if aN != 0 {
		goto cv
	}
	bI = e
	bJ = 379
	bK = c
	bL = C
	goto x
cu:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eS {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eS + 1
cw:
	eT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eT {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eT + 1
cx:
	bG = 3
	bH = b + 80
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		I = ar
		D = as
		aL = bH
		aM = bG
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		I = ar
		D = as
		aL = bH
		aM = bG
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = ar
	D = as
	aL = bH
	aM = bG
	goto I
cv:
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aT:
	e5 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		fc = e5
		goto X
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6 + 1
	fc = e7
	goto X
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, bh, g7, cj, ck, dt, cl, du, cm, dv, cn, dw, co, dx, cp int32
	var dy, g8, g9, dz, ha, bi, dA, bj, dB, hb, bk, dC, bl, dD, hc, bm int32
	var dE, bn, dF, hd, bo, dG, bp, he, cq, hf, v, bq, dH, dI, br, dJ int32
	var dK, dL, bs, dM, dN, dO, dP, bt, dQ, cr, cs, ct, cu, cv, dR, cw int32
	var dS, hg, bu, dT, cx, hh, bv, dU, cy, hi, bw, dV, cz, hj, bx, dW int32
	var aN, hk, dX, dY, hl, hm, hn, aO, aP, aQ, t, ho, hp, dZ, d0, r int32
	var d1, d2, hq, cA, hr, aR, d3, d4, hs, ht, hu, d5, z, hv, d6, hw int32
	var d7, hx, hy, A, B, d8, d9, hz, hA, cB, cC, ea, eb, ec, ed, aS int32
	var U, ee, ef, u, eg, eh, ei, ej, ek, hB, hC, el, em, en, by, aT int32
	var hD, eo, bz, ep, eq, er, es, et, aU, hE, cD, bA, bB, bC, eu, bD int32
	var d, aV, ev, aW, w, s, C, i, j, k, l, hF, hG, ew, hH, cE int32
	var ex, cF, ey, ez, cG, cH, eA, eB, hI, hJ, hK, cI, eC, eD, eE, eF int32
	var c, bE, eG, eH, eI, hL, hM, eJ, eK, bF, eL, hN, cJ, bG, eM, hO int32
	var cK, bH, eN, hP, cL, bI, eO, hQ, eP, bJ, eQ, eR, aX, hR, hS, hT int32
	var hU, cM, eS, eT, eU, hV, hW, hX, bK, eV, bL, eW, bM, eX, bN, eY int32
	var bO, eZ, h, hY, hZ, V, F, bP, h0, cN, D, e0, h1, G, h2, W int32
	var h3, aY, h4, h5, e1, e2, e, f, g, n, o, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, h6, cO, h7, aZ, fe, ff, h8, h9, ia, fg int32
	var x, fh, ib, cP, ic, a0, fi, fj, id, ie, ig, fk, X, ih, ii, cQ int32
	var cR, fl, fm, fn, fo, a1, Y, fp, fq, Z, fr, fs, ft, fu, fv, fw int32
	var cS, fx, fy, ij, cT, ik, a2, fz, fA, il, im, in, fB, y, fC, io int32
	var cU, ip, a3, fD, fE, iq, ir, is, fF, aa, it, iu, cV, cW, fG, fH int32
	var fI, fJ, a4, ab, fK, fL, cX, fM, fN, fO, fP, fQ, fR, fS, p, fT int32
	var fU, fV, fW, fX, bQ, fY, iv, iw, fZ, f0, f1, cY, cZ, a5, a6, a7 int32
	var a8, ac, ad, a9, ba, ae, f2, f3, ix, iy, iz, iA, iB, f4, bb, c0 int32
	var c1, c2, c3, c4, bc, c5, c6, c7, c8, c9, da, db, dc, f5, f6, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bd, f7, f8, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, f9, ga, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, dp, dq, gb, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, gc, gd, H, bR, bS, bT, bU, bV, bW, bX, I int32
	var J, ge, gf, gg, gh, gi, gj, be, gk, gl, gm, gn, gp, gq, gr, gs int32
	var iC, bY, bZ, b0, dr, b1, b2, b3, b4, b5, gt, K, L, N, O, P int32
	var Q, R, S, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, E, q, T int32
	var gE, gF, b6, gG, gH, b7, gI, gJ, b8, gK, gL, b9, gM, gN, ca, gO int32
	var gP, cb, gQ, gR, gS, cc, iD, iE, iF, cd, gT, gU, ce, gV, gW, cf int32
	var gX, gY, cg, gZ, g0, ch, g1, g2, ci, g3, g4, g5, bf, bg int32
	var ds, iG, iH, iI int64
	_, _, _, _, _, _ = hk, hn, hU, hX, iB, iF
	g6 = m.G0
	b = g6 - 176
	m.G0 = b
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	bh = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g7
	iG = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	if l3 == 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto j
	}
	if cj == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 34874
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 20997
	hk = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	dX = aN + 4790
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	if l2 < 2 {
		goto aN
	}
	dY = 6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aN+99579, b)
	a = m.M
d:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ce == 0 {
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gV {
		goto k
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gW
	if gW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
k:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cf == 0 {
		goto l
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gX {
		goto l
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gY
	if gY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cg == 0 {
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gZ {
		goto m
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = g0
	if g0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
m:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ch == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
n:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ci == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g4
	if g4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
o:
	g5 = m.G1
	Fn4474(m, g5+34867, 981, g5+858)
	a = m.M
	bf = 0
	bg = b
e:
	m.G0 = bg + 176
	return bf
j:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd == 0 {
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gT {
		goto d
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gU
	if gU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc + 34874
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc + 20997
	iD = m.G15
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, cc+99579, b+80)
	a = m.M
	goto j
b:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ + 1
aP:
	d0 = 0
	r = m.Env.PyList_New(m, d0)
	a = m.M
	if r != 0 {
		goto aQ
	}
	d1 = m.G1
	Fn4474(m, d1+34867, 997, d1+858)
	a = m.M
	E = d0
	q = b
	T = t
f:
	gE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+112))
	if b6 == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+116))
	if b7 == 0 {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gI {
		goto q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gJ
	if gJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+120))
	if b8 == 0 {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+124))
	if b9 == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if ca == 0 {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gO {
		goto t
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gP
	if gP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if cb == 0 {
		bf = E
		bg = q
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gQ {
		bf = E
		bg = q
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gR
	if gR != 0 {
		bf = E
		bg = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bf = E
	bg = q
	goto e
T:
	v = 0
	switch l2 + -2 {
	case 0:
		cr = v
		cs = v
		ct = v
		cu = v
		goto ac
	case 1:
		dN = v
		dO = v
		dP = v
		goto ad
	case 2:
		dK = v
		dL = v
		goto ae
	case 3:
		dI = v
		goto af
	case 4:
		goto aR
	default:
		goto aK
	}
U:
	g8 = m.G1
	g9 = Fn4553(m, l3, l1+l2<<2, b+144, b+112, l2, cj, g8+34874)
	a = m.M
	if g9 < 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dz != 0 {
		bj = dz
		goto aS
	}
	ha = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[460])))
	dA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = bi
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dB != 0 {
		bl = dB
		goto aU
	}
	hb = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[460])))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	bl = bk
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != 0 {
		bn = dD
		goto aW
	}
	hc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[460])))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = bm
aW:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dF != 0 {
		bp = dF
		goto aY
	}
	hd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[460])))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = bo
aY:
	if 1 < uint32(l2) {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if he == 0 {
		gS = l2
		goto aa
	}
	cq = l2 + 1
	if cq == 2 {
		aO = bl
		aP = bj
		aQ = bp
		t = bn
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+112+cq<<2)))
	if hf == 0 {
		gS = cq
		goto aa
	}
	aO = bl
	aP = bj
	aQ = bp
	t = bn
	goto b
V:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dy {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dy + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto U
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto V
X:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto W
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto X
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < du {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = du + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	goto Y
aJ:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dt + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	goto Z
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dR + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cs != 0 {
		cx = cs
		goto a8
	}
	hg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[460])))
	dT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	cx = bu
a8:
	if cr != 0 {
		cy = cr
		goto ba
	}
	hh = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[460])))
	dU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dU + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	cy = bv
ba:
	if cu != 0 {
		cz = cu
		goto bc
	}
	hi = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[460])))
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	cz = bw
bc:
	if ct != 0 {
		aO = cy
		aP = cx
		aQ = ct
		t = cz
		goto b
	}
	hj = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[460])))
	dW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dW + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	aO = cy
	aP = cx
	aQ = bx
	t = cz
	goto b
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	cr = dO
	cs = bt
	ct = dN
	cu = dP
	goto ac
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dM + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	dN = dK
	dO = bs
	dP = dL
	goto ad
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	dK = dI
	dL = br
	goto ae
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dI = bq
	goto af
aL:
	dX = aN + 5543
	goto aM
aN:
	dY = 2
	goto aO
aQ:
	d2 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[461])))
	cA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[462])))
	hr = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hq, cA, hr)
	a = m.M
	if aR == 0 {
		goto bj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d3 {
		z = aR
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3 + 1
	z = aR
ag:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[463])))
	hw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bk
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, z, d6)
	a = m.M
	A = hx
bl:
	if A != 0 {
		goto bm
	}
	B = 0
	af = B
	ag = z
	ah = B
	ai = t
	aj = 998
	ak = B
	al = B
	am = B
	an = B
	ao = B
	ap = B
	aq = B
u:
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f9 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ga
	if ga != 0 {
		ar = af
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ar = af
	as = ah
	at = ai
	au = aj
	av = ak
	aw = al
	ax = am
	ay = an
	az = ao
	aA = ap
	aB = aq
g:
	if az == 0 {
		H = ar
		bR = as
		bS = at
		bT = au
		bU = av
		bV = aw
		bW = ax
		bX = ay
		I = aA
		J = aB
		goto v
	}
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
	aI = ax
	aJ = ay
	aK = az
	aL = aA
	aM = aB
w:
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		H = aC
		bR = aD
		bS = aE
		bT = aF
		bU = aG
		bV = aH
		bW = aI
		bX = aJ
		I = aL
		J = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	H = aC
	bR = aD
	bS = aE
	bT = aF
	bU = aG
	bV = aH
	bW = aI
	bX = aJ
	I = aL
	J = aM
v:
	if H == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	gk = bR
	gl = bS
	gm = bT
	gn = bU
	gp = bV
	gq = bW
	gr = bX
bn:
	gs = m.G1
	Fn4474(m, gs+34867, gm, gs+858)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = 0
	bZ = gk
	b0 = b
	dr = iC
	b1 = gl
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
bo:
	if 1073741823 < dr {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	gt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		K = bY
		L = bZ
		N = b0
		O = b1
		P = b2
		Q = b3
		R = b4
		S = b5
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	K = bY
	L = bZ
	N = b0
	O = b1
	P = b2
	Q = b3
	R = b4
	S = b5
A:
	if L == 0 {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gw {
		goto C
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gx
	if gx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gy {
		goto D
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gz
	if gz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		goto E
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		E = K
		q = N
		T = O
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gC {
		E = K
		q = N
		T = O
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gD
	if gD != 0 {
		E = K
		q = N
		T = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = K
	q = N
	T = O
	goto f
F:
	be = 0
	gk = be
	gl = t
	gm = 998
	gn = be
	gp = be
	gq = be
	gr = be
	goto bn
bj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bp
	}
	hs = m.G18
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, d4, ht)
	a = m.M
	if hu == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	d5 = Fn4498(m, cA)
	a = m.M
	if d5 == 0 {
		goto F
	}
	z = d5
	goto ag
bk:
	hy = m.Env.PyObject_GetAttr(m, z, d6)
	a = m.M
	A = hy
	goto bl
G:
	gb = 0
	aC = dp
	aD = c
	aE = s
	aF = dq
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = gb
	aM = gb
	goto w
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hA = m.G23
	if hz == hA {
		goto bq
	}
	aS = A
	U = 0
	ee = b + 144 | 4
	ef = -2147483642
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	u = Fn4480(m, aS, ee, ef)
	a = m.M
	if U == 0 {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto ai
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ai:
	if u == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G31
	if ek == hB {
		goto bs
	}
	hC = m.G32
	if ek != hC {
		goto bt
	}
bs:
	el = *(*int32)(unsafe.Add(a, uint32(u)))
	if el <= 1073741823 {
		goto bu
	}
	bD = 0
	d = u
	aV = 0
I:
	ev = b + 148
	aW = 0
	w = aW
	s = t
	C = bD
	i = aW
	j = aW
	k = aW
	l = aW
J:
	if aV != 0 {
		goto bv
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = m.G31
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hF != hG {
		goto bw
	}
	if ew <= C {
		goto h
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(hH+C<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ex < 1073741824 {
		ez = ex
		cG = cE
		goto aj
	}
	cH = cE
ak:
	c = cH
	bE = C + 1
bx:
	if w == 0 {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G32
	if eI == hL {
		goto by
	}
	hM = m.G31
	if eI != hM {
		goto bz
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eJ != 5 {
		aX = eJ
		goto al
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eL {
		cJ = eK
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL + 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = hN
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		cK = cJ
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = hO
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		cL = cK
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
	hP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = hP
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eO {
		eP = cL
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eO + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = hQ
bD:
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eQ {
		e = bH
		f = bJ
		g = bI
		n = bF
		o = bG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ + 1
	e = bH
	f = bJ
	g = bI
	n = bF
	o = bG
a:
	if i == 0 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	if k == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	fd = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[461])))
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[464])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, h6, cO, h7)
	a = m.M
	if aZ == 0 {
		goto bE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fe {
		x = aZ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe + 1
	x = aZ
an:
	fh = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[461])))
	cP = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[465])))
	ic = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, ib, cP, ic)
	a = m.M
	if a0 == 0 {
		goto bF
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		X = a0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi + 1
	X = a0
ao:
	ih = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ii = m.G23
	if ih == ii {
		goto bG
	}
	a1 = x
	Y = 0
	fp = ev
	fq = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = Fn4480(m, a1, fp, fq)
	a = m.M
	if Y == 0 {
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fv {
		goto aq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw
	if fw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	cS = 0
	if Z != 0 {
		goto bI
	}
	fx = 0
	a5 = fx
	a6 = 1000
	a7 = cS
	a8 = fx
i:
	aC = a5
	aD = c
	aE = e
	aF = a6
	aG = n
	aH = o
	aI = g
	aJ = f
	aK = d
	aL = a7
	aM = a8
	goto w
bq:
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eb {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eb + 1
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	aS = cB
	U = cC
	ee = b + 144
	ef = 7
	goto br
as:
	if bd == 0 {
		goto Q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	if de == 0 {
		ar = dd
		as = df
		at = dg
		au = dh
		av = di
		aw = dj
		ax = dk
		ay = dl
		az = dm
		aA = dn
		aB = do
		goto g
	}
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	ak = di
	al = dj
	am = dk
	an = dl
	ao = dm
	ap = dn
	aq = do
	goto u
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto at
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	dd = c0
	de = c1
	df = c2
	dg = c4
	dh = c5
	di = c6
	dj = c7
	dk = c8
	dl = c9
	dm = da
	dn = db
	do = c3
	bd = dc
	goto as
au:
	if 1073741823 < cD {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	eu = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eu
	if eu != 0 {
		bD = bA
		d = bB
		aV = bC
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bD = bA
	d = bB
	aV = bC
	goto I
bt:
	by = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if by != 0 {
		goto bL
	}
	aT = 0
	ep = aT
	eq = aT
	er = aT
	es = aT
	et = aT
bM:
	aU = 0
	c0 = aU
	c1 = aU
	c2 = 0
	c3 = aU
	c4 = t
	bc = u
	c5 = 998
	c6 = ep
	c7 = eq
	c8 = er
	c9 = es
	da = et
	db = aU
	dc = aU
	goto R
bu:
	em = el + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = em
	en = 0
	cD = em
	bA = en
	bB = u
	bC = en
	goto au
bN:
	hE = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = hE
	bA = -1
	bB = by
	bC = eo
	goto au
bL:
	hD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hD)+112))
	if eo != 0 {
		goto bN
	}
	bz = 0
	ep = bz
	eq = bz
	er = bz
	es = bz
	et = by
	goto bM
c:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	ix = Fn4577(m)
	a = m.M
	if ix != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	iy = m.G1
	iz = m.G26
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+42843, b+64)
	a = m.M
bO:
	f4 = 999
	bb = 0
	if F == bb {
		dd = ac
		de = ad
		df = c
		dg = s
		dh = f4
		di = i
		dj = j
		dk = k
		dl = l
		dm = d
		dn = bb
		do = bb
		bd = ae
		goto as
	}
	c0 = ac
	c1 = ad
	c2 = c
	c3 = bb
	c4 = s
	bc = F
	c5 = f4
	c6 = i
	c7 = j
	c8 = k
	c9 = l
	da = d
	db = bb
	dc = ae
	goto R
aw:
	cZ = 0
	a5 = cZ
	a6 = 1000
	a7 = cZ
	a8 = cZ
	goto i
ax:
	cY = 0
	af = cY
	ag = x
	ah = c
	ai = e
	aj = 1000
	ak = n
	al = o
	am = g
	an = f
	ao = d
	ap = cY
	aq = cY
	goto u
ay:
	a5 = 0
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
bP:
	a5 = y
	a6 = 1001
	a7 = cS
	a8 = Z
	goto i
h:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if eE <= 1073741823 {
		goto bQ
	}
	K = r
	L = w
	N = b
	O = s
	P = i
	Q = j
	R = k
	S = l
	goto A
bv:
	eA = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if eA != 0 {
		c = eA
		bE = C
		goto bx
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto h
	}
	hI = m.G27
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn4550(m, eB, hJ)
	a = m.M
	if hK != 0 {
		goto bR
	}
	cI = 0
	aC = cI
	aD = w
	aE = s
	aF = 998
	aG = i
	aH = j
	aI = k
	aJ = l
	aK = d
	aL = cI
	aM = cI
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ez + 1
	cH = cG
	goto ak
bw:
	if ew <= C {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ey {
		cH = cF
		goto ak
	}
	ez = ey
	cG = cF
	goto aj
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bQ:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	bY = r
	bZ = w
	b0 = b
	dr = eF
	b1 = s
	b2 = i
	b3 = j
	b4 = k
	b5 = l
	goto bo
bS:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	F = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if F != 0 {
		goto bT
	}
	bP = 0
	ac = bP
	ad = bP
	a9 = hY + 20997
	ba = bP
	ae = bP
	goto c
aA:
	dp = 0
	dq = 999
	goto G
bz:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto bS
	}
	goto aA
bU:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eV + 1
bV:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eW {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eW + 1
bW:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX + 1
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
bY:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		e = bM
		f = bO
		g = bN
		n = bK
		o = bL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eZ + 1
	e = bM
	f = bO
	g = bN
	n = bK
	o = bL
	goto a
al:
	if aX < 6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	hR = m.G1
	hS = m.G26
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+99663, b+32)
	a = m.M
	goto aA
by:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 5 {
		goto bU
	}
	aX = eR
	goto al
bZ:
	cM = 0
	eS = 999
	if aX < cM {
		dp = cM
		dq = eS
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	eT = m.G1
	if aX == 1 {
		goto b0
	}
	eU = 20997
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	hV = m.G26
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, eT+42843, b+48)
	a = m.M
	dp = cM
	dq = eS
	goto G
b0:
	eU = 100125
	goto b1
bT:
	h0 = m.G1
	cN = 0
	D = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		e0 = 0
		ac = cN
		ad = e0
		a9 = h0 + 100125
		ba = 1
		ae = e0
		goto c
	}
	h1 = m.G1
	G = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if G == 0 {
		ac = cN
		ad = 0
		a9 = h1 + 20997
		ba = 2
		ae = D
		goto c
	}
	h2 = m.G1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		ac = cN
		ad = G
		a9 = h2 + 20997
		ba = 3
		ae = D
		goto c
	}
	h3 = m.G1
	aY = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aY == 0 {
		ac = W
		ad = G
		a9 = h3 + 20997
		ba = 4
		ae = D
		goto c
	}
	h4 = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	h5 = Fn4576(m, h4, 5)
	a = m.M
	if !(0 <= h5) {
		c0 = W
		c1 = G
		c2 = c
		c3 = aY
		c4 = s
		bc = F
		c5 = 999
		c6 = i
		c7 = j
		c8 = k
		c9 = l
		da = d
		db = h
		dc = D
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	if e2 != 0 {
		e = G
		f = aY
		g = W
		n = F
		o = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = G
	f = aY
	g = W
	n = F
	o = D
	goto a
bE:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto b2
	}
	h8 = m.G18
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, ff, h9)
	a = m.M
	if ia == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	fg = Fn4498(m, cO)
	a = m.M
	if fg == 0 {
		goto aw
	}
	x = fg
	goto an
bF:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b3
	}
	id = m.G18
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, fj, ie)
	a = m.M
	if ig == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fk = Fn4498(m, cP)
	a = m.M
	if fk == 0 {
		goto ax
	}
	X = fk
	goto ao
bG:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm + 1
b5:
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fn {
		goto aB
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fo
	if fo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	a1 = cQ
	Y = cR
	fp = b + 144
	fq = 3
	goto bH
bI:
	fy = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[461])))
	cT = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[464])))
	ik = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cT, ik)
	a = m.M
	if a2 == 0 {
		goto b6
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fz {
		y = a2
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fz + 1
	y = a2
aC:
	fC = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[461])))
	cU = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[466])))
	ip = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, io, cU, ip)
	a = m.M
	if a3 == 0 {
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fD {
		aa = a3
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD + 1
	aa = a3
aD:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G23
	if it == iu {
		goto b8
	}
	a4 = y
	ab = 0
	fK = ev
	fL = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	cX = Fn4480(m, a4, fK, fL)
	a = m.M
	if ab == 0 {
		goto S
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto S
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fO {
		goto aE
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fP
	if fP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto aF
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fR
	if fR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	if cX != 0 {
		goto ca
	}
	fS = 0
	a5 = fS
	a6 = 1001
	a7 = fS
	a8 = Z
	goto i
b6:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cb
	}
	il = m.G18
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, fA, im)
	a = m.M
	if in == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fB = Fn4498(m, cT)
	a = m.M
	if fB == 0 {
		goto ay
	}
	y = fB
	goto aC
aG:
	goto bP
b7:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cc
	}
	iq = m.G18
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, fE, ir)
	a = m.M
	if is == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fF = Fn4498(m, cU)
	a = m.M
	if fF == 0 {
		goto aG
	}
	aa = fF
	goto aD
b8:
	cV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto aH
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	a4 = cV
	ab = cW
	fK = b + 144
	fL = 3
	goto b9
ca:
	p = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if p == 0 {
		fT = 0
		af = fT
		ag = cX
		ah = c
		ai = e
		aj = 1000
		ak = n
		al = o
		am = g
		an = f
		ao = d
		ap = fT
		aq = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = e
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = g
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fW + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = f
	fX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fX <= bQ {
		goto aI
	}
	if bQ <= fX>>1 {
		goto aI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fY {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fY + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bQ + 1
	iv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bQ<<2))) = p
cj:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f1
	if f1 != 0 {
		w = c
		s = e
		C = bE
		i = n
		j = o
		k = g
		l = f
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = c
	s = e
	C = bE
	i = n
	j = o
	k = g
	l = f
	goto J
aI:
	iw = m.Env.PyList_Append(m, r, p)
	a = m.M
	if iw != -1 {
		goto cj
	}
	fZ = 0
	ar = p
	as = c
	at = e
	au = 1000
	av = n
	aw = o
	ax = g
	ay = f
	az = d
	aA = fZ
	aB = fZ
	goto g
}
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7449(m, l0, l1, 0)
	return a
}
func Fn8819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gb, e, cd, gc, bs, gd, aC, ce, cf, ge, gf, gg, cg, w, gh, ch int32
	var gi, ci, gj, gk, x, cj, ck, gl, cl, gm, cm, gn, gp, k, a5, cn int32
	var co, gq, cp, gr, cq, bt, gs, gt, bu, cr, gu, gv, gw, gx, cs, ct int32
	var c, cu, cv, gy, gz, gA, gB, cw, cx, cy, cz, cA, cB, bv, cC, gC int32
	var bw, gD, aD, cD, cE, gE, gF, gG, cF, y, gH, cG, gI, cH, gJ, gK int32
	var g, cI, cJ, cK, cL, gL, bx, gM, aE, cM, cN, gN, gO, gP, cO, z int32
	var gQ, cP, gR, cQ, gS, gT, am, cR, cS, cT, gU, gV, p, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, gW, gX, c3, an, c4, by, c5, c6, c7, bz int32
	var bA, b, c8, c9, da, db, gY, aF, gZ, g0, bB, g1, g2, g3, g4, dc int32
	var A, g5, g6, g7, g8, g9, bC, dd, de, df, dg, ha, aG, hb, hc, bD int32
	var hd, he, hf, hg, dh, B, hh, hi, hj, hk, hl, bE, di, dj, dk, dl int32
	var hm, aH, hn, ho, bF, hp, hq, hr, hs, dm, C, ht, hu, hv, hw, hx int32
	var bG, dn, do, dp, dq, dr, bH, hy, hz, ds, dt, hA, hB, du, dv, hC int32
	var hD, dw, dx, dy, dz, aI, hE, hF, hG, hH, d, hI, hJ, E, hK, dA int32
	var hL, dB, hM, hN, S, dC, dD, dE, dF, hO, hP, dG, dH, dI, hQ, hR int32
	var F, hS, dJ, hT, dK, hU, hV, n, dL, dM, dN, dO, hW, hX, dP, f int32
	var dQ, bI, dR, dS, dT, hY, hZ, h0, h1, dU, dV, h2, h3, G, h4, dW int32
	var h5, dX, h6, h7, T, dY, dZ, d0, h8, h9, d1, d2, d3, ia, ib, H int32
	var ic, d4, id, d5, ie, ig, o, d6, d7, ih, ii, ij, ik, d8, d9, ea int32
	var eb, ec, il, im, I, in, ed, io, ee, ip, iq, D, ef, eg, eh, ir int32
	var is, J, it, ei, iu, ej, iv, iw, U, ek, el, a6, h, em, en, bJ int32
	var ix, eo, ep, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, a7, iJ int32
	var bK, a8, eq, i, iK, iL, K, iM, er, iN, es, iO, iP, V, et, eu int32
	var j, ev, ew, bL, iQ, ex, ey, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, a9, i2, ba, bM, ez, q, i3, i4, eA, i5, i6, eB, eC, eD int32
	var eE, eF, bN, eG, eH, eI, eJ, r, i7, bO, eK, i8, i9, eL, ja, bP int32
	var eM, jb, jc, eN, eO, bb, bQ, bR, bS, bT, bU, eP, eQ, bV, jd, je int32
	var eR, bc, bd, eS, eT, eU, eV, eW, eX, eY, eZ, W, e0, jf, bW, e1 int32
	var jg, jh, l, ji, jj, L, jk, jl, bX, bY, e2, e3, e4, e5, e6, e7 int32
	var aJ, bZ, b0, e8, e9, N, fa, fb, fc, fd, fe, ff, fg, fh, jm, be int32
	var bf, bg, b1, b2, b3, b4, b5, b6, fi, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, fj, fk, b7, X, Y, fl, fm, fn, fo, fp, fq, fr, jn, b8, fs int32
	var ft, bh, fu, fv, fw, fx, fy, fz, bi, fA, fB, fC, fD, fE, fF, fG int32
	var fH, jo, b9, ca, fI, s, t, u, v, fJ, jp, aS, aT, aU, bj, bk int32
	var bl, bm, bn, bo, bp, bq, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, Z, aa, ab, ac, ad, ae, af, ao, ap, aq, ar, as, at, au, fV int32
	var fW, aV, aW, aX, aY, aZ, a0, av, aw, ax, ay, az, aA, fX, fY, a1 int32
	var br, a2, a3, a4, fZ, cb, f0, cc, f1, f2, f3, jq, O, ag, ah, P int32
	var Q, R, f4, ai, aj, ak, al, f5, f6, f7, f8, f9, ga, aB int32
	gb = m.G0
	e = gb - 16
	m.G0 = e
	cd = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[467])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[468])))
	gd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bs, gd)
	a = m.M
	if aC == 0 {
		goto aU
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		w = aC
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
	w = aC
D:
	gh = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[469])))
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if ci == 0 {
		goto aV
	}
	gj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, ch)
	a = m.M
	x = gj
aW:
	if x != 0 {
		goto aX
	}
	aS = w
	aT = 115
	aU = 0
h:
	bj = 0
	bk = aS
	bl = bj
	bm = aT
	bn = aU
	bo = bj
	bp = bj
	bq = bj
aY:
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fK <= 1073741823 {
		goto aZ
	}
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = 0
	af = bq
d:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		a0 = ae
		goto l
	}
	ao = Z
	ap = aa
	aq = ab
	ar = ac
	as = ad
	at = ae
	au = af
m:
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fV {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fW
	if fW != 0 {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aV = ao
	aW = ap
	aX = aq
	aY = ar
	aZ = as
	a0 = at
l:
	if aX == 0 {
		a1 = aV
		br = aW
		a2 = aY
		a3 = aZ
		a4 = a0
		goto n
	}
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	aA = a0
o:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a1 = av
	br = aw
	a2 = ay
	a3 = az
	a4 = aA
n:
	fZ = m.G1
	Fn8768(m, fZ+52647, br, fZ+2674)
	a = m.M
	cb = 0
	if a1 == cb {
		ai = cb
		aj = a2
		ak = a3
		al = a4
		goto p
	}
	f0 = cb
	cc = a1
	f1 = a2
	f2 = a3
	f3 = a4
a0:
	jq = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = f0
	ag = cc
	ah = jq
	P = f1
	Q = f2
	R = f3
e:
	if 1073741823 < ah {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	f4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = O
	aj = P
	ak = Q
	al = R
p:
	if aj == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if al == 0 {
		aB = ai
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f9 {
		aB = ai
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	if ga != 0 {
		aB = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aB = ai
f:
	m.G0 = e + 16
	return aB
E:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	Z = fO
	aa = fP
	ab = fQ
	ac = fR
	ad = fS
	ae = fT
	af = fU
	goto d
b:
	fJ = m.G1
	Fn8768(m, fJ+52647, s, fJ+2674)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	O = 0
	ag = c
	ah = jp
	P = t
	Q = u
	R = v
	goto e
s:
	fI = 0
	s = b9
	t = ca
	u = fI
	v = fI
	goto b
F:
	b9 = 121
	ca = 0
	goto s
G:
	fH = 0
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fH
	ag = c
	ah = jo
	P = fF
	Q = fG
	R = fH
	goto e
H:
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fE = m.G1
	Fn8768(m, fE+52647, fz, fE+2674)
	a = m.M
	fF = fA
	fG = fB
	goto G
J:
	fy = 0
	fz = 121
	bi = g
	fA = fy
	fB = fy
	goto H
K:
	fu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
L:
	if g != 0 {
		goto J
	}
	fw = m.G1
	Fn8768(m, fw+52647, 121, fw+2674)
	a = m.M
	fx = 0
	fF = fx
	fG = fx
	goto G
M:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto N
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if b8 == 0 {
		goto J
	}
	bh = b8
	goto K
O:
	b8 = 0
	goto M
i:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		fr = fo
		goto a1
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	fr = fq
a1:
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fr
	ag = c
	ah = jn
	P = b
	Q = 0
	R = 0
	goto e
a:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto i
c:
	fl = 0
	ao = c
	ap = X
	aq = fl
	ar = b
	as = Y
	at = fl
	au = b
	goto m
t:
	X = b7
	Y = 0
	goto c
u:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		Z = aL
		aa = aM
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aR
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk == 0 {
		fN = aK
		fO = aL
		fP = aM
		fQ = aN
		fR = aO
		fS = aP
		fT = aQ
		fU = aR
		goto E
	}
	Z = aL
	aa = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	goto d
v:
	fi = 0
	aK = b1
	aL = b2
	aM = b3
	aN = fi
	aO = b4
	aP = b5
	aQ = b6
	aR = fi
	goto u
P:
	if cz == 0 {
		goto a2
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA <= 1073741823 {
		goto a3
	}
	aB = c
	goto f
Q:
	cy = m.G1
	Fn8768(m, cy+52647, 115, cy+2674)
	a = m.M
	aB = 0
	goto f
aU:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a4
	}
	ge = m.G18
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cf, gf)
	a = m.M
	if gg == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cg = Fn8770(m, bs)
	a = m.M
	if cg == 0 {
		goto Q
	}
	w = cg
	goto D
aV:
	gk = m.Env.PyObject_GetAttr(m, w, ch)
	a = m.M
	x = gk
	goto aW
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	gl = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[470])))
	gm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cm == 0 {
		goto a5
	}
	gn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, x, cl)
	a = m.M
	k = gn
a6:
	if k != 0 {
		goto a7
	}
	a5 = 0
	b1 = x
	b2 = a5
	b3 = 115
	b4 = a5
	b5 = a5
	b6 = a5
	goto v
a5:
	gp = m.Env.PyObject_GetAttr(m, x, cl)
	a = m.M
	k = gp
	goto a6
a7:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	gq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[471])))
	gr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+64))
	if cq == 0 {
		goto a8
	}
	bt = 115
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+10430)
	a = m.M
	if gt == 0 {
		goto a9
	}
	aS = k
	aT = bt
	aU = 0
	goto h
T:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	gy = m.G9
	if c == gy {
		goto V
	}
	gz = m.G10
	if c == gz {
		goto V
	}
	gA = m.G5
	if c != gA {
		goto ba
	}
V:
	gB = m.G9
	cz = base.B2i32(c == gB)
	goto P
a8:
	cs = 0
	ct = m.Env.PyObject_Call(m, k, cp, cs)
	a = m.M
	if ct != 0 {
		c = ct
		goto T
	}
	aS = k
	aT = 115
	aU = cs
	goto h
a9:
	bu = 0
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, k, cp, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		c = cr
		goto T
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		aS = k
		aT = bt
		aU = bu
		goto h
	}
	gv = m.G1
	gw = m.G19
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+41256)
	a = m.M
	aS = k
	aT = bt
	aU = bu
	goto h
ba:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cw <= cx {
		cz = cx
		goto P
	}
	b9 = 116
	ca = cw
	goto s
a2:
	cC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[467])))
	bw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[468])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if aD == 0 {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cD {
		y = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cD + 1
	y = aD
W:
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[469])))
	gI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto bc
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, y, cG)
	a = m.M
	g = gJ
bd:
	if g == 0 {
		bh = y
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
be:
	cL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[467])))
	bx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[472])))
	gM = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bx, gM)
	a = m.M
	if aE == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		z = aE
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
	z = aE
Y:
	gQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[473])))
	gR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cQ == 0 {
		goto bg
	}
	gS = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	am = gS
bh:
	if am == 0 {
		b8 = z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	cT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	p = m.Env.PyObject_VectorcallMethod(m, gV, e+4, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c0 = 121
	if p != 0 {
		goto bi
	}
	b9 = c0
	ca = 0
	goto s
a3:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bv = 0
	O = c
	ag = c
	ah = cB
	P = bv
	Q = bv
	R = bv
	goto e
bb:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bj
	}
	gE = m.G18
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cE, gF)
	a = m.M
	if gG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cF = Fn8770(m, bw)
	a = m.M
	if cF == 0 {
		goto F
	}
	y = cF
	goto W
bc:
	gK = m.Env.PyObject_GetAttr(m, y, cG)
	a = m.M
	g = gK
	goto bd
bf:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bk
	}
	gN = m.G18
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, cN, gO)
	a = m.M
	if gP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cO = Fn8770(m, bx)
	a = m.M
	if cO == 0 {
		goto O
	}
	z = cO
	goto Y
bg:
	gT = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	am = gT
	goto bh
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bl:
	c2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c3 = 0
	an = m.Env.PyObject_VectorcallMethod(m, gX, e+4, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto w
	}
	by = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		c6 = by
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5
bm:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bz = 0
	if an == bz {
		s = c0
		t = c3
		u = bz
		v = bz
		goto b
	}
	bA = 0
	b = Fn8761(m, an, bA, bA)
	a = m.M
	if b == 0 {
		c8 = 0
		b1 = an
		b2 = c
		b3 = 121
		b4 = bA
		b5 = c8
		b6 = c8
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 1
bn:
	gY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[477])))
	gZ = m.G5
	if aF != gZ {
		goto bo
	}
	g0 = m.G5
	if b != g0 {
		goto j
	}
	goto a
ae:
	if dg != 0 {
		goto a
	}
	ha = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[478])))
	hb = m.G5
	if aG != hb {
		goto bp
	}
	hc = m.G5
	if b == hc {
		goto a
	}
x:
	dh = 122
	B = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if B == 0 {
		b7 = dh
		goto t
	}
	hh = m.G9
	if B == hh {
		goto af
	}
	hi = m.G10
	if B == hi {
		goto af
	}
	hj = m.G5
	if B != hj {
		goto bq
	}
af:
	hk = m.G9
	bE = base.B2i32(B == hk)
br:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dk = 0
	if bE < dk {
		X = dh
		Y = dk
		goto c
	}
	dl = bE
bs:
	if dl != 0 {
		goto a
	}
	hm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[479])))
	hn = m.G5
	if aH != hn {
		goto bt
	}
	ho = m.G5
	if b == ho {
		goto a
	}
y:
	dm = 122
	C = m.Env.PyObject_RichCompare(m, b, aH, int32(2))
	a = m.M
	if C == 0 {
		b7 = dm
		goto t
	}
	ht = m.G9
	if C == ht {
		goto ah
	}
	hu = m.G10
	if C == hu {
		goto ah
	}
	hv = m.G5
	if C != hv {
		goto bu
	}
ah:
	hw = m.G9
	bG = base.B2i32(C == hw)
bv:
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dp = 0
	if bG < dp {
		X = dm
		Y = dp
		goto c
	}
	dq = bG
bw:
	if dq != 0 {
		goto a
	}
	dr = 0
	bH = 122
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[480])))
	ds = Fn8757(m, b, hz)
	a = m.M
	if ds < dr {
		X = bH
		Y = dr
		goto c
	}
	if ds != 0 {
		goto a
	}
	dt = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[481])))
	du = Fn8757(m, b, hB)
	a = m.M
	if du < dt {
		X = bH
		Y = dt
		goto c
	}
	if du != 0 {
		goto a
	}
	dv = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[482])))
	dw = Fn8757(m, b, hD)
	a = m.M
	if dw < dv {
		X = bH
		Y = dv
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if dw != 0 {
		goto i
	}
	dz = 0
	aI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[483])))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[484])))
	hG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[467])))
	hH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[485])))
	d = Fn8759(m, aI+789212, hE, hF, hG, hH)
	a = m.M
	if d != 0 {
		goto bx
	}
	s = 125
	t = b
	u = 0
	v = dz
	goto b
j:
	dc = 122
	A = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if A == 0 {
		b7 = dc
		goto t
	}
	g5 = m.G9
	if A == g5 {
		goto ak
	}
	g6 = m.G10
	if A == g6 {
		goto ak
	}
	g7 = m.G5
	if A != g7 {
		goto by
	}
ak:
	g8 = m.G9
	bC = base.B2i32(A == g8)
bz:
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	df = 0
	if bC < df {
		X = dc
		Y = df
		goto c
	}
	dg = bC
	goto ae
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g1 = m.G34
	if bB == g1 {
		goto j
	}
	g2 = m.G12
	if bB != g2 {
		goto bA
	}
	if b == aF {
		goto a
	}
	goto j
bA:
	g3 = m.G14
	if bB != g3 {
		goto j
	}
	if b == aF {
		goto a
	}
	g4 = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	dg = base.B2i32(g4 != 0)
	goto ae
by:
	g9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bC = g9
	goto bz
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = m.G34
	if bD == hd {
		goto x
	}
	he = m.G12
	if bD != he {
		goto bB
	}
	if b == aG {
		goto a
	}
	goto x
bB:
	hf = m.G14
	if bD != hf {
		goto x
	}
	if b == aG {
		goto a
	}
	hg = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	dl = base.B2i32(hg != 0)
	goto bs
bq:
	hl = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hl
	goto br
bt:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hp = m.G34
	if bF == hp {
		goto y
	}
	hq = m.G12
	if bF != hq {
		goto bC
	}
	if b == aH {
		goto a
	}
	goto y
bC:
	hr = m.G14
	if bF != hr {
		goto y
	}
	if b == aH {
		goto a
	}
	hs = m.Env.PyUnicode_Equal(m, b, aH)
	a = m.M
	dq = base.B2i32(hs != 0)
	goto bw
bu:
	hx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = hx
	goto bv
bx:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[468])))
	E = Fn8756(m, hJ)
	a = m.M
	if E == 0 {
		s = 128
		t = b
		u = d
		v = dz
		goto b
	}
	hK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[486])))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dB == 0 {
		goto bD
	}
	hM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, E, dA)
	a = m.M
	S = hM
bE:
	if S != 0 {
		goto bF
	}
	dC = 0
	ao = c
	ap = 128
	aq = dC
	ar = b
	as = d
	at = dC
	au = E
	goto m
bD:
	hN = m.Env.PyObject_GetAttr(m, E, dA)
	a = m.M
	S = hN
	goto bE
bF:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dF = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[487])))
	dG = Fn8757(m, S, hP)
	a = m.M
	if dF <= dG {
		goto bG
	}
	be = S
	bf = 128
	bg = dF
z:
	b1 = be
	b2 = c
	b3 = bf
	b4 = b
	b5 = d
	b6 = bg
	goto v
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	if dG == 0 {
		goto bH
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[468])))
	F = Fn8756(m, hR)
	a = m.M
	if F != 0 {
		goto bI
	}
	s = 129
	t = b
	u = d
	v = 0
	goto b
ao:
	s = 130
	t = b
	u = d
	v = l
	goto b
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	ff = Fn8820(m, d, N, 0)
	a = m.M
	if ff != 0 {
		goto bL
	}
	av = c
	aw = 130
	ax = N
	ay = b
	az = d
	aA = l
	goto o
ap:
	aK = fa
	aL = c
	aM = fb
	aN = fc
	aO = b
	aP = d
	aQ = fd
	aR = 0
	goto u
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if eZ != 0 {
		goto bM
	}
	if 1073741823 < W {
		goto ar
	}
	e0 = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	jf = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[488])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e1 {
		l = bW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e1 + 1
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[488])))
	l = jh
g:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[489])))
	L = Fn8756(m, jj)
	a = m.M
	if L == 0 {
		goto ao
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G23
	if jk == jl {
		goto bN
	}
	e6 = e + 8
	e7 = -2147483648
	aJ = L
	bZ = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	b0 = Fn8760(m, aJ, e6, e7)
	a = m.M
	Fn8745(m, bZ)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto as
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	if b0 == 0 {
		goto ao
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto bJ
	}
	fa = b0
	fb = 130
	fc = 0
	fd = l
	goto ap
bH:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[472])))
	G = Fn8756(m, h3)
	a = m.M
	if G == 0 {
		goto at
	}
	h4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[473])))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if dX == 0 {
		goto bP
	}
	h6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, G, dW)
	a = m.M
	T = h6
bQ:
	if T != 0 {
		goto bR
	}
	be = G
	bf = 132
	bg = 0
	goto z
bI:
	hS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[469])))
	hT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dK == 0 {
		goto bS
	}
	hU = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, F, dJ)
	a = m.M
	n = hU
bT:
	if n != 0 {
		goto bU
	}
	fz = 129
	bi = F
	fA = b
	fB = d
	goto H
bS:
	hV = m.Env.PyObject_GetAttr(m, F, dJ)
	a = m.M
	n = hV
	goto bT
bU:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto au
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dN + 1
bV:
	dO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	dP = 0
	f = m.Env.PyObject_VectorcallMethod(m, hX, e+4, int32(-2147483646), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto A
	}
	bI = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		dS = bI
		goto bW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bW:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if f == 0 {
		s = 129
		t = b
		u = d
		v = dP
		goto b
	}
	hY = m.G9
	if f == hY {
		goto av
	}
	hZ = m.G10
	if f == hZ {
		goto av
	}
	h0 = m.G5
	if f != h0 {
		goto bX
	}
av:
	h1 = m.G9
	eZ = base.B2i32(f == h1)
	goto aq
bX:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dU <= dV {
		eZ = dV
		goto aq
	}
	Z = c
	aa = 129
	ab = dU
	ac = b
	ad = d
	ae = 0
	af = f
	goto d
at:
	s = 132
	t = b
	u = d
	v = 0
	goto b
bP:
	h7 = m.Env.PyObject_GetAttr(m, G, dW)
	a = m.M
	T = h7
	goto bQ
bR:
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	d0 = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[491])))
	d1 = Fn8757(m, T, h9)
	a = m.M
	if !(d0 <= d1) {
		av = c
		aw = 132
		ax = T
		ay = b
		az = d
		aA = d0
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if d1 == 0 {
		goto ay
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[472])))
	H = Fn8756(m, ib)
	a = m.M
	if H == 0 {
		goto at
	}
	ic = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[492])))
	id = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d5 == 0 {
		goto bY
	}
	ie = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, d4)
	a = m.M
	o = ie
bZ:
	if o != 0 {
		goto b0
	}
	eX = 132
	eY = H
b1:
	av = c
	aw = eX
	ax = eY
	ay = b
	az = d
	aA = 0
	goto o
az:
	fa = eV
	fb = eW
	fc = D
	fd = 0
	goto ap
aA:
	eV = eU
	eW = 134
	goto az
aB:
	ao = c
	ap = 134
	aq = D
	ar = b
	as = d
	at = a6
	au = eT
	goto m
aC:
	aK = eS
	aL = c
	aM = 134
	aN = D
	aO = b
	aP = d
	aQ = 0
	aR = i
	goto u
k:
	f0 = bc
	cc = c
	f1 = b
	f2 = d
	f3 = bd
	goto a0
ay:
	bV = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[493])))
	eR = Fn8820(m, d, je, bV)
	a = m.M
	if eR != 0 {
		bc = eR
		bd = bV
		goto k
	}
	s = 136
	t = b
	u = d
	v = bV
	goto b
bY:
	ig = m.Env.PyObject_GetAttr(m, H, d4)
	a = m.M
	o = ig
	goto bZ
b0:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ih = m.G9
	if o == ih {
		goto aE
	}
	ii = m.G10
	if o == ii {
		goto aE
	}
	ij = m.G5
	if o != ij {
		goto b2
	}
aE:
	ik = m.G9
	ea = base.B2i32(o == ik)
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto aF
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if ea == 0 {
		goto ay
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[472])))
	I = Fn8756(m, im)
	a = m.M
	if I != 0 {
		goto b4
	}
	s = 133
	t = b
	u = d
	v = 0
	goto b
b2:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto b3
	}
	be = o
	bf = 132
	bg = d8
	goto z
b4:
	in = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[492])))
	io = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if ee == 0 {
		goto b5
	}
	ip = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, I, ed)
	a = m.M
	D = ip
b6:
	ef = 133
	if D != 0 {
		goto b7
	}
	be = I
	bf = ef
	bg = 0
	goto z
b5:
	iq = m.Env.PyObject_GetAttr(m, I, ed)
	a = m.M
	D = iq
	goto b6
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[472])))
	J = Fn8756(m, is)
	a = m.M
	if J == 0 {
		eX = 134
		eY = D
		goto b1
	}
	it = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[494])))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if ej == 0 {
		goto b8
	}
	iv = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, J, ei)
	a = m.M
	U = iv
b9:
	if U == 0 {
		eU = J
		goto aA
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	a6 = 0
	h = Fn8761(m, U, a6, a6)
	a = m.M
	if h == a6 {
		eT = U
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G14
	if bJ != ix {
		goto ca
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo <= 1073741823 {
		goto cb
	}
	i = h
B:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[472])))
	K = Fn8756(m, iL)
	a = m.M
	if K == 0 {
		eT = i
		goto aB
	}
	iM = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[494])))
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if es == 0 {
		goto cc
	}
	iO = m.T0[es].(func(*base.Module, int32, int32) int32)(m, K, er)
	a = m.M
	V = iO
cd:
	if V == 0 {
		eS = K
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	j = Fn8761(m, V, 1, 0)
	a = m.M
	if j != 0 {
		goto ce
	}
	bQ = V
	bR = 134
	bS = D
	bT = i
aK:
	bk = bQ
	bl = c
	bm = bR
	bn = bS
	bo = b
	bp = d
	bq = bT
	goto aY
b8:
	iw = m.Env.PyObject_GetAttr(m, J, ei)
	a = m.M
	U = iw
	goto b9
aL:
	if 1073741823 < bK {
		i = a8
		goto B
	}
	eq = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		i = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a8
	goto B
ca:
	iy = m.G12
	if bJ != iy {
		goto cf
	}
	iz = m.G12
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a7 = iB
aM:
	if a7 == 0 {
		eU = h
		goto aA
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = iJ
	a8 = a7
	goto aL
cb:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	bK = ep
	a8 = h
	goto aL
cf:
	iC = m.G34
	if bJ == iC {
		iD = m.G34
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a7 = iF
		goto aM
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[495])))
	iI = m.Env.PyObject_Format(m, h, iH)
	a = m.M
	a7 = iI
	goto aM
cc:
	iP = m.Env.PyObject_GetAttr(m, K, er)
	a = m.M
	V = iP
	goto cd
cg:
	bU = 0
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		bc = bb
		bd = bU
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		bc = bb
		bd = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bc = bb
	bd = bU
	goto k
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G14
	if bL != iQ {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if ex <= 1073741823 {
		goto ci
	}
	q = j
C:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eC = 25
	eD = 31
	eE = 2
	eF = 7
	bN = Fn8762(m, e+4, 3, i5+i6+1, eB<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eB)>>(uint(eE)%32))&eF|(eA<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eA)>>(uint(eE)%32))&eF))
	a = m.M
	if bN != 0 {
		goto cj
	}
	bQ = q
	bR = 134
	bS = D
	bT = i
	goto aK
aO:
	if 1073741823 < bM {
		q = ba
		goto C
	}
	ez = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		q = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = ba
	goto C
ch:
	iR = m.G12
	if bL != iR {
		goto ck
	}
	iS = m.G12
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	a9 = iU
aP:
	if a9 == 0 {
		eS = j
		goto aC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = a9
	bM = i2
	goto aO
ci:
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	ba = j
	bM = ey
	goto aO
ck:
	iV = m.G34
	if bL == iV {
		iW = m.G34
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		a9 = iY
		goto aP
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[495])))
	i1 = m.Env.PyObject_Format(m, j, i0)
	a = m.M
	a9 = i1
	goto aP
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto aQ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto aR
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if r == 0 {
		eV = bN
		eW = ef
		goto az
	}
	i7 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[488])))
	eK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eK {
		eL = bO
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK + 1
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[488])))
	eL = i9
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eL
	ja = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[497])))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		eN = bP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[497])))
	eN = jc
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = eN
	eO = 0
	bb = Fn8820(m, d, r, eO)
	a = m.M
	if bb != 0 {
		goto cg
	}
	bQ = r
	bR = 133
	bS = eO
	bT = 0
	goto aK
bM:
	if 1073741823 < W {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	if W == 1073741823 {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = f
	goto g
bN:
	bX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2 + 1
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e3 + 1
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	e6 = e + 4
	e7 = 1
	aJ = bX
	bZ = bY
	goto bO
bL:
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ff
	ag = c
	ah = jm
	P = b
	Q = d
	R = l
	goto e
aZ:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fL
	fM = 0
	if fL != 0 {
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = fM
		af = bq
		goto d
	}
	fN = bk
	fO = bl
	fP = bm
	fQ = bn
	fR = bo
	fS = bp
	fT = fM
	fU = bq
	goto E
}
