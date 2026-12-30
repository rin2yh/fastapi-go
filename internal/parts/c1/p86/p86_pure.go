//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p85"
	"unsafe"
)

func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, c8, c, c9, ao, ap, ax, da, db, G, ac, dc, dd, de, ad, ay int32
	var b, h, ae, df, dg, dh, az, aA, di, aB, dj, aC, dk, dl, p, dm int32
	var aD, dn, aE, do, dp, H, af, ag, aF, aG, aH, L, aI, aJ, aK, aL int32
	var aM, aN, dq, aO, dr, aP, ds, dt, i, du, aQ, dv, aR, dw, dx, u int32
	var aS, aT, aU, aV, dy, dz, dA, dB, q, aW, aX, aY, aZ, dC, a0, dD int32
	var a1, dE, dF, I, dG, dH, N, a2, a3, a4, a5, a6, a7, a8, dI, ah int32
	var dJ, ai, dK, dL, j, dM, a9, dN, ba, dO, dP, v, bb, bc, bd, be int32
	var bf, bg, dQ, dR, dS, dT, w, bh, bi, bj, bk, dU, bl, bm, bn, bo int32
	var bp, bq, dV, br, dW, bs, dX, dY, k, dZ, bt, d0, bu, d1, d2, x int32
	var bv, bw, bx, by, bz, d3, d4, d5, d6, l, bA, bB, bC, bD, bE, aj int32
	var bF, d7, d8, d9, ea, n, eb, bG, ec, bH, ed, ee, y, bI, bJ, bK int32
	var bL, ef, eg, eh, ei, d, bM, bN, bO, bP, bQ, ej, bR, ek, el, em int32
	var en, U, aq, bS, bT, eo, bU, ep, eq, er, es, et, bV, eu, bW, ev int32
	var V, bX, ew, bY, ak, bZ, b0, ex, b1, ey, b2, ez, eA, e, b3, b4 int32
	var eB, eC, o, b5, b6, ar, b7, b8, eD, eE, b9, al, ca, eF, cb, eG int32
	var eH, eI, cc, am, cd, ce, cf, cg, ch, ci, cj, eJ, as, eK, W, ck int32
	var cl, eL, eM, eN, cm, O, P, Q, z, C, D, E, cn, co, A, eO int32
	var cp, eP, cq, eQ, eR, B, cr, cs, eS, eT, at, au, ct, cu, cv, cw int32
	var R, X, cx, cy, cz, cA, cB, cC, cD, cE, cF, eU, cG, eV, cH, eW int32
	var eX, g, cI, eY, eZ, S, av, cJ, cK, cL, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, cM, cN, e8, T, r, s, t, cO, cP, Y, Z, F, cQ, cR int32
	var e9, cS, fa, cT, fb, fc, cU, cV, cW, cX, J, K, cY, cZ, f, c0 int32
	var aa, c1, c2, an, c3, c4, c5, ab int32
	var fd, fe, ff, c6, c7 int64
	var fg float64
	_, _ = de, dh
	aw = 0
	c8 = m.G0
	c = c8 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	c9 = m.G1
	fd = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	if l3 == aw {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 7237
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 106664
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+106044, c)
	a = m.M
d:
	c5 = m.G1
	Fn1193(m, c5+7206, 246, c5+2429)
	a = m.M
	ab = 0
i:
	m.G0 = c + 64
	return ab
v:
	if h == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if an == 0 {
		ab = aa
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		ab = aa
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		ab = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ab = aa
	goto i
a:
	c0 = m.G1
	Fn1193(m, c0+7206, f, c0+2429)
	a = m.M
	aa = 0
	goto v
e:
	di = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aC == 0 {
		goto al
	}
	dk = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	p = dk
am:
	if p != 0 {
		goto an
	}
	f = 249
	goto a
ao:
	if G == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
p:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto e
	}
	f = 248
	goto a
t:
	if l2 != 1 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b = ad
	goto p
u:
	da = m.G1
	db = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, ao, da+7237)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db < 0 {
		goto ao
	}
	if l2 != 0 {
		b = G
		goto p
	}
	if G != 0 {
		b = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 7237
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 106664
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ac+106044, c+32)
	a = m.M
	goto d
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	goto u
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		f = K
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		f = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
al:
	dl = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	p = dl
	goto am
an:
	dm = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[2])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aE == 0 {
		goto as
	}
	do = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	H = do
at:
	af = 0
	ag = 249
	if H == af {
		O = p
		P = af
		Q = ag
		goto f
	}
	aF = m.Env.PyObject_Size(m, H)
	a = m.M
	if aF == -1 {
		z = p
		C = H
		D = af
		E = ag
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	L = m.Env.PyLong_FromSsize_t(m, aF)
	a = m.M
	if L == 0 {
		O = p
		P = af
		Q = ag
		goto f
	}
	aI = 0
	aJ = Fn1263(m, p, L)
	a = m.M
	if aJ < aI {
		z = p
		C = L
		D = aI
		E = ag
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	dq = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aP == 0 {
		goto au
	}
	ds = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	i = ds
av:
	if i != 0 {
		goto aw
	}
	f = 250
	goto a
as:
	dp = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	H = dp
	goto at
g:
	goto ar
A:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto e
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	e9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cT == 0 {
		goto ax
	}
	fb = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, b, cS, F)
	a = m.M
	cU = fb
ay:
	if 0 <= cU {
		goto az
	}
	J = F
	K = 253
	goto g
j:
	if Y == 0 {
		f = Z
		goto a
	}
	J = Y
	K = Z
	goto g
b:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		Y = s
		Z = t
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		Y = s
		Z = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Y = s
	Z = t
	goto j
k:
	eU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cH == 0 {
		goto aA
	}
	eW = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, b, cG)
	a = m.M
	g = eW
aB:
	if g != 0 {
		goto aC
	}
	f = 253
	goto a
C:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto k
r:
	eO = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[3])))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cq == 0 {
		goto aD
	}
	eQ = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, A, cp)
	a = m.M
	B = eQ
aE:
	if B != 0 {
		goto aF
	}
	J = A
	K = 258
	goto g
c:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if C == 0 {
		Y = D
		Z = E
		goto j
	}
	r = C
	s = D
	t = E
	goto b
f:
	z = O
	C = 0
	D = P
	E = Q
	goto c
z:
	cj = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5])))
	eK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, as, eK)
	a = m.M
	if W == 0 {
		goto aG
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		A = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	A = W
	goto r
au:
	dt = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	i = dt
	goto av
aw:
	du = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aR == 0 {
		goto aH
	}
	dw = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	u = dw
aI:
	if u != 0 {
		goto aJ
	}
	r = i
	s = 0
	t = 250
	goto b
aH:
	dx = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	u = dx
	goto aI
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aU == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto E
	}
	dy = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, u)
	a = m.M
	q = dy
F:
	if q != 0 {
		goto aK
	}
	z = u
	C = i
	D = 0
	E = 250
	goto c
E:
	if aT == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if dz != 0 {
		dA = Fn1275(m, i, u)
		a = m.M
		q = dA
		goto F
	}
aL:
	dB = Fn1276(m, i, u)
	a = m.M
	q = dB
	goto F
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dC = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if a1 == 0 {
		goto aM
	}
	dE = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	I = dE
aN:
	if I != 0 {
		goto aO
	}
	J = q
	K = 250
	goto g
aM:
	dF = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	I = dF
	goto aN
aO:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[7])))
	N = m.Env.PyNumber_Add(m, I, dH)
	a = m.M
	if N == 0 {
		z = I
		C = 0
		D = q
		E = 250
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	a4 = m.Env.PySequence_Contains(m, N, q)
	a = m.M
	if !(0 <= a4) {
		r = N
		s = q
		t = 250
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if a4 != 1 {
		goto aP
	}
	if ai == 0 {
		goto aQ
	}
	dK = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	j = dK
aR:
	if j != 0 {
		goto aS
	}
	f = 251
	goto a
aT:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = m.G11
	if eD != eE {
		goto aU
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 <= al {
		goto L
	}
	if al <= b9>>1 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ca + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+al<<2))) = o
l:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto e
	}
	cX = o
	goto A
N:
	O = b7
	P = 0
	Q = b8
	goto f
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if ak == 0 {
		goto z
	}
	ex = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[8])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b2 == 0 {
		goto aW
	}
	ez = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	e = ez
aX:
	if e != 0 {
		goto aY
	}
	f = 255
	goto a
aZ:
	O = w
	P = bm
	Q = 251
	goto f
aP:
	if ai == 0 {
		goto a0
	}
	d9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	n = d9
a1:
	if n != 0 {
		goto a2
	}
	f = 254
	goto a
aQ:
	dL = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	j = dL
	goto aR
aS:
	dM = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if ba == 0 {
		goto a3
	}
	dO = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, b, a9)
	a = m.M
	v = dO
a4:
	bb = 251
	bc = 0
	if v == bc {
		r = j
		s = bc
		t = bb
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+52))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if bf == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		goto P
	}
	dQ = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	w = dQ
Q:
	if w != 0 {
		goto a5
	}
	r = j
	s = v
	t = bb
	goto b
a3:
	dP = m.Env.PyObject_GetAttr(m, b, a9)
	a = m.M
	v = dP
	goto a4
P:
	if be == 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if dR != 0 {
		dS = Fn1275(m, j, v)
		a = m.M
		w = dS
		goto Q
	}
a6:
	dT = Fn1276(m, j, v)
	a = m.M
	w = dT
	goto Q
a5:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto S
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	dU = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
	if w != bl {
		goto a7
	}
	bo = 1
a8:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if bo != 0 {
		goto k
	}
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bs == 0 {
		goto a9
	}
	dX = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	k = dX
ba:
	if k != 0 {
		goto bb
	}
	f = 252
	goto a
a7:
	bm = 0
	bn = m.Env.PyUnicode_Contains(m, bl, w)
	a = m.M
	if bn < bm {
		goto aZ
	}
	bo = base.B2i32(bn != 0)
	goto a8
a9:
	dY = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	k = dY
	goto ba
bb:
	dZ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bu == 0 {
		goto bc
	}
	d1 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, b, bt)
	a = m.M
	x = d1
bd:
	bv = 252
	if x == 0 {
		b7 = k
		b8 = bv
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	if by == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz == 0 {
		goto U
	}
	d3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, k, x)
	a = m.M
	l = d3
V:
	if l == 0 {
		O = k
		P = x
		Q = bv
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bE <= aj {
		goto Y
	}
	if aj <= bE>>1 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
be:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d7+aj<<2))) = l
	goto C
bc:
	d2 = m.Env.PyObject_GetAttr(m, b, bt)
	a = m.M
	x = d2
	goto bd
U:
	if bx == 0 {
		goto bf
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if d4 != 0 {
		d5 = Fn1275(m, k, x)
		a = m.M
		l = d5
		goto V
	}
bf:
	d6 = Fn1276(m, k, x)
	a = m.M
	l = d6
	goto V
Y:
	d8 = m.Env.PyList_Append(m, h, l)
	a = m.M
	if d8 != -1 {
		goto C
	}
	r = l
	s = 0
	t = 252
	goto b
a0:
	ea = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	n = ea
	goto a1
a2:
	eb = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bH == 0 {
		goto bg
	}
	ed = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, b, bG)
	a = m.M
	y = ed
bh:
	if y != 0 {
		goto bi
	}
	J = n
	K = 254
	goto g
bg:
	ee = m.Env.PyObject_GetAttr(m, b, bG)
	a = m.M
	y = ee
	goto bh
bi:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bK == 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto Z
	}
	ef = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, n, y)
	a = m.M
	d = ef
aa:
	if d != 0 {
		goto bj
	}
	r = y
	s = n
	t = 254
	goto b
Z:
	if bJ == 0 {
		goto bk
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if eg != 0 {
		eh = Fn1275(m, n, y)
		a = m.M
		d = eh
		goto aa
	}
bk:
	ei = Fn1276(m, n, y)
	a = m.M
	d = ei
	goto aa
bj:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto ab
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto ac
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	bQ = 1
	ej = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[9])))
	if d == bR {
		ak = bQ
		goto m
	}
	ek = m.G5
	if d == ek {
		goto ad
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G33
	if el != em {
		goto bl
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if en != 1 {
		goto ad
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = U & 32
	bS = int32(uint32(U)>>2) & 7
	if bS == 1 {
		goto bm
	}
	if bS != 2 {
		goto bn
	}
	if aq == 0 {
		goto bo
	}
	if U&64 != 0 {
		goto bp
	}
	bT = 28
bq:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d+bT))))
	V = eo
n:
	if V == 40 {
		ak = bQ
		goto m
	}
ad:
	ak = 0
	goto m
bl:
	bX = 0
	ew = m.Env.PyObject_RichCompare(m, d, bR, int32(2))
	a = m.M
	bY = Fn1252(m, ew)
	a = m.M
	if bX <= bY {
		ak = bY
		goto m
	}
	O = d
	P = bX
	Q = 254
	goto f
bn:
	if aq == 0 {
		goto br
	}
	if U&64 != 0 {
		goto bs
	}
	bV = 28
bt:
	bW = d + bV
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(bW)))
	V = ev
	goto n
bo:
	es = *(*int32)(unsafe.Add(a, uint32(d)+28))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	V = et
	goto n
bm:
	if aq == 0 {
		goto bv
	}
	if U&64 != 0 {
		goto bw
	}
	bU = 28
bx:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d+bU))))
	V = ep
	goto n
bp:
	bT = 20
	goto bq
bv:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	V = er
	goto n
bw:
	bU = 20
	goto bx
br:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = eu
	goto bu
bs:
	bV = 20
	goto bt
aW:
	eA = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	e = eA
	goto aX
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 1
by:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b4
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	o = m.Env.PyObject_VectorcallMethod(m, eC, c+56, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ae:
	ar = 255
	if o != 0 {
		goto aT
	}
	b7 = e
	b8 = ar
	goto N
aU:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	cc = 0
	am = m.Env.PyObject_VectorcallMethod(m, eI, c+56, int32(-2147483646), cc)
	a = m.M
	if am != 0 {
		goto bz
	}
	z = e
	C = o
	D = cc
	E = ar
	goto c
L:
	cb = 0
	eG = m.Env.PyList_Append(m, e, o)
	a = m.M
	if cb <= eG {
		goto l
	}
	z = e
	C = o
	D = cb
	E = ar
	goto c
bz:
	cd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto l
aG:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto af
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cl, eM)
	a = m.M
	if eN != 0 {
		goto bA
	}
	f = 258
	goto a
af:
	cm = Fn1199(m, as)
	a = m.M
	if cm != 0 {
		A = cm
		goto r
	}
	f = 258
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aD:
	eR = m.Env.PyObject_GetAttr(m, A, cp)
	a = m.M
	B = eR
	goto aE
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	eS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eT = m.G32
	if eS == eT {
		goto bB
	}
	R = 0
	X = B
	cx = -2147483647
	cy = c + 60
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	cz = Fn1200(m, X, cy, cx)
	a = m.M
	if R == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	if cz != 0 {
		aa = cz
		goto v
	}
	f = 258
	goto a
bB:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ct {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct + 1
bD:
	cu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cu + 1
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	R = au
	X = at
	cx = 2
	cy = c + 56
	goto bC
aA:
	eX = m.Env.PyObject_GetAttr(m, b, cG)
	a = m.M
	g = eX
	goto aB
aC:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eY = m.G27
	eZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[12])))
	if cI != eY {
		goto bF
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av&1 == 0 {
		goto bG
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cJ {
		F = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ + 1
	F = S
	goto q
h:
	if T != 0 {
		F = T
		goto q
	}
	r = g
	s = 0
	t = 253
	goto b
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cK != 0 {
		goto bI
	}
	cN = cM
bJ:
	e8 = m.Env.PyLong_FromLong(m, cN+1)
	a = m.M
	T = e8
	goto h
bF:
	e5 = m.G25
	if cI != e5 {
		goto bK
	}
	fg = *(*float64)(unsafe.Add(a, uint32(g)+8))
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_add(fg, float64(1)))
	a = m.M
	T = e6
	goto h
bG:
	cK = av & 2
	cL = int32(uint32(av) >> 3)
	if cL == 1 {
		goto bH
	}
	if cL != 2 {
		goto bL
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	c6 = fe<<30 | ff
	if cK != 0 {
		goto bM
	}
	c7 = c6
bN:
	e0 = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	T = e0
	goto h
bL:
	e1 = m.G27
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+48))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	T = e4
	goto h
bM:
	c7 = 0 - c6
	goto bN
bK:
	e7 = m.Env.PyNumber_InPlaceAdd(m, g, S)
	a = m.M
	T = e7
	goto h
bI:
	cN = 0 - cM
	goto bJ
ax:
	fc = m.Env.PyObject_SetAttr(m, b, cS, F)
	a = m.M
	cU = fc
	goto ay
az:
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cW
	if cW != 0 {
		goto e
	}
	cX = F
	goto A
}
func Fn2784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, a7, eq, a8, a9, bE, ba, bF, bb, bG, bc, bH, bd, er, es int32
	var bI, et, au, bJ, av, bK, eu, bL, ev, bM, aw, ew, be, ex, bf, ax int32
	var bN, bO, ay, bP, bg, bh, bi, bQ, bj, bR, ey, az, bS, bk, ez, bT int32
	var eA, bU, Y, eB, bV, bW, eC, eD, eE, f, K, u, bX, c, bY, eF int32
	var eG, o, bZ, b0, eH, b1, b2, eI, eJ, eK, b3, eL, b4, eM, Z, b5 int32
	var b6, eN, eO, b7, b8, b9, eP, eQ, k, ca, cb, eR, aa, eS, eT, bl int32
	var eU, eV, eW, cc, q, cd, eX, eY, eZ, e0, e1, bm, ce, cf, cg, e2 int32
	var ab, ch, ci, e3, e4, e5, cj, e6, e7, e8, ck, e9, cl, cm, cn, co int32
	var fa, B, cp, fb, fc, g, cq, cr, cs, ct, cu, aA, cv, fd, fe, cw int32
	var cx, cy, ff, fg, fh, fi, fj, fk, fl, l, cz, fm, fn, cA, cB, cC int32
	var cD, cE, aB, aC, aD, aE, aF, cF, fo, cG, fp, bn, aG, aH, aI, cH int32
	var aJ, d, ac, cI, r, h, i, fq, fr, cJ, fs, bo, cK, bp, cL, bq int32
	var cM, br, cN, cO, ft, fu, fv, cP, cQ, cR, cS, cT, cU, e, aK, cV int32
	var fw, fx, cW, cX, aL, cY, fy, cZ, bs, c0, c1, ad, fz, fA, fB, fC int32
	var c2, c3, c4, fD, fE, fF, aM, c5, bt, c6, c7, bu, c8, ae, af, c9 int32
	var da, n, db, dc, fG, bv, C, ag, fH, fI, dd, de, df, dg, dh, s int32
	var t, di, dj, dk, dl, dm, fJ, fK, aN, dn, do, dp, dq, dr, ds, dt int32
	var du, fL, dv, dw, fM, fN, fO, v, w, x, y, z, A, dx, dy, aO int32
	var bw, dz, dA, bx, by, bz, bA, bB, bC, ah, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, L, N, O, P, Q, R, S, ai, aj, ak, al, am, an int32
	var ao, dS, dT, D, E, ap, aq, aX, ar, dU, dV, dW, dX, dY, bD, T int32
	var U, V, W, X, dZ, d0, F, G, H, I, d1, d2, d3, d4, J, d5 int32
	var p, j, aY, d6, d7, aZ, d8, d9, a0, ea, eb, a1, ec, ed, ee, a2 int32
	var fP, fQ, fR, a3, ef, eg, a4, eh, ei, a5, ej, ek, a6, el, em, en int32
	var as, at int32
	var eo, fS, fT int64
	var fU float64
	_, _, _, _, _, _, _ = eB, eE, fj, fC, fF, fO, fR
	ep = m.G0
	b = ep - 176
	m.G0 = b
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eo
	a7 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	if l3 == 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto r
	}
	if a8 == 0 {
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
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 66226
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 29040
	eB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aq
	}
	bV = Y + 7696
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	if l2 < 2 {
		goto as
	}
	bW = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, Y+106044, b)
	a = m.M
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a4 == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < el {
		goto u
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = em
	if em != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	en = m.G1
	Fn2591(m, en+66204, 818, en+2886)
	a = m.M
	as = 0
	at = b
g:
	m.G0 = at + 176
	return as
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ef {
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eg
	if eg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 66226
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 29040
	fP = m.G16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, a2+106044, b+96)
	a = m.M
	goto r
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bX + 1
au:
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	o = m.Env.PyObject_VectorcallMethod(m, eG, b+144, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if o != 0 {
		goto av
	}
	J = 834
a:
	d5 = m.G1
	Fn2591(m, d5+66204, J, d5+2886)
	a = m.M
	p = 0
	j = b
b:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if aY == 0 {
		goto v
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto v
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if aZ == 0 {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+136))
	if a0 == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if a1 == 0 {
		as = p
		at = j
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		as = p
		at = j
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ed
	if ed != 0 {
		as = p
		at = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	as = p
	at = j
	goto g
G:
	bf = 0
	switch l2 + -2 {
	case 0:
		bg = bf
		bh = bf
		goto N
	case 1:
		bO = bf
		goto O
	case 2:
		goto aw
	default:
		goto ap
	}
H:
	bd = 0
	er = m.G1
	es = Fn2694(m, l3, l1+l2<<2, b+144, bd, b+128, l2, a8, er+66226, bd)
	a = m.M
	if es < bd {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bI != 0 {
		av = bI
		goto ax
	}
	et = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[18])))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = au
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK != 0 {
		aw = bK
		goto az
	}
	eu = m.G26
	bL = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < bL {
		goto aA
	}
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(ev))) = bL + 1
aA:
	bM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	aw = bM
az:
	if 1 < uint32(l2) {
		f = av
		K = aw
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ew == 0 {
		ee = l2
		goto L
	}
	be = l2 + 1
	if be == 2 {
		f = av
		K = aw
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b+128+be<<2)))
	if ex == 0 {
		ee = be
		goto L
	}
	f = av
	K = aw
	goto d
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	goto H
J:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	goto I
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto J
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	goto K
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	if bg != 0 {
		bk = bg
		goto aH
	}
	ey = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bS + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	bk = az
aH:
	if bh != 0 {
		f = bk
		K = bh
		goto d
	}
	ez = m.G26
	bT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bT {
		goto aJ
	}
	eA = m.G26
	*(*int32)(unsafe.Add(a, uint32(eA))) = bT + 1
aJ:
	bU = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	f = bk
	K = bU
	goto d
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	bg = ay
	bh = bO
	goto N
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bN + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	bO = ax
	goto O
aq:
	bV = Y + 8377
	goto ar
as:
	bW = 2
	goto at
av:
	eH = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[19])))
	if o != b1 {
		goto aM
	}
	Z = 1
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if Z != 0 {
		goto aN
	}
	eN = m.G34
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b7 = 0
	Fn2626(m, eO, b7, b7)
	a = m.M
	J = 835
	goto a
i:
	if H == 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto y
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if I == 0 {
		p = F
		j = G
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		p = F
		j = G
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		p = F
		j = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = F
	j = G
	goto b
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dZ {
		F = T
		G = U
		H = V
		I = X
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	if d0 != 0 {
		F = T
		G = U
		H = V
		I = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = T
	G = U
	H = V
	I = X
	goto i
k:
	if E == 0 {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	dY = m.G1
	Fn2591(m, dY+66204, aX, dY+2886)
	a = m.M
	bD = 0
	if aq == bD {
		F = bD
		G = b
		H = ap
		I = ar
		goto i
	}
	T = bD
	U = b
	V = ap
	W = aq
	X = ar
	goto j
B:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		D = ai
		E = aj
		ap = ak
		aq = al
		aX = am
		ar = an
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		D = ai
		E = aj
		ap = ak
		aq = al
		aX = am
		ar = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	D = ai
	E = aj
	ap = ak
	aq = al
	aX = am
	ar = an
	goto k
e:
	if S == 0 {
		D = L
		E = N
		ap = O
		aq = P
		aX = Q
		ar = R
		goto k
	}
	ai = L
	aj = N
	ak = O
	al = P
	am = Q
	an = R
	ao = S
	goto B
Q:
	L = dR
	N = dL
	O = dM
	P = dN
	Q = dO
	R = dP
	S = dQ
	goto e
R:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	dL = dE
	dM = dF
	dN = dG
	dO = dH
	dP = dI
	dQ = dJ
	dR = dK
	goto Q
S:
	dB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dB {
		dL = aQ
		dM = aR
		dN = aS
		dO = aT
		dP = aU
		dQ = aV
		dR = aW
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dC
	if dC != 0 {
		L = aW
		N = aQ
		O = aR
		P = aS
		Q = aT
		R = aU
		S = aV
		goto e
	}
	dD = aP
	dE = aQ
	dF = aR
	dG = aS
	dH = aT
	dI = aU
	dJ = aV
	dK = aW
	goto R
T:
	ah = 0
	if bx == ah {
		L = ah
		N = ah
		O = by
		P = bz
		Q = bA
		R = bB
		S = bC
		goto e
	}
	aP = bx
	aQ = ah
	aR = by
	aS = bz
	aT = bA
	aU = bB
	aV = bC
	aW = ah
	goto S
C:
	dz = m.G1
	Fn2591(m, dz+66204, bw, dz+2886)
	a = m.M
	dA = 0
	T = dA
	U = b
	V = cv
	W = g
	X = dA
	goto j
U:
	bw = 847
	goto C
c:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if dx <= 1073741823 {
		goto aO
	}
	L = 0
	N = 0
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto e
l:
	cI = 0
	r = aJ
	h = cI
	i = cI
D:
	if ac != 0 {
		goto aP
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fr = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fq != fr {
		goto aQ
	}
	if cJ <= r {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fs+r<<2)))
	cK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cK < 1073741824 {
		bq = bo
		cM = cK
		goto V
	}
	br = bo
W:
	e = br
	aK = r + 1
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fw = m.G13
	if cV == fw {
		goto aS
	}
	fx = m.G11
	if cV != fx {
		goto aT
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cW != 2 {
		ad = cW
		goto X
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cY {
		cZ = cX
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cY + 1
	fy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = fy
aU:
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c0 <= 1073741823 {
		c7 = aL
		bu = bs
		c8 = c0
		goto Y
	}
	ae = aL
	af = bs
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c9 {
		s = ae
		t = af
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = da
	if da == 0 {
		df = e
		dg = ae
		dh = af
		goto aa
	}
	s = ae
	t = af
n:
	if h == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dm + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, fK, b+144, int32(-2147483643), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if aN != 0 {
		goto aW
	}
	dp = 0
	ai = dp
	aj = dp
	ak = s
	al = g
	am = 848
	an = t
	ao = d
	goto B
ac:
	if 1073741823 < bn {
		aJ = aG
		d = aH
		ac = aI
		goto l
	}
	cH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		aJ = aG
		d = aH
		ac = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = aG
	d = aH
	ac = aI
	goto l
aX:
	fo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fo)+112))
	if cG != 0 {
		goto aY
	}
	v = l
	w = cE
	x = g
	y = cD
	z = 0
	A = aB
	goto c
o:
	cF = 0
	v = aC
	w = aD
	x = aE
	y = aF
	z = cF
	A = cF
	goto c
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eI = m.G27
	if b2 != eI {
		goto aZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eJ&-6 != 8 {
		Z = 0
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = base.B2i32(eM == 1)
	goto h
aZ:
	eK = m.G25
	if b2 == eK {
		fU = *(*float64)(unsafe.Add(a, uint32(o)+8))
		Z = base.F64_eq(fU, float64(1))
		goto h
	}
	b3 = 0
	eL = m.Env.PyObject_RichCompare(m, o, b1, int32(2))
	a = m.M
	b4 = Fn2717(m, eL)
	a = m.M
	if b3 <= b4 {
		Z = b4
		goto h
	}
	aC = o
	aD = 0
	aE = b3
	aF = 834
	goto o
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
a0:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	k = m.Env.PyObject_VectorcallMethod(m, eQ, b+144, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if k == 0 {
		J = 837
		goto a
	}
	eR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[22])))
	eS = m.G5
	if aa != eS {
		goto a1
	}
	eT = m.G5
	if k != eT {
		goto p
	}
	ab = 1
q:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto ae
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	if ab == 0 {
		goto af
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[23])))
	e5 = m.Env.PyObject_DelItem(m, c, e4)
	a = m.M
	if 0 <= e5 {
		goto a2
	}
	J = 838
	goto a
a3:
	e2 = m.Env.PyUnicode_Equal(m, k, aa)
	a = m.M
	ab = base.B2i32(e2 != 0)
	goto q
p:
	cc = 837
	q = m.Env.PyObject_RichCompare(m, k, aa, int32(2))
	a = m.M
	if q != 0 {
		goto a4
	}
	cd = 0
	aC = k
	aD = cd
	aE = cd
	aF = cc
	goto o
a1:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = m.G25
	if bl == eU {
		goto p
	}
	eV = m.G27
	if bl != eV {
		goto a5
	}
	if k != aa {
		goto p
	}
	ab = 1
	goto q
a5:
	eW = m.G33
	if bl != eW {
		goto p
	}
	if k != aa {
		goto a3
	}
	ab = 1
	goto q
a4:
	eX = m.G26
	if q == eX {
		goto ag
	}
	eY = m.G14
	if q == eY {
		goto ag
	}
	eZ = m.G5
	if q != eZ {
		goto a6
	}
ag:
	e0 = m.G26
	bm = base.B2i32(q == e0)
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto ah
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cg = 0
	if cg <= bm {
		ab = bm
		goto q
	}
	aC = k
	aD = cg
	aE = 0
	aF = cc
	goto o
a6:
	e1 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bm = e1
	goto a7
af:
	ck = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if 0 <= ck {
		goto a8
	}
	J = 840
	goto a
a2:
	cj = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[24])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[25])))
	e8 = m.Env.PyObject_SetItem(m, c, e6, e7)
	a = m.M
	if 0 <= e8 {
		goto af
	}
	J = 839
	goto a
a8:
	if ck != 0 {
		goto a9
	}
	e9 = m.Env.PyObject_SetItem(m, c, f, u)
	a = m.M
	if 0 <= e9 {
		goto ba
	}
	J = 841
	goto a
a9:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	fa = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[26])))
	if B != 0 {
		goto bc
	}
	cu = c
bd:
	aA = 0
	bx = cu
	by = aA
	bz = aA
	bA = 843
	bB = aA
	bC = aA
	goto T
ba:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		p = cl
		j = b
		goto b
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	p = cn
	j = b
	goto b
be:
	cv = 0
	fd = m.Env.PyObject_DelItem(m, c, f)
	a = m.M
	if cv <= fd {
		goto bf
	}
	bw = 844
	goto C
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cp + 1
bg:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[27])))
	g = m.Env.PyObject_VectorcallMethod(m, fc, b+144, int32(-2147483647), B)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if g != 0 {
		goto be
	}
	cu = 0
	goto bd
bf:
	fe = m.Env.PyObject_SetItem(m, c, f, u)
	a = m.M
	if !(0 <= fe) {
		bw = 845
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cx == 0 {
		goto bh
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy != 0 {
		goto bi
	}
bh:
	ff = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ff
	fg = m.G1
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, fg+71107, b+32)
	a = m.M
	goto U
bi:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[28])))
	l = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, g, fl)
	a = m.M
	if l == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fm = m.G11
	if cz == fm {
		goto bj
	}
	fn = m.G13
	if cz != fn {
		goto bk
	}
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if cA <= 1073741823 {
		goto bl
	}
	aJ = 0
	d = l
	ac = 0
	goto l
bk:
	cD = 847
	cE = 0
	aB = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aB != 0 {
		goto aX
	}
	aC = l
	aD = cE
	aE = g
	aF = cD
	goto o
bl:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	cC = 0
	bn = cB
	aG = cC
	aH = l
	aI = cC
	goto ac
aY:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = fp
	aG = -1
	aH = aB
	aI = cG
	goto ac
bm:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	fL = Fn2729(m)
	a = m.M
	if fL != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	dv = m.G1
	if C != 0 {
		goto bo
	}
	dw = 29040
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv + dw
	fM = m.G34
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, dv+55209, b+80)
	a = m.M
bn:
	bx = C
	by = h
	bz = g
	bA = 847
	bB = i
	bC = d
	goto T
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		T = cS
		U = b
		V = h
		W = g
		X = i
		goto j
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	T = cU
	U = b
	V = h
	W = g
	X = i
	goto j
aP:
	cN = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cN != 0 {
		e = cN
		aK = r
		goto aR
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto m
	}
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = Fn2615(m, cO, fu)
	a = m.M
	if fv != 0 {
		goto bq
	}
	cP = 0
	ai = cP
	aj = cP
	ak = h
	al = g
	am = 847
	an = i
	ao = d
	goto B
V:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cM + 1
	br = bq
	goto W
aQ:
	if cJ <= r {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cL {
		br = bp
		goto W
	}
	bq = bp
	cM = cL
	goto V
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
am:
	goto bm
aa:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	s = dg
	t = dh
	goto n
aT:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto br
	}
	v = e
	w = h
	x = g
	y = 847
	z = i
	A = d
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(bu))) = c8 + 1
	ae = c7
	af = bu
	goto Z
bs:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bt:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= c6 {
		ae = aM
		af = bt
		goto Z
	}
	c7 = aM
	bu = bt
	c8 = c6
	goto Y
X:
	if ad < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fz = m.G1
	fA = m.G34
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+106128, b+48)
	a = m.M
	v = e
	w = h
	x = g
	y = 847
	z = i
	A = d
	goto c
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1 == 2 {
		goto bs
	}
	ad = c1
	goto X
bu:
	c2 = 847
	if ad < 0 {
		v = e
		w = h
		x = g
		y = c2
		z = i
		A = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	c3 = m.G1
	if ad == 1 {
		goto bv
	}
	c4 = 29040
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3 + c4
	fD = m.G34
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, c3+55209, b+64)
	a = m.M
	v = e
	w = h
	x = g
	y = c2
	z = i
	A = d
	goto c
bv:
	c4 = 106664
	goto bw
br:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	C = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if C == 0 {
		ds = 0
		goto am
	}
	ag = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag == 0 {
		ds = 1
		goto am
	}
	fH = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fI = Fn2728(m, fH, 2)
	a = m.M
	if !(0 <= fI) {
		aP = C
		aQ = ag
		aR = h
		aS = g
		aT = 847
		aU = i
		aV = d
		aW = n
		goto S
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		s = C
		t = ag
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		s = C
		t = ag
		goto n
	}
	df = n
	dg = C
	dh = ag
	goto aa
aW:
	dq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dq {
		r = aK
		h = s
		i = t
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dr
	if dr != 0 {
		r = aK
		h = s
		i = t
		goto D
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	r = aK
	h = s
	i = t
	goto D
bo:
	dw = 106664
	goto bp
aO:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	aO = 0
	if dy != 0 {
		L = aO
		N = aO
		O = w
		P = x
		Q = y
		R = z
		S = A
		goto e
	}
	dD = v
	dE = aO
	dF = w
	dG = x
	dH = y
	dI = z
	dJ = A
	dK = aO
	goto R
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 106664
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106044, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48770, 156, dH+2957)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn3396(m, dA+48770, d, dA+2957)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 157
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G32
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn3393(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 157
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn3399(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48793)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 106664
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106044, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn3393(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 160
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 166
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn3414(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G32
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn3393(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 165
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 158
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn3399(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 158
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 158
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn3399(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 158
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 160
	e = r
	f = c
	goto a
T:
	bK = Fn3399(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 160
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G11
	if bV == ej {
		goto aW
	}
	ek = m.G13
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[30])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G32
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn3393(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G26
	if k == eC {
		goto Z
	}
	eD = m.G14
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G26
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 160
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 161
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G14
	eu = m.G26
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3420(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 160
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn3399(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 161
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 165
	e = r
	f = c
	goto a
ae:
	cB = Fn3399(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 165
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G26
	if g == eN {
		goto ag
	}
	eO = m.G14
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G26
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G32
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn3393(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 167
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 165
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 167
	e = a6
	f = c
	goto a
ak:
	cT = Fn3399(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 167
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[37])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[38])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[38]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+931892+c7<<2)+832))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	j = Fn3401(m, e2, e1+1757, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+57650)
	a = m.M
	goto I
y:
	ax = 166
	di = m.G1
	Fn3396(m, di+35401, ax, di+2957)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 166
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 106664
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+106044, b)
	a = m.M
c:
	dH = m.G1
	Fn3396(m, dH+48822, 171, dH+2957)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn3396(m, dA+48822, d, dA+2957)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 172
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G32
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn3393(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 172
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G20
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn3399(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+48845)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 106664
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+106044, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn3393(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 175
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 181
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn3414(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G32
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn3393(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 180
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 173
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn3399(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 173
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 173
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn3399(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 173
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 175
	e = r
	f = c
	goto a
T:
	bK = Fn3399(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 175
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G11
	if bV == ej {
		goto aW
	}
	ek = m.G13
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[30])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[44])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G32
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn3393(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G26
	if k == eC {
		goto Z
	}
	eD = m.G14
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G26
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 175
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 176
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G14
	eu = m.G26
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3420(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 175
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn3399(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 176
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 180
	e = r
	f = c
	goto a
ae:
	cB = Fn3399(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 180
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G26
	if g == eN {
		goto ag
	}
	eO = m.G14
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G26
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G32
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn3393(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 182
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 180
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 182
	e = a6
	f = c
	goto a
ak:
	cT = Fn3399(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 182
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[45])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[46])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[46]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+931892+c7<<2)+868))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	j = Fn3401(m, e2, e1+1758, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+57650)
	a = m.M
	goto I
y:
	ax = 181
	di = m.G1
	Fn3396(m, di+35461, ax, di+2957)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 181
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bi, b, ac, w, ad, K, ae, L, af, N, ag, bj, bk, O, ah int32
	var P, ai, Q, aj, x, bl, bm, bn, bo, bp, ak, al, R, S, bq, T int32
	var U, h, i, br, bs, bt, bu, am, an, y, bv, V, bw, l, ao, ap int32
	var bx, by, bz, aq, e, ar, z, as, f, W, bA, at, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, n, g, bN, bO, o, A, au, bP int32
	var bQ, p, av, aw, ax, ay, az, aA, aB, aC, bR, X, bS, q, aD, aE int32
	var bT, bU, bV, aF, aG, aH, aI, aJ, d, aK, bW, Y, bX, r, aL, aM int32
	var bY, bZ, b0, aN, j, b1, b2, Z, aa, aO, aP, aQ, aR, s, k, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, B, C, c, a4, t int32
	var D, a5, a6, E, a7, a8, F, a9, ba, u, G, b3, b4, b5, H, bb int32
	var bc, I, bd, be, J, bf, bg, bh, v int32
	var b6, b7 int64
	_, _ = bn, b5
	ab = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ab {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29040
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+106044, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bh = m.G1
	Fn4343(m, bh+63208, 132, bh+2051)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 63242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+106044, b+32)
	a = m.M
	goto c
H:
	u = i + 2
	goto b
I:
	u = i + 3
	goto b
J:
	u = l2 + S
	goto b
f:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	V = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	bw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bv, V, bw)
	a = m.M
	if l == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		e = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	e = l
r:
	ar = m.Env.PyObject_IsInstance(m, y, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == -1 {
		goto L
	}
	if 1073741823 < z {
		goto s
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ar != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G33
	if W != bA {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		g = f
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bB
j:
	if n != 0 {
		g = n
		goto t
	}
	c = 135
a:
	a4 = m.G1
	Fn4343(m, a4+63208, c, a4+2051)
	a = m.M
	t = 0
O:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = t
	goto e
u:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto P
	}
	R = b + 80 + l2<<2
	S = 0
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		goto J
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto Q
	}
	U = l2 + T
P:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + U<<2
	i = U
R:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br == 0 {
		u = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bs != 0 {
		goto S
	}
	u = i + 1
	goto b
E:
	bo = m.G1
	bp = Fn4449(m, l3, ad, b+64, b+80, l2, w, bo+63242)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bj = m.G1
	bk = Fn4449(m, l3, ad, b+64, b+80, l2, w, bj+63242)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto p
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bu == 0 {
		goto I
	}
	am = i + 4
	if am != 3 {
		h = h + 16
		i = am
		goto R
	}
	goto f
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ap, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	c = 134
	goto a
v:
	aq = Fn4346(m, V)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	c = 134
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
m:
	aK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[53])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Y, bX)
	a = m.M
	if r == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		j = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	j = r
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G32
	if b1 == b2 {
		goto ab
	}
	s = d
	k = 0
	aS = b + 68
	aT = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aU = Fn4342(m, s, aS, aT)
	a = m.M
	if k == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aU != 0 {
		t = aU
		goto O
	}
	c = 136
	goto a
ad:
	if A <= 1073741823 {
		goto ae
	}
	c = 135
	goto a
L:
	if z <= 1073741823 {
		goto af
	}
	c = 134
	goto a
M:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[54])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if q == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
	goto m
t:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[55])))
	o = m.Env.PyUnicode_Concat(m, bO, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto ad
	}
	if 1073741823 < A {
		goto z
	}
	au = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn4342(m, bQ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ax = 135
	if p == 0 {
		c = ax
		goto a
	}
	ay = 0
	Fn4375(m, p, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 135
	if aA == 0 {
		B = p
		C = aB
		goto g
	}
	c = aB
	goto a
N:
	bC = m.G27
	if W == bC {
		bD = m.G27
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bF
		goto j
	}
	bG = m.G25
	if W == bG {
		bH = m.G25
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bJ
		goto j
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[56])))
	bM = m.Env.PyObject_Format(m, f, bL)
	a = m.M
	n = bM
	goto j
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto ah
	}
	c = 136
	goto a
B:
	aF = Fn4346(m, X)
	a = m.M
	if aF != 0 {
		d = aF
		goto m
	}
	c = 136
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 134
	if aG == 0 {
		B = e
		C = aH
		goto g
	}
	c = aH
	goto a
ae:
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 135
	if aI != 0 {
		c = aJ
		goto a
	}
	B = g
	C = aJ
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 <= 1073741823 {
		goto ai
	}
	c = 136
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aM, bZ)
	a = m.M
	if b0 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn4346(m, Y)
	a = m.M
	if aN == 0 {
		goto C
	}
	j = aN
	goto w
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	k = aa
	aS = b + 64
	aT = 3
	goto ac
ai:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = 136
	if a2 != 0 {
		c = a3
		goto a
	}
	B = d
	C = a3
	goto g
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+794224, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 456
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106044, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn5882(m, bG+432, 375, bG+1538)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[58])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[59])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G32
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+456)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G26
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7696
	goto v
w:
	bC = i + 106664
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+432, 699, b6+1538)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn5889(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn5943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ce, b, cf, c, v, w, aw, cg, ch, ci, x, ax, cj, y, ay int32
	var ck, z, az, cl, A, aA, cm, B, aB, cn, C, aC, co, cp, aD, cq int32
	var cr, cs, D, aE, ct, E, aF, cu, cv, aG, cw, cx, cy, cz, aH, cA int32
	var cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM, cN int32
	var cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ, c0 int32
	var F, aO, c1, G, aP, c2, H, aQ, c3, I, aR, c4, J, aS, c5, K int32
	var aT, c6, L, aU, c7, N, aV, c8, O, aW, c9, P, aX, da, Q, aY int32
	var db, dc, aZ, dd, de, df, R, a0, dg, dh, a1, di, dj, a2, o, a3 int32
	var S, a4, T, a5, U, a6, V, dk, W, a7, dl, X, a8, dm, Y, a9 int32
	var dn, Z, ba, do, aa, bb, dp, dq, bc, dr, ds, dt, ab, bd, du, ac int32
	var be, dv, dw, bf, dx, dy, dz, dA, bg, dB, dC, dD, dE, bh, dF, dG int32
	var dH, dI, bi, dJ, dK, dL, dM, bj, dN, dO, dP, dQ, bk, dR, dS, dT int32
	var dU, bl, dV, dW, dX, dY, bm, dZ, d0, d1, ad, bn, d2, ae, bo, d3 int32
	var af, bp, d4, ag, bq, d5, ah, br, d6, ai, bs, d7, aj, bt, d8, ak int32
	var bu, d9, al, bv, ea, am, bw, eb, an, bx, ec, ed, by, ee, ef, eg int32
	var ao, bz, eh, ei, bA, ej, ek, bB, p, bC, i, el, bD, bE, em, en int32
	var eo, ap, q, bF, bG, bH, bI, j, aq, bJ, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ar, eV, k, bK, bL, eW int32
	var eX, eY, bM, e, eZ, bN, e0, bO, e1, e2, g, r, bP, e3, e4, l int32
	var n, bQ, bR, as, at, bS, bT, f, d, s, t, e5, h, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, au, u, ca int32
	var cb, cc, cd int32
	_ = eo
	av = 0
	ce = m.G0
	b = ce - 304
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(128))
	cf = m.G1
	base.MemoryCopy(m, b+160, cf+794080, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 44041
	el = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	if -1 < l2 {
		goto u
	}
	bD = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if -1 < l2 {
		goto w
	}
	bE = i + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, i+106044, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bH = ap + 4
	if bH != 128 {
		ap = bH
		goto y
	}
	bI = m.G1
	Fn5882(m, bI+44017, 734, bI+1538)
	a = m.M
	cd = 0
z:
	m.G0 = b + 304
	return cd
d:
	bJ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	er = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(b)+140))
	et = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eU, ar, eV)
	a = m.M
	if k == 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bK + 1
	e = k
m:
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[61])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bO == 0 {
		goto B
	}
	e1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, bN)
	a = m.M
	g = e1
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bP = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G32
	if e3 == e4 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e5 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[62])))
	if h == 0 {
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
G:
	bV = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bV == 0 {
		goto a
	}
	b9 = bV
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cc = au + 4
	if cc != 128 {
		au = cc
		goto I
	}
	cd = b9
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	cg = m.G1
	ch = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, cg+44041)
	a = m.M
	if ch < 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ci != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ck != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cl != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cm != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if co != 0 {
		goto X
	}
	cp = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto Y
	}
	cq = m.G26
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
Y:
	cr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aG {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aG + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aZ {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = aZ + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a1 {
		goto aU
	}
	di = m.G26
	*(*int32)(unsafe.Add(a, uint32(di))) = a1 + 1
aU:
	dj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a2 != 0 {
		aq = a2
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dm != 0 {
		goto a0
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dn != 0 {
		goto a2
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a2:
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if do != 0 {
		goto a4
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dp != 0 {
		goto a6
	}
	dq = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bc {
		goto a7
	}
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc + 1
a7:
	ds = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
a6:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
a8:
	du = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if du != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dv != 0 {
		goto bc
	}
	dw = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bf {
		goto bd
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bf + 1
bd:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
bc:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dz != 0 {
		goto be
	}
	dA = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bg {
		goto bf
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = bg + 1
bf:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bh {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bh + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bi {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bi + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bk {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bl {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bl + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bm {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bm + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d1 != 0 {
		goto bs
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 != 0 {
		goto bu
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
bu:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d3 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
bw:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d4 != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
by:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d5 != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
bA:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d6 != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d7 != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
bE:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d8 != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
bG:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d9 != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
bI:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ea != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eb != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
bM:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ec != 0 {
		goto bO
	}
	ed = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < by {
		goto bP
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = by + 1
bP:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ef
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eg != 0 {
		goto bQ
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
bQ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eh != 0 {
		goto bS
	}
	ei = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bA {
		goto bT
	}
	ej = m.G26
	*(*int32)(unsafe.Add(a, uint32(ej))) = bA + 1
bT:
	ek = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bB != 0 {
		aq = bB
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a6 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		V = T
		goto h
	}
	U = T
	a6 = a5
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a4 < 1073741824 {
		U = S
		a6 = a4
		goto q
	}
	V = S
	goto h
u:
	bD = i + 7696
	goto v
w:
	bE = i + 106664
	goto x
a:
	b8 = m.G1
	Fn5882(m, b8+44017, 1030, b8+1538)
	a = m.M
	b9 = 0
	goto H
A:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto bU
	}
	eW = m.G20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, bL, eX)
	a = m.M
	if eY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bM = Fn5889(m, ar)
	a = m.M
	if bM == 0 {
		goto a
	}
	e = bM
	goto m
B:
	e2 = m.Env.PyObject_GetAttr(m, e, bN)
	a = m.M
	g = e2
	goto C
r:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b6 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto a
	}
	b7 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
bV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
bW:
	as = 1
	at = b + 160
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == 0 {
		b7 = f
		goto r
	}
	goto a
	goto a
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+794224, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71385
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+106044, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn5882(m, bG+71361, 1066, bG+1538)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[58])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[63])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G32
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+71385)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G26
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7696
	goto v
w:
	bC = i + 106664
	goto x
a:
	b6 = m.G1
	Fn5882(m, b6+71361, 1351, b6+1538)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn5889(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+794496, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 51043
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+106044, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn5882(m, bK+51019, 1731, bK+1538)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[57])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[58])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[65])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G32
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[66])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+51043)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G26
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[64])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G26
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7696
	goto v
w:
	bG = i + 106664
	goto x
a:
	ca = m.G1
	Fn5882(m, ca+51019, 2025, ca+1538)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5889(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+794496, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70192
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+106044, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn5882(m, bK+70168, 2061, bK+1538)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[57])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[58])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[68])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G32
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[66])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+70192)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[67])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G26
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[67])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G26
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7696
	goto v
w:
	bG = i + 106664
	goto x
a:
	ca = m.G1
	Fn5882(m, ca+70168, 2355, ca+1538)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5889(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn11946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 18365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 106664
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+106044, b)
	a = m.M
d:
	eM = m.G1
	Fn11761(m, eM+18355, 25, eM+1278)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[70])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[71])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G32
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn11754(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn11947(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+18365)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 18365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 106664
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+106044, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[72])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[70])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[73])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 42
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn11761(m, eJ+18355, Q, eJ+1278)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn11768(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 43
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn11768(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn11768(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G23
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G23
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G23
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[70])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[74])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G32
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn11754(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[72])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[70])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[73])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 47
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn11768(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 48
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn11768(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn11768(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G23
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G23
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G23
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 51
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[75])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G33
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 51
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[76])))
	ai = Fn11949(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn11948(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 51
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G34
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn11754(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn11795(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 51
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 73875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 106664
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+106044, b)
	a = m.M
d:
	eM = m.G1
	Fn11761(m, eM+73865, 83, eM+1278)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[70])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[77])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G32
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn11754(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn11947(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+73875)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 73875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 106664
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+106044, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[72])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[70])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[73])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 105
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn11761(m, eJ+73865, Q, eJ+1278)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn11768(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 106
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn11768(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn11768(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G23
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G23
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G23
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[70])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G32
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn11754(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[72])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[70])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[73])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 110
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn11768(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 111
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn11768(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn11768(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G23
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G23
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G23
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 114
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[75])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G33
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 114
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[79])))
	ai = Fn11949(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn11948(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 114
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G34
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn11754(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn11795(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 114
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn12099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dr, d, b, ds, dt, aU, du, dv, dw, dx, aV, ao, dy, aW, dz, dA int32
	var p, dB, aX, ap, dC, aY, dD, dE, u, aZ, aq, a0, a1, a2, a3, a4 int32
	var ar, a5, dF, a6, W, a7, a8, a9, ba, bb, dG, dH, dI, bc, as, dJ int32
	var bd, dK, dL, v, at, dM, be, bf, bg, bh, dN, dO, X, dP, dQ, O int32
	var au, bi, bj, dR, C, bk, bl, dS, dT, dU, dV, dW, bm, bn, bo, dX int32
	var av, bp, dY, dZ, Y, d0, d1, P, aw, bq, br, d2, bs, ax, d3, bt int32
	var d4, d5, w, d6, bu, bv, bw, ay, bx, by, d7, d8, d9, bz, bA, ea int32
	var eb, Z, ec, ed, Q, az, bB, bC, ee, bD, aA, ef, bE, eg, eh, x int32
	var bF, ei, bG, bH, bI, ej, bJ, aB, ek, bK, el, em, y, R, en, bL int32
	var bM, bN, eo, ep, eq, er, o, es, aC, bO, et, aa, eu, ev, ew, bP int32
	var q, bQ, ex, ey, bR, ez, eA, bS, bT, bU, bV, bW, S, D, E, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, eB, eC, T, b5, b6, ab, aD, b7, b8 int32
	var eD, b9, aE, eE, ca, eF, eG, g, eH, eI, cb, cc, cd, eJ, aF, ac int32
	var ce, ad, eK, cf, aG, eL, cg, eM, eN, h, eO, eP, ch, ci, cj, eQ int32
	var ae, aH, ck, e, cl, eR, eS, F, aI, cm, cn, co, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, cp, cq, e1, G, aJ, cr, cs, e2, ct, aK, e3, cu int32
	var e4, e5, i, e6, e7, cv, cw, cx, e8, af, aL, cy, f, cz, e9, fa int32
	var H, aM, cA, cB, cC, fb, fc, fd, fe, ff, fg, fh, fi, cD, cE, fj int32
	var I, z, cF, cG, fk, aN, cH, cI, fl, fm, cJ, fn, fo, fp, aO, fq int32
	var fr, cK, fs, cL, ft, fu, fv, fw, r, aP, J, fx, ag, cM, cN, j int32
	var U, cO, cP, fy, fz, fA, ah, cQ, cR, A, cS, B, aQ, cT, fB, cU int32
	var aR, cV, fC, cW, fD, fE, cX, cY, cZ, c0, c1, ai, c2, c3, aS, c4 int32
	var fF, c5, aj, c6, c7, c8, c9, da, db, dc, dd, de, df, V, ak, al int32
	var am, dg, dh, k, l, n, di, dj, s, t, K, L, dk, dl, c, aT int32
	var fG, dm, N, an int32
	var fH, fI, fJ float64
	var fK, fL, dn, do, fM, fN, dp, dq int64
	dr = m.G0
	d = dr - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ds {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		an = 0
	}
j:
	m.G0 = d + 32
	return an
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11772(m, l0)
	a = m.M
	an = N
	goto j
a:
	aT = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fG == aT {
		N = aT
		goto d
	}
	dm = m.G1
	Fn11969(m)
	a = m.M
	Fn11761(m, dm+17922, c, dm+1278)
	a = m.M
	N = aT
	goto d
g:
	dk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dk {
		c = K
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dl
	if dl != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = K
	goto a
c:
	if t == 0 {
		c = s
		goto a
	}
	K = s
	L = t
	goto g
b:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		s = l
		t = n
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		s = l
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	t = n
	goto c
k:
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto t
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if ak == 0 {
		s = al
		t = am
		goto c
	}
	k = ak
	l = al
	n = am
	goto b
u:
	V = dd
	ak = 0
	al = de
	am = df
	goto k
h:
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cO != 0 {
		goto Y
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto v
	}
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn11784(m, cP, fz)
	a = m.M
	if fA != 0 {
		goto Z
	}
	s = 970
	t = j
	goto c
i:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[82])))
	bz = Fn12031(m, d8, d9)
	a = m.M
	if 0 <= bz {
		goto aa
	}
	c = 958
	goto a
w:
	d2 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[80])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bt == 0 {
		goto ab
	}
	d4 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ax, bs)
	a = m.M
	w = d4
ac:
	if w != 0 {
		goto ad
	}
	c = 956
	goto a
x:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	Y = 955
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	P = Fn11754(m, d1, d+20, -2147483647)
	a = m.M
	if P == bp {
		c = Y
		goto a
	}
	aw = 0
	Fn11795(m, P, aw, aw, aw)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		c = Y
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = Y
	goto a
l:
	if av == 0 {
		goto w
	}
	goto x
X:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	if l2 == bo {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = bn
	U = dX
	goto h
af:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = m.G5
	if dG == dH {
		goto i
	}
	dI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[80])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bd == 0 {
		goto ag
	}
	dK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, as, bc)
	a = m.M
	v = dK
ah:
	if v != 0 {
		goto ai
	}
	c = 952
	goto a
W:
	if l2 != 0 {
		goto aj
	}
	c = 948
	goto a
V:
	dt = m.G5
	if l2 == dt {
		goto ak
	}
	aU = 921
	if l2 == 0 {
		c = aU
		goto a
	}
	du = m.G1
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+38697)
	a = m.M
	c = aU
	goto a
ak:
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[80])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if aW == 0 {
		goto al
	}
	dz = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ao, aV)
	a = m.M
	p = dz
am:
	if p != 0 {
		goto an
	}
	c = 947
	goto a
al:
	dA = m.Env.PyObject_GetAttr(m, ao, aV)
	a = m.M
	p = dA
	goto am
an:
	dB = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aY == 0 {
		goto ao
	}
	dD = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ap, aX)
	a = m.M
	u = dD
ap:
	aZ = 947
	aq = 0
	if u == aq {
		dd = p
		de = aZ
		df = aq
		goto u
	}
	a0 = Fn11990(m, p, u)
	a = m.M
	if a0 < 0 {
		V = p
		ak = u
		al = aZ
		am = aq
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if a0 == 0 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		a6 = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a6 = dF
aq:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	an = a6
	goto j
ao:
	dE = m.Env.PyObject_GetAttr(m, ap, aX)
	a = m.M
	u = dE
	goto ap
aj:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		N = a9
		goto d
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	N = bb
	goto d
ag:
	dL = m.Env.PyObject_GetAttr(m, as, bc)
	a = m.M
	v = dL
	goto ah
ai:
	at = 0
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = Fn11979(m, dM, v)
	a = m.M
	if !(at <= be) {
		k = v
		l = 952
		n = at
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if be == 0 {
		goto ar
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO
	X = 953
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn11754(m, dQ, d+20, -2147483647)
	a = m.M
	if O == bh {
		c = X
		goto a
	}
	au = 0
	Fn11795(m, O, au, au, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		c = X
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = X
	goto a
ar:
	dR = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[85])))
	if C == bk {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dS = m.G27
	if bl != dS {
		goto as
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dT&-6 != 8 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	av = base.B2i32(dU != 1)
	goto l
as:
	dV = m.G25
	if bl == dV {
		fH = *(*float64)(unsafe.Add(a, uint32(C)+8))
		av = base.F64_ne(fH, float64(1))
		goto l
	}
	dW = m.Env.PyObject_RichCompare(m, C, bk, int32(3))
	a = m.M
	bm = Fn11976(m, dW)
	a = m.M
	if 0 <= bm {
		av = bm
		goto l
	}
	c = 954
	goto a
ae:
	s = 972
	t = bn
	goto c
ab:
	d5 = m.Env.PyObject_GetAttr(m, ax, bs)
	a = m.M
	w = d5
	goto ac
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = Fn11994(m, d6, w)
	a = m.M
	if bu == 0 {
		k = w
		l = 956
		n = at
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto i
aa:
	if bz == 0 {
		goto at
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eb
	Z = 959
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Q = Fn11754(m, ed, d+20, -2147483647)
	a = m.M
	if Q == bA {
		c = Z
		goto a
	}
	az = 0
	Fn11795(m, Q, az, az, az)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		c = Z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = Z
	goto a
at:
	ee = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[80])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bE == 0 {
		goto au
	}
	eg = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aA, bD)
	a = m.M
	x = eg
av:
	if x != 0 {
		goto aw
	}
	c = 960
	goto a
au:
	eh = m.Env.PyObject_GetAttr(m, aA, bD)
	a = m.M
	x = eh
	goto av
aw:
	bF = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = Fn11989(m, x, ei, bF)
	a = m.M
	if bG == 0 {
		dd = x
		de = 960
		df = bF
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	ej = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[81])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bK == 0 {
		goto ax
	}
	el = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aB, bJ)
	a = m.M
	y = el
ay:
	if y != 0 {
		goto az
	}
	c = 962
	goto a
ax:
	em = m.Env.PyObject_GetAttr(m, aB, bJ)
	a = m.M
	y = em
	goto ay
az:
	R = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = Fn11992(m, en, y)
	a = m.M
	if !(R <= bL) {
		k = y
		l = 962
		n = R
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if bL == 0 {
		goto aA
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eq = Fn12074(m, ep)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[87])))
	o = Fn11948(m, eq, er)
	a = m.M
	if o != 0 {
		goto aB
	}
	c = 965
	goto a
aA:
	eD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[88])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if ca == 0 {
		goto aC
	}
	eF = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aE, b9)
	a = m.M
	g = eF
aD:
	if g != 0 {
		goto aE
	}
	c = 967
	goto a
aB:
	es = m.G1
	aC = 0
	bO = 965
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = m.Env.PyObject_Str(m, et)
	a = m.M
	if aa == aC {
		D = bO
		E = aC
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = m.G33
	if ev == ew {
		q = aa
		goto aF
	}
	bP = Fn11948(m, aa, eu)
	a = m.M
	if bP == 0 {
		D = bO
		E = aC
		goto E
	}
	q = bP
aF:
	bQ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	S = Fn11991(m, d+16, 4, ez+eA+44, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if S != 0 {
		goto aG
	}
	D = 964
	E = q
E:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if E == 0 {
		c = D
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		c = D
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c = D
	goto a
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	T = Fn11754(m, eC, d+12, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ab = 963
	if T == 0 {
		c = ab
		goto a
	}
	aD = 0
	Fn11795(m, T, aD, aD, aD)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		c = ab
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = ab
	goto a
aC:
	eG = m.Env.PyObject_GetAttr(m, aE, b9)
	a = m.M
	g = eG
	goto aD
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G27
	if eH != eI {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if cb <= 1073741823 {
		goto aI
	}
	ad = g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	eK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[91])))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cg == 0 {
		goto aJ
	}
	eM = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, aG, cf)
	a = m.M
	h = eM
aK:
	if h != 0 {
		goto aL
	}
	c = 968
	goto a
J:
	if 1073741823 < aF {
		ad = ac
		goto n
	}
	ce = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		ad = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = ac
	goto n
aH:
	cd = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cd != 0 {
		goto aM
	}
	k = g
	l = 967
	n = R
	goto b
aI:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	aF = cc
	ac = g
	goto J
aM:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = eJ
	ac = cd
	goto J
aJ:
	eN = m.Env.PyObject_GetAttr(m, aG, cf)
	a = m.M
	h = eN
	goto aK
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G27
	if eO != eP {
		goto aN
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto aO
	}
	e = h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G27
	eS = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[85])))
	if cl != eR {
		goto aP
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI&1 == 0 {
		goto aQ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		aJ = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cm + 1
	aJ = F
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	e2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[92])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cu == 0 {
		goto aR
	}
	e4 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aK, ct)
	a = m.M
	i = e4
aS:
	if i != 0 {
		goto aT
	}
	c = 969
	goto a
M:
	if 1073741823 < aH {
		e = ae
		goto o
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		e = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ae
	goto o
aN:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj != 0 {
		goto aU
	}
	K = 968
	L = h
	goto g
aO:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ae = h
	aH = ci
	goto M
aU:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = cj
	aH = eQ
	goto M
e:
	if G != 0 {
		aJ = G
		goto K
	}
	k = e
	l = 968
	n = R
	goto b
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cn != 0 {
		goto aW
	}
	cq = cp
aX:
	e1 = m.Env.PyLong_FromLong(m, cq+1)
	a = m.M
	G = e1
	goto e
aP:
	eY = m.G25
	if cl != eY {
		goto aY
	}
	fI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eZ = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	G = eZ
	goto e
aQ:
	cn = aI & 2
	co = int32(uint32(aI) >> 3)
	if co == 1 {
		goto aV
	}
	if co != 2 {
		goto aZ
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dn = fK<<30 | fL
	if cn != 0 {
		goto a0
	}
	do = dn
a1:
	eT = m.Env.PyLong_FromLongLong(m, do+1)
	a = m.M
	G = eT
	goto e
aZ:
	eU = m.G27
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+48))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = eX
	goto e
a0:
	do = 0 - dn
	goto a1
aY:
	e0 = m.Env.PyNumber_Add(m, e, F)
	a = m.M
	G = e0
	goto e
aW:
	cq = 0 - cp
	goto aX
aR:
	e5 = m.Env.PyObject_GetAttr(m, aK, ct)
	a = m.M
	i = e5
	goto aS
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = m.G27
	if e6 != e7 {
		goto a2
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a3
	}
	f = i
p:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e9 = m.G27
	fa = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[85])))
	if cz != e9 {
		goto a4
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aM&1 == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		z = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	z = H
N:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = m.Env.PyNumber_Rshift(m, z, fk)
	a = m.M
	if aN != 0 {
		goto a6
	}
	K = 969
	L = z
	goto g
P:
	if 1073741823 < aL {
		f = af
		goto p
	}
	cy = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		f = af
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = af
	goto p
a2:
	cx = m.Env.PyNumber_Long(m, i)
	a = m.M
	if cx != 0 {
		goto a7
	}
	K = 969
	L = i
	goto g
a3:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	af = i
	aL = cw
	goto P
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	af = cx
	aL = e8
	goto P
f:
	if I != 0 {
		z = I
		goto N
	}
	k = f
	l = 969
	n = R
	goto b
a8:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cB != 0 {
		goto a9
	}
	cE = cD
ba:
	fj = m.Env.PyLong_FromLong(m, cE+1)
	a = m.M
	I = fj
	goto f
a4:
	fg = m.G25
	if cz != fg {
		goto bb
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fh = m.Env.PyFloat_FromDouble(m, base.F64_add(fJ, float64(1)))
	a = m.M
	I = fh
	goto f
a5:
	cB = aM & 2
	cC = int32(uint32(aM) >> 3)
	if cC == 1 {
		goto a8
	}
	if cC != 2 {
		goto bc
	}
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dp = fM<<30 | fN
	if cB != 0 {
		goto bd
	}
	dq = dp
be:
	fb = m.Env.PyLong_FromLongLong(m, dq+1)
	a = m.M
	I = fb
	goto f
bc:
	fc = m.G27
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	I = ff
	goto f
bd:
	dq = 0 - dp
	goto be
bb:
	fi = m.Env.PyNumber_Add(m, f, H)
	a = m.M
	I = fi
	goto f
a9:
	cE = 0 - cD
	goto ba
a6:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fm
	cJ = d + 16 | 4
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[93])))
	fp = m.G41
	aO = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if fo != aO {
		goto bf
	}
	cK = 24
bg:
	fs = m.G41
	cL = *(*int32)(unsafe.Add(a, uint32(fs+cK)))
	if cL == 0 {
		goto R
	}
	ft = m.G41
	fu = m.T0[cL].(func(*base.Module, int32, int32, int32, int32) int32)(m, ft, cJ, -2147483645, 0)
	a = m.M
	r = fu
bh:
	aP = 970
	if r == 0 {
		c = aP
		goto a
	}
	J = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if J != 0 {
		goto bi
	}
	k = r
	l = aP
	n = 0
	goto b
R:
	fv = m.G41
	fw = m.Env.PyObject_VectorcallDict(m, fv, cJ, int32(-2147483645), int32(0))
	a = m.M
	r = fw
	goto bh
bf:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+85)))
	if fq&8 == 0 {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	cK = fr
	goto bg
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if ag == 0 {
		k = r
		l = aP
		n = J
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		j = J
		U = ag
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		j = J
		U = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = J
	U = ag
	goto h
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto S
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		N = da
		goto d
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	N = dc
	goto d
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if ah == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cS + 1
bj:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		V = A
		ak = 0
		al = 971
		am = j
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cT {
		cU = aQ
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = fB
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cU
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cV {
		cW = aR
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cV + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = fC
bl:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	cX = m.Env.PyObject_VectorcallMethod(m, fE, d+16, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto U
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if cX == 0 {
		s = 971
		t = j
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if ai == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		c5 = aS
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = fF
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	an = c5
	goto j
}
