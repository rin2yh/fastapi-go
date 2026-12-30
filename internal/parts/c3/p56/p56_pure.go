//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p55"
	"unsafe"
)

func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aK, cT, an, ao, aL, ap, aM, cU, cV, aN, cW, aO, cX, aP int32
	var aq, cY, V, cZ, c0, c1, W, aQ, aR, X, aS, ar, as, aT, c2, aU int32
	var c3, aV, c, Y, aW, c4, c5, c6, c7, A, c8, aX, aY, aZ, c9, da int32
	var db, Z, a0, a1, a2, a3, a4, a5, a6, a7, B, I, dc, aa, at, a8 int32
	var n, e, a9, dd, de, J, ab, ba, bb, bc, bd, d, be, bf, bg, df int32
	var au, dg, K, bh, bi, dh, di, dj, bj, i, bk, dk, av, dl, L, bl int32
	var bm, dm, dn, do, bn, k, bo, dp, aw, dq, N, bp, bq, dr, ds, dt int32
	var br, p, bs, bt, bu, bv, du, dv, dw, dx, q, ax, bw, bx, by, bz int32
	var bA, dy, bB, dz, bC, dA, dB, l, bD, ay, dC, dD, O, bE, az, bF int32
	var bG, bH, bI, dE, dF, aA, aB, bJ, bK, bL, bM, C, bN, bO, P, j int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, dG, aC, dH, Q, bY, bZ, dI int32
	var dJ, dK, b0, o, dL, dM, ac, R, b1, b2, b3, b4, dN, b5, aD, dO int32
	var b6, t, S, T, b7, b8, b9, u, ca, cb, cc, cd, ce, cf, cg, D int32
	var ad, ch, ci, cj, ck, cl, cm, cn, co, aE, cp, cq, cr, cs, ct, E int32
	var r, F, v, G, H, cu, cv, cw, cx, ae, af, ag, ah, cy, cz, w int32
	var x, y, cA, cB, cC, cD, cE, f, g, h, cF, dP, aF, aG, aH, aI int32
	var aJ, cG, ai, aj, ak, cH, cI, cJ, cK, cL, s, z, cM, cN, al, cO int32
	var cP, am, cQ, cR, U int32
	var dQ int64
	_, _, _ = c1, c8, db
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aK = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	dQ = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 43921
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	aX = A + 5130
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 1 {
		goto af
	}
	aY = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	if l2 < 1 {
		goto ah
	}
	aZ = A + 21920
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	c9 = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, A+104287, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	a2 = m.G1
	Fn868(m, a2+43902, 349, a2+2649)
	a = m.M
	U = 0
d:
	m.G0 = b + 80
	return U
b:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		U = s
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		U = s
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		U = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	U = s
	goto d
u:
	cL = m.G1
	Fn868(m, cL+43902, cJ, cL+2649)
	a = m.M
	s = 0
	z = cK
	goto b
v:
	cJ = 360
	cK = c
	goto u
w:
	if a4 == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto ak
	}
	n = c
j:
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto al
	}
	cJ = 361
	cK = n
	goto u
am:
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = a3
	goto w
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
an:
	c4 = m.G9
	if c == c4 {
		goto x
	}
	c5 = m.G10
	if c == c5 {
		goto x
	}
	c6 = m.G5
	if c != c6 {
		goto am
	}
x:
	c7 = m.G9
	a4 = base.B2i32(c == c7)
	goto w
q:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto y
	case 1:
		goto ao
	default:
		goto ac
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
r:
	cU = m.G1
	cV = Fn1009(m, l3, l1+l2<<2, b+64, b+56, l2, an, cU+43921)
	a = m.M
	if cV < 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN != 0 {
		aq = aN
		goto ap
	}
	cW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aO {
		goto aq
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO + 1
aq:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aq = aP
ap:
	if l2 != 0 {
		c = aq
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cY != 0 {
		c = aq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 43921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104833
	cZ = m.G12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, V+104287, b+32)
	a = m.M
	goto g
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto r
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto s
y:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if ar != 0 {
		c = ar
		goto e
	}
	c2 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aU {
		goto au
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aU + 1
au:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	c = aV
	goto e
ao:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	ar = X
	goto y
ad:
	aX = A + 5883
	goto ae
af:
	aY = 1
	goto ag
ah:
	aZ = A + 104833
	goto ai
z:
	if 1073741823 < at {
		n = aa
		goto j
	}
	a8 = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		n = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aa
	goto j
aj:
	a7 = 0
	B = m.Env.PySet_New(m, a7)
	a = m.M
	if B == a7 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
	if I == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = B
	at = dc
	goto z
ak:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	aa = c
	at = a6
	goto z
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = 0
	ab = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ab != 0 {
		goto ax
	}
	f = n
	g = J
	h = 362
a:
	cF = m.G1
	Fn868(m, cF+43902, h, cF+2649)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = 0
	aG = e
	aH = f
	aI = dP
	aJ = g
ay:
	if 1073741823 < aI {
		goto B
	}
	cG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aJ == 0 {
		s = aF
		z = aH
		goto b
	}
	ai = aF
	aj = aH
	ak = aJ
az:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		s = ai
		z = aj
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		s = ai
		z = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = ai
	z = aj
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	d = Fn1031(m, n, e)
	a = m.M
	if d == 0 {
		f = n
		g = J
		h = 363
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bg = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if K == 0 {
		goto aA
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		i = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	i = K
E:
	bk = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	dl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dk, av, dl)
	a = m.M
	if L == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		k = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	k = L
F:
	bo = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	dq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aw, dq)
	a = m.M
	if N == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		p = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	p = N
G:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto H
	}
	du = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	q = du
I:
	ax = 364
	if q != 0 {
		goto aD
	}
	bw = 0
	E = p
	r = k
	F = bw
	v = i
	G = ax
	H = bw
f:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if r == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if E == 0 {
		w = F
		x = G
		y = H
		goto m
	}
	ae = E
	af = F
	ag = G
	ah = H
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		w = af
		x = ag
		y = ah
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		w = af
		x = ag
		y = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	w = af
	x = ag
	y = ah
m:
	if y == 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		f = d
		g = w
		h = x
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cC = w
	cD = x
	cE = y
aF:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	f = d
	g = cC
	h = cD
	goto a
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto K
	}
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bi, di)
	a = m.M
	if dj != 0 {
		goto aG
	}
	f = d
	g = J
	h = 364
	goto a
K:
	bj = Fn871(m, au)
	a = m.M
	if bj != 0 {
		i = bj
		goto E
	}
	f = d
	g = J
	h = 364
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
L:
	ct = 0
	E = ct
	r = ct
	F = cq
	v = i
	G = cr
	H = cs
	goto f
M:
	cp = 0
	cq = cp
	cr = 364
	cs = cp
	goto L
aB:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bm, dn)
	a = m.M
	if do == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn871(m, av)
	a = m.M
	if bn == 0 {
		goto M
	}
	k = bn
	goto F
N:
	aE = 0
	E = aE
	r = k
	F = aE
	v = i
	G = 364
	H = aE
	goto f
aC:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aI
	}
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bq, ds)
	a = m.M
	if dt == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	br = Fn871(m, aw)
	a = m.M
	if br == 0 {
		goto N
	}
	p = br
	goto G
H:
	if bt == 0 {
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if dv != 0 {
		dw = Fn872(m, k, p)
		a = m.M
		q = dw
		goto I
	}
aJ:
	dx = Fn873(m, k, p)
	a = m.M
	q = dx
	goto I
aD:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	dy = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[7])))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bC == 0 {
		goto aK
	}
	dA = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, Y, bB)
	a = m.M
	l = dA
aL:
	if l != 0 {
		goto aM
	}
	cq = 0
	cr = ax
	cs = q
	goto L
aK:
	dB = m.Env.PyObject_GetAttr(m, Y, bB)
	a = m.M
	l = dB
	goto aL
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aN:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	O = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), ay)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto n
	}
	az = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		bG = az
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if O == 0 {
		bI = 0
		E = ay
		r = bI
		F = bI
		v = i
		G = ax
		H = q
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dF = m.G21
	if dE == dF {
		goto aP
	}
	C = 0
	bN = b + 68
	bO = -2147483646
	P = i
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn878(m, P, bN, bO)
	a = m.M
	if C == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if j != 0 {
		goto aR
	}
	f = d
	g = 0
	h = 364
	goto a
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
aT:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	C = aB
	bN = b + 64
	bO = 3
	P = aA
	goto aQ
aR:
	bX = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[9])))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aC, dH)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		o = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	o = Q
U:
	dL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = m.G21
	if dL != dM {
		goto aV
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[10])))
	if b5 == 0 {
		goto aY
	}
	t = b5
	S = R
	T = ac
	b7 = 2
	b8 = b + 64
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b9 + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, T, b8, b7, t)
	a = m.M
	if S == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	cg = 365
	if u == 0 {
		f = d
		g = j
		h = cg
		goto a
	}
	D = m.Env.PyNumber_InPlaceOr(m, e, u)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if D == 0 {
		goto a1
	}
	if 1073741823 < ad {
		goto Y
	}
	ch = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		ai = D
		aj = d
		ak = j
		goto az
	}
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	aF = D
	aG = D
	aH = d
	aI = cl
	aJ = j
	goto ay
aU:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aa
	}
	dI = m.G16
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bZ, dJ)
	a = m.M
	if dK != 0 {
		goto a2
	}
	f = d
	g = j
	h = 365
	goto a
aa:
	b0 = Fn871(m, aC)
	a = m.M
	if b0 != 0 {
		o = b0
		goto U
	}
	f = d
	g = j
	h = 365
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a3:
	ae = o
	af = j
	ag = 365
	ah = 0
	goto aE
aY:
	co = 0
	E = ac
	r = co
	F = j
	v = R
	G = 365
	H = co
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	dO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[10])))
	if b6 == aD {
		goto a3
	}
	t = b6
	S = aD
	T = o
	b7 = -2147483647
	b8 = b + 68
	goto aZ
a1:
	if 1073741823 < ad {
		f = d
		g = j
		h = cg
		goto a
	}
	cm = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	cn = 365
	if cm == 0 {
		cC = j
		cD = cn
		cE = u
		goto aF
	}
	f = d
	g = j
	h = cn
	goto a
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ih, b, bF, bG, bH, cV, bI, cW, bJ, cX, bK, cY, bL, cZ, ii int32
	var ij, c0, ik, aQ, c1, ao, il, bM, im, bN, in, bO, io, aR, c2, bP int32
	var bQ, c3, bR, c4, bS, c5, bT, c6, ip, aS, c7, av, iq, c8, c9, ir int32
	var is, it, c, K, f, aw, u, bU, iu, da, iv, db, iw, ix, S, dc int32
	var bV, dd, iy, bW, iz, ax, de, df, iA, iB, iC, bX, bY, T, iD, dg int32
	var iE, dh, iF, iG, U, di, dj, bZ, dk, dl, dm, dn, do, dp, iH, b0 int32
	var iI, ay, dq, dr, iJ, iK, iL, ds, b1, dt, du, dv, V, iM, dw, iN int32
	var dx, iO, iP, s, aT, aU, dy, dz, iQ, dA, iR, dB, iS, iT, F, dC int32
	var dD, dE, dF, iU, iV, iW, iX, v, dG, dH, dI, dJ, iY, dK, iZ, dL int32
	var i0, i1, o, dM, dN, dO, dP, i2, i3, dQ, dR, b2, dS, dT, dU, G int32
	var p, dV, i4, dW, i5, dX, i6, i7, W, dY, i8, i9, aV, dZ, d0, d1 int32
	var d2, az, d3, d4, d5, ja, jb, d6, d7, d8, aW, b3, b4, jc, d9, ea int32
	var eb, ec, aX, ed, t, b5, ee, jd, ef, d, i, je, jf, eg, jg, b6 int32
	var eh, b7, ei, ej, b8, aY, b9, ek, jh, ji, jj, el, em, en, ca, jk int32
	var jl, ap, eo, ep, eq, er, aq, es, et, h, eu, ev, aA, cb, jm, jn int32
	var jo, ew, cc, aB, cd, e, ce, j, cf, g, cg, ex, ey, ez, jp, jq int32
	var eA, eB, jr, ch, js, aC, eC, eD, jt, ju, jv, eE, H, jw, jx, aZ int32
	var ci, eF, eG, eH, eI, aD, eJ, eK, eL, jy, a0, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, jz, cj, jA, aE, eU, eV, jB, jC, jD, eW, ck, aF, eX int32
	var eY, eZ, e0, e1, e2, e3, I, aG, jE, cl, X, jF, e4, cm, e5, cn int32
	var e6, jG, Y, k, l, e7, jH, co, jI, aH, e8, e9, jJ, jK, jL, fa int32
	var cp, fb, J, fc, fd, fe, cq, ff, cr, fg, Z, jM, jN, a1, cs, fh int32
	var fi, fj, fk, aI, ar, fl, fm, aJ, fn, fo, fp, fq, fr, fs, ct, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, jO, jP, as, fD, fE, cu, fF int32
	var jQ, fG, fH, fI, aa, a2, fJ, fK, fL, a3, fM, fN, fO, fP, fQ, fR int32
	var fS, ab, jR, fT, jS, jT, jU, jV, jW, cv, fU, cw, fV, jX, fW, cx int32
	var fX, jY, cy, fY, cz, fZ, f0, cA, f1, f2, f3, a4, f4, f5, f6, a5 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, a6, gf, gg, gh, gi, cB, gj, gk int32
	var gl, aK, cC, cD, cE, cF, cG, cH, jZ, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, cI, w, L, gw, gx, ac, j0, cJ, ad, j1, gy, cK, gz, cL int32
	var gA, j2, ae, q, n, gB, gC, j3, cM, j4, aL, gD, gE, j5, j6, j7 int32
	var cN, N, j8, j9, a7, a8, gF, gG, gH, gI, O, x, gJ, gK, ka, af int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, ag, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, aM, ah, kb, hc int32
	var kc, kd, ke, kf, kg, cO, hd, cP, he, kh, hf, cQ, hg, ki, cR, kj int32
	var a9, hh, ba, hi, hj, hk, bb, hl, hm, hn, ho, hp, hq, hr, bc, hs int32
	var ht, hu, hv, hw, hx, hy, cS, y, z, A, B, C, D, E, P, Q int32
	var R, aN, at, bd, be, ai, bf, au, cT, bg, bh, bi, hz, hA, bj, hB int32
	var hC, hD, hE, hF, hG, bk, hH, hI, hJ, cU, bl, bm, bn, bo, bp, bq int32
	var br, hK, hL, aj, ak, al, r, am, an, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, bs, hU, hV, bt, hW, hX, bu, hY, hZ, bv, h0, h1, bw, h2, h3 int32
	var bx, by, kk, kl, km, bz, h4, h5, bA, h6, h7, bB, h8, h9, bC, ia int32
	var ib, bD, ic, id, ie, aO, aP int32
	var ig, kn, ko, kp int64
	_, _, _ = iq, it, km
	bE = 0
	ih = m.G0
	b = ih - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	ig = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ig
	bF = m.G1
	kn = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	if l3 == bE {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto q
	}
	if bG == 0 {
		goto ar
	}
	switch l2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 18097
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 21920
	iq = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto bp
	}
	c8 = av + 5130
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	if l2 < 4 {
		goto br
	}
	c9 = 5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	ir = m.G12
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, av+104287, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA == 0 {
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h6 {
		goto r
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h7
	if h7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bB == 0 {
		goto s
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h8 {
		goto s
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h9
	if h9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC == 0 {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ia {
		goto t
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ib
	if ib != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bD == 0 {
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ic {
		goto u
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = id
	if id != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	ie = m.G1
	Fn1622(m, ie+18078, 559, ie+2331)
	a = m.M
	aO = 0
	aP = b
g:
	m.G0 = aP + 128
	return aO
q:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == 0 {
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h4 {
		goto f
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h5
	if h5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 18097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21920
	kk = m.G12
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, by+104287, b+32)
	a = m.M
	goto q
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	iu = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[14])))
	iv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if db == bU {
		goto bt
	}
	iw = m.T0[db].(func(*base.Module, int32, int32) int32)(m, u, da)
	a = m.M
	S = iw
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	dc = 0
	bV = 569
	if S == dc {
		goto v
	}
	dd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[15])))
	bW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[16])))
	iz = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bW, iz)
	a = m.M
	if ax == 0 {
		goto bv
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = de + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	T = ax
bx:
	iD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[17])))
	iE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dh == 0 {
		goto by
	}
	iF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, T, dg)
	a = m.M
	U = iF
bz:
	if U == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < di {
		goto ax
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dk = m.Env.PySequence_Contains(m, U, S)
	a = m.M
	if dk < bZ {
		P = bZ
		Q = U
		R = bV
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto ay
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	if dk != 1 {
		goto bA
	}
	dp = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[15])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[16])))
	iI = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iH, b0, iI)
	a = m.M
	if ay == 0 {
		goto bB
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	V = ay
bD:
	iM = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[17])))
	iN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if dx == 0 {
		goto bE
	}
	iO = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, V, dw)
	a = m.M
	s = iO
bF:
	aT = 0
	aU = 570
	if s == aT {
		goto aA
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto aB
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	iQ = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[14])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dB == 0 {
		goto bG
	}
	iS = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, u, dA)
	a = m.M
	F = iS
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	if F == 0 {
		P = s
		Q = aT
		R = aU
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+56))
	if dE == 0 {
		goto aC
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF == 0 {
		goto aC
	}
	iU = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	v = iU
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if v == 0 {
		P = s
		Q = aT
		R = aU
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto aE
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dI {
		goto aF
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dJ
	if dJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	iY = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[18])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if dL == 0 {
		goto bI
	}
	i0 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, v, dK)
	a = m.M
	o = i0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if o == 0 {
		goto aA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		goto aG
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dO + 1
bK:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dQ = m.Env.PyObject_VectorcallMethod(m, i3, b+64, int32(-2147483647), dP)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if dR < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
w:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if dQ == G {
		at = G
		bd = G
		be = G
		ai = b
		bf = G
		au = G
		cT = aU
		bg = G
		bh = G
		goto aH
	}
	p = dQ
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dV + 1
bN:
	i4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[20])))
	i5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if dX == 0 {
		goto bO
	}
	i6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, u, dW)
	a = m.M
	W = i6
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	dY = 574
	if W != 0 {
		goto bQ
	}
	b3 = 0
	b4 = dY
aI:
	ea = b3
	eb = 0
	ec = b4
bR:
	aX = 0
	y = ea
	z = aX
	A = aX
	B = aX
	C = eb
	D = ec
	E = aX
a:
	at = y
	bd = z
	be = A
	ai = b
	bf = B
	au = C
	cT = D
	bg = E
	bh = p
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+124))
	if bi == 0 {
		goto x
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		goto x
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+120))
	if bj == 0 {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto y
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if au == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hD {
		goto z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hE
	if hE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	hF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hF {
		goto A
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hG
	if hG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	if bk == 0 {
		goto B
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hH {
		goto B
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hI
	if hI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	hJ = m.G1
	Fn1622(m, hJ+18078, cT, hJ+2331)
	a = m.M
	cU = 0
	if bh == cU {
		aj = cU
		ak = bd
		al = be
		r = ai
		am = bf
		an = bg
		goto C
	}
	bl = cU
	bm = bd
	bn = be
	bo = ai
	bp = bf
	bq = bg
	br = bh
bS:
	hK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hK {
		aj = bl
		ak = bm
		al = bn
		r = bo
		am = bp
		an = bq
		goto C
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hL
	if hL != 0 {
		aj = bl
		ak = bm
		al = bn
		r = bo
		am = bp
		an = bq
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aj = bl
	ak = bm
	al = bn
	r = bo
	am = bp
	an = bq
C:
	if ak == 0 {
		goto D
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto D
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	hO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hO {
		goto E
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hP
	if hP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if am == 0 {
		goto F
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hQ {
		goto F
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hR
	if hR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	if an == 0 {
		goto G
	}
	hS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hS {
		goto G
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hT
	if hT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if bs == 0 {
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hU {
		goto H
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hV
	if hV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if bt == 0 {
		goto I
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hW {
		goto I
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX
	if hX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if bu == 0 {
		goto J
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hY {
		goto J
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hZ
	if hZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if bv == 0 {
		goto K
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h0 {
		goto K
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h1
	if h1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if bw == 0 {
		aO = aj
		aP = r
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h2 {
		aO = aj
		aP = r
		goto g
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h3
	if h3 != 0 {
		aO = aj
		aP = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aO = aj
	aP = r
	goto g
ar:
	switch l2 + -4 {
	case 0:
		bP = bE
		goto aJ
	case 1:
		goto bT
	default:
		goto bo
	}
as:
	ii = m.G1
	ij = Fn1721(m, l3, l1+l2<<2, b+64, b+96, l2, bG, ii+18097)
	a = m.M
	if ij < 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c0 != 0 {
		ao = c0
		goto bU
	}
	ik = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[21])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c1 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	ao = aQ
bU:
	if 3 < uint32(l2) {
		c = ao
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if il != 0 {
		goto bW
	}
	bx = l2
	goto h
at:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	goto as
au:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	goto at
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cX {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	goto au
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cW + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	goto av
bn:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	goto aw
bW:
	bM = l2 + 1
	if bM == 4 {
		c = ao
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if im == 0 {
		bx = bM
		goto h
	}
	bN = l2 + 2
	if bN == 4 {
		c = ao
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if in == 0 {
		bx = bN
		goto h
	}
	bO = l2 + 3
	if bO == 4 {
		c = ao
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(b+96+bO<<2)))
	if io == 0 {
		bx = bO
		goto h
	}
	c = ao
	goto c
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c4 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c6 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	if bP != 0 {
		c = bP
		goto c
	}
	ip = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[21])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	c = aS
	goto c
bT:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	bP = aR
	goto aJ
bp:
	c8 = av + 5883
	goto bq
br:
	c9 = 4
	goto bs
bt:
	ix = m.Env.PyObject_GetAttr(m, u, da)
	a = m.M
	S = ix
	goto bu
b:
	aN = 0
	at = P
	bd = aN
	be = aN
	ai = b
	bf = aN
	au = Q
	cT = R
	bg = aN
	bh = aN
	goto aH
v:
	P = dc
	Q = 0
	R = bV
	goto b
bv:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto aK
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, df, iB)
	a = m.M
	if iC != 0 {
		goto b8
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	P = bX
	Q = bX
	R = bV
	goto b
aK:
	bY = Fn1634(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	if bY == 0 {
		goto v
	}
	T = bY
	goto bx
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
by:
	iG = m.Env.PyObject_GetAttr(m, T, dg)
	a = m.M
	U = iG
	goto bz
aA:
	P = 0
	Q = aT
	R = aU
	goto b
bA:
	du = m.Env.PyDict_New(m)
	a = m.M
	if du != 0 {
		p = du
		goto bM
	}
	dv = 0
	P = dv
	Q = dv
	R = 572
	goto b
bB:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aL
	}
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dr, iK)
	a = m.M
	if iL != 0 {
		goto b9
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = ds
ca:
	P = dt
	Q = 0
	R = 570
	goto b
aL:
	b1 = Fn1634(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	if b1 != 0 {
		V = b1
		goto bD
	}
	dt = 0
	goto ca
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
bE:
	iP = m.Env.PyObject_GetAttr(m, V, dw)
	a = m.M
	s = iP
	goto bF
bG:
	iT = m.Env.PyObject_GetAttr(m, u, dA)
	a = m.M
	F = iT
	goto bH
aC:
	if dD == 0 {
		goto cb
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	if iV != 0 {
		iW = Fn1639(m, s, F)
		a = m.M
		v = iW
		goto aD
	}
cb:
	iX = Fn1640(m, s, F)
	a = m.M
	v = iX
	goto aD
bI:
	i1 = m.Env.PyObject_GetAttr(m, v, dK)
	a = m.M
	o = i1
	goto bJ
bL:
	b2 = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dT = b2
cd:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
cc:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS
	goto cd
bO:
	i7 = m.Env.PyObject_GetAttr(m, u, dW)
	a = m.M
	W = i7
	goto bP
aM:
	ee = b + 64 | 4
	jd = m.G18
	ef = base.B2i32(c == jd)
	d = 0
	i = ed
d:
	if b5 != 0 {
		goto ce
	}
	je = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jf = m.G32
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if je != jf {
		goto cf
	}
	if eg <= i {
		goto i
	}
	jg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(jg+i<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eh < 1073741824 {
		ej = eh
		b8 = b6
		goto aN
	}
	aY = b6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	w = aY
	L = i + 1
cg:
	if d == 0 {
		goto L
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto L
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gx
	if gx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cJ = j0
ch:
	ad = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if ad == 0 {
		goto ci
	}
	j1 = m.G5
	if ad != j1 {
		goto cj
	}
ci:
	gy = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if gy != 0 {
		cJ = gy
		goto ch
	}
	cK = 0
	ae = cK
	q = cK
	n = cK
ck:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	gC = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[15])))
	cM = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[22])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cM, j4)
	a = m.M
	if aL == gB {
		goto cl
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gD + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	N = aL
cn:
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j9 = m.G21
	if j8 == j9 {
		goto co
	}
	O = N
	x = 0
	gJ = -2147483647
	gK = ee
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ka = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[23])))
	if af == 0 {
		goto cq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gL {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gL + 1
cr:
	gM = m.Env.PyObject_Vectorcall(m, O, gK, gJ, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gM
	if x == 0 {
		goto M
	}
	gN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gN {
		goto M
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gP {
		goto aP
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gQ
	if gQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	gR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gM == gT {
		goto cs
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gU {
		goto aR
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gV
	if gV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aR:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	if n == gW {
		goto N
	}
	gX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gX {
		goto N
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gY
	if gY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if ae == 0 {
		goto O
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gZ {
		goto O
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g0
	if g0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	if q == 0 {
		d = w
		i = L
		goto d
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		d = w
		i = L
		goto d
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		d = w
		i = L
		goto d
	}
ct:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = w
	i = L
	goto d
cu:
	jc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jc)+112))
	if d9 != 0 {
		ed = -1
		t = aW
		b5 = d9
		goto aM
	}
	ea = az
	eb = aW
	ec = d8
	goto bR
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, i9, b+64, int32(-2147483645), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto aS
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto aT
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	if aV == az {
		b3 = az
		b4 = dY
		goto aI
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d3 {
		goto aU
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4
	if d4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ja = m.G32
	if d5 == ja {
		goto cv
	}
	jb = m.G31
	if d5 != jb {
		goto cw
	}
cv:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		d7 = 0
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6 + 1
	d7 = 0
cx:
	ed = d7
	t = aw
	b5 = 0
	goto aM
cw:
	d8 = 576
	aW = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if aW != 0 {
		goto cu
	}
	b3 = az
	b4 = d8
	goto aI
aV:
	cI = 0
	y = gt
	z = d
	A = cI
	B = cI
	C = gu
	D = gv
	E = cI
	goto a
i:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto aW
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = en + 1
cy:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ap = m.Env.PyObject_VectorcallMethod(m, jl, b+64, int32(-2147483647), ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto aX
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
	er = 582
	if ap == eq {
		goto P
	}
	aq = m.Env.PySet_New(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq == 0 {
		goto P
	}
	es = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < es {
		goto aY
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = et
	if et != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	h = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	if h == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eu {
		goto aZ
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ev
	if ev != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aZ:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	cb = m.Env.PyIter_Next(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	if cb == aA {
		cF = aA
		cG = aA
		cH = aA
		goto cz
	}
	jm = m.G5
	jn = m.G10
	jo = m.G9
	ew = base.B2i32(K == jo)
	cc = 0
	cd = cc
	ce = cb
	cf = cc
	cg = cc
	aB = cd
	e = ce
	j = cf
	g = cg
cA:
	if aB == 0 {
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ez
	jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+87)))
	if jq&16 == ez {
		goto cB
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	eB = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[15])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[26])))
	js = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jr, ch, js)
	a = m.M
	if aC == eA {
		goto cC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		H = aC
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC + 1
	H = aC
a0:
	jw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jx = m.G21
	if jw == jx {
		goto cD
	}
	aD = H
	eJ = 0
	eK = b + 68
	eL = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	jy = Fn1628(m, aD, eK, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jy
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto a1
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eQ == 0 {
		goto S
	}
	if j == 0 {
		goto T
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = eQ
j:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	cl = jE
cF:
	X = *(*int32)(unsafe.Add(a, uint32(cl)))
	if X == 0 {
		goto cG
	}
	jF = m.G5
	if X != jF {
		goto cH
	}
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if e4 != 0 {
		cl = e4
		goto cF
	}
	cm = 0
	Y = cm
	k = cm
	l = cm
cI:
	e7 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[15])))
	co = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[27])))
	jI = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jH, co, jI)
	a = m.M
	if aH == 0 {
		goto cJ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e8 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	J = aH
cL:
	if ew|(base.B2i32(K == jn)|base.B2i32(K == jm)) != 0 {
		fd = ew
		goto a2
	}
	fc = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= fc {
		fd = fc
		goto a2
	}
	aa = J
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto V
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto V
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fK
	if fK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
V:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fL
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a3 == fL {
		goto W
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fM {
		goto W
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fN
	if fN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
W:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	if aa == fO {
		goto X
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if fS == fR {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if ab == c {
		goto Y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if fT&67108864 == 0 {
		goto cM
	}
	jS = Fn1632(m, ab, c)
	a = m.M
	cy = jS
a3:
	if cy == 0 {
		goto k
	}
Y:
	fY = m.G1
	Fn1622(m, fY+18078, 591, fY+2331)
	a = m.M
	Fn1623(m, aG, b+124, b+116, b+120)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fZ {
		goto a4
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	if f0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
a5:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == f3 {
		goto Z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f4 {
		goto Z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f5
	if f5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	f6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = Y
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f7
	if a5 == f7 {
		goto aa
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if k == 0 {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto ab
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if l == 0 {
		aK = g
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		aK = g
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		aK = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aK = g
l:
	cC = I
	cD = aK
cN:
	cE = m.Env.PyIter_Next(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	if cE != 0 {
		cd = e
		ce = cE
		cf = cC
		cg = cD
		aB = cd
		e = ce
		j = cf
		g = cg
		goto cA
	}
	cF = e
	cG = cC
	cH = cD
cz:
	jZ = Fn1758(m)
	a = m.M
	if jZ == 0 {
		goto cO
	}
	y = 0
	z = d
	A = cF
	B = cG
	C = h
	D = er
	E = cH
	goto a
ce:
	b9 = m.T0[b5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	if b9 != 0 {
		w = b9
		L = i
		goto cg
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto i
	}
	jh = m.G23
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = Fn1655(m, ek, ji)
	a = m.M
	if jj != 0 {
		goto cP
	}
	gt = 0
	gu = t
	gv = 576
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(b8))) = ej + 1
	aY = b8
	goto aO
cf:
	if eg <= i {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t+16+i<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		aY = b7
		goto aO
	}
	ej = ei
	b8 = b7
	goto aN
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
P:
	gt = ca
	gu = 0
	gv = er
	goto aV
S:
	y = 0
	z = d
	A = e
	B = j
	C = h
	D = 584
	E = g
	goto a
cQ:
	y = cB
	z = d
	A = e
	B = I
	C = h
	D = gj
	E = g
	goto a
ac:
	goto cQ
cB:
	eT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[15])))
	cj = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[26])))
	jA = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cj, jA)
	a = m.M
	if aE == 0 {
		goto cR
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eU {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = aE
cT:
	eX = m.Env.PyObject_IsInstance(m, e, aF)
	a = m.M
	if eX == -1 {
		goto a6
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto a7
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e0
	if eX == e0 {
		cC = j
		cD = g
		goto cN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e1 + 1
cU:
	if j == 0 {
		I = e
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		I = e
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e3
	if e3 != 0 {
		I = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = e
	goto j
cC:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cV
	}
	jt = m.G16
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eD, ju)
	a = m.M
	if jv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eE = Fn1634(m, ch)
	a = m.M
	if eE == 0 {
		goto S
	}
	H = eE
	goto a0
cD:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	ci = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eF + 1
cW:
	eG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eG + 1
cX:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto a8
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a8:
	aD = ci
	eJ = aZ
	eK = b + 64
	eL = 2
	goto cE
a6:
	y = 0
	z = d
	A = e
	B = j
	C = h
	D = 585
	E = g
	goto a
cR:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto a9
	}
	jB = m.G16
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eV, jC)
	a = m.M
	if jD != 0 {
		goto cY
	}
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eW
	y = eW
	z = d
	A = e
	B = j
	C = h
	D = 585
	E = g
	goto a
a9:
	ck = Fn1634(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	if ck == 0 {
		goto a6
	}
	aF = ck
	goto cT
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
cH:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e5 + 1
cZ:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
c0:
	jG = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	Y = X
	k = cn
	l = jG
	goto cI
cJ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto ba
	}
	jJ = m.G16
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, e9, jK)
	a = m.M
	if jL != 0 {
		goto c1
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	aa = fa
	goto U
ba:
	cp = Fn1634(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	fb = 0
	if cp == fb {
		aa = fb
		goto U
	}
	J = cp
	goto cL
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
a2:
	if fd == 0 {
		goto c2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if fe < 1073741824 {
		cr = K
		fg = fe
		goto bb
	}
	Z = K
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	jM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jN = m.G21
	if jM == jN {
		goto c3
	}
	aI = J
	ar = 0
	fl = -2147483645
	fm = ee
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aJ = Fn1628(m, aI, fm, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	if ar == 0 {
		goto ad
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fn {
		goto ad
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fo
	if fo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto bd
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto be
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	if aJ == ct {
		aa = ct
		goto U
	}
	if g == 0 {
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	if k == fv {
		goto af
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto af
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if Y == 0 {
		goto ag
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ag
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if l == 0 {
		goto ah
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto ah
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fC + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	as = m.Env.PyObject_VectorcallMethod(m, jP, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto bf
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	if as == cu {
		fI = cu
		goto bg
	}
	fF = 0
	jQ = m.Env.PyObject_SetItem(m, f, aJ, as)
	a = m.M
	if jQ < fF {
		fI = fF
		goto bg
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fG {
		goto bh
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fH
	if fH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aK = aJ
	goto l
bb:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fg + 1
	Z = cr
	goto bc
c2:
	cq = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ff {
		Z = cq
		goto bc
	}
	cr = cq
	fg = ff
	goto bb
c3:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fh {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fh + 1
c6:
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	fj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fj {
		goto bi
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fk
	if fk != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	aI = a1
	ar = cs
	fl = 4
	fm = b + 64
	goto c4
bg:
	y = fI
	z = d
	A = e
	B = I
	C = h
	D = 595
	E = aJ
	goto a
k:
	ge = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = Y
	if a6 == 0 {
		goto ai
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	if k == 0 {
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		goto aj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gi
	if gi != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cB = 0
	gj = 591
	if l == cB {
		goto ac
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gk {
		goto ac
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gl
	if gl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = cB
	z = d
	A = e
	B = I
	C = h
	D = gj
	E = g
	goto a
cM:
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto m
	}
	if -1 < fT {
		goto m
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if jV&1073741824 == 0 {
		goto m
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if jW&64 == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cv == 0 {
		goto c8
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if fU < 1 {
		goto k
	}
	cw = cv + 16
	fV = fU
c9:
	jX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jX == c {
		goto Y
	}
	fW = fV + -1
	if fW == 0 {
		goto k
	}
	cw = cw + 4
	fV = fW
	goto c9
m:
	jY = m.Env.PyErr_GivenExceptionMatches(m, ab, c)
	a = m.M
	cy = jY
	goto a3
c8:
	cx = ab
da:
	if cx == 0 {
		goto db
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if fX == c {
		goto Y
	}
	cx = fX
	goto da
db:
	cy = ef
	goto a3
cO:
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto bj
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	gp = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		gs = gp
		goto dc
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = gq + 1
	gs = gr
dc:
	bl = gs
	bm = d
	bn = cF
	bo = b
	bp = cG
	bq = cH
	br = p
	goto bS
cj:
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz + 1
dd:
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gA {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gA + 1
de:
	j2 = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	ae = ad
	q = j2
	n = cL
	goto ck
n:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hb
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if aM == hb {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if ah != c {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = 0
	ba = aM
dg:
	hi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hi {
		goto ak
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hj
	if hj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ak:
	hk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = ae
	if bb == 0 {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
al:
	if n == 0 {
		goto am
	}
	hn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	if q == 0 {
		d = w
		i = L
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hp {
		d = w
		i = L
		goto d
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hq
	if hq != 0 {
		d = w
		i = L
		goto d
	}
	goto ct
cq:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g6
	if x == g6 {
		goto an
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g7 {
		goto an
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g8
	if g8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g9 {
		goto n
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ha
	if ha != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto n
e:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	goto n
cl:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dh
	}
	j5 = m.G16
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, gE, j6)
	a = m.M
	if j7 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	cN = Fn1634(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	if cN == 0 {
		goto e
	}
	N = cN
	goto cn
co:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gF {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gF + 1
di:
	gG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gG {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gG + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	O = a8
	x = a7
	gJ = 2
	gK = b + 64
	goto cp
cs:
	if ag == 0 {
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g3 {
		goto e
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g4
	if g4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
o:
	hr = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ae
	if bc == 0 {
		goto ao
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hs {
		goto ao
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ht
	if ht != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ao:
	if n == 0 {
		goto ap
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	hw = 0
	if q == hw {
		goto aq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hx {
		goto aq
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	if hy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	cS = 0
	y = hw
	z = w
	A = cS
	B = cS
	C = t
	D = 578
	E = cS
	goto a
df:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if hc&67108864 == 0 {
		goto dk
	}
	kc = Fn1632(m, ah, c)
	a = m.M
	cR = kc
bl:
	if cR == 0 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	a9 = kj
bm:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = hh
	if a9 == hh {
		goto ak
	}
	ba = a9
	goto dg
dk:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+84))
	if -1 < ke {
		goto p
	}
	if -1 < hc {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	if kf&1073741824 == 0 {
		goto p
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if kg&64 == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+172))
	if cO == 0 {
		goto dl
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if hd < 1 {
		goto o
	}
	cP = cO + 16
	he = hd
dm:
	kh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if kh == c {
		a9 = aM
		goto bm
	}
	hf = he + -1
	if hf == 0 {
		goto o
	}
	cP = cP + 4
	he = hf
	goto dm
p:
	ki = m.Env.PyErr_GivenExceptionMatches(m, ah, c)
	a = m.M
	cR = ki
	goto bl
dl:
	cQ = ah
dn:
	if cQ == 0 {
		goto do
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cQ)+128))
	if hg == c {
		a9 = aM
		goto bm
	}
	cQ = hg
	goto dn
do:
	cR = ef
	goto bl
}
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g3, c, cA, g4, a8, cB, bE, cC, bF, cD, g5, g6, bG, cE, bH, cF int32
	var a9, g7, g8, g9, ha, hb, cG, bI, bJ, cH, hc, cI, cJ, bK, aj, ak int32
	var hd, he, hf, hg, cK, hh, cL, b, bL, hi, cM, hj, hk, d, hl, cN int32
	var hm, cO, hn, ho, al, am, w, cP, cQ, hp, hq, cR, hr, cS, hs, ht int32
	var g, aJ, hu, cT, hv, hw, bM, cU, hx, cV, cW, hy, cX, hz, aK, bN int32
	var cY, bO, cZ, c0, c1, c2, aL, bP, c3, bQ, bR, bS, hA, hB, bT, c4 int32
	var hC, hD, hE, hF, hG, c5, hH, hI, c6, hJ, hK, hL, hM, hN, c7, hO int32
	var hP, hQ, hR, x, hS, hT, hU, hV, hW, ba, c8, c9, da, hX, hY, aM int32
	var db, bb, y, hZ, h0, h1, h2, h3, bc, dc, dd, I, de, n, df, dg int32
	var S, h4, h5, J, h6, dh, h7, di, h8, h9, s, dj, dk, ia, dl, ib int32
	var dm, ic, id, T, ie, ig, bU, bV, dn, do, dp, dq, an, bd, dr, ds int32
	var ih, U, dt, aN, du, dv, dw, dx, dy, dz, bW, dA, dB, dC, aO, dD int32
	var dE, ii, dF, ij, dG, ik, il, ao, V, dH, dI, im, in, dJ, io, dK int32
	var ip, iq, e, aP, ir, dL, is, it, bX, dM, iu, dN, dO, iv, be, dP int32
	var iw, aQ, bY, dQ, bZ, dR, dS, dT, dU, aR, dV, b0, b1, b2, ix, iy int32
	var b3, dW, iz, b4, dX, iA, dY, dZ, z, iB, iC, iD, iE, iF, bf, d0 int32
	var d1, iG, iH, iI, d2, iJ, iK, d3, iL, iM, iN, iO, iP, d4, iQ, iR int32
	var iS, iT, A, iU, iV, iW, iX, iY, bg, d5, d6, iZ, i0, aS, d7, bh int32
	var B, i1, i2, i3, i4, i5, bi, d8, d9, b5, b6, K, ea, i, eb, ec int32
	var L, i6, i7, N, i8, ed, i9, ee, ja, jb, t, ef, eg, jc, eh, jd int32
	var ei, je, jf, W, jg, jh, b7, b8, ej, ek, el, em, ap, bj, en, eo int32
	var ji, X, ep, aT, eq, er, es, et, eu, ev, aU, ew, ex, ey, jj, ez int32
	var jk, eA, jl, jm, aq, ar, eB, eC, jn, jo, eD, jp, eE, jq, jr, h int32
	var aV, js, eF, jt, ju, b9, eG, jv, eH, eI, ca, C, jw, jx, jy, jz int32
	var jA, bk, eJ, eK, jB, eL, jC, aW, cb, eM, cc, eN, eO, eP, eQ, aX int32
	var cd, eR, ce, cf, cg, jD, jE, ch, eS, jF, jG, jH, jI, jJ, eT, jK int32
	var jL, eU, jM, jN, jO, jP, jQ, eV, jR, jS, jT, jU, ci, D, jV, jW int32
	var jX, jY, jZ, bl, eW, eX, O, eY, j0, j1, aY, eZ, bm, o, e0, e1 int32
	var Y, j2, j3, P, j4, e2, j5, e3, j6, j7, u, e4, e5, j8, e6, j9 int32
	var e7, ka, kb, Z, kc, kd, cj, ck, e8, e9, fa, fb, bn, fc, as, fd int32
	var ke, aa, fe, aZ, ff, fg, fh, fi, fj, fk, bo, fl, fm, fn, fo, fp int32
	var fq, fr, kf, fs, kg, ft, kh, ki, at, ab, fu, fv, kj, kk, fw, kl int32
	var fx, km, kn, f, a0, ko, fy, kp, kq, cl, fz, kr, fA, fB, E, ks int32
	var kt, ku, kv, kw, bp, fC, fD, kx, bq, fE, ky, a1, cm, fF, cn, fG int32
	var fH, fI, fJ, a2, fK, co, cp, cq, kz, kA, cr, fL, kB, cs, fM, kC int32
	var fN, fO, F, kD, kE, kF, kG, kH, br, fP, fQ, kI, kJ, kK, fR, kL int32
	var kM, fS, kN, kO, kP, kQ, kR, fT, kS, kT, kU, kV, G, kW, kX, kY int32
	var kZ, k0, bs, fU, fV, ct, cu, Q, fW, k1, k2, a3, fX, bt, j, fY int32
	var fZ, ac, k3, k4, R, k5, f0, k6, f1, k7, k8, v, f2, f3, k9, f4 int32
	var la, f5, lb, lc, ad, ld, le, cv, cw, f6, f7, f8, f9, ga, au, bu int32
	var gb, lf, ae, gc, a4, gd, ge, gf, gg, gh, gi, bv, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, cx, gu, gv, gw, gx, cy, p, q, af, ag int32
	var ah, cz, r, k, l, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, av int32
	var aw, ax, ay, az, aA, aB, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, bw, bx, by, gS, gT, H, ai, bz, gU, gV, bA, gW, gX, a5, bB int32
	var lg, lh, li, bC, gY, gZ, bD, g0, g1, g2, a6, a7 int32
	var lj int64
	var lk, ll, aD, lm, ln, aE, aF, lo, lp, aG, lq, lr, aH, aI float64
	_, _ = g9, li
	g3 = m.G0
	c = g3 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	cA = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g4
	lj = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lj
	if l3 == 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto w
	}
	if a8 == 0 {
		goto N
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto O
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 29287
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9 + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 21920
	g7 = m.G12
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a9+104287, c)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bD == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	g2 = m.G1
	Fn2089(m, g2+29264, 188, g2+1200)
	a = m.M
	a6 = c
	a7 = 0
y:
	m.G0 = a6 + 80
	return a7
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bC == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bB + 29287
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bB + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bB + 21920
	lg = m.G12
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_Format(m, lh, bB+104287, c+32)
	a = m.M
	goto w
aQ:
	a5 = aj + 2
	goto u
aR:
	a5 = aj + 3
	goto u
z:
	hh = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[31])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hi = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cM == 0 {
		goto aS
	}
	hj = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bL, cL)
	a = m.M
	d = hj
aT:
	if d == 0 {
		goto aU
	}
	hl = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[32])))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cO == 0 {
		goto aV
	}
	hn = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, d, cN)
	a = m.M
	al = hn
aW:
	am = 190
	w = 0
	if al == w {
		r = am
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	hp = m.G5
	if al == hp {
		goto Q
	}
	hq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[32])))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cS == 0 {
		goto aX
	}
	hs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	g = hs
aY:
	if g == 0 {
		r = am
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G29
	if aJ != hu {
		goto aZ
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G29
	if cT != hv {
		goto a0
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ll = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_gt(lk, ll) == 0 {
		goto h
	}
	n = 1
d:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if n != 0 {
		goto Q
	}
	S = 191
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[33])))
	J = Fn2082(m, h5)
	a = m.M
	if J == 0 {
		r = S
		goto f
	}
	h6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[34])))
	h7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	di = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if di == 0 {
		goto a1
	}
	h8 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, J, dh)
	a = m.M
	s = h8
a2:
	if s == 0 {
		gw = S
		gx = J
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto T
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	ia = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[32])))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dm == 0 {
		goto a3
	}
	ic = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, d, dl)
	a = m.M
	T = ic
a4:
	if T == 0 {
		gu = S
		gv = s
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G21
	if ie == ig {
		goto a5
	}
	an = s
	bd = 0
	dr = c + 60
	ds = -2147483648
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bd
	ih = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[35])))
	if U == 0 {
		dA = T
		dB = an
		dC = bd
		goto a7
	}
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dt + 1
a8:
	aN = m.Env.PyObject_Vectorcall(m, an, dr, ds, U)
	a = m.M
	Fn2065(m, bd)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto W
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dy {
		goto X
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	if aN != 0 {
		goto a9
	}
	bW = 0
	dA = bW
	dB = bW
	dC = bW
a7:
	av = S
	aw = d
	ax = c
	ay = dA
	az = w
	aA = dB
	aB = dC
	aC = 0
v:
	gI = 0
	gJ = av
	gK = aw
	gL = ax
	gM = ay
	gN = az
	gO = aA
	gP = aB
	gQ = aC
ba:
	Fn2065(m, gI)
	a = m.M
	Fn2065(m, gP)
	a = m.M
	Fn2065(m, gM)
	a = m.M
	Fn2065(m, gO)
	a = m.M
	Fn2065(m, gQ)
	a = m.M
	gR = m.G1
	Fn2089(m, gR+29264, gJ, gR+1200)
	a = m.M
	bw = gK
	bx = gL
	by = gN
bb:
	gS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gS {
		H = bx
		ai = by
		goto F
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gT
	if gT != 0 {
		H = bx
		ai = by
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	H = bx
	ai = by
F:
	bz = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if bz == 0 {
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gU {
		goto G
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gV
	if gV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+76))
	if bA == 0 {
		a6 = H
		a7 = ai
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gW {
		a6 = H
		a7 = ai
		goto y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gX
	if gX != 0 {
		a6 = H
		a7 = ai
		goto y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a6 = H
	a7 = ai
	goto y
Y:
	cG = (2 - l2) & 3
	if cG == 0 {
		bK = l2
		goto bc
	}
	bI = l2
	bJ = c + 72 + l2<<2
	cH = cG
bd:
	hc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hc == 0 {
		a5 = bI
		goto u
	}
	cI = bI + 1
	cJ = cH + -1
	if cJ != 0 {
		bI = cI
		bJ = bJ + 4
		cH = cJ
		goto bd
	}
	bK = cI
bc:
	if uint32(l2+1) < 3 {
		goto z
	}
	aj = bK
	ak = c + 72 + bK<<2
be:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hd == 0 {
		a5 = aj
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if he != 0 {
		goto bf
	}
	a5 = aj + 1
	goto u
aN:
	ha = m.G1
	hb = Fn2217(m, l3, cB, c+56, c+72, l2, a8, ha+29287)
	a = m.M
	if hb < 0 {
		goto w
	}
	goto Y
N:
	if l2 != 2 {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cE + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cF + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bH
	goto z
O:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cD + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bF
	g5 = m.G1
	g6 = Fn2217(m, l3, cB, c+56, c+72, l2, a8, g5+29287)
	a = m.M
	if g6 < 0 {
		goto w
	}
	if 1 < uint32(l2) {
		goto z
	}
	goto Y
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cC {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cC + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bE
	goto O
bf:
	hf = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if hf == 0 {
		goto aQ
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if hg == 0 {
		goto aR
	}
	cK = aj + 4
	if cK != 2 {
		aj = cK
		ak = ak + 16
		goto be
	}
	goto z
aS:
	hk = m.Env.PyObject_GetAttr(m, bL, cL)
	a = m.M
	d = hk
	goto aT
Z:
	av = gB
	aw = gC
	ax = gD
	ay = gE
	az = gF
	aA = gG
	aB = 0
	aC = gH
	goto v
aa:
	gB = gy
	gC = d
	gD = c
	gE = 0
	gF = w
	gG = gz
	gH = gA
	goto Z
c:
	gy = k
	gz = 0
	gA = l
	goto aa
f:
	k = r
	l = 0
	goto c
l:
	cz = 0
	gI = af
	gJ = ag
	gK = d
	gL = c
	gM = cz
	gN = w
	gO = cz
	gP = cz
	gQ = ah
	goto ba
g:
	af = p
	ag = q
	ah = 0
	goto l
S:
	cy = 0
	av = gw
	aw = d
	ax = c
	ay = gx
	az = w
	aA = cy
	aB = cy
	aC = cy
	goto v
U:
	gy = gu
	gz = gv
	gA = 0
	goto aa
Q:
	ii = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[36])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dG == 0 {
		goto bk
	}
	ik = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	ao = ik
bl:
	V = 192
	if ao == 0 {
		r = V
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	im = m.G5
	if ao == im {
		goto ac
	}
	in = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[36])))
	io = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dK == 0 {
		goto bm
	}
	ip = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	e = ip
bn:
	if e == 0 {
		r = V
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = m.G29
	if aP != ir {
		goto bo
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = m.G29
	if dL != is {
		goto bp
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ln = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(lm, ln) == 0 {
		goto i
	}
	i = 1
a:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto ad
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	if ec != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if i != 0 {
		goto ac
	}
	L = 193
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[33])))
	N = Fn2082(m, i7)
	a = m.M
	if N == 0 {
		r = L
		goto f
	}
	i8 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[37])))
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ee == 0 {
		goto bq
	}
	ja = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, N, ed)
	a = m.M
	t = ja
br:
	if t == 0 {
		k = L
		l = N
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	jc = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[36])))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ei == 0 {
		goto bs
	}
	je = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	W = je
bt:
	if W == 0 {
		gw = L
		gx = t
		goto S
	}
	jg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jh = m.G21
	if jg == jh {
		goto bu
	}
	ap = t
	bj = 0
	en = c + 60
	eo = -2147483648
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	ji = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[35])))
	if X == 0 {
		gB = L
		gC = d
		gD = c
		gE = ap
		gF = w
		gG = bj
		gH = W
		goto Z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ep + 1
bw:
	aT = m.Env.PyObject_Vectorcall(m, ap, en, eo, X)
	a = m.M
	Fn2065(m, bj)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto af
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	es = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < es {
		goto ag
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = et
	if et != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eu {
		goto ah
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ev
	if ev != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	aU = 0
	if aT == aU {
		k = L
		l = aU
		goto c
	}
	ew = 0
	Fn2126(m, aT, ew, ew)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		k = L
		l = aU
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		k = L
		l = aU
		goto c
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	k = L
	l = aU
	goto c
h:
	n = 0
	goto d
m:
	de = 0
	if I < de {
		af = g
		ag = am
		ah = de
		goto l
	}
	n = I
	goto d
ai:
	y = m.Env.PyObject_RichCompare(m, b, g, int32(4))
	a = m.M
	if y == 0 {
		p = g
		q = am
		goto g
	}
	hZ = m.G9
	if y == hZ {
		goto aj
	}
	h0 = m.G10
	if y == h0 {
		goto aj
	}
	h1 = m.G5
	if y != h1 {
		goto bx
	}
aj:
	h2 = m.G9
	bc = base.B2i32(y == h2)
by:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		I = bc
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		I = bc
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	I = bc
	goto m
A:
	n = base.B2i32(0 < bb)
	goto d
H:
	if aM == 0 {
		n = bP
		goto d
	}
	if aK&2 != 0 {
		goto bz
	}
	db = aM
bA:
	bb = db
	goto A
bB:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = hX - hY
	goto H
aU:
	da = m.G1
	Fn2089(m, da+29264, 189, da+1200)
	a = m.M
	H = c
	ai = 0
	goto F
aV:
	ho = m.Env.PyObject_GetAttr(m, d, cN)
	a = m.M
	al = ho
	goto aW
aX:
	ht = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	g = ht
	goto aY
q:
	x = m.Env.PyObject_RichCompare(m, b, g, int32(4))
	a = m.M
	if x == 0 {
		p = g
		q = am
		goto g
	}
	hS = m.G9
	if x == hS {
		goto ak
	}
	hT = m.G10
	if x == hT {
		goto ak
	}
	hU = m.G5
	if x != hU {
		goto bC
	}
ak:
	hV = m.G9
	ba = base.B2i32(x == hV)
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		I = ba
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		I = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	I = ba
	goto m
aZ:
	hy = m.G28
	if aJ != hy {
		goto bE
	}
	if b == g {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G28
	if cX != hz {
		goto bF
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK != bN {
		goto bG
	}
	aL = int32(uint32(aK) >> 3)
bH:
	bP = 0
	if aL == bP {
		n = bP
		goto d
	}
	if aL == 1 {
		goto bB
	}
	c3 = aL<<2 + 8
	bQ = aL
	bR = b + c3
	bS = g + c3
bI:
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	hB = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = hA - hB
	if uint32(bQ) < 2 {
		aM = bT
		goto H
	}
	c4 = -4
	if bT == 0 {
		bQ = bQ + -1
		bR = bR + c4
		bS = bS + c4
		goto bI
	}
	aM = bT
	goto H
a0:
	hw = m.G28
	if cT != hw {
		goto q
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bM) {
		goto bJ
	}
	cU = 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_gt(aD, base.F64_convert_i32_s(hx*(cU-bM&3))) != 0 {
		n = cU
		goto d
	}
	goto h
bJ:
	if uint64(base.I64_reinterpret_f64(aD)<<1) < 18437736874454810624 {
		goto bK
	}
	if base.F64_gt(aD, float64(0)) == 0 {
		goto h
	}
	n = 1
	goto d
bK:
	cV = bM & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bL
	}
	cW = 1
	if uint32(cW) < uint32(cV) {
		n = cW
		goto d
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto h
	}
	goto ai
bL:
	if cV == 0 {
		goto h
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) == 0 {
		goto ai
	}
	n = 1
	goto d
bE:
	hE = m.G27
	if aJ != hE {
		goto bM
	}
	if b == g {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hG = m.G27
	if hF != hG {
		goto q
	}
	c5 = m.Env.PyUnicode_Compare(m, b, g)
	a = m.M
	if c5 != -1 {
		goto bN
	}
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH != 0 {
		p = g
		q = am
		goto g
	}
bN:
	n = base.B2i32(0 < c5)
	goto d
bF:
	hC = m.G29
	if cX != hC {
		goto q
	}
	hD = Fn2233(m, b, g)
	a = m.M
	I = hD
	goto m
bG:
	cY = 3
	bO = aK & cY
	cZ = bN & cY
	if !(uint32(bO) <= uint32(cZ)) {
		bb = -1
		goto A
	}
	if !(uint32(cZ) <= uint32(bO)) {
		bb = 1
		goto A
	}
	c0 = 3
	c1 = int32(uint32(aK) >> (uint(c0) % 32))
	c2 = (c1 - int32(uint32(bN)>>(uint(c0)%32))) * (1 - bO)
	if c2 != 0 {
		bb = c2
		goto A
	}
	aL = c1
	goto bH
bM:
	hI = m.G35
	if aJ != hI {
		goto bO
	}
	if b == g {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G35
	if c6 != hJ {
		goto bP
	}
	hK = Fn2247(m, b, g)
	a = m.M
	n = hK
	goto d
bO:
	hN = m.G36
	if aJ != hN {
		goto q
	}
	if b == g {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hO = m.G36
	if c7 != hO {
		goto bQ
	}
	hP = Fn2249(m, b, g)
	a = m.M
	n = hP
	goto d
bP:
	hL = m.G36
	if c6 != hL {
		goto q
	}
	hM = Fn2248(m, b, g)
	a = m.M
	n = hM
	goto d
bQ:
	hQ = m.G35
	if c7 != hQ {
		goto q
	}
	hR = Fn2250(m, b, g)
	a = m.M
	n = hR
	goto d
bC:
	hW = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ba = hW
	goto bD
bz:
	db = 0 - aM
	goto bA
bx:
	h3 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bc = h3
	goto by
a1:
	h9 = m.Env.PyObject_GetAttr(m, J, dh)
	a = m.M
	s = h9
	goto a2
a3:
	id = m.Env.PyObject_GetAttr(m, d, dl)
	a = m.M
	T = id
	goto a4
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dn {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dn + 1
bR:
	do = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = do + 1
bS:
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	an = bU
	bd = bV
	dr = c + 56
	ds = 1
	goto a6
a9:
	aO = 0
	Fn2126(m, aN, aO, aO)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		k = S
		l = aO
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		k = S
		l = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	k = S
	l = aO
	goto c
bk:
	il = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	ao = il
	goto bl
ac:
	jj = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[38])))
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eA == 0 {
		goto bT
	}
	jl = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, d, ez)
	a = m.M
	aq = jl
bU:
	ar = 195
	if aq == 0 {
		r = ar
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	jn = m.G5
	if aq == jn {
		goto an
	}
	jo = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[38])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eE == 0 {
		goto bV
	}
	jq = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, d, eD)
	a = m.M
	h = jq
bW:
	if h == 0 {
		r = ar
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	js = m.G29
	if aV != js {
		goto bX
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G29
	if eF != jt {
		goto bY
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_lt(lo, lp) == 0 {
		goto j
	}
	o = 1
e:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if o != 0 {
		goto an
	}
	Y = 196
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[33])))
	P = Fn2082(m, j3)
	a = m.M
	if P == 0 {
		r = Y
		goto f
	}
	j4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[39])))
	j5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if e3 == 0 {
		goto bZ
	}
	j6 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, P, e2)
	a = m.M
	u = j6
b0:
	if u == 0 {
		gs = Y
		gt = P
		goto ap
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto aq
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	j8 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[38])))
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if e7 == 0 {
		goto b1
	}
	ka = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	Z = ka
b2:
	if Z == 0 {
		k = Y
		l = u
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kd = m.G21
	if kc == kd {
		goto b3
	}
	bn = 0
	fc = c + 60
	as = u
	fd = -2147483648
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bn
	ke = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[35])))
	if aa == 0 {
		fm = bn
		fn = Z
		fo = as
		goto b5
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fe + 1
b6:
	aZ = m.Env.PyObject_Vectorcall(m, as, fc, fd, aa)
	a = m.M
	Fn2065(m, bn)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	bo = 0
	if aZ != 0 {
		goto b7
	}
	fl = 0
	fm = fl
	fn = fl
	fo = bo
b5:
	av = Y
	aw = d
	ax = c
	ay = fm
	az = w
	aA = 0
	aB = fn
	aC = fo
	goto v
bm:
	iq = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	e = iq
	goto bn
n:
	ea = 0
	if K < ea {
		af = e
		ag = V
		ah = ea
		goto l
	}
	i = K
	goto a
I:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = b5
	goto n
au:
	B = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if B == 0 {
		p = e
		q = V
		goto g
	}
	i1 = m.G9
	if B == i1 {
		goto av
	}
	i2 = m.G10
	if B == i2 {
		goto av
	}
	i3 = m.G5
	if B != i3 {
		goto b8
	}
av:
	i4 = m.G9
	bi = base.B2i32(B == i4)
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		K = bi
		goto n
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		K = bi
		goto n
	}
	b5 = bi
	b6 = B
	goto I
B:
	i = int32(uint32(bh^-1) >> 31)
	goto a
J:
	if aS != 0 {
		goto ca
	}
	i = 1
	goto a
i:
	i = 0
	goto a
cb:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = iZ - i0
	goto J
r:
	A = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if A == 0 {
		p = e
		q = V
		goto g
	}
	iU = m.G9
	if A == iU {
		goto aw
	}
	iV = m.G10
	if A == iV {
		goto aw
	}
	iW = m.G5
	if A != iW {
		goto cc
	}
aw:
	iX = m.G9
	bg = base.B2i32(A == iX)
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		K = bg
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		K = bg
		goto n
	}
	b5 = bg
	b6 = A
	goto I
bo:
	iv = m.G28
	if aP != iv {
		goto ce
	}
	be = 1
	if b == e {
		i = be
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G28
	if dP != iw {
		goto cf
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ != bY {
		goto cg
	}
	aR = int32(uint32(aQ) >> 3)
ch:
	if aR == 0 {
		i = be
		goto a
	}
	if aR == 1 {
		goto cb
	}
	dV = aR<<2 + 8
	b0 = aR
	b1 = b + dV
	b2 = e + dV
ci:
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	iy = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = ix - iy
	if uint32(b0) < 2 {
		aS = b3
		goto J
	}
	dW = -4
	if b3 == 0 {
		b0 = b0 + -1
		b1 = b1 + dW
		b2 = b2 + dW
		goto ci
	}
	aS = b3
	goto J
bp:
	it = m.G28
	if dL != it {
		goto r
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bX) {
		goto cj
	}
	dM = 1
	iu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ge(aE, base.F64_convert_i32_s(iu*(dM-bX&3))) == 0 {
		goto i
	}
	i = dM
	goto a
cj:
	if uint64(base.I64_reinterpret_f64(aE)<<1) < 18437736874454810624 {
		goto ck
	}
	if base.F64_ge(aE, float64(0)) == 0 {
		goto i
	}
	i = 1
	goto a
ck:
	dN = bX & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto cl
	}
	dO = 1
	if uint32(dO) < uint32(dN) {
		i = dO
		goto a
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		goto i
	}
	goto au
cl:
	if dN == 0 {
		goto i
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) == 0 {
		goto au
	}
	i = 1
	goto a
ce:
	iG = m.G27
	if aP != iG {
		goto cm
	}
	if b != e {
		goto cn
	}
	i = 1
	goto a
cf:
	iz = m.G29
	if dP != iz {
		goto r
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(b4) {
		goto co
	}
	dX = 1
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_le(aF, base.F64_convert_i32_s(iA*(dX-b4&3))) != 0 {
		i = dX
		goto a
	}
	goto i
cg:
	dQ = 3
	bZ = aQ & dQ
	dR = bY & dQ
	if !(uint32(bZ) <= uint32(dR)) {
		bh = -1
		goto B
	}
	if !(uint32(dR) <= uint32(bZ)) {
		bh = 1
		goto B
	}
	dS = 3
	dT = int32(uint32(aQ) >> (uint(dS) % 32))
	dU = (dT - int32(uint32(bY)>>(uint(dS)%32))) * (1 - bZ)
	if dU != 0 {
		bh = dU
		goto B
	}
	aR = dT
	goto ch
co:
	if uint64(base.I64_reinterpret_f64(aF)<<1) < 18437736874454810624 {
		goto cp
	}
	if base.F64_le(aF, float64(0)) == 0 {
		goto i
	}
	i = be
	goto a
cp:
	dY = b4 & 3
	if base.F64_ge(aF, float64(0)) == 0 {
		goto cq
	}
	dZ = 1
	if uint32(dZ) < uint32(dY) {
		goto i
	}
	if base.F64_lt(aF, float64(1.073741824e+09)) != 0 {
		i = dZ
		goto a
	}
cr:
	z = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if z == 0 {
		p = e
		q = V
		goto g
	}
	iB = m.G9
	if z == iB {
		goto ax
	}
	iC = m.G10
	if z == iC {
		goto ax
	}
	iD = m.G5
	if z != iD {
		goto cs
	}
ax:
	iE = m.G9
	bf = base.B2i32(z == iE)
ct:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		K = bf
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 == 0 {
		b5 = bf
		b6 = z
		goto I
	}
	K = bf
	goto n
cq:
	if dY == 0 {
		i = be
		goto a
	}
	if base.F64_gt(aF, float64(-1.073741824e+09)) != 0 {
		goto i
	}
	goto cr
cs:
	iF = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bf = iF
	goto ct
cm:
	iK = m.G35
	if aP != iK {
		goto cu
	}
	if b != e {
		goto cv
	}
	i = 1
	goto a
cn:
	iH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iI = m.G27
	if iH != iI {
		goto r
	}
	d2 = m.Env.PyUnicode_Compare(m, b, e)
	a = m.M
	if d2 != -1 {
		goto cw
	}
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		p = e
		q = V
		goto g
	}
cw:
	i = int32(uint32(d2^-1) >> 31)
	goto a
cu:
	iP = m.G36
	if aP != iP {
		goto r
	}
	if b != e {
		goto cx
	}
	i = 1
	goto a
cv:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iL = m.G35
	if d3 == iL {
		iM = Fn2251(m, b, e)
		a = m.M
		i = iM
		goto a
	}
	iN = m.G36
	if d3 != iN {
		goto r
	}
	iO = Fn2252(m, b, e)
	a = m.M
	i = iO
	goto a
cx:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G36
	if d4 == iQ {
		iR = Fn2253(m, b, e)
		a = m.M
		i = iR
		goto a
	}
	iS = m.G35
	if d4 != iS {
		goto r
	}
	iT = Fn2254(m, b, e)
	a = m.M
	i = iT
	goto a
cc:
	iY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bg = iY
	goto cd
ca:
	if aQ&2 != 0 {
		goto cy
	}
	d7 = aS
cz:
	bh = d7
	goto B
cy:
	d7 = 0 - aS
	goto cz
b8:
	i5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bi = i5
	goto b9
bq:
	jb = m.Env.PyObject_GetAttr(m, N, ed)
	a = m.M
	t = jb
	goto br
bs:
	jf = m.Env.PyObject_GetAttr(m, d, eh)
	a = m.M
	W = jf
	goto bt
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ej {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ej + 1
cA:
	ek = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ek {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ek + 1
cB:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto ay
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	ap = b7
	bj = b8
	en = c + 56
	eo = 1
	goto bv
bT:
	jm = m.Env.PyObject_GetAttr(m, d, ez)
	a = m.M
	aq = jm
	goto bU
ap:
	cx = 0
	av = gs
	aw = d
	ax = c
	ay = cx
	az = w
	aA = cx
	aB = gt
	aC = cx
	goto v
an:
	kf = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[40])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if ft == 0 {
		goto cC
	}
	kh = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, d, fs)
	a = m.M
	at = kh
cD:
	ab = 197
	if at == 0 {
		r = ab
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fu {
		goto az
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fv
	if fv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	kj = m.G5
	if at == kj {
		goto aA
	}
	kk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[40])))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fx == 0 {
		goto cE
	}
	km = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, d, fw)
	a = m.M
	f = km
cF:
	if f == 0 {
		r = ab
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = m.G29
	if a0 != ko {
		goto cG
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kp = m.G29
	if fy != kp {
		goto cH
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lr = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_le(lq, lr) == 0 {
		goto k
	}
	j = 1
b:
	fY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fY {
		goto aB
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fZ
	if fZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	if j != 0 {
		goto aA
	}
	ac = 198
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[33])))
	R = Fn2082(m, k4)
	a = m.M
	if R == 0 {
		r = ac
		goto f
	}
	k5 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[41])))
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if f1 == 0 {
		goto cI
	}
	k7 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, R, f0)
	a = m.M
	v = k7
cJ:
	if v == 0 {
		gu = ac
		gv = R
		goto U
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f2 {
		goto aC
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f3
	if f3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	k9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[40])))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if f5 == 0 {
		goto cK
	}
	lb = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, d, f4)
	a = m.M
	ad = lb
cL:
	if ad == 0 {
		gs = ac
		gt = v
		goto ap
	}
	ld = *(*int32)(unsafe.Add(a, uint32(v)+4))
	le = m.G21
	if ld == le {
		goto cM
	}
	ga = c + 60
	au = v
	bu = 0
	gb = -2147483648
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bu
	lf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[35])))
	if ae == 0 {
		gk = ad
		gl = au
		gm = bu
		goto cO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gc + 1
cP:
	a4 = m.Env.PyObject_Vectorcall(m, au, ga, gb, ae)
	a = m.M
	Fn2065(m, bu)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ge
	if ge != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	gh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gh {
		goto aF
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gi
	if gi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	bv = 0
	if a4 != 0 {
		goto cQ
	}
	gj = 0
	gk = gj
	gl = gj
	gm = bv
cO:
	av = ac
	aw = d
	ax = c
	ay = 0
	az = w
	aA = gk
	aB = gl
	aC = gm
	goto v
bV:
	jr = m.Env.PyObject_GetAttr(m, d, eD)
	a = m.M
	h = jr
	goto bW
j:
	o = 0
	goto e
C:
	o = int32(uint32(bm) >> 31)
	goto e
K:
	if aY == 0 {
		o = cd
		goto e
	}
	if aW&2 != 0 {
		goto cR
	}
	eZ = aY
cS:
	bm = eZ
	goto C
cT:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = j0 - j1
	goto K
o:
	eY = 0
	if O < eY {
		af = h
		ag = ar
		ah = eY
		goto l
	}
	o = O
	goto e
s:
	ci = 0
	D = m.Env.PyObject_RichCompare(m, b, h, ci)
	a = m.M
	if D == ci {
		af = h
		ag = ar
		ah = ci
		goto l
	}
	jV = m.G9
	if D == jV {
		goto aG
	}
	jW = m.G10
	if D == jW {
		goto aG
	}
	jX = m.G5
	if D != jX {
		goto cU
	}
aG:
	jY = m.G9
	bl = base.B2i32(D == jY)
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		O = bl
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		O = bl
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = bl
	goto o
bX:
	jB = m.G28
	if aV != jB {
		goto cW
	}
	if b == h {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jC = m.G28
	if eL != jC {
		goto cX
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aW != cb {
		goto cY
	}
	aX = int32(uint32(aW) >> 3)
cZ:
	cd = 0
	if aX == cd {
		o = cd
		goto e
	}
	if aX == 1 {
		goto cT
	}
	eR = aX<<2 + 8
	ce = aX
	cf = b + eR
	cg = h + eR
c0:
	jD = *(*int32)(unsafe.Add(a, uint32(cf)))
	jE = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = jD - jE
	if uint32(ce) < 2 {
		aY = ch
		goto K
	}
	eS = -4
	if ch == 0 {
		ce = ce + -1
		cf = cf + eS
		cg = cg + eS
		goto c0
	}
	aY = ch
	goto K
bY:
	ju = m.G28
	if eF != ju {
		goto s
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(b9) {
		goto c1
	}
	eG = 1
	jv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_lt(aG, base.F64_convert_i32_s(jv*(eG-b9&3))) != 0 {
		o = eG
		goto e
	}
	goto j
c1:
	if uint64(base.I64_reinterpret_f64(aG)<<1) < 18437736874454810624 {
		goto c2
	}
	if base.F64_lt(aG, float64(0)) == 0 {
		goto j
	}
	o = 1
	goto e
c2:
	eH = b9 & 3
	if base.F64_ge(aG, float64(0)) == 0 {
		goto c3
	}
	eI = 1
	if uint32(eI) < uint32(eH) {
		goto j
	}
	if base.F64_lt(aG, float64(1.073741824e+09)) != 0 {
		o = eI
		goto e
	}
c4:
	ca = 0
	C = m.Env.PyObject_RichCompare(m, b, h, ca)
	a = m.M
	if C == ca {
		af = h
		ag = ar
		ah = ca
		goto l
	}
	jw = m.G9
	if C == jw {
		goto aH
	}
	jx = m.G10
	if C == jx {
		goto aH
	}
	jy = m.G5
	if C != jy {
		goto c5
	}
aH:
	jz = m.G9
	bk = base.B2i32(C == jz)
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		O = bk
		goto o
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		O = bk
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = bk
	goto o
c3:
	if eH == 0 {
		o = 1
		goto e
	}
	if base.F64_gt(aG, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto c4
c5:
	jA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bk = jA
	goto c6
cW:
	jH = m.G27
	if aV != jH {
		goto c7
	}
	if b == h {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G27
	if jI != jJ {
		goto s
	}
	eT = m.Env.PyUnicode_Compare(m, b, h)
	a = m.M
	if eT != -1 {
		goto c8
	}
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		p = h
		q = ar
		goto g
	}
c8:
	o = int32(uint32(eT) >> 31)
	goto e
cX:
	jF = m.G29
	if eL != jF {
		goto s
	}
	jG = Fn2255(m, b, h)
	a = m.M
	O = jG
	goto o
cY:
	eM = 3
	cc = aW & eM
	eN = cb & eM
	if !(uint32(cc) <= uint32(eN)) {
		bm = -1
		goto C
	}
	if !(uint32(eN) <= uint32(cc)) {
		bm = 1
		goto C
	}
	eO = 3
	eP = int32(uint32(aW) >> (uint(eO) % 32))
	eQ = (eP - int32(uint32(cb)>>(uint(eO)%32))) * (1 - cc)
	if eQ != 0 {
		bm = eQ
		goto C
	}
	aX = eP
	goto cZ
c7:
	jL = m.G35
	if aV != jL {
		goto c9
	}
	if b == h {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jM = m.G35
	if eU != jM {
		goto da
	}
	jN = Fn2256(m, b, h)
	a = m.M
	o = jN
	goto e
c9:
	jQ = m.G36
	if aV != jQ {
		goto s
	}
	if b == h {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jR = m.G36
	if eV != jR {
		goto db
	}
	jS = Fn2258(m, b, h)
	a = m.M
	o = jS
	goto e
da:
	jO = m.G36
	if eU != jO {
		goto s
	}
	jP = Fn2257(m, b, h)
	a = m.M
	o = jP
	goto e
db:
	jT = m.G35
	if eV != jT {
		goto s
	}
	jU = Fn2259(m, b, h)
	a = m.M
	o = jU
	goto e
cU:
	jZ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	bl = jZ
	goto cV
cR:
	eZ = 0 - aY
	goto cS
bZ:
	j7 = m.Env.PyObject_GetAttr(m, P, e2)
	a = m.M
	u = j7
	goto b0
b1:
	kb = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	Z = kb
	goto b2
b3:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = e8 + 1
dc:
	e9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < e9 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = e9 + 1
dd:
	fa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	bn = ck
	fc = c + 56
	as = cj
	fd = 1
	goto b4
b7:
	fp = 0
	Fn2126(m, aZ, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fq {
		k = Y
		l = bo
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fr
	if fr != 0 {
		k = Y
		l = bo
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	k = Y
	l = bo
	goto c
cC:
	ki = m.Env.PyObject_GetAttr(m, d, fs)
	a = m.M
	at = ki
	goto cD
aA:
	gr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gr {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gr + 1
de:
	bw = d
	bx = c
	by = b
	goto bb
cE:
	kn = m.Env.PyObject_GetAttr(m, d, fw)
	a = m.M
	f = kn
	goto cF
D:
	j = base.B2i32(bt < 1)
	goto b
L:
	if a3 != 0 {
		goto df
	}
	j = 1
	goto b
k:
	j = 0
	goto b
dg:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = k1 - k2
	goto L
p:
	fW = 0
	if Q < fW {
		af = f
		ag = ab
		ah = fW
		goto l
	}
	j = Q
	goto b
M:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	Q = ct
	goto p
t:
	G = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if G == 0 {
		p = f
		q = ab
		goto g
	}
	kW = m.G9
	if G == kW {
		goto aJ
	}
	kX = m.G10
	if G == kX {
		goto aJ
	}
	kY = m.G5
	if G != kY {
		goto dh
	}
aJ:
	kZ = m.G9
	bs = base.B2i32(G == kZ)
di:
	fU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fU {
		Q = bs
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fV
	if fV != 0 {
		Q = bs
		goto p
	}
	ct = bs
	cu = G
	goto M
cG:
	kx = m.G28
	if a0 != kx {
		goto dj
	}
	bq = 1
	if b == f {
		j = bq
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = m.G28
	if fE != ky {
		goto dk
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a1 != cm {
		goto dl
	}
	a2 = int32(uint32(a1) >> 3)
dm:
	if a2 == 0 {
		j = bq
		goto b
	}
	if a2 == 1 {
		goto dg
	}
	fK = a2<<2 + 8
	co = a2
	cp = b + fK
	cq = f + fK
dn:
	kz = *(*int32)(unsafe.Add(a, uint32(cp)))
	kA = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = kz - kA
	if uint32(co) < 2 {
		a3 = cr
		goto L
	}
	fL = -4
	if cr == 0 {
		co = co + -1
		cp = cp + fL
		cq = cq + fL
		goto dn
	}
	a3 = cr
	goto L
cH:
	kq = m.G28
	if fy != kq {
		goto t
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cl) {
		goto do
	}
	fz = 1
	kr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_le(aH, base.F64_convert_i32_s(kr*(fz-cl&3))) == 0 {
		goto k
	}
	j = fz
	goto b
do:
	if uint64(base.I64_reinterpret_f64(aH)<<1) < 18437736874454810624 {
		goto dp
	}
	if base.F64_le(aH, float64(0)) == 0 {
		goto k
	}
	j = 1
	goto b
dp:
	fA = cl & 3
	if base.F64_ge(aH, float64(0)) == 0 {
		goto dq
	}
	fB = 1
	if uint32(fB) < uint32(fA) {
		goto k
	}
	if base.F64_lt(aH, float64(1.073741824e+09)) != 0 {
		j = fB
		goto b
	}
dr:
	E = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if E == 0 {
		p = f
		q = ab
		goto g
	}
	ks = m.G9
	if E == ks {
		goto aK
	}
	kt = m.G10
	if E == kt {
		goto aK
	}
	ku = m.G5
	if E != ku {
		goto ds
	}
aK:
	kv = m.G9
	bp = base.B2i32(E == kv)
dt:
	fC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fC {
		Q = bp
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fD
	if fD == 0 {
		ct = bp
		cu = E
		goto M
	}
	Q = bp
	goto p
dq:
	if fA == 0 {
		j = 1
		goto b
	}
	if base.F64_gt(aH, float64(-1.073741824e+09)) != 0 {
		goto k
	}
	goto dr
ds:
	kw = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bp = kw
	goto dt
dj:
	kI = m.G27
	if a0 != kI {
		goto du
	}
	if b != f {
		goto dv
	}
	j = 1
	goto b
dk:
	kB = m.G29
	if fE != kB {
		goto t
	}
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(cs) {
		goto dw
	}
	fM = 1
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(aI, base.F64_convert_i32_s(kC*(fM-cs&3))) != 0 {
		j = fM
		goto b
	}
	goto k
dl:
	fF = 3
	cn = a1 & fF
	fG = cm & fF
	if !(uint32(cn) <= uint32(fG)) {
		bt = -1
		goto D
	}
	if !(uint32(fG) <= uint32(cn)) {
		bt = 1
		goto D
	}
	fH = 3
	fI = int32(uint32(a1) >> (uint(fH) % 32))
	fJ = (fI - int32(uint32(cm)>>(uint(fH)%32))) * (1 - cn)
	if fJ != 0 {
		bt = fJ
		goto D
	}
	a2 = fI
	goto dm
dw:
	if uint64(base.I64_reinterpret_f64(aI)<<1) < 18437736874454810624 {
		goto dx
	}
	if base.F64_ge(aI, float64(0)) == 0 {
		goto k
	}
	j = bq
	goto b
dx:
	fN = cs & 3
	if base.F64_ge(aI, float64(0)) == 0 {
		goto dy
	}
	fO = 1
	if uint32(fO) < uint32(fN) {
		j = fO
		goto b
	}
	if base.F64_lt(aI, float64(1.073741824e+09)) != 0 {
		goto k
	}
dz:
	F = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if F == 0 {
		p = f
		q = ab
		goto g
	}
	kD = m.G9
	if F == kD {
		goto aL
	}
	kE = m.G10
	if F == kE {
		goto aL
	}
	kF = m.G5
	if F != kF {
		goto dA
	}
aL:
	kG = m.G9
	br = base.B2i32(F == kG)
dB:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		Q = br
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ == 0 {
		ct = br
		cu = F
		goto M
	}
	Q = br
	goto p
dy:
	if fN == 0 {
		goto k
	}
	if base.F64_gt(aI, float64(-1.073741824e+09)) != 0 {
		j = bq
		goto b
	}
	goto dz
dA:
	kH = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	br = kH
	goto dB
du:
	kM = m.G35
	if a0 != kM {
		goto dC
	}
	if b != f {
		goto dD
	}
	j = 1
	goto b
dv:
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kK = m.G27
	if kJ != kK {
		goto t
	}
	fR = m.Env.PyUnicode_Compare(m, b, f)
	a = m.M
	if fR != -1 {
		goto dE
	}
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		p = f
		q = ab
		goto g
	}
dE:
	j = base.B2i32(fR < 1)
	goto b
dC:
	kR = m.G36
	if a0 != kR {
		goto t
	}
	if b != f {
		goto dF
	}
	j = 1
	goto b
dD:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = m.G35
	if fS == kN {
		kO = Fn2260(m, b, f)
		a = m.M
		j = kO
		goto b
	}
	kP = m.G36
	if fS != kP {
		goto t
	}
	kQ = Fn2261(m, b, f)
	a = m.M
	j = kQ
	goto b
dF:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kS = m.G36
	if fT == kS {
		kT = Fn2262(m, b, f)
		a = m.M
		j = kT
		goto b
	}
	kU = m.G35
	if fT != kU {
		goto t
	}
	kV = Fn2263(m, b, f)
	a = m.M
	j = kV
	goto b
dh:
	k0 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bs = k0
	goto di
df:
	if a1&2 != 0 {
		goto dG
	}
	fX = a3
dH:
	bt = fX
	goto D
dG:
	fX = 0 - a3
	goto dH
cI:
	k8 = m.Env.PyObject_GetAttr(m, R, f0)
	a = m.M
	v = k8
	goto cJ
cK:
	lc = m.Env.PyObject_GetAttr(m, d, f4)
	a = m.M
	ad = lc
	goto cL
cM:
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f6 + 1
dI:
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f7 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f7 + 1
dJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f8 {
		goto aM
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f9
	if f9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	ga = c + 56
	au = cv
	bu = cw
	gb = 1
	goto cN
cQ:
	gn = 0
	Fn2126(m, a4, gn, gn)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gp {
		k = ac
		l = bv
		goto c
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gq
	if gq != 0 {
		k = ac
		l = bv
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	k = ac
	l = bv
	goto c
}
func Fn4333(m *base.Module) int32 {
	a := m.M
	var bR, b, aA, c, aj, bS, bT, bU, bV, aB, O, bW, bX, bY, bZ, b0 int32
	var b1, aC, ak, b2, b3, b4, b5, aD, V, b6, b7, b8, b9, ca, aE, H int32
	var cb, cc, cd, ce, cf, cg, ch, aF, al, ci, cj, ck, cl, aG, W, cm int32
	var cn, co, cp, cq, aH, X, cr, cs, ct, cu, cv, aI, Y, cw, cx, cy int32
	var cz, cA, aJ, B, cB, cC, cD, cE, cF, cG, cH, aK, I, cI, cJ, cK int32
	var cL, cM, cN, cO, aL, am, cP, cQ, cR, cS, aM, an, cT, cU, cV, cW int32
	var aN, y, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aO, Z, c6, c7, c8 int32
	var c9, da, aP, o, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, aQ int32
	var p, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aR, s, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, aS, z, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, aT, aa, dP, dQ, dR, dS, dT, aU, ao, dU, dV, dW, dX, aV int32
	var ap, dY, dZ, d0, d1, aW, k, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aX, A, ef, eg, eh, ei, aY, ej, ek, el, em, aZ int32
	var t, en, eo, ep, eq, er, es, et, eu, ev, ew, a0, ab, ex, ey, ez int32
	var eA, eB, a1, l, eC, eD, eE, a2, eF, aw, eG, eH, eI, eJ, eK, eL int32
	var eM, a3, P, eN, eO, eP, eQ, eR, eS, a4, u, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, a5, ac, e3, a6, e4, e5, e6, a7, d, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, a8, n, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a9, aq, fF, fG, fH, fI, ba, ar, fJ, fK, fL, fM, bb, j int32
	var fN, fO, fP, fQ, fR, bc, fS, fT, fU, fV, fW, fX, fY, bd, q, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, be, i, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, bf, v, gr, gs int32
	var gt, as, gu, gv, gw, gx, gy, gz, bg, ad, gA, gB, gC, gD, gE, bh int32
	var C, gF, gG, gH, gI, gJ, gK, gL, gM, bi, ae, gN, gO, gP, gQ, gR int32
	var bj, Q, gS, gT, gU, gV, gW, gX, bk, R, gY, gZ, g0, g1, g2, g3 int32
	var bl, S, g4, g5, g6, g7, g8, g9, bm, f, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, bn, ho, hp, hq, hr, hs, bo, e int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, bp, T, hP, hQ, hR, hS, hT, hU, bq, D int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, br, at, h3, h4, h5, h6, bs, g int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, bt, U, it, iu, iv, iw, ix, iy, bu, r, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bv, E, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, bw, au, iR, iS, iT, iU, bx, af, iV, iW, iX, iY, iZ int32
	var by, J, i0, i1, i2, i3, i4, i5, i6, bz, F, i7, i8, i9, ja, jb int32
	var jc, jd, je, bA, K, jf, jg, jh, ji, jj, jk, jl, bB, w, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, bC, G, jv, jw, jx, jy, jz, jA, jB int32
	var jC, bD, L, jD, jE, jF, jG, jH, jI, jJ, bE, x, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bF, N, jU, jV, jW, jX, jY, jZ, j0, bG int32
	var ag, j1, j2, j3, j4, j5, bH, ah, j6, j7, j8, j9, ka, bI, h, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, ax, bJ int32
	var kq, kr, ks, bK, ai, kt, ku, kv, kw, kx, bL, bM, bN, ay, bO, az int32
	var bP, bQ, av int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	bR = m.G0
	b = bR - 640
	m.G0 = b
	aA = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		av = aA
		goto b
	}
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bS
	ky = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ky
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	aB = Fn4366(m, b+536, b+544, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bY
	kz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kz
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	aC = Fn4366(m, b+528, b+544, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = aC
	if aC == 0 {
		goto a
	}
	ak = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	kA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kA
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	aD = Fn4366(m, b+520, b+544, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b7
	kB = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kB
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[56])))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	aE = Fn4366(m, b+512, b+544, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62]))) = aE
	if aE == 0 {
		goto a
	}
	H = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ce
	kC = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kC
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	aF = Fn4366(m, b+504, b+544, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))) = aF
	if aF == 0 {
		goto a
	}
	al = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ci
	kD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kD
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[73])))
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74])))
	aG = Fn4366(m, b+496, b+544, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[75]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	kE = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kE
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[79])))
	aH = Fn4366(m, b+488, b+544, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[80]))) = aH
	if aH == 0 {
		goto a
	}
	X = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cs
	kF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kF
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[78])))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	aI = Fn4366(m, b+480, b+544, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83]))) = aI
	if aI == 0 {
		goto a
	}
	Y = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cx
	kG = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kG
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	aJ = Fn4366(m, b+472, b+544, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86]))) = aJ
	if aJ == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cE
	kH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kI
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	aK = Fn4366(m, b+464, b+544, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91]))) = aK
	if aK == 0 {
		goto a
	}
	I = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cL
	kJ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kJ
	cM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	aL = Fn4366(m, b+456, b+544, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94]))) = aL
	if aL == 0 {
		goto a
	}
	am = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cP
	kK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kK
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[44])))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	cS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[98])))
	aM = Fn4366(m, b+448, b+544, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99]))) = aM
	if aM == 0 {
		goto a
	}
	an = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cT
	kL = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kL
	cU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
	aN = Fn4366(m, b+440, b+544, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c2
	kM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kM
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	aO = Fn4366(m, b+432, b+544, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c7
	kN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kN
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117])))
	aP = Fn4366(m, b+424, b+544, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	kO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kO
	aQ = Fn4366(m, b+416, b+544, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	kP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kP
	aR = Fn4366(m, b+408, b+544, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))) = aR
	if aR == 0 {
		goto a
	}
	s = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dB
	kQ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = kQ
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	kR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kR
	aS = Fn4366(m, b+400, b+544, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138]))) = aS
	if aS == 0 {
		goto a
	}
	z = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dL
	kS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kS
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	aT = Fn4366(m, b+392, b+544, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144]))) = aT
	if aT == 0 {
		goto a
	}
	aa = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dQ
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kT
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	aU = Fn4366(m, b+384, b+544, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150]))) = aU
	if aU == 0 {
		goto a
	}
	ao = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dU
	kU = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kU
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[152])))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[153])))
	aV = Fn4366(m, b+376, b+544, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154]))) = aV
	if aV == 0 {
		goto a
	}
	ap = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	kV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kV
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[156])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[157])))
	aW = Fn4366(m, b+368, b+544, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eb
	kW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kW
	ec = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	aX = Fn4366(m, b+360, b+544, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ei
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aY
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ej
	kX = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170])))
	aZ = Fn4366(m, b+352, b+544, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = er
	es = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = es
	et = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	kY = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kY
	a0 = Fn4366(m, b+344, b+544, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ey
	kZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	a1 = Fn4366(m, b+336, b+544, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179]))) = a1
	if a1 == 0 {
		goto a
	}
	l = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eE
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = a2
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eF
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aw
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eJ
	k0 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k0
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	a3 = Fn4366(m, b+328, b+544, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186]))) = a3
	if a3 == 0 {
		goto a
	}
	P = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eP
	k1 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[188])))
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189])))
	a4 = Fn4366(m, b+320, b+544, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[190]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	k2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k2
	a5 = Fn4366(m, b+312, b+544, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196]))) = a5
	if a5 == 0 {
		goto a
	}
	ac = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	k3 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k3
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[199])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[200])))
	a7 = Fn4366(m, b+304, b+544, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[201]))) = a7
	if a7 == 0 {
		goto a
	}
	d = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fh
	k4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = k4
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	k5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k5
	a8 = Fn4366(m, b+296, b+544, fs, fr, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))) = a8
	if a8 == 0 {
		goto a
	}
	n = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fB
	k6 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k6
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	a9 = Fn4366(m, b+288, b+544, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225]))) = a9
	if a9 == 0 {
		goto a
	}
	aq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fF
	k7 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k7
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[227])))
	fI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	ba = Fn4366(m, b+280, b+544, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229]))) = ba
	if ba == 0 {
		goto a
	}
	ar = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fJ
	k8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k8
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[227])))
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	bb = Fn4366(m, b+272, b+544, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[232]))) = bb
	if bb == 0 {
		goto a
	}
	j = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fR
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bc
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fS
	k9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = base.I64_rotl(k9, int64(32))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = fV
	la = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = la
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	bd = Fn4366(m, b+264, b+544, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241]))) = bd
	if bd == 0 {
		goto a
	}
	q = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	lb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lb
	be = Fn4366(m, b+256, b+544, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248]))) = be
	if be == 0 {
		goto a
	}
	i = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gk
	lc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = lc
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gm
	ld = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ld
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	bf = Fn4366(m, b+248, b+544, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258]))) = bf
	if bf == 0 {
		goto a
	}
	v = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gt
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = as
	gu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = as
	gv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	gw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gw
	le = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	gx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	gy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	bg = Fn4366(m, b+240, b+544, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265]))) = bg
	if bg == 0 {
		goto a
	}
	ad = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gB
	lf = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lf
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[268])))
	gE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[269])))
	bh = Fn4366(m, b+232, b+544, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[270]))) = bh
	if bh == 0 {
		goto a
	}
	C = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gJ
	lg = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274])))
	bi = Fn4366(m, b+224, b+544, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275]))) = bi
	if bi == 0 {
		goto a
	}
	ae = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gO
	lh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lh
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[277])))
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[278])))
	bj = Fn4366(m, b+216, b+544, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[279]))) = bj
	if bj == 0 {
		goto a
	}
	Q = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gU
	li = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = li
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[282])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[283])))
	bk = Fn4366(m, b+208, b+544, gV, gW, gX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[284]))) = bk
	if bk == 0 {
		goto a
	}
	R = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	lj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lj
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	g2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	bl = Fn4366(m, b+200, b+544, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290]))) = bl
	if bl == 0 {
		goto a
	}
	S = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g6
	lk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lk
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	g8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[293])))
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[289])))
	bm = Fn4366(m, b+192, b+544, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[294]))) = bm
	if bm == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hi
	ll = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ll
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hn
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bn
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	lm = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lm
	bo = Fn4366(m, b+184, b+544, hs, hr, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ln
	bp = Fn4366(m, b+176, b+544, hO, hN, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324]))) = bp
	if bp == 0 {
		goto a
	}
	T = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hR
	lo = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	hS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	hT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[328])))
	hU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[329])))
	bq = Fn4366(m, b+168, b+544, hS, hT, hU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[330]))) = bq
	if bq == 0 {
		goto a
	}
	D = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hZ
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[336])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[337])))
	br = Fn4366(m, b+160, b+544, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[338]))) = br
	if br == 0 {
		goto a
	}
	at = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h3
	lq = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[340])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[341])))
	bs = Fn4366(m, b+152, b+544, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[342]))) = bs
	if bs == 0 {
		goto a
	}
	g = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	lr = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	bt = Fn4366(m, b+144, b+544, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[354]))) = bt
	if bt == 0 {
		goto a
	}
	U = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iv
	ls = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	iw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	ix = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[357])))
	iy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[358])))
	bu = Fn4366(m, b+136, b+544, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[359]))) = bu
	if bu == 0 {
		goto a
	}
	r = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	lt = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lt
	iF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[363])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[364])))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	lu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lu
	bv = Fn4366(m, b+128, b+544, iI, iH, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[366]))) = bv
	if bv == 0 {
		goto a
	}
	E = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	lv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lv
	iO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[368])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[369])))
	bw = Fn4366(m, b+120, b+544, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[370]))) = bw
	if bw == 0 {
		goto a
	}
	au = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iR
	lw = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lw
	iS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[44])))
	iT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[372])))
	iU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[373])))
	bx = Fn4366(m, b+112, b+544, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[374]))) = bx
	if bx == 0 {
		goto a
	}
	af = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iW
	lx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lx
	iX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[377])))
	iZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[378])))
	by = Fn4366(m, b+104, b+544, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[379]))) = by
	if by == 0 {
		goto a
	}
	J = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i3
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ly
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[383])))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[384])))
	bz = Fn4366(m, b+96, b+544, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[385]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jb
	lz = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lz
	jc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	jd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[390])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[391])))
	bA = Fn4366(m, b+88, b+544, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[392]))) = bA
	if bA == 0 {
		goto a
	}
	K = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ji
	lA = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lA
	jj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[395])))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[396])))
	bB = Fn4366(m, b+80, b+544, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[397]))) = bB
	if bB == 0 {
		goto a
	}
	w = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jo
	lB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lB
	jp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	jt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[398])))
	ju = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[399])))
	lC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lC
	bC = Fn4366(m, b+72, b+544, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[401]))) = bC
	if bC == 0 {
		goto a
	}
	G = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jz
	lD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lD
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[406])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[407])))
	bD = Fn4366(m, b+64, b+544, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[408]))) = bD
	if bD == 0 {
		goto a
	}
	L = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jG
	lE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lE
	jH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	jI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[406])))
	jJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[410])))
	bE = Fn4366(m, b+56, b+544, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[411]))) = bE
	if bE == 0 {
		goto a
	}
	x = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	jS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[415])))
	jT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[416])))
	lF = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lF
	bF = Fn4366(m, b+48, b+544, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[418]))) = bF
	if bF == 0 {
		goto a
	}
	N = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jX
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lG
	jY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[424])))
	j0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[425])))
	bG = Fn4366(m, b+40, b+544, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[426]))) = bG
	if bG == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j2
	lH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lH
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[428])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[429])))
	bH = Fn4366(m, b+32, b+544, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[430]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j7
	lI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lI
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[433])))
	ka = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[434])))
	bI = Fn4366(m, b+24, b+544, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[435]))) = bI
	if bI == 0 {
		goto a
	}
	h = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = kp
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bJ
	kq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	kr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447])))
	ks = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	lJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lJ
	bK = Fn4366(m, b+16, b+544, ks, kr, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[449]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ku
	lK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lK
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	kw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[452])))
	kx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[453])))
	bL = Fn4366(m, b+8, b+544, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[454]))) = bL
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		av = 0
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	ay = 0
	if bN == ay {
		bQ = ay
		goto c
	}
	av = ay
b:
	m.G0 = b + 640
	return av
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = bQ
	goto b
a:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		av = aA
		goto b
	}
	az = -1
	bP = bO + az
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		av = az
		goto b
	}
	bQ = az
	goto c
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, hH, b, hI, bV, bW, cY, hJ, hK, N, ba, hL, hM, hN, bb, cZ int32
	var c, bc, c0, hO, bX, hP, aC, c1, bd, hQ, hR, hS, c2, c3, c4, hT int32
	var hU, hV, c5, bY, c6, O, hW, c7, hX, c8, hY, hZ, P, aD, Q, c9 int32
	var da, db, h0, bZ, h1, aE, dc, dd, h2, h3, h4, de, b0, aF, df, be int32
	var h5, h6, dg, b1, aG, dh, di, aj, dj, dk, dl, dm, dn, h7, b2, h8 int32
	var aH, do, dp, h9, ia, ib, dq, b3, aI, dr, bf, ic, id, ds, b4, aJ int32
	var dt, du, R, dv, dw, dx, dy, b5, ak, ie, b6, S, ig, dz, b7, dA int32
	var b8, dB, ih, al, r, s, dC, dD, ii, b9, ij, aK, dE, dF, ik, il int32
	var im, ca, E, in, dG, io, dH, ip, iq, i, dI, dJ, dK, ir, is, am int32
	var an, dL, dM, cb, cc, dN, dO, F, T, bg, bh, j, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, bi, it, cd, U, iu, d1, ce, d2 int32
	var bj, d3, d4, d5, bk, d6, d7, d8, bl, d9, ea, e, bm, eb, ec, ed int32
	var bn, iv, aL, V, G, iw, ee, ix, iy, iz, iA, iB, cf, ef, eg, cg int32
	var iC, eh, ch, ei, iD, iE, ci, iF, cj, ej, iG, W, H, iH, ek, iI int32
	var iJ, iK, iL, iM, ck, el, em, cl, iN, en, cm, eo, iO, iP, cn, bo int32
	var iQ, co, iR, aM, ep, eq, iS, iT, iU, er, t, iV, es, iW, et, iX int32
	var iY, f, cp, eu, ev, ew, iZ, i0, ex, k, ey, cq, ez, eA, eB, i1 int32
	var i2, i3, i4, bp, eC, eD, eE, eF, eG, cr, i5, eH, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, bq, eI, ao, br, bs, jh, ji, bt, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, cs, eR, jj, ap, u, v, eS, eT, jk int32
	var ct, jl, aN, eU, eV, jm, jn, jo, cu, X, jp, eW, jq, eX, jr, js int32
	var l, eY, eZ, e0, e1, jt, ju, aq, ar, e2, e3, cv, cw, e4, e5, bu int32
	var I, bv, Y, d, e6, e7, e8, e9, fa, cx, fb, jv, cy, jw, aO, fc int32
	var fd, jx, jy, jz, cz, Z, jA, fe, jB, ff, jC, jD, n, bw, fg, fh int32
	var jE, fi, jF, fj, jG, jH, aa, jI, jJ, bx, by, fk, fl, fm, fn, aP int32
	var as, fo, fp, o, fq, fr, fs, ft, fu, fv, fw, jK, jL, jM, jN, fx int32
	var fy, fz, fA, cA, jO, fB, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, aQ, fC, fD, fE, fF, fG, fH, aR, cB, fI, fJ, ab, fK, j0, j1 int32
	var j2, fL, at, fM, fN, fO, cC, j3, j4, au, fP, fQ, fR, fS, cD, cE int32
	var fT, fU, aS, aT, aU, g, h, bz, fV, fW, av, aw, ac, cF, fX, bA int32
	var fY, fZ, f0, bB, f1, f2, J, bC, f3, f4, f5, f6, j5, ad, K, j6 int32
	var f7, j7, j8, j9, ka, kb, cG, f8, cH, f9, kc, ga, cI, gb, kd, ke int32
	var cJ, bD, kf, cK, kg, aV, gc, gd, kh, ki, kj, ge, w, kk, gf, kl int32
	var gg, km, kn, x, gh, gi, gj, ko, kp, cL, cM, gk, gl, gm, gn, ax int32
	var aW, gp, gq, kq, gr, gs, gt, gu, bE, gv, gw, gx, gy, ay, bF, bG int32
	var kr, ks, bH, gz, gA, gB, gC, gD, gE, bI, y, z, gF, bJ, gG, gH int32
	var gI, gJ, gK, gL, gM, A, gN, kt, ku, gO, kv, gP, aX, gQ, gR, gS int32
	var kw, kx, az, gT, gU, cN, gV, cO, cP, gW, gX, gY, cQ, ky, gZ, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, bK, B, g0, kK, kL, g1 int32
	var kM, g2, aY, g3, g4, g5, kN, kO, aA, g6, g7, cR, g8, cS, cT, g9 int32
	var ha, ae, af, hb, p, q, cU, cV, cW, aZ, a0, a1, a2, hc, bL, hd int32
	var he, hf, hg, hh, hi, hj, C, D, a3, bM, bN, L, bO, ag, ah, bP int32
	var ai, bQ, hk, hl, bR, hm, hn, bS, ho, hp, bT, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, a4, a5, a6, aB, a7, hz, hA, hB, hC, hD, hE, bU int32
	var hF, hG, a8, a9 int32
	var kP int64
	_, _, _, _ = hN, hS, ji, ks
	cX = 0
	hH = m.G0
	b = hH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	hI = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(hI)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kP
	if l3 == cX {
		goto al
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV < 0 {
		goto f
	}
	if bV == 0 {
		goto al
	}
	switch l2 {
	case 0:
		goto am
	case 1:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 60060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 104833
	hQ = m.G12
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bd+104287, b)
	a = m.M
f:
	c6 = m.G1
	Fn8105(m, c6+60040, 303, c6+1715)
	a = m.M
	a8 = 0
	a9 = b
k:
	m.G0 = a9 + 96
	return a8
an:
	if a7 == 0 {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hz {
		goto q
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hA
	if hA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if a4 == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if a6 == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if bU == 0 {
		a8 = a5
		a9 = aB
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hF {
		a8 = a5
		a9 = aB
		goto k
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hG
	if hG != 0 {
		a8 = a5
		a9 = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a8 = a5
	a9 = aB
	goto k
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if bQ == 0 {
		goto t
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hk {
		goto t
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hl
	if hl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if bR == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hm {
		goto u
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn
	if hn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
u:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if bS == 0 {
		goto v
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ho {
		goto v
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hp
	if hp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+80))
	if bT == 0 {
		goto w
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hq {
		goto w
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hr
	if hr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hs {
		goto x
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ht
	if ht != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hu {
		goto y
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hv
	if hv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hw {
		goto z
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hx
	if hx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	hy = m.G1
	Fn8105(m, hy+60040, bP, hy+1715)
	a = m.M
	a4 = bM
	a5 = 0
	a6 = bN
	aB = L
	a7 = bO
	goto an
b:
	a3 = 0
	bM = a3
	bN = a3
	L = b
	bO = a3
	ag = a3
	ah = C
	bP = D
	ai = a3
	goto l
ao:
	hW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[456])))
	hX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if c8 == 0 {
		goto bf
	}
	hY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, O, c7)
	a = m.M
	P = hY
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	aD = 0
	Q = 304
	if P == aD {
		C = aD
		D = Q
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	db = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[457])))
	bZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[458])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bZ, h1)
	a = m.M
	if aE == 0 {
		goto bh
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	aF = aE
bj:
	df = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[459])))
	h5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[460])))
	h6 = m.Env.PyObject_GetOptionalAttr(m, aF, h5, b+64)
	a = m.M
	if h6 != 0 {
		goto bk
	}
	dg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dg + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	aG = be
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aq:
	aj = Fn8103(m, P, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj == 0 {
		C = aD
		D = Q
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
as:
	dn = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[457])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[458])))
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, h7, b2, h8)
	a = m.M
	if aH == 0 {
		goto bn
	}
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = do + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = aH
bp:
	dr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[459])))
	ic = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[461])))
	id = m.Env.PyObject_GetOptionalAttr(m, aI, ic, b+64)
	a = m.M
	if id != 0 {
		goto bq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ds {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ds + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	aJ = bf
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	R = Fn8103(m, aj, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R == 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
av:
	b5 = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	b6 = ie
bt:
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	if S == 0 {
		goto bu
	}
	ig = m.G5
	if S != ig {
		goto bv
	}
bu:
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if dz != 0 {
		b6 = dz
		goto bt
	}
	b7 = 0
	al = b7
	r = b7
	s = b7
bw:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[457])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[458])))
	ij = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ii, b9, ij)
	a = m.M
	if aK == dC {
		goto bx
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dE + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	E = aK
bz:
	in = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[462])))
	io = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dH == 0 {
		goto bA
	}
	ip = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, E, dG)
	a = m.M
	i = ip
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	if i == 0 {
		bj = E
		goto aw
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto ax
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
	ir = *(*int32)(unsafe.Add(a, uint32(i)+4))
	is = m.G21
	if ir == is {
		goto bC
	}
	F = dK
	T = i
	bg = -2147483646
	bh = b5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	j = Fn8096(m, T, bh, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	if F == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	if j == dT {
		goto bD
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	if r == dU {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if s == 0 {
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto F
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cd = it
bE:
	U = *(*int32)(unsafe.Add(a, uint32(cd)))
	if U == 0 {
		goto bF
	}
	iu = m.G5
	if U != iu {
		goto bG
	}
bF:
	d1 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d1 != 0 {
		cd = d1
		goto bE
	}
	ce = 0
	ap = ce
	u = ce
	v = ce
bH:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	eT = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[457])))
	ct = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[458])))
	jl = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jk, ct, jl)
	a = m.M
	if aN == eS {
		goto bI
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	X = aN
bK:
	jp = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[463])))
	jq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eX == 0 {
		goto bL
	}
	jr = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, X, eW)
	a = m.M
	l = jr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	eY = 314
	if l != 0 {
		goto bN
	}
	ac = eY
	cF = 0
az:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bA == fX {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB == f0 {
		goto H
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f1 {
		goto H
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f2
	if f2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	bC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bC == J {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
I:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	j5 = m.G66
	if f6 == f5 {
		y = ac
		z = J
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j5)))
	if ad == K {
		goto J
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j6)+84))
	if f7&67108864 == 0 {
		goto bO
	}
	j7 = Fn8367(m, ad, K)
	a = m.M
	cJ = j7
aA:
	if cJ == 0 {
		y = ac
		z = J
		goto c
	}
J:
	bD = m.G1
	Fn8105(m, bD+60040, ac, bD+1715)
	a = m.M
	Fn8348(m, bi, b+84, b+92, b+88)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[457])))
	cK = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[458])))
	kg = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cK, kg)
	a = m.M
	if aV == 0 {
		goto bP
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gc {
		w = aV
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc + 1
	w = aV
aB:
	kk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[464])))
	kl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gg == 0 {
		goto bQ
	}
	km = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, w, gf)
	a = m.M
	x = km
bR:
	gh = 318
	if x != 0 {
		goto bS
	}
	y = gh
	z = w
c:
	gF = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = ap
	if bJ == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
K:
	if v == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	gK = 0
	if u == gK {
		goto M
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto M
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bM = j
	bN = cF
	L = b
	bO = R
	ag = 0
	ah = gK
	bP = y
	ai = z
	goto l
bT:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aC
	}
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, c4, hU)
	a = m.M
	if hV != 0 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5
	C = c5
	D = 304
	goto b
bV:
	if N == 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
N:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	c0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[457])))
	bX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[458])))
	hP = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bX, hP)
	a = m.M
	if aC == bc {
		goto bT
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	O = aC
	goto ao
al:
	if l2 != 1 {
		goto be
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	c = bb
	goto N
am:
	hJ = m.G1
	hK = Fn8316(m, l3, l1+l2<<2, b+64, b+52, l2, bV, hJ+60060)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hK < 0 {
		goto bV
	}
	if l2 != 0 {
		c = N
		goto N
	}
	if N != 0 {
		c = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 60060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 104833
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, ba+104287, b+32)
	a = m.M
	goto f
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	goto am
aC:
	bY = Fn8112(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if bY != 0 {
		O = bY
		goto ao
	}
	C = 0
	D = 304
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bf:
	hZ = m.Env.PyObject_GetAttr(m, O, c7)
	a = m.M
	P = hZ
	goto bg
bh:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto aD
	}
	h2 = m.G16
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dd, h3)
	a = m.M
	if h4 != 0 {
		goto bZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = de
	C = de
	D = Q
	goto b
aD:
	b0 = Fn8112(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	if b0 == 0 {
		C = aD
		D = Q
		goto b
	}
	aF = b0
	goto bj
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bk:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	if b1 == 0 {
		C = aD
		D = Q
		goto b
	}
	aG = b1
	goto bm
A:
	C = 0
	D = Q
	goto b
bn:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aE
	}
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dp, ia)
	a = m.M
	if ib != 0 {
		goto b0
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	C = dq
	D = Q
	goto b
aE:
	b3 = Fn8112(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	if b3 == 0 {
		goto A
	}
	aI = b3
	goto bp
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if b4 == 0 {
		goto A
	}
	aJ = b4
	goto bs
bv:
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dA + 1
b1:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dB + 1
b2:
	ih = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	al = S
	r = b8
	s = ih
	goto bw
i:
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = al
	if bL == 0 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hf {
		goto P
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hg
	if hg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	hh = 0
	if s == hh {
		goto Q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto Q
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bM = 0
	bN = hh
	L = b
	bO = R
	ag = aZ
	ah = a0
	bP = a1
	ai = a2
	goto l
R:
	aZ = 0
	a0 = cU
	a1 = cV
	a2 = cW
	goto i
a:
	cU = p
	cV = q
	cW = 0
	goto R
e:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = hb
	p = hb
	q = af
	goto a
m:
	gY = m.G1
	Fn8105(m, gY+60040, 306, gY+1715)
	a = m.M
	Fn8348(m, ak, b+84, b+80, b+88)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = m.G27
	if cQ != ky {
		goto b3
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gZ {
		B = c
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ + 1
	B = c
aF:
	g0 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	g1 = 308
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aY = Fn8373(m, b+64, 3, kM+29, g2<<25>>31+int32(uint32(g2)>>2)&7)
	a = m.M
	if aY != 0 {
		goto b4
	}
	cU = e
	cV = g1
	cW = B
	goto R
aG:
	p = e
	q = 310
	goto a
S:
	gN = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ku
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gO = 311
	kv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aX = Fn8373(m, b+64, 3, kv+28, gP<<25>>31+int32(uint32(gP)>>2)&7)
	a = m.M
	if aX != 0 {
		goto b5
	}
	cU = A
	cV = gO
	cW = 0
	goto R
bG:
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ + 1
b6:
	cs = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eR {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eR + 1
b7:
	jj = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ap = U
	u = jj
	v = cs
	goto bH
g:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d5
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == d5 {
		goto T
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d6 {
		goto T
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d7
	if d7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl == d8 {
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
U:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == e {
		goto V
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
V:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ed
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	iv = m.G63
	aL = 306
	if bn == ed {
		p = e
		q = aL
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	G = *(*int32)(unsafe.Add(a, uint32(iv)))
	if V == G {
		goto m
	}
	iw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iw)+84))
	if ee&67108864 == 0 {
		goto b8
	}
	ix = Fn8367(m, V, G)
	a = m.M
	ci = ix
aH:
	if ci != 0 {
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	cj = iF
b9:
	if cj == 0 {
		p = e
		q = aL
		goto a
	}
	ej = cj
ca:
	iG = m.G67
	W = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	H = *(*int32)(unsafe.Add(a, uint32(iG)))
	if W == H {
		goto W
	}
	iH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if ek&67108864 == 0 {
		goto cb
	}
	iI = Fn8367(m, W, H)
	a = m.M
	cn = iI
aI:
	if cn == 0 {
		p = e
		q = aL
		goto a
	}
W:
	bo = m.G1
	Fn8105(m, bo+60040, 306, bo+1715)
	a = m.M
	Fn8348(m, ak, b+88, b+80, b+84)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[457])))
	co = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[458])))
	iR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, co, iR)
	a = m.M
	if aM == 0 {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ep {
		t = aM
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep + 1
	t = aM
aJ:
	iV = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[468])))
	iW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if et == 0 {
		goto cd
	}
	iX = m.T0[et].(func(*base.Module, int32, int32) int32)(m, t, es)
	a = m.M
	f = iX
ce:
	cp = 310
	if f != 0 {
		goto cf
	}
	aZ = t
	a0 = e
	a1 = cp
	a2 = 0
	goto i
bx:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto cg
	}
	ik = m.G16
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, dF, il)
	a = m.M
	if im == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ca = Fn8112(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	if ca == 0 {
		goto g
	}
	E = ca
	goto bz
bA:
	iq = m.Env.PyObject_GetAttr(m, E, dG)
	a = m.M
	i = iq
	goto bB
aw:
	d3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d3 {
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = d4
	if d4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto g
bC:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
ch:
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cb = 3
	cc = b + 64
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		F = am
		T = an
		bg = cb
		bh = cc
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		F = am
		T = an
		bg = cb
		bh = cc
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = am
	T = an
	bg = cb
	bh = cc
	goto B
bD:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d2 == 0 {
		goto g
	}
	bj = d2
	goto aw
b8:
	iy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+84))
	if -1 < iz {
		goto n
	}
	if -1 < ee {
		goto n
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if iA&1073741824 == 0 {
		goto n
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if iB&64 == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cf == 0 {
		goto cj
	}
	ef = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if ef < 1 {
		ej = bn
		goto ca
	}
	eg = ef
	cg = cf + 16
ck:
	iC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if iC == G {
		goto m
	}
	eh = eg + -1
	if eh == 0 {
		cj = bn
		goto b9
	}
	eg = eh
	cg = cg + 4
	goto ck
n:
	iE = m.Env.PyErr_GivenExceptionMatches(m, V, G)
	a = m.M
	ci = iE
	goto aH
cj:
	ch = V
cl:
	if ch == 0 {
		goto cm
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if ei == G {
		goto m
	}
	ch = ei
	goto cl
cm:
	iD = m.G18
	ci = base.B2i32(G == iD)
	goto aH
cb:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+84))
	if -1 < iK {
		goto o
	}
	if -1 < ek {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if iL&1073741824 == 0 {
		goto o
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if iM&64 == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if ck == 0 {
		goto cn
	}
	el = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if el < 1 {
		p = e
		q = aL
		goto a
	}
	em = el
	cl = ck + 16
co:
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if iN == H {
		goto W
	}
	en = em + -1
	if en == 0 {
		p = e
		q = aL
		goto a
	}
	em = en
	cl = cl + 4
	goto co
o:
	iP = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	cn = iP
	goto aI
cn:
	cm = W
cp:
	if cm == 0 {
		goto cq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if eo != H {
		cm = eo
		goto cp
	}
	goto W
cq:
	iO = m.G18
	cn = base.B2i32(H == iO)
	goto aI
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cr
	}
	iS = m.G16
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, eq, iT)
	a = m.M
	if iU == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	er = Fn8112(m, co)
	a = m.M
	if er == 0 {
		goto aG
	}
	t = er
	goto aJ
cd:
	iY = m.Env.PyObject_GetAttr(m, t, es)
	a = m.M
	f = iY
	goto ce
cf:
	eu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ew + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ex = 0
	k = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto X
	}
	cq = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		eA = cq
		goto ct
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto X
	}
	eA = ez
ct:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if k == 0 {
		p = ex
		q = cp
		goto a
	}
	i1 = m.G9
	if k == i1 {
		goto aL
	}
	i2 = m.G10
	if k == i2 {
		goto aL
	}
	i3 = m.G5
	if k != i3 {
		goto cu
	}
aL:
	i4 = m.G9
	eD = base.B2i32(k == i4)
cv:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aM:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	if eD == eG {
		goto cw
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G27
	if cr != i5 {
		goto cx
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		A = c
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
	A = c
	goto S
cu:
	bp = 0
	eC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if eC < bp {
		aZ = bp
		a0 = bp
		a1 = cp
		a2 = bp
		goto i
	}
	eD = eC
	goto cv
cw:
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bs == 0 {
		goto aN
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if jh == ao {
		goto aN
	}
	ji = m.Env.PyException_SetTraceback(m, bs, ao)
	a = m.M
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = bs
	if bt == 0 {
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eJ {
		goto Y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eK
	if eK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Y:
	if br == 0 {
		goto Z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eP
	ae = b + 84
	af = 312
	goto e
cx:
	i6 = m.G28
	if cr != i6 {
		goto cy
	}
	i7 = m.G28
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+44))
	i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bq = i9
aO:
	if bq != 0 {
		A = bq
		goto S
	}
	p = 0
	q = 311
	goto a
cy:
	ja = m.G29
	if cr == ja {
		jb = m.G29
		jc = *(*int32)(unsafe.Add(a, uint32(jb)+44))
		jd = m.T0[jc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bq = jd
		goto aO
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[470])))
	jg = m.Env.PyObject_Format(m, c, jf)
	a = m.M
	bq = jg
	goto aO
h:
	ac = aw
	cF = av
	goto az
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bz == 0 {
		av = g
		aw = h
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fV {
		av = g
		aw = h
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fW
	if fW != 0 {
		av = g
		aw = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	av = g
	aw = h
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	g = aS
	h = aU
	goto d
bI:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto aP
	}
	jm = m.G16
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, eV, jn)
	a = m.M
	if jo != 0 {
		goto cz
	}
	aS = 0
	aT = b + 88
	aU = 314
	goto j
aP:
	cu = Fn8112(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	if cu != 0 {
		X = cu
		goto bK
	}
	g = 0
	h = 314
	goto d
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bL:
	js = m.Env.PyObject_GetAttr(m, X, eW)
	a = m.M
	l = js
	goto bM
bN:
	eZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eZ {
		goto aQ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	if e0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e1
	jt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ju = m.G21
	if jt == ju {
		goto cA
	}
	bu = -2147483647
	I = e1
	bv = b5
	Y = l
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	d = Fn8096(m, Y, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	if I == 0 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aR
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	if d == 0 {
		ac = eY
		cF = e8
		goto az
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cx
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[457])))
	cy = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[471])))
	jw = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cy, jw)
	a = m.M
	if aO == cx {
		goto cB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fc {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fc + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	Z = aO
cD:
	jA = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[472])))
	jB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if ff == 0 {
		goto cE
	}
	jC = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, Z, fe)
	a = m.M
	n = jC
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bw = 315
	if n == 0 {
		g = d
		h = bw
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto aS
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fh
	if fh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aS:
	jE = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[473])))
	jF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fj == 0 {
		goto cG
	}
	jG = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, d, fi)
	a = m.M
	aa = jG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	if aa == 0 {
		g = d
		h = bw
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jJ = m.G21
	if jI == jJ {
		goto cI
	}
	aP = n
	as = 0
	fo = b5
	fp = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	o = Fn8096(m, aP, fo, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if as == 0 {
		goto ad
	}
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fw
	if o == fw {
		g = d
		h = bw
		goto d
	}
	jK = m.G9
	if o == jK {
		goto aV
	}
	jL = m.G10
	if o == jL {
		goto aV
	}
	jM = m.G5
	if o != jM {
		goto cK
	}
aV:
	jN = m.G9
	fy = base.B2i32(o == jN)
cL:
	fz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fz {
		goto aW
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fA
	if fA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fy != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = m.G27
	if cA != jO {
		goto cN
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ab = c
cP:
	fK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	j2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	at = Fn8373(m, b+64, 3, j2+28, fL<<25>>31+int32(uint32(fL)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fM = 316
	if at == 0 {
		av = d
		aw = fM
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fN {
		goto aX
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fO
	if fO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	au = Fn8096(m, j4, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aY:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fR
	if au == fR {
		av = d
		aw = fM
		goto h
	}
	fS = 0
	Fn8141(m, au, fS, fS)
	a = m.M
	cD = 316
	cE = b + 84
	fT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fT {
		aS = d
		aT = cE
		aU = cD
		goto j
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fU
	if fU != 0 {
		aS = d
		aT = cE
		aU = cD
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aS = d
	aT = cE
	aU = cD
	goto j
cA:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e2 + 1
cQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	cv = 2
	cw = b + 64
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e4 {
		bu = cv
		I = aq
		bv = cw
		Y = ar
		goto ab
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e5
	if e5 != 0 {
		bu = cv
		I = aq
		bv = cw
		Y = ar
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bu = cv
	I = aq
	bv = cw
	Y = ar
	goto ab
cB:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto aZ
	}
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fd, jy)
	a = m.M
	if jz != 0 {
		goto cS
	}
	aS = d
	aT = b + 80
	aU = 315
	goto j
aZ:
	cz = Fn8112(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	if cz != 0 {
		Z = cz
		goto cD
	}
	g = d
	h = 315
	goto d
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cE:
	jD = m.Env.PyObject_GetAttr(m, Z, fe)
	a = m.M
	n = jD
	goto cF
cG:
	jH = m.Env.PyObject_GetAttr(m, d, fi)
	a = m.M
	aa = jH
	goto cH
cI:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fk {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fk + 1
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fl + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto a0
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	aP = by
	as = bx
	fo = b + 64
	fp = 2
	goto cJ
cK:
	fx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fx < 0 {
		g = d
		h = bw
		goto d
	}
	fy = fx
	goto cL
cM:
	if v == 0 {
		goto ae
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto ae
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if ap == 0 {
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fE {
		goto af
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fF
	if fF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	if u == 0 {
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fG {
		goto ag
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	aR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	if aR != 0 {
		goto cV
	}
	cB = 0
	bM = j
	bN = d
	L = b
	bO = R
	ag = cB
	ah = cB
	bP = 320
	ai = cB
	goto l
cN:
	jP = m.G28
	if cA != jP {
		goto cW
	}
	jQ = m.G28
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+44))
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aQ = jS
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if aQ != 0 {
		ab = aQ
		goto cP
	}
	g = d
	h = 316
	goto d
cW:
	jT = m.G29
	if cA == jT {
		jU = m.G29
		jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
		jW = m.T0[jV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aQ = jW
		goto a1
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[470])))
	jZ = m.Env.PyObject_Format(m, c, jY)
	a = m.M
	aQ = jZ
	goto a1
cV:
	fI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fI {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fI + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = j
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a4 = j
	a5 = aR
	a6 = d
	aB = b
	a7 = R
	goto an
bO:
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+84))
	if -1 < j9 {
		goto p
	}
	if -1 < f7 {
		goto p
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if ka&1073741824 == 0 {
		goto p
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if kb&64 == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cG == 0 {
		goto cZ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if f8 < 1 {
		y = ac
		z = J
		goto c
	}
	cH = cG + 16
	f9 = f8
c0:
	kc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if kc == K {
		goto J
	}
	ga = f9 + -1
	if ga == 0 {
		y = ac
		z = J
		goto c
	}
	cH = cH + 4
	f9 = ga
	goto c0
p:
	ke = m.Env.PyErr_GivenExceptionMatches(m, ad, K)
	a = m.M
	cJ = ke
	goto aA
cZ:
	cI = ad
c1:
	if cI == 0 {
		goto c2
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if gb != K {
		cI = gb
		goto c1
	}
	goto J
c2:
	kd = m.G18
	cJ = base.B2i32(K == kd)
	goto aA
bP:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto a2
	}
	kh = m.G16
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, gd, ki)
	a = m.M
	if kj != 0 {
		goto c3
	}
	y = 318
	z = J
	goto c
a2:
	ge = Fn8112(m, cK)
	a = m.M
	if ge != 0 {
		w = ge
		goto aB
	}
	y = 318
	z = J
	goto c
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
bQ:
	kn = m.Env.PyObject_GetAttr(m, w, gf)
	a = m.M
	x = kn
	goto bR
bS:
	gi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gi {
		goto a3
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	if gj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a3:
	ko = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kp = m.G21
	if ko == kp {
		goto c4
	}
	ax = 0
	aW = x
	gp = -2147483647
	gq = b + 60
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	kq = Fn8096(m, aW, gq, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kq
	if ax == 0 {
		goto ah
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gr {
		goto ah
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs
	if gs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	gt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE != 0 {
		goto c6
	}
	y = gh
	z = 0
	goto c
c4:
	cL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gk + 1
c7:
	gl = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gl + 1
c8:
	gm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gm {
		goto a5
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gn
	if gn != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a5:
	ax = cM
	aW = cL
	gp = 2
	gq = b + 56
	goto c5
c6:
	gv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gv {
		goto a6
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gw
	if gw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	gy = m.Env.PyThreadState_Get(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == gx {
		goto a7
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if kr == ay {
		goto a7
	}
	ks = m.Env.PyException_SetTraceback(m, bG, ay)
	a = m.M
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(gy)+88))
	*(*int32)(unsafe.Add(a, uint32(gy)+88)) = bG
	if bH == 0 {
		goto ai
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gz {
		goto ai
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gA
	if gA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ai:
	if bF == 0 {
		goto aj
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gB {
		goto aj
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gC
	if gC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aj:
	if ay == 0 {
		goto ak
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		goto ak
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ak:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	y = 319
	z = bI
	goto c
b5:
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		goto a8
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	kw = m.G6
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	az = Fn8096(m, kx, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	gT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gT {
		goto a9
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gU
	if gU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	cN = 0
	if az == cN {
		aZ = cN
		a0 = gS
		a1 = gO
		a2 = cN
		goto i
	}
	gV = 0
	Fn8141(m, az, gV, gV)
	a = m.M
	cO = 311
	cP = b + 92
	gW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gW {
		ae = cP
		af = cO
		goto e
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gX
	if gX != 0 {
		ae = cP
		af = cO
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ae = cP
	af = cO
	goto e
b3:
	kz = m.G28
	if cQ != kz {
		goto c9
	}
	kA = m.G28
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bK = kC
ba:
	if bK != 0 {
		B = bK
		goto aF
	}
	p = e
	q = 308
	goto a
c9:
	kD = m.G29
	if cQ == kD {
		kE = m.G29
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bK = kG
		goto ba
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[470])))
	kJ = m.Env.PyObject_Format(m, c, kI)
	a = m.M
	bK = kJ
	goto ba
b4:
	g3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g3 {
		goto bb
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g4
	if g4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bb:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	aA = Fn8096(m, kO, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	g6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bc:
	cR = 0
	if aA == cR {
		aZ = cR
		a0 = g5
		a1 = g1
		a2 = cR
		goto i
	}
	g8 = 0
	Fn8141(m, aA, g8, g8)
	a = m.M
	cS = 308
	cT = b + 92
	g9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g9 {
		ae = cT
		af = cS
		goto e
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha
	if ha != 0 {
		ae = cT
		af = cS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = cT
	af = cS
	goto e
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, jr, b, bK, cL, cM, dP, cN, dQ, cO, dR, cP, dS, cQ, dT, cR int32
	var js, jt, dU, ju, dV, jv, dW, bL, dX, jw, dY, jx, dZ, bM, d0, jy int32
	var d1, jz, d2, bN, d3, jA, d4, jB, d5, bO, d6, jC, d7, jD, d8, bP int32
	var jE, cS, jF, cT, bQ, d9, ea, bR, eb, ec, ed, bS, ee, cU, cV, cW int32
	var cX, ef, cY, eg, jG, eh, jH, ei, ej, jI, ek, jJ, el, em, jK, en int32
	var jL, eo, ep, jM, bT, jN, eq, jO, cZ, a8, jP, er, es, jQ, jR, jS int32
	var a9, X, ba, bb, bc, jT, q, c, jU, et, c0, jV, jW, eu, ev, ew int32
	var jX, jY, ex, x, ey, ez, jZ, j0, j1, j2, eA, eB, bU, eC, eD, eE int32
	var j3, j4, eF, j5, j6, j7, j8, j9, ka, kb, kc, eG, kd, ke, eH, eI int32
	var kf, kg, eJ, Y, eK, eL, kh, eM, ki, eN, kj, kk, eO, eP, eQ, eR int32
	var kl, km, eS, kn, eT, ko, kp, eU, eV, eW, kq, c1, kr, bd, eX, eY int32
	var ks, kt, ku, eZ, H, kv, kw, c2, c3, e0, e1, e2, e3, e4, e5, Z int32
	var ay, kx, aa, e6, ab, e7, e8, e9, fa, fb, fc, fd, fe, ff, be, ky int32
	var fg, kz, fh, kA, kB, fi, fj, fk, fl, kC, fm, kD, fn, kE, kF, L int32
	var kG, fo, kH, fp, kI, kJ, fq, fr, fs, ft, kK, c4, c5, kL, kM, u int32
	var fu, kN, kO, fv, fw, fx, fy, fz, bV, bW, bX, bY, bZ, kP, fA, c6 int32
	var kQ, c7, b0, b1, b2, fB, g, b3, bf, c8, k, l, n, I, kR, kS int32
	var fC, kT, c9, fD, da, fE, fF, db, dc, fG, fH, kU, kV, kW, fI, fJ int32
	var h, b4, fK, kX, kY, fL, fM, b5, fN, kZ, dd, b6, fO, k0, fP, de int32
	var fQ, fR, bg, k1, k2, k3, k4, df, fS, fT, fU, k5, k6, k7, b7, fV int32
	var b8, fW, dg, fX, fY, fZ, dh, f0, bh, bi, bj, f1, f2, r, f3, f4 int32
	var k8, f5, k9, b9, az, la, aA, lb, bk, lc, ld, f6, f7, f8, f9, ga int32
	var gb, j, o, p, gc, gd, ge, gf, gg, gh, le, gi, lf, gj, lg, lh int32
	var ca, gk, di, dj, N, gl, li, lj, gm, gn, ac, O, gp, gq, gr, gs int32
	var lk, ll, lm, ln, lo, dk, lp, lq, gt, dl, lr, gu, gv, gw, gx, gy int32
	var gz, gA, gB, ad, ls, gC, lt, lu, gD, lv, lw, lx, ly, gE, ae, gF int32
	var gG, gH, gI, lz, gJ, lA, gK, lB, lC, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, d, e, f, lD, gU, lE, dm, lF, bl, gV, gW, lG, lH, lI int32
	var gX, y, lJ, gY, lK, gZ, lL, lM, af, g0, lN, lO, dn, do, g1, g2 int32
	var g3, g4, ag, aB, g5, g6, lP, ah, g7, ai, g8, g9, ha, hb, hc, hd int32
	var he, hf, dp, hg, hh, hi, dq, dr, ds, dt, du, dv, dw, bm, lQ, hj int32
	var lR, hk, lS, lT, hl, hm, hn, ho, lU, hp, lV, hq, lW, lX, hr, lY int32
	var lZ, z, l4, hs, l5, ht, l6, l7, aj, hu, l8, l9, bn, dx, hv, hw int32
	var ma, mb, dy, dz, hx, hy, hz, hA, dA, hB, hC, bo, i, hD, hE, hF int32
	var hG, hH, mc, md, hI, hJ, cb, hK, me, dB, cc, hL, mf, hM, dC, hN int32
	var hO, bp, mg, mh, mi, mj, dD, hP, hQ, hR, mk, ml, mm, cd, hS, ce int32
	var hT, dE, hU, hV, dF, hW, hX, bq, br, bs, hY, hZ, s, h0, h1, mn int32
	var mo, cf, aC, h2, mp, aD, mq, bt, h3, mr, ms, h4, h5, h6, h7, h8 int32
	var h9, w, v, A, mt, ia, mu, ib, mv, mw, ic, id, dG, ie, ig, mx int32
	var ih, my, ii, mz, mA, ij, ik, il, im, in, mB, io, mC, ip, mD, mE int32
	var iq, ir, is, it, iu, iv, iw, dH, dI, dJ, ix, iy, mF, mG, mH, mI int32
	var mJ, bu, bv, bw, bx, by, bz, iz, dK, dL, dM, iA, iB, mK, mL, mM int32
	var mN, mO, ak, al, am, an, ao, ap, aq, iC, P, Q, B, R, S, T int32
	var U, V, W, iD, iE, bA, bB, bC, bD, bE, bF, bG, bH, dN, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, iF, iG, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, cg, ch, ci, cj, ck, cl, cm, cn, iH, iI, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, co, cp, cq, cr, cs, ct, cu, cv, iJ, iK, ar, as, at int32
	var au, av, aw, ax, iL, iM, iN, iO, J, K, iP, C, D, E, F, G int32
	var iQ, a3, t, a4, a5, a6, iR, iS, iT, iU, iV, iW, cw, iX, iY, cx int32
	var iZ, i0, cy, i1, i2, cz, i3, i4, cA, i5, i6, cB, i7, i8, cC, i9 int32
	var ja, jb, cD, mP, mQ, mR, cE, jc, jd, cF, je, jf, cG, jg, jh, cH int32
	var ji, jj, cI, jk, jl, cJ, jm, jn, cK, jo, jp, jq, bI, bJ int32
	var dO, mS, mT, mU, mV int64
	_, _, _, _, _, _, _, _, _ = jP, jS, k4, k7, mj, mm, mJ, mO, mR
	a7 = 0
	jr = m.G0
	b = jr - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a7
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	bK = m.G1
	mS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mV
	if l3 == a7 {
		goto W
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto v
	}
	if cL == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 21920
	jP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	er = a8 + 5130
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	if l2 < 2 {
		goto be
	}
	es = 5
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	jQ = m.G12
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, a8+104287, b)
	a = m.M
h:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cF == 0 {
		goto w
	}
	je = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < je {
		goto w
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jf
	if jf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
w:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cG == 0 {
		goto x
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jg {
		goto x
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jh
	if jh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cH == 0 {
		goto y
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ji {
		goto y
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jj
	if jj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
y:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cI == 0 {
		goto z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jk {
		goto z
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jl
	if jl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cJ == 0 {
		goto A
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jm {
		goto A
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jn
	if jn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cK == 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jo {
		goto B
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jp
	if jp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
B:
	jq = m.G1
	Fn8478(m, jq+74920, 387, jq+2303)
	a = m.M
	bI = b
	bJ = 0
i:
	m.G0 = bI + 224
	return bJ
v:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cE == 0 {
		goto h
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jc {
		goto h
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jd
	if jd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD + 21920
	mP = m.G12
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, cD+104287, b+128)
	a = m.M
	goto v
j:
	jT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[478])))
	if jU == 0 {
		goto k
	}
	et = 0
	c0 = 397
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[479])))
	eu = Fn8712(m, q, jW)
	a = m.M
	if eu < et {
		J = et
		K = c0
		goto b
	}
	if eu != 0 {
		goto ad
	}
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ev + 1
bg:
	ew = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	ex = 0
	x = m.Env.PyObject_VectorcallMethod(m, jY, b+160, int32(-2147483646), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if x == 0 {
		J = ex
		K = c0
		goto b
	}
	jZ = m.G9
	if x == jZ {
		goto af
	}
	j0 = m.G10
	if x == j0 {
		goto af
	}
	j1 = m.G5
	if x != j1 {
		goto bh
	}
af:
	j2 = m.G9
	eC = base.B2i32(x == j2)
bi:
	eD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eD {
		goto ag
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eE
	if eE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	if eC != 0 {
		goto ad
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[482])))
	eF = 0
	j5 = m.G40
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	Fn8513(m, j6, j4, eF)
	a = m.M
	J = eF
	K = c0
b:
	iP = 0
	C = J
	D = b
	E = iP
	F = iP
	G = K
a:
	iQ = m.G1
	Fn8478(m, iQ+74920, G, iQ+2303)
	a = m.M
	a3 = C
	t = D
	a4 = 0
	a5 = E
	a6 = F
ah:
	if a5 == 0 {
		goto C
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iR {
		goto C
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iS
	if iS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	if a6 == 0 {
		goto D
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iT {
		goto D
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU
	if iU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iV {
		goto E
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iW
	if iW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if cw == 0 {
		goto F
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iX {
		goto F
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iY
	if iY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
F:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+196))
	if cx == 0 {
		goto G
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iZ {
		goto G
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = i0
	if i0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if cy == 0 {
		goto H
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < i1 {
		goto H
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2
	if i2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+204))
	if cz == 0 {
		goto I
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < i3 {
		goto I
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = i4
	if i4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+208))
	if cA == 0 {
		goto J
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < i5 {
		goto J
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i6
	if i6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if cB == 0 {
		goto K
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i7 {
		goto K
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i8
	if i8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if cC == 0 {
		bI = t
		bJ = a4
		goto i
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i9 {
		bI = t
		bJ = a4
		goto i
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ja
	if ja != 0 {
		bI = t
		bJ = a4
		goto i
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bI = t
	bJ = a4
	goto i
W:
	cT = 0
	switch l2 + -2 {
	case 0:
		cU = a7
		cV = cT
		cW = cT
		goto ai
	case 1:
		ec = a7
		ed = cT
		goto aj
	case 2:
		ea = a7
		goto ak
	case 3:
		goto bj
	default:
		goto bb
	}
X:
	cR = 0
	js = m.G1
	jt = Fn8676(m, l3, l1+l2<<2, b+160, cR, b+192, l2, cL, js+80351, cR)
	a = m.M
	if jt < cR {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dU != 0 {
		bL = dU
		goto bk
	}
	ju = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < dV {
		goto bl
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = dV + 1
bl:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	bL = dW
bk:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dX != 0 {
		bM = dX
		goto bm
	}
	jw = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < dY {
		goto bn
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = dY + 1
bn:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dZ
	bM = dZ
bm:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d0 != 0 {
		bN = d0
		goto bo
	}
	jy = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < d1 {
		goto bp
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = d1 + 1
bp:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d2
	bN = d2
bo:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d3 != 0 {
		bO = d3
		goto bq
	}
	jA = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < d4 {
		goto br
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = d4 + 1
br:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	bO = d5
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d6 != 0 {
		bP = d6
		goto bs
	}
	jC = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < d7 {
		goto bt
	}
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(jD))) = d7 + 1
bt:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d8
	bP = d8
bs:
	if 1 < uint32(l2) {
		a9 = bN
		X = bL
		ba = bM
		bb = bO
		bc = bP
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if jE == 0 {
		jb = l2
		goto ac
	}
	cS = l2 + 1
	if cS == 2 {
		a9 = bN
		X = bL
		ba = bM
		bb = bO
		bc = bP
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b+192+cS<<2)))
	if jF == 0 {
		jb = cS
		goto ac
	}
	a9 = bN
	X = bL
	ba = bM
	bb = bO
	bc = bP
	goto j
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dT + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cQ
	goto X
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cP
	goto Y
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < dR {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = dR + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	goto Z
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = dQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	goto aa
ba:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dP {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dP + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cM
	goto ab
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ef {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ef + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eg + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cY
	if cV != 0 {
		ej = cV
		goto bB
	}
	jG = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eh {
		goto bC
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = eh + 1
bC:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ei
	ej = ei
bB:
	if cW != 0 {
		em = cW
		goto bD
	}
	jI = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < ek {
		goto bE
	}
	jJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ek + 1
bE:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = el
	em = el
bD:
	if cU != 0 {
		ep = cU
		goto bF
	}
	jK = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < en {
		goto bG
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = en + 1
bG:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo
	ep = eo
bF:
	jM = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(jM)))
	if bT < 1073741824 {
		goto bH
	}
	jN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jN
al:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cZ
	a9 = ep
	X = ej
	ba = em
	bb = cZ
	bc = cZ
	goto j
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ee {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ee + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	cU = ec
	cV = bS
	cW = ed
	goto ai
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eb {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eb + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bR
	ec = ea
	ed = bR
	goto aj
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d9 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	ea = bQ
	goto ak
bH:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eq
	if bT == 1073741823 {
		goto al
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = bT + 2
	goto al
bc:
	er = a8 + 5883
	goto bd
be:
	es = 2
	goto bf
am:
	J = 0
	K = 403
	goto b
l:
	if ar == 0 {
		goto L
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iL {
		goto L
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iM
	if iM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if ax == 0 {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iN {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iO
	if iO != 0 {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	C = as
	D = at
	E = au
	F = av
	G = aw
	goto a
an:
	iJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iJ {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cv
		goto l
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iK
	if iK != 0 {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cv
		goto l
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	ar = co
	as = cp
	at = cq
	au = cr
	av = cs
	aw = ct
	ax = cv
	goto l
e:
	if a1 == 0 {
		ar = aV
		as = aW
		at = aX
		au = aY
		av = aZ
		aw = a0
		ax = a2
		goto l
	}
	co = aV
	cp = aW
	cq = aX
	cr = aY
	cs = aZ
	ct = a0
	cu = a1
	cv = a2
	goto an
ao:
	iH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iH {
		aV = cg
		aW = ch
		aX = b
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cm
		a2 = cn
		goto e
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iI
	if iI != 0 {
		aV = cg
		aW = ch
		aX = b
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cm
		a2 = cn
		goto e
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	aV = cg
	aW = ch
	aX = b
	aY = ci
	aZ = cj
	a0 = ck
	a1 = cm
	a2 = cn
	goto e
f:
	if aS == 0 {
		aV = aN
		aW = aO
		aX = b
		aY = aP
		aZ = aQ
		a0 = aR
		a1 = aT
		a2 = aU
		goto e
	}
	cg = aN
	ch = aO
	ci = aP
	cj = aQ
	ck = aR
	cl = aS
	cm = aT
	cn = aU
	goto ao
m:
	iF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iF {
		aN = aE
		aO = aF
		aP = aG
		aQ = aH
		aR = aI
		aS = aK
		aT = aL
		aU = aM
		goto f
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iG
	if iG != 0 {
		aN = aE
		aO = aF
		aP = aG
		aQ = aH
		aR = aI
		aS = aK
		aT = aL
		aU = aM
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aN = aE
	aO = aF
	aP = aG
	aQ = aH
	aR = aI
	aS = aK
	aT = aL
	aU = aM
	goto f
n:
	dN = 0
	if bF == dN {
		aN = bA
		aO = bB
		aP = bC
		aQ = bD
		aR = bE
		aS = bG
		aT = bH
		aU = dN
		goto f
	}
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
	aM = dN
	goto m
c:
	iD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iD {
		goto ap
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iE
	if iE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bA = P
	bB = Q
	bC = R
	bD = S
	bE = T
	bF = U
	bG = V
	bH = W
	goto n
d:
	iC = 0
	P = iC
	Q = ak
	B = al
	R = am
	S = an
	T = ao
	U = ap
	V = aq
	W = iC
	goto c
M:
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	mK = Fn8710(m)
	a = m.M
	if mK != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	mL = m.G1
	mM = m.G22
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, mL+45284, b+112)
	a = m.M
bL:
	bA = 0
	bB = k
	bC = l
	bD = n
	bE = 406
	bF = dM
	bG = g
	bH = az
	goto n
o:
	P = 0
	Q = o
	B = ad
	R = p
	S = j
	T = di
	U = O
	V = g
	W = dj
	goto c
g:
	iz = 0
	cg = iz
	ch = bu
	ci = bv
	cj = bw
	ck = bx
	cl = by
	cm = bz
	cn = iz
	goto ao
p:
	lU = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[483])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lV)+76))
	if hq == 0 {
		goto bM
	}
	lW = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, c, hp, a9)
	a = m.M
	hr = lW
bN:
	if 0 <= hr {
		goto bO
	}
	C = d
	D = b
	E = e
	F = f
	G = 410
	goto a
bP:
	lQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[484])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lR)+76))
	if hk == 0 {
		goto bQ
	}
	lS = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, ai)
	a = m.M
	hl = lS
bR:
	hm = 0
	if hm <= hl {
		goto bS
	}
	bu = d
	bv = e
	bw = f
	bx = 409
	by = ai
	bz = hm
	goto g
ar:
	bm = 0
	if ds == bm {
		bA = dq
		bB = dr
		bC = dt
		bD = du
		bE = dv
		bF = dw
		bG = bm
		bH = bm
		goto n
	}
	P = dq
	Q = dr
	B = ds
	R = dt
	S = du
	T = dv
	U = dw
	V = bm
	W = bm
	goto c
k:
	eH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eH + 1
bT:
	eI = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	eJ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, kg, b+160, int32(-2147483646), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if Y != 0 {
		goto bU
	}
	J = eJ
	K = 399
	goto b
ad:
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[478])))
	if j8 == 0 {
		goto k
	}
	j9 = m.G5
	if X != j9 {
		goto k
	}
	ka = m.G5
	if ba != ka {
		goto k
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[486])))
	eG = 0
	kd = m.G40
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	Fn8513(m, ke, kc, eG)
	a = m.M
	J = eG
	K = 398
	goto b
bh:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bi
	}
	bU = 0
	dq = eA
	dr = bU
	ds = x
	dt = bU
	du = bU
	dv = 397
	dw = bU
	goto ar
bU:
	kh = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[487])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ki)+76))
	if eN == 0 {
		goto bV
	}
	kj = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, c, eM, Y)
	a = m.M
	eO = kj
bW:
	eP = 0
	if eP <= eO {
		goto bX
	}
	bW = Y
	bX = eP
	bY = 399
N:
	bZ = 0
	ak = bZ
	al = bW
	am = bX
	an = bZ
	ao = bY
	ap = bZ
	aq = bZ
	goto d
bV:
	kk = m.Env.PyObject_SetAttr(m, c, eM, Y)
	a = m.M
	eO = kk
	goto bW
q:
	lD = m.G5
	if bc == lD {
		goto p
	}
	gU = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[488])))
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[489])))
	lF = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lE, dm, lF)
	a = m.M
	if bl == 0 {
		goto bY
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gV {
		y = bl
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV + 1
	y = bl
at:
	lJ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[484])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gZ == 0 {
		goto bZ
	}
	lL = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c, gY)
	a = m.M
	af = lL
b0:
	if af != 0 {
		goto b1
	}
	g0 = 0
	ak = d
	al = y
	am = e
	an = f
	ao = 409
	ap = g0
	aq = g0
	goto d
r:
	c8 = 0
	k = c8
	l = c8
	n = c8
	I = b3
O:
	if bf != 0 {
		goto b2
	}
	kR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kS = m.G32
	fC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kR != kS {
		goto b3
	}
	if fC <= I {
		goto s
	}
	kT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(kT+I<<2)))
	fD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if fD < 1073741824 {
		fF = fD
		db = c9
		goto au
	}
	dc = c9
av:
	h = dc
	b4 = I + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kX = m.G31
	if fK == kX {
		goto b5
	}
	kY = m.G32
	if fK != kY {
		goto b6
	}
	fL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fL != 3 {
		bg = fL
		goto aw
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fN {
		dd = fM
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dd = kZ
b7:
	b6 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fO {
		fP = dd
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fO + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fP = k0
b8:
	de = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if fQ <= 1073741823 {
		fY = fQ
		fZ = b6
		dh = de
		f0 = b5
		goto ax
	}
	bh = b6
	bi = de
	bj = b5
ay:
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		j = bh
		o = bi
		p = bj
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 == 0 {
		f8 = h
		f9 = bh
		ga = bi
		gb = bj
		goto az
	}
	j = bh
	o = bi
	p = bj
t:
	if l == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		goto P
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto Q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gg {
		goto R
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gh
	if gh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	le = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[484])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if gj == 0 {
		goto b9
	}
	lg = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	ca = lg
ca:
	if ca != 0 {
		goto cb
	}
	gk = 0
	gP = gk
	gQ = 407
	gR = gk
cc:
	aN = gP
	aO = o
	aP = p
	aQ = j
	aR = gQ
	aS = g
	aT = 0
	aU = gR
	goto f
aA:
	if 1073741823 < c7 {
		g = b0
		b3 = b1
		bf = b2
		goto r
	}
	fB = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		g = b0
		b3 = b1
		bf = b2
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = b0
	b3 = b1
	bf = b2
	goto r
cd:
	kP = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kP)+112))
	if fA != 0 {
		goto ce
	}
	c6 = 0
	ak = c6
	al = u
	am = fz
	an = c6
	ao = fy
	ap = c6
	aq = bV
	goto d
bX:
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	kl = m.G5
	if X == kl {
		goto cf
	}
	km = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[490])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if eT == 0 {
		goto cg
	}
	ko = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, c, eS, X)
	a = m.M
	eU = ko
ch:
	eV = 0
	if !(eV <= eU) {
		J = eV
		K = 401
		goto b
	}
S:
	kC = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[490])))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fn == 0 {
		goto ci
	}
	kE = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	L = kE
cj:
	if L != 0 {
		goto ck
	}
	J = 0
	K = 404
	goto b
cf:
	eW = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[488])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[491])))
	kr = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, kq, c1, kr)
	a = m.M
	if bd == 0 {
		goto cl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		H = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eX + 1
	H = bd
aC:
	kv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kw = m.G21
	if kv == kw {
		goto cm
	}
	e4 = -2147483648
	e5 = b + 164
	Z = 0
	ay = H
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	kx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[492])))
	if aa == 0 {
		fe = Z
		ff = ay
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6 + 1
cp:
	ab = m.Env.PyObject_Vectorcall(m, ay, e5, e4, aa)
	a = m.M
	if Z == 0 {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e9 {
		goto aD
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fa
	if fa != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	if ab != 0 {
		goto cq
	}
	fd = 0
	fe = fd
	ff = fd
co:
	be = 0
	bA = be
	bB = be
	bC = be
	bD = be
	bE = 403
	bF = fe
	bG = ff
	bH = be
	goto n
cg:
	kp = m.Env.PyObject_SetAttr(m, c, eS, X)
	a = m.M
	eU = kp
	goto ch
cl:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cr
	}
	ks = m.G16
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eY, kt)
	a = m.M
	if ku == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eZ = Fn8485(m, c1)
	a = m.M
	if eZ == 0 {
		goto am
	}
	H = eZ
	goto aC
cm:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < e0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = e0 + 1
cs:
	e1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < e1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = e1 + 1
ct:
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	e4 = 1
	e5 = b + 160
	Z = c3
	ay = c2
	goto cn
cq:
	ky = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[490])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kz)+76))
	if fh == 0 {
		goto cu
	}
	kA = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, ab)
	a = m.M
	fi = kA
cv:
	fj = 0
	if fj <= fi {
		goto cw
	}
	bW = ab
	bX = fj
	bY = 403
	goto N
cu:
	kB = m.Env.PyObject_SetAttr(m, c, fg, ab)
	a = m.M
	fi = kB
	goto cv
cw:
	fk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto S
ci:
	kF = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	L = kF
	goto cj
ck:
	kG = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[484])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if fp == 0 {
		goto cx
	}
	kI = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, c, fo, L)
	a = m.M
	fq = kI
cy:
	fr = 0
	if fr <= fq {
		goto cz
	}
	bW = L
	bX = fr
	bY = 404
	goto N
cx:
	kJ = m.Env.PyObject_SetAttr(m, c, fo, L)
	a = m.M
	fq = kJ
	goto cy
cz:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto aG
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	kK = m.G5
	if bb == kK {
		c4 = 0
		d = c4
		e = c4
		f = c4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[493])))
	u = Fn8476(m, kM, b+164, -2147483647, c5)
	a = m.M
	if u == 0 {
		J = c5
		K = 406
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G32
	if fu == kN {
		goto cA
	}
	kO = m.G31
	if fu != kO {
		goto cB
	}
cA:
	fv = *(*int32)(unsafe.Add(a, uint32(u)))
	if fv <= 1073741823 {
		goto cC
	}
	g = u
	b3 = 0
	bf = 0
	goto r
cB:
	fy = 406
	fz = 0
	bV = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bV != 0 {
		goto cd
	}
	bW = u
	bX = fz
	bY = fy
	goto N
cC:
	fw = fv + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fw
	fx = 0
	c7 = fw
	b0 = u
	b1 = fx
	b2 = fx
	goto aA
ce:
	kQ = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = kQ
	b0 = bV
	b1 = -1
	b2 = fA
	goto aA
s:
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		d = k
		e = l
		f = n
		goto q
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fJ
	if fJ != 0 {
		d = k
		e = l
		f = n
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = k
	e = l
	f = n
	goto q
b2:
	fG = m.T0[bf].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fG != 0 {
		h = fG
		b4 = I
		goto b4
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto s
	}
	kU = m.G23
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn8514(m, fH, kV)
	a = m.M
	if kW != 0 {
		goto cD
	}
	bu = k
	bv = l
	bw = n
	bx = 406
	by = g
	bz = 0
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(db))) = fF + 1
	dc = db
	goto av
b3:
	if fC <= I {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(g+16+I<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fE {
		dc = da
		goto av
	}
	fF = fE
	db = da
	goto au
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
az:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	j = f9
	o = ga
	p = gb
	goto t
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	k8 = m.G1
	f5 = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(k9)+112))
	az = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if az != 0 {
		goto cF
	}
	dK = k8 + 21920
	dL = 0
	dM = f5
	goto M
aI:
	ak = k
	al = h
	am = l
	an = n
	ao = 406
	ap = 0
	aq = g
	goto d
b6:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cE
	}
	goto aI
ax:
	*(*int32)(unsafe.Add(a, uint32(dh))) = fY + 1
	bh = fZ
	bi = dh
	bj = f0
	goto ay
cG:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fV + 1
cH:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fW {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fW + 1
cI:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741824 <= fX {
		bh = b8
		bi = dg
		bj = b7
		goto ay
	}
	fY = fX
	fZ = b8
	dh = dg
	f0 = b7
	goto ax
aw:
	if bg < 4 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	k1 = m.G1
	k2 = m.G22
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+104371, b+80)
	a = m.M
	goto aI
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fR == 3 {
		goto cG
	}
	bg = fR
	goto aw
cJ:
	df = 0
	fS = 406
	if bg < df {
		ak = k
		al = h
		am = l
		an = n
		ao = fS
		ap = df
		aq = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	fT = m.G1
	if bg == 1 {
		goto cK
	}
	fU = 21920
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fT + fU
	k5 = m.G22
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, fT+45284, b+96)
	a = m.M
	ak = k
	al = h
	am = l
	an = n
	ao = fS
	ap = df
	aq = g
	goto d
cK:
	fU = 104833
	goto cL
cF:
	la = m.G1
	aA = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aA == 0 {
		dK = la + 104833
		dL = 1
		dM = f5
		goto M
	}
	lb = m.G1
	bk = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bk == 0 {
		dK = lb + 21920
		dL = 2
		dM = aA
		goto M
	}
	lc = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ld = Fn8709(m, lc, 3)
	a = m.M
	if !(0 <= ld) {
		aE = bk
		aF = k
		aG = l
		aH = n
		aI = 406
		aJ = aA
		aK = g
		aL = az
		aM = r
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		j = aA
		o = bk
		p = az
		goto t
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		j = aA
		o = bk
		p = az
		goto t
	}
	f8 = r
	f9 = aA
	ga = bk
	gb = az
	goto az
b9:
	lh = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	ca = lh
	goto ca
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gS {
		k = o
		l = p
		n = j
		I = b4
		goto O
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gT
	if gT != 0 {
		k = o
		l = p
		n = j
		I = b4
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = o
	l = p
	n = j
	I = b4
	goto O
cb:
	di = 407
	dj = 0
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if N == 0 {
		gl = 0
		P = gl
		Q = o
		B = ca
		R = p
		S = j
		T = di
		U = gl
		V = g
		W = dj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ca
	li = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lj = m.G31
	if li != lj {
		goto cN
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		ac = j
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gm + 1
	ac = j
aJ:
	O = m.Env.PyNumber_Add(m, N, ac)
	a = m.M
	if O != 0 {
		goto cO
	}
	P = N
	Q = o
	B = ac
	R = p
	S = j
	T = di
	U = 0
	V = g
	W = dj
	goto c
aK:
	gP = gN
	gQ = 407
	gR = gO
	goto cc
cN:
	gn = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if gn != 0 {
		ac = gn
		goto aJ
	}
	gN = N
	gO = 0
	goto aK
cO:
	gp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gp {
		goto aL
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gq
	if gq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto aM
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	lk = m.G5
	if o != lk {
		goto cP
	}
	ll = m.G1
	lm = m.G12
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+56954)
	a = m.M
	lo = m.G5
	dk = 0
	gx = dk
	gy = lo
	gz = 407
	gA = dk
	gB = dk
cQ:
	aE = gx
	aF = gy
	aG = p
	aH = j
	aI = gz
	aJ = O
	aK = g
	aL = gA
	aM = gB
	goto m
aN:
	ls = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(ls)+64))
	if gC == 0 {
		goto cR
	}
	lt = m.G1
	lu = m.Env.Py_EnterRecursiveCall(m, lt+11065)
	a = m.M
	if lu != 0 {
		goto o
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, p, O, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		ae = gD
		goto aO
	}
	lv = m.Env.PyErr_Occurred(m)
	a = m.M
	if lv != 0 {
		goto o
	}
	lw = m.G1
	lx = m.G19
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+43629)
	a = m.M
	goto o
cP:
	lp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lq = m.G11
	if lp != lq {
		goto cS
	}
	gt = m.Env.PyDict_Copy(m, o)
	a = m.M
	if gt != 0 {
		ad = gt
		goto aN
	}
	gv = 0
cT:
	gw = 0
	gx = gw
	gy = o
	gz = 407
	gA = gw
	gB = gv
	goto cQ
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	lr = m.G11
	gu = Fn8476(m, lr, b+164, -2147483647, dl)
	a = m.M
	if gu != 0 {
		ad = gu
		goto aN
	}
	gv = dl
	goto cT
aO:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto aP
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	gH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gH {
		goto aQ
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gI
	if gI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	lz = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[484])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lA)+76))
	if gK == 0 {
		goto cU
	}
	lB = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, c, gJ, ae)
	a = m.M
	gL = lB
cV:
	gM = 0
	if gM <= gL {
		goto cM
	}
	gN = ae
	gO = gM
	goto aK
cR:
	gE = m.Env.PyObject_Call(m, p, O, ad)
	a = m.M
	if gE == 0 {
		goto o
	}
	ae = gE
	goto aO
cU:
	lC = m.Env.PyObject_SetAttr(m, c, gJ, ae)
	a = m.M
	gL = lC
	goto cV
bY:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto aR
	}
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, gW, lH)
	a = m.M
	if lI != 0 {
		goto cW
	}
	C = d
	D = b
	E = e
	F = f
	G = 409
	goto a
aR:
	gX = Fn8485(m, dm)
	a = m.M
	if gX != 0 {
		y = gX
		goto at
	}
	C = d
	D = b
	E = e
	F = f
	G = 409
	goto a
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
bZ:
	lM = m.Env.PyObject_GetAttr(m, c, gY)
	a = m.M
	af = lM
	goto b0
b1:
	lN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lO = m.G21
	if lN == lO {
		goto cX
	}
	ag = 0
	aB = y
	g5 = -2147483647
	g6 = b + 164
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	lP = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[494])))
	if ah == 0 {
		hg = ag
		hh = aB
		hi = af
		goto cZ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = g7 + 1
c0:
	ai = m.Env.PyObject_Vectorcall(m, aB, g6, g5, ah)
	a = m.M
	if ag == 0 {
		goto U
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g8 {
		goto U
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g9
	if g9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	ha = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	hc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hc {
		goto aT
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hd
	if hd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto aU
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aU:
	if ai != 0 {
		goto bP
	}
	dp = 0
	hg = dp
	hh = dp
	hi = dp
cZ:
	dq = hg
	dr = d
	ds = hh
	dt = e
	du = f
	dv = 409
	dw = hi
	goto ar
cX:
	dn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	do = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g1 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g1 + 1
c1:
	g2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g2 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g2 + 1
c2:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g3 {
		goto aV
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g4
	if g4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	ag = do
	aB = dn
	g5 = 2
	g6 = b + 160
	goto cY
bQ:
	lT = m.Env.PyObject_SetAttr(m, c, hj, ai)
	a = m.M
	hl = lT
	goto bR
bS:
	hn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hn {
		goto p
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ho
	if ho != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto p
bM:
	lX = m.Env.PyObject_SetAttr(m, c, hp, a9)
	a = m.M
	hr = lX
	goto bN
bO:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[495])))
	z = Fn8475(m, lZ)
	a = m.M
	if z == 0 {
		C = d
		D = b
		E = e
		F = f
		G = 411
		goto a
	}
	l4 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[487])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if ht == 0 {
		goto c3
	}
	l6 = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	aj = l6
c4:
	if aj != 0 {
		goto c5
	}
	hu = 0
	co = hu
	cp = d
	cq = b
	cr = e
	cs = f
	ct = 411
	cu = z
	cv = hu
	goto an
c3:
	l7 = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	aj = l7
	goto c4
c5:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[496])))
	bn = m.Env.PyNumber_Add(m, aj, l9)
	a = m.M
	if bn == 0 {
		dx = 0
		aE = dx
		aF = d
		aG = e
		aH = f
		aI = 411
		aJ = aj
		aK = dx
		aL = z
		aM = dx
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hv {
		goto aW
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	ma = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mb = m.G21
	if ma == mb {
		goto c6
	}
	dA = 0
	hB = b + 164
	hC = -2147483647
	bo = z
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	i = Fn8476(m, bo, hB, hC, 0)
	a = m.M
	Fn8439(m, dA)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hD {
		goto aX
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hE
	if hE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aX:
	hF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aY:
	if i != 0 {
		goto c8
	}
	C = d
	D = b
	E = e
	F = f
	G = 411
	goto a
c6:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hx {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hx + 1
c9:
	hy = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hy {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hy + 1
da:
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hz {
		goto aZ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hA
	if hA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	dA = dz
	hB = b + 160
	hC = 2
	bo = dy
	goto c7
c8:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mc = m.G31
	if hH == mc {
		goto db
	}
	md = m.G32
	if hH != md {
		goto dc
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hI != 3 {
		bp = hI
		goto a0
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hK {
		dB = hJ
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hK + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = me
dd:
	cc = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hL {
		hM = dB
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hL + 1
	mf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = mf
de:
	dC = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(dC)))
	if hN <= 1073741823 {
		hV = cc
		dF = dC
		hW = hN
		hX = cb
		goto a1
	}
	bq = cc
	br = dC
	bs = cb
a2:
	hY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hY {
		w = bq
		v = br
		A = bs
		goto u
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hZ
	if hZ == 0 {
		h6 = bq
		h7 = br
		h8 = i
		h9 = bs
		goto a3
	}
	w = bq
	v = br
	A = bs
u:
	mt = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[497])))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(mu)+76))
	if ib == 0 {
		goto df
	}
	mv = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, c, ia, A)
	a = m.M
	ic = mv
dg:
	id = 0
	dG = 411
	if id <= ic {
		goto dh
	}
	P = w
	Q = d
	B = v
	R = e
	S = f
	T = dG
	U = id
	V = 0
	W = A
	goto c
V:
	ix = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ix {
		goto a4
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iy
	if iy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	mF = Fn8710(m)
	a = m.M
	if mF != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	mG = m.G1
	mH = m.G22
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, mG+45284, b+64)
	a = m.M
di:
	aV = dH
	aW = d
	aX = b
	aY = e
	aZ = f
	a0 = 411
	a1 = aC
	a2 = 0
	goto e
a3:
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	w = h6
	v = h7
	A = h9
	goto u
dj:
	h0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h0 {
		goto a5
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h1
	if h1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	aC = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aC != 0 {
		goto dk
	}
	h2 = 0
	dH = h2
	dI = mn + 21920
	dJ = h2
	goto V
a6:
	bu = d
	bv = e
	bw = f
	bx = 411
	by = i
	bz = 0
	goto g
dc:
	s = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if s != 0 {
		goto dj
	}
	goto a6
a1:
	*(*int32)(unsafe.Add(a, uint32(dF))) = hW + 1
	bq = hV
	br = dF
	bs = hX
	goto a2
dl:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hS {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hS + 1
dm:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hT + 1
dn:
	dE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741824 <= hU {
		bq = ce
		br = dE
		bs = cd
		goto a2
	}
	hV = ce
	dF = dE
	hW = hU
	hX = cd
	goto a1
a0:
	if bp < 4 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	mg = m.G1
	mh = m.G22
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+104371, b+32)
	a = m.M
	goto a6
db:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hO == 3 {
		goto dl
	}
	bp = hO
	goto a0
do:
	dD = 0
	hP = 411
	if bp < dD {
		bu = d
		bv = e
		bw = f
		bx = hP
		by = i
		bz = dD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	hQ = m.G1
	if bp == 1 {
		goto dp
	}
	hR = 21920
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ + hR
	mk = m.G22
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, hQ+45284, b+48)
	a = m.M
	bu = d
	bv = e
	bw = f
	bx = hP
	by = i
	bz = dD
	goto g
dp:
	hR = 104833
	goto dq
dk:
	mp = m.G1
	aD = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aD == 0 {
		dH = 0
		dI = mp + 104833
		dJ = 1
		goto V
	}
	mq = m.G1
	bt = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bt == 0 {
		dH = aD
		dI = mq + 21920
		dJ = 2
		goto V
	}
	h3 = 0
	mr = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ms = Fn8709(m, mr, 3)
	a = m.M
	if !(h3 <= ms) {
		P = aD
		Q = d
		B = bt
		R = e
		S = f
		T = 411
		U = s
		V = h3
		W = aC
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h4 {
		w = aD
		v = bt
		A = aC
		goto u
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	if h5 != 0 {
		w = aD
		v = bt
		A = aC
		goto u
	}
	h6 = aD
	h7 = bt
	h8 = s
	h9 = aC
	goto a3
df:
	mw = m.Env.PyObject_SetAttr(m, c, ia, A)
	a = m.M
	ic = mw
	goto dg
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto a7
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	mx = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[498])))
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if ii == 0 {
		goto dr
	}
	mz = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, c, ih, w)
	a = m.M
	ij = mz
ds:
	ik = 0
	if ik <= ij {
		goto dt
	}
	il = 0
	P = w
	Q = d
	B = v
	R = e
	S = f
	T = dG
	U = ik
	V = il
	W = il
	goto c
dr:
	mA = m.Env.PyObject_SetAttr(m, c, ih, w)
	a = m.M
	ij = mA
	goto ds
dt:
	im = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < im {
		goto a8
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = in
	if in != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	mB = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[499])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mC)+76))
	if ip == 0 {
		goto du
	}
	mD = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, c, io, v)
	a = m.M
	iq = mD
dv:
	ir = 0
	if ir <= iq {
		goto dw
	}
	ak = d
	al = v
	am = e
	an = f
	ao = dG
	ap = ir
	aq = 0
	goto d
du:
	mE = m.Env.PyObject_SetAttr(m, c, io, v)
	a = m.M
	iq = mE
	goto dv
dw:
	is = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < is {
		goto a9
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = it
	if it != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	iu = m.G5
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < iv {
		a3 = d
		t = b
		a4 = iu
		a5 = e
		a6 = f
		goto ah
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv + 1
	a3 = d
	t = b
	a4 = iw
	a5 = e
	a6 = f
	goto ah
}
func Fn11881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jv, b, cQ, jw, cR, cS, dR, cT, dS, cU, dT, jx, jy, dU, jz, dV int32
	var jA, dW, ci, dX, jB, dY, jC, dZ, cj, jD, cV, jE, ck, d0, cW, cX int32
	var d1, cY, d2, jF, d3, jG, d4, d5, jH, d6, jI, d7, a7, jJ, d8, d9 int32
	var jK, jL, jM, i, A, k, ea, L, eb, ec, jN, cZ, jO, a8, ed, ee int32
	var jP, jQ, jR, ef, N, jS, eg, jT, eh, jU, jV, ad, ei, ej, ek, O int32
	var el, em, en, jW, c0, jX, a9, eo, ep, jY, jZ, j0, eq, P, j1, er int32
	var j2, es, j3, j4, Q, et, eu, ev, j5, j6, c1, c2, ew, ex, ey, ez int32
	var eA, ba, az, eB, eC, eD, eE, eF, eG, eH, eI, e, eJ, j7, c3, j8 int32
	var bb, eK, eL, j9, ka, kb, eM, R, kc, eN, kd, eO, ke, kf, S, eP int32
	var eQ, kg, kh, c4, c5, eR, eS, eT, eU, eV, aA, bc, eW, d, eX, eY int32
	var eZ, e0, e1, ki, c6, kj, bd, e2, e3, kk, kl, km, e4, T, kn, e5 int32
	var ko, e6, kp, kq, B, aB, e7, e8, kr, e9, ks, fa, kt, ku, aC, ae int32
	var kv, kw, c7, c8, fb, fc, fd, fe, aD, be, ff, fg, c, fh, fi, fj int32
	var fk, fl, fm, cl, fn, kx, c9, ky, bf, fo, fp, kz, kA, kB, fq, U int32
	var kC, fr, kD, fs, kE, kF, C, bg, ft, fu, kG, fv, kH, fw, kI, kJ int32
	var aE, fx, fy, fz, fA, fB, aF, kK, kL, da, db, fC, fD, fE, fF, fG int32
	var aG, fH, bh, g, fI, fJ, fK, fL, fM, fN, bi, fO, fP, fQ, kM, kN int32
	var kO, kP, kQ, kR, kS, p, kT, kU, kV, fR, kW, fS, fT, dc, aH, fU int32
	var kX, kY, fV, fW, fX, kZ, dd, fY, k0, k1, cm, fZ, f0, k2, f1, f2 int32
	var de, aI, f3, k3, k4, f4, f5, f6, k5, df, f7, k6, k7, cn, f8, f9 int32
	var ga, f, k8, gb, k9, gc, la, gd, lb, q, ge, lc, dg, ld, bj, gf int32
	var gg, le, lf, lg, gh, V, lh, gi, li, gj, lj, lk, o, dh, gk, gl int32
	var gm, gn, ll, di, lm, bk, gp, gq, ln, lo, lp, gr, W, lq, gs, lr int32
	var gt, ls, lt, y, gu, gv, gw, gx, lu, lv, gy, aJ, gz, dj, gA, gB int32
	var gC, dk, bl, gD, gE, lw, lx, co, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var cp, gN, z, j, gO, ly, dl, lz, bm, gP, gQ, lA, lB, lC, gR, X int32
	var lD, gS, lE, gT, lF, lG, af, gU, gV, dm, cq, gW, gX, gY, gZ, lH int32
	var dn, lI, bn, g0, g1, lJ, lK, lL, g2, Y, lM, g3, lN, g4, lO, lP int32
	var ag, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, lQ, lR, lS, hg int32
	var lT, hh, hi, hj, hk, hl, lU, lV, lW, lX, lY, lZ, l4, cr, hm, hn int32
	var do, ho, hp, hq, hr, hs, l5, l6, cs, ht, hu, l, hv, l7, l8, dp int32
	var dq, hw, hx, hy, hz, aK, hA, bo, hB, h, hC, hD, hE, hF, l9, hG int32
	var ma, hH, mb, mc, n, md, me, hI, hJ, hK, hL, hM, mf, mg, mh, mi int32
	var dr, mj, ds, ct, hN, aa, mk, ml, ah, hO, hP, mm, hQ, mn, hR, mo int32
	var mp, hS, hT, hU, hV, mq, hW, hX, hY, hZ, h0, mr, h1, ms, mt, h2 int32
	var mu, h3, mv, h4, mw, mx, ai, my, mz, aj, h5, h6, mA, h7, mB, h8 int32
	var mC, mD, h9, ia, ib, mE, ic, mF, id, mG, mH, ab, mI, ie, mJ, ig int32
	var mK, mL, ih, ii, ij, ik, il, im, in, io, ip, iq, dt, du, ir, dv int32
	var dw, dx, dy, is, it, dz, dA, dB, iu, iv, iw, ix, cu, dC, iy, iz int32
	var dD, r, s, t, u, v, w, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, ak, bp, aL, bq, br, bs, bt, bu, bv, bw, bx, by, bz, iK, iL int32
	var bA, al, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, iM, iN int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, iO, iP, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var iQ, iR, bY, bZ, am, b0, b1, b2, b3, b4, b5, b6, iS, iT, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, iU, iV, D, E, F, G, Z, H int32
	var I, J, K, iW, dQ, b7, b8, b9, ca, cb, cc, cd, ce, cf, iX, iY int32
	var an, ao, ap, aq, ar, as, at, au, iZ, i0, i1, i2, i3, i4, i5, i6 int32
	var av, aw, i7, ac, ax, x, ay, i8, i9, ja, jb, cH, jc, jd, cI, je int32
	var jf, cJ, jg, jh, cK, ji, jj, jk, cL, mM, mN, mO, cM, jl, jm, cN int32
	var jn, jo, cO, jp, jq, cP, jr, js, jt, cg, ch int32
	var ju, mP, mQ int64
	_, _, _, _, _ = jJ, jM, kQ, lY, mO
	jv = m.G0
	b = jv - 144
	m.G0 = b
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ju
	cQ = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jw
	mP = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mQ
	if l3 == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR < 0 {
		goto l
	}
	if cR == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 21920
	jJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	d8 = a7 + 5130
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	if l2 < 2 {
		goto bk
	}
	d9 = 3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	jK = m.G12
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, a7+104287, b)
	a = m.M
f:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cN == 0 {
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jn {
		goto m
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jo
	if jo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cO == 0 {
		goto n
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jp {
		goto n
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jq
	if jq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
n:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cP == 0 {
		goto o
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jr {
		goto o
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = js
	if js != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
o:
	jt = m.G1
	Fn11626(m, jt+60222, 623, jt+2932)
	a = m.M
	cg = 0
	ch = b
g:
	m.G0 = ch + 144
	return cg
l:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cM == 0 {
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jl {
		goto f
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jm
	if jm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL + 21920
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, cL+104287, b+64)
	a = m.M
	goto l
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ea + 1
bm:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
bn:
	ec = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[503])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[504])))
	jO = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cZ, jO)
	a = m.M
	if a8 == 0 {
		goto bo
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		N = a8
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ed + 1
	N = a8
U:
	jS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[505])))
	jT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eh == 0 {
		goto bp
	}
	jU = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, N, eg)
	a = m.M
	ad = jU
bq:
	if ad != 0 {
		goto br
	}
	iG = N
	iH = 0
	iI = k
	iJ = 634
bs:
	ak = 0
	bp = ak
	aL = iG
	bq = i
	br = iH
	bs = iI
	bt = iJ
	bu = ak
	bv = ak
	bw = ak
	bx = ak
	by = ak
	bz = ak
p:
	iK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iK {
		goto V
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iL
	if iL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	bA = 0
	if bp == bA {
		dE = bq
		dF = bA
		dG = br
		dH = bA
		dI = bs
		dJ = bt
		dK = bu
		dL = bv
		dM = bw
		dN = bx
		dO = by
		dP = bz
		goto bt
	}
	al = bp
	bB = bA
	bC = bq
	bD = bA
	bE = br
	bF = bs
	bG = bt
	bH = bu
	bI = bv
	bJ = bw
	bK = bx
	bL = by
	bM = bz
i:
	iM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iM {
		goto W
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iN
	if iN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	dE = bC
	dF = bD
	dG = bE
	dH = bB
	dI = bF
	dJ = bG
	dK = bH
	dL = bI
	dM = bJ
	dN = bK
	dO = bL
	dP = bM
bt:
	if dL == 0 {
		bN = dE
		bO = dF
		bP = dG
		bQ = dH
		bR = dI
		bS = dJ
		bT = dK
		bU = dM
		bV = dN
		bW = dO
		bX = dP
		goto q
	}
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	cF = dO
	cG = dP
bu:
	iO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iO {
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cD
		bV = cE
		bW = cF
		bX = cG
		goto q
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iP
	if iP != 0 {
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cD
		bV = cE
		bW = cF
		bX = cG
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bN = cv
	bO = cw
	bP = cx
	bQ = cy
	bR = cz
	bS = cA
	bT = cB
	bU = cD
	bV = cE
	bW = cF
	bX = cG
q:
	if bT == 0 {
		bY = bN
		bZ = bO
		am = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bU
		b4 = bV
		b5 = bW
		b6 = bX
		goto r
	}
	aM = bN
	aN = bO
	aO = bP
	aP = bQ
	aQ = bR
	aR = bS
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	aW = bX
s:
	iQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iQ {
		bY = aM
		bZ = aN
		am = aO
		b0 = aP
		b1 = aQ
		b2 = aR
		b3 = aT
		b4 = aU
		b5 = aV
		b6 = aW
		goto r
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iR
	if iR != 0 {
		bY = aM
		bZ = aN
		am = aO
		b0 = aP
		b1 = aQ
		b2 = aR
		b3 = aT
		b4 = aU
		b5 = aV
		b6 = aW
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bY = aM
	bZ = aN
	am = aO
	b0 = aP
	b1 = aQ
	b2 = aR
	b3 = aT
	b4 = aU
	b5 = aV
	b6 = aW
r:
	if am == 0 {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iS {
		goto t
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iT
	if iT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if bZ == 0 {
		D = bY
		E = b
		F = b0
		G = b1
		Z = b2
		H = b3
		I = b4
		J = b5
		K = b6
		goto b
	}
	aX = bY
	aY = b
	aZ = bZ
	a0 = b0
	a1 = b1
	a2 = b2
	a3 = b3
	a4 = b4
	a5 = b5
	a6 = b6
u:
	iU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iU {
		D = aX
		E = aY
		F = a0
		G = a1
		Z = a2
		H = a3
		I = a4
		J = a5
		K = a6
		goto b
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iV
	if iV != 0 {
		D = aX
		E = aY
		F = a0
		G = a1
		Z = a2
		H = a3
		I = a4
		J = a5
		K = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	D = aX
	E = aY
	F = a0
	G = a1
	Z = a2
	H = a3
	I = a4
	J = a5
	K = a6
b:
	iW = m.G1
	Fn11626(m, iW+60222, Z, iW+2932)
	a = m.M
	dQ = 0
	if K == dQ {
		an = dQ
		ao = D
		ap = E
		aq = F
		ar = G
		as = H
		at = I
		au = J
		goto v
	}
	b7 = dQ
	b8 = D
	b9 = E
	ca = F
	cb = G
	cc = H
	cd = I
	ce = J
	cf = K
X:
	iX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iX {
		an = b7
		ao = b8
		ap = b9
		aq = ca
		ar = cb
		as = cc
		at = cd
		au = ce
		goto v
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iY
	if iY != 0 {
		an = b7
		ao = b8
		ap = b9
		aq = ca
		ar = cb
		as = cc
		at = cd
		au = ce
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	an = b7
	ao = b8
	ap = b9
	aq = ca
	ar = cb
	as = cc
	at = cd
	au = ce
v:
	if au == 0 {
		goto w
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iZ {
		goto w
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i0
	if i0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i1 {
		goto x
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i2
	if i2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if as == 0 {
		goto y
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i3 {
		goto y
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i4
	if i4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	if aq == 0 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i5 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i6
	if i6 != 0 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = an
	ax = ao
	x = ap
	ay = ar
j:
	i8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i8 {
		goto Y
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i9
	if i9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	ja = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ja {
		goto Z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jb
	if jb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if cH == 0 {
		goto z
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jc {
		goto z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jd
	if jd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+132))
	if cI == 0 {
		goto A
	}
	je = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < je {
		goto A
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jf
	if jf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
A:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+136))
	if cJ == 0 {
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jg {
		goto B
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jh
	if jh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(x)+140))
	if cK == 0 {
		cg = ac
		ch = x
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ji {
		cg = ac
		ch = x
		goto g
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jj
	if jj != 0 {
		cg = ac
		ch = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	cg = ac
	ch = x
	goto g
P:
	switch l2 + -2 {
	case 0:
		cW = 0
		goto aa
	case 1:
		goto bv
	default:
		goto bh
	}
Q:
	jx = m.G1
	jy = Fn11780(m, l3, l1+l2<<2, b+96, b+128, l2, cR, jx+60238)
	a = m.M
	if jy < 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dU != 0 {
		ci = dU
		goto bw
	}
	jz = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < dV {
		goto bx
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = dV + 1
bx:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	ci = dW
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dX != 0 {
		cj = dX
		goto by
	}
	jB = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dY {
		goto bz
	}
	jC = m.G9
	*(*int32)(unsafe.Add(a, uint32(jC))) = dY + 1
bz:
	dZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	cj = dZ
by:
	if 1 < uint32(l2) {
		i = ci
		A = cj
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if jD == 0 {
		jk = l2
		goto T
	}
	cV = l2 + 1
	if cV == 2 {
		i = ci
		A = cj
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b+128+cV<<2)))
	if jE == 0 {
		jk = cV
		goto T
	}
	i = ci
	A = cj
	goto h
R:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < dT {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = dT + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	goto Q
S:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	goto R
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < dR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = dR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cS
	goto S
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = d1 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < d2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = d2 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	if cW != 0 {
		d5 = cW
		goto bF
	}
	jF = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < d3 {
		goto bG
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = d3 + 1
bG:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	d5 = d4
bF:
	jH = m.G9
	d6 = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < d6 {
		goto bH
	}
	jI = m.G9
	*(*int32)(unsafe.Add(a, uint32(jI))) = d6 + 1
bH:
	d7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	i = d5
	A = d7
	goto h
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	cW = ck
	goto aa
bi:
	d8 = a7 + 5883
	goto bj
bk:
	d9 = 2
	goto bl
c:
	i7 = m.G1
	Fn11626(m, i7+60222, av, i7+2932)
	a = m.M
	ac = 0
	ax = i
	x = b
	ay = aw
	goto j
ab:
	av = 634
	aw = k
	goto c
bo:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bJ
	}
	jP = m.G16
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, ee, jQ)
	a = m.M
	if jR == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ef = Fn11645(m, cZ)
	a = m.M
	if ef == 0 {
		goto ab
	}
	N = ef
	goto U
bp:
	jV = m.Env.PyObject_GetAttr(m, N, eg)
	a = m.M
	ad = jV
	goto bq
br:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	ek = m.Env.PyObject_IsInstance(m, k, ad)
	a = m.M
	if ek == -1 {
		O = 0
		al = ad
		bB = O
		bC = i
		bD = O
		bE = O
		bF = k
		bG = 634
		bH = O
		bI = O
		bJ = O
		bK = O
		bL = O
		bM = O
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < el {
		goto ad
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = em
	if em != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if ek == 0 {
		e = k
		goto ae
	}
	en = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[503])))
	c0 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[504])))
	jX = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, jW, c0, jX)
	a = m.M
	if a9 == 0 {
		goto bK
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		P = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo + 1
	P = a9
af:
	j1 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[506])))
	j2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	es = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if es == 0 {
		goto bL
	}
	j3 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, P, er)
	a = m.M
	Q = j3
bM:
	if Q != 0 {
		goto bN
	}
	et = 0
	fx = k
	fy = 635
	fz = P
	fA = et
	fB = et
bO:
	aF = 0
	cv = i
	cw = aF
	cx = aF
	cy = aF
	cz = fx
	cA = fy
	cB = aF
	cC = fz
	cD = aF
	cE = aF
	cF = fA
	cG = fB
	goto bu
ag:
	b7 = 0
	b8 = iB
	b9 = b
	ca = iC
	cb = e
	cc = iD
	cd = iE
	ce = iF
	cf = d
	goto X
a:
	iA = m.G1
	Fn11626(m, iA+60222, r, iA+2932)
	a = m.M
	iB = s
	iC = t
	iD = u
	iE = v
	iF = w
	goto ag
ah:
	dD = 0
	r = 637
	s = i
	t = iz
	u = dD
	v = dD
	w = dD
	goto a
ai:
	iz = 0
	goto ah
C:
	iy = 0
	r = 638
	s = i
	t = dC
	u = iy
	v = iy
	w = c
	goto a
bP:
	kK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kL = m.G21
	if kK == kL {
		goto bQ
	}
	fG = b + 100
	aG = 0
	fH = -2147483647
	bh = C
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	g = Fn11635(m, bh, fG, fH)
	a = m.M
	if aG == 0 {
		goto D
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto D
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ
	if fJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
D:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aj
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aj:
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fM {
		goto ak
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fN
	if fN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ak:
	bi = 0
	if g == bi {
		dC = bi
		goto C
	}
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+56))
	if fP == 0 {
		goto bS
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if fQ != 0 {
		goto bT
	}
bS:
	kM = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kM
	kN = m.G1
	kO = m.G12
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, kN+61493, b+32)
	a = m.M
bU:
	r = 639
	s = i
	t = bi
	u = 0
	v = g
	w = c
	goto a
ae:
	eJ = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[503])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[504])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, j7, c3, j8)
	a = m.M
	if bb == 0 {
		goto bV
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eK {
		R = bb
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eK + 1
	R = bb
al:
	kc = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[507])))
	kd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if eO == 0 {
		goto bW
	}
	ke = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, R, eN)
	a = m.M
	S = ke
bX:
	if S != 0 {
		goto bY
	}
	iG = R
	iH = 0
	iI = e
	iJ = 636
	goto bs
bK:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto am
	}
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, ep, jZ)
	a = m.M
	if j0 != 0 {
		goto bZ
	}
	av = 635
	aw = k
	goto c
am:
	eq = Fn11645(m, c0)
	a = m.M
	if eq != 0 {
		P = eq
		goto af
	}
	av = 635
	aw = k
	goto c
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bL:
	j4 = m.Env.PyObject_GetAttr(m, P, er)
	a = m.M
	Q = j4
	goto bM
bN:
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto an
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j6 = m.G21
	if j5 == j6 {
		goto b0
	}
	eA = b + 100
	ba = Q
	az = 0
	eB = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eC = Fn11635(m, ba, eA, eB)
	a = m.M
	if az == 0 {
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if eC != 0 {
		goto b2
	}
	av = 635
	aw = k
	goto c
b0:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ew {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ew + 1
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ex + 1
b4:
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	eA = b + 96
	ba = c1
	az = c2
	eB = 2
	goto b1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	e = eC
	goto ae
bV:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ar
	}
	j9 = m.G16
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, eL, ka)
	a = m.M
	if kb != 0 {
		goto b5
	}
	av = 636
	aw = e
	goto c
ar:
	eM = Fn11645(m, c3)
	a = m.M
	if eM != 0 {
		R = eM
		goto al
	}
	av = 636
	aw = e
	goto c
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bW:
	kf = m.Env.PyObject_GetAttr(m, R, eN)
	a = m.M
	S = kf
	goto bX
bY:
	eP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	kg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kh = m.G21
	if kg == kh {
		goto b6
	}
	eV = b + 100
	aA = 0
	bc = S
	eW = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	d = Fn11635(m, bc, eV, eW)
	a = m.M
	if aA == 0 {
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eX {
		goto F
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eY
	if eY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	if d != 0 {
		goto b8
	}
	av = 636
	aw = e
	goto c
b6:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eR {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eR + 1
b9:
	eS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eS {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eS + 1
ca:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto au
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	eV = b + 96
	aA = c5
	bc = c4
	eW = 2
	goto b7
b8:
	e1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[503])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[507])))
	kj = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, ki, c6, kj)
	a = m.M
	if bd == 0 {
		goto cb
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e2 {
		T = bd
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = e2 + 1
	T = bd
av:
	kn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[508])))
	ko = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if e6 == 0 {
		goto cc
	}
	kp = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, T, e5)
	a = m.M
	B = kp
cd:
	if B != 0 {
		goto ce
	}
	aB = 0
	aM = i
	aN = aB
	aO = aB
	aP = aB
	aQ = e
	aR = 637
	aS = T
	aT = aB
	aU = aB
	aV = aB
	aW = d
	goto s
cb:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cf
	}
	kk = m.G16
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e3, kl)
	a = m.M
	if km == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	e4 = Fn11645(m, c6)
	a = m.M
	if e4 == 0 {
		goto ai
	}
	T = e4
	goto av
cc:
	kq = m.Env.PyObject_GetAttr(m, T, e5)
	a = m.M
	B = kq
	goto cd
ce:
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	kr = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[509])))
	ks = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fa == 0 {
		goto cg
	}
	kt = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, d, e9)
	a = m.M
	aC = kt
ch:
	if aC != 0 {
		goto ci
	}
	ae = 0
	bp = ae
	aL = B
	bq = i
	br = ae
	bs = e
	bt = 637
	bu = ae
	bv = ae
	bw = ae
	bx = ae
	by = ae
	bz = d
	goto p
cg:
	ku = m.Env.PyObject_GetAttr(m, d, e9)
	a = m.M
	aC = ku
	goto ch
ci:
	kv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kw = m.G21
	if kv == kw {
		goto cj
	}
	aD = 0
	be = B
	ff = b + 100
	fg = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	c = Fn11635(m, be, ff, fg)
	a = m.M
	if aD == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	fj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fj {
		goto ax
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	fl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fl {
		goto ay
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	cl = 0
	if c == cl {
		iz = cl
		goto ah
	}
	fn = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[503])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[510])))
	ky = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kx, c9, ky)
	a = m.M
	if bf == 0 {
		goto cl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		U = bf
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fo + 1
	U = bf
az:
	kC = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[511])))
	kD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fs == 0 {
		goto cm
	}
	kE = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, U, fr)
	a = m.M
	C = kE
cn:
	if C != 0 {
		goto co
	}
	bg = 0
	aM = i
	aN = bg
	aO = bg
	aP = bg
	aQ = e
	aR = 638
	aS = U
	aT = bg
	aU = bg
	aV = c
	aW = d
	goto s
cj:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fb + 1
cp:
	fc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fc {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fc + 1
cq:
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fd {
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	if fe != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	aD = c8
	be = c7
	ff = b + 96
	fg = 2
	goto ck
cl:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cr
	}
	kz = m.G16
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fp, kA)
	a = m.M
	if kB == 0 {
		dC = cl
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fq = Fn11645(m, c9)
	a = m.M
	if fq == 0 {
		dC = cl
		goto C
	}
	U = fq
	goto az
cm:
	kF = m.Env.PyObject_GetAttr(m, U, fr)
	a = m.M
	C = kF
	goto cn
co:
	ft = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	kG = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[512])))
	kH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if fw == 0 {
		goto cs
	}
	kI = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	aE = kI
ct:
	if aE != 0 {
		goto bP
	}
	fx = e
	fy = 638
	fz = C
	fA = c
	fB = d
	goto bO
cs:
	kJ = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	aE = kJ
	goto ct
bQ:
	da = *(*int32)(unsafe.Add(a, uint32(C)+8))
	db = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fC + 1
cu:
	fD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fD + 1
cv:
	fE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fE {
		goto aC
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	if fF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	fG = b + 96
	aG = db
	fH = 2
	bh = da
	goto bR
cw:
	kT = m.G5
	kU = m.G10
	kV = m.G9
	fR = base.B2i32(A == kV) | (base.B2i32(A == kU) | base.B2i32(A == kT))
	if fR != 1 {
		goto cx
	}
	kW = m.G9
	fT = base.B2i32(A == kW)
cy:
	if fT != 0 {
		goto aD
	}
	dc = 0
	aH = Fn11817(m, p, dc, dc)
	a = m.M
	if aH == dc {
		goto aE
	}
	fU = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[513])))
	fV = Fn11833(m, aH, kY)
	a = m.M
	if fU <= fV {
		goto cz
	}
	iv = aH
	iw = fU
	ix = 640
cA:
	cu = 0
	al = iv
	bB = cu
	bC = i
	bD = iw
	bE = cu
	bF = e
	bG = ix
	bH = cu
	bI = cu
	bJ = p
	bK = g
	bL = c
	bM = d
	goto i
bT:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[514])))
	p = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, g, kS)
	a = m.M
	if p != 0 {
		goto cw
	}
	goto bU
aF:
	r = iu
	s = i
	t = 0
	u = p
	v = g
	w = c
	goto a
aG:
	iu = 642
	goto aF
d:
	k8 = m.G5
	if i != k8 {
		q = i
		goto H
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gb + 1
cB:
	k9 = m.G5
	gc = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < gc {
		q = e
		goto H
	}
	la = m.G5
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = gd
	if gd != 0 {
		q = e
		goto H
	}
	lb = m.G5
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
	q = e
H:
	ge = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[503])))
	dg = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[504])))
	ld = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lc, dg, ld)
	a = m.M
	if bj == 0 {
		goto cC
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gf {
		V = bj
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf + 1
	V = bj
aH:
	lh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[515])))
	li = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gj == 0 {
		goto cD
	}
	lj = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, V, gi)
	a = m.M
	o = lj
cE:
	if o != 0 {
		goto cF
	}
	dh = 0
	aM = q
	aN = dh
	aO = dh
	aP = dh
	aQ = e
	aR = 647
	aS = V
	aT = f
	aU = g
	aV = c
	aW = d
	goto s
aI:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = ga
	goto d
aD:
	if fR == 0 {
		goto cG
	}
	k2 = m.G9
	f2 = base.B2i32(A == k2)
cH:
	if f2 == 0 {
		goto cI
	}
	f = p
	goto d
cz:
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if fV == 0 {
		goto aD
	}
	kZ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[516])))
	fY = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fY {
		cm = dd
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fY + 1
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[516])))
	cm = k1
cJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		f = cm
		goto d
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 == 0 {
		ga = cm
		goto aI
	}
	f = cm
	goto d
aE:
	iu = 640
	goto aF
cx:
	fS = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fS < 0 {
		goto aE
	}
	fT = fS
	goto cy
cG:
	f1 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if f1 < 0 {
		goto aG
	}
	f2 = f1
	goto cH
cI:
	de = 0
	aI = Fn11817(m, p, de, de)
	a = m.M
	if aI == de {
		goto aG
	}
	f3 = 0
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[517])))
	f4 = Fn11826(m, aI, k4)
	a = m.M
	if !(f3 <= f4) {
		iv = aI
		iw = f3
		ix = 642
		goto cA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto aK
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f6
	if f6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aK:
	if f4 == 0 {
		f = p
		goto d
	}
	k5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[518])))
	f7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < f7 {
		cn = df
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = f7 + 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[518])))
	cn = k7
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		f = cn
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f9
	if f9 != 0 {
		f = cn
		goto d
	}
	ga = cn
	goto aI
cC:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto aL
	}
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, gg, lf)
	a = m.M
	if lg != 0 {
		goto cL
	}
	r = 647
	s = q
	t = bi
	u = f
	v = g
	w = c
	goto a
aL:
	gh = Fn11645(m, dg)
	a = m.M
	if gh != 0 {
		V = gh
		goto aH
	}
	r = 647
	s = q
	t = bi
	u = f
	v = g
	w = c
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cD:
	lk = m.Env.PyObject_GetAttr(m, V, gi)
	a = m.M
	o = lk
	goto cE
cF:
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gk {
		goto aM
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	if gl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aM:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gm {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gm + 1
cM:
	gn = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[503])))
	di = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[504])))
	lm = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, ll, di, lm)
	a = m.M
	if bk == 0 {
		goto cN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gp {
		W = bk
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp + 1
	W = bk
aN:
	lq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[515])))
	lr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if gt == 0 {
		goto cO
	}
	ls = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, W, gs)
	a = m.M
	y = ls
cP:
	gu = 647
	if y == 0 {
		is = W
		goto aO
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto aP
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	gx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gx + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	gy = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, lv, b+96, int32(-2147483646), gy)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gz {
		goto I
	}
	dj = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		gB = dj
		goto cR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto I
	}
	gB = gA
cR:
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if aJ == 0 {
		is = gy
		goto aO
	}
	dk = 0
	bl = Fn11817(m, aJ, 1, dk)
	a = m.M
	if bl == dk {
		dz = dk
		dA = gu
		dB = aJ
		goto J
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gD {
		goto aQ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gE
	if gE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	co = m.Env.PyObject_VectorcallMethod(m, lx, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gF {
		goto aR
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gG
	if gG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	gH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gH {
		goto aS
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gI
	if gI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aS:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto aT
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if co != 0 {
		goto cS
	}
	r = 647
	s = q
	t = 0
	u = f
	v = g
	w = c
	goto a
J:
	bp = 0
	aL = o
	bq = q
	br = dz
	bs = e
	bt = dA
	bu = dB
	bv = o
	bw = f
	bx = g
	by = c
	bz = d
	goto p
aU:
	it = 0
	dz = it
	dA = 647
	dB = it
	goto J
cN:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cT
	}
	ln = m.G16
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, gq, lo)
	a = m.M
	if lp == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gr = Fn11645(m, di)
	a = m.M
	if gr == 0 {
		goto aU
	}
	W = gr
	goto aN
cO:
	lt = m.Env.PyObject_GetAttr(m, W, gs)
	a = m.M
	y = lt
	goto cP
aO:
	dz = is
	dA = gu
	dB = 0
	goto J
cS:
	gL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	cp = 0
	gN = Fn11817(m, co, cp, cp)
	a = m.M
	if gN == cp {
		goto cU
	}
	z = gN
	j = co
cV:
	gO = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[503])))
	dl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[504])))
	lz = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dl, lz)
	a = m.M
	if bm == 0 {
		goto cW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		X = bm
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gP + 1
	X = bm
aW:
	lD = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[521])))
	lE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if gT == 0 {
		goto cX
	}
	lF = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, X, gS)
	a = m.M
	af = lF
cY:
	if af != 0 {
		goto cZ
	}
	g9 = X
	ha = 0
c0:
	hb = 0
	bp = z
	aL = g9
	bq = j
	br = ha
	bs = e
	bt = 648
	bu = hb
	bv = hb
	bw = f
	bx = g
	by = c
	bz = d
	goto p
K:
	dy = 0
	al = z
	bB = dy
	bC = j
	bD = dv
	bE = dw
	bF = e
	bG = dx
	bH = dy
	bI = dy
	bJ = f
	bK = g
	bL = c
	bM = d
	goto i
L:
	ir = 0
	dv = ir
	dw = ir
	dx = du
	goto K
aX:
	du = 648
	goto L
aY:
	if hs != 0 {
		goto c1
	}
	l = j
M:
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hv + 1
c2:
	l7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l8 = m.G21
	if l7 == l8 {
		goto c3
	}
	aK = 0
	hA = -2147483646
	bo = L
	hB = b + 100
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	h = Fn11635(m, bo, hB, hA)
	a = m.M
	if aK == 0 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hD
	if hD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	hE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hE {
		goto aZ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hF
	if hF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aZ:
	if h != 0 {
		goto c5
	}
	D = l
	E = b
	F = 0
	G = e
	Z = 652
	H = f
	I = g
	J = c
	K = d
	goto b
cU:
	hr = m.G1
	Fn11626(m, hr+60222, 648, hr+2932)
	a = m.M
	iB = co
	iC = cp
	iD = f
	iE = g
	iF = c
	goto ag
c6:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hp <= hq {
		hs = hq
		goto aY
	}
	D = j
	E = b
	F = hp
	G = e
	Z = 650
	H = f
	I = g
	J = c
	K = d
	goto b
c7:
	D = cr
	E = b
	F = do
	G = e
	Z = 648
	H = f
	I = g
	J = c
	K = d
	goto b
cW:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto c8
	}
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, gQ, lB)
	a = m.M
	if lC == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gR = Fn11645(m, dl)
	a = m.M
	if gR == 0 {
		goto aX
	}
	X = gR
	goto aW
cX:
	lG = m.Env.PyObject_GetAttr(m, X, gS)
	a = m.M
	af = lG
	goto cY
k:
	hj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+56))
	if hk == 0 {
		goto c9
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl != 0 {
		goto da
	}
c9:
	lU = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lU
	lV = m.G1
	lW = m.G12
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, lV+61493, b+48)
	a = m.M
db:
	D = j
	E = b
	F = 0
	G = e
	Z = 649
	H = f
	I = g
	J = c
	K = d
	goto b
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto k
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hi
	if hi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
dd:
	hc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	he = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < he {
		goto a1
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hf
	if hf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	if g8 != 0 {
		goto k
	}
	lQ = m.G5
	lR = m.G10
	lS = m.G9
	hg = base.B2i32(c == lS) | (base.B2i32(c == lR) | base.B2i32(c == lQ))
	if hg != 1 {
		goto c6
	}
	lT = m.G9
	hs = base.B2i32(c == lT)
	goto aY
cZ:
	gU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gU {
		goto a2
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gV
	if gV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	dm = 0
	cq = 648
	gW = Fn11801(m, z, af)
	a = m.M
	if gW < dm {
		dv = af
		dw = dm
		dx = cq
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	if gW != 0 {
		goto dc
	}
	gZ = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[503])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[504])))
	lI = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lH, dn, lI)
	a = m.M
	if bn == 0 {
		goto de
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g0 {
		Y = bn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0 + 1
	Y = bn
a4:
	lM = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[522])))
	lN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if g4 == 0 {
		goto df
	}
	lO = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, Y, g3)
	a = m.M
	ag = lO
dg:
	if ag == 0 {
		dv = Y
		dw = dm
		dx = cq
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g5 {
		goto a5
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g6
	if g6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	g7 = 0
	g8 = Fn11801(m, z, ag)
	a = m.M
	if g7 <= g8 {
		goto dd
	}
	g9 = ag
	ha = g7
	goto c0
de:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dh
	}
	lJ = m.G16
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, g1, lK)
	a = m.M
	if lL == 0 {
		du = cq
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	g2 = Fn11645(m, dn)
	a = m.M
	if g2 == 0 {
		du = cq
		goto L
	}
	Y = g2
	goto a4
df:
	lP = m.Env.PyObject_GetAttr(m, Y, g3)
	a = m.M
	ag = lP
	goto dg
di:
	hm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hm {
		goto a6
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hn
	if hn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a6:
	do = 0
	ho = Fn11817(m, cr, do, do)
	a = m.M
	if ho != 0 {
		z = ho
		j = cr
		goto cV
	}
	goto c7
da:
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[523])))
	cr = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, j, l4)
	a = m.M
	if cr != 0 {
		goto di
	}
	goto db
c1:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[524])))
	cs = m.Env.PyNumber_InPlaceAdd(m, j, l6)
	a = m.M
	if cs == 0 {
		D = j
		E = b
		F = 0
		G = e
		Z = 651
		H = f
		I = g
		J = c
		K = d
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ht {
		l = cs
		goto M
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hu
	if hu != 0 {
		l = cs
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = cs
	goto M
c3:
	dp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hw {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = hw + 1
dj:
	hx = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hx {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hx + 1
dk:
	hy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hy {
		goto a7
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hz
	if hz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a7:
	aK = dq
	hA = 3
	bo = dp
	hB = b + 96
	goto c4
c5:
	l9 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[509])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if hH == 0 {
		goto dl
	}
	mb = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	n = mb
dm:
	if n != 0 {
		goto dn
	}
	r = 653
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dl:
	mc = m.Env.PyObject_GetAttr(m, d, hG)
	a = m.M
	n = mc
	goto dm
dn:
	md = *(*int32)(unsafe.Add(a, uint32(n)+4))
	me = m.G28
	if md != me {
		goto do
	}
	hI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hI&1 == 0 {
		goto dp
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if hJ <= 1073741823 {
		goto dq
	}
	aa = n
O:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[525])))
	ah = Fn11868(m, aa, ml, 16)
	a = m.M
	if ah != 0 {
		goto dr
	}
	aX = l
	aY = b
	aZ = aa
	a0 = h
	a1 = e
	a2 = 653
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
a8:
	dt = 0
	al = io
	bB = h
	bC = l
	bD = ip
	bE = dt
	bF = e
	bG = iq
	bH = dt
	bI = dt
	bJ = f
	bK = g
	bL = c
	bM = d
	goto i
a9:
	io = im
	ip = 0
	iq = in
	goto a8
ba:
	if 1073741823 < ds {
		aa = ct
		goto O
	}
	hN = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		aa = ct
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aa = ct
	goto O
bb:
	if dr != 0 {
		goto ds
	}
	im = n
	in = 653
	goto a9
do:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[526])))
	mi = m.Env.PyNumber_And(m, n, mh)
	a = m.M
	dr = mi
	goto bb
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hI&2 == 0 {
		hM = hL
		goto dt
	}
	hM = 1073741824 - hL
dt:
	mf = m.Env.PyLong_FromLong(m, hM&65535)
	a = m.M
	dr = mf
	goto bb
dq:
	hK = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	ds = hK
	ct = n
	goto ba
ds:
	mj = *(*int32)(unsafe.Add(a, uint32(n)))
	ds = mj
	ct = dr
	goto ba
dr:
	hO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hO {
		goto bc
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hP
	if hP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	mm = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[527])))
	mn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if hR == 0 {
		goto du
	}
	mo = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, h, hQ, ah)
	a = m.M
	hS = mo
dv:
	hT = 0
	if hT <= hS {
		goto dw
	}
	io = ah
	ip = hT
	iq = 653
	goto a8
du:
	mp = m.Env.PyObject_SetAttr(m, h, hQ, ah)
	a = m.M
	hS = mp
	goto dv
dw:
	hU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	if hg == 0 {
		goto dx
	}
	mq = m.G9
	hX = base.B2i32(c == mq)
dy:
	if hX == 0 {
		goto dz
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[528])))
	h0 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[529])))
	mr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(mr)+76))
	if h1 == 0 {
		goto dA
	}
	ms = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, h, h0, hZ)
	a = m.M
	h2 = ms
dB:
	if 0 <= h2 {
		goto dC
	}
	r = 655
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dx:
	hW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= hW {
		hX = hW
		goto dy
	}
	r = 654
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
e:
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < il {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = il + 1
dD:
	b7 = h
	b8 = l
	b9 = b
	ca = h
	cb = e
	cc = f
	cd = g
	ce = c
	cf = d
	goto X
be:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	goto e
dz:
	mE = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[530])))
	mF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if id == 0 {
		goto dE
	}
	mG = m.T0[id].(func(*base.Module, int32, int32) int32)(m, d, ic)
	a = m.M
	ab = mG
dF:
	if ab != 0 {
		goto dG
	}
	r = 658
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dA:
	mt = m.Env.PyObject_SetAttr(m, h, h0, hZ)
	a = m.M
	h2 = mt
	goto dB
dC:
	mu = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[527])))
	mv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if h4 == 0 {
		goto dH
	}
	mw = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, h, h3)
	a = m.M
	ai = mw
dI:
	if ai != 0 {
		goto dJ
	}
	r = 656
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dH:
	mx = m.Env.PyObject_GetAttr(m, h, h3)
	a = m.M
	ai = mx
	goto dI
dJ:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[525])))
	aj = Fn11882(m, ai, mz, 16, 1)
	a = m.M
	if aj == 0 {
		im = ai
		in = 656
		goto a9
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h5 {
		goto bf
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h6
	if h6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	mA = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[527])))
	mB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(mB)+76))
	if h8 == 0 {
		goto dK
	}
	mC = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, h, h7, aj)
	a = m.M
	h9 = mC
dL:
	if 0 <= h9 {
		goto dM
	}
	aX = l
	aY = b
	aZ = aj
	a0 = h
	a1 = e
	a2 = 656
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
dK:
	mD = m.Env.PyObject_SetAttr(m, h, h7, aj)
	a = m.M
	h9 = mD
	goto dL
dM:
	ia = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ia {
		goto e
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ib
	if ib == 0 {
		ik = aj
		goto be
	}
	goto e
dE:
	mH = m.Env.PyObject_GetAttr(m, d, ic)
	a = m.M
	ab = mH
	goto dF
dG:
	mI = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[529])))
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(mJ)+76))
	if ig == 0 {
		goto dN
	}
	mK = m.T0[ig].(func(*base.Module, int32, int32, int32) int32)(m, h, ie, ab)
	a = m.M
	ih = mK
dO:
	if 0 <= ih {
		goto dP
	}
	aX = l
	aY = b
	aZ = ab
	a0 = h
	a1 = e
	a2 = 658
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
dN:
	mL = m.Env.PyObject_SetAttr(m, h, ie, ab)
	a = m.M
	ih = mL
	goto dO
dP:
	ii = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ii {
		goto e
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ij
	if ij != 0 {
		goto e
	}
	ik = ab
	goto be
}
