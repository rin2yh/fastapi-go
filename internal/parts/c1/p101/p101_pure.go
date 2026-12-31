//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p100"
	"unsafe"
)

func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, ca, b, c, cb, cc, aw, cd, ce, cf, cg, k, ax, ch, ay, ac int32
	var ci, az, cj, ck, l, aA, aB, cl, aC, cm, aD, cn, co, r, aE, aF int32
	var cp, aG, ad, cq, aH, cr, cs, v, B, C, D, aI, aJ, ct, cu, cv int32
	var E, aK, aL, aM, aN, aO, aP, aQ, cw, cx, N, aR, aS, F, aT, cy int32
	var cz, aU, aV, O, cA, aW, aX, aY, aZ, a0, a1, a2, cB, a3, cC, cD int32
	var ae, w, d, s, cE, cF, a4, cG, af, a5, ag, a6, a7, ah, ai, a8 int32
	var a9, cH, cI, cJ, ba, bb, cK, bc, aj, cL, bd, cM, cN, i, cO, cP int32
	var cQ, cR, be, bf, bg, bh, bi, cS, G, bj, cT, bk, ak, cU, bl, cV int32
	var cW, x, cX, cY, y, bm, bn, bo, cZ, c0, c1, al, bp, c2, c3, H int32
	var c4, P, bq, c5, br, c6, c7, c8, I, bs, c9, da, Q, bt, R, bu int32
	var bv, db, am, dc, dd, de, df, z, bw, dg, dh, di, bx, n, by, bz int32
	var bA, dj, dk, dl, bB, bC, bD, S, bE, bF, t, bG, dm, an, dn, do int32
	var J, dp, dq, u, bH, bI, bJ, bK, dr, bL, T, ds, bM, o, dt, du int32
	var bN, dv, dw, U, bO, bP, dx, bQ, bR, A, bS, bT, ao, bU, bV, V int32
	var bW, bX, bY, bZ, b0, b1, ap, aq, ar, as, b2, dy, dz, dA, dB, f int32
	var g, h, W, X, Y, at, b3, b4, p, q, j, b5, b6, Z, aa, b7 int32
	var b8, e, dC, b9, ab, au, dD, K, L int32
	_ = dB
	av = 0
	ca = m.G0
	b = ca - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cb {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	default:
		K = b
		L = av
	}
d:
	m.G0 = K + 48
	return L
p:
	dD = *(*int32)(unsafe.Add(a, uint32(au)+44))
	K = au
	L = dD
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	au = ab
	goto p
a:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == 0 {
		ab = b
		goto e
	}
	b9 = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, b9+46057, e, b9+2244)
	a = m.M
	ab = b
	goto e
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		e = aa
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		e = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto a
c:
	if j == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if p == 0 {
		e = q
		goto a
	}
	Z = p
	aa = q
	goto q
r:
	at = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		p = at
		q = W
		j = Y
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		p = at
		q = W
		j = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	p = at
	q = W
	j = Y
	goto c
b:
	if g != 0 {
		W = f
		X = g
		Y = h
		goto r
	}
	p = 0
	q = f
	j = h
	goto c
j:
	b2 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b2+28805, b)
	a = m.M
	f = ap
	g = aq
	h = ar
	goto b
s:
	ap = bZ
	aq = bY
	ar = b0
	as = b1
	goto j
k:
	s = ae
U:
	if w != 0 {
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != cF {
		goto W
	}
	if a4 <= s {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(cG+s<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 < 1073741824 {
		a7 = a5
		ah = af
		goto t
	}
	ai = af
u:
	Q = s + 1
	bt = ai
X:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	if R == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	db = m.G1
	am = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[0])))
	de = m.Env.PyObject_HasAttrWithError(m, dc, dd)
	a = m.M
	switch de + 1 {
	case 0:
		f = 192
		g = d
		h = am
		goto b
	case 1:
		goto Y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bG + 1
Z:
	dm = m.G1
	an = 196
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	J = m.Env.PyNumber_Add(m, dn, do)
	a = m.M
	if J != 0 {
		goto aa
	}
	f = an
	g = d
	h = t
	goto b
v:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = cD
	w = cC
	d = a3
	goto k
T:
	if l2 != 0 {
		goto ab
	}
	e = 201
	goto a
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	if l2 != 0 {
		a3 = aZ
		goto v
	}
	f = 196
	g = aZ
	h = a0
	goto b
R:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	if l2 != 0 {
		a3 = aX
		goto v
	}
	f = 193
	g = aX
	h = aY
	goto b
Q:
	if l2 != 0 {
		goto ac
	}
	e = 187
	goto a
P:
	cc = m.G5
	if l2 == cc {
		goto ad
	}
	aw = 186
	if l2 == 0 {
		e = aw
		goto a
	}
	cd = m.G1
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.Env.PyErr_SetString(m, cf, cd+38697)
	a = m.M
	e = aw
	goto a
ad:
	cg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[2])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
ae:
	ch = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[3])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if az == 0 {
		goto af
	}
	cj = m.T0[az].(func(*base.Module, int32, int32) int32)(m, ac, ay)
	a = m.M
	l = cj
ag:
	aA = 0
	aB = 189
	if l != 0 {
		goto ah
	}
	B = 0
	C = aB
	D = aA
w:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		p = B
		q = C
		j = D
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		p = B
		q = C
		j = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = B
	q = C
	j = D
	goto c
af:
	ck = m.Env.PyObject_GetAttr(m, ac, ay)
	a = m.M
	l = ck
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	E = m.Env.PyObject_VectorcallMethod(m, cv, b+16, int32(-2147483644), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if E != 0 {
		goto aj
	}
	e = 187
	goto a
ah:
	cl = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aD == 0 {
		goto ak
	}
	cn = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l, aC)
	a = m.M
	r = cn
al:
	if r != 0 {
		goto am
	}
	B = 0
	C = aB
	D = l
	goto w
ak:
	co = m.Env.PyObject_GetAttr(m, l, aC)
	a = m.M
	r = co
	goto al
am:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto an
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ad, aG)
	a = m.M
	v = cr
ao:
	if v != 0 {
		goto ai
	}
	B = r
	C = 190
	D = aA
	goto w
an:
	cs = m.Env.PyObject_GetAttr(m, ad, aG)
	a = m.M
	v = cs
	goto ao
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = m.G33
	if aQ == cw {
		goto ap
	}
	cx = m.G5
	if E != cx {
		bY = E
		bZ = 187
		b0 = 0
		b1 = aQ
		goto s
	}
ap:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = b
	L = E
	goto d
ac:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = m.G11
	if aT == cy {
		goto aq
	}
	cz = m.G13
	if aT != cz {
		goto ar
	}
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		aV = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
	aV = 0
as:
	ae = 0
	w = aV
	d = F
	goto k
ar:
	O = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if O == 0 {
		e = 191
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cA)+112))
	if aW != 0 {
		ae = -1
		w = aW
		d = O
		goto k
	}
	W = 191
	X = O
	Y = 0
	goto r
ab:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		ab = b
		goto e
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2 + 1
	ab = b
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	au = b
	goto p
f:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cK = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[7])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bd == 0 {
		goto at
	}
	cM = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, aj, bc)
	a = m.M
	i = cM
au:
	if i != 0 {
		goto av
	}
	e = 197
	goto a
V:
	a8 = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a8 != 0 {
		Q = s
		bt = a8
		goto X
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto f
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn804(m, a9, cI)
	a = m.M
	if cJ != 0 {
		goto aw
	}
	f = 191
	g = d
	h = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
	ai = ah
	goto u
W:
	if a4 <= s {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16+s<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		ai = ag
		goto u
	}
	a7 = a6
	ah = ag
	goto t
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
at:
	cN = m.Env.PyObject_GetAttr(m, aj, bc)
	a = m.M
	i = cN
	goto au
av:
	cO = m.G26
	if i == cO {
		goto D
	}
	cP = m.G14
	if i == cP {
		goto D
	}
	cQ = m.G5
	if i != cQ {
		goto ax
	}
D:
	cR = m.G26
	bg = base.B2i32(i == cR)
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bg == 0 {
		goto az
	}
	cS = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[8])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bj + 1
aA:
	cT = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[7])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bl == 0 {
		goto aB
	}
	cV = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ak, bk)
	a = m.M
	x = cV
aC:
	if x != 0 {
		goto aD
	}
	Z = G
	aa = 198
	goto q
ax:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if be <= bf {
		bg = bf
		goto ay
	}
	f = 197
	g = i
	h = be
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	c4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[9])))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		br = H
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = c5
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[4])))
	I = m.Env.PyObject_VectorcallMethod(m, c8, b+16, int32(-2147483645), int32(0))
	a = m.M
	Fn746(m, P)
	a = m.M
	if I != 0 {
		goto aF
	}
	e = 201
	goto a
az:
	c1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[10])))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		H = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[10])))
	H = c3
	goto g
aB:
	cW = m.Env.PyObject_GetAttr(m, ak, bk)
	a = m.M
	x = cW
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = m.Env.PyObject_VectorcallMethod(m, cY, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn746(m, G)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if y == 0 {
		e = 198
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = m.G33
	if bo == cZ {
		H = y
		goto g
	}
	c0 = m.G5
	if y == c0 {
		H = y
		goto g
	}
	ap = 198
	aq = y
	ar = 0
	as = bo
	goto j
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c9 = m.G33
	if bs == c9 {
		goto aG
	}
	da = m.G5
	if I != da {
		bY = I
		bZ = 201
		b0 = 0
		b1 = bs
		goto s
	}
aG:
	Fn802(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	K = b
	L = I
	goto d
Y:
	df = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[11])))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bx = 0
	n = m.Env.PyObject_VectorcallMethod(m, di, b+16, int32(-2147483646), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if n == 0 {
		f = 194
		g = d
		h = bx
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G33
	if bA == dj {
		goto aI
	}
	dk = m.G5
	if n != dk {
		ap = 194
		aq = d
		ar = n
		as = bA
		goto j
	}
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = m.Env.PyNumber_Add(m, dl, n)
	a = m.M
	if bB == 0 {
		f = 193
		g = d
		h = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	K = b
	L = bB
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = m.Env.PyObject_VectorcallMethod(m, dq, b+16, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	if u == 0 {
		f = an
		g = d
		h = am
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dr)+108))
	if bL == 0 {
		goto aJ
	}
	T = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if T == 0 {
		goto K
	}
	ds = m.Env.PyIter_Check(m, T)
	a = m.M
	if ds != 0 {
		o = T
		goto L
	}
	Fn959(m, T)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = -1
h:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if A == 1 {
		goto B
	}
	if A != 0 {
		f = an
		g = d
		h = am
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	s = Q
	goto U
L:
	dt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	bN = m.T0[du].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if bN != 0 {
		goto aK
	}
	dv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dw = Fn803(m, dv, b+44)
	a = m.M
	if dw != 0 {
		goto aL
	}
	U = 0
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bO {
		A = U
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		A = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = U
	goto h
aJ:
	bM = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bM == 0 {
		goto K
	}
	o = bM
	goto L
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+40))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bR
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	A = 1
	goto h
aL:
	U = -1
	goto aM
	goto B
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cs, b, ct, ad, ae, az, af, cu, cv, l, F, cw, cx, cy, G int32
	var aA, f, aB, aC, cz, ag, cA, s, aD, H, cB, cC, cD, aE, aF, aG int32
	var cE, cF, cG, aH, i, cH, cI, ah, ai, aI, aJ, aK, aL, aM, t, q int32
	var aN, aO, c, aP, aQ, aR, aS, aT, cJ, aj, cK, u, aU, aV, cL, cM int32
	var cN, aW, j, cO, cP, ak, al, aX, aY, aZ, a0, a1, v, r, a2, d int32
	var a3, a4, a5, a6, a7, cQ, cR, a8, a9, I, ba, cS, bb, am, bc, bd int32
	var w, cT, cU, cV, cW, be, bf, bg, cX, cY, cZ, J, bh, an, bi, bj int32
	var ao, bk, x, y, bl, bm, h, bn, bo, c0, ap, n, z, c1, c2, bp int32
	var bq, br, bs, bt, e, g, bu, bv, bw, bx, by, bz, c3, c4, c5, c6 int32
	var c7, c8, c9, A, da, db, K, bA, bB, bC, bD, bE, bF, dc, bG, dd int32
	var bH, de, df, k, bI, bJ, bK, dg, dh, di, dj, dk, dl, dm, o, bL int32
	var bM, dn, bN, do, bO, dp, dq, bP, bQ, bR, bS, L, bT, bU, bV, B int32
	var aq, ar, as, bW, bX, bY, bZ, b0, b1, dr, b2, b3, ds, dt, du, b4 int32
	var b5, b6, b7, at, au, av, N, aw, ax, b8, b9, O, P, Q, R, S int32
	var ca, cb, T, U, p, V, cc, cd, ce, cf, W, X, Y, cg, Z, aa int32
	var ch, C, ci, cj, ck, cl, cm, D, ab, cn, co, ac, cp, cq, cr, E int32
	var dv int64
	_, _, _, _, _, _, _ = cy, cD, cW, cZ, c7, dk, du
	ay = 0
	cs = m.G0
	b = cs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ct = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	if l3 == ay {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 69016
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 106951
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, H+106331, b+80)
	a = m.M
a:
	cr = m.G1
	Fn780(m, cr+68989, 1791, cr+2244)
	a = m.M
	E = 0
b:
	m.G0 = b + 144
	return E
r:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		E = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		E = D
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		E = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto b
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if C == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = ch
	ab = ci
	goto r
c:
	ch = 0
	C = Z
	ci = aa
	goto t
d:
	cg = m.G1
	Fn780(m, cg+68989, W, cg+2244)
	a = m.M
	Z = X
	aa = Y
	goto c
h:
	W = 1800
	X = 0
	Y = f
	goto d
W:
	cf = m.G1
	Fn780(m, cf+68989, 1800, cf+2244)
	a = m.M
	Z = 0
	aa = f
	goto c
e:
	if p == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ce = m.G1
	Fn780(m, ce+68989, V, ce+2244)
	a = m.M
	Z = T
	aa = U
	goto c
v:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = P
	U = Q
	p = R
	V = S
	goto e
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if at == 0 {
		T = au
		U = av
		p = aw
		V = ax
		goto e
	}
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	goto v
y:
	at = b5
	au = 0
	av = f
	N = n
	aw = b6
	ax = b7
	goto w
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	dr = Fn1035(m)
	a = m.M
	if dr != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b2 = m.G1
	if n != 0 {
		goto Y
	}
	b3 = 29040
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2 + b3
	ds = m.G34
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, b2+55460, b+64)
	a = m.M
X:
	if n == 0 {
		goto W
	}
	b4 = 0
	b5 = b4
	b6 = b4
	b7 = 1800
	goto y
j:
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bY = m.G1
	Fn780(m, bY+68989, as, bY+2244)
	a = m.M
	Z = aq
	aa = ar
	goto c
C:
	B = k
	aq = e
	ar = g
	as = 1802
	goto j
k:
	bV = m.G1
	Fn780(m, bV+68989, 1799, bV+2244)
	a = m.M
	D = 0
	ab = f
	goto r
l:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G32
	if cH == cI {
		goto aa
	}
	aM = b + 140
	t = i
	q = 0
	aN = -2147483648
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	c = Fn772(m, t, aM, aN)
	a = m.M
	if q == aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c == 0 {
		goto k
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, aj, cK)
	a = m.M
	if u == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		j = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
	j = u
E:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G32
	if cO == cP {
		goto ad
	}
	a1 = b + 140
	v = j
	r = 0
	a2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	d = Fn772(m, v, a1, a2)
	a = m.M
	if r == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if d == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G13
	if a7 == cQ {
		goto af
	}
	cR = m.G11
	if a7 != cR {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != 2 {
		w = a8
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		bb = a9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cS
ah:
	am = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc <= 1073741823 {
		bj = I
		ao = am
		bk = bc
		goto H
	}
	x = I
	y = am
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		e = x
		g = y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		br = d
		bs = x
		bt = y
		goto J
	}
	e = x
	g = y
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto ak
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+71358, b)
	a = m.M
al:
	O = c
	P = e
	Q = g
	R = 0
	S = 1801
	goto v
am:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto an
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aG, cF)
	a = m.M
	if cG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aH = Fn783(m, ag)
	a = m.M
	if aH == 0 {
		goto k
	}
	i = aH
	goto l
ao:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
ap:
	aC = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if s == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	i = s
	goto l
p:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	f = G
	goto o
q:
	af = 0
	cu = m.G1
	cv = Fn927(m, l3, l1+l2<<2, b+136, af, b+132, l2, ad, cu+69016, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cv < af {
		goto ao
	}
	if l2 != 0 {
		f = l
		goto o
	}
	if l != 0 {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F + 69016
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F + 106951
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+106331, b+112)
	a = m.M
	goto a
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	goto q
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto L
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	aM = b + 136
	t = ah
	q = ai
	aN = 1
	goto ab
ac:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto au
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cN == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aW = Fn783(m, aj)
	a = m.M
	if aW == 0 {
		goto h
	}
	j = aW
	goto E
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	a1 = b + 136
	v = ak
	r = al
	a2 = 2
	goto ae
J:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bs
	g = bt
	goto f
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	n = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto ay
	}
	bZ = 0
	goto z
O:
	B = d
	aq = 0
	ar = f
	as = 1800
	goto j
ag:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ax
	}
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 1
	x = bj
	y = ao
	goto I
az:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= bi {
		x = J
		y = an
		goto I
	}
	bj = J
	ao = an
	bk = bi
	goto H
G:
	if w < 3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cT = m.G1
	cU = m.G34
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+106415, b+32)
	a = m.M
	goto O
af:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd == 2 {
		goto az
	}
	w = bd
	goto G
aB:
	be = 0
	if w < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 29040
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + bg
	cX = m.G34
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, bf+55460, b+48)
	a = m.M
aC:
	B = d
	aq = be
	ar = f
	as = 1800
	goto j
aD:
	bg = 106951
	goto aE
ay:
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		bZ = 1
		goto z
	}
	c1 = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c2 = Fn1038(m, c1, 2)
	a = m.M
	if !(0 <= c2) {
		b5 = z
		b6 = h
		b7 = 1800
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		e = n
		g = z
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		e = n
		g = z
		goto f
	}
	br = h
	bs = n
	bt = z
	goto J
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	K = m.Env.PyObject_VectorcallMethod(m, db, b+136, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if K != 0 {
		goto aG
	}
	W = 1801
	X = e
	Y = g
	goto d
ak:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[17])))
	A = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	if A != 0 {
		goto aF
	}
	goto al
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7])))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bH == 0 {
		goto aH
	}
	de = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	k = de
aI:
	if k != 0 {
		goto aJ
	}
	W = 1802
	X = e
	Y = g
	goto d
aH:
	df = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	k = df
	goto aI
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bJ == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK != 0 {
		goto aL
	}
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = m.G1
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+71358, b+16)
	a = m.M
	goto C
aL:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[17])))
	o = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, dm)
	a = m.M
	if o == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[7])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bO == 0 {
		goto aM
	}
	dp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dp
aN:
	bQ = 0
	if bQ <= bP {
		goto aO
	}
	at = 0
	au = e
	av = g
	N = o
	aw = bQ
	ax = 1802
	goto w
aM:
	dq = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dq
	goto aN
aO:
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
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		W = 1803
		X = e
		Y = g
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	ch = L
	C = e
	ci = g
	goto t
Y:
	b3 = 106951
	goto Z
}
func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bx, b, c, by, U, V, ad, bz, bA, k, G, bB, bC, bD, H int32
	var ae, l, af, ag, ah, bE, ai, aj, q, r, bF, W, ak, bG, d, X int32
	var al, bH, e, am, an, ao, ap, h, bI, aq, bJ, Y, bK, z, ar, as int32
	var bL, bM, bN, at, s, au, I, Z, bO, bP, bQ, av, aw, bR, bS, f int32
	var ax, ay, az, aA, bT, bU, J, aB, aa, aC, aD, aE, aF, aG, bV, aH int32
	var aI, bW, bX, bY, aJ, bZ, i, aK, b0, aL, b1, aM, b2, b3, g, aN int32
	var b4, aO, b5, aP, b6, b7, t, aQ, aR, b8, b9, j, aS, aT, aU, aV int32
	var aW, ab, aX, ca, cb, aY, cc, cd, ce, cf, ac, cg, ch, A, aZ, a0 int32
	var K, B, a1, a2, a3, a4, a5, a6, a7, a8, L, N, a9, ba, u, v int32
	var w, x, y, n, O, P, o, p, Q, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, C, D, R, bk, bl, bm, bn, S, bo, bp, bq, br, bs, bt int32
	var T, ci, cj, ck, bu, bv, bw, E int32
	var cl int64
	_, _, _ = bD, cf, ck
	F = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == F {
		E = F
		goto c
	}
	by = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 106951
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+106331, b+16)
	a = m.M
a:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bw = m.G1
	Fn1332(m, bw+85765, 50, bw+2799)
	a = m.M
	E = F
c:
	m.G0 = b + 96
	return E
H:
	if k == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = m.Env.PyDict_Size(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bE = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag != bE {
		aH = af
		aI = 0
		goto J
	}
	ai = b + 76
	aj = 0
	q = aj
	r = aj
K:
	bF = m.Env.PyDict_Next(m, c, b+88, b+72, b+92)
	a = m.M
	if bF == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		d = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = bG
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		e = X
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = bH
N:
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	h = 0
	bI = m.Env.PyObject_HasAttrWithError(m, l, d)
	a = m.M
	switch bI + 1 {
	case 0:
		n = h
		O = e
		P = d
		o = h
		p = h
		Q = 57
		goto h
	case 1:
		goto O
	default:
	}
	aq = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Y, bK)
	a = m.M
	if z == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		s = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	s = z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	au = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	if Z != bO {
		goto Q
	}
	av = 24
R:
	aw = *(*int32)(unsafe.Add(a, uint32(I+av)))
	if aw == 0 {
		goto t
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, ai, -2147483646, 0)
	a = m.M
	f = bR
S:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	az = 58
	if f == 0 {
		L = h
		N = az
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	J = m.Env.PyObject_VectorcallMethod(m, bU, b+72, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto i
	}
	aa = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		aD = aa
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
U:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if J == 0 {
		L = h
		N = az
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	bV = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag == bV {
		q = e
		r = d
		goto K
	}
	aH = e
	aI = d
J:
	bW = m.G1
	bX = m.G6
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+49159)
	a = m.M
	aJ = 0
	u = aJ
	v = aH
	w = aI
	x = aJ
	y = 56
b:
	n = u
	O = v
	P = w
	o = x
	p = 0
	Q = y
h:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bj = m.G1
	Fn1332(m, bj+85765, Q, bj+2799)
	a = m.M
	C = O
	D = P
	R = 0
V:
	if D == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		E = R
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		E = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = R
	goto c
p:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	l = H
	goto e
q:
	bz = m.G1
	bA = Fn1408(m, l3, l1+l2<<2, b+72, c, b+68, l2, U, bz+86808, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bA < 0 {
		goto H
	}
	if l2 != 0 {
		l = k
		goto e
	}
	if k != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 106951
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+106331, b+48)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto q
x:
	u = 0
	v = e
	w = d
	x = h
	y = 58
	goto b
y:
	u = a9
	v = e
	w = d
	x = 0
	y = ba
	goto b
d:
	u = 0
	v = e
	w = d
	x = L
	y = N
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		a8 = a5
		goto Y
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	a8 = a7
Y:
	C = q
	D = r
	R = a8
	goto V
O:
	bZ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[24])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
Z:
	b0 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[25])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aM == 0 {
		goto aa
	}
	b2 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	g = b2
ab:
	aN = 62
	if g != 0 {
		goto ac
	}
	n = 0
	O = e
	P = d
	o = h
	p = i
	Q = aN
	goto h
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ad
	}
	bL = m.G20
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, as, bM)
	a = m.M
	if bN == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	at = Fn1334(m, Y)
	a = m.M
	if at == 0 {
		goto x
	}
	s = at
	goto s
t:
	bS = m.Env.PyObject_VectorcallDict(m, I, ai, int32(-2147483646), int32(0))
	a = m.M
	f = bS
	goto S
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bP&8 == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	av = bQ
	goto R
aa:
	b3 = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	g = b3
	goto ab
ac:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[26])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ae
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	t = b6
af:
	if t == 0 {
		n = g
		O = e
		P = d
		o = h
		p = i
		Q = aN
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aW = 61
	ab = 0
	if j == ab {
		a9 = ab
		ba = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G33
	if aX == ca {
		goto D
	}
	cb = m.G5
	if j == cb {
		goto D
	}
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aY+28805, b)
	a = m.M
	u = ab
	v = e
	w = d
	x = j
	y = aW
	goto b
ae:
	b7 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	t = b7
	goto af
D:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	A = Fn1326(m, ch, b+76, -2147483647, ac)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	K = 60
	if A == 0 {
		a9 = ac
		ba = K
		goto y
	}
	B = 0
	Fn1364(m, A, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		L = B
		N = K
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		L = B
		N = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = 0
	v = e
	w = d
	x = B
	y = K
	goto b
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aF, cz, U, aG, ak, aH, al, aI, am, cA, cB, an, aJ, ao int32
	var aK, V, cC, cD, cE, ap, cF, cG, aL, aq, ar, aM, cH, aN, aO, as int32
	var v, w, cI, cJ, cK, cL, aP, aQ, at, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, au, cS, cT, aY, av, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, aw, a9, ba, A, c1, c2, c3, c4, ax, bb, bc, c5, c6, c7, Y int32
	var bd, ay, be, bf, bg, az, B, C, bh, bi, h, bj, bk, c8, aA, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aB, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aC, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aD, ck, aE, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 64147
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 29040
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+106331, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn1332(m, cx+64120, 310, cx+2799)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 64147
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 29040
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+106331, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	aQ = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn1428(m, at, aQ)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn1332(m, aR+64120, 318, aR+2799)
	a = m.M
	k = aQ
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aL = (2 - l2) & 3
	if aL == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aM = aL
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aN = aq + 1
	aO = aM + -1
	if aO != 0 {
		aq = aN
		ar = ar + 4
		aM = aO
		goto W
	}
	as = aN
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn1408(m, l3, aG, b+136, ap, b+152, l2, U, cF+64147, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn1408(m, l3, aG, b+136, am, b+152, l2, U, cA+64147, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aP = v + 4
	if aP != 2 {
		v = aP
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[30])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	au = 318
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+14034)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = au
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aD = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aD = ac
x:
	ck = m.G1
	Fn1332(m, ck+64120, aD, ck+2799)
	a = m.M
	aE = 0
	if ae == aE {
		t = ad
		u = aE
		goto o
	}
	P = ad
	Q = ae
	R = aE
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aD = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 318
	goto p
ai:
	cd = m.G1
	Fn1332(m, cd+64120, 318, cd+2799)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G13
	if a4 == cY {
		goto aj
	}
	cZ = m.G11
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	aw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		az = aw
		goto C
	}
	B = X
	C = aw
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+71358, b)
	a = m.M
	bv = 319
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 318
	goto h
ag:
	av = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = av
		H = au
		goto h
	}
	cV = m.G1
	cW = m.G24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+53150)
	a = m.M
	E = g
	F = 0
	G = av
	H = au
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn1417(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 29040
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G34
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+55460, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 318
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	B = bg
	C = az
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= be {
		B = Y
		C = ay
		goto D
	}
	bf = be
	bg = Y
	az = ay
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G34
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+106415, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ax = 0
	if A < ax {
		I = ax
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A == 1 {
		goto ax
	}
	bc = 29040
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G34
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+55460, b+48)
	a = m.M
	I = ax
	J = c
	goto c
ax:
	bc = 106951
	goto ay
at:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn1420(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 318
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn1332(m, bW+64120, bV, bW+2799)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 319
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[32])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 319
	goto l
ao:
	bu = 319
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, at, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aB = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		bJ = aB
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G33
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aC = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aC != 0 {
		goto aG
	}
	bU = f
	bV = 320
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+28805, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 319
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aC
		N = f
		O = 320
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 106951
	goto as
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aG, cz, U, aH, ak, aI, al, aJ, am, cA, cB, an, aK, ao int32
	var aL, V, cC, cD, cE, ap, cF, cG, aM, aq, ar, aN, cH, aO, aP, as int32
	var v, w, cI, cJ, cK, cL, aQ, at, au, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, av, cS, cT, aY, aw, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, ax, a9, ba, A, c1, c2, c3, c4, ay, bb, bc, c5, c6, c7, Y int32
	var bd, az, be, bf, bg, aA, B, C, bh, bi, h, bj, bk, c8, aB, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aC, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aD, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aE, ck, aF, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aG = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 64147
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 29040
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+106331, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn2925(m, cx+64030, 124, cx+873)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 64147
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 29040
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+106331, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn3020(m, au, at, at)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn2925(m, aR+64030, 133, aR+873)
	a = m.M
	k = at
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aM = (2 - l2) & 3
	if aM == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aN = aM
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aO = aq + 1
	aP = aN + -1
	if aP != 0 {
		aq = aO
		ar = ar + 4
		aN = aP
		goto W
	}
	as = aO
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn3010(m, l3, aH, b+136, ap, b+152, l2, U, cF+64147, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn3010(m, l3, aH, b+136, am, b+152, l2, U, cA+64147, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aQ = v + 4
	if aQ != 2 {
		v = aQ
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[41])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	av = 133
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+14034)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = av
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aE = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aE = ac
x:
	ck = m.G1
	Fn2925(m, ck+64030, aE, ck+873)
	a = m.M
	aF = 0
	if ae == aF {
		t = ad
		u = aF
		goto o
	}
	P = ad
	Q = ae
	R = aF
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aE = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 133
	goto p
ai:
	cd = m.G1
	Fn2925(m, cd+64030, 133, cd+873)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G13
	if a4 == cY {
		goto aj
	}
	cZ = m.G11
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	ax = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		aA = ax
		goto C
	}
	B = X
	C = ax
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+71358, b)
	a = m.M
	bv = 134
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 133
	goto h
ag:
	aw = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = aw
		H = av
		goto h
	}
	cV = m.G1
	cW = m.G24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+53150)
	a = m.M
	E = g
	F = 0
	G = aw
	H = av
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn3026(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 29040
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G34
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+55460, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 133
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
	B = bg
	C = aA
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= be {
		B = Y
		C = az
		goto D
	}
	bf = be
	bg = Y
	aA = az
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G34
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+106415, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ay = 0
	if A < ay {
		I = ay
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A != 0 {
		goto ax
	}
	bc = 29040
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G34
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+55460, b+48)
	a = m.M
	I = ay
	J = c
	goto c
ax:
	bc = 106951
	goto ay
at:
	D = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn3025(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 133
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn2925(m, bW+64030, bV, bW+873)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 134
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 134
	goto l
ao:
	bu = 134
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[43])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, au, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aC = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		bJ = aC
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G33
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aD != 0 {
		goto aG
	}
	bU = f
	bV = 135
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+28805, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 134
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aD
		N = f
		O = 135
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 106951
	goto as
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aM, cD, al, aN, cE, cF, aO, cG, aP, cH, aQ, aR, r, aS int32
	var cI, cJ, cK, cL, cM, am, cN, cO, cP, cQ, R, aT, aU, aV, cR, an int32
	var cS, K, aW, aX, cT, cU, cV, aY, S, cW, cX, cY, f, cZ, c0, ao int32
	var ap, aZ, a0, a1, a2, A, s, a3, a4, c1, t, a5, e, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, c2, c3, c4, c5, bg, bh, bi, bj, bk int32
	var bl, c6, aq, c7, L, bm, bn, c8, c9, da, bo, db, ar, bp, dc, dd int32
	var g, de, df, as, at, bq, br, bs, bt, B, u, bu, bv, dg, v, bw int32
	var C, bx, by, bz, bA, bB, bC, bD, bE, bF, D, bG, bH, i, bI, bJ int32
	var au, bK, dh, T, bL, bM, d, di, bN, dj, bO, dk, dl, E, bP, dm int32
	var av, dn, N, bQ, bR, do, dp, dq, bS, h, dr, ds, aw, ax, bT, bU int32
	var bV, bW, F, bX, w, bY, dt, x, bZ, c, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, du, dv, dw, dx, b9, ca, cb, cc, y, cd, dy, ay, ce int32
	var dz, dA, z, O, cf, cg, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var ch, ci, U, V, W, aJ, X, Y, Z, aa, ab, ac, cj, ck, j, k int32
	var l, n, o, cl, cm, G, p, H, I, cn, co, ad, ae, af, cp, cq int32
	var J, P, cr, aK, ag, ah, cs, ct, aL, cu, q, ai, cv, cw, aj, cx int32
	var cy, ak, cz, cA, cB, Q int32
	var dB int64
	_, _, _ = cM, cQ, cY
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aM = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	if l3 == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto a
	}
	if al == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	aN = 0
	cE = m.G1
	cF = Fn4584(m, l3, l1+l2<<2, b+64, b+56, aN, al, cE+3932)
	a = m.M
	if cF < aN {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO != 0 {
		aR = aO
		goto R
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto S
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
S:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = aQ
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != 0 {
		goto T
	}
	aS = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 3932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, aS+96443, b+48)
	a = m.M
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cB = m.G1
	Fn4497(m, cB+3904, 87, cB+1938)
	a = m.M
	Q = 0
e:
	m.G0 = b + 80
	return Q
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = q
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		Q = q
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		Q = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = q
	goto e
l:
	cu = m.G1
	Fn4497(m, cu+3904, aL, cu+1938)
	a = m.M
	q = 0
	goto b
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G32
	if cZ == c0 {
		goto U
	}
	A = f
	s = 0
	a3 = b + 68
	a4 = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	c1 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[51])))
	if t == 0 {
		bd = A
		be = s
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
X:
	e = m.Env.PyObject_Vectorcall(m, A, a3, a4, t)
	a = m.M
	if s == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e != 0 {
		goto Y
	}
	bc = 0
	bd = bc
	be = bc
W:
	bf = 0
	j = bf
	k = bd
	l = be
	n = bf
	o = 94
f:
	if l == 0 {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = j
	p = k
	H = n
	I = o
g:
	if p == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if G == 0 {
		J = H
		P = I
		goto h
	}
	ad = G
	ae = H
	af = I
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		J = ae
		P = af
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		J = ae
		P = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	J = ae
	P = af
h:
	cr = m.G1
	Fn4497(m, cr+3904, P, cr+1938)
	a = m.M
	aK = 0
	if J == aK {
		q = aK
		goto b
	}
	ag = aK
	ah = J
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		q = ag
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		q = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	q = ag
	goto b
v:
	aL = 94
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 3932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 29040
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, S+106331, b+16)
	a = m.M
	goto a
T:
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
	an = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cR, an, cS)
	a = m.M
	if K == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aW {
		f = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aW + 1
	f = K
	goto m
Q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 3932
	cN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, am+96443, b)
	a = m.M
	goto a
ab:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ac
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, aX, cU)
	a = m.M
	if cV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aY = Fn4500(m, an)
	a = m.M
	if aY != 0 {
		f = aY
		goto m
	}
	goto v
U:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	A = ao
	s = ap
	a3 = b + 64
	a4 = 1
	goto V
Y:
	c2 = m.G26
	if e == c2 {
		goto x
	}
	c3 = m.G14
	if e == c3 {
		goto x
	}
	c4 = m.G5
	if e != c4 {
		goto af
	}
x:
	c5 = m.G26
	bi = base.B2i32(e == c5)
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if bi == 0 {
		goto ah
	}
	bl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[54])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aq, c7)
	a = m.M
	if L == 0 {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		g = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	g = L
z:
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	df = m.G32
	if de == df {
		goto aj
	}
	B = g
	u = 0
	bu = b + 68
	bv = -2147483648
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dg = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[55])))
	if v == 0 {
		bE = B
		bF = u
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
am:
	C = m.Env.PyObject_Vectorcall(m, B, bu, bv, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if C != 0 {
		goto an
	}
	bD = 0
	bE = bD
	bF = bD
al:
	G = bE
	p = bF
	H = 0
	I = 93
	goto g
C:
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		j = X
		k = Y
		l = aa
		n = ab
		o = ac
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		j = X
		k = Y
		l = aa
		n = ab
		o = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = X
	k = Y
	l = aa
	n = ab
	o = ac
	goto f
i:
	aJ = 0
	X = U
	Y = aJ
	Z = V
	aa = aJ
	ab = aJ
	ac = W
	goto C
af:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bg <= bh {
		bi = bh
		goto ag
	}
	U = bg
	V = e
	W = 94
	goto i
c:
	di = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[56])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bO == 0 {
		goto ao
	}
	dk = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	E = dk
ap:
	if E != 0 {
		goto aq
	}
	J = d
	P = 98
	goto h
ah:
	db = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		d = ar
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[57])))
	d = dd
	goto c
ai:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto D
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bn, c9)
	a = m.M
	if da != 0 {
		goto ar
	}
	aL = 93
	goto l
D:
	bo = Fn4500(m, aq)
	a = m.M
	if bo != 0 {
		g = bo
		goto z
	}
	aL = 93
	goto l
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aj:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
as:
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
at:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	B = as
	u = at
	bu = b + 64
	bv = 1
	goto ak
an:
	D = m.Env.PySet_New(m, C)
	a = m.M
	if D == 0 {
		U = 0
		V = C
		W = 93
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	i = m.Env.PySequence_List(m, D)
	a = m.M
	if i == 0 {
		ad = D
		ae = 0
		af = 93
		goto Z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	au = 0
	bK = 93
	dh = m.Env.PyList_Sort(m, i)
	a = m.M
	if dh < au {
		U = au
		V = i
		W = bK
		goto i
	}
	T = m.Env.PyList_AsTuple(m, i)
	a = m.M
	if T == 0 {
		U = au
		V = i
		W = bK
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		d = T
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		d = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = T
	goto c
ao:
	dl = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	E = dl
	goto ap
aq:
	bP = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dm, av, dn)
	a = m.M
	if N == 0 {
		goto au
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		h = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
	h = N
H:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G32
	if dr == ds {
		goto av
	}
	F = h
	bX = b + 68
	w = 0
	bY = -2147483648
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dt = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[55])))
	if x == 0 {
		b7 = F
		b8 = w
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ + 1
ay:
	c = m.Env.PyObject_Vectorcall(m, F, bX, bY, x)
	a = m.M
	if w == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	if c != 0 {
		goto az
	}
	b6 = 0
	b7 = b6
	b8 = b6
ax:
	aA = 0
	aB = b7
	aC = b8
	aD = 100
K:
	aE = aA
	aF = aB
	aG = 0
	aH = aC
	aI = aD
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aG == 0 {
		j = aE
		k = aF
		l = aH
		n = d
		o = aI
		goto f
	}
	X = aE
	Y = aF
	Z = aG
	aa = aH
	ab = d
	ac = aI
	goto C
M:
	az = 0
	aA = az
	aB = az
	aC = az
	aD = 100
	goto K
au:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aB
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bR, dp)
	a = m.M
	if dq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bS = Fn4500(m, av)
	a = m.M
	if bS == 0 {
		goto M
	}
	h = bS
	goto H
av:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bU + 1
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	F = aw
	bX = b + 64
	w = ax
	bY = 1
	goto aw
az:
	du = m.G26
	if c == du {
		goto O
	}
	dv = m.G14
	if c == dv {
		goto O
	}
	dw = m.G5
	if c != dw {
		goto aE
	}
O:
	dx = m.G26
	cc = base.B2i32(c == dx)
aF:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc != 0 {
		goto aG
	}
	if 1073741823 < y {
		goto P
	}
	cd = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dy = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[59])))
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		z = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + 1
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[59])))
	z = dA
d:
	O = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if O != 0 {
		goto aH
	}
	cf = 0
	aA = z
	aB = cf
	aC = cf
	aD = 98
	goto K
aE:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b9 <= ca {
		cc = ca
		goto aF
	}
	cb = 0
	aE = b9
	aF = cb
	aG = c
	aH = cb
	aI = 100
	goto aA
aG:
	if 1073741823 < y {
		z = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		z = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		z = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = c
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = E
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = d
	ag = O
	ah = d
	goto aa
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cA, b, cB, ap, aq, aL, cC, cD, q, T, cE, cF, cG, U, aM int32
	var c, aN, cH, aO, cI, aP, cJ, V, cK, cL, cM, aQ, aR, cN, r, aS int32
	var W, aT, ar, aU, aV, X, I, cO, aW, aX, aY, aZ, Y, cP, a0, a1 int32
	var cQ, as, a2, at, cR, i, Z, au, aa, s, ab, a3, a4, cS, ac, a5 int32
	var ad, ae, af, cT, a6, cU, a7, cV, a8, cW, av, aw, ax, ay, a9, cX int32
	var ba, bb, cY, bc, h, cZ, bd, c0, be, c1, c2, t, bf, bg, bh, bi int32
	var az, bj, bk, aA, bl, bm, bn, bo, c3, u, c4, c5, c6, j, bp, bq int32
	var br, bs, c7, c8, bt, c9, da, bu, bv, bw, bx, by, db, bz, dc, bA int32
	var dd, de, f, bB, df, dg, bC, bD, bE, bF, bG, ag, dh, bH, di, aB int32
	var ah, ai, aj, bI, ak, d, J, k, g, dj, dk, bJ, dl, aC, bK, aD int32
	var bL, bM, aE, aF, bN, bO, dm, dn, do, bP, bQ, bR, bS, dp, dq, A int32
	var bT, bU, dr, bV, bW, bX, aG, bY, bZ, B, b0, b1, ds, dt, b2, b3 int32
	var b4, e, al, b5, b6, aH, du, b7, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, am, l, b8, dG, dH, b9, dI, ca, p, cb, cc, dJ, cd int32
	var dK, dL, dM, aI, ce, cf, aJ, cg, ch, v, w, x, y, ci, cj, K int32
	var L, N, O, ck, cl, cm, cn, co, cp, C, D, E, F, G, H, cq int32
	var cr, n, o, cs, z, P, Q, an, ct, cu, cv, cw, ao, cx, cy, cz int32
	var R, S int32
	var dN int64
	_, _, _ = cG, cM, cQ
	aK = 0
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cB = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	if l3 == aK {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 106951
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+106331, b)
	a = m.M
b:
	cz = m.G1
	Fn5307(m, cz+89174, 204, cz+1509)
	a = m.M
	R = b
	S = 0
c:
	m.G0 = R + 112
	return S
r:
	aS = 0
	if r == aS {
		goto s
	}
	W = 205
	aT = 0
	ar = m.Env.PyObject_Size(m, r)
	a = m.M
	if ar != -1 {
		goto P
	}
	v = r
	w = 0
	x = aT
	y = W
d:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		C = w
		D = x
		E = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj == 0 {
		cm = v
		cn = w
		co = x
		cp = y
		goto t
	}
	C = w
	D = x
	E = y
e:
	if D == 0 {
		n = C
		o = E
		goto a
	}
	F = C
	G = D
	H = E
h:
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		n = F
		o = H
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		n = F
		o = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = H
a:
	cs = m.G1
	Fn5307(m, cs+89174, o, cs+1509)
	a = m.M
	z = b
	P = n
	Q = aS
Q:
	an = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if an == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	if P == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ao == 0 {
		R = z
		S = Q
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cx {
		R = z
		S = Q
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy
	if cy != 0 {
		R = z
		S = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	R = z
	S = Q
	goto c
R:
	cN = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	r = cN
	goto r
S:
	if q == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cH = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[61])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aP == aN {
		goto R
	}
	cJ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	r = cJ
	goto r
p:
	if l2 != 1 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = U
	goto k
q:
	cC = m.G1
	cD = Fn5347(m, l3, l1+l2<<2, b+80, b+56, l2, ap, cC+89497)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cD < 0 {
		goto S
	}
	if l2 != 0 {
		c = q
		goto k
	}
	if q != 0 {
		c = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 106951
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+106331, b+32)
	a = m.M
	goto b
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	goto q
s:
	n = 0
	o = 205
	goto a
t:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	C = cn
	D = co
	E = cp
	goto e
l:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		C = L
		D = N
		E = O
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		C = L
		D = N
		E = O
		goto e
	}
	cm = K
	cn = L
	co = N
	cp = O
	goto t
P:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	X = ar
	I = b + 95
V:
	cO = m.G1
	aW = 100
	aX = base.I32_div_s(X, aW)
	aY = X - aX*aW
	aZ = aY >> 31
	Y = aY ^ aZ - aZ
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO+345264+Y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(I+-3))) = uint16(cP)
	a0 = I + -2
	if 198 < uint32(X+99) {
		X = aX
		I = a0
		goto V
	}
	a1 = I + -3
	cQ = base.B2i32(uint32(Y) < 10)
	if uint32(Y) < 10 {
		goto W
	}
	as = a1
X:
	a2 = b + 94 - as
	if -1 < ar {
		i = a2
		Z = as
		goto Y
	}
	if uint32(Y) < 10 {
		goto Z
	}
	at = I + -4
aa:
	cR = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cR)
	i = a2 + 1
	Z = at
Y:
	if i == 1 {
		goto ab
	}
	au = 0
	if au < i {
		goto ac
	}
	aa = au
ad:
	s = m.Env.PyUnicode_New(m, aa, int32(127))
	a = m.M
	if s != 0 {
		goto ae
	}
	n = au
	o = 205
	goto a
W:
	as = a0
	goto X
Z:
	at = a1
	goto aa
f:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[61])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto af
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	t = c1
ag:
	if t != 0 {
		goto ah
	}
	v = h
	w = 0
	x = aT
	y = W
	goto d
ab:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bc = m.Env.PyUnicode_FromOrdinal(m, cY)
	a = m.M
	if bc == 0 {
		goto s
	}
	h = bc
	goto f
ae:
	ab = aa - i
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a3&32 == 0 {
		goto ai
	}
	if a3&64 != 0 {
		goto aj
	}
	a4 = 28
ak:
	ac = s + a4
al:
	if ab < 1 {
		goto v
	}
	if ab == 0 {
		goto v
	}
	base.MemoryFill(m, ac, int32(32), ab)
v:
	if i < 1 {
		h = s
		goto f
	}
	a5 = i & 3
	if uint32(i) < 4 {
		aw = 0
		goto am
	}
	ad = 0
an:
	ae = ac + ab + ad
	af = Z + ad
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cT)
	a6 = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af+a6))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a6))) = uint8(cU)
	a7 = 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(af+a7))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(cV)
	a8 = 3
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(af+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a8))) = uint8(cW)
	av = ad + 4
	if i&2147483644 != av {
		ad = av
		goto an
	}
	if a5 == 0 {
		h = s
		goto f
	}
	aw = av
am:
	ax = ac + (aw + aa - i)
	ay = Z + aw
	a9 = a5
ao:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cX)
	ba = 1
	bb = a9 + -1
	if bb != 0 {
		ax = ax + ba
		ay = ay + ba
		a9 = bb
		goto ao
	}
	h = s
	goto f
ac:
	aa = i
	goto ad
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ac = cS
	goto al
aj:
	a4 = 20
	goto ak
af:
	c2 = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	t = c2
	goto ag
ah:
	bf = m.Env.PyObject_Size(m, t)
	a = m.M
	if bf == -1 {
		v = h
		w = 0
		x = t
		y = W
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if bf == 1 {
		goto ap
	}
	bi = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bj {
		u = az
		goto x
	}
	bm = bj
	bn = az
	bo = bi + 950560
aq:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	u = c3
x:
	c4 = m.G5
	if u != c4 {
		j = u
		goto ar
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[63])))
	j = c6
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
as:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = Fn5356(m, b+80, 4, c9+da+19, bt<<25>>31+int32(uint32(bt)>>2)&7)
	a = m.M
	if bu != 0 {
		goto at
	}
	v = h
	w = 0
	x = j
	y = W
	goto d
ap:
	bk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[66])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		u = aA
		goto x
	}
	bm = bl
	bn = aA
	bo = bk + 950112
	goto aq
at:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	db = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[61])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bA == 0 {
		goto au
	}
	dd = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	f = dd
av:
	if f != 0 {
		goto aw
	}
	n = 0
	o = 206
	goto a
au:
	de = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	f = de
	goto av
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = m.G11
	if bB == df {
		goto ax
	}
	dg = m.G13
	if bB != dg {
		goto ay
	}
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC <= 1073741823 {
		goto az
	}
	ak = 0
	d = f
	J = 0
m:
	k = ak
	g = 0
n:
	if J != 0 {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj != dk {
		goto aB
	}
	if bJ <= k {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dl+k<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bK < 1073741824 {
		bM = bK
		aE = aC
		goto B
	}
	aF = aC
C:
	e = aF
	al = k + 1
aC:
	if g == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = m.G33
	if aH != du {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b7 + 1
	l = e
D:
	b8 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	b9 = 3
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	p = Fn5356(m, b+68, b9, dI+b9, ca<<25>>31+int32(uint32(ca)>>2)&7)
	a = m.M
	if p != 0 {
		goto aE
	}
	K = l
	L = e
	N = d
	O = 207
	goto l
E:
	if 1073741823 < aB {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	bI = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = ah
	d = ai
	J = aj
	goto m
ay:
	bF = 0
	bG = 206
	ag = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ag != 0 {
		goto aF
	}
	K = f
	L = bF
	N = 0
	O = bG
	goto l
az:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	bE = 0
	aB = bD
	ah = bE
	ai = f
	aj = bE
	goto E
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+112))
	if bH == 0 {
		K = f
		L = bF
		N = ag
		O = bG
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = di
	ah = -1
	ai = ag
	aj = bH
	goto E
g:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aG:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dq, b+60, int32(-2147483647), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if A != 0 {
		goto aH
	}
	n = g
	o = 208
	goto a
aA:
	bN = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bN != 0 {
		e = bN
		al = k
		goto aC
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto g
	}
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = Fn5359(m, bO, dn)
	a = m.M
	if do != 0 {
		goto aI
	}
	F = g
	G = d
	H = 206
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
	aF = aE
	goto C
aB:
	if bJ <= k {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bL {
		aF = aD
		goto C
	}
	bM = bL
	aE = aD
	goto B
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = m.Env.PyNumber_InPlaceAdd(m, dr, A)
	a = m.M
	if bV == 0 {
		F = g
		G = A
		H = 208
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	b2 = m.Env.PyObject_VectorcallMethod(m, dt, b+60, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if b2 != 0 {
		z = b
		P = g
		Q = b2
		goto Q
	}
	n = g
	o = 209
	goto a
aD:
	dv = m.G27
	if aH != dv {
		goto aK
	}
	dw = m.G27
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	am = dy
K:
	if am != 0 {
		l = am
		goto D
	}
	F = e
	G = d
	H = 207
	goto h
aK:
	dz = m.G25
	if aH == dz {
		dA = m.G25
		dB = *(*int32)(unsafe.Add(a, uint32(dA)+44))
		dC = m.T0[dB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		am = dC
		goto K
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[71])))
	dF = m.Env.PyObject_Format(m, e, dE)
	a = m.M
	am = dF
	goto K
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == dJ {
		goto aL
	}
	dK = m.G5
	if cd != dK {
		goto aM
	}
aL:
	dL = m.Env.PyNumber_InPlaceAdd(m, cd, p)
	a = m.M
	aI = dL
aN:
	if aI != 0 {
		goto aO
	}
	v = p
	w = e
	x = d
	y = 207
	goto d
aM:
	dM = Fn5357(m, b+108, p)
	a = m.M
	aI = dM
	goto aN
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cg {
		k = al
		g = e
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ch
	if ch != 0 {
		k = al
		g = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	k = al
	g = e
	goto n
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, am, bY, T, an, bZ, b0, d, u, ao, ap, b1, b2, b3, b4 int32
	var b5, aq, ar, U, b6, b7, b8, b9, V, as, ca, W, cb, v, at, au int32
	var cc, cd, ce, X, g, cf, cg, C, D, av, aw, ax, ay, w, r, az int32
	var aA, aB, ch, h, aC, aD, aE, aF, aG, aH, aI, aJ, aK, ci, i, aL int32
	var aM, j, cj, aN, aO, aP, c, ck, aQ, aR, k, aS, aT, aU, E, cl int32
	var aV, l, cm, F, Y, aW, aX, aY, aZ, s, x, a0, a1, Z, y, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, z, cn, aa, n, co, bb, ab, bc int32
	var ac, bd, cp, G, o, p, cq, cr, cs, ct, cu, cv, ad, H, cw, ae int32
	var q, cx, be, cy, bf, cz, cA, bg, cB, cC, cD, cE, af, I, bh, bi int32
	var bj, J, ag, bk, bl, bm, bn, bo, bp, cF, bq, cG, br, cH, cI, cJ int32
	var bs, cK, cL, cM, cN, t, bt, bu, bv, bw, cO, cP, bx, by, cQ, cR int32
	var K, cS, cT, cU, L, cV, bz, ah, ai, aj, A, e, bA, bB, bC, bD int32
	var cW, cX, cY, cZ, c0, ak, bE, bF, c1, al, bG, bH, bI, N, bJ, bK int32
	var O, bL, bM, P, bN, bO, bP, f, Q, bQ, bR, R, bS, bT, S, bU int32
	var bV, bW, B int32
	var c2 int64
	_, _, _ = b5, b9, cU
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	an = 0
	bZ = m.G1
	b0 = Fn7780(m, l3, l1+l2<<2, b+72, b+64, an, T, bZ+9263)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b0 < an {
		goto O
	}
	if d != 0 {
		goto P
	}
	ao = b + 72
Q:
	ap = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 9263
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, ap+96443, b+48)
	a = m.M
O:
	if d == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bW = m.G1
	Fn7703(m, bW+9240, 247, bW+2629)
	a = m.M
	B = 0
d:
	m.G0 = b + 96
	return B
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = f
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		B = f
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		B = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = f
	goto d
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bP = m.G1
	Fn7703(m, bP+9240, 250, bP+2629)
	a = m.M
	f = 0
	goto c
e:
	Fn7687(m, L)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7687(m, cV)
	a = m.M
	bz = m.G1
	Fn7703(m, bz+9240, 251, bz+2629)
	a = m.M
	Fn7795(m, z, b+84, b+92, b+88)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto k
	}
	e = Fn7736(m, c, A, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto k
	}
	cW = m.G26
	if e == cW {
		goto v
	}
	cX = m.G14
	if e == cX {
		goto v
	}
	cY = m.G5
	if e != cY {
		goto R
	}
v:
	cZ = m.G26
	ak = base.B2i32(e == cZ)
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if ak < 0 {
		goto k
	}
	if ak != 0 {
		goto T
	}
	c1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7725(m, c1, ah, ai, aj)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
k:
	Fn7798(m, z, o, G, p)
	a = m.M
	goto a
x:
	L = q
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 9263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29040
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, K+106331, b+16)
	a = m.M
	goto b
U:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	as = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ca, W, cb)
	a = m.M
	if v == V {
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	g = v
X:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto Y
	}
	w = g
	r = 0
	az = b + 76
	aA = -2147483648
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aB = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[77])))
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
aa:
	aD = m.Env.PyObject_Vectorcall(m, w, az, aA, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	if aD == aK {
		goto a
	}
	ci = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[78])))
	j = m.Env.X_PyType_Lookup(m, aL, aM)
	a = m.M
	if j == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if aN != 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
A:
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[79])))
	k = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if k == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+136))
	if aT != 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aV = aS
	l = k
ag:
	cm = m.G32
	if aV == cm {
		goto ah
	}
	s = 0
	x = l
	a0 = b + 76
	a1 = -2147483648
ai:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	y = Fn7697(m, x, a0, a1, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	if s == Z {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if y == a6 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aa = cn
aj:
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto ak
	}
	co = m.G5
	if n != co {
		goto al
	}
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bb != 0 {
		aa = bb
		goto aj
	}
	ab = 0
	G = ab
	o = ab
	p = ab
am:
	cq = m.G5
	if u != cq {
		goto an
	}
	cr = m.G1
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+67114)
	a = m.M
	L = 0
	goto e
r:
	if l2 != 0 {
		goto s
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 9263
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, U+96443, b)
	a = m.M
	goto b
P:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u != 0 {
		goto U
	}
	ao = b + 72 | 4
	goto Q
V:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, au, cd)
	a = m.M
	if ce != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto a
E:
	X = Fn7705(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		goto a
	}
	g = X
	goto X
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Y:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	w = D
	r = C
	az = b + 72
	aA = 1
	goto Z
ab:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, aM)
	a = m.M
	goto a
ac:
	aP = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, j, i, aL)
	a = m.M
	if aP == 0 {
		goto a
	}
	c = aP
	goto A
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ad:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto n
ae:
	E = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, k, i, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aV = cl
	l = E
	goto ag
ah:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	s = Y
	x = F
	a0 = b + 72
	a1 = 1
	goto ai
al:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd + 1
au:
	cp = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	o = ac
	p = cp
	goto am
an:
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = m.G9
	if cu != cv {
		goto av
	}
	ad = m.Env.PyDict_Copy(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		q = ad
		goto H
	}
	L = 0
	goto e
H:
	cx = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[81])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bf == 0 {
		goto aw
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+14034)
	a = m.M
	if cA != 0 {
		goto I
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		I = bg
		goto J
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto I
	}
	cC = m.G1
	cD = m.G24
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+53150)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cw = m.G9
	ae = Fn7697(m, cw, b+76, -2147483647, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae == H {
		L = H
		goto e
	}
	q = ae
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(z)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = G
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	if J == ag {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	cF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[82])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if br != 0 {
		goto ax
	}
	cH = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	t = cH
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if t == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		f = I
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		f = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = I
	goto c
aw:
	af = m.Env.PyObject_Call(m, d, be, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		goto x
	}
	I = af
	goto J
ax:
	cI = m.G1
	cJ = m.Env.Py_EnterRecursiveCall(m, cI+14034)
	a = m.M
	if cJ != 0 {
		goto N
	}
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bs != 0 {
		t = bs
		goto L
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK != 0 {
		goto N
	}
	cL = m.G1
	cM = m.G24
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetString(m, cN, cL+53150)
	a = m.M
N:
	t = 0
	goto L
T:
	Fn7687(m, ah)
	a = m.M
	Fn7687(m, ai)
	a = m.M
	Fn7687(m, aj)
	a = m.M
	Fn7798(m, z, o, G, p)
	a = m.M
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		f = bG
		goto c
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	f = bI
	goto c
R:
	c0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ak = c0
	goto S
}
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, ad, b2, z, ae, P, af, Q, ag, b3, b4, R, ah, S, ai int32
	var A, b5, b6, b7, b8, b9, aj, T, U, ak, ca, al, am, V, p, q int32
	var cb, cc, cd, ce, an, cf, ao, ap, d, cg, aq, ch, ci, ar, as, at int32
	var cj, W, ck, t, au, av, cl, cm, cn, aw, k, co, ax, cp, ay, cq int32
	var cr, h, az, aA, cs, aB, ct, aC, cu, cv, aD, cw, cx, cy, cz, aE int32
	var aF, j, aG, aH, aI, aJ, cA, cB, c, aK, X, aL, aM, aN, cC, cD int32
	var cE, cF, aO, aP, aQ, aR, cG, cH, l, aS, aT, aU, B, aV, cI, aW int32
	var aX, n, cJ, cK, aY, aZ, a0, a1, a2, cL, Y, cM, u, a3, a4, cN int32
	var cO, cP, a5, o, a6, cQ, v, cR, cS, cT, cU, cV, g, a7, a8, a9 int32
	var ba, cW, cX, bb, bc, w, bd, be, bf, bg, bh, Z, bi, aa, bj, i int32
	var cY, bk, cZ, bl, c0, c1, bm, C, bn, c2, bo, c3, bp, c4, c5, c6 int32
	var c7, bq, c8, br, c9, bs, da, db, dc, dd, bt, de, bu, df, bv, dg int32
	var dh, di, dj, bw, dk, bx, dl, by, dm, dn, do, dp, bz, dq, bA, dr int32
	var bB, ds, dt, du, dv, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var ab, D, E, F, bN, bO, G, H, I, e, f, bP, r, s, bQ, bR int32
	var J, bS, bT, K, bU, bV, x, L, dw, dx, dy, N, bW, bX, O, bY int32
	var bZ, b0, y int32
	var dz, ac int64
	_, _, _ = b7, cJ, dy
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	dz = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+106331, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	b0 = m.G1
	Fn7830(m, b0+82544, 171, b0+2662)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29040
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, L+106331, b+32)
	a = m.M
	goto d
K:
	x = p + 2
	goto b
L:
	x = p + 3
	goto b
g:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aq == 0 {
		goto M
	}
	ch = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, ap)
	a = m.M
	ar = ch
N:
	as = 0
	if as <= ar {
		goto O
	}
	e = 172
	f = 0
a:
	bP = m.G1
	Fn7830(m, bP+82544, e, bP+2662)
	a = m.M
	r = f
	s = as
r:
	if r == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		y = s
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		y = s
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		y = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = s
	goto f
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if ca == 0 {
		x = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Q
	}
	V = al
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 72 + V<<2
R:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb == 0 {
		x = p
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cc != 0 {
		goto S
	}
	x = p + 1
	goto b
H:
	b8 = m.G1
	b9 = Fn7962(m, l3, ae, b+56, b+72, l2, z, b8+86808)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto s
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	b3 = m.G1
	b4 = Fn7962(m, l3, ae, b+56, b+72, l2, z, b3+86808)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
S:
	cd = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cd == 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ce == 0 {
		goto L
	}
	an = p + 4
	if an != 2 {
		p = an
		q = q + 16
		goto R
	}
	goto g
M:
	ci = m.Env.PyObject_SetAttr(m, d, ao, ap)
	a = m.M
	ar = ci
	goto N
O:
	at = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[86])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[87])))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, W, ck)
	a = m.M
	if t == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		k = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
	k = t
t:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[88])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto Y
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	h = cq
Z:
	if h != 0 {
		goto aa
	}
	D = k
	E = 173
	F = 0
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		e = E
		f = F
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		e = E
		f = F
		goto a
	}
	G = D
	H = E
	I = F
l:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = H
	f = I
	goto a
h:
	e = 173
	f = 0
	goto a
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, av, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn7833(m, W)
	a = m.M
	if aw == 0 {
		goto h
	}
	k = aw
	goto t
Y:
	cr = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	h = cr
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if aC == 0 {
		goto ad
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+14034)
	a = m.M
	if cv != 0 {
		goto m
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, h, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto m
	}
	cx = m.G1
	cy = m.G24
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+53150)
	a = m.M
m:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	bM = 173
	ab = 0
	if bL == ab {
		G = h
		H = bM
		I = ab
		goto l
	}
	e = bM
	f = ab
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
ae:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	X = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		aM = X
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if c == 0 {
		goto h
	}
	cC = m.G26
	if c == cC {
		goto x
	}
	cD = m.G14
	if c == cD {
		goto x
	}
	cE = m.G5
	if c != cE {
		goto ag
	}
x:
	cF = m.G26
	aP = base.B2i32(c == cF)
ah:
	if aP == 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
aj:
	aR = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if l != 0 {
		goto ak
	}
	e = 176
	f = c
	goto a
ad:
	aE = 0
	aF = m.Env.PyObject_Call(m, h, aB, aE)
	a = m.M
	if aF == aE {
		goto m
	}
	j = aF
	goto v
ag:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto ah
	}
	e = 178
	f = c
	goto a
al:
	if Z <= 1073741823 {
		goto am
	}
	e = 175
	f = c
	goto a
c:
	cY = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[93])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bl == 0 {
		goto an
	}
	c0 = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, d, bk, i)
	a = m.M
	bm = c0
ao:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm < 0 {
		goto ap
	}
	if 1073741823 < C {
		goto z
	}
	bn = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	c2 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[94])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bp == 0 {
		goto aq
	}
	c4 = m.G5
	c5 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, bo, c4)
	a = m.M
	bq = c5
ar:
	if 0 <= bq {
		goto as
	}
	e = 181
	f = c
	goto a
A:
	if 1073741823 < aa {
		goto B
	}
	bj = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	i = bi
	goto c
at:
	bh = m.Env.PyFrozenSet_New(m, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh == 0 {
		goto al
	}
	bi = bh
	aa = Z
	goto A
o:
	bd = 176
	be = m.G1
	Fn7830(m, be+36746, bd, be+2662)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	D = l
	E = bd
	F = c
	goto ab
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
au:
	cQ = m.G2
	v = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	g = Fn7975(m, cR, cQ+4486, cS, o, cT, cU, cV)
	a = m.M
	if g == 0 {
		w = o
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G45
	if cW != cX {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		i = g
		goto c
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	bi = g
	aa = bc
	goto A
ai:
	a2 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[100])))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cL, Y, cM)
	a = m.M
	if u == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		i = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
	i = u
	goto c
ak:
	aU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[101])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[102])))
	if aV < 1 {
		goto aw
	}
	cI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cI == 28 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[102]))) = aX
		n = *(*int32)(unsafe.Add(a, uint32(aW+974100+aX<<2)+1876))
		*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = ac
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ac
		*(*int64)(unsafe.Add(a, uint32(n))) = ac
		cJ = m.Env.PyObject_Init(m, n, B)
		a = m.M
		m.Env.PyObject_GC_Track(m, n)
		a = m.M
		o = n
		goto D
	}
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aY = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aY != 0 {
		o = aY
		goto D
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		w = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	w = a1
	goto o
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto G
	}
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a4, cO)
	a = m.M
	if cP != 0 {
		goto ax
	}
	e = 179
	f = c
	goto a
G:
	a5 = Fn7833(m, Y)
	a = m.M
	if a5 != 0 {
		i = a5
		goto c
	}
	e = 179
	f = c
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
an:
	c1 = m.Env.PyObject_SetAttr(m, d, bk, i)
	a = m.M
	bm = c1
	goto ao
ap:
	if C <= 1073741823 {
		goto ay
	}
	e = 174
	f = c
	goto a
aq:
	c6 = m.G5
	c7 = m.Env.PyObject_SetAttr(m, d, bo, c6)
	a = m.M
	bq = c7
	goto ar
as:
	c8 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[103])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bs == 0 {
		goto az
	}
	da = m.G5
	db = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, da)
	a = m.M
	bt = db
aA:
	if 0 <= bt {
		goto aB
	}
	e = 182
	f = c
	goto a
az:
	dc = m.G5
	dd = m.Env.PyObject_SetAttr(m, d, br, dc)
	a = m.M
	bt = dd
	goto aA
aB:
	de = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[104])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bv == 0 {
		goto aC
	}
	dg = m.G5
	dh = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, d, bu, dg)
	a = m.M
	bw = dh
aD:
	if 0 <= bw {
		goto aE
	}
	e = 183
	f = c
	goto a
aC:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, d, bu, di)
	a = m.M
	bw = dj
	goto aD
aE:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if by == 0 {
		goto aF
	}
	dm = m.G5
	dn = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, dm)
	a = m.M
	bz = dn
aG:
	if 0 <= bz {
		goto aH
	}
	e = 184
	f = c
	goto a
aF:
	do = m.G5
	dp = m.Env.PyObject_SetAttr(m, d, bx, do)
	a = m.M
	bz = dp
	goto aG
aH:
	dq = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[106])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bB == 0 {
		goto aI
	}
	ds = m.G5
	dt = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, d, bA, ds)
	a = m.M
	bC = dt
aJ:
	if 0 <= bC {
		goto aK
	}
	e = 185
	f = c
	goto a
aI:
	du = m.G5
	dv = m.Env.PyObject_SetAttr(m, d, bA, du)
	a = m.M
	bC = dv
	goto aJ
aK:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = c
		s = bD
		goto r
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = c
	s = bF
	goto r
ay:
	bG = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	bH = 174
	if bG == 0 {
		G = i
		H = bH
		I = c
		goto l
	}
	e = bH
	f = c
	goto a
am:
	bI = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	bJ = 175
	if bI != 0 {
		e = bJ
		f = c
		goto a
	}
	G = g
	H = bJ
	I = c
	goto l
}
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, az, cv, S, aA, ae, aB, af, aC, cw, cx, ag, aD, ah, aE int32
	var T, cy, cz, cA, cB, cC, aF, ai, aj, aG, cD, aH, aI, ak, z, A int32
	var cE, cF, cG, cH, aJ, aK, h, c, cI, al, cJ, H, aL, aM, cK, cL int32
	var cM, aN, o, cN, aO, cO, aP, cP, cQ, w, aQ, aR, aS, aT, aU, aV int32
	var cR, cS, am, an, aW, aX, aY, aZ, a0, B, I, a1, a2, a3, a4, a5 int32
	var a6, a7, cT, cU, cV, cW, a8, cX, a9, cY, cZ, x, c0, ba, U, c1 int32
	var c2, c3, bb, e, bc, bd, c4, be, bf, V, c5, c6, c7, bg, i, c8 int32
	var bh, ao, c9, bi, da, db, s, ap, bj, bk, bl, bm, dc, W, dd, de int32
	var df, bn, t, bo, bp, aq, dg, dh, di, bq, br, dj, dk, dl, ar, as int32
	var at, au, bs, J, bt, bu, bv, bw, bx, by, dm, dn, K, bz, bA, bB int32
	var bC, bD, bE, bF, do, bG, dp, bH, dq, dr, d, bI, bJ, ds, dt, j int32
	var bK, bL, C, bM, bN, bO, du, dv, bP, bQ, bR, dw, av, X, bS, f int32
	var dx, bT, dy, dz, aw, bU, dA, dB, dC, dD, ax, bV, Y, bW, bX, bY int32
	var bZ, u, p, q, r, b0, b1, ay, b2, b3, b4, b5, y, D, E, F int32
	var G, b6, b7, L, N, O, P, b8, b9, ca, cb, cc, cd, k, l, n int32
	var ce, cf, cg, ch, ci, cj, g, ck, v, Z, cl, cm, aa, cn, co, Q int32
	var ab, dE, dF, dG, ac, cp, cq, ad, cr, cs, ct, R int32
	var dH int64
	_, _ = cA, dG
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	dH = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto p
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto q
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29040
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+106331, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ct = m.G1
	Fn8569(m, ct+14394, 335, ct+1614)
	a = m.M
	R = 0
g:
	m.G0 = b + 112
	return R
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 14413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29040
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ab+106331, b+32)
	a = m.M
	goto e
T:
	Q = z + 2
	goto d
U:
	Q = z + 3
	goto d
h:
	aK = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[110])))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cI, al, cJ)
	a = m.M
	if H == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aL {
		o = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
	o = H
r:
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[111])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aP == 0 {
		goto W
	}
	cP = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	w = cP
X:
	if w != 0 {
		goto Y
	}
	bj = o
	bk = 0
	bl = 342
Z:
	bm = 0
	y = bj
	D = bm
	E = bm
	F = bk
	G = bl
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if F == 0 {
		k = D
		l = E
		n = G
		goto b
	}
	L = D
	N = E
	O = F
	P = G
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		k = L
		l = N
		n = P
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		k = L
		l = N
		n = P
		goto b
	}
	ca = L
	cb = N
	cc = O
	cd = P
aa:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	k = ca
	l = cb
	n = cd
b:
	if l == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		g = n
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		g = n
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		g = n
		goto a
	}
	ci = k
	cj = n
ab:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	g = cj
a:
	ck = m.G1
	Fn8569(m, ck+14394, g, ck+1614)
	a = m.M
	v = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		R = v
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		R = v
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		R = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	R = v
	goto g
u:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 64 + l2<<2
	aG = aF
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cD == 0 {
		Q = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ak
	A = b + 64 + ak<<2
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if cE == 0 {
		Q = z
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cF != 0 {
		goto af
	}
	Q = z + 1
	goto d
Q:
	cB = m.G1
	cC = Fn8670(m, l3, aA, b+80, b+64, l2, S, cB+14413)
	a = m.M
	if cC < 0 {
		goto e
	}
	goto u
p:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cw = m.G1
	cx = Fn8670(m, l3, aA, b+80, b+64, l2, S, cw+14413)
	a = m.M
	if cx < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto q
af:
	cG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cG == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cH == 0 {
		goto U
	}
	aJ = z + 4
	if aJ != 2 {
		z = aJ
		A = A + 16
		goto ae
	}
	goto h
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto v
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aM, cL)
	a = m.M
	if cM != 0 {
		goto ak
	}
	g = 342
	goto a
v:
	aN = Fn8565(m, al)
	a = m.M
	if aN != 0 {
		o = aN
		goto r
	}
	g = 342
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
W:
	cQ = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	w = cQ
	goto X
w:
	b5 = 0
	y = x
	D = b5
	E = ba
	F = b5
	G = 346
	goto i
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	ay = 0
	if q == ay {
		k = ay
		l = p
		n = r
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		k = ay
		l = p
		n = r
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = 0
	if b3 != 0 {
		k = b4
		l = p
		n = r
		goto b
	}
	ca = b4
	cb = p
	cc = q
	cd = r
	goto aa
al:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G13
	if du != dv {
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP <= 1073741823 {
		goto an
	}
	f = j
n:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bT == 0 {
		goto ao
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+14034)
	a = m.M
	if dz == 0 {
		goto ap
	}
	u = d
	p = 0
	q = f
	r = C
	goto c
y:
	bO = 0
	u = bM
	p = bO
	q = bO
	r = bN
	goto c
z:
	do = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[112])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bH == 0 {
		goto aq
	}
	dq = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	d = dq
ar:
	if d != 0 {
		goto as
	}
	g = 347
	goto a
at:
	dc = m.G1
	W = m.Env.PyObject_Str(m, s)
	a = m.M
	if W != 0 {
		goto au
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aS = m.Env.PyObject_IsInstance(m, h, w)
	a = m.M
	if aS == -1 {
		bM = w
		bN = 342
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aS == 0 {
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G32
	if cR == cS {
		goto ax
	}
	a0 = b + 84
	B = 0
	I = c
	a1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	a2 = Fn8555(m, I, a0, a1)
	a = m.M
	if B == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if a2 != 0 {
		v = a2
		goto j
	}
	g = 343
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G25
	if a7 == cT {
		goto z
	}
	cU = m.G25
	cV = m.Env.PyType_IsSubtype(m, a7, cU)
	a = m.M
	if cV != 0 {
		goto z
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[113])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto az
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = cY
aA:
	if x != 0 {
		goto aB
	}
	g = 346
	goto a
ax:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a0 = b + 80
	B = an
	I = am
	a1 = 2
	goto ay
az:
	cZ = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = cZ
	goto aA
aB:
	c0 = m.G1
	ba = 0
	U = m.Env.PyObject_Str(m, x)
	a = m.M
	if U == ba {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[114])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c3 = m.G33
	if c2 == c3 {
		e = U
		goto aE
	}
	bb = Fn8706(m, U, c1)
	a = m.M
	if bb == 0 {
		goto w
	}
	e = bb
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c4 = m.G1
	be = 0
	bf = 346
	V = m.Env.PyObject_Repr(m, h)
	a = m.M
	if V == 0 {
		L = be
		N = 0
		O = e
		P = bf
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[114])))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c7 = m.G33
	if c6 == c7 {
		i = V
		goto F
	}
	bg = Fn8706(m, V, c5)
	a = m.M
	if bg != 0 {
		i = bg
		goto F
	}
	L = be
	N = 0
	O = e
	P = bf
	goto t
F:
	c8 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bi == 0 {
		goto aF
	}
	da = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ao, bh)
	a = m.M
	s = da
aG:
	ap = 346
	if s != 0 {
		goto at
	}
	bj = i
	bk = e
	bl = ap
	goto Z
aF:
	db = m.Env.PyObject_GetAttr(m, ao, bh)
	a = m.M
	s = db
	goto aG
au:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = m.G33
	if de == df {
		t = W
		goto G
	}
	bn = Fn8706(m, W, dd)
	a = m.M
	if bn != 0 {
		t = bn
		goto G
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
G:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	aq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = 25
	as = 31
	at = 2
	au = 7
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = Fn8707(m, b+80, 6, dj+dk+dl+40, br<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(br)>>(uint(at)%32))&au|(bq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bq)>>(uint(at)%32))&au)|(bs<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bs)>>(uint(at)%32))&au))
	a = m.M
	if J == 0 {
		y = i
		D = t
		E = 0
		F = e
		G = 345
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	K = Fn8555(m, dn, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	bB = 345
	if K == 0 {
		g = bB
		goto a
	}
	bC = 0
	Fn8601(m, K, bC, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		g = bB
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	bF = 345
	if bE != 0 {
		g = bF
		goto a
	}
	ci = K
	cj = bF
	goto ab
aq:
	dr = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	d = dr
	goto ar
as:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
aH:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	j = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = 347
	if j != 0 {
		goto al
	}
	bM = d
	bN = C
	goto y
N:
	if 1073741823 < av {
		f = X
		goto n
	}
	bS = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		f = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = X
	goto n
am:
	bR = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if bR != 0 {
		goto aI
	}
	u = d
	p = j
	q = 0
	r = C
	goto c
an:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	av = bQ
	X = j
	goto N
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	av = dw
	X = bR
	goto N
O:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		v = Y
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		v = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = Y
	goto j
ao:
	ax = 0
	bV = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if bV == ax {
		u = d
		p = ax
		q = f
		r = C
		goto c
	}
	Y = bV
	goto O
ap:
	aw = 0
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, d, f, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		Y = bU
		goto O
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		u = d
		p = aw
		q = f
		r = C
		goto c
	}
	dB = m.G1
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+53150)
	a = m.M
	u = d
	p = aw
	q = f
	r = C
	goto c
}
func Fn9111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b3, b, d, Q, ad, b4, b5, b6, b7, ae, af, k, b8, ag, ah int32
	var ai, c, aj, b9, ak, al, am, l, an, ao, ap, B, ca, n, aq, cb int32
	var C, D, ar, as, at, au, x, s, av, aw, ax, y, ay, az, aA, aB int32
	var aC, aD, aE, E, cc, R, o, cd, aF, S, aG, T, aH, ce, e, p int32
	var f, U, aI, cf, cg, ch, ci, aJ, cj, ck, cl, cm, aK, cn, co, cp int32
	var F, i, V, aL, cq, aM, aN, W, aO, cr, cs, z, aP, ct, G, cu int32
	var aQ, cv, cw, X, aR, cx, cy, cz, aS, aT, aU, cA, cB, cC, cD, cE int32
	var cF, cG, cH, aV, aW, cI, Y, aX, cJ, cK, aY, H, aZ, a0, cL, Z int32
	var a1, cM, cN, a2, I, a3, a4, cO, a5, cP, J, cQ, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, cR, be, cS, bf, cT, cU, cV, bg, cW, cX, cY, cZ int32
	var t, bh, bi, bj, bk, c0, c1, aa, bl, bm, c2, c3, bn, bo, q, bp int32
	var u, j, v, w, c4, bq, c5, c6, c7, br, c8, c9, da, db, h, bs int32
	var bt, bu, bv, dc, dd, de, df, dg, ab, bw, bx, dh, K, r, by, L int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, N, bM, bN int32
	var bO, bP, bQ, bR, bS, g, O, bT, bU, P, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ac int32
	_, _, _, _, _, _ = b6, ch, cl, cp, cz, cE
	A = 0
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if Q != 0 {
		goto P
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 55364
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, ad+67398, b)
	a = m.M
	g = A
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	bZ = m.G1
	Fn8845(m, bZ+44736, 727, bZ+1770)
	a = m.M
	ac = 0
y:
	m.G0 = b + 112
	return ac
b:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		ac = b0
		goto y
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	ac = b2
	goto y
P:
	b7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[119])))
	k = m.Env.X_PyType_Lookup(m, ae, af)
	a = m.M
	if k == 0 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b8)+136))
	if ag != 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		c = k
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	c = k
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	b9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+48))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[120])))
	l = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if l == aj {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	n = l
	aq = an
V:
	cb = m.G32
	if aq == cb {
		goto W
	}
	x = n
	s = 0
	av = b + 92
	aw = -2147483648
X:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	y = Fn8833(m, x, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if s == ax {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if y == aC {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = cc
Y:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto Z
	}
	cd = m.G5
	if o != cd {
		goto aa
	}
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aF != 0 {
		R = aF
		goto Y
	}
	S = 0
	e = S
	p = S
	f = S
ab:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if U != 0 {
		goto ac
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 71862
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aI+67398, b+16)
	a = m.M
	q = 728
c:
	bp = m.G1
	Fn8845(m, bp+44736, q, bp+1770)
	a = m.M
	Fn9057(m, E, b+108, b+100, b+104)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	w = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if w == 0 {
		r = j
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if bq != 0 {
		goto ad
	}
	c5 = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	h = c5
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if h == 0 {
		r = j
		goto i
	}
	dc = m.G26
	if h == dc {
		goto F
	}
	dd = m.G14
	if h == dd {
		goto F
	}
	de = m.G5
	if h != de {
		goto ae
	}
F:
	df = m.G26
	ab = base.B2i32(h == df)
af:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if ab < 0 {
		r = j
		goto i
	}
	if ab != 0 {
		goto ag
	}
	dh = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8854(m, dh, u, j, v)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	r = K
i:
	by = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	if L == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == 0 {
		g = r
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		g = r
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto a
H:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto b
l:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		q = F
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		q = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = F
	goto c
m:
	g = 0
	goto a
Q:
	c2 = m.G4
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetObject(m, c3, af)
	a = m.M
	goto m
R:
	ai = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, k, Q, ae)
	a = m.M
	if ai == 0 {
		goto m
	}
	c = ai
	goto z
h:
	aa = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = aa
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		g = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aa
	goto a
S:
	c0 = m.G4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetObject(m, c1, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto h
T:
	B = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, ak, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = B
	aq = ca
	goto V
W:
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
ah:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto I
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	x = D
	s = C
	av = b + 88
	aw = 1
	goto X
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
aj:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
ak:
	ce = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	e = ce
	p = o
	f = T
	goto ab
ac:
	ci = m.G5
	if U == ci {
		aJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 44800
		cj = m.G4
		ck = *(*int32)(unsafe.Add(a, uint32(cj)))
		cl = m.Env.PyErr_Format(m, ck, aJ+106591, b+32)
		a = m.M
		q = 728
		goto c
	}
	m.Env.PyDict_Clear(m, U)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cm == 0 {
		aK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 8979
		cn = m.G17
		co = *(*int32)(unsafe.Add(a, uint32(cn)))
		cp = m.Env.PyErr_Format(m, co, aK+67398, b+48)
		a = m.M
		q = 729
		goto c
	}
	F = 729
	i = m.Env.PyList_New(m, int32(4))
	a = m.M
	if i == 0 {
		q = F
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		aM = V
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aM = cq
al:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	W = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		z = aN
		aP = W
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	z = cr
	aP = cs
am:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aP
	ct = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	if G < 1073741824 {
		goto an
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cu
J:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cw
	X = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if X != 0 {
		goto ao
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR + 8979
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aR+67398, b+64)
	a = m.M
	goto l
an:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G + 1
	if G == 1073741823 {
		goto J
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = G + 2
	goto J
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aT == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU != 0 {
		goto aq
	}
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = m.G1
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+10588, b+80)
	a = m.M
	goto l
aq:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[121])))
	cH = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, X, cG, i)
	a = m.M
	if cH < 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cI = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[122])))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		aY = Y
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[122])))
	aY = cK
ar:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aY
	if H == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	cL = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[122])))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a1 {
		a2 = Z
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[122])))
	a2 = cN
as:
	I = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a2
	if I == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	cO = m.G14
	a5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a5 {
		goto at
	}
	cP = m.G14
	*(*int32)(unsafe.Add(a, uint32(cP))) = a5 + 1
at:
	J = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cQ
	if J == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[123])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+64))
	if bf != 0 {
		goto au
	}
	cT = m.Env.PyObject_Call(m, c, be, int32(0))
	a = m.M
	t = cT
L:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if t == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto b
	}
	bS = t
	goto H
au:
	cU = m.G1
	cV = m.Env.Py_EnterRecursiveCall(m, cU+14034)
	a = m.M
	if cV != 0 {
		goto N
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		t = bg
		goto L
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW != 0 {
		goto N
	}
	cX = m.G1
	cY = m.G24
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetString(m, cZ, cX+53150)
	a = m.M
N:
	t = 0
	goto L
ag:
	if u == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(E)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = p
	if N == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto b
	}
	bS = e
	goto H
ad:
	c6 = m.G1
	c7 = m.Env.Py_EnterRecursiveCall(m, c6+14034)
	a = m.M
	if c7 != 0 {
		goto O
	}
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if br != 0 {
		h = br
		goto C
	}
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		goto O
	}
	c9 = m.G1
	da = m.G24
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+53150)
	a = m.M
O:
	h = 0
	goto C
ae:
	dg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ab = dg
	goto af
}
func Fn9367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b2, b, L, N, O, an, P, ao, Q, ap, R, aq, S, ar, b3 int32
	var b4, b5, b6, as, b7, b8, b9, T, ca, U, cb, V, cc, W, at, au int32
	var X, av, Y, aw, Z, ax, aa, ay, cd, az, ce, cf, o, cg, aA, aB int32
	var ch, ci, cj, ck, aC, aD, d, cl, cm, cn, aE, aF, co, aG, cp, ab int32
	var cq, p, aH, aI, cr, cs, ct, aJ, cu, ac, cv, q, aK, aL, cw, cx int32
	var cy, aM, h, cz, cA, ad, ae, aN, aO, aP, aQ, aR, k, r, aS, f int32
	var aT, aU, aV, aW, cB, cC, cD, cE, aX, aY, aZ, a0, af, a1, cF, e int32
	var a2, cG, ag, cH, s, a3, a4, cI, cJ, cK, a5, i, cL, cM, ah, ai int32
	var a6, a7, a8, a9, l, t, ba, bb, u, bc, bd, be, bf, cN, cO, aj int32
	var ak, bg, bh, bi, bj, v, n, bk, bl, g, bm, bn, bo, bp, bq, br int32
	var cP, cQ, cR, cS, bs, x, y, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, al, bD, cT, bE, c, bF, j, z, bG, bH, A, bI, bJ, B, bK int32
	var bL, C, bM, bN, D, bO, bP, E, F, cU, cV, cW, G, bQ, bR, H int32
	var bS, bT, I, bU, bV, J, bW, bX, K, bY, bZ, b0, w int32
	var b1, cX, cY, cZ int64
	_, _, _ = cg, cj, cW
	am = 0
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	L = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == am {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98134
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	cg = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aA = o + 7696
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto Z
	}
	aB = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, o+106331, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	b0 = m.G1
	Fn9189(m, b0+98129, 141, b0+3054)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 98134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, F+106331, b+32)
	a = m.M
	goto f
b:
	ck = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ck == d {
		goto z
	}
	cl = m.G14
	if d == cl {
		goto z
	}
	cm = m.G5
	if d != cm {
		goto ab
	}
z:
	cn = m.G26
	aF = base.B2i32(d == cn)
ac:
	co = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[127])))
	if aF == 0 {
		goto ad
	}
	cp = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ab, cq)
	a = m.M
	if p == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		e = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	e = p
A:
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[127])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[130])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if s == 0 {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		i = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a3 + 1
	i = s
B:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ag
	}
	l = 0
	t = i
	ba = b + 68
	bb = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	u = Fn9182(m, t, ba, bb)
	a = m.M
	if l == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if u == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G32
	if cN == cO {
		goto ai
	}
	v = e
	n = 0
	bk = b + 68
	bl = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn9182(m, v, bk, bl)
	a = m.M
	if n == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if g != 0 {
		goto ak
	}
	c = 143
a:
	bF = m.G1
	Fn9189(m, bF+98129, c, bF+3054)
	a = m.M
	j = 0
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		w = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		w = j
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
t:
	switch l2 + -4 {
	case 0:
		au = 1
		goto F
	case 1:
		goto al
	default:
		goto W
	}
u:
	b3 = m.G1
	b4 = Fn9340(m, l3, l1+l2<<2, b+64, b+96, l2, N, b3+98134)
	a = m.M
	if b4 < 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b5 != 0 {
		goto am
	}
	b6 = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < as {
		goto an
	}
	b7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b7))) = as + 1
an:
	b8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
am:
	if 3 < uint32(l2) {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b9 != 0 {
		goto ao
	}
	E = l2
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto x
V:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto y
ao:
	T = l2 + 1
	if T == 4 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if ca == 0 {
		E = T
		goto e
	}
	U = l2 + 2
	if U == 4 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if cb == 0 {
		E = U
		goto e
	}
	V = l2 + 3
	if V == 4 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if cc == 0 {
		E = V
		goto e
	}
	goto b
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if au == 0 {
		goto b
	}
	cd = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < az {
		goto ay
	}
	ce = m.G14
	*(*int32)(unsafe.Add(a, uint32(ce))) = az + 1
ay:
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	goto b
al:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	au = 0
	goto F
X:
	aA = o + 8377
	goto Y
Z:
	aB = 4
	goto aa
ab:
	aE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto ac
	}
	c = 142
	goto a
G:
	bE = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bE != 0 {
		j = bE
		goto n
	}
	c = 150
	goto a
H:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bA == 0 {
		goto G
	}
	al = m.Env.PyList_New(m, int32(1))
	a = m.M
	if al != 0 {
		goto aA
	}
	c = 144
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c = bz
	goto a
l:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv <= 1073741823 {
		goto aB
	}
	c = 143
	goto a
K:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		c = y
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu == 0 {
		by = x
		bz = y
		goto J
	}
	c = y
	goto a
ad:
	cu = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cv)
	a = m.M
	if q == 0 {
		goto aC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		h = q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	h = q
L:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = m.G32
	if cz == cA {
		goto aD
	}
	aR = b + 68
	k = 0
	r = h
	aS = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn9182(m, r, aR, aS)
	a = m.M
	if k == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto M
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	if f != 0 {
		goto aF
	}
	c = 148
	goto a
ae:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto N
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aI, cs)
	a = m.M
	if ct != 0 {
		goto aG
	}
	c = 143
	goto a
N:
	aJ = Fn9196(m, ab)
	a = m.M
	if aJ != 0 {
		e = aJ
		goto A
	}
	c = 143
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aC:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto O
	}
	cw = m.G20
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy != 0 {
		goto aH
	}
	c = 148
	goto a
O:
	aM = Fn9196(m, ac)
	a = m.M
	if aM != 0 {
		h = aM
		goto L
	}
	c = 148
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto P
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	aR = b + 64
	k = ae
	r = ad
	aS = 3
	goto aE
aF:
	cB = m.G26
	if f == cB {
		goto Q
	}
	cC = m.G14
	if f == cC {
		goto Q
	}
	cD = m.G5
	if f != cD {
		goto aK
	}
Q:
	cE = m.G26
	aY = base.B2i32(f == cE)
aL:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aY == 0 {
		goto G
	}
	af = m.Env.PyList_New(m, int32(1))
	a = m.M
	if af != 0 {
		goto aM
	}
	c = 149
	goto a
aK:
	aX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto aL
	}
	x = f
	y = 148
	goto K
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d
	j = af
	goto n
af:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aO
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a4, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a5 = Fn9196(m, ag)
	a = m.M
	if a5 == 0 {
		goto l
	}
	i = a5
	goto B
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aP:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aQ:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto S
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	l = ai
	t = ah
	ba = b + 64
	bb = 3
	goto ah
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg + 1
aR:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	v = aj
	n = ak
	bk = b + 64
	bl = 3
	goto aj
ak:
	cP = m.G26
	if g == cP {
		goto U
	}
	cQ = m.G14
	if g == cQ {
		goto U
	}
	cR = m.G5
	if g != cR {
		goto aT
	}
U:
	cS = m.G26
	bA = base.B2i32(g == cS)
	goto H
aT:
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bs {
		bA = bs
		goto H
	}
	x = g
	y = 143
	goto K
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	bx = 143
	if bw != 0 {
		c = bx
		goto a
	}
	by = e
	bz = bx
	goto J
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = d
	j = al
	goto n
}
func Fn10980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aF, ci, O, aG, af, aH, ag, aI, ah, cj, ck, ai, aJ, aj int32
	var aK, P, cl, cm, cn, ak, co, cp, aL, al, am, aM, cq, aN, aO, an int32
	var y, z, cr, cs, ct, cu, aP, c, j, ao, cv, cw, cx, cy, aQ, aR int32
	var ap, cz, cA, cB, cC, B, aq, aS, aT, aU, C, cD, ar, p, cE, aV int32
	var as, aW, at, aX, cF, au, f, g, D, aY, av, cG, aZ, aw, cH, a0 int32
	var q, a1, cI, cJ, A, a2, a3, a4, a5, cK, cL, r, a6, a7, a8, a9 int32
	var e, Q, ba, bb, bc, E, bd, be, bf, R, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, cM, cN, cO, cP, cQ, bs, bt, bu, bv, bw int32
	var cR, S, s, k, cS, bx, cT, cU, cV, cW, cX, ax, by, ay, bz, cY int32
	var bA, az, bB, cZ, c0, aA, T, c1, aB, c2, F, bC, bD, c3, c4, c5 int32
	var bE, h, c6, c7, G, H, bF, bG, aC, aD, bH, bI, l, t, U, V int32
	var bJ, I, bK, bL, bM, bN, W, bO, c8, bP, bQ, d, bR, X, bS, bT int32
	var bU, bV, bW, bX, n, Y, bY, bZ, b0, b1, i, Z, b2, b3, J, aa int32
	var b4, b5, b6, aE, b7, u, v, w, b8, b9, x, o, ab, ca, cb, K int32
	var ac, c9, da, db, ad, cc, cd, ae, ce, cf, cg, L, N int32
	var dc int64
	_, _, _ = cn, cQ, db
	ch = m.G0
	b = ch - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	if l3 == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto x
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 69484
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 29040
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, P+106331, b+16)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cg = m.G1
	Fn10725(m, cg+69452, 451, cg+3421)
	a = m.M
	L = 0
	N = b
h:
	m.G0 = N + 112
	return L
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 69484
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 29040
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ac+106331, b+48)
	a = m.M
	goto f
T:
	K = y + 2
	goto c
U:
	K = y + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	cv = m.G26
	if j == cv {
		goto z
	}
	cw = m.G14
	if j == cw {
		goto z
	}
	cx = m.G5
	if j != cx {
		goto V
	}
z:
	cy = m.G26
	aR = base.B2i32(j == cy)
W:
	if aR != 0 {
		goto X
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	B = Fn10717(m, cC, b+76, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if B != 0 {
		goto Y
	}
	J = 463
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	b6 = m.G1
	Fn10725(m, b6+69452, J, b6+3421)
	a = m.M
	aE = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == aE {
		x = aE
		o = b
		goto p
	}
	u = aE
	v = b
	w = b7
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		x = u
		o = v
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		x = u
		o = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = u
	o = v
p:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+92))
	if ab == 0 {
		L = x
		N = o
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		L = x
		N = o
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		L = x
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	L = x
	N = o
	goto h
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		an = l2
		goto Z
	}
	al = l2
	am = b + 88 + l2<<2
	aM = aL
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if cq == 0 {
		K = al
		goto c
	}
	aN = al + 1
	aO = aM + -1
	if aO != 0 {
		al = aN
		am = am + 4
		aM = aO
		goto aa
	}
	an = aN
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = an
	z = b + 88 + an<<2
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		K = y
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cs != 0 {
		goto ac
	}
	K = y + 1
	goto c
Q:
	ak = 0
	co = m.G1
	cp = Fn10914(m, l3, aG, b+72, ak, b+88, l2, O, co+69484, ak)
	a = m.M
	if cp < ak {
		goto f
	}
	goto A
x:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = 0
	cj = m.G1
	ck = Fn10914(m, l3, aG, b+72, ah, b+88, l2, O, cj+69484, ah)
	a = m.M
	if ck < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	goto y
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct == 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cu == 0 {
		goto U
	}
	aP = y + 4
	if aP != 2 {
		y = aP
		z = z + 16
		goto ab
	}
	goto i
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		J = i
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		J = i
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		J = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = i
	goto j
B:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	i = b1
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		i = n
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		i = n
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		i = n
		goto b
	}
	b0 = Y
	b1 = n
	goto B
V:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto W
	}
	n = 462
	goto d
X:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ar = cD
ah:
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	if p == 0 {
		goto ai
	}
	cE = m.G5
	if p != cE {
		goto aj
	}
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aV != 0 {
		ar = aV
		goto ah
	}
	as = 0
	au = as
	f = as
	g = as
ak:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		av = D
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	if D == 1073741823 {
		goto am
	}
	aY = D + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	av = aY
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cG = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[134])))
	if aZ != 0 {
		q = aZ
		goto C
	}
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bq = aw
ao:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
e:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+88))
	cR = m.G15
	S = 465
	if bw == bv {
		d = S
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cR)))
	if s == k {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cS)+84))
	if bx&67108864 == 0 {
		goto ap
	}
	cT = Fn10962(m, s, k)
	a = m.M
	aA = cT
E:
	if aA == 0 {
		d = S
		goto a
	}
q:
	T = m.G1
	Fn10725(m, T+69452, 465, T+3421)
	a = m.M
	Fn10927(m, C, b+108, b+100, b+104)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	aB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aB, c2)
	a = m.M
	if F == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		h = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bC + 1
	h = F
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ar
	}
	l = 0
	t = h
	U = -2147483647
	V = b + 76
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bJ = 0
	I = Fn10717(m, t, V, U, bJ)
	a = m.M
	if l == bJ {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	W = 467
	if I == 0 {
		d = W
		goto a
	}
	bO = 0
	c8 = m.G5
	Fn10759(m, I, bO, bO, c8)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		d = W
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = W
a:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	if X == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		n = d
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		n = d
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		n = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = d
	goto d
Y:
	aq = 0
	Fn10759(m, B, aq, aq, aq)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		i = 463
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	aU = 463
	if aT == 0 {
		b0 = B
		b1 = aU
		goto B
	}
	i = aU
	goto b
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aW + 1
as:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
at:
	cF = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	au = p
	f = at
	g = cF
	goto ak
H:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
au:
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+38407, b)
	a = m.M
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp
	goto ao
an:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto l
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
av:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[137])))
	A = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483647), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if A == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, cL, b+72, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if r == 0 {
		goto aw
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto ax
	}
	if 1073741823 < Q {
		goto M
	}
	ba = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	if bc == 0 {
		goto au
	}
	E = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E != 0 {
		goto ay
	}
	Fn10961(m)
	a = m.M
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[134])))
	if a0 == 0 {
		goto l
	}
	q = a0
	goto C
aw:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto e
ax:
	if 1073741823 < Q {
		goto N
	}
	bm = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto e
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(C)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = au
	if R == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		u = E
		v = b
		w = c
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		u = E
		v = b
		w = c
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		u = E
		v = b
		w = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = E
	v = b
	w = c
	goto k
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto m
	}
	if -1 < bx {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cW&1073741824 == 0 {
		goto m
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cX&64 == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ax == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if by < 1 {
		d = S
		goto a
	}
	ay = ax + 16
	bz = by
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cY == k {
		goto q
	}
	bA = bz + -1
	if bA == 0 {
		d = S
		goto a
	}
	ay = ay + 4
	bz = bA
	goto aA
m:
	c0 = m.Env.PyErr_GivenExceptionMatches(m, s, k)
	a = m.M
	aA = c0
	goto E
az:
	az = s
aB:
	if az == 0 {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bB != k {
		az = bB
		goto aB
	}
	goto q
aC:
	cZ = m.G23
	aA = base.B2i32(k == cZ)
	goto E
aq:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bD, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = 467
	goto a
P:
	bE = Fn10732(m, aB)
	a = m.M
	if bE != 0 {
		h = bE
		goto F
	}
	d = 467
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
ar:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
aF:
	aC = 2
	aD = b + 72
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = H
	t = G
	U = aC
	V = aD
	goto r
}
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cu, b, cv, ai, aj, aB, ak, cw, cx, l, Q, cy, cz, cA, R int32
	var aC, al, aD, cB, am, cC, x, aE, S, cD, cE, cF, aF, aG, aH, cG int32
	var cH, cI, aI, c, aJ, cJ, an, cK, y, aK, aL, cL, cM, cN, aM, r int32
	var cO, cP, ao, ap, aN, aO, aP, aQ, z, aR, s, aS, aT, d, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, cQ, aq, cR, A, a2, a3, cS, cT, cU, a4 int32
	var g, cV, a5, cW, a6, cX, cY, h, a7, a8, a9, cZ, c0, ar, as, ba int32
	var bb, bc, bd, B, t, be, bf, c1, c2, bg, C, bh, bi, bj, bk, c3 int32
	var c4, n, bl, bm, bn, bo, bp, bq, br, c5, at, c6, D, bs, bt, c7 int32
	var c8, c9, bu, i, da, db, au, av, bv, bw, bx, by, u, E, bz, bA int32
	var bB, f, bC, bD, bE, bF, bG, dc, aw, dd, F, bH, bI, de, df, dg int32
	var bJ, bK, bL, bM, bN, j, dh, bO, di, bP, dj, dk, e, bQ, bR, bS int32
	var bT, v, T, G, dl, dm, ax, ay, bU, bV, bW, bX, bY, H, w, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, U, V, ca, cb, cc, cd int32
	var ce, cf, W, X, Y, Z, I, aa, cg, ch, ab, ac, ad, ae, af, ci int32
	var cj, J, o, K, ag, ck, cl, cm, az, L, N, O, cn, co, p, q int32
	var cp, cq, k, ah, cr, cs, ct, P int32
	var dn int64
	_, _ = cA, cF
	aA = 0
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cv = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == aA {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 76112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 106951
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, S+106331, b)
	a = m.M
a:
	ct = m.G1
	Fn10725(m, ct+76080, 489, ct+3421)
	a = m.M
	P = 0
c:
	m.G0 = b + 80
	return P
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		P = k
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		P = k
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		P = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = k
	goto c
d:
	if q == 0 {
		k = p
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		k = p
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto b
h:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		p = N
		q = O
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		p = N
		q = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = N
	q = O
	goto d
e:
	if o == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	cm = m.G1
	Fn10725(m, cm+76080, ag, cm+3421)
	a = m.M
	az = 0
	if J == az {
		p = az
		q = K
		goto d
	}
	L = J
	N = az
	O = K
	goto h
u:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		J = ab
		o = ac
		K = ae
		ag = af
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		J = ab
		o = ac
		K = ae
		ag = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	J = ab
	o = ac
	K = ae
	ag = af
	goto e
j:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if Y == 0 {
		J = W
		o = X
		K = Z
		ag = aa
		goto e
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
w:
	W = 0
	X = cd
	Y = d
	Z = ce
	I = d
	aa = cf
	goto j
x:
	cd = cb
	ce = 0
	cf = cc
	goto w
y:
	cb = 0
	cc = 498
	goto x
f:
	ca = m.G1
	Fn10725(m, ca+76080, U, ca+3421)
	a = m.M
	L = n
	N = 0
	O = V
	goto h
k:
	U = 501
	V = 0
	goto f
l:
	dh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bP == 0 {
		goto Y
	}
	dj = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, j, bO)
	a = m.M
	e = dj
Z:
	if e != 0 {
		goto aa
	}
	ab = n
	ac = 0
	ad = j
	ae = f
	af = 502
	goto u
z:
	k = 0
	goto b
g:
	bN = m.G1
	Fn10725(m, bN+76080, 497, bN+3421)
	a = m.M
	goto z
m:
	aJ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[135])))
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, an, cK)
	a = m.M
	if y == 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	r = y
A:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G32
	if cO == cP {
		goto ac
	}
	z = c
	aR = b + 68
	s = 0
	aS = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aT = 0
	d = Fn10717(m, z, aR, aS, aT)
	a = m.M
	if s == aT {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if d == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ae:
	a1 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[135])))
	aq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[143])))
	cR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aq, cR)
	a = m.M
	if A == 0 {
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		g = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	g = A
D:
	cV = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[144])))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a6 == 0 {
		goto ag
	}
	cX = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, a5)
	a = m.M
	h = cX
ah:
	a7 = 498
	if h != 0 {
		goto ai
	}
	cd = g
	ce = 0
	cf = a7
	goto w
aj:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ak
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aH, cH)
	a = m.M
	if cI == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aI = Fn10732(m, am)
	a = m.M
	if aI == 0 {
		goto g
	}
	c = aI
	goto m
al:
	if l == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[135])))
	am = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[140])))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cB, am, cC)
	a = m.M
	if x == 0 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		c = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	c = x
	goto m
s:
	if l2 != 1 {
		goto X
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	al = R
	goto o
t:
	ak = 0
	cw = m.G1
	cx = Fn10914(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, cw+76112, ak)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cx < ak {
		goto al
	}
	if l2 != 0 {
		al = l
		goto o
	}
	if l != 0 {
		al = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 76112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 106951
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+106331, b+32)
	a = m.M
	goto a
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto t
E:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bM = m.G1
	Fn10725(m, bM+76080, 497, bM+3421)
	a = m.M
	goto z
ab:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ao
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aL, cM)
	a = m.M
	if cN == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aM = Fn10732(m, an)
	a = m.M
	if aM == 0 {
		goto E
	}
	r = aM
	goto A
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	z = ao
	aR = b + 64
	s = ap
	aS = 2
	goto ad
af:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ar
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a3, cT)
	a = m.M
	if cU == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a4 = Fn10732(m, aq)
	a = m.M
	if a4 == 0 {
		goto y
	}
	g = a4
	goto D
ag:
	cY = m.Env.PyObject_GetAttr(m, g, a5)
	a = m.M
	h = cY
	goto ah
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = m.G32
	if cZ == c0 {
		goto as
	}
	B = h
	t = 0
	be = b + 68
	bf = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	bg = 0
	C = Fn10717(m, B, be, bf, bg)
	a = m.M
	if t == bg {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if C != 0 {
		goto au
	}
	cb = 0
	cc = a7
	goto x
as:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ba + 1
av:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	B = ar
	t = as
	be = b + 64
	bf = 2
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if n == 0 {
		goto g
	}
	br = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[147])))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c5, at, c6)
	a = m.M
	if D == 0 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		i = D
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
	i = D
N:
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	db = m.G32
	if da == db {
		goto ay
	}
	u = 0
	E = i
	bz = b + 68
	bA = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bB = 0
	f = Fn10717(m, E, bz, bA, bB)
	a = m.M
	if u == bB {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if f == 0 {
		goto k
	}
	bG = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[135])))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[148])))
	dd = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, aw, dd)
	a = m.M
	if F == 0 {
		goto aA
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		j = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bH + 1
	j = F
	goto l
ax:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aB
	}
	c7 = m.G20
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bt, c8)
	a = m.M
	if c9 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bu = Fn10732(m, at)
	a = m.M
	if bu == 0 {
		goto k
	}
	i = bu
	goto N
ay:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bv + 1
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
aD:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	u = av
	E = au
	bz = b + 64
	bA = 3
	goto az
aA:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	de = m.G20
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bI, df)
	a = m.M
	if dg != 0 {
		goto aE
	}
	U = 502
	V = f
	goto f
Q:
	bJ = Fn10732(m, aw)
	a = m.M
	if bJ != 0 {
		j = bJ
		goto l
	}
	U = 502
	V = f
	goto f
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
Y:
	dk = m.Env.PyObject_GetAttr(m, j, bO)
	a = m.M
	e = dk
	goto Z
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bS = 0
	bT = 502
	v = Fn10984(m, f, 1, bS)
	a = m.M
	if v == 0 {
		W = n
		X = bS
		Y = 0
		Z = f
		I = e
		aa = bT
		goto j
	}
	T = 0
	G = Fn10984(m, f, T, T)
	a = m.M
	if G == T {
		W = n
		X = T
		Y = v
		Z = f
		I = e
		aa = bT
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G32
	if dl == dm {
		goto aF
	}
	bY = b + 68
	H = e
	w = 0
	bZ = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	b0 = 0
	b1 = Fn10717(m, H, bY, bZ, b0)
	a = m.M
	if w == b0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if b1 != 0 {
		L = n
		N = b1
		O = f
		goto h
	}
	U = 502
	V = f
	goto f
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	bY = b + 64
	H = ax
	w = ay
	bZ = 3
	goto aG
}
func Fn11055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b9, b, ca, af, ag, as, ah, cb, cc, r, N, cd, ce, cf, O int32
	var at, h, au, cg, ai, ch, B, av, P, ci, cj, ck, aw, ax, ay, cl int32
	var cm, cn, az, l, co, aA, cp, aB, cq, cr, d, aC, aD, aE, aF, cs int32
	var aG, ct, aH, cu, cv, i, aI, aJ, cw, cx, aK, aL, aM, cy, aj, Q int32
	var aN, s, cz, cA, e, aO, aP, aQ, aR, aS, aT, aU, cB, ak, cC, C int32
	var aV, aW, cD, cE, cF, aX, aY, j, aZ, cG, al, cH, D, a0, a1, cI int32
	var cJ, cK, a2, n, cL, a3, cM, a4, cN, cO, v, a5, a6, cP, cQ, am int32
	var an, a7, a8, a9, ba, w, E, bb, bc, bd, o, be, bf, bg, bh, bi int32
	var bj, bk, cR, cS, bl, F, bm, bn, R, S, T, G, U, bo, bp, V int32
	var W, X, Y, bq, br, cT, cU, ao, ap, bs, bt, bu, bv, bw, x, H int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, cV, cW, cX, cY, bF, bG, t int32
	var bH, u, cZ, c0, c1, bI, bJ, bK, Z, aq, c2, c3, c4, bL, bM, c5 int32
	var c6, p, bN, bO, c7, bP, c8, bQ, c9, da, k, bR, bS, I, y, z int32
	var A, aa, ab, ac, bT, bU, J, ad, bV, bW, K, bX, bY, bZ, b0, b1 int32
	var b2, b3, f, g, b4, b5, q, ae, b6, b7, b8, L int32
	var db int64
	_, _ = cf, ck
	ar = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	ca = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	if l3 == ar {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 69706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 106951
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, P+106331, b)
	a = m.M
b:
	b8 = m.G1
	Fn10725(m, b8+69621, 1037, b8+3421)
	a = m.M
	L = 0
e:
	m.G0 = b + 80
	return L
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		L = q
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		L = q
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		q = f
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = f
	goto c
s:
	b3 = m.G1
	Fn10725(m, b3+69621, b2, b3+3421)
	a = m.M
	f = 0
	g = e
	goto a
f:
	b2 = 1045
	goto s
t:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if K == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	b1 = m.G1
	Fn10725(m, b1+69621, 1045, b1+3421)
	a = m.M
	f = 0
	g = e
	goto a
v:
	K = 0
	goto t
g:
	bV = m.G1
	Fn10725(m, bV+69621, ad, bV+3421)
	a = m.M
	bW = 0
	if J != 0 {
		f = bW
		g = J
		goto a
	}
	q = bW
	goto c
w:
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		J = ab
		ad = ac
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU
	if bU != 0 {
		J = ab
		ad = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	J = ab
	ad = ac
	goto g
d:
	if y == 0 {
		J = z
		ad = A
		goto g
	}
	aa = y
	ab = z
	ac = A
	goto w
U:
	cT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = m.G32
	if cT == cU {
		goto V
	}
	bw = b + 68
	x = 0
	H = o
	bx = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	by = 0
	c = Fn10717(m, H, bw, bx, by)
	a = m.M
	if x == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c == 0 {
		goto f
	}
	cV = m.G26
	if c == cV {
		goto z
	}
	cW = m.G14
	if c == cW {
		goto z
	}
	cX = m.G5
	if c != cX {
		goto X
	}
z:
	cY = m.G26
	bG = base.B2i32(c == cY)
Y:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG != 0 {
		goto Z
	}
	if 1073741823 < t {
		goto A
	}
	bH = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto aa
	}
	cZ = m.G1
	c0 = m.G6
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+52997)
	a = m.M
ab:
	b2 = 1046
	goto s
B:
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		y = V
		z = X
		A = Y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = br
	if br != 0 {
		y = V
		z = X
		A = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = V
	z = X
	A = Y
	goto d
j:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if S == 0 {
		y = R
		z = T
		A = U
		goto d
	}
	V = R
	W = S
	X = T
	Y = U
	goto B
k:
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[135])))
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, al, cH)
	a = m.M
	if D == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
D:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[155])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ad
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	v = cN
ae:
	if v == 0 {
		K = n
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cQ = m.G32
	if cP == cQ {
		goto af
	}
	w = 0
	E = j
	bb = b + 68
	bc = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bd = 0
	o = Fn10717(m, E, bb, bc, bd)
	a = m.M
	if w == bd {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if o == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bl = 0
	F = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if F != 0 {
		goto U
	}
	R = bl
	S = 0
	T = e
	G = o
	U = 1045
	goto j
m:
	aY = m.G1
	Fn10725(m, aY+69621, 1043, aY+3421)
	a = m.M
	q = 0
	goto c
n:
	co = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[151])))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aB == 0 {
		goto ai
	}
	cq = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l, aA)
	a = m.M
	d = cq
aj:
	if d != 0 {
		goto ak
	}
	aC = 0
	V = aC
	W = l
	X = aC
	Y = 1043
	goto B
al:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto am
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, ay, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	az = Fn10732(m, ai)
	a = m.M
	if az == 0 {
		goto m
	}
	l = az
	goto n
an:
	if r == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	au = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	ai = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[150])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if B == 0 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	l = B
	goto n
q:
	if l2 != 1 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	h = O
	goto o
r:
	ah = 0
	cb = m.G1
	cc = Fn10914(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cb+69706, ah)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cc < ah {
		goto an
	}
	if l2 != 0 {
		h = r
		goto o
	}
	if r != 0 {
		h = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 69706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 106951
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, N+106331, b+32)
	a = m.M
	goto b
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto r
ai:
	cr = m.Env.PyObject_GetAttr(m, l, aA)
	a = m.M
	d = cr
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
aq:
	cs = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[152])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aH == 0 {
		goto ar
	}
	cu = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	i = cu
as:
	aI = 0
	aJ = 1043
	if i != 0 {
		goto at
	}
	R = d
	S = 0
	T = aI
	G = d
	U = aJ
	goto j
ar:
	cv = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	i = cv
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cx = m.G33
	if cw != cx {
		goto au
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK <= 1073741823 {
		goto av
	}
	s = i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto K
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto L
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if e == 0 {
		goto m
	}
	aU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	ak = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[157])))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ak, cC)
	a = m.M
	if C == 0 {
		goto aw
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		j = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aV + 1
	j = C
	goto k
M:
	if 1073741823 < aj {
		s = Q
		goto p
	}
	aN = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		s = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = Q
	goto p
au:
	aM = m.Env.PyObject_Str(m, i)
	a = m.M
	if aM != 0 {
		goto ax
	}
	R = d
	S = i
	T = aI
	G = d
	U = aJ
	goto j
av:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aj = aL
	Q = i
	goto M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cy
	Q = aM
	goto M
aw:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ay
	}
	cD = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aW, cE)
	a = m.M
	if cF == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aX = Fn10732(m, ak)
	a = m.M
	if aX != 0 {
		j = aX
		goto k
	}
	goto f
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto az
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a2 = Fn10732(m, al)
	a = m.M
	if a2 == 0 {
		goto v
	}
	n = a2
	goto D
ad:
	cO = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	v = cO
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	w = an
	E = am
	bb = b + 64
	bc = 2
	goto ag
V:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bw = b + 64
	x = ap
	H = ao
	bx = 2
	goto W
X:
	bF = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto Y
	}
	y = c
	z = e
	A = 1045
	goto d
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = b + 68
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[158])))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[159])))
	if aq != c2 {
		goto aF
	}
	bL = 24
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(Z+bL)))
	if bM == 0 {
		goto P
	}
	c5 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bJ, -2147483646, 0)
	a = m.M
	p = c5
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if p == 0 {
		goto ab
	}
	c7 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[160])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bQ == 0 {
		goto aI
	}
	c9 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, p, bP)
	a = m.M
	k = c9
aJ:
	if k != 0 {
		goto aK
	}
	aa = p
	ab = e
	ac = 1046
	goto w
Z:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = c
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = e
	goto a
P:
	c6 = m.Env.PyObject_VectorcallDict(m, Z, bJ, int32(-2147483646), int32(0))
	a = m.M
	p = c6
	goto aH
aF:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if c3&8 == 0 {
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bL = c4
	goto aG
aI:
	da = m.Env.PyObject_GetAttr(m, p, bP)
	a = m.M
	k = da
	goto aJ
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(I <= 1073741823) {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	if I == 1073741823 {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		f = k
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = k
	g = e
	goto a
}
func Fn11329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, b, K, aq, cb, cc, cd, ar, as, A, at, aa, au, B, ce, ab int32
	var cf, C, av, aw, cg, ch, ci, ax, ac, k, L, ay, cj, ck, cl, cm int32
	var az, cn, aA, co, cp, u, ad, cq, cr, N, O, aB, aC, aD, aE, D int32
	var aF, v, aG, e, aH, aI, aJ, aK, aL, aM, aN, cs, aO, aP, l, ct int32
	var aQ, aR, aS, c, cu, aT, aU, n, aV, aW, aX, P, cv, aY, o, cw int32
	var Q, ae, aZ, a0, a1, a2, E, w, a3, a4, a5, f, a6, a7, a8, a9 int32
	var ba, bb, bc, R, cx, af, p, cy, bd, ag, be, ah, bf, cz, q, r int32
	var s, cA, bg, cB, cC, cD, d, ai, cE, bh, cF, cG, aj, cH, cI, cJ int32
	var cK, bi, S, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, cL, bu int32
	var cM, bv, cN, cO, cP, bw, cQ, cR, cS, cT, x, bx, by, bz, bA, cU int32
	var cV, bB, bC, cW, cX, y, bD, ak, al, am, F, g, bE, bF, bG, bH int32
	var cY, cZ, c0, c1, c2, an, bI, bJ, c3, ao, bK, T, bL, c4, c5, c6 int32
	var bM, c7, h, c8, c9, U, V, bN, bO, bP, bQ, G, bR, z, bS, ap int32
	var bT, bU, bV, bW, i, j, W, bX, bY, H, I, X, bZ, b0, Y, b1 int32
	var b2, b3, J, Z, b4, b5, b6, b7, b8, b9, t int32
	_, _, _ = cl, cD, c6
	ca = m.G0
	b = ca - 64
	m.G0 = b
	if l2 == 0 {
		goto r
	}
	K = 0
	aq = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aq < K {
		t = K
		goto b
	}
	if aq == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&4 != 0 {
		goto M
	}
	cd = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if cd == 0 {
		t = K
		goto b
	}
M:
	ar = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if ar == 0 {
		t = K
		goto b
	}
	A = ar
N:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
O:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	au = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[161])))
	ab = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[162])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ab, cf)
	a = m.M
	if C == aa {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	k = C
R:
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 0 {
		goto S
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 59139
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ay+67398, b)
	a = m.M
T:
	i = 0
	j = 93
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		H = i
		I = j
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		H = i
		I = j
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		H = i
		I = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	H = i
	I = j
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	b3 = m.G1
	Fn11258(m, b3+41519, I, b3+896)
	a = m.M
	J = H
	Z = 0
U:
	if J == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		t = Z
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = Z
b:
	m.G0 = b + 64
	return t
r:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as != 0 {
		A = as
		goto N
	}
	t = 0
	goto b
S:
	cm = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[163])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aA == 0 {
		goto V
	}
	co = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, L, az)
	a = m.M
	u = co
W:
	ad = 93
	if u == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G32
	if cq == cr {
		goto X
	}
	D = k
	aF = b + 44
	v = 0
	aG = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	e = Fn11255(m, D, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if v == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if e == aN {
		goto a
	}
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[164])))
	l = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if l == 0 {
		goto Z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+136))
	if aQ != 0 {
		goto aa
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		c = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
	c = l
v:
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[165])))
	n = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if n == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	aY = aV
	o = n
ae:
	cw = m.G32
	if aY == cw {
		goto af
	}
	E = o
	w = 0
	a3 = b + 44
	a4 = -2147483648
ag:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	f = Fn11255(m, E, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if w == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	if f == ba {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(R)+92))
	af = cx
ah:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
		goto ai
	}
	cy = m.G5
	if p != cy {
		goto aj
	}
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bd != 0 {
		af = bd
		goto ah
	}
	ag = 0
	q = ag
	r = ag
	s = ag
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cA != 0 {
		goto al
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 79368
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bg+67398, b+32)
	a = m.M
	y = 0
d:
	Fn11242(m, y)
	a = m.M
	bD = m.G1
	Fn11258(m, bD+41519, 94, bD+896)
	a = m.M
	Fn11330(m, R, b+60, b+56, b+52)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	F = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	g = Fn11323(m, c, F, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if g == 0 {
		goto m
	}
	cY = m.G26
	if g == cY {
		goto A
	}
	cZ = m.G14
	if g == cZ {
		goto A
	}
	c0 = m.G5
	if g != c0 {
		goto am
	}
A:
	c1 = m.G26
	an = base.B2i32(g == c1)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if an < 0 {
		goto m
	}
	if an != 0 {
		goto ao
	}
	c3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11331(m, c3, ak, al, am)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
m:
	Fn11332(m, R, r, q, s)
	a = m.M
	i = f
	j = ad
	goto c
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto C
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci != 0 {
		goto ap
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	i = ax
	j = 93
	goto c
C:
	ac = Fn11267(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	if ac == 0 {
		goto T
	}
	k = ac
	goto R
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
V:
	cp = m.Env.PyObject_GetAttr(m, L, az)
	a = m.M
	u = cp
	goto W
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if T != 0 {
		goto aq
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL + 8271
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, bL+67398, b+16)
	a = m.M
	i = f
	j = 95
	goto c
a:
	i = 0
	j = ad
	goto c
X:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aB + 1
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	D = O
	aF = b + 40
	v = N
	aG = 2
	goto Y
Z:
	cW = m.G4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetObject(m, cX, aP)
	a = m.M
	goto a
aa:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, e, aO)
	a = m.M
	if aS == 0 {
		goto a
	}
	c = aS
	goto v
l:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ab:
	cU = m.G4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetObject(m, cV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto l
ac:
	P = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, n, e, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if P == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aY = cv
	o = P
	goto ae
af:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	E = Q
	w = ae
	a3 = b + 40
	a4 = 1
	goto ag
aj:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = be + 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
aw:
	cz = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	r = ah
	s = cz
	goto ak
al:
	d = m.Env.PyDict_Copy(m, A)
	a = m.M
	if d == 0 {
		y = 0
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if bh == 0 {
		goto ax
	}
	cF = m.G1
	cG = m.Env.Py_EnterRecursiveCall(m, cF+14034)
	a = m.M
	if cG != 0 {
		y = d
		goto d
	}
	aj = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	S = aj
az:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if r == bn {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[166])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bv != 0 {
		goto aA
	}
	cN = m.Env.PyObject_Call(m, c, bu, int32(0))
	a = m.M
	x = cN
H:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if x == 0 {
		i = f
		j = ad
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
ax:
	bi = m.Env.PyObject_Call(m, ai, l1, d)
	a = m.M
	if bi == 0 {
		y = d
		goto d
	}
	S = bi
	goto az
ay:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH != 0 {
		y = d
		goto d
	}
	cI = m.G1
	cJ = m.G24
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+53150)
	a = m.M
	y = d
	goto d
aA:
	cO = m.G1
	cP = m.Env.Py_EnterRecursiveCall(m, cO+14034)
	a = m.M
	if cP != 0 {
		goto J
	}
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		x = bw
		goto H
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ != 0 {
		goto J
	}
	cR = m.G1
	cS = m.G24
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetString(m, cT, cR+53150)
	a = m.M
J:
	x = 0
	goto H
ao:
	Fn11242(m, ak)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	Fn11242(m, al)
	a = m.M
	Fn11242(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	Fn11332(m, R, r, q, s)
	a = m.M
	goto f
am:
	c2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c2
	goto an
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		h = T
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h = c7
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = m.G32
	if c8 == c9 {
		goto aC
	}
	G = h
	bR = -2147483647
	z = 0
	bS = b + 44
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	ap = Fn11255(m, G, bS, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if z == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if ap != 0 {
		goto aE
	}
	H = f
	I = 95
	goto e
aC:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	G = V
	bR = 2
	z = U
	bS = b + 40
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	J = f
	Z = ap
	goto U
}
func Fn12060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ar, bZ, I, as, W, at, X, au, b0, b1, Y, av, Z, aw int32
	var J, b2, b3, b4, b5, b6, ax, aa, ab, ay, b7, az, aA, ac, t, u int32
	var b8, b9, ca, cb, aB, c, d, aC, aD, cc, cd, f, aE, aF, ad, aG int32
	var ce, cf, cg, ch, aH, aI, aJ, aK, aL, ae, ci, cj, g, aM, aN, aO int32
	var ck, cl, cm, cn, aP, aQ, aR, aS, aT, co, cp, aU, y, aV, aW, aX int32
	var aY, z, cq, af, o, cr, aZ, ag, a0, ah, a1, cs, p, q, r, ct int32
	var cu, a2, a3, ai, cv, cw, cx, a4, a5, cy, cz, K, a6, a7, cA, a8 int32
	var a9, v, w, A, ba, bb, bc, bd, cB, L, cC, cD, be, cE, cF, cG int32
	var e, bf, bg, bh, bi, bj, bk, bl, cH, cI, x, cJ, B, aj, bm, ak int32
	var bn, bo, bp, bq, C, br, al, am, an, cK, cL, ao, bs, cM, bt, cN int32
	var cO, D, bu, N, bv, cP, bw, cQ, bx, cR, cS, s, by, bz, bA, bB int32
	var bC, cT, cU, E, bD, bE, bF, bG, bH, bI, h, i, O, bJ, bK, j int32
	var l, P, bL, bM, bN, cV, ap, aq, Q, bO, n, k, R, bP, bQ, S int32
	var bR, bS, F, T, cW, cX, cY, U, bT, bU, V, bV, bW, bX, G, H int32
	var cZ int64
	_, _, _ = b4, cG, cY
	bY = m.G0
	b = bY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ar = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	cZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 58009
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 29040
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+106331, b+16)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bX = m.G1
	Fn11782(m, bX+57984, 466, bX+1278)
	a = m.M
	G = 0
	H = b
f:
	m.G0 = H + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 58009
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 29040
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, T+106331, b+48)
	a = m.M
	goto d
P:
	F = t + 2
	goto c
Q:
	F = t + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cd, b+72, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aG = 481
	if f == ad {
		j = ad
		l = aG
		goto b
	}
	ce = m.G26
	if f == ce {
		goto w
	}
	cf = m.G14
	if f == cf {
		goto w
	}
	cg = m.G5
	if f != cg {
		goto S
	}
w:
	ch = m.G26
	aI = base.B2i32(f == ch)
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aI == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
V:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cj, b+72, int32(-2147483647), ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	if g == aO {
		j = ae
		l = aG
		goto b
	}
	ck = m.G26
	if g == ck {
		goto z
	}
	cl = m.G14
	if g == cl {
		goto z
	}
	cm = m.G5
	if g != cm {
		goto W
	}
z:
	cn = m.G26
	aQ = base.B2i32(g == cn)
X:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if aQ != 0 {
		goto h
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aU = 0
	y = m.Env.PyObject_VectorcallMethod(m, cp, b+72, int32(-2147483646), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if y != 0 {
		goto Z
	}
	j = aU
	l = 482
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bN = m.G1
	Fn11782(m, bN+57984, l, bN+1278)
	a = m.M
	if j != 0 {
		goto aa
	}
	n = 0
	k = b
i:
	R = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if R == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if S == 0 {
		G = n
		H = k
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		G = n
		H = k
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		G = n
		H = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = n
	H = k
	goto f
C:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 88 + l2<<2
	ay = ax
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b7 == 0 {
		F = aa
		goto c
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto ac
	}
	ac = az
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ac
	u = b + 88 + ac<<2
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b8 == 0 {
		F = t
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b9 != 0 {
		goto ae
	}
	F = t + 1
	goto c
M:
	b5 = m.G1
	b6 = Fn11968(m, l3, as, b+72, b+88, l2, I, b5+58009)
	a = m.M
	if b6 < 0 {
		goto d
	}
	goto C
t:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	b0 = m.G1
	b1 = Fn11968(m, l3, as, b+72, b+88, l2, I, b0+58009)
	a = m.M
	if b1 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto u
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ca == 0 {
		goto P
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cb == 0 {
		goto Q
	}
	aB = t + 4
	if aB != 2 {
		t = aB
		u = u + 16
		goto ad
	}
	goto g
D:
	if 1073741823 < ap {
		n = Q
		k = b
		goto i
	}
	bO = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO
	if bO != 0 {
		n = Q
		k = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = Q
	k = b
	goto i
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		j = h
		l = i
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		j = h
		l = i
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		j = h
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = h
	l = i
	goto b
m:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if q == bf {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	cH = m.G5
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[172])))
	if e == cH {
		goto E
	}
	cJ = m.G5
	if x == cJ {
		goto E
	}
	if x == e {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aj {
		goto aj
	}
	C = int32(uint32(B) >> 3)
ak:
	if C == 0 {
		goto q
	}
	if C == 1 {
		goto al
	}
	br = C<<2 + 8
	al = x + br
	am = C
	an = e + br
am:
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cK - cL
	if uint32(am) < 2 {
		D = ao
		goto F
	}
	bs = -4
	if ao == 0 {
		al = al + bs
		am = am + -1
		an = an + bs
		goto am
	}
	D = ao
F:
	if D == 0 {
		goto q
	}
	if B&2 != 0 {
		goto an
	}
	bu = D
ao:
	N = bu
r:
	bv = base.B2i32(N < 1)
ap:
	if bv == 0 {
		goto aq
	}
q:
	cP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[173])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bx == 0 {
		goto ar
	}
	cR = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	s = cR
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	by = 487
	if s == 0 {
		h = e
		i = by
		goto a
	}
	bz = Fn12061(m, e, s)
	a = m.M
	if bz < 0 {
		h = e
		i = by
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if bz != 0 {
		goto H
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cU, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if E != 0 {
		goto au
	}
	j = e
	l = 488
	goto b
av:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11741(m, cB)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11741(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	cD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11741(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	Fn11976(m, z, q, p, r)
	a = m.M
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 50729
	cE = m.G43
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, be+10539, b)
	a = m.M
	h = L
	i = 487
	goto a
s:
	A = 0
	if v == A {
		h = A
		i = w
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		h = A
		i = w
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		h = A
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = A
	i = w
	goto a
S:
	aH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto T
	}
	v = f
	w = 481
	goto s
h:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(z)+92))
	af = cq
aw:
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
		goto ax
	}
	cr = m.G5
	if o != cr {
		goto ay
	}
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aZ != 0 {
		af = aZ
		goto aw
	}
	ag = 0
	p = ag
	q = ag
	r = ag
az:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G27
	if ct != cu {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		e = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
	e = d
	goto m
W:
	aP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto X
	}
	v = g
	w = 481
	goto s
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
aB:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aC:
	cs = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	q = ah
	r = cs
	goto az
aA:
	a3 = m.Env.PyNumber_Long(m, d)
	a = m.M
	if a3 != 0 {
		e = a3
		goto m
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn11982(m, z, cw)
	a = m.M
	if cx != 0 {
		goto aD
	}
	a8 = ai
	a9 = 484
aE:
	Fn11976(m, z, q, p, r)
	a = m.M
	v = a8
	w = a9
	goto s
aD:
	a4 = m.G1
	Fn11782(m, a4+57984, 484, a4+1278)
	a = m.M
	Fn11981(m, z, b+108, b+104, b+100)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cz, b+72, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if K != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = cA
	a9 = 486
	goto aE
H:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if bH <= 1073741823 {
		goto aG
	}
	n = e
	k = b
	goto i
al:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = cN - cO
	goto F
E:
	cM = m.Env.PyObject_RichCompare(m, x, e, int32(1))
	a = m.M
	bt = Fn11997(m, cM)
	a = m.M
	if bt < 0 {
		h = e
		i = 487
		goto a
	}
	bv = bt
	goto ap
aj:
	bm = 3
	ak = B & bm
	bn = aj & bm
	if !(uint32(ak) <= uint32(bn)) {
		N = -1
		goto r
	}
	if !(uint32(bn) <= uint32(ak)) {
		N = 1
		goto r
	}
	bo = 3
	bp = int32(uint32(B) >> (uint(bo) % 32))
	bq = (bp - int32(uint32(aj)>>(uint(bo)%32))) * (1 - ak)
	if bq != 0 {
		N = bq
		goto r
	}
	C = bp
	goto ak
an:
	bu = 0 - D
	goto ao
ar:
	cS = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	s = cS
	goto as
au:
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto H
aG:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	ap = bI
	aq = e
	Q = e
	goto D
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = cV
	aq = j
	Q = 0
	goto D
}
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b8, b, h, o, b9, P, Q, aq, ca, cb, ar, cc, as, cd, at int32
	var R, au, ce, av, cf, aw, S, ax, cg, ay, ch, az, T, aA, ci, aB int32
	var cj, aC, U, aD, ck, aE, cl, aF, V, aG, cm, aH, cn, aI, W, aJ int32
	var co, aK, cp, aL, X, cq, t, cr, cs, ct, u, aM, aN, Y, aO, cu int32
	var l, cv, aP, aQ, cw, aR, cx, cy, aS, Z, cz, cA, aT, v, cB, cC int32
	var cD, cE, cF, aa, cG, cH, aU, cI, cJ, ab, cK, cL, aV, cM, cN, ac int32
	var cO, cP, j, ad, ae, af, ag, ah, ai, aj, aW, n, cQ, ak, cR, p int32
	var aX, aY, cS, cT, cU, aZ, d, a0, al, cV, cW, i, a1, a2, k, c int32
	var a3, cX, cY, cZ, a4, c0, c1, c2, a5, c3, c4, c5, a6, c6, c7, c8 int32
	var a7, c9, da, db, a8, dc, dd, de, a9, df, dg, dh, am, di, dj, dk int32
	var dl, dm, dn, ba, bb, do, dp, an, ao, bc, bd, be, bf, q, bg, bh int32
	var ap, bi, bj, bk, bl, bm, bn, bo, bp, e, f, g, bq, br, bs, bt int32
	var bu, bv, bw, bx, r, by, w, x, bz, bA, y, bB, bC, z, bD, bE int32
	var A, bF, bG, B, bH, bI, C, bJ, bK, D, bL, bM, E, bN, bO, bP int32
	var bQ, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ, b0 int32
	var K, b1, b2, L, b3, b4, b5, b6, b7, s int32
	var N, dq, dr, ds, dt int64
	_, _ = ct, cD
	O = 0
	b8 = m.G0
	b = b8 - 144
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == O {
		s = O
		goto b
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	dq = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, v+106331, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	b7 = m.G1
	Fn12250(m, b7+78726, 277, b7+3254)
	a = m.M
	s = O
b:
	m.G0 = b + 144
	return s
m:
	aW = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[179])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[180])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if p == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		d = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
	d = p
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), al)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i != 0 {
		goto P
	}
	bp = 306
Q:
	e = al
	f = bp
	g = 0
a:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if i == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		r = f
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		r = f
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
d:
	by = m.G1
	Fn12250(m, by+78726, r, by+3254)
	a = m.M
	w = 0
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bP {
		s = w
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		s = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = w
	goto b
E:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	if 1073741823 < aa {
		goto S
	}
	cH = m.G5
	aU = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	ab = aU
T:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	if 1073741823 < ab {
		goto U
	}
	cL = m.G5
	aV = ab + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV
	ac = aV
V:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	if 1073741823 < ac {
		goto W
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ac + 1
W:
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	ad = j
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
	goto m
F:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aa = cF
	goto E
y:
	if l2 != 1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	cu = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	if l < 1073741824 {
		goto Y
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
Z:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Z = cw
aa:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if 1073741823 < Z {
		goto F
	}
	cA = m.G5
	aT = Z + 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aT
	aa = aT
	goto E
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
z:
	ca = m.G1
	cb = Fn12290(m, l3, l1+l2<<2, b+64, h, b+112, l2, P, ca+78760, 1)
	a = m.M
	if cb < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		R = ar
		goto ab
	}
	cc = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < as {
		goto ac
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	R = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au != 0 {
		S = au
		goto ad
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto ae
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	S = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		T = ax
		goto af
	}
	cg = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ag
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	T = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA != 0 {
		U = aA
		goto ah
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto ai
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	U = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aD != 0 {
		V = aD
		goto aj
	}
	ck = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aE {
		goto ak
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	V = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG != 0 {
		W = aG
		goto al
	}
	cm = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aH {
		goto am
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	W = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ != 0 {
		X = aJ
		goto an
	}
	co = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aK {
		goto ao
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	X = aL
an:
	if l2 != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cq != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 78760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+106331, b+32)
	a = m.M
	goto e
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto z
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if l < 1073741822 {
		goto ar
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	goto F
Y:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	if l != 1073741823 {
		goto aq
	}
	goto Z
ar:
	cy = m.G5
	aS = l + 3
	*(*int32)(unsafe.Add(a, uint32(cy))) = aS
	Z = aS
	goto aa
S:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = cJ
	goto T
U:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ac = cN
	goto V
x:
	r = 306
	goto d
N:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aY, cT)
	a = m.M
	if cU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn12252(m, ak)
	a = m.M
	if aZ == 0 {
		goto x
	}
	d = aZ
	goto B
P:
	k = 307
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bp = k
		goto Q
	}
	a3 = 0
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[182])))
	cZ = m.Env.PyDict_SetItem(m, c, cY, ae)
	a = m.M
	if !(a3 <= cZ) {
		e = a3
		f = k
		g = c
		goto a
	}
	a4 = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[183])))
	c2 = m.Env.PyDict_SetItem(m, c, c1, af)
	a = m.M
	if !(a4 <= c2) {
		e = a4
		f = k
		g = c
		goto a
	}
	a5 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[184])))
	c5 = m.Env.PyDict_SetItem(m, c, c4, ag)
	a = m.M
	if !(a5 <= c5) {
		e = a5
		f = k
		g = c
		goto a
	}
	a6 = 0
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[185])))
	c8 = m.Env.PyDict_SetItem(m, c, c7, ah)
	a = m.M
	if !(a6 <= c8) {
		e = a6
		f = k
		g = c
		goto a
	}
	a7 = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[186])))
	db = m.Env.PyDict_SetItem(m, c, da, ai)
	a = m.M
	if !(a7 <= db) {
		e = a7
		f = k
		g = c
		goto a
	}
	a8 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[187])))
	de = m.Env.PyDict_SetItem(m, c, dd, aj)
	a = m.M
	if !(a8 <= de) {
		e = a8
		f = k
		g = c
		goto a
	}
	a9 = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[188])))
	dh = m.Env.PyDict_SetItem(m, c, dg, ad)
	a = m.M
	if !(a9 <= dh) {
		e = a9
		f = k
		g = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	di = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dj = m.G10
	if am == dj {
		goto G
	}
	if di&536870912 != 0 {
		goto G
	}
	dk = m.G10
	dl = m.Env.PyType_IsSubtype(m, am, dk)
	a = m.M
	if dl == 0 {
		goto at
	}
G:
	dm = Fn12291(m, c, h)
	a = m.M
	ba = dm
au:
	bb = 0
	if bb <= ba {
		goto av
	}
	e = c
	f = 310
	g = bb
	goto a
at:
	dn = Fn12292(m, c, h)
	a = m.M
	ba = dn
	goto au
av:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = m.G32
	if do == dp {
		goto aw
	}
	q = d
	bg = b + 68
	bh = -2147483647
	ap = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bi = Fn12249(m, q, bg, bh, c)
	a = m.M
	Fn12238(m, ap)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bi != 0 {
		w = bi
		goto R
	}
	goto x
aw:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	q = an
	bg = b + 64
	bh = 2
	ap = ao
	goto ax
}
