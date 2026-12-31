//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p101"
	"unsafe"
)

func Fn293(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn294(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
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
	Fn780(m, b9+46169, e, b9+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b2+28825, b)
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
	m.Env.PyErr_SetString(m, cf, cd+38801)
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
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 6719
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 107423
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+106803, b+48)
	a = m.M
a:
	cf = m.G1
	Fn780(m, cf+6692, 1196, cf+2244)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn780(m, ca+6692, 1208, ca+2244)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn780(m, b7+6692, 1208, b7+2244)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn1035(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+55889, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn780(m, bP+6692, H, bP+2244)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1209
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G32
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn772(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1210
	goto b
n:
	bA = m.G1
	Fn780(m, bA+6692, 1208, bA+2244)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G32
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn772(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G13
	if aN == cz {
		goto ab
	}
	cA = m.G11
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G32
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn772(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[18])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn783(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn927(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+6719, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 6719
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 107423
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+106803, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 29060
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+106887, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 29060
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+55889, b+16)
	a = m.M
	goto e
aw:
	aW = 107423
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 107423
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 29060
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1038(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn783(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1210
	goto b
Q:
	bz = Fn783(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1210
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1211
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 107423
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+106803, b+48)
	a = m.M
a:
	cf = m.G1
	Fn780(m, cf+9600, 1213, cf+2244)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn780(m, ca+9600, 1223, ca+2244)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn780(m, b7+9600, 1223, b7+2244)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn1035(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+55889, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn780(m, bP+9600, H, bP+2244)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1224
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G32
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn772(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1225
	goto b
n:
	bA = m.G1
	Fn780(m, bA+9600, 1223, bA+2244)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G32
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn772(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G13
	if aN == cz {
		goto ab
	}
	cA = m.G11
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G32
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn772(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[18])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn783(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn927(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+9627, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 107423
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+106803, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 29060
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+106887, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 29060
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+55889, b+16)
	a = m.M
	goto e
aw:
	aW = 107423
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 107423
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 29060
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1038(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn783(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1225
	goto b
Q:
	bz = Fn783(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1225
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1226
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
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
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 64576
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 29060
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+106803, b+80)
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
	Fn1332(m, cx+64549, 310, cx+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 64576
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 29060
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+106803, b+112)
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
	Fn1332(m, aR+64549, 318, aR+2799)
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
	cG = Fn1408(m, l3, aG, b+136, ap, b+152, l2, U, cF+64576, ap)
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
	cB = Fn1408(m, l3, aG, b+136, am, b+152, l2, U, cA+64576, am)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[23])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24])))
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
	Fn1332(m, ck+64549, aD, ck+2799)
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
	Fn1332(m, cd+64549, 318, cd+2799)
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
	dg = m.Env.PyErr_Format(m, df, dd+71830, b)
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
	m.Env.PyErr_SetString(m, cX, cV+53319)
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
	b1 = 29060
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G34
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+55889, b+64)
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
	c4 = m.Env.PyErr_Format(m, c3, c1+106887, b+32)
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
	bc = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G34
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+55889, b+48)
	a = m.M
	I = ax
	J = c
	goto c
ax:
	bc = 107423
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
	Fn1332(m, bW+64549, bV, bW+2799)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[25])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[26])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[28])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+28825, b+16)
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
	b1 = 107423
	goto as
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, ak, R, S, al, T, am, U, an, V, b1, b2, ao, b3 int32
	var ap, b4, aq, E, b5, W, b6, F, ar, X, Y, as, Z, at, b7, au int32
	var b8, av, v, b9, aw, ax, ca, cb, cc, d, c, ay, i, az, cd, ce int32
	var cf, cg, ch, aA, ci, aB, cj, ck, aC, cl, aa, aD, ab, aE, cm, ac int32
	var cn, w, aF, aG, co, cp, cq, aH, q, aI, aJ, aK, aL, cr, ad, cs int32
	var x, aM, aN, ct, cu, cv, aO, l, cw, cx, ae, af, aP, aQ, aR, aS int32
	var y, t, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n, a2, cy, a3, cz int32
	var a4, cA, cB, u, a5, cC, cD, a6, a7, a8, a9, ba, bb, bc, h, j int32
	var cE, cF, cG, cH, bd, cI, be, cJ, cK, k, cL, bf, cM, bg, cN, cO int32
	var bh, cP, cQ, cR, cS, bi, o, bj, bk, cT, bl, cU, bm, cV, cW, bn int32
	var G, bo, cX, bp, cY, bq, cZ, c0, br, bs, bt, bu, bv, bw, c1, bx int32
	var c2, c3, H, by, bz, bA, bB, bC, bD, bE, z, A, B, C, bF, bG int32
	var ag, ah, ai, aj, e, f, g, bH, p, r, s, bI, bJ, bK, bL, I int32
	var bM, bN, J, bO, bP, K, bQ, bR, bS, L, c4, c5, c6, N, bT, bU int32
	var O, bV, bW, P, bX, bY, bZ, D int32
	var c7, c8 int64
	_, _, _ = b9, cc, c6
	Q = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == Q {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto h
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 79100
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	b9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aw = v + 7696
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto S
	}
	ax = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+106803, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bZ = m.G1
	Fn2591(m, bZ+79078, 343, bZ+2886)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 79100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29060
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, L+106803, b+32)
	a = m.M
	goto h
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
U:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
V:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	cf = m.Env.PyObject_HasAttrWithError(m, c, ce)
	a = m.M
	switch cf + 1 {
	case 0:
		e = c
		f = 349
		g = d
		goto a
	case 1:
		h = c
		j = d
		goto u
	default:
	}
	cg = m.G5
	if d != cg {
		goto W
	}
	ch = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[35])))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aB == 0 {
		goto X
	}
	cj = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, i, aA, c)
	a = m.M
	aC = cj
Y:
	cl = m.G5
	if 0 <= aC {
		goto Z
	}
	e = c
	f = 351
	g = cl
a:
	bH = m.G1
	Fn2591(m, bH+79078, f, bH+2886)
	a = m.M
	p = 0
	r = e
	s = g
e:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = p
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		D = p
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = p
	goto d
p:
	switch l2 + -2 {
	case 0:
		X = Q
		goto x
	case 1:
		goto aa
	default:
		goto P
	}
q:
	V = 0
	b1 = m.G1
	b2 = Fn2694(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, b1+79100, V)
	a = m.M
	if b2 < V {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		E = ao
		goto ab
	}
	b3 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ap {
		goto ac
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap + 1
ac:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	E = aq
ab:
	if 1 < uint32(l2) {
		d = E
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b5 == 0 {
		bS = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		d = E
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+80+W<<2)))
	if b6 == 0 {
		bS = W
		goto t
	}
	d = E
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto q
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if X != 0 {
		d = X
		goto b
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto ai
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	d = av
	goto b
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	X = F
	goto x
Q:
	aw = v + 8377
	goto R
S:
	ax = 2
	goto T
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ag
	f = ah
	g = ai
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		e = z
		f = A
		g = B
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	ag = z
	ah = A
	ai = B
	aj = C
	goto m
f:
	c1 = m.G5
	if j == c1 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if H != 0 {
		goto al
	}
	e = h
	f = 361
	g = j
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	e = c
	f = 355
	g = n
	goto a
u:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	cG = m.Env.PyObject_HasAttrWithError(m, h, cF)
	a = m.M
	switch cG + 1 {
	case 0:
		e = h
		f = 356
		g = j
		goto a
	case 1:
		goto ao
	default:
	}
	cH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[34])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if be == 0 {
		goto ap
	}
	cJ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	k = cJ
aq:
	if k != 0 {
		goto ar
	}
	e = h
	f = 357
	g = j
	goto a
W:
	aE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[38])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ac, cn)
	a = m.M
	if w == 0 {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	q = w
z:
	aI = m.Env.PyObject_IsInstance(m, d, q)
	a = m.M
	if aI != -1 {
		goto at
	}
	z = c
	A = 353
	B = d
	C = q
	goto n
X:
	ck = m.Env.PyObject_SetAttr(m, i, aA, c)
	a = m.M
	aC = ck
	goto Y
Z:
	aa = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(aD <= 1073741823) {
		p = aa
		r = c
		s = aa
		goto e
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
	p = ab
	r = c
	s = ab
	goto e
as:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aG, cp)
	a = m.M
	if cq != 0 {
		goto au
	}
	e = c
	f = 353
	g = d
	goto a
A:
	aH = Fn2594(m, ac)
	a = m.M
	if aH != 0 {
		q = aH
		goto z
	}
	e = c
	f = 353
	g = d
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if aI != 0 {
		n = d
		goto C
	}
	aL = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
	ad = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ad, cs)
	a = m.M
	if x == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		l = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	l = x
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = m.G32
	if cw == cx {
		goto aw
	}
	y = l
	t = 0
	aT = b + 68
	aU = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aV = Fn2583(m, y, aT, aU)
	a = m.M
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV != 0 {
		goto ay
	}
	e = c
	f = 354
	g = d
	goto a
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	cy = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[39])))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a4 == 0 {
		goto aA
	}
	cA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	u = cA
aB:
	if u == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	a5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if a6 != 0 {
		goto aC
	}
	e = c
	f = 355
	g = n
	goto a
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ct = m.G20
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aN, cu)
	a = m.M
	if cv != 0 {
		goto aD
	}
	e = c
	f = 354
	g = d
	goto a
H:
	aO = Fn2594(m, ad)
	a = m.M
	if aO != 0 {
		l = aO
		goto D
	}
	e = c
	f = 354
	g = d
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	y = ae
	t = af
	aT = b + 64
	aU = 2
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	n = aV
	goto C
aA:
	cB = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	u = cB
	goto aB
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	h = a6
	j = n
	goto u
aG:
	if G <= 1073741823 {
		goto aH
	}
	e = h
	f = 357
	g = j
	goto a
ao:
	cX = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bq == 0 {
		goto aI
	}
	cZ = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, i, bp, h)
	a = m.M
	br = cZ
aJ:
	if 0 <= br {
		goto f
	}
	e = h
	f = 359
	g = j
	goto a
ap:
	cK = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	k = cK
	goto aq
ar:
	cL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[41])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bg == 0 {
		goto aK
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		goto L
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, k, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		o = bh
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53319)
	a = m.M
L:
	z = h
	A = 357
	B = j
	C = k
	goto n
M:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto N
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	cT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[35])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bm == 0 {
		goto aL
	}
	cV = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, i, bl, o)
	a = m.M
	bn = cV
aM:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn < 0 {
		goto aG
	}
	if 1073741823 < G {
		goto f
	}
	bo = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
aK:
	bi = m.Env.PyObject_Call(m, k, bf, int32(0))
	a = m.M
	if bi != 0 {
		o = bi
		goto M
	}
	z = h
	A = 357
	B = j
	C = k
	goto n
aL:
	cW = m.Env.PyObject_SetAttr(m, i, bl, o)
	a = m.M
	bn = cW
	goto aM
aI:
	c0 = m.Env.PyObject_SetAttr(m, i, bp, h)
	a = m.M
	br = c0
	goto aJ
aH:
	bs = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	bt = 357
	if bs == 0 {
		ag = h
		ah = bt
		ai = j
		aj = o
		goto m
	}
	e = h
	f = bt
	g = j
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	bw = 355
	if bv != 0 {
		e = c
		f = bw
		g = n
		goto a
	}
	ag = c
	ah = bw
	ai = n
	aj = c
	goto m
g:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		p = bC
		r = h
		s = j
		goto e
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	p = bE
	r = h
	s = j
	goto e
al:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, cF, b, cG, ai, aj, aG, ak, cH, cI, r, K, cJ, cK, cL, L int32
	var aH, l, aI, e, N, cM, cN, cO, aJ, aK, cP, aL, cQ, aM, cR, cS int32
	var f, aN, aO, aP, cT, cU, aQ, aR, aS, O, cV, aT, al, am, aU, cW int32
	var an, P, Q, R, aV, S, j, D, aW, g, p, h, cX, cY, aX, cZ int32
	var ao, aY, ap, aZ, a0, aq, ar, a1, a2, c0, c1, c2, as, a3, a4, a5 int32
	var a6, a7, a8, c3, a9, c4, ba, c5, c6, bb, t, bc, bd, c7, be, c8 int32
	var bf, c9, da, db, dc, bg, bh, bi, bj, d, T, bk, dd, de, bl, bm int32
	var U, bn, df, bo, at, bp, bq, E, dg, dh, di, dj, au, br, bs, dk int32
	var dl, dm, V, bt, av, bu, bv, aw, bw, F, G, bx, by, k, bz, bA int32
	var dn, ax, s, H, bB, do, dp, bC, bD, bE, bF, bG, c, i, bH, bI int32
	var bJ, bK, bL, bM, dq, dr, n, bN, bO, ay, az, bP, bQ, ds, dt, o int32
	var bR, aA, bS, bT, bU, du, dv, dw, dx, bV, bW, bX, bY, bZ, b0, b1 int32
	var q, b2, b3, dy, aB, dz, dA, b4, b5, aC, aD, aE, b6, b7, b8, dB int32
	var b9, ca, dC, dD, dE, W, cb, cc, cd, ce, X, Y, Z, aa, cf, u int32
	var ab, ac, ad, ae, af, ag, cg, ch, I, ci, cj, ck, cl, cm, cn, co int32
	var v, w, x, y, z, A, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, B, cB, C, ah, cC, cD, cE, J int32
	var dF int64
	_, _, _, _, _ = cL, cO, dj, dm, dE
	aF = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cG = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aF {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 107423
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+106803, b+48)
	a = m.M
a:
	cE = m.G1
	Fn2591(m, cE+10002, 1206, cE+2886)
	a = m.M
	J = 0
c:
	m.G0 = b + 112
	return J
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		J = C
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		J = C
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		J = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	J = C
	goto c
b:
	cB = m.G1
	Fn2591(m, cB+10002, B, cB+2886)
	a = m.M
	C = aI
	goto i
X:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[43])))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto Y
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	f = cR
Z:
	aN = 1207
	if f != 0 {
		goto aa
	}
	aO = 0
	al = aO
	am = aO
z:
	aU = 0
	v = al
	w = aN
	x = 0
	y = am
	z = aU
	A = aU
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto B
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if z == 0 {
		B = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		B = w
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		B = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = w
	goto b
ab:
	if r == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	aI = 0
	e = m.Env.PyList_New(m, aI)
	a = m.M
	if e != 0 {
		goto X
	}
	B = 1207
	goto b
x:
	if l2 != 1 {
		goto W
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	l = L
	goto n
y:
	ak = 0
	cH = m.G1
	cI = Fn2694(m, l3, l1+l2<<2, b+104, ak, b+100, l2, ai, cH+10025, ak)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cI < ak {
		goto ab
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 107423
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, K+106803, b+80)
	a = m.M
	goto a
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto y
Y:
	cS = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	f = cS
	goto Z
d:
	aW = 0
	g = aW
	p = S
	h = aW
o:
	if D != 0 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX != cY {
		goto af
	}
	if aX <= p {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cZ+p<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY < 1073741824 {
		a0 = aY
		aq = ao
		goto C
	}
	ar = ao
D:
	d = ar
	T = p + 1
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G13
	if bk == dd {
		goto ah
	}
	de = m.G11
	if bk != de {
		goto ai
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl != 2 {
		E = bl
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		bo = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = df
aj:
	at = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp <= 1073741823 {
		bv = U
		aw = at
		bw = bp
		goto F
	}
	F = U
	G = at
G:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		c = F
		i = G
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by == 0 {
		bE = F
		bF = d
		bG = G
		goto H
	}
	c = F
	i = G
f:
	if h == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ak:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, dr, b+104, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ay = 1208
	az = 0
	if n == az {
		aD = ay
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
al:
	bQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto s
	}
	aA = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		bT = aA
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS
am:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o == 0 {
		aD = ay
		goto r
	}
	du = m.G26
	if o == du {
		goto J
	}
	dv = m.G14
	if o == dv {
		goto J
	}
	dw = m.G5
	if o != dw {
		goto an
	}
J:
	dx = m.G26
	bY = base.B2i32(o == dx)
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if bY != 0 {
		g = i
		p = T
		h = c
		goto o
	}
	b1 = 1207
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		aD = b1
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dy <= aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dz+aB<<2))) = q
	g = i
	p = T
	h = c
	goto o
L:
	if 1073741823 < an {
		S = P
		j = Q
		D = R
		goto d
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		S = P
		j = Q
		D = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = P
	j = Q
	D = R
	goto d
as:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	an = cW
	P = -1
	Q = O
	R = aT
	goto L
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G11
	if aP == cT {
		goto at
	}
	cU = m.G13
	if aP != cU {
		goto au
	}
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ <= 1073741823 {
		goto av
	}
	S = 0
	j = f
	D = 0
	goto d
au:
	O = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if O != 0 {
		goto aw
	}
	al = f
	am = 0
	goto z
av:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 0
	an = aR
	P = aS
	Q = f
	R = aS
	goto L
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if aT != 0 {
		goto as
	}
	al = f
	am = O
	goto z
M:
	if I == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	v = ci
	w = cm
	x = cj
	y = j
	z = ck
	A = cl
	goto A
g:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	I = ac
	ci = ab
	cj = ad
	ck = ae
	cl = af
	cm = ag
	goto M
u:
	cf = 1207
	if h == 0 {
		I = g
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = cf
		goto M
	}
	u = h
	ab = X
	ac = g
	ad = Y
	ae = Z
	af = aa
	ag = cf
	goto g
O:
	X = 0
	Y = cc
	Z = cd
	aa = ce
	goto u
h:
	cb = 0
	X = d
	Y = cb
	Z = cb
	aa = W
	goto u
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = Fn2729(m)
	a = m.M
	if dB != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if s != 0 {
		goto ay
	}
	ca = 29060
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	dC = m.G34
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, b9+55889, b+32)
	a = m.M
ax:
	cc = s
	cd = 0
	ce = 0
	goto O
aA:
	aE = 0
	u = c
	ab = aE
	ac = i
	ad = az
	ae = aE
	af = aE
	ag = aD
	goto g
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if h == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if ba == 0 {
		goto aB
	}
	c5 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, a9, e)
	a = m.M
	bb = c5
aC:
	t = 0
	if bb < t {
		v = t
		w = aN
		x = t
		y = t
		z = t
		A = t
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[35])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bf == 0 {
		goto aD
	}
	c9 = m.G5
	da = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l, be, c9)
	a = m.M
	bg = da
aE:
	if 0 <= bg {
		goto aF
	}
	B = 1209
	goto b
ae:
	a1 = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a1 != 0 {
		d = a1
		T = p
		goto ag
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn2615(m, a2, c1)
	a = m.M
	if c2 != 0 {
		goto aG
	}
	as = 0
	cc = as
	cd = as
	ce = as
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
	ar = aq
	goto D
af:
	if aX <= p {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+16+p<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		ar = ap
		goto D
	}
	a0 = aZ
	aq = ap
	goto C
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aB:
	c6 = m.Env.PyObject_SetAttr(m, l, a9, e)
	a = m.M
	bb = c6
	goto aC
aD:
	db = m.G5
	dc = m.Env.PyObject_SetAttr(m, l, be, db)
	a = m.M
	bg = dc
	goto aE
aF:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		C = bh
		goto i
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	C = bj
	goto i
H:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	c = bE
	i = bG
	goto f
ai:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto aH
	}
	W = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	F = bv
	G = aw
	goto G
aI:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bt + 1
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bu {
		F = V
		G = av
		goto G
	}
	bv = V
	aw = av
	bw = bu
	goto F
E:
	if E < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dg = m.G1
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+106887, b)
	a = m.M
	W = 0
	goto h
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq == 2 {
		goto aI
	}
	E = bq
	goto E
aK:
	au = 0
	if E < au {
		W = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = m.G1
	if E == 1 {
		goto aL
	}
	bs = 29060
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	dk = m.G34
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, br+55889, b+16)
	a = m.M
	W = au
	goto h
aL:
	bs = 107423
	goto aM
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		b6 = 0
		goto P
	}
	H = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if H == 0 {
		b6 = 1
		goto P
	}
	bB = 0
	do = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dp = Fn2728(m, do, 2)
	a = m.M
	if !(bB <= dp) {
		X = bB
		Y = s
		Z = k
		aa = H
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		c = s
		i = H
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		c = s
		i = H
		goto f
	}
	bE = s
	bF = k
	bG = H
	goto H
r:
	goto aA
an:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bV <= bW {
		bY = bW
		goto ao
	}
	bX = 0
	u = c
	ab = o
	ac = i
	ad = bX
	ae = bV
	af = bX
	ag = ay
	goto g
ar:
	dA = m.Env.PyList_Append(m, e, q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aC = 0
	if dA == aC {
		g = i
		p = T
		h = c
		goto o
	}
	u = c
	ab = q
	ac = i
	ad = az
	ae = aC
	af = aC
	ag = b1
	goto g
ay:
	ca = 107423
	goto az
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
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 64576
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 29060
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+106803, b+80)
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
	Fn2925(m, cx+64459, 124, cx+873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 64576
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 29060
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+106803, b+112)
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
	Fn2925(m, aR+64459, 133, aR+873)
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
	cG = Fn3010(m, l3, aH, b+136, ap, b+152, l2, U, cF+64576, ap)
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
	cB = Fn3010(m, l3, aH, b+136, am, b+152, l2, U, cA+64576, am)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[49])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[50])))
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
	Fn2925(m, ck+64459, aE, ck+873)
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
	Fn2925(m, cd+64459, 133, cd+873)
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
	dg = m.Env.PyErr_Format(m, df, dd+71830, b)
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
	m.Env.PyErr_SetString(m, cX, cV+53319)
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
	b1 = 29060
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G34
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+55889, b+64)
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
	c4 = m.Env.PyErr_Format(m, c3, c1+106887, b+32)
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
	bc = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G34
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+55889, b+48)
	a = m.M
	I = ay
	J = c
	goto c
ax:
	bc = 107423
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
	Fn2925(m, bW+64459, bV, bW+873)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[51])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+28825, b+16)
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
	b1 = 107423
	goto as
}
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cx, b, cy, c, cz, aF, cA, cB, cC, cD, aG, ao, cE, aH, cF, cG int32
	var n, cH, aI, cI, aJ, cJ, cK, h, aK, aL, cL, aM, cM, aN, ap, cN int32
	var cO, aO, cP, cQ, cR, cS, aP, l, aQ, aR, aS, aT, cT, cU, aU, aV int32
	var aq, aW, aX, aY, cV, u, aZ, cW, cX, cY, a0, a1, cZ, c0, a2, a3 int32
	var a4, G, c1, c2, c3, c4, a5, a6, c5, X, a7, c6, c7, c8, c9, a8 int32
	var da, a9, db, dc, j, dd, de, df, dg, ba, bb, bc, bd, be, k, v int32
	var bf, w, bg, H, bh, dh, di, i, bi, bj, bk, bl, Y, bm, dj, dk int32
	var bn, bo, bp, Z, dl, bq, dm, aa, ar, ab, ac, br, g, ad, I, o int32
	var dn, do, bs, dp, as, bt, at, bu, bv, au, av, bw, bx, dq, dr, ds int32
	var by, bz, dt, bA, du, dv, bB, aw, bC, bD, J, ax, bE, dw, dx, dy int32
	var dz, p, dA, K, bF, L, bG, dB, dC, B, bH, bI, C, bJ, bK, bL int32
	var bM, dD, bN, dE, dF, dG, bO, bP, bQ, bR, bS, bT, ae, af, bU, bV int32
	var D, bW, bX, dH, dI, E, bY, bZ, ay, dJ, b0, b1, b2, b3, b4, b5 int32
	var b6, dK, az, dL, N, b7, b8, dM, dN, dO, b9, q, dP, dQ, aA, aB int32
	var ca, cb, cc, cd, O, ce, F, cf, dR, cg, ch, ci, cj, ck, ag, ah int32
	var ai, cl, x, y, z, A, r, cm, cn, aj, ak, al, am, co, cp, P int32
	var Q, R, S, T, U, cq, cr, V, W, s, t, cs, ct, d, e, f int32
	var aC, dS, cu, an, aD, aE, cv, cw int32
	_, _ = cY, c8
	cx = m.G0
	b = cx - 32
	m.G0 = b
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cy != 0 {
		cv = b
		cw = 0
		goto P
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = m.G5
	if l2 == cz {
		goto Q
	}
	aF = 1155
	if l2 == 0 {
		d = l0
		e = b
		f = aF
		goto a
	}
	cA = m.G1
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+68460)
	a = m.M
	d = l0
	e = b
	f = aF
a:
	aC = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dS == aC {
		an = d
		aD = e
		aE = aC
		goto n
	}
	cu = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, cu+56406, f, cu+1634)
	a = m.M
	an = d
	aD = e
	aE = aC
n:
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = -1
	Fn3822(m, an)
	a = m.M
	cv = aD
	cw = aE
P:
	m.G0 = cv + 32
	return cw
Q:
	cD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[57])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aH == 0 {
		goto R
	}
	cF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ao, aG)
	a = m.M
	n = cF
S:
	if n != 0 {
		goto T
	}
	d = l0
	e = b
	f = 1156
	goto a
R:
	cG = m.Env.PyObject_GetAttr(m, ao, aG)
	a = m.M
	n = cG
	goto S
T:
	cH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aJ == 0 {
		goto U
	}
	cJ = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, aI)
	a = m.M
	h = cJ
V:
	if h != 0 {
		goto W
	}
	S = 0
	T = n
	U = 1156
o:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		V = S
		W = U
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		V = S
		W = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = S
	W = U
h:
	if V == 0 {
		d = l0
		e = b
		f = W
		goto a
	}
	s = V
	t = W
d:
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		d = l0
		e = b
		f = t
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		d = l0
		e = b
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = l0
	e = b
	f = t
	goto a
U:
	cK = m.Env.PyObject_GetAttr(m, n, aI)
	a = m.M
	h = cK
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[59])))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aN == 0 {
		goto X
	}
	ap = 1156
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		s = h
		t = ap
		goto d
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, h, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aO != 0 {
		l = aO
		goto q
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		s = h
		t = ap
		goto d
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53319)
	a = m.M
	s = h
	t = ap
	goto d
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 1
Y:
	aT = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	aU = m.Env.PyObject_VectorcallMethod(m, cU, b+20, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto i
	}
	aq = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		aX = aq
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW
Z:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if aU != 0 {
		goto aa
	}
	d = l0
	e = b
	f = 1156
	goto a
X:
	aP = m.Env.PyObject_Call(m, h, aM, int32(0))
	a = m.M
	if aP != 0 {
		l = aP
		goto q
	}
	s = h
	t = 1156
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if u == 0 {
		aZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 59568
		cW = m.G17
		cX = *(*int32)(unsafe.Add(a, uint32(cW)))
		cY = m.Env.PyErr_Format(m, cX, aZ+67870, b)
		a = m.M
		d = l0
		e = b
		f = 1157
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
ab:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	a2 = m.Env.PyObject_VectorcallMethod(m, c0, b+20, int32(-2147483647), a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if a2 == 0 {
		d = l0
		e = b
		f = 1157
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = m.G26
	if G == c1 {
		goto t
	}
	c2 = m.G14
	if G == c2 {
		goto t
	}
	c3 = m.G5
	if G != c3 {
		goto ac
	}
t:
	c4 = m.G26
	a6 = base.B2i32(G == c4)
ad:
	if a6 == 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if X != 0 {
		goto ae
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7 + 59568
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, a7+67870, b+16)
	a = m.M
	d = l0
	e = b
	f = 1158
	goto a
ac:
	a5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto ad
	}
	d = l0
	e = b
	f = 1158
	goto a
e:
	if Q == 0 {
		V = P
		W = R
		goto h
	}
	S = P
	T = Q
	U = R
	goto o
u:
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		P = aj
		Q = ak
		R = al
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		P = aj
		Q = ak
		R = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = aj
	Q = ak
	R = al
	goto e
c:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto v
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if A == 0 {
		P = x
		Q = y
		R = z
		goto e
	}
	aj = x
	ak = y
	al = z
	am = A
	goto u
f:
	cl = 0
	x = cl
	y = cl
	z = ag
	A = ah
	r = ai
	goto c
b:
	b6 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[64])))
	dL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dK, az, dL)
	a = m.M
	if N == 0 {
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		q = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
	q = N
w:
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dQ = m.G32
	if dP == dQ {
		goto ag
	}
	O = q
	ce = b + 24
	F = 0
	cf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dR
	cg = Fn3796(m, O, ce, cf)
	a = m.M
	if F == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if cg != 0 {
		an = l0
		aD = b
		aE = cg
		goto n
	}
y:
	d = l0
	e = b
	f = 1165
	goto a
ae:
	c9 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[65])))
	da = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if a9 == 0 {
		goto ai
	}
	db = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	j = db
aj:
	if j != 0 {
		goto ak
	}
	d = l0
	e = b
	f = 1158
	goto a
ai:
	dc = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	j = dc
	goto aj
ak:
	dd = m.G26
	if j == dd {
		goto z
	}
	de = m.G14
	if j == de {
		goto z
	}
	df = m.G5
	if j != df {
		goto al
	}
z:
	dg = m.G26
	bc = base.B2i32(j == dg)
am:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if bc == 0 {
		goto b
	}
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k != 0 {
		goto an
	}
	d = l0
	e = b
	f = 1159
	goto a
al:
	ba = 0
	bb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ba <= bb {
		bc = bb
		goto am
	}
	ag = 1158
	ah = ba
	ai = j
	goto f
an:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
ao:
	w = 1159
	bg = 0
	H = m.Env.PyList_New(m, bg)
	a = m.M
	if H == 0 {
		x = 0
		y = bg
		z = w
		A = v
		r = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bh = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	i = m.Env.PyObject_VectorcallMethod(m, di, b+20, int32(-2147483645), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	Y = 0
	if i == Y {
		ag = w
		ah = Y
		ai = k
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G11
	if bm == dj {
		goto ap
	}
	dk = m.G13
	if bm != dk {
		goto aq
	}
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if bn <= 1073741823 {
		goto ar
	}
	g = i
	ad = 0
	I = 0
k:
	o = ad
l:
	if I != 0 {
		goto as
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dn != do {
		goto at
	}
	if bs <= o {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dp+o<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if bt < 1073741824 {
		bv = bt
		au = as
		goto D
	}
	av = as
E:
	bT = av
	ae = o + 1
au:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	if af == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bW + 1
av:
	bX = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = m.Env.PyObject_VectorcallMethod(m, dI, b+20, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	ay = 0
	if E == ay {
		b2 = g
		b3 = w
		b4 = ay
		b5 = k
		goto G
	}
	dJ = m.Env.PySet_Add(m, k, E)
	a = m.M
	if dJ != 0 {
		x = g
		y = E
		z = w
		A = ay
		r = k
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		o = ae
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		o = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = ae
	goto l
H:
	if 1073741823 < ar {
		g = aa
		ad = ab
		I = ac
		goto k
	}
	br = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		g = aa
		ad = ab
		I = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aa
	ad = ab
	I = ac
	goto k
aq:
	Z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Z != 0 {
		goto aw
	}
	x = 0
	y = i
	z = w
	A = Y
	r = k
	goto c
ar:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 0
	aa = i
	ar = bo
	ab = bp
	ac = bp
	goto H
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dl)+112))
	if bq == 0 {
		x = Z
		y = i
		z = w
		A = Y
		r = k
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = Z
	ar = dm
	ab = -1
	ac = bq
	goto H
G:
	x = b2
	y = 0
	z = b3
	A = b4
	r = b5
	goto c
I:
	b2 = bQ
	b3 = bR
	b4 = 0
	b5 = bS
	goto G
g:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	dt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = Fn3991(m, dt, k)
	a = m.M
	if 0 <= bA {
		goto ax
	}
	d = l0
	e = b
	f = 1160
	goto a
as:
	bw = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bw != 0 {
		bT = bw
		ae = o
		goto au
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn3845(m, bx, dr)
	a = m.M
	if ds == 0 {
		bQ = g
		bR = w
		bS = k
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(au))) = bv + 1
	av = au
	goto E
at:
	if bs <= o {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+16+o<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		av = at
		goto E
	}
	bv = bu
	au = at
	goto D
ax:
	if bA == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	dv = m.G9
	bB = Fn3796(m, dv, b+24, -2147483647)
	a = m.M
	if bB == 0 {
		d = l0
		e = b
		f = 1161
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		d = l0
		e = b
		f = 1162
		goto a
	}
	ax = 0
	bE = 1162
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[67])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dz = m.Env.PyDict_SetItem(m, J, dx, dy)
	a = m.M
	if dz < ax {
		ag = bE
		ah = ax
		ai = J
		goto f
	}
	p = m.Env.PyList_New(m, int32(1))
	a = m.M
	if p == 0 {
		ag = bE
		ah = ax
		ai = J
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
ay:
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L == 0 {
		S = p
		T = K
		U = 1163
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	bG = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	B = m.Env.PyObject_VectorcallMethod(m, dC, b+20, int32(-2147483645), int32(0))
	a = m.M
	Fn3769(m, K)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if B == 0 {
		s = p
		t = 1162
		goto d
	}
	C = m.Env.PyNumber_Add(m, p, B)
	a = m.M
	if C == 0 {
		bQ = p
		bR = 1162
		bS = B
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	dD = m.G1
	bN = 0
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[66])))
	dG = m.Env.PyObject_SetItem(m, dE, dF, C)
	a = m.M
	if !(bN <= dG) {
		aj = bN
		ak = 0
		al = 1162
		am = C
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
af:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto az
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, b8, dN)
	a = m.M
	if dO == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	b9 = Fn3814(m, az)
	a = m.M
	if b9 == 0 {
		goto y
	}
	q = b9
	goto w
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cb + 1
aB:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	O = aA
	ce = b + 20
	F = aB
	cf = 2
	goto ah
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
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[69])))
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
	cM = m.Env.PyErr_Format(m, cL, aS+96915, b+48)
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
	t = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 29060
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, S+106803, b+16)
	a = m.M
	goto a
T:
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[72])))
	an = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[73])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, am+96915, b)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[72])))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[74])))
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
	v = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[75])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[76])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[77])))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		d = ar
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[77])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[72])))
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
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
	x = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[79])))
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		z = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + 1
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[79])))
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
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cq, b, aE, al, am, aF, an, aG, ao, aH, ap, cr, cs, aI, ct int32
	var aJ, cu, aK, F, cv, aq, cw, G, aL, ar, as, aM, at, aN, cx, aO int32
	var cy, aP, z, cz, aQ, aR, cA, cB, cC, j, aS, H, aT, cD, cE, aU int32
	var I, cF, aV, cG, aW, cH, d, au, cI, cJ, h, aX, aY, aZ, a0, a1 int32
	var a2, a3, cK, cL, av, J, a4, a5, a6, a7, cM, a8, cN, a9, cO, cP int32
	var f, ba, cQ, cR, bb, bc, bd, be, bf, K, cS, bg, cT, aw, L, N int32
	var O, bh, P, c, A, k, l, cU, cV, bi, cW, ax, bj, ay, bk, az int32
	var bl, aA, bm, bn, cX, cY, cZ, bo, bp, bq, br, bs, bt, e, aB, bu int32
	var bv, bw, c0, aC, c1, B, bx, by, c2, c3, c4, bz, q, bA, bB, bC int32
	var c5, bD, c6, bE, c7, c8, t, bF, bG, c9, bH, da, bI, db, bJ, dc int32
	var dd, bK, de, bL, df, dg, g, bM, bN, dh, di, i, bO, aD, bP, bQ int32
	var bR, dj, dk, dl, dm, bS, bT, bU, bV, dn, bW, do, bX, dp, bY, dq int32
	var dr, C, bZ, b0, D, Q, R, S, b1, b2, n, o, p, b3, b4, T int32
	var U, u, v, w, x, b5, V, W, X, Y, Z, aa, ab, ac, b6, b7 int32
	var r, s, y, b8, b9, ca, cb, ad, cc, cd, ae, ce, cf, af, cg, ch int32
	var ci, ag, ds, dt, du, ah, cj, ck, ai, cl, cm, aj, cn, co, cp, E int32
	var dv, dw int64
	_, _, _ = cz, cC, du
	ak = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == ak {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 40462
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	cz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aQ = z + 7696
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto V
	}
	aR = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, z+106803, b)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	cp = m.G1
	Fn6255(m, cp+40436, 3045, cp+2714)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 40462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 29060
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ag+106803, b+32)
	a = m.M
	goto i
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
X:
	cD = m.G5
	if j != cD {
		d = j
		goto g
	}
	cE = m.G5
	aU = 0
	I = m.Env.PySet_New(m, aU)
	a = m.M
	if I != 0 {
		goto Y
	}
	u = aU
	v = cE
	w = 3049
	x = 0
b:
	b5 = m.G1
	Fn6255(m, b5+40436, w, b5+2714)
	a = m.M
	V = u
	W = 0
	X = v
	Y = x
y:
	if Y == 0 {
		r = V
		s = W
		y = X
		goto l
	}
	Z = V
	aa = W
	ab = X
	ac = Y
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = Z
	s = aa
	y = ab
l:
	if r == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		E = s
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		E = s
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		E = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = s
	goto f
t:
	switch l2 + -2 {
	case 0:
		ar = ak
		goto A
	case 1:
		goto aa
	default:
		goto S
	}
u:
	ap = 0
	cr = m.G1
	cs = Fn6687(m, l3, l1+l2<<2, b+64, ap, b+80, l2, al, cr+40462, ap)
	a = m.M
	if cs < ap {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		F = aI
		goto ab
	}
	ct = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aJ {
		goto ac
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aJ + 1
ac:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	F = aK
ab:
	if 1 < uint32(l2) {
		j = F
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cv == 0 {
		ci = l2
		goto x
	}
	aq = l2 + 1
	if aq == 2 {
		j = F
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+80+aq<<2)))
	if cw == 0 {
		ci = aq
		goto x
	}
	j = F
	goto a
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto u
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto v
R:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto w
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if ar != 0 {
		j = ar
		goto a
	}
	cx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto ai
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	j = aP
	goto a
aa:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ar = G
	goto A
T:
	aQ = z + 8377
	goto U
V:
	aR = 2
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[82])))
	h = Fn6235(m, cJ, b+68, -2147483647, au)
	a = m.M
	if h != 0 {
		goto ak
	}
	u = au
	v = d
	w = 3050
	x = 0
	goto b
Y:
	cF = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aV {
		d = I
		goto g
	}
	cG = m.G5
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	if aW != 0 {
		d = I
		goto g
	}
	cH = m.G5
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	d = I
	goto g
ak:
	aX = 0
	aY = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if !(aX <= aY) {
		u = aX
		v = d
		w = 3051
		x = h
		goto b
	}
	if aY != 1 {
		goto al
	}
	aZ = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		a2 = aZ
		goto am
	}
	a1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	a2 = a1
am:
	Z = 0
	aa = a2
	ab = d
	ac = h
	goto Z
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), av)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if J == 0 {
		u = av
		v = d
		w = 3053
		x = h
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	cM = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[84])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a9 == 0 {
		goto ao
	}
	cO = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, H, a8)
	a = m.M
	f = cO
ap:
	if f != 0 {
		goto aq
	}
	u = av
	v = d
	w = 3054
	x = h
	goto b
ao:
	cP = m.Env.PyObject_GetAttr(m, H, a8)
	a = m.M
	f = cP
	goto ap
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = m.G11
	if ba == cQ {
		goto ar
	}
	cR = m.G13
	if ba != cR {
		goto as
	}
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb <= 1073741823 {
		goto at
	}
	P = 0
	c = f
	A = 0
p:
	k = 0
	l = P
D:
	if A != 0 {
		goto au
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cU != cV {
		goto av
	}
	if bi <= l {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cW+l<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bj < 1073741824 {
		az = ax
		bl = bj
		goto E
	}
	aA = ax
F:
	e = aA
	aB = l + 1
aw:
	if k == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bw = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	aC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[86])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aC, c1)
	a = m.M
	if B == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		q = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bx + 1
	q = B
G:
	bA = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if bA != -1 {
		goto ay
	}
	bZ = q
	b0 = 3055
az:
	D = bZ
	Q = e
	R = c
	S = b0
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if R == 0 {
		T = Q
		U = S
		goto r
	}
	n = Q
	o = R
	p = S
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		T = n
		U = p
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		T = n
		U = p
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = n
	U = p
r:
	u = T
	v = d
	w = U
	x = h
	goto b
J:
	n = e
	o = c
	p = 3055
	goto c
K:
	if 1073741823 < aw {
		P = L
		c = N
		A = O
		goto p
	}
	bh = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		P = L
		c = N
		A = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	P = L
	c = N
	A = O
	goto p
as:
	be = 3054
	bf = 0
	K = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if K != 0 {
		goto aA
	}
	D = f
	Q = bf
	R = 0
	S = be
	goto H
at:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	bd = 0
	aw = bc
	L = bd
	N = f
	O = bd
	goto K
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bg == 0 {
		D = f
		Q = bf
		R = K
		S = be
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cT
	L = -1
	N = K
	O = bg
	goto K
d:
	V = e
	W = C
	X = d
	Y = h
	goto y
L:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dr = m.G26
	C = dr
	goto d
aB:
	dn = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bW {
		goto aC
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(do))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = m.G26
	if 1073741823 < bX {
		C = dp
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dq = m.G26
	if bY != 0 {
		C = dq
		goto d
	}
	goto L
h:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bq = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G14
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	bt = bs
aD:
	V = k
	W = bt
	X = d
	Y = h
	goto y
au:
	bm = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bm != 0 {
		e = bm
		aB = l
		goto aw
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto h
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn6292(m, bn, cY)
	a = m.M
	if cZ != 0 {
		goto aE
	}
	n = k
	o = c
	p = 3054
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(az))) = bl + 1
	aA = az
	goto F
av:
	if bi <= l {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		aA = ay
		goto F
	}
	az = ay
	bl = bk
	goto E
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aF
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, by, c3)
	a = m.M
	if c4 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn6258(m, aC)
	a = m.M
	if bz == 0 {
		goto J
	}
	q = bz
	goto G
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if bA == 0 {
		k = e
		l = aB
		goto D
	}
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[87])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bE == 0 {
		goto aG
	}
	c7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	t = c7
aH:
	if t != 0 {
		goto aI
	}
	n = e
	o = c
	p = 3057
	goto c
aG:
	c8 = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	t = c8
	goto aH
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if t != aS {
		goto aJ
	}
	c9 = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bH {
		goto aK
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	db = m.G26
	if 1073741823 < bI {
		C = db
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	dc = m.G26
	if bJ != 0 {
		C = dc
		goto d
	}
	goto L
aJ:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[87])))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bL == 0 {
		goto aL
	}
	df = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, e, bK)
	a = m.M
	g = df
aM:
	bM = 3059
	if g != 0 {
		goto aN
	}
	n = e
	o = c
	p = bM
	goto c
aL:
	dg = m.Env.PyObject_GetAttr(m, e, bK)
	a = m.M
	g = dg
	goto aM
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto s
	}
	aD = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		bQ = aD
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP
aP:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if i == 0 {
		n = e
		o = c
		p = bM
		goto c
	}
	dj = m.G26
	if i == dj {
		goto P
	}
	dk = m.G14
	if i == dk {
		goto P
	}
	dl = m.G5
	if i != dl {
		goto aQ
	}
P:
	dm = m.G26
	bT = base.B2i32(i == dm)
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if bT == 0 {
		k = e
		l = aB
		goto D
	}
	goto aB
aQ:
	bS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bS {
		bT = bS
		goto aR
	}
	bZ = i
	b0 = 3059
	goto az
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, ca, b, cb, af, ag, au, cc, cd, u, X, ce, cf, cg, Y, av int32
	var v, aw, j, ch, ah, ci, I, ax, Z, cj, ck, cl, ay, az, aA, cm int32
	var cn, co, aB, h, cp, aC, cq, cr, cs, ai, ct, cu, aj, ak, aD, aE int32
	var aF, aG, A, aH, J, aI, cv, aJ, d, aK, aL, aM, aN, aa, ab, aO int32
	var cw, cx, aP, aQ, ac, aR, cy, aS, al, aT, aU, K, cz, cA, cB, cC int32
	var aV, aW, cD, cE, cF, ad, aX, am, aY, aZ, a0, an, L, N, a1, a2 int32
	var f, a3, a4, cG, ao, k, w, a5, cH, cI, a6, a7, a8, a9, ba, c int32
	var e, cJ, cK, cL, cM, bb, bc, bd, be, bf, ap, bg, cN, cO, cP, cQ int32
	var bh, cR, aq, cS, O, bi, bj, cT, cU, cV, bk, i, cW, bl, cX, bm int32
	var cY, cZ, g, bn, bo, c0, l, bp, c1, bq, c2, c3, P, br, bs, c4 int32
	var c5, ar, as, bt, bu, bv, bw, bx, B, by, Q, bz, bA, bB, bC, bD int32
	var bE, bF, bG, c6, c7, n, bH, c8, c9, da, bI, db, dc, bJ, bK, bL int32
	var bM, dd, de, df, dg, bN, bO, bP, dh, bQ, bR, di, dj, dk, bS, C int32
	var R, S, D, T, U, bT, bU, E, F, G, H, V, bV, bW, bX, bY int32
	var o, p, q, bZ, b0, b1, r, s, t, b2, x, y, z, b3, b4, b5 int32
	var b6, ae, b7, b8, b9, W int32
	var dl int64
	_, _, _, _, _, _, _, _, _ = cg, cl, cs, cC, cF, cP, da, dg, dk
	at = 0
	ca = m.G0
	b = ca - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	cb = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	if l3 == at {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z + 55792
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z + 107423
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, Z+106803, b+112)
	a = m.M
c:
	b9 = m.G1
	Fn8163(m, b9+55755, 386, b9+1010)
	a = m.M
	W = 0
d:
	m.G0 = b + 192
	return W
e:
	if x == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ae == 0 {
		W = y
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		W = y
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		W = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	W = y
	goto d
a:
	b2 = m.G1
	Fn8163(m, b2+55755, t, b2+1010)
	a = m.M
	x = r
	y = 0
	z = s
	goto e
s:
	b1 = 0
	r = b1
	s = b1
	t = 388
	goto a
j:
	cp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cp != 0 {
		goto R
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 50678
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, aC+67870, b)
	a = m.M
	ai = 0
	R = ai
	S = ai
	D = h
	T = 388
	U = ai
k:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if U != 0 {
		goto S
	}
	r = R
	s = S
	t = T
	goto a
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto U
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aA, cn)
	a = m.M
	if co == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aB = Fn8166(m, ah)
	a = m.M
	if aB == 0 {
		goto s
	}
	h = aB
	goto j
V:
	if u == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
l:
	aw = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	ah = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ah, ci)
	a = m.M
	if I == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		h = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
	h = I
	goto j
q:
	if l2 != 1 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	v = Y
	goto l
r:
	cc = m.G1
	cd = Fn8352(m, l3, l1+l2<<2, b+176, b+172, l2, af, cc+55792)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cd < 0 {
		goto V
	}
	if l2 != 0 {
		v = u
		goto l
	}
	if u != 0 {
		v = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X + 55792
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X + 107423
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, X+106803, b+144)
	a = m.M
	goto c
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ag
	goto r
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ <= 1073741823 {
		goto Y
	}
	r = ab
	s = 0
	t = aa
	goto a
b:
	r = o
	s = p
	t = q
	goto a
m:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if E == 0 {
		o = F
		p = G
		q = H
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		o = F
		p = G
		q = H
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		o = F
		p = G
		q = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	p = G
	q = H
	goto b
R:
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G32
	if ct == cu {
		goto Z
	}
	A = 0
	aH = b + 180
	J = h
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = v
	cv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cv
	aJ = 0
	d = Fn8156(m, J, aH, aI, aJ)
	a = m.M
	if A == aJ {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	aa = 388
	ab = 0
	if d != 0 {
		goto ab
	}
	r = ab
	s = 0
	t = aa
	goto a
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	A = ak
	aH = b + 176
	J = aj
	aI = 3
	goto aa
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G13
	if aO == cw {
		goto ae
	}
	cx = m.G11
	if aO != cx {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != 2 {
		K = aP
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		aS = aQ
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = cy
ag:
	al = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if aT <= 1073741823 {
		aZ = aT
		a0 = ac
		an = al
		goto y
	}
	L = ac
	N = al
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		c = L
		e = N
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		a8 = d
		a9 = L
		ba = N
		goto A
	}
	c = L
	e = N
g:
	cJ = m.G26
	if c == cJ {
		goto B
	}
	cK = m.G14
	if c == cK {
		goto B
	}
	cL = m.G5
	if c != cL {
		goto ah
	}
B:
	cM = m.G26
	be = base.B2i32(c == cM)
ai:
	if be == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if bf <= 1073741823 {
		goto ak
	}
	x = c
	y = v
	z = e
	goto e
C:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto D
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	dh = Fn8385(m)
	a = m.M
	if dh != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bQ = m.G1
	if k != 0 {
		goto am
	}
	bR = 29060
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ + bR
	di = m.G34
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bQ+55889, b+96)
	a = m.M
al:
	bS = 388
	C = 0
	if k == C {
		r = C
		s = C
		t = bS
		goto a
	}
	R = C
	S = C
	D = k
	T = bS
	U = C
	goto k
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	R = a5
	S = 0
	D = k
	T = 388
	U = f
	goto k
A:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	c = a9
	e = ba
	goto g
af:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	k = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if k != 0 {
		goto ap
	}
	bN = 0
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
	L = a0
	N = an
	goto z
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
ar:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= aY {
		L = ad
		N = am
		goto z
	}
	aZ = aY
	a0 = ad
	an = am
	goto y
x:
	if K < 3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	cz = m.G1
	cA = m.G34
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, cz+106887, b+64)
	a = m.M
	goto f
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU == 2 {
		goto aq
	}
	K = aU
	goto x
as:
	if K < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	aV = m.G1
	if K == 1 {
		goto at
	}
	aW = 29060
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV + aW
	cD = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aV+55889, b+80)
	a = m.M
	goto f
at:
	aW = 107423
	goto au
ap:
	w = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		bN = 1
		goto C
	}
	a5 = 0
	cH = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cI = Fn8382(m, cH, 2)
	a = m.M
	if cI < a5 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		c = k
		e = w
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		c = k
		e = w
		goto g
	}
	a8 = f
	a9 = k
	ba = w
	goto A
ah:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		be = bb
		goto ai
	}
	o = c
	p = e
	q = 389
	goto b
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ap != 0 {
		goto av
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg + 40926
	cN = m.G17
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, bg+67870, b+16)
	a = m.M
	o = c
	p = e
	q = 391
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
	x = c
	y = v
	z = e
	goto e
av:
	cQ = m.G5
	if ap != cQ {
		n = ap
		goto G
	}
	bh = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93])))
	cS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cR, aq, cS)
	a = m.M
	if O == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		i = O
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bi + 1
	i = O
H:
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[94])))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bm == 0 {
		goto ax
	}
	cY = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, i, bl)
	a = m.M
	g = cY
ay:
	if g != 0 {
		goto az
	}
	R = c
	S = e
	D = i
	T = 392
	U = 0
	goto k
o:
	o = c
	p = e
	q = 392
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	dd = m.G1
	de = m.G17
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+67870, b+32)
	a = m.M
	E = l
	F = c
	G = e
	H = 392
	V = g
	goto m
G:
	if n != 0 {
		goto aA
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH + 40926
	c8 = m.G17
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bH+67870, b+48)
	a = m.M
aB:
	o = c
	p = e
	q = 393
	goto b
aw:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aC
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bj, cU)
	a = m.M
	if cV == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bk = Fn8166(m, aq)
	a = m.M
	if bk == 0 {
		goto o
	}
	i = bk
	goto H
ax:
	cZ = m.Env.PyObject_GetAttr(m, i, bl)
	a = m.M
	g = cZ
	goto ay
az:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	c0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l == 0 {
		bM = c0 + 59568
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
aD:
	c1 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bq == 0 {
		bM = c1 + 14636
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	P = m.Env.PyObject_VectorcallMethod(m, c3, b+176, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if P == 0 {
		E = 0
		F = c
		G = e
		H = 392
		V = g
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G32
	if c4 == c5 {
		goto aE
	}
	bx = b + 180
	B = 0
	by = -2147483647
	Q = g
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	bz = 0
	bA = Fn8156(m, Q, bx, by, bz)
	a = m.M
	if B == bz {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if bA == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA
	Fn8127(m, c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n = c7
	goto G
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bt + 1
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bx = b + 176
	B = as
	by = 2
	Q = ar
	goto aF
aA:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bI + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	bJ = m.Env.PyObject_VectorcallMethod(m, dc, b+176, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	if bJ == 0 {
		goto aB
	}
	x = c
	y = bJ
	z = e
	goto e
am:
	bR = 107423
	goto an
S:
	E = 0
	F = R
	G = S
	H = T
	V = U
	goto m
Y:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		r = ab
		s = 0
		t = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ab
	s = 0
	t = aa
	goto a
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, a0, cQ, U, a1, aC, a2, aD, a3, cR, cS, aE, a4, aF, a5 int32
	var V, cT, cU, cV, cW, cX, a6, aG, aH, a7, cY, a8, a9, aI, t, u int32
	var cZ, c0, c1, c2, ba, c3, bb, v, w, c4, bc, c5, c6, d, bd, c7 int32
	var be, c8, bf, c9, da, i, W, db, bg, dc, bh, dd, de, k, bi, bj int32
	var l, bk, bl, df, bm, dg, bn, dh, di, n, bo, bp, x, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, by, dj, dk, bz, bA, X, bB, dl, bC, aJ int32
	var bD, bE, A, dm, dn, do, dp, aK, bF, bG, bH, dq, dr, ds, Y, bI int32
	var aL, bJ, bK, bL, aM, B, C, bM, bN, f, bO, bP, dt, aN, o, D int32
	var bQ, du, dv, bR, bS, bT, bU, bV, e, g, bW, dw, aO, dx, E, bX int32
	var bY, dy, dz, dA, bZ, h, b0, F, dB, dC, aP, aQ, b1, b2, b3, b4 int32
	var G, b5, y, b6, aR, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg int32
	var ch, dD, ci, cj, dE, dF, dG, ck, aa, ab, ac, aS, ad, ae, af, cl int32
	var cm, cn, co, H, I, z, J, K, L, cp, cq, N, aT, O, aU, aV int32
	var aW, aX, aY, cr, cs, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, ct, cu, P, Q, as, R, p, cv, cw, cx, aZ, at, au, av, aw int32
	var cy, cz, q, r, s, cA, cB, cC, cD, cE, cF, j, ax, cG, cH, ay int32
	var cI, cJ, S, az, dH, dI, dJ, aA, cK, cL, aB, cM, cN, cO, T int32
	var dK int64
	_, _, _, _, _ = cV, dp, ds, dG, dJ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 74930
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 29060
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, V+106803, b+48)
	a = m.M
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
h:
	cO = m.G1
	Fn8606(m, cO+74911, 870, cO+1614)
	a = m.M
	T = 0
d:
	m.G0 = b + 128
	return T
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 74930
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 29060
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, az+106803, b+80)
	a = m.M
	goto b
T:
	S = t + 2
	goto a
U:
	S = t + 3
	goto a
e:
	c3 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[98])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bc == 0 {
		goto V
	}
	c5 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, w, bb)
	a = m.M
	d = c5
W:
	if d != 0 {
		goto X
	}
	bd = m.G1
	Fn8606(m, bd+74911, 872, bd+1614)
	a = m.M
	j = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		T = j
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		T = j
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		T = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	T = j
	goto d
u:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aI = l2
		goto Y
	}
	aG = l2
	aH = b + 104 + l2<<2
	a7 = a6
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cY == 0 {
		S = aG
		goto a
	}
	a8 = aG + 1
	a9 = a7 + -1
	if a9 != 0 {
		aG = a8
		aH = aH + 4
		a7 = a9
		goto Z
	}
	aI = a8
Y:
	if uint32(l2+1) < 3 {
		goto e
	}
	t = aI
	u = b + 104 + aI<<2
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ == 0 {
		S = t
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c0 != 0 {
		goto ab
	}
	S = t + 1
	goto a
Q:
	cW = m.G1
	cX = Fn8707(m, l3, a1, b+112, b+104, l2, U, cW+74930)
	a = m.M
	if cX < 0 {
		goto b
	}
	goto u
s:
	if l2 != 2 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto e
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	cR = m.G1
	cS = Fn8707(m, l3, a1, b+112, b+104, l2, U, cR+74930)
	a = m.M
	if cS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
R:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto t
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c1 == 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if c2 == 0 {
		goto U
	}
	ba = t + 4
	if ba != 2 {
		t = ba
		u = u + 16
		goto aa
	}
	goto e
V:
	c6 = m.Env.PyObject_GetAttr(m, w, bb)
	a = m.M
	d = c6
	goto W
X:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[98])))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bf == 0 {
		goto ag
	}
	c9 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, v, be)
	a = m.M
	i = c9
ah:
	if i != 0 {
		goto ai
	}
	W = 0
	H = W
	I = W
	z = d
	J = 872
	K = W
	L = W
j:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	N = 0
	if I == N {
		ag = H
		ah = N
		ai = N
		aj = J
		ak = K
		al = L
		goto w
	}
	aT = H
	O = I
	aU = N
	aV = N
	aW = J
	aX = K
	aY = L
x:
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	ag = aT
	ah = aV
	ai = aU
	aj = aW
	ak = aX
	al = aY
w:
	if ag == 0 {
		P = ah
		Q = ai
		as = aj
		R = ak
		p = al
		goto k
	}
	am = ag
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = ao
	as = ap
	R = aq
	p = ar
k:
	if p == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	cx = m.G1
	Fn8606(m, cx+74911, as, cx+1614)
	a = m.M
	aZ = 0
	if R == aZ {
		q = P
		r = Q
		s = aZ
		goto m
	}
	at = P
	au = Q
	av = aZ
	aw = R
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cy {
		q = at
		r = au
		s = av
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if cz != 0 {
		q = at
		r = au
		s = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	q = at
	r = au
	s = av
m:
	if i == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = s
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		j = s
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		j = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto f
ag:
	da = m.Env.PyObject_GetAttr(m, v, be)
	a = m.M
	i = da
	goto ah
ai:
	db = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[99])))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bh == 0 {
		goto al
	}
	dd = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, w, bg)
	a = m.M
	k = dd
am:
	if k != 0 {
		goto an
	}
	bi = 0
	ad = bi
	ae = 873
	af = bi
p:
	cl = m.G1
	Fn8606(m, cl+74911, ae, cl+1614)
	a = m.M
	cm = ad
	cn = af
	co = 0
ao:
	at = cm
	au = cn
	av = co
	aw = d
	goto ak
al:
	de = m.Env.PyObject_GetAttr(m, w, bg)
	a = m.M
	k = de
	goto am
an:
	bj = 0
	l = Fn8723(m, k, i, bj)
	a = m.M
	if l != 0 {
		goto ap
	}
	aa = bj
	ab = k
	ac = 873
q:
	aS = 0
	aT = aa
	O = ab
	aU = aS
	aV = aS
	aW = ac
	aX = d
	aY = aS
	goto x
ap:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[99])))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bn == 0 {
		goto aq
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, v, bm)
	a = m.M
	n = dh
ar:
	bo = 873
	bp = 0
	if n != 0 {
		goto as
	}
	bs = 0
	bt = bp
at:
	H = bs
	I = 0
	z = l
	J = bo
	K = d
	L = bt
	goto j
aq:
	di = m.Env.PyObject_GetAttr(m, v, bm)
	a = m.M
	n = di
	goto ar
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G13
	if by == dj {
		goto av
	}
	dk = m.G11
	if by != dk {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 2 {
		A = bz
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		bC = bA
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dl
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bD <= 1073741823 {
		bK = bD
		bL = X
		aM = aJ
		goto D
	}
	B = X
	C = aJ
E:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		e = B
		g = C
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = B
		bU = c
		bV = C
		goto F
	}
	e = B
	g = C
g:
	bW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[100])))
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[101])))
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aO, dx)
	a = m.M
	if E == 0 {
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		h = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bX + 1
	h = E
G:
	b0 = 0
	F = Fn8723(m, d, i, b0)
	a = m.M
	if F != 0 {
		goto az
	}
	am = h
	an = e
	ao = g
	ap = 874
	aq = d
	ar = b0
	goto aj
as:
	x = Fn8723(m, d, n, 0)
	a = m.M
	if x == 0 {
		H = 0
		I = n
		z = l
		J = bo
		K = d
		L = bp
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c = m.Env.PyNumber_Divmod(m, l, x)
	a = m.M
	if c != 0 {
		goto au
	}
	bs = x
	bt = 0
	goto at
I:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dD = Fn8605(m)
	a = m.M
	if dD != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	ci = m.G1
	if o != 0 {
		goto aB
	}
	cj = 29060
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ci+55889, b+32)
	a = m.M
aA:
	ck = 0
	ag = o
	ah = ck
	ai = ck
	aj = 873
	ak = d
	al = 0
	goto w
F:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bT
	g = bV
	goto g
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	o = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aE
	}
	cf = 0
	goto I
L:
	aa = 0
	ab = c
	ac = 873
	goto q
aw:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aD
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
	B = bL
	C = aM
	goto E
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI + 1
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bJ {
		B = Y
		C = aL
		goto E
	}
	bK = bJ
	bL = Y
	aM = aL
	goto D
C:
	if A < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dm = m.G1
	dn = m.G34
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, dm+106887, b)
	a = m.M
	goto L
av:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == 2 {
		goto aF
	}
	A = bE
	goto C
aH:
	aK = 0
	bF = 873
	if A < aK {
		aa = aK
		ab = c
		ac = bF
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bG = m.G1
	if A == 1 {
		goto aI
	}
	bH = 29060
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + bH
	dq = m.G34
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bG+55889, b+16)
	a = m.M
	aa = aK
	ab = c
	ac = bF
	goto q
aI:
	bH = 107423
	goto aJ
aE:
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		cf = 1
		goto I
	}
	bQ = 0
	du = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dv = Fn8600(m, du, 2)
	a = m.M
	if !(bQ <= dv) {
		H = o
		I = bQ
		z = D
		J = 873
		K = d
		L = f
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		e = o
		g = D
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		e = o
		g = D
		goto g
	}
	bT = o
	bU = f
	bV = D
	goto F
ay:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto M
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bY, dz)
	a = m.M
	if dA != 0 {
		goto aK
	}
	ad = e
	ae = 874
	af = g
	goto p
M:
	bZ = Fn8602(m, aO)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto G
	}
	ad = e
	ae = 874
	af = g
	goto p
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G32
	if dB == dC {
		goto aL
	}
	G = h
	b5 = b + 116
	y = 0
	b6 = -2147483646
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aR = Fn8592(m, G, b5, b6)
	a = m.M
	if y == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto N
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if aR != 0 {
		goto aN
	}
	ad = e
	ae = 874
	af = g
	goto p
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b1 + 1
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2 + 1
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = aP
	b5 = b + 112
	y = aQ
	b6 = 3
	goto aM
aN:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		cd = 0
		aT = cd
		O = aR
		aU = g
		aV = e
		aW = 874
		aX = d
		aY = cd
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	cm = e
	cn = g
	co = Z
	goto ao
aB:
	cj = 107423
	goto aC
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, ct, b, cu, ai, aj, aF, cv, cw, q, P, cx, cy, cz, Q, aG int32
	var e, aH, aI, cA, ak, cB, z, aJ, R, cC, cD, cE, aK, aL, aM, cF int32
	var cG, cH, aN, h, cI, aO, cJ, aP, cK, cL, g, aQ, aR, aS, aT, cM int32
	var cN, c, aU, al, aV, aW, aX, aY, cO, cP, aZ, a0, S, a1, cQ, a2 int32
	var am, a3, a4, A, cR, cS, cT, cU, a5, a6, cV, cW, cX, T, a7, an int32
	var a8, a9, ao, ba, B, C, bb, bc, f, bd, be, cY, ap, o, D, bf int32
	var cZ, c0, bg, bh, bi, bj, bk, d, i, bl, bm, c1, c2, c3, bn, c4 int32
	var aq, c5, E, bo, bp, c6, c7, c8, bq, j, c9, br, da, bs, db, dc int32
	var k, bt, bu, dd, de, ar, as, bv, bw, bx, by, F, bz, x, bA, df int32
	var dg, U, bB, bC, bD, bE, bF, bG, dh, at, di, G, bH, bI, dj, dk int32
	var dl, bJ, l, dm, bK, dn, bL, do, dp, n, bM, bN, bO, dq, dr, au int32
	var av, bP, bQ, bR, bS, H, bT, y, bU, ds, dt, V, bV, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, aw, ax, b4, ay, W, az, aA, aB, aC, b5 int32
	var b6, X, Y, Z, aa, ab, b7, b8, b9, ca, cb, cc, cd, du, ce, cf int32
	var dv, dw, dx, s, t, u, v, ac, ad, ae, af, cg, ch, I, J, ag int32
	var ci, aD, K, L, N, cj, ck, cl, cm, cn, p, w, co, cp, ah, cq int32
	var cr, cs, O int32
	var dy int64
	_, _, _, _, _ = cz, cE, cU, cX, dx
	aE = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	cu = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	if l3 == aE {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 67968
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 107423
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, R+106803, b+48)
	a = m.M
a:
	cs = m.G1
	Fn9226(m, cs+67963, 261, cs+3054)
	a = m.M
	O = 0
e:
	m.G0 = b + 128
	return O
c:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		O = p
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		O = p
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		O = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = p
	goto e
v:
	p = 0
	w = e
	goto c
f:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cn = m.G1
	Fn9226(m, cn+67963, 266, cn+3054)
	a = m.M
	goto v
i:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		p = K
		w = L
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		p = K
		w = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = K
	w = L
	goto c
g:
	ci = m.G1
	Fn9226(m, ci+67963, ag, ci+3054)
	a = m.M
	aD = 0
	if J == aD {
		p = aD
		w = I
		goto c
	}
	K = aD
	L = I
	N = J
	goto i
x:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		I = ac
		J = ad
		ag = af
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		I = ac
		J = ad
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = ac
	J = ad
	ag = af
	goto g
b:
	if u == 0 {
		I = s
		J = t
		ag = v
		goto g
	}
	ac = s
	ad = t
	ae = u
	af = v
	goto x
y:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cc = 266
	cd = 0
	du = Fn9393(m)
	a = m.M
	if du != 0 {
		s = e
		t = cd
		u = o
		v = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ce = m.G1
	if o != 0 {
		goto V
	}
	cf = 29060
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ce+55889, b+32)
	a = m.M
	s = e
	t = cd
	u = o
	v = cc
	goto b
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	s = Y
	t = Z
	u = aa
	v = ab
	goto b
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	if ay == 0 {
		s = az
		t = aA
		u = aB
		v = aC
		goto b
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	goto A
j:
	b4 = m.G1
	Fn9226(m, b4+67963, aw, b4+3054)
	a = m.M
	K = 0
	L = ax
	N = i
	goto i
k:
	aw = 268
	ax = d
	goto j
l:
	aw = 270
	ax = d
	goto j
m:
	b3 = m.G1
	Fn9226(m, b3+67963, 266, b3+3054)
	a = m.M
	goto v
n:
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[105])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto X
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	g = cK
Y:
	if g != 0 {
		goto Z
	}
	aQ = 0
	X = h
	Y = e
	Z = aQ
	aa = aQ
	ab = 266
	goto A
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ab
	}
	cF = m.G20
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aM, cG)
	a = m.M
	if cH == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aN = Fn9233(m, ak)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto n
ac:
	if q == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ad:
	aI = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if z == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
	goto n
s:
	if l2 != 1 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto o
t:
	cv = m.G1
	cw = Fn9377(m, l3, l1+l2<<2, b+112, b+108, l2, ai, cv+67968)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw < 0 {
		goto ac
	}
	if l2 != 0 {
		e = q
		goto o
	}
	if q != 0 {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 67968
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 107423
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, P+106803, b+80)
	a = m.M
	goto a
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto t
X:
	cL = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	g = cL
	goto Y
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cN, b+112, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto p
	}
	al = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		aW = al
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV
ah:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G13
	if aY == cO {
		goto ai
	}
	cP = m.G11
	if aY != cP {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		A = aZ
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		a2 = a0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a1 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cQ
ak:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		a9 = a3
		ao = am
		ba = S
		goto F
	}
	B = am
	C = S
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		d = B
		i = C
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bi = B
		bj = c
		bk = C
		goto H
	}
	d = B
	i = C
h:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[103])))
	if c2&8 == 0 {
		goto al
	}
	c4 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[107])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bn, aq, c5)
	a = m.M
	if E == 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		j = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bo + 1
	j = E
J:
	c9 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[108])))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bs == 0 {
		goto an
	}
	db = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	k = db
ao:
	if k != 0 {
		goto ap
	}
	ac = d
	ad = i
	ae = j
	af = 268
	goto x
H:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	i = bk
	goto h
aj:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	o = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aq
	}
	b9 = 0
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	B = ao
	C = ba
	goto G
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
as:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= a8 {
		B = an
		C = T
		goto G
	}
	a9 = a8
	ao = an
	ba = T
	goto F
E:
	if A < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cR = m.G1
	cS = m.G34
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+106887, b)
	a = m.M
	goto f
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ar
	}
	A = a4
	goto E
at:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a5 = m.G1
	if A == 1 {
		goto au
	}
	a6 = 29060
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a5+55889, b+16)
	a = m.M
	goto f
au:
	a6 = 107423
	goto av
aq:
	D = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		b9 = 1
		goto y
	}
	bf = 0
	cZ = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c0 = Fn9390(m, cZ, 2)
	a = m.M
	if !(bf <= c0) {
		ay = f
		W = D
		az = e
		aA = bf
		aB = o
		aC = 266
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(bg <= 1073741823) {
		d = D
		i = o
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = D
		i = o
		goto h
	}
	bi = D
	bj = f
	bk = o
	goto H
d:
	b2 = Fn9423(m, i, r, 0)
	a = m.M
	if b2 != 0 {
		K = b2
		L = r
		N = i
		goto i
	}
	aw = 271
	ax = r
	goto j
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = b1
	goto d
al:
	dh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[109])))
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bn, at, di)
	a = m.M
	if G == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
	l = G
M:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[108])))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto ax
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	n = do
ay:
	if n != 0 {
		goto az
	}
	bM = 0
	ay = bM
	W = l
	az = d
	aA = i
	aB = bM
	aC = 270
	goto B
am:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	c6 = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn9233(m, aq)
	a = m.M
	if bq == 0 {
		goto k
	}
	j = bq
	goto J
an:
	dc = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	k = dc
	goto ao
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G32
	if dd == de {
		goto aB
	}
	F = k
	bz = b + 116
	x = 0
	bA = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	U = Fn9219(m, F, bz, bA)
	a = m.M
	if x == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if U == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		r = U
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		b1 = U
		goto L
	}
	r = U
	goto d
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	F = ar
	bz = b + 112
	x = as
	bA = 3
	goto aC
aw:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aF
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bI, dk)
	a = m.M
	if dl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bJ = Fn9233(m, at)
	a = m.M
	if bJ == 0 {
		goto l
	}
	l = bJ
	goto M
ax:
	dp = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	n = dp
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = m.G32
	if dq == dr {
		goto aG
	}
	H = n
	bT = b + 116
	y = 0
	bU = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	V = Fn9219(m, H, bT, bU)
	a = m.M
	if y == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		r = V
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		r = V
		goto d
	}
	b1 = V
	goto L
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	H = au
	bT = b + 112
	y = av
	bU = 3
	goto aH
V:
	cf = 107423
	goto W
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bZ, b, ao, F, ap, S, aq, T, ar, U, as, b0, b1, V, at int32
	var W, au, X, av, G, b2, b3, b4, b5, b6, aw, ax, Y, Z, b7, aa int32
	var ab, p, q, b8, b9, ca, cb, ay, az, H, f, ac, ad, aA, cc, aB int32
	var aC, r, cd, ce, aD, aE, aF, aG, aH, c, aI, aJ, cf, cg, ch, ae int32
	var aK, aL, aM, aN, ci, af, cj, w, aO, aP, ck, cl, cm, aQ, i, cn int32
	var aR, co, aS, cp, cq, g, aT, aU, x, cr, cs, ag, ah, aV, aW, aX int32
	var aY, y, aZ, s, a0, t, a1, a2, a3, a4, a5, a6, a7, a8, ct, cu int32
	var cv, a9, ai, cw, ba, cx, cy, j, cz, cA, bb, cB, bc, cC, cD, cE int32
	var cF, k, bd, u, be, bf, bg, bh, cG, bi, bj, bk, aj, bl, bm, bn int32
	var bo, bp, bq, br, cH, bs, ak, cI, bt, cJ, cK, n, cL, bu, bv, bw int32
	var al, bx, by, v, bz, cM, cN, bA, bB, bC, z, cO, cP, cQ, cR, h int32
	var cS, am, bD, A, B, C, bE, bF, I, J, bG, bH, d, e, bI, l int32
	var o, bJ, bK, K, bL, bM, L, bN, bO, N, bP, bQ, D, O, cT, cU int32
	var cV, P, bR, bS, Q, bT, bU, R, bV, bW, bX, E int32
	var cW, cX, bY int64
	_, _, _ = b4, cd, cV
	an = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto q
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 37546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29060
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+106803, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bX = m.G1
	Fn9226(m, bX+37528, 414, bX+3054)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 37546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+106803, b+32)
	a = m.M
	goto c
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
T:
	D = l2 + Z
	goto b
f:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[114])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
	if aA < 1 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cc != 20 {
		goto t
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115]))) = aC
	r = *(*int32)(unsafe.Add(a, uint32(aB+989044+aC<<2)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(r))) = bY
	cd = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
W:
	cf = m.G5
	cg = m.G14
	ch = m.G26
	ae = base.B2i32(f == ch)
	aK = ae | (base.B2i32(f == cg) | base.B2i32(f == cf))
k:
	if aK != 0 {
		aM = ae
		goto u
	}
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto u
	}
	d = 421
	e = c
a:
	bI = m.G1
	Fn9226(m, bI+37528, d, bI+3054)
	a = m.M
	l = 0
	o = e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		E = l
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		E = l
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		E = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto e
w:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ab = l2
		goto X
	}
	Y = b + 80 + l2<<2
	Z = 0
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 == 0 {
		goto T
	}
	aa = Z + 1
	if ax^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Y
	}
	ab = l2 + aa
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 80 + ab<<2
	q = ab
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		D = q
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto aa
	}
	D = q + 1
	goto b
O:
	b5 = m.G1
	b6 = Fn9377(m, l3, ap, b+64, b+80, l2, F, b5+37546)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	b0 = m.G1
	b1 = Fn9377(m, l3, ap, b+64, b+80, l2, F, b0+37546)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto S
	}
	ay = q + 4
	if ay != 3 {
		p = p + 16
		q = ay
		goto Z
	}
	goto f
t:
	ce = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aD = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aD != 0 {
		c = aD
		goto U
	}
	aE = 414
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aE
		e = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aE
	e = aH
	goto a
x:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		d = I
		e = c
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		d = I
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = c
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		d = C
		e = c
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		d = C
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	e = c
	goto a
o:
	if aK != 0 {
		br = ae
		goto y
	}
	bq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bq {
		br = bq
		goto y
	}
	d = 423
	e = c
	goto a
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bp = 422
	if k == 0 {
		d = bp
		e = c
		goto a
	}
	B = k
	C = bp
	goto n
u:
	if aM == 0 {
		goto o
	}
	aN = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109])))
	cj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ci, af, cj)
	a = m.M
	if w == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		i = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	i = w
A:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[116])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aS == 0 {
		goto aj
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	g = cp
ak:
	if g != 0 {
		goto al
	}
	I = 421
	J = i
	goto x
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aP, cl)
	a = m.M
	if cm != 0 {
		goto am
	}
	d = 421
	e = c
	goto a
B:
	aQ = Fn9233(m, af)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto A
	}
	d = 421
	e = c
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cq = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	g = cq
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	x = Fn9417(m, f, -1, 1)
	a = m.M
	if x == 0 {
		B = g
		C = 421
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G32
	if cr == cs {
		goto an
	}
	y = g
	aZ = -2147483647
	s = 0
	a0 = b + 68
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = Fn9219(m, y, a0, aZ)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if t != 0 {
		goto ap
	}
	d = 421
	e = c
	goto a
an:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ag
	aZ = 2
	s = ah
	a0 = b + 64
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ct = m.G5
	if t != ct {
		goto o
	}
as:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[117])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto at
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ai, a9)
	a = m.M
	j = cx
au:
	if j != 0 {
		goto av
	}
	d = 422
	e = c
	goto a
G:
	cu = m.G5
	if t != cu {
		goto o
	}
	goto as
at:
	cy = m.Env.PyObject_GetAttr(m, ai, a9)
	a = m.M
	j = cy
	goto au
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G11
	if cz != cA {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bb <= cB>>1 {
		goto ax
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+bc<<2)))
	k = cD
H:
	if k == 0 {
		goto I
	}
	bd = 0
	u = Fn9423(m, j, k, bd)
	a = m.M
	if u == bd {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = Fn9423(m, cG, u, 1)
	a = m.M
	if bi != 0 {
		goto ay
	}
	I = 422
	J = u
	goto x
aw:
	cF = Fn9439(m, f)
	a = m.M
	k = cF
	goto H
ax:
	cE = Fn9438(m, f)
	a = m.M
	k = cE
	goto H
I:
	goto ah
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
y:
	if br == 0 {
		goto h
	}
	cH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[117])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bt == 0 {
		goto az
	}
	cJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ak, bs)
	a = m.M
	n = cJ
aA:
	if n != 0 {
		goto aB
	}
	d = 424
	e = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bA = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if bA != 0 {
		goto aD
	}
	d = 426
	e = c
	goto a
az:
	cK = m.Env.PyObject_GetAttr(m, ak, bs)
	a = m.M
	n = cK
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = Fn9423(m, cL, n, 1)
	a = m.M
	if bu == 0 {
		B = n
		C = 424
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	h = Fn9217(m, z+861532, 0, cO, c, cP, cQ, cR)
	a = m.M
	if h == 0 {
		d = 428
		e = c
		goto a
	}
	cS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = am
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aE:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= A {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	if A == 1073741823 {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		l = h
		o = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	o = c
	goto g
}
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b5, b, h, an, b6, ab, ac, ao, b7, b8, ap, b9, aq, ca, ar int32
	var ad, cb, O, cc, cd, ce, P, as, at, ae, au, cf, av, cg, aw, w int32
	var ax, Q, x, ay, ch, az, aA, A, ci, R, cj, ck, cl, cm, aB, aC int32
	var aD, aE, aF, c, aG, cn, y, co, cp, cq, cr, aH, aI, cs, af, ct int32
	var cu, S, cv, cw, B, ag, aJ, aK, C, cx, cy, cz, cA, aL, aM, ah int32
	var aN, cB, aO, cC, ai, cD, D, aP, aQ, cE, cF, cG, aR, j, cH, aS int32
	var cI, aT, cJ, cK, g, aU, aV, i, cL, aW, cM, aX, aj, ak, cN, cO int32
	var aY, cP, cQ, cR, cS, aZ, k, a0, a1, a2, a3, E, z, al, a4, a5 int32
	var a6, cT, am, cU, F, a7, a8, cV, cW, cX, a9, l, cY, ba, cZ, bb int32
	var c0, c1, f, bc, bd, be, bf, bg, c2, c3, n, bh, bi, bj, T, bk int32
	var c4, bl, bm, q, c5, c6, bn, bo, bp, bq, o, br, bs, c7, G, c8 int32
	var c9, da, db, dc, H, bt, bu, bv, bw, dd, de, bx, by, bz, bA, bB int32
	var bC, bD, I, bE, bF, bG, bH, bI, bJ, bK, r, p, s, t, bL, bM int32
	var J, K, L, bN, bO, u, v, bP, bQ, d, e, bR, U, V, bS, bT int32
	var W, bU, bV, X, bW, bX, bY, bZ, Y, b0, b1, b2, b3, b4, N int32
	var df, Z int64
	_, _, _, _ = ce, ci, cl, c5
	aa = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == aa {
		N = aa
		goto d
	}
	an = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	df = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	if l3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107423
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+106803, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = m.G1
	Fn10762(m, b4+40395, 469, b4+3421)
	a = m.M
	N = aa
d:
	m.G0 = b + 80
	return N
p:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bY {
		N = V
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		N = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	N = V
	goto d
a:
	bR = m.G1
	Fn10762(m, bR+40395, e, bR+3421)
	a = m.M
	U = d
	V = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		y = w
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = cn
S:
	co = m.G26
	if y == co {
		goto s
	}
	cp = m.G14
	if y == cp {
		goto s
	}
	cq = m.G5
	if y != cq {
		goto T
	}
s:
	cr = m.G26
	aI = base.B2i32(y == cr)
U:
	if aI == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cs == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	S = 483
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = Fn10754(m, cw, b+60, -2147483647, af)
	a = m.M
	if B == af {
		d = c
		e = S
		goto a
	}
	ag = 0
	Fn10796(m, B, ag, ag, ag)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		d = c
		e = S
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		d = c
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = c
	e = S
	goto a
u:
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+152))
	aB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, Q, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto r
	}
	aC = 469
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		d = aD
		e = aC
		goto a
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	d = aF
	e = aC
	goto a
j:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[126])))
	if ay < 1 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ch != 12 {
		goto u
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[126]))) = aA
	A = *(*int32)(unsafe.Add(a, uint32(az+1019348+aA<<2)+3724))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	ci = m.Env.PyObject_Init(m, A, Q)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
	goto r
m:
	if l2 != 1 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	cf = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < av {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = av + 1
W:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	w = aw
	goto j
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
n:
	b7 = m.G1
	b8 = Fn10951(m, l3, l1+l2<<2, b+56, h, b+72, l2, ab, b7+40427, 1)
	a = m.M
	if b8 < 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ad = ap
		goto X
	}
	b9 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aq {
		goto Y
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ad = ar
X:
	if l2 != 0 {
		w = ad
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cb != 0 {
		w = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 40427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 107423
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+106803, b+32)
	a = m.M
	goto f
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto n
T:
	aH = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto U
	}
	d = c
	e = 482
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = m.G26
	if C == cx {
		goto v
	}
	cy = m.G14
	if C == cy {
		goto v
	}
	cz = m.G5
	if C != cz {
		goto aa
	}
v:
	cA = m.G26
	aM = base.B2i32(C == cA)
ab:
	if aM == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		z = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cB
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[127])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[131])))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cT, am, cU)
	a = m.M
	if F == 0 {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		l = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	l = F
x:
	cY = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[132])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bb == 0 {
		goto ae
	}
	c0 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	f = c0
af:
	if f != 0 {
		goto ag
	}
	bI = l
	bJ = 485
ah:
	bK = 0
	r = bK
	p = bI
	s = bJ
	t = bK
c:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if r == 0 {
		u = s
		v = t
		goto k
	}
	J = r
	K = s
	L = t
z:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		u = K
		v = L
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		u = K
		v = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = K
	v = L
k:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		d = c
		e = u
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		d = c
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = u
	goto a
aa:
	aL = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto ab
	}
	d = c
	e = 484
	goto a
ac:
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[127])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ai, cD)
	a = m.M
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		j = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aP + 1
	j = D
A:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[129])))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aT == 0 {
		goto aj
	}
	cJ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	g = cJ
ak:
	if g != 0 {
		goto al
	}
	bI = j
	bJ = 484
	goto ah
ai:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aQ, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	d = c
	e = 484
	goto a
B:
	aR = Fn10769(m, ai)
	a = m.M
	if aR != 0 {
		j = aR
		goto A
	}
	d = c
	e = 484
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cK = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	g = cK
	goto ak
al:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	i = m.Env.PyDict_Copy(m, h)
	a = m.M
	if i == 0 {
		J = g
		K = 484
		L = 0
		goto z
	}
	cL = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[130])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aX == 0 {
		goto an
	}
	aj = 484
	ak = 0
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aY != 0 {
		k = aY
		goto D
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+53319)
	a = m.M
	r = g
	p = i
	s = aj
	t = ak
	goto c
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	if E == 1073741823 {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		z = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = k
	goto b
an:
	aZ = m.Env.PyObject_Call(m, g, aW, i)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto D
	}
	r = g
	p = i
	s = 484
	t = 0
	goto c
ad:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a8, cW)
	a = m.M
	if cX != 0 {
		goto ao
	}
	d = c
	e = 485
	goto a
G:
	a9 = Fn10769(m, am)
	a = m.M
	if a9 != 0 {
		l = a9
		goto x
	}
	d = c
	e = 485
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ae:
	c1 = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	f = c1
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aq:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	n = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if n == 0 {
		J = f
		K = 486
		L = f
		goto z
	}
	bj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[135])))
	if bk < 1 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c4 != 32 {
		goto J
	}
	bl = m.G1
	bm = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[135]))) = bm
	q = *(*int32)(unsafe.Add(a, uint32(bl+1019348+bm<<2)+3760))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(q))) = Z
	c5 = m.Env.PyObject_Init(m, q, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	o = q
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
at:
	c7 = m.G2
	G = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	H = Fn10962(m, c8, c7+6117, c9, o, da, db, dc)
	a = m.M
	if H == 0 {
		I = o
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bx = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if bx != 0 {
		U = c
		V = bx
		goto p
	}
	d = c
	e = 485
	goto a
l:
	bE = 486
	bF = m.G1
	Fn10762(m, bF+35199, bE, bF+3421)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	r = f
	p = n
	s = bE
	t = f
	goto c
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+152))
	bn = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if bn != 0 {
		o = bn
		goto ar
	}
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		I = bo
		goto l
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	I = bq
	goto l
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dn = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 76584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 107423
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, S+106803, b)
	a = m.M
a:
	ct = m.G1
	Fn10762(m, ct+76552, 489, ct+3421)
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
	Fn10762(m, cm+76552, ag, cm+3421)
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
	Fn10762(m, ca+76552, U, ca+3421)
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
	bO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[132])))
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
	Fn10762(m, bN+76552, 497, bN+3421)
	a = m.M
	goto z
m:
	aJ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[127])))
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[145])))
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
	d = Fn10754(m, z, aR, aS, aT)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	aq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[147])))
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
	aI = Fn10769(m, am)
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
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[127])))
	am = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[144])))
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
	cx = Fn10951(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, cw+76584, ak)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 76584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107423
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+106803, b+32)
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
	Fn10762(m, bM+76552, 497, bM+3421)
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
	aM = Fn10769(m, an)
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
	a4 = Fn10769(m, aq)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	bg = 0
	C = Fn10754(m, B, be, bf, bg)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[149])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[150])))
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
	f = Fn10754(m, E, bz, bA, bB)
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
	dc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[131])))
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
	bu = Fn10769(m, at)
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
	bJ = Fn10769(m, aw)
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
	v = Fn11021(m, f, 1, bS)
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
	G = Fn11021(m, f, T, T)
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
	b1 = Fn10754(m, H, bY, bZ, b0)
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
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	cZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 58438
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 29060
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+106803, b+16)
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
	Fn11819(m, bX+58413, 466, bX+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 58438
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 29060
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, T+106803, b+48)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[153])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[154])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[155])))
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
	Fn11819(m, bN+58413, l, bN+1278)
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
	b6 = Fn12005(m, l3, as, b+72, b+88, l2, I, b5+58438)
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
	b1 = Fn12005(m, l3, as, b+72, b+88, l2, I, b0+58438)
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
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[156])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[157])))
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
	bz = Fn12098(m, e, s)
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[155])))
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
	Fn11778(m, cB)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11778(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	cD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11778(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	Fn12013(m, z, q, p, r)
	a = m.M
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 50898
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
	cx = Fn12019(m, z, cw)
	a = m.M
	if cx != 0 {
		goto aD
	}
	a8 = ai
	a9 = 484
aE:
	Fn12013(m, z, q, p, r)
	a = m.M
	v = a8
	w = a9
	goto s
aD:
	a4 = m.G1
	Fn11819(m, a4+58413, 484, a4+1278)
	a = m.M
	Fn12018(m, z, b+108, b+104, b+100)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[155])))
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
	bt = Fn12034(m, cM)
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
func Fn12140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aF, b8, O, aG, ae, aH, af, aI, b9, ca, ag, aJ, ah, aK int32
	var P, cb, cc, cd, ce, cf, aL, ai, aj, aM, cg, aN, aO, ak, A, B int32
	var ch, ci, cj, ck, aP, j, k, al, C, cl, am, p, cm, aQ, an, aR int32
	var ao, aS, cn, Q, q, r, co, aT, cp, aU, cq, cr, n, R, S, cs int32
	var aV, ct, aW, cu, cv, s, c, aX, aY, aZ, a0, cw, cx, cy, cz, a1 int32
	var a2, a3, t, a4, a5, cA, a6, cB, a7, cC, cD, o, T, ap, cE, a8 int32
	var cF, a9, cG, cH, u, d, ba, bb, bc, bd, cI, cJ, cK, cL, be, bf int32
	var bg, v, bh, cM, bi, cN, bj, cO, cP, e, U, F, cQ, cR, bk, bl int32
	var bm, cS, V, aq, bn, f, cT, bo, cU, bp, cV, cW, g, cX, cY, ar int32
	var bq, br, as, cZ, at, i, bs, c0, c1, c2, c3, c4, W, au, bt, bu int32
	var bv, bw, G, c5, bx, av, aw, ax, c6, c7, ay, by, c8, c9, az, da int32
	var db, D, bz, dc, w, bA, bB, bC, bD, bE, H, bF, bG, X, h, bH int32
	var Y, bI, bJ, bK, bL, bM, bN, bO, bP, x, y, z, I, J, K, E int32
	var dd, de, df, aA, aB, bQ, aC, bR, bS, aD, bT, bU, aE, bV, bW, bX int32
	var l, Z, bY, bZ, aa, b0, b1, L, ab, dg, dh, di, ac, b2, b3, ad int32
	var b4, b5, b6, N int32
	var dj int64
	_, _ = cd, di
	b7 = m.G0
	b = b7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29060
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+106803, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b6 = m.G1
	Fn11819(m, b6+91909, 720, b6+1278)
	a = m.M
	N = 0
g:
	m.G0 = b + 96
	return N
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29060
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ab+106803, b+32)
	a = m.M
	goto e
P:
	L = A + 2
	goto c
Q:
	L = A + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(C)+92))
	am = cl
R:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto S
	}
	cm = m.G5
	if p != cm {
		goto T
	}
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aQ != 0 {
		am = aQ
		goto R
	}
	an = 0
	Q = an
	q = an
	r = an
U:
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[160])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto V
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	n = cq
W:
	R = 722
	S = 0
	if n == S {
		bO = S
		bP = R
		goto s
	}
	cs = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[160])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aW == 0 {
		goto X
	}
	cu = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	s = cu
Y:
	if s == 0 {
		x = n
		y = S
		z = R
		goto b
	}
	c = Fn12107(m, n, s)
	a = m.M
	if c == 0 {
		I = s
		J = n
		K = S
		E = R
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cw = m.G26
	if c == cw {
		goto v
	}
	cx = m.G14
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto Z
	}
v:
	cz = m.G26
	a3 = base.B2i32(c == cz)
aa:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto ab
	}
	if 1073741823 < t {
		goto w
	}
	a4 = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	cA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[161])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a7 == a5 {
		goto ac
	}
	cC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	o = cC
ad:
	T = 723
	ap = 0
	if o != 0 {
		goto ae
	}
	x = ap
	y = 0
	z = T
b:
	I = 0
	J = x
	K = y
	E = z
i:
	Fn11778(m, J)
	a = m.M
	Fn11778(m, I)
	a = m.M
	Fn11778(m, K)
	a = m.M
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn12019(m, C, de)
	a = m.M
	if df == 0 {
		goto af
	}
	aA = m.G1
	Fn11819(m, aA+91909, E, aA+1278)
	a = m.M
	Fn12018(m, C, b+64, b+92, b+88)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	Fn12013(m, C, q, Q, r)
	a = m.M
	l = aB
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		N = l
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		N = l
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		N = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = l
	goto g
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		ak = l2
		goto ah
	}
	ai = l2
	aj = b + 80 + l2<<2
	aM = aL
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cg == 0 {
		L = ai
		goto c
	}
	aN = ai + 1
	aO = aM + -1
	if aO != 0 {
		ai = aN
		aj = aj + 4
		aM = aO
		goto ai
	}
	ak = aN
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ak
	B = b + 80 + ak<<2
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		L = A
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ci != 0 {
		goto ak
	}
	L = A + 1
	goto c
M:
	ce = m.G1
	cf = Fn12005(m, l3, aG, b+64, b+80, l2, O, ce+92067)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto A
q:
	if l2 != 2 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	b9 = m.G1
	ca = Fn12005(m, l3, aG, b+64, b+80, l2, O, b9+92067)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto r
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ck == 0 {
		goto Q
	}
	aP = A + 4
	if aP != 2 {
		A = aP
		B = B + 16
		goto aj
	}
	goto h
T:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ap:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
aq:
	cn = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	Q = p
	q = ao
	r = cn
	goto U
V:
	cr = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	n = cr
	goto W
s:
	x = 0
	y = bO
	z = bP
	goto b
X:
	cv = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	s = cv
	goto Y
Z:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto aa
	}
	x = a1
	y = c
	z = R
	goto b
a:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	if Y == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		l = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		l = h
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto d
o:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = X
	goto a
ae:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[161])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ar
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	u = cG
as:
	if u == 0 {
		x = ap
		y = o
		z = T
		goto b
	}
	d = Fn12107(m, o, u)
	a = m.M
	if d == 0 {
		I = u
		J = ap
		K = o
		E = T
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cI = m.G26
	if d == cI {
		goto D
	}
	cJ = m.G14
	if d == cJ {
		goto D
	}
	cK = m.G5
	if d != cK {
		goto at
	}
D:
	cL = m.G26
	bg = base.B2i32(d == cL)
au:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg == 0 {
		goto av
	}
	if 1073741823 < v {
		goto E
	}
	bh = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cM = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[163])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bj == 0 {
		goto aw
	}
	cO = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, k, bi)
	a = m.M
	e = cO
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	U = 724
	F = 0
	if e == F {
		bO = F
		bP = U
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = m.G27
	if cQ != cR {
		goto ay
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto az
	}
	f = e
p:
	cT = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[163])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bp == 0 {
		goto aA
	}
	cV = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, j, bo)
	a = m.M
	g = cV
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aC
	}
	I = f
	J = 0
	K = F
	E = U
	goto i
ab:
	if 1073741823 < t {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		X = c
		goto o
	}
	h = c
	goto a
ac:
	cD = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	o = cD
	goto ad
ar:
	cH = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	u = cH
	goto as
at:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if be <= bf {
		bg = bf
		goto au
	}
	x = d
	y = be
	z = T
	goto b
F:
	if 1073741823 < aq {
		f = V
		goto p
	}
	bn = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		f = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = V
	goto p
ay:
	bm = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bm == 0 {
		x = e
		y = F
		z = U
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bm
	aq = cS
	goto F
az:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	V = e
	aq = bl
	goto F
av:
	if 1073741823 < v {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		X = d
		goto o
	}
	h = d
	goto a
aw:
	cP = m.Env.PyObject_GetAttr(m, k, bi)
	a = m.M
	e = cP
	goto ax
aA:
	cW = m.Env.PyObject_GetAttr(m, j, bo)
	a = m.M
	g = cW
	goto aB
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G27
	if cX != cY {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		br = ar
		goto aE
	}
	bq = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = bq
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	at = br
	i = g
aF:
	if 1073741823 < at {
		goto G
	}
	bs = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c0 = m.G5
	if f != c0 {
		goto aG
	}
	c1 = m.G5
	c2 = m.G26
	if i == c1 {
		w = c2
		goto j
	}
aH:
	dc = m.G14
	w = dc
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		h = H
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		h = H
		goto a
	}
	X = H
	goto o
aD:
	as = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as == 0 {
		I = f
		J = g
		K = F
		E = U
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cZ
	i = as
	goto aF
aG:
	c3 = m.G5
	if i == c3 {
		goto aH
	}
	c4 = m.G26
	if f == i {
		w = c4
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W != au {
		goto aJ
	}
	G = int32(uint32(W) >> 3)
aK:
	c5 = m.G26
	if G == 0 {
		D = c5
		goto J
	}
	if G == 1 {
		goto aL
	}
	bx = G<<2 + 8
	av = G
	aw = f + bx
	ax = i + bx
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c6 - c7
	if uint32(av) < 2 {
		az = ay
		goto K
	}
	by = -4
	if ay == 0 {
		av = av + -1
		aw = aw + by
		ax = ax + by
		goto aM
	}
	az = ay
K:
	da = m.G26
	if az == 0 {
		D = da
		goto J
	}
L:
	db = m.G14
	D = db
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		w = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	w = D
	goto j
aJ:
	bt = 3
	bu = W & bt
	if bu != au&bt {
		goto L
	}
	bv = 3
	bw = int32(uint32(W) >> (uint(bv) % 32))
	if base.B2i32(bw-int32(uint32(au)>>(uint(bv)%32)) != 0)&base.B2i32(bu != 1) != 0 {
		goto L
	}
	G = bw
	goto aK
aL:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = c8 - c9
	goto K
af:
	Fn12013(m, C, q, Q, r)
	a = m.M
	bX = m.G1
	Fn11819(m, bX+91909, E, bX+1278)
	a = m.M
	l = 0
	goto d
}
