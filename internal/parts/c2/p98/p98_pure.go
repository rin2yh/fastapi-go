//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p97"
	"unsafe"
)

func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, ak, b8, T, U, al, V, am, b9, ca, an, cb, ao, cc, ap int32
	var W, cd, H, ce, cf, cg, I, aq, ar, J, as, X, Y, at, ch, au int32
	var ci, av, l, aw, K, Z, ax, cj, ay, az, v, ck, q, cl, aA, aB int32
	var aC, cm, cn, co, L, aD, aE, aF, cp, aG, aH, aI, aJ, aK, c, aL int32
	var aM, cq, aa, cr, w, aN, aO, cs, ct, cu, aP, e, cv, cw, cx, cy int32
	var aQ, aR, aS, aT, aU, aV, cz, ab, cA, x, aW, aX, cB, cC, cD, aY int32
	var f, cE, cF, cG, cH, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cI int32
	var a9, ac, cJ, ba, cK, cL, n, cM, cN, cO, cP, bb, bc, y, cQ, cR int32
	var cS, cT, N, bd, be, d, bf, cU, ad, cV, z, bg, bh, cW, cX, cY int32
	var bi, g, cZ, c0, c1, c2, bj, bk, bl, bm, c3, bn, c4, ae, c5, A int32
	var bo, bp, c6, c7, c8, bq, j, c9, da, af, ag, br, bs, bt, bu, bv int32
	var B, r, bw, O, bx, by, bz, bA, bB, bC, db, ah, dc, C, bD, bE int32
	var dd, de, df, bF, h, dg, dh, di, dj, bG, bH, bI, bJ, s, bK, dk int32
	var dl, P, bL, bM, bN, bO, bP, bQ, bR, bS, bT, t, u, bU, Q, D int32
	var ai, bV, bW, bX, aj, E, F, bY, bZ, o, p, b0, i, k, b1, b2 int32
	var R, b3, b4, S, b5, b6, G int32
	var dm int64
	_, _, _, _ = cg, ck, cl, co
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	dm = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 339
	cl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aA = q + 6745
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto Z
	}
	aB = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto ab
	}
	aC = q + 27635
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, q+124861, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	aF = m.G1
	Fn435(m, aF+319, 278, aF+2336)
	a = m.M
	G = 0
f:
	m.G0 = b + 80
	return G
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		G = i
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		G = i
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		G = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = i
	goto f
b:
	b0 = m.G1
	Fn435(m, b0+319, o, b0+2336)
	a = m.M
	i = 0
	k = p
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
ad:
	aM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aa, cr)
	a = m.M
	if w == 0 {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		e = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	e = w
u:
	cv = m.G18
	if e == cv {
		goto v
	}
	cw = m.G17
	if e == cw {
		goto v
	}
	cx = m.G5
	if e != cx {
		goto af
	}
v:
	cy = m.G18
	aS = base.B2i32(e == cy)
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aS != 0 {
		goto x
	}
	aV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ab, cA)
	a = m.M
	if x == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		f = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	f = x
y:
	cE = m.G18
	if f == cE {
		goto z
	}
	cF = m.G17
	if f == cF {
		goto z
	}
	cG = m.G5
	if f != cG {
		goto ai
	}
z:
	cH = m.G18
	a3 = base.B2i32(f == cH)
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if a3 != 0 {
		goto x
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		i = a6
		k = c
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	i = a8
	k = c
	goto a
B:
	cp = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aG = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto t
	}
	aH = 278
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		o = aH
		p = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	o = aH
	p = aK
	goto b
g:
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	if ax < 1 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 12 {
		goto B
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3]))) = az
	v = *(*int32)(unsafe.Add(a, uint32(ay+953204+az<<2)+2820))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	ck = m.Env.PyObject_Init(m, v, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto t
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto C
	case 1:
		goto ak
	default:
		goto W
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
q:
	b9 = m.G1
	ca = Fn540(m, l3, l1+l2<<2, b+56, b+72, l2, T, b9+339)
	a = m.M
	if ca < 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		W = an
		goto al
	}
	cb = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ao {
		goto am
	}
	cc = m.G18
	*(*int32)(unsafe.Add(a, uint32(cc))) = ao + 1
am:
	ap = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	W = ap
al:
	if l2 != 0 {
		l = W
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cd != 0 {
		l = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 125320
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+124861, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto q
V:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	if X != 0 {
		l = X
		goto g
	}
	ch = m.G18
	au = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < au {
		goto aq
	}
	ci = m.G18
	*(*int32)(unsafe.Add(a, uint32(ci))) = au + 1
aq:
	av = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	l = av
	goto g
ak:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	X = J
	goto C
X:
	aA = q + 7219
	goto Y
Z:
	aB = 1
	goto aa
ab:
	aC = q + 125320
	goto ac
ae:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto D
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aO, ct)
	a = m.M
	if cu != 0 {
		goto as
	}
	o = 287
	p = c
	goto b
D:
	aP = Fn452(m, aa)
	a = m.M
	if aP != 0 {
		e = aP
		goto u
	}
	o = 287
	p = c
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
k:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		i = F
		k = c
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		i = F
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	i = F
	k = c
	goto a
l:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bX = m.G1
	Fn435(m, bX+319, ai, bX+2336)
	a = m.M
	aj = 0
	if Q == aj {
		i = aj
		k = c
		goto a
	}
	E = Q
	F = aj
	goto k
x:
	cI = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[6])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if ba == 0 {
		goto at
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ac, a9)
	a = m.M
	n = cK
au:
	if n != 0 {
		goto av
	}
	o = 290
	p = c
	goto b
F:
	Q = a1
	D = a2
	ai = 287
	goto l
af:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aR < aQ {
		a1 = aQ
		a2 = e
		goto F
	}
	aS = aR
	goto ag
ah:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto G
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aX, cC)
	a = m.M
	if cD != 0 {
		goto aw
	}
	o = 287
	p = c
	goto b
G:
	aY = Fn452(m, ab)
	a = m.M
	if aY != 0 {
		f = aY
		goto y
	}
	o = 287
	p = c
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ai:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aZ <= a0 {
		a3 = a0
		goto aj
	}
	a1 = aZ
	a2 = f
	goto F
at:
	cL = m.Env.PyObject_GetAttr(m, ac, a9)
	a = m.M
	n = cL
	goto au
av:
	cM = m.G18
	if l == cM {
		goto H
	}
	cN = m.G17
	if l == cN {
		goto H
	}
	cO = m.G5
	if l != cO {
		goto ax
	}
H:
	cP = m.G18
	bc = base.B2i32(l == cP)
ay:
	if bc != 0 {
		goto az
	}
	d = n
m:
	bf = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ad, cV)
	a = m.M
	if z == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		g = z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	g = z
I:
	cZ = m.G18
	if g == cZ {
		goto J
	}
	c0 = m.G17
	if g == c0 {
		goto J
	}
	c1 = m.G5
	if g != c1 {
		goto aB
	}
J:
	c2 = m.G18
	bk = base.B2i32(g == c2)
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[4])))
	if bk == 0 {
		goto aD
	}
	c4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[5])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bn, ae, c5)
	a = m.M
	if A == 0 {
		goto aE
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		j = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	j = A
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G12
	if c9 == da {
		goto aF
	}
	bv = b + 60
	B = j
	r = 0
	bw = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	O = Fn445(m, B, bv, bw)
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
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if O == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC == 0 {
		bP = O
		goto N
	}
d:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto aH
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
aH:
	E = d
	F = bT
	goto k
c:
	bU = m.G1
	Fn435(m, bU+319, u, bU+2336)
	a = m.M
	E = t
	F = 0
	goto k
ax:
	bb = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ay
	}
	t = n
	u = 291
	goto c
az:
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	N = Fn442(m, y+776572, 0, cQ, c, cR, cS, cT)
	a = m.M
	if N == 0 {
		t = n
		u = 292
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		d = N
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		d = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = N
	goto m
O:
	t = d
	u = 295
	goto c
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bh, cX)
	a = m.M
	if cY == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn452(m, ad)
	a = m.M
	if bi == 0 {
		goto O
	}
	g = bi
	goto I
aB:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto aC
	}
	Q = d
	D = g
	ai = 295
	goto l
o:
	t = d
	u = 296
	goto c
P:
	t = d
	u = 297
	goto c
N:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto d
aD:
	db = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[10])))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bn, ah, dc)
	a = m.M
	if C == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		h = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bD + 1
	h = C
Q:
	dg = m.G18
	if h == dg {
		goto R
	}
	dh = m.G17
	if h == dh {
		goto R
	}
	di = m.G5
	if h != di {
		goto aK
	}
R:
	dj = m.G18
	bH = base.B2i32(h == dj)
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if bH == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	P = m.Env.PyObject_VectorcallMethod(m, dl, b+56, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if P != 0 {
		goto aN
	}
	t = d
	u = 298
	goto c
aE:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aO
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bq = Fn452(m, ae)
	a = m.M
	if bq == 0 {
		goto o
	}
	j = bq
	goto L
aF:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	bv = b + 56
	B = af
	r = ag
	bw = 2
	goto aG
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aR
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bE, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn452(m, ah)
	a = m.M
	if bF == 0 {
		goto P
	}
	h = bF
	goto Q
aK:
	bG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto aL
	}
	Q = d
	D = h
	ai = 297
	goto l
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto d
	}
	bP = P
	goto N
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1374(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, G, C, an, ao, ap, aq, H, d, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, I, o, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, J, h, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, K, u, aY, aZ, a0, a1, a2, a3, a4, L, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, N, p, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, O, i, bo, bp, bq, br, bs, bt, bu, bv, bw, P, v, bx, by int32
	var bz, bA, bB, bC, bD, Q, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, R, q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, S, r, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, T, y, b6, b7, b8, b9, ca, U, j int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, V, w, ck, cl, cm, cn, co int32
	var cp, cq, W, g, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, X, s int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, Y, k, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, Z, l, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, aa, n, c4, c5, c6, c7, c8, c9, da, db, dc, dd, ab, z, de int32
	var df, dg, dh, di, ac, x, ad, dj, dk, dl, dm, dn, ae, A, do, dp int32
	var dq, dr, ds, af, t, dt, du, dv, dw, dx, dy, dz, dA, dB, ag, ah int32
	var ai, D, aj, E, ak, al, B int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU int64
	am = m.G0
	b = am - 144
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		B = F
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	H = Fn1388(m, b+92, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))) = H
	if H == G {
		goto a
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	I = Fn1388(m, b+88, b+96, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	J = Fn1388(m, b+84, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	dC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	dE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dE, int64(32))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	K = Fn1388(m, b+80, b+96, aW, aV, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = K
	if K == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	L = Fn1388(m, b+76, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	dF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dG
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	dH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dH, int64(32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	N = Fn1388(m, b+72, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	O = Fn1388(m, b+68, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	dI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	dK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dK, int64(32))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	P = Fn1388(m, b+64, b+96, bv, bu, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	Q = Fn1388(m, b+60, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	dL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dM
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
	dN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dN, int64(32))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	R = Fn1388(m, b+56, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	S = Fn1388(m, b+52, b+96, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	T = Fn1388(m, b+48, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	U = Fn1388(m, b+44, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	dO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	dQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dQ, int64(32))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	V = Fn1388(m, b+40, b+96, ci, ch, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	W = Fn1388(m, b+36, b+96, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	dR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dS
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	dT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dT, int64(32))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	X = Fn1388(m, b+32, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))) = X
	if X == 0 {
		goto a
	}
	s = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	Y = Fn1388(m, b+28, b+96, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	Z = Fn1388(m, b+24, b+96, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))) = Z
	if Z == 0 {
		goto a
	}
	l = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	aa = Fn1388(m, b+20, b+96, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	ab = Fn1388(m, b+16, b+96, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	ac = Fn1388(m, b+12, b+96, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(dU, int64(32))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	ae = Fn1388(m, b+8, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))) = ae
	if ae == 0 {
		goto a
	}
	A = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	af = Fn1388(m, b+4, b+96, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	ag = Fn1388(m, b, b+96, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		B = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = 0
	if ai == D {
		al = D
		goto c
	}
	B = D
b:
	m.G0 = b + 144
	return B
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		B = F
		goto b
	}
	E = -1
	ak = aj + E
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		B = E
		goto b
	}
	al = E
	goto c
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cs, b, h, z, U, az, V, aA, ct, cu, W, aB, X, Y, Z int32
	var aC, aD, aa, ab, aE, cv, aF, aG, cw, cx, ac, aH, ad, aI, cy, aJ int32
	var cz, cA, aK, cB, aL, cC, aM, A, aN, cD, aO, cE, aP, B, aQ, cF int32
	var aR, cG, aS, C, aT, cH, aU, cI, aV, D, aW, cJ, aX, cK, aY, E int32
	var aZ, cL, a0, cM, a1, F, a2, cN, a3, cO, a4, G, a5, cP, a6, cQ int32
	var a7, H, a8, cR, a9, cS, ba, I, bb, cT, bc, cU, bd, J, be, bf int32
	var ae, af, cV, bg, bh, ag, i, j, cW, cX, cY, cZ, bi, K, bj, bk int32
	var ah, bl, c0, ai, c1, bm, c2, bn, aj, bo, c3, bp, c4, bq, ak, br int32
	var c5, bs, c6, bt, al, bu, c7, bv, c8, bw, am, bx, c9, by, da, bz int32
	var an, bA, db, bB, dc, bC, ao, bD, dd, bE, de, bF, ap, bG, df, bH int32
	var dg, bI, aq, bJ, dh, bK, di, bL, ar, bM, dj, bN, dk, bO, e, n int32
	var o, p, q, r, s, t, u, v, dl, w, dm, dn, do, k, dp, bP int32
	var bQ, bR, dq, dr, ds, bS, bT, dt, L, du, N, dv, dw, d, bU, bV int32
	var dx, dy, O, bW, as, bX, bY, bZ, b0, b1, dz, dA, c, l, at, b2 int32
	var au, dB, g, b3, dC, dD, P, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, av, cg, ch, ci, f, cj, aw, ax, Q, ck, cl, cm, x int32
	var R, dE, dF, dG, ay, S, cn, co, cp, cq, cr int32
	var y, dH, dI, dJ, dK, dL, dM int64
	_, _, _ = dp, ds, dG
	T = 0
	cs = m.G0
	b = cs - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	h = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == T {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10657
	dp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	bP = k + 6745
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 1 {
		goto y
	}
	bQ = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	if l2 < 1 {
		goto A
	}
	bR = k + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, k+124861, b)
	a = m.M
d:
	ay = 0
C:
	S = *(*int32)(unsafe.Add(a, uint32(b+112+ay)))
	if S == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	cp = ay + 4
	if cp != 44 {
		ay = cp
		goto C
	}
	cq = m.G1
	Fn1387(m, cq+10530, 329, cq+4222)
	a = m.M
	cr = 0
D:
	m.G0 = b + 160
	return cr
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 125320
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, R+124861, b+32)
	a = m.M
	goto d
E:
	x = i + 2
	goto b
F:
	x = i + 3
	goto b
g:
	ax = 0
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b+112+ax)))
	if Q == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	cm = ax + 4
	if cm != 44 {
		ax = cm
		goto G
	}
	cr = aw
	goto D
a:
	cj = m.G1
	Fn1387(m, cj+10530, f, cj+4222)
	a = m.M
	aw = 0
	goto g
m:
	dt = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[69])))
	du = *(*int32)(unsafe.Add(a, uint32(w)+4))
	N = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bT == 0 {
		goto H
	}
	if N == 0 {
		goto I
	}
	dv = m.T0[N].(func(*base.Module, int32, int32) int32)(m, w, L)
	a = m.M
	d = dv
J:
	bU = 345
	if d == 0 {
		f = bU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	O = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto i
	}
	as = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		bY = as
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX
L:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if O == 0 {
		f = bU
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 == 0 {
		cc = O
		goto n
	}
e:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		aw = cd
		goto g
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	aw = cf
	goto g
M:
	bS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bS {
		bT = bS
		goto m
	}
	f = 344
	goto a
c:
	dl = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e == dl {
		goto o
	}
	dm = m.G17
	if e == dm {
		goto o
	}
	dn = m.G5
	if e != dn {
		goto M
	}
o:
	do = m.G18
	bT = base.B2i32(e == do)
	goto m
j:
	switch l2 + -1 {
	case 0:
		bk = T
		goto p
	case 1:
		goto N
	default:
		goto v
	}
k:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if cu&4 == 0 {
		goto O
	}
	W = l2 << 2
	aB = l1 + W
	X = b + 64 + W
	Y = 0
P:
	Z = Y << 2
	aC = *(*int32)(unsafe.Add(a, uint32(l3+16+Z)))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aD == 0 {
		goto Q
	}
	aa = X + 4
	ab = b + 112 + W
	aE = aD
R:
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cv == aC {
		goto S
	}
	aF = 4
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG != 0 {
		aa = aa + aF
		ab = ab + aF
		aE = aG
		goto R
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cw = m.G1
	cx = Fn1434(m, aC, b+64, X, b+156, cw+10657)
	a = m.M
	switch cx + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto T
	}
q:
	aJ = Y + 1
	if aJ != z {
		Y = aJ
		goto P
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK != 0 {
		A = aK
		goto V
	}
	cB = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aL {
		goto W
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aL + 1
W:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	A = aM
V:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN != 0 {
		B = aN
		goto X
	}
	cD = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aO {
		goto Y
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aO + 1
Y:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	B = aP
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ != 0 {
		C = aQ
		goto Z
	}
	cF = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aR {
		goto aa
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aR + 1
aa:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	C = aS
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT != 0 {
		D = aT
		goto ab
	}
	cH = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aU {
		goto ac
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aU + 1
ac:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	D = aV
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aW != 0 {
		E = aW
		goto ad
	}
	cJ = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aX {
		goto ae
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aX + 1
ae:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	E = aY
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aZ != 0 {
		F = aZ
		goto af
	}
	cL = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a0 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a0 + 1
ag:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	F = a1
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a2 != 0 {
		G = a2
		goto ah
	}
	cN = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a3 {
		goto ai
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a3 + 1
ai:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	G = a4
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 != 0 {
		H = a5
		goto aj
	}
	cP = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a6 {
		goto ak
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a6 + 1
ak:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	H = a7
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a8 != 0 {
		I = a8
		goto al
	}
	cR = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a9 {
		goto am
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a9 + 1
am:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	I = ba
al:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb != 0 {
		J = bb
		goto an
	}
	cT = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < bc {
		goto ao
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = bc + 1
ao:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	J = bd
an:
	if 0 < l2 {
		e = A
		n = D
		o = F
		p = E
		q = C
		r = G
		s = H
		t = B
		u = I
		v = J
		goto c
	}
	be = (1 - l2) & 3
	if be == 0 {
		ag = l2
		goto ap
	}
	bf = be
	ae = l2
	af = b + 112 + l2<<2
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if cV == 0 {
		x = ae
		goto b
	}
	bg = ae + 1
	bh = bf + -1
	if bh != 0 {
		bf = bh
		ae = bg
		af = af + 4
		goto aq
	}
	ag = bg
ap:
	if uint32(l2+2) < 3 {
		e = A
		n = D
		o = F
		p = E
		q = C
		r = G
		s = H
		t = B
		u = I
		v = J
		goto c
	}
	i = ag
	j = b + 112 + ag<<2
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if cW == 0 {
		x = i
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cX != 0 {
		goto as
	}
	x = i + 1
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto k
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto l
O:
	cz = m.G1
	cA = Fn1435(m, l3, b+64, b+112, l2, z, cz+10657, 1)
	a = m.M
	if cA < 0 {
		goto d
	}
	goto U
T:
	ad = *(*int32)(unsafe.Add(a, uint32(aB+Z)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
av:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cy<<2))) = ad
	goto q
S:
	ac = *(*int32)(unsafe.Add(a, uint32(aB+Z)))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto q
as:
	cY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cY == 0 {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cZ == 0 {
		goto F
	}
	bi = i + 4
	if bi != 1 {
		i = bi
		j = j + 16
		goto ar
	}
	e = A
	n = D
	o = F
	p = E
	q = C
	r = G
	s = H
	t = B
	u = I
	v = J
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bl {
		ai = bk
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = c0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	if ai != 0 {
		aj = ai
		goto ay
	}
	c1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bm {
		goto az
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bm + 1
az:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	aj = bn
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		ak = bo
		goto aA
	}
	c3 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bp {
		goto aB
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bp + 1
aB:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	ak = bq
aA:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br != 0 {
		al = br
		goto aC
	}
	c5 = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bs {
		goto aD
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bs + 1
aD:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	al = bt
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		am = bu
		goto aE
	}
	c7 = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bv {
		goto aF
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = bv + 1
aF:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	am = bw
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bx != 0 {
		an = bx
		goto aG
	}
	c9 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < by {
		goto aH
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = by + 1
aH:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	an = bz
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bA != 0 {
		ao = bA
		goto aI
	}
	db = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bB {
		goto aJ
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bB + 1
aJ:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	ao = bC
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD != 0 {
		ap = bD
		goto aK
	}
	dd = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bE {
		goto aL
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = bE + 1
aL:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	ap = bF
aK:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG != 0 {
		aq = bG
		goto aM
	}
	df = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bH {
		goto aN
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = bH + 1
aN:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	aq = bI
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ != 0 {
		ar = bJ
		goto aO
	}
	dh = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < bK {
		goto aP
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = bK + 1
aP:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	ar = bL
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM != 0 {
		e = aj
		n = am
		o = ao
		p = an
		q = al
		r = ap
		s = aq
		t = ak
		u = ar
		v = bM
		goto c
	}
	dj = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bN {
		goto aQ
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = bN + 1
aQ:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	e = aj
	n = am
	o = ao
	p = an
	q = al
	r = ap
	s = aq
	t = ak
	u = ar
	v = bO
	goto c
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	bk = K
	goto p
w:
	bP = k + 7219
	goto x
y:
	bQ = 1
	goto z
A:
	bR = k + 125320
	goto B
aS:
	if 1073741823 < au {
		f = l
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		ch = av
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		f = l
		goto a
	}
	ch = cg
aT:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	goto a
n:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto e
H:
	if N == 0 {
		goto aU
	}
	dz = m.T0[N].(func(*base.Module, int32, int32) int32)(m, w, L)
	a = m.M
	c = dz
aV:
	l = 347
	if c == 0 {
		f = l
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		au = at
		goto aW
	}
	b2 = at + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	au = b2
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[116])))
	if g == 0 {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
aX:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[41])))
	P = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), g)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if P == 0 {
		f = l
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto e
	}
	cc = P
	goto n
I:
	dw = m.Env.PyObject_GetAttr(m, w, L)
	a = m.M
	d = dw
	goto J
aU:
	dA = m.Env.PyObject_GetAttr(m, w, L)
	a = m.M
	c = dA
	goto aV
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, ae, af, at, bV, bW, z, Q, bX, bY, bZ, R, au int32
	var d, b0, av, ag, b1, aw, b2, S, b3, b4, b5, ax, ay, b6, g, v int32
	var ah, b7, az, aA, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, T int32
	var D, cj, ai, U, aB, c, aC, ck, aj, cl, K, aD, aE, cm, cn, co int32
	var aF, w, cp, aG, cq, aH, cr, cs, A, L, aI, i, ak, aJ, aK, aL int32
	var aM, al, ct, aN, aO, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var V, cF, am, W, aP, e, aQ, cG, an, cH, N, aR, aS, cI, cJ, cK int32
	var aT, x, cL, aU, cM, aV, cN, cO, B, aW, j, aX, aY, aZ, a0, a1 int32
	var ao, cP, a2, a3, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, X int32
	var c1, Y, ap, a4, f, c2, a5, c3, a6, c4, c5, C, E, c6, c7, k int32
	var a7, a8, a9, c8, ba, c9, bb, da, db, y, bc, bd, dc, Z, dd, de int32
	var df, be, t, bf, bg, dg, bh, dh, bi, di, dj, h, aq, dk, bj, bk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aa, dw, ab, ar, bl int32
	var u, F, dx, dy, dz, dA, dB, dC, bm, dD, dE, dF, dG, dH, dI, bn int32
	var G, H, I, J, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO int32
	var l, n, o, p, q, r, s, bP, O, ad, bQ, bR, bS, P int32
	var dJ int64
	_, _ = bZ, b5
	as = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bU = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == as {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 125320
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, S+124861, b)
	a = m.M
b:
	bS = m.G1
	Fn2451(m, bS+98212, 519, bS+3214)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
k:
	v = 0
	if g == v {
		l = v
		n = v
		o = v
		p = v
		q = v
		r = v
		s = v
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G27
	if ah != b7 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az <= 1073741823 {
		goto R
	}
	c = g
d:
	aC = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[120])))
	aj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ck, aj, cl)
	a = m.M
	if K == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		w = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
	w = K
l:
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[122])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto T
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	A = cr
U:
	if A != 0 {
		goto V
	}
	L = 0
	l = w
	n = L
	o = L
	p = L
	q = L
	r = L
	s = c
a:
	Fn2428(m, l)
	a = m.M
	Fn2428(m, s)
	a = m.M
	Fn2428(m, p)
	a = m.M
	Fn2428(m, n)
	a = m.M
	Fn2428(m, o)
	a = m.M
	Fn2428(m, q)
	a = m.M
	Fn2428(m, r)
	a = m.M
	bP = m.G1
	Fn2451(m, bP+98212, 520, bP+3214)
	a = m.M
	O = v
W:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		P = O
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		P = O
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	if bR != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	P = O
	goto c
X:
	b6 = m.Env.PyObject_GetAttr(m, ag, av)
	a = m.M
	g = b6
	goto k
Y:
	if z == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
e:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[118])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto X
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ag, av)
	a = m.M
	g = b2
	goto k
i:
	if l2 != 1 {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto e
j:
	bV = m.G1
	bW = Fn2537(m, l3, l1+l2<<2, b+64, b+60, l2, ae, bV+99445)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW < 0 {
		goto Y
	}
	if l2 != 0 {
		d = z
		goto e
	}
	if z != 0 {
		d = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 125320
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, Q+124861, b+32)
	a = m.M
	goto b
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
m:
	if 1073741823 < ai {
		c = U
		goto d
	}
	aB = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		c = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = U
	goto d
Q:
	b8 = m.G26
	if ah != b8 {
		goto ab
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	T = cb
n:
	if T != 0 {
		goto ac
	}
	D = 0
	l = g
	n = D
	o = D
	p = D
	q = D
	r = D
	s = D
	goto a
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	ai = aA
	U = g
	goto m
ab:
	cc = m.G10
	if ah == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		T = cf
		goto n
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[119])))
	ci = m.Env.PyObject_Format(m, g, ch)
	a = m.M
	T = ci
	goto n
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = cj
	U = T
	goto m
o:
	l = 0
	n = bK
	o = bL
	p = bM
	q = bN
	r = bO
	s = c
	goto a
p:
	ac = 0
	bK = bJ
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	goto o
q:
	bJ = 0
	goto p
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aE, cn)
	a = m.M
	if co == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn2454(m, aj)
	a = m.M
	if aF == 0 {
		goto q
	}
	w = aF
	goto l
T:
	cs = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	A = cs
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	i = Fn2440(m, w, b+68, -2147483647)
	a = m.M
	if i == 0 {
		ak = 0
		l = w
		n = ak
		o = aI
		p = A
		q = ak
		r = ak
		s = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = m.G27
	if al != ct {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN <= 1073741823 {
		goto af
	}
	e = i
f:
	aQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
	an = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if N == 0 {
		goto ag
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
	x = N
t:
	cL = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[124])))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aV == 0 {
		goto ah
	}
	cN = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	B = cN
ai:
	if B == 0 {
		bF = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	j = Fn2440(m, x, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto aj
	}
	aX = 0
	l = B
	n = x
	o = aX
	p = e
	q = aW
	r = aX
	s = c
	goto a
v:
	if 1073741823 < am {
		e = W
		goto f
	}
	aP = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = W
	goto f
ae:
	cu = m.G26
	if al != cu {
		goto ak
	}
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	V = cx
w:
	if V == 0 {
		bJ = i
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	am = cF
	W = V
	goto v
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	am = aO
	W = i
	goto v
ak:
	cy = m.G10
	if al == cy {
		cz = m.G10
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		V = cB
		goto w
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[119])))
	cE = m.Env.PyObject_Format(m, i, cD)
	a = m.M
	V = cE
	goto w
x:
	bI = 0
	bK = bG
	bL = bH
	bM = e
	bN = bI
	bO = bI
	goto o
u:
	bG = bF
	bH = 0
	goto x
y:
	bF = 0
	goto u
ag:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto al
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aS, cJ)
	a = m.M
	if cK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aT = Fn2454(m, an)
	a = m.M
	if aT == 0 {
		goto y
	}
	x = aT
	goto t
ah:
	cO = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	B = cO
	goto ai
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G27
	if ao != cP {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 <= 1073741823 {
		goto an
	}
	f = j
g:
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[125])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a6 == 0 {
		goto ao
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	C = c4
ap:
	E = 0
	if C != 0 {
		goto aq
	}
	bc = 0
ar:
	bd = 0
	l = f
	n = bc
	o = bd
	p = e
	q = bd
	r = E
	s = c
	goto a
B:
	if 1073741823 < ap {
		f = Y
		goto g
	}
	a4 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		f = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = Y
	goto g
am:
	cQ = m.G26
	if ao != cQ {
		goto as
	}
	cR = m.G26
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = cT
C:
	if X != 0 {
		goto at
	}
	bG = 0
	bH = j
	goto x
an:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	Y = j
	ap = a3
	goto B
as:
	cU = m.G10
	if ao == cU {
		cV = m.G10
		cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
		cX = m.T0[cW].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		X = cX
		goto C
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	c0 = m.Env.PyObject_Format(m, j, cZ)
	a = m.M
	X = c0
	goto C
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = X
	ap = c1
	goto B
ao:
	c5 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	C = c5
	goto ap
au:
	dc = m.G1
	Z = m.Env.PyObject_Repr(m, y)
	a = m.M
	if Z != 0 {
		goto av
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
aq:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[126])))
	k = m.Env.PyObject_Format(m, C, c7)
	a = m.M
	if k == 0 {
		a7 = 0
		l = f
		n = a7
		o = C
		p = e
		q = a7
		r = E
		s = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	c8 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[127])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bb == 0 {
		goto aw
	}
	da = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	y = da
ax:
	if y != 0 {
		goto au
	}
	bc = k
	goto ar
aw:
	db = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	y = db
	goto ax
av:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[119])))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	df = m.G27
	if de == df {
		t = Z
		goto E
	}
	be = Fn2612(m, Z, dd)
	a = m.M
	if be != 0 {
		t = be
		goto E
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
E:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[128])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bi == 0 {
		goto ay
	}
	di = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	h = di
az:
	if h != 0 {
		goto aA
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = E
	s = c
	goto a
ay:
	dj = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	h = dj
	goto az
aA:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G27
	if aq != dk {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj <= 1073741823 {
		goto aC
	}
	u = h
h:
	F = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = 25
	H = 31
	I = 2
	J = 7
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = Fn2441(m, b+64, 12, dD+dE+dF+dG+dH+dI+67, bn<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bn)>>(uint(I)%32))&J|(bm<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bm)>>(uint(I)%32))&J)|(bo<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bo)>>(uint(I)%32))&J)|(bp<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bp)>>(uint(I)%32))&J)|(bq<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bq)>>(uint(I)%32))&J)|(br<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(br)>>(uint(I)%32))&J))
	a = m.M
	if bs != 0 {
		goto aD
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = u
	s = c
	goto a
G:
	if 1073741823 < ar {
		u = ab
		goto h
	}
	bl = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		u = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = ab
	goto h
aB:
	dl = m.G26
	if aq != dl {
		goto aE
	}
	dm = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aa = do
H:
	if aa == 0 {
		l = f
		n = k
		o = h
		p = e
		q = t
		r = E
		s = c
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aa
	ar = dw
	goto G
aC:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	ab = h
	ar = bk
	goto G
aE:
	dp = m.G10
	if aq == dp {
		dq = m.G10
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aa = ds
		goto H
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[119])))
	dv = m.Env.PyObject_Format(m, h, du)
	a = m.M
	aa = dv
	goto H
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	O = bs
	goto W
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cb, b, am, U, V, an, W, ao, X, ap, Y, cc, cd, aq, ce int32
	var ar, cf, as, G, cg, Z, ch, H, at, aa, ab, au, ac, av, ci, aw int32
	var cj, ax, w, ck, ay, az, cl, cm, cn, g, aA, h, aB, co, ad, cp int32
	var x, aC, aD, cq, cr, cs, aE, i, ct, aF, cu, aG, cv, cw, c, aH int32
	var aI, aJ, cx, ae, cy, y, aK, aL, cz, cA, cB, aM, e, aN, aO, cC int32
	var cD, z, aP, aQ, aR, cE, cF, af, ag, aS, aT, aU, aV, A, p, aW int32
	var aX, aY, B, aZ, a0, a1, a2, a3, a4, cG, cH, ah, ai, a5, a6, a7 int32
	var a8, q, C, a9, ba, bb, I, bc, bd, be, bf, bg, bh, bi, bj, cI int32
	var cJ, cK, cL, bk, bl, bm, cM, aj, cN, D, bn, bo, cO, cP, cQ, bp int32
	var f, cR, bq, cS, br, cT, cU, j, J, cV, cW, ak, al, bs, bt, bu int32
	var bv, l, k, bw, bx, cX, cY, n, by, K, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, o, r, s, bO, bP, bQ, bR int32
	var t, E, u, bS, bT, bU, bV, d, bW, v, L, bX, bY, N, bZ, b0 int32
	var O, b1, b2, b3, P, cZ, c0, c1, Q, b4, b5, R, b6, b7, S, b8 int32
	var b9, ca, F int32
	var c2, c3 int64
	_, _, _ = ck, cn, c1
	T = 0
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	if l3 == T {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 52694
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	ay = w + 6745
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto W
	}
	az = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, w+124861, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	ca = m.G1
	Fn3457(m, ca+52681, 1367, ca+4472)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 52694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27635
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+124861, b+32)
	a = m.M
	goto g
b:
	aA = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	co = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[137])))
	ad = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	cp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, co, ad, cp)
	a = m.M
	if x == 0 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		i = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	i = x
t:
	ct = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[139])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aG == 0 {
		goto Z
	}
	cv = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	c = cv
aa:
	if c != 0 {
		goto ab
	}
	o = i
	r = 0
	s = 1368
e:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if r == 0 {
		d = s
		goto a
	}
	bQ = r
	bR = s
ac:
	t = 0
	E = bQ
	u = bR
v:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if t == 0 {
		d = u
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		d = u
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = u
a:
	bW = m.G1
	Fn3457(m, bW+52681, d, bW+4472)
	a = m.M
	v = 0
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		F = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		F = v
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		F = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = v
	goto d
o:
	switch l2 + -2 {
	case 0:
		aa = T
		goto y
	case 1:
		goto ad
	default:
		goto T
	}
p:
	Y = 0
	cc = m.G1
	cd = Fn3584(m, l3, l1+l2<<2, b+80, Y, b+64, l2, U, cc+52694, Y)
	a = m.M
	if cd < Y {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		G = aq
		goto ae
	}
	ce = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto af
	}
	cf = m.G17
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
af:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	G = as
ae:
	if 1 < uint32(l2) {
		g = G
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b3 = l2
		goto s
	}
	Z = l2 + 1
	if Z == 2 {
		g = G
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if ch == 0 {
		b3 = Z
		goto s
	}
	g = G
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto p
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto q
S:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto r
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if aa != 0 {
		g = aa
		goto b
	}
	ci = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aw {
		goto al
	}
	cj = m.G17
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw + 1
al:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	g = ax
	goto b
ad:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aa = H
	goto y
U:
	ay = w + 7219
	goto V
W:
	az = 2
	goto X
Y:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aD, cr)
	a = m.M
	if cs != 0 {
		goto an
	}
	d = 1368
	goto a
z:
	aE = Fn3476(m, ad)
	a = m.M
	if aE != 0 {
		i = aE
		goto t
	}
	d = 1368
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Z:
	cw = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	c = cw
	goto aa
A:
	t = 0
	E = c
	u = 1368
	goto v
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aJ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if y == 0 {
		goto ao
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		e = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	e = y
C:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ap:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	z = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aR = 1368
	if z == 0 {
		t = e
		E = c
		u = aR
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G12
	if cE == cF {
		goto aq
	}
	A = e
	p = 0
	aW = b + 84
	aX = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aY = 0
	B = Fn3468(m, A, aW, aX, aY)
	a = m.M
	if p == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if B == 0 {
		bQ = c
		bR = aR
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G12
	if cG == cH {
		goto as
	}
	q = 0
	C = c
	a9 = b + 84
	ba = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bb = 0
	I = Fn3468(m, C, a9, ba, bb)
	a = m.M
	if q == bb {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if I != 0 {
		goto au
	}
	d = 1368
	goto a
ao:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto av
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aL, cA)
	a = m.M
	if cB == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn3476(m, ae)
	a = m.M
	if aM == 0 {
		goto A
	}
	e = aM
	goto C
aq:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + 1
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto I
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	A = af
	p = ag
	aW = b + 80
	aX = 2
	goto ar
as:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	q = ai
	C = ah
	a9 = b + 80
	ba = 3
	goto at
au:
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	cI = m.G18
	if g == cI {
		goto L
	}
	cJ = m.G17
	if g == cJ {
		goto L
	}
	cK = m.G5
	if g != cK {
		goto aA
	}
L:
	cL = m.G18
	bl = base.B2i32(g == cL)
aB:
	if bl == 0 {
		goto f
	}
	bm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[137])))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[142])))
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cM, aj, cN)
	a = m.M
	if D == 0 {
		goto aC
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		f = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + 1
	f = D
M:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[143])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto aD
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	j = cT
aE:
	J = 1370
	if j != 0 {
		goto aF
	}
	o = f
	r = 0
	s = J
	goto e
aA:
	bk = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aB
	}
	d = 1369
	goto a
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		o = l
		r = k
		s = J
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		o = l
		r = k
		s = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = l
	r = k
	s = J
	goto e
f:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		v = bJ
		goto x
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	v = bL
	goto x
aC:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto N
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bo, cP)
	a = m.M
	if cQ != 0 {
		goto aH
	}
	d = 1370
	goto a
N:
	bp = Fn3476(m, aj)
	a = m.M
	if bp != 0 {
		f = bp
		goto M
	}
	d = 1370
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aD:
	cU = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	j = cU
	goto aE
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G12
	if cV == cW {
		goto aI
	}
	l = f
	k = 0
	bw = b + 80 | 4
	bx = -2147483646
aJ:
	cX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cY = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[144])))
	if n == 0 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = by + 1
aK:
	K = m.Env.PyObject_Vectorcall(m, l, bw, bx, n)
	a = m.M
	if k == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if K != 0 {
		goto aL
	}
	d = 1370
	goto a
aI:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	l = ak
	k = al
	bw = b + 80
	bx = 3
	goto aJ
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, am, bW, I, an, R, ao, S, ap, bX, bY, T, aq, U, ar int32
	var J, bZ, b0, b1, b2, b3, as, V, W, at, b4, au, av, X, s, t int32
	var b5, b6, b7, b8, aw, b9, ax, ay, c, ca, az, cb, cc, e, Y, cd int32
	var ce, cf, cg, aA, aB, aC, aD, aE, ch, aF, ci, aG, cj, ck, f, aH int32
	var aI, cl, cm, d, aJ, Z, aK, aL, aM, cn, p, co, cp, aa, cq, cr int32
	var cs, aN, ab, ct, cu, cv, aO, aP, cw, aQ, h, cx, cy, cz, cA, cB int32
	var ac, aR, aS, aT, k, aU, aV, A, cC, cD, l, cE, cF, ad, ae, aW int32
	var aX, aY, aZ, a0, a1, B, af, cG, cH, C, a2, a3, ag, a4, a5, a6 int32
	var cI, cJ, n, a7, a8, i, a9, ba, bb, u, bc, bd, be, cK, cL, ah int32
	var bf, cM, ai, cN, D, bg, bh, cO, cP, cQ, bi, g, cR, bj, cS, bk int32
	var cT, cU, j, K, bl, cV, cW, aj, ak, bm, bn, bo, bp, E, bq, v int32
	var br, q, bs, bt, bu, bv, cX, bw, cY, bx, cZ, c0, by, bz, bA, bB int32
	var bC, bD, bE, bF, w, bG, r, x, F, bH, bI, bJ, al, y, z, bK int32
	var bL, o, L, bM, bN, N, bO, bP, G, O, c1, c2, c3, P, bQ, bR int32
	var Q, bS, bT, bU, H int32
	var c4 int64
	_, _ = b1, c3
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	c4 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto q
	}
	an = l1 + l2<<2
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
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 63793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27635
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, J+124861, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bU = m.G1
	Fn4121(m, bU+63747, 319, bU+3506)
	a = m.M
	H = 0
h:
	m.G0 = b + 80
	return H
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 63793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27635
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, O+124861, b+32)
	a = m.M
	goto f
P:
	G = s + 2
	goto d
Q:
	G = s + 3
	goto d
i:
	b9 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[147])))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if az == 0 {
		goto R
	}
	cb = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	e = cb
S:
	Y = 320
	if e == 0 {
		i = Y
		goto a
	}
	cd = m.G18
	if e == cd {
		goto s
	}
	ce = m.G17
	if e == ce {
		goto s
	}
	cf = m.G5
	if e != cf {
		goto T
	}
s:
	cg = m.G18
	aC = base.B2i32(e == cg)
U:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if aC == 0 {
		goto u
	}
	ch = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[147])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aG == 0 {
		goto V
	}
	cj = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	f = cj
W:
	if f == 0 {
		i = Y
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
X:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto n
	}
	Z = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		aL = Z
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK
Y:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		i = Y
		goto a
	}
	cn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[149])))
	co = m.G5
	if p != co {
		goto Z
	}
	cp = m.G5
	if d != cp {
		goto j
	}
	k = 0
b:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if k == 0 {
		goto u
	}
	A = 321
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[150])))
	l = Fn4118(m, cD)
	a = m.M
	if l == 0 {
		i = A
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G12
	if cE == cF {
		goto aa
	}
	a0 = b + 60
	a1 = -2147483647
	B = l
	af = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	C = Fn4130(m, B, a0, a1)
	a = m.M
	Fn4106(m, af)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if C == 0 {
		i = A
		goto a
	}
	ag = 0
	Fn4169(m, C, ag, ag, ag)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		i = A
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = A
a:
	a9 = m.G1
	Fn4121(m, a9+63747, i, a9+3506)
	a = m.M
	o = 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		H = o
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		H = o
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		H = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = o
	goto h
x:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto ac
	}
	V = l2
	W = b + 72 + l2<<2
	at = as
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b4 == 0 {
		G = V
		goto d
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto ad
	}
	X = au
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	s = X
	t = b + 72 + X<<2
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b5 == 0 {
		G = s
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b6 != 0 {
		goto af
	}
	G = s + 1
	goto d
M:
	b2 = m.G1
	b3 = Fn4214(m, l3, an, b+56, b+72, l2, I, b2+63793)
	a = m.M
	if b3 < 0 {
		goto f
	}
	goto x
q:
	if l2 != 2 {
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto i
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bX = m.G1
	bY = Fn4214(m, l3, an, b+56, b+72, l2, I, bX+63793)
	a = m.M
	if bY < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto r
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b7 == 0 {
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if b8 == 0 {
		goto Q
	}
	aw = s + 4
	if aw != 2 {
		s = aw
		t = t + 16
		goto ae
	}
	goto i
R:
	cc = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	e = cc
	goto S
l:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		o = y
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		o = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto k
e:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bJ = m.G1
	Fn4121(m, bJ+63747, F, bJ+3506)
	a = m.M
	al = 0
	if x == al {
		o = al
		goto k
	}
	y = al
	z = x
	goto l
ak:
	ba = 324
	bb = m.Env.PyObject_Size(m, n)
	a = m.M
	if bb == -1 {
		w = ba
		goto c
	}
	u = m.Env.PyLong_FromSsize_t(m, bb)
	a = m.M
	if u == 0 {
		w = ba
		goto c
	}
	bc = Fn4242(m, u, ay)
	a = m.M
	if 0 <= bc {
		goto al
	}
	r = u
	x = n
	F = 324
	goto e
T:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aA <= aB {
		aC = aB
		goto U
	}
	r = e
	x = aA
	F = 320
	goto e
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if n != 0 {
		goto ak
	}
	i = 323
	goto a
V:
	ck = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	f = ck
	goto W
j:
	aQ = 320
	h = m.Env.PyObject_RichCompare(m, d, p, int32(3))
	a = m.M
	if h != 0 {
		goto an
	}
	r = d
	x = 0
	F = aQ
	goto e
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G10
	if aa == cq {
		goto j
	}
	cr = m.G26
	if aa != cr {
		goto ao
	}
	if d != p {
		goto j
	}
	k = 0
	goto b
ao:
	cs = m.G31
	if aa != cs {
		goto j
	}
	if d == p {
		k = 0
		goto b
	}
	aN = 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ab != ct {
		k = aN
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cu != cv {
		k = aN
		goto b
	}
	aO = 1
	if ab == aO {
		goto ap
	}
	aP = 16
	cw = m.Env.Memcmp(m, d+aP, p+aP, ab)
	a = m.M
	if cw != 0 {
		k = aO
		goto b
	}
ap:
	k = 0
	goto b
an:
	cx = m.G18
	if h == cx {
		goto A
	}
	cy = m.G17
	if h == cy {
		goto A
	}
	cz = m.G5
	if h != cz {
		goto aq
	}
A:
	cA = m.G18
	ac = base.B2i32(h == cA)
ar:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aT = 0
	if ac < aT {
		r = d
		x = aT
		F = aQ
		goto e
	}
	k = ac
	goto b
aq:
	cB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ac = cB
	goto ar
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
as:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a0 = b + 56
	a1 = 2
	B = ad
	af = ae
	goto ab
D:
	y = 0
	z = n
	goto l
c:
	bG = m.G1
	Fn4121(m, bG+63747, w, bG+3506)
	a = m.M
	goto D
al:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bc != 0 {
		cK = m.G56
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		ah = 0
		Fn4169(m, cL, ah, ah, ah)
		a = m.M
		w = 325
		goto c
	}
	bf = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[153])))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[154])))
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ai, cN)
	a = m.M
	if D == 0 {
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		g = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + 1
	g = D
F:
	cR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[155])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bk == 0 {
		goto av
	}
	cT = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	j = cT
aw:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto ax
	}
	if 1073741823 < K {
		goto G
	}
	bl = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G12
	if cV == cW {
		goto ay
	}
	E = j
	bq = b + 60
	v = 0
	br = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	q = Fn4130(m, E, bq, br)
	a = m.M
	if v == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if q != 0 {
		goto aA
	}
	w = 326
	goto c
au:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto I
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bh, cP)
	a = m.M
	if cQ != 0 {
		goto aB
	}
	w = 326
	goto c
I:
	bi = Fn4134(m, ai)
	a = m.M
	if bi != 0 {
		g = bi
		goto F
	}
	w = 326
	goto c
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
av:
	cU = m.Env.PyObject_GetAttr(m, g, bj)
	a = m.M
	j = cU
	goto aw
ax:
	if 1073741823 < K {
		goto J
	}
	bE = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bF = m.G1
	Fn4121(m, bF+63747, 326, bF+3506)
	a = m.M
	goto D
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm + 1
aC:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	E = aj
	bq = b + 56
	v = ak
	br = 2
	goto az
aA:
	cX = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[147])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bx == 0 {
		goto aE
	}
	cZ = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, q)
	a = m.M
	by = cZ
aF:
	if 0 <= by {
		goto aG
	}
	r = q
	x = n
	F = 326
	goto e
aE:
	c0 = m.Env.PyObject_SetAttr(m, c, bw, q)
	a = m.M
	by = c0
	goto aF
aG:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		y = bB
		z = n
		goto l
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	y = bD
	z = n
	goto l
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b6, b, b7, V, W, an, b8, b9, o, L, ca, cb, cc, N, ao int32
	var c, ap, cd, X, ce, t, aq, O, cf, cg, ch, ar, as, at, ci, cj int32
	var ck, au, f, av, aw, cl, cm, ax, u, ay, az, cn, co, Y, Z, aA int32
	var aB, aC, aD, aE, v, r, aF, cp, cq, d, aG, aH, aI, aJ, aK, aL int32
	var aM, cr, cs, aN, ct, aa, aO, aP, ab, cu, cv, cw, cx, aQ, aR, aS int32
	var cy, cz, cA, aT, ac, aU, ad, aV, w, aW, aX, e, aY, aZ, a0, cB int32
	var a1, x, cC, cD, a2, a3, a4, a5, a6, a7, cE, a8, cF, cG, cH, a9 int32
	var P, y, ba, bb, bc, bd, be, h, bf, cI, cJ, bg, z, cK, cL, j int32
	var cM, cN, ae, af, bh, bi, bj, bk, A, ag, bl, bm, cO, cP, B, bn int32
	var bo, C, ah, bp, bq, br, cQ, cR, bs, D, bt, bu, bv, cS, ai, cT int32
	var E, bw, bx, cU, cV, cW, by, i, cX, cY, aj, ak, bz, bA, bB, bC int32
	var bD, F, s, bE, g, bF, bG, bH, bI, cZ, c0, bJ, Q, bK, c1, c2 int32
	var c3, c4, bL, R, bM, bN, bO, bP, bQ, bR, bS, bT, G, S, T, al int32
	var bU, bV, bW, bX, k, l, bY, H, I, J, bZ, b0, p, q, b1, b2 int32
	var n, U, b3, b4, b5, K int32
	var c5 int64
	_, _, _, _, _ = cc, ch, cx, cA, cH
	am = 0
	b6 = m.G0
	b = b6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	b7 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	if l3 == am {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 113441
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 125320
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, O+124861, b+48)
	a = m.M
b:
	b5 = m.G1
	Fn4121(m, b5+113423, 1438, b5+3506)
	a = m.M
	K = 0
f:
	m.G0 = b + 128
	return K
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		K = n
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		K = n
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = n
	goto f
g:
	if q == 0 {
		n = p
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		n = p
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		n = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = p
	goto c
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		p = I
		q = J
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		p = I
		q = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = I
	q = J
	goto g
a:
	bY = m.G1
	Fn4121(m, bY+113423, k, bY+3506)
	a = m.M
	H = h
	I = bf
	J = l
	goto i
j:
	k = 1444
	l = D
	goto a
k:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	bW = m.G1
	Fn4121(m, bW+113423, al, bW+3506)
	a = m.M
	bX = 0
	if S != 0 {
		H = S
		I = bX
		J = T
		goto i
	}
	p = bX
	q = T
	goto g
d:
	bf = 0
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[159])))
	bg = Fn4239(m, h, cJ)
	a = m.M
	if bf <= bg {
		goto S
	}
	k = 1440
	l = 0
	goto a
u:
	n = 0
	goto c
v:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if y == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	be = m.G1
	Fn4121(m, be+113423, 1439, be+3506)
	a = m.M
	goto u
e:
	a9 = m.G1
	Fn4121(m, a9+113423, 1439, a9+3506)
	a = m.M
	goto u
m:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = 0
	u = m.Env.PyObject_VectorcallMethod(m, cm, b+112, int32(-2147483646), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if u == 0 {
		P = f
		y = ax
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G12
	if cn == co {
		goto U
	}
	aE = b + 116
	v = f
	r = 0
	aF = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	d = Fn4130(m, v, aE, aF)
	a = m.M
	if r == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if d == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = m.G13
	if aM == cr {
		goto W
	}
	cs = m.G14
	if aM != cs {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 1 {
		ab = aN
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aO <= 1073741823 {
		ad = aa
		aV = aO
		goto B
	}
	w = aa
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		h = w
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		a4 = d
		a5 = w
		goto D
	}
	h = w
	goto d
Y:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Z
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, at, cj)
	a = m.M
	if ck == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	au = Fn4134(m, X)
	a = m.M
	if au == 0 {
		goto e
	}
	f = au
	goto m
aa:
	if o == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
o:
	ap = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[153])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[157])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cd, X, ce)
	a = m.M
	if t == 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	f = t
	goto m
r:
	if l2 != 1 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	c = N
	goto o
s:
	b8 = m.G1
	b9 = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, V, b8+113441)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b9 < 0 {
		goto aa
	}
	if l2 != 0 {
		c = o
		goto o
	}
	if o != 0 {
		c = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 113441
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 125320
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+124861, b+80)
	a = m.M
	goto b
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto s
U:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aE = b + 112
	v = Y
	r = Z
	aF = 3
	goto V
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cE = Fn4263(m)
	a = m.M
	if cE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 27635
	cF = m.G9
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, a8+53039, b+32)
	a = m.M
	goto e
D:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	h = a5
	goto d
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	x = m.T0[a1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		goto af
	}
	cC = m.T0[a1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cD = Fn4268(m, cC, 1)
	a = m.M
	if cD < 0 {
		P = x
		y = e
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		h = x
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		h = x
		goto d
	}
	a4 = e
	a5 = x
	goto D
H:
	aY = 0
	G = d
	S = aY
	T = aY
	al = 1439
	goto k
X:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ag
	}
	goto H
B:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
	w = ad
	goto C
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aU {
		w = ac
		goto C
	}
	ad = ac
	aV = aU
	goto B
A:
	if ab < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cu = m.G1
	cv = m.G9
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+124945, b)
	a = m.M
	goto H
W:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 1 {
		goto ah
	}
	ab = aP
	goto A
ai:
	aQ = 0
	if ab < aQ {
		aT = aQ
		goto aj
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS + 27635
	cy = m.G9
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, aS+53039, b+16)
	a = m.M
	aT = aR
aj:
	G = d
	S = aT
	T = 0
	al = 1439
	goto k
S:
	if bg == 0 {
		goto ak
	}
	z = 1442
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[150])))
	j = Fn4118(m, cL)
	a = m.M
	if j != 0 {
		goto al
	}
	k = z
	l = 0
	goto a
ak:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bs = 0
	D = m.Env.PyObject_VectorcallMethod(m, cR, b+112, int32(-2147483646), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if D != 0 {
		goto an
	}
	k = 1443
	l = bs
	goto a
al:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = m.G12
	if cM == cN {
		goto ao
	}
	A = j
	ag = 0
	bl = b + 116
	bm = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	B = Fn4130(m, A, bl, bm)
	a = m.M
	Fn4106(m, ag)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	C = 0
	if B == C {
		k = z
		l = C
		goto a
	}
	ah = 0
	Fn4169(m, B, ah, ah, ah)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		k = z
		l = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		k = z
		l = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = z
	l = C
	goto a
ao:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 1
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	A = ae
	ag = af
	bl = b + 112
	bm = 2
	goto ap
an:
	bv = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[153])))
	ai = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[162])))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cS, ai, cT)
	a = m.M
	if E == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		i = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	i = E
L:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cY = m.G12
	if cX == cY {
		goto at
	}
	bD = b + 116
	F = i
	s = 0
	bE = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	g = Fn4130(m, F, bD, bE)
	a = m.M
	if s == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if g == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G14
	if cZ != c0 {
		goto av
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= Q {
		goto N
	}
	if Q <= bJ>>1 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c1+Q<<2))) = g
h:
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
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto ax
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
ax:
	H = h
	I = bT
	J = D
	goto i
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ay
	}
	cU = m.G22
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bx, cV)
	a = m.M
	if cW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	by = Fn4134(m, ai)
	a = m.M
	if by == 0 {
		goto j
	}
	i = by
	goto L
at:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
az:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bD = b + 112
	F = aj
	s = ak
	bE = 2
	goto au
q:
	G = g
	S = h
	T = D
	al = 1444
	goto k
av:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bL = 0
	R = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), bL)
	a = m.M
	if R == bL {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
N:
	c2 = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= c2 {
		goto h
	}
	goto q
	goto q
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cz, b, aT, aB, aC, aU, aD, aV, aE, aW, cA, cB, aX, cC, aY int32
	var cD, aZ, Y, cE, aF, cF, Z, a0, aG, aH, a1, aI, a2, cG, a3, cH int32
	var cI, cJ, cK, F, cL, a4, a5, cM, cN, cO, G, cP, aa, ab, ac, cQ int32
	var a6, a7, ad, aJ, aK, aL, cR, aM, a8, cS, cT, cU, cV, cW, a9, ba int32
	var D, cX, cY, ae, H, bb, bc, d, n, c, I, bd, cZ, c0, be, c1 int32
	var c2, c3, e, bf, c4, bg, c5, bh, c6, c7, E, aN, c8, c9, J, bi int32
	var bj, bk, bl, bm, bn, da, db, dc, dd, g, de, df, dg, f, bo, dh int32
	var bp, di, bq, dj, dk, k, dl, af, aO, dm, ag, dn, do, dp, dq, dr int32
	var br, l, bs, bt, ds, dt, bu, bv, du, dv, dw, bw, bx, by, bz, o int32
	var bA, bB, bC, bD, dx, dy, aP, aQ, bE, bF, bG, bH, K, bI, bJ, p int32
	var bK, dz, q, bL, L, bM, bN, bO, bP, bQ, bR, dA, bS, dB, bT, bU int32
	var bV, bW, dC, dD, bX, bY, bZ, aR, b0, b1, ah, ai, N, aj, ak, al int32
	var am, b2, b3, aS, r, s, t, u, v, w, x, b4, b5, O, P, Q int32
	var R, S, T, an, ao, ap, aq, ar, as, b6, b7, y, z, A, B, C int32
	var b8, b9, ca, cb, cc, cd, ce, cf, h, i, j, cg, U, V, W, ch int32
	var ci, cj, ck, at, cl, cm, au, cn, co, av, cp, cq, cr, aw, dE, dF int32
	var dG, ax, cs, ct, ay, cu, cv, az, cw, cx, cy, X int32
	var dH, dI int64
	_, _, _ = cL, cO, dG
	aA = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aT = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aA {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto i
	}
	if aB == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 67897
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27635
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	a4 = F + 6745
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto S
	}
	a5 = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+124861, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	cy = m.G1
	Fn5199(m, cy+67829, 396, cy+3164)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 67897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aw+124861, b+32)
	a = m.M
	goto i
w:
	if W == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		X = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		X = U
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cq
	if cq != 0 {
		X = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = U
	goto e
a:
	cg = m.G1
	Fn5199(m, cg+67829, j, cg+3164)
	a = m.M
	U = 0
	V = h
	W = i
	goto w
x:
	h = 0
	i = c
	j = 403
	goto a
y:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	h = cc
	i = cd
	j = ce
	goto a
f:
	if y == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if C == 0 {
		h = z
		i = A
		j = B
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		h = z
		i = A
		j = B
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		h = z
		i = A
		j = B
		goto a
	}
	cc = z
	cd = A
	ce = B
	cf = C
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	y = an
	z = ao
	A = ap
	B = aq
	C = ar
	goto f
g:
	if T == 0 {
		y = O
		z = P
		A = Q
		B = R
		C = S
		goto f
	}
	an = O
	ao = P
	ap = Q
	aq = R
	ar = S
	as = T
	goto z
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	goto g
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	aS = 0
	if ai == aS {
		O = ah
		P = aj
		Q = ak
		R = al
		S = aS
		T = am
		goto g
	}
	r = ah
	s = ai
	t = aj
	u = ak
	v = al
	w = aS
	x = am
	goto b
c:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = m.G16
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[167])))
	if bd == cZ {
		goto U
	}
	c1 = m.G35
	if bd != c1 {
		goto V
	}
U:
	c2 = Fn5253(m, n, be)
	a = m.M
	e = c2
W:
	if e == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
X:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[168])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto Y
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	E = c6
Z:
	if E != 0 {
		goto aa
	}
	aN = 0
	ah = aN
	ai = e
	N = e
	aj = aN
	ak = c
	al = 403
	am = aN
	goto q
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[169])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = m.G27
	if cV == cW {
		D = ad
		goto ac
	}
	a9 = 0
	ba = Fn5241(m, ad, cU)
	a = m.M
	if ba == a9 {
		h = a9
		i = a7
		j = a6
		goto a
	}
	D = ba
ac:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[170])))
	ae = m.Env.PyUnicode_Concat(m, cY, D)
	a = m.M
	if ae != 0 {
		goto ad
	}
	H = 0
	ah = H
	ai = H
	N = D
	aj = H
	ak = H
	al = 402
	am = H
	goto q
B:
	cR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[166])))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		d = aJ
		n = aK
		c = aM
		I = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[166])))
	d = aJ
	n = aK
	c = cT
	I = aL
	goto c
h:
	cP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = b + 104
	if G == cP {
		aJ = ab
		aK = aa
		aL = ac
		goto B
	}
	cQ = m.G1
	a6 = 402
	a7 = 0
	ad = m.Env.PyObject_Repr(m, G)
	a = m.M
	if ad != 0 {
		goto ab
	}
	h = 0
	i = a7
	j = a6
	goto a
r:
	switch l2 + -2 {
	case 0:
		aG = aA
		goto C
	case 1:
		goto ae
	default:
		goto P
	}
s:
	cA = m.G1
	cB = Fn5240(m, l3, l1+l2<<2, b+64, b+88, l2, aB, cA+67897)
	a = m.M
	if cB < 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		Y = aX
		goto af
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto ag
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
ag:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	Y = aZ
af:
	if 1 < uint32(l2) {
		G = Y
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	aF = l2 + 1
	if aF == 2 {
		G = Y
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+88+aF<<2)))
	if cF == 0 {
		cr = aF
		goto v
	}
	G = Y
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	goto s
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	goto t
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	goto u
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if aG != 0 {
		G = aG
		goto h
	}
	cG = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a3 {
		goto am
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a3 + 1
am:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = cJ
	aK = cK
	aL = b + 104
	goto B
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aG = Z
	goto C
Q:
	a4 = F + 7219
	goto R
S:
	a5 = 2
	goto T
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = ab
	n = aa
	c = ae
	I = ac
	goto c
V:
	c3 = m.Env.PyObject_GetItem(m, n, be)
	a = m.M
	e = c3
	goto W
Y:
	c7 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	E = c7
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	J = m.Env.PyObject_VectorcallMethod(m, c9, b+100, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if J == 0 {
		goto x
	}
	da = m.G5
	if J != da {
		goto ao
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[172])))
	dd = m.G5
	g = Fn5192(m, dc)
	a = m.M
	if g != 0 {
		goto ap
	}
	h = dd
	i = c
	j = 405
	goto a
aq:
	aR = 0
	b0 = 405
	b1 = m.G5
	if K == aR {
		an = o
		ao = b1
		ap = c
		aq = b0
		ar = aR
		as = p
		goto z
	}
	ah = o
	ai = aR
	N = K
	aj = b1
	ak = c
	al = b0
	am = p
	goto q
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bX = m.Env.PyObject_VectorcallMethod(m, dD, b+100, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if bX != 0 {
		U = bX
		V = J
		W = c
		goto w
	}
	h = J
	i = c
	j = 408
	goto a
ap:
	de = m.G5
	if c != de {
		f = c
		goto as
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[174])))
	f = dg
as:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
at:
	dh = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[168])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto au
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = dj
av:
	dl = m.G5
	af = 406
	aO = 0
	if k != 0 {
		goto aw
	}
	r = 0
	s = f
	t = dl
	u = c
	v = af
	w = aO
	x = g
	goto b
au:
	dk = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = dk
	goto av
aw:
	dm = m.G1
	ag = m.Env.PyObject_Repr(m, k)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[169])))
	do = m.G5
	if ag == 0 {
		r = k
		s = f
		t = do
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dq = m.G27
	if dp == dq {
		l = ag
		goto ax
	}
	dr = m.G5
	br = Fn5241(m, ag, dn)
	a = m.M
	if br == 0 {
		r = k
		s = f
		t = dr
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	l = br
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dw = m.G5
	bw = 25
	bx = 31
	by = 2
	bz = 7
	o = Fn5278(m, b+64, 3, dv+du+37, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if o == 0 {
		r = 0
		s = f
		t = dw
		u = c
		v = af
		w = l
		x = g
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G12
	if dx == dy {
		goto ay
	}
	K = 0
	bI = -2147483647
	bJ = I
	p = g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	bK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	if q == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
aA:
	L = m.Env.PyObject_Vectorcall(m, p, bJ, bI, q)
	a = m.M
	Fn5183(m, K)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dA = m.G5
	if L != 0 {
		goto aB
	}
	h = dA
	i = c
	j = 405
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	K = aQ
	bI = 2
	bJ = b + 100
	p = aP
	goto az
aB:
	Fn5250(m, L)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = m.G5
	if !(bS <= 1073741823) {
		h = dB
		i = c
		j = 405
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	bU = 405
	bV = m.G5
	if bT == 0 {
		cc = bV
		cd = c
		ce = bU
		cf = L
		goto y
	}
	h = bV
	i = c
	j = bU
	goto a
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cz, b, aT, aB, aC, aU, aD, aV, aE, aW, cA, cB, aX, cC, aY int32
	var cD, aZ, Y, cE, aF, cF, Z, a0, aG, aH, a1, aI, a2, cG, a3, cH int32
	var cI, cJ, cK, F, cL, a4, a5, cM, cN, cO, G, cP, aa, ab, ac, cQ int32
	var a6, a7, ad, aJ, aK, aL, cR, aM, a8, cS, cT, cU, cV, cW, a9, ba int32
	var D, cX, cY, ae, H, bb, bc, d, n, c, I, bd, cZ, c0, be, c1 int32
	var c2, c3, e, bf, c4, bg, c5, bh, c6, c7, E, aN, c8, c9, J, bi int32
	var bj, bk, bl, bm, bn, da, db, dc, dd, g, de, df, dg, f, bo, dh int32
	var bp, di, bq, dj, dk, k, dl, af, aO, dm, ag, dn, do, dp, dq, dr int32
	var br, l, bs, bt, ds, dt, bu, bv, du, dv, dw, bw, bx, by, bz, o int32
	var bA, bB, bC, bD, dx, dy, aP, aQ, bE, bF, bG, bH, K, bI, bJ, p int32
	var bK, dz, q, bL, L, bM, bN, bO, bP, bQ, bR, dA, bS, dB, bT, bU int32
	var bV, bW, dC, dD, bX, bY, bZ, aR, b0, b1, ah, ai, N, aj, ak, al int32
	var am, b2, b3, aS, r, s, t, u, v, w, x, b4, b5, O, P, Q int32
	var R, S, T, an, ao, ap, aq, ar, as, b6, b7, y, z, A, B, C int32
	var b8, b9, ca, cb, cc, cd, ce, cf, h, i, j, cg, U, V, W, ch int32
	var ci, cj, ck, at, cl, cm, au, cn, co, av, cp, cq, cr, aw, dE, dF int32
	var dG, ax, cs, ct, ay, cu, cv, az, cw, cx, cy, X int32
	var dH, dI int64
	_, _, _ = cL, cO, dG
	aA = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aT = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aA {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto i
	}
	if aB == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 68239
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27635
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	a4 = F + 6745
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto S
	}
	a5 = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+124861, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	cy = m.G1
	Fn5199(m, cy+68171, 410, cy+3164)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 68239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aw+124861, b+32)
	a = m.M
	goto i
w:
	if W == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		X = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		X = U
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cq
	if cq != 0 {
		X = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = U
	goto e
a:
	cg = m.G1
	Fn5199(m, cg+68171, j, cg+3164)
	a = m.M
	U = 0
	V = h
	W = i
	goto w
x:
	h = 0
	i = c
	j = 414
	goto a
y:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	h = cc
	i = cd
	j = ce
	goto a
f:
	if y == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if C == 0 {
		h = z
		i = A
		j = B
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		h = z
		i = A
		j = B
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		h = z
		i = A
		j = B
		goto a
	}
	cc = z
	cd = A
	ce = B
	cf = C
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	y = an
	z = ao
	A = ap
	B = aq
	C = ar
	goto f
g:
	if T == 0 {
		y = O
		z = P
		A = Q
		B = R
		C = S
		goto f
	}
	an = O
	ao = P
	ap = Q
	aq = R
	ar = S
	as = T
	goto z
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	goto g
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	aS = 0
	if ai == aS {
		O = ah
		P = aj
		Q = ak
		R = al
		S = aS
		T = am
		goto g
	}
	r = ah
	s = ai
	t = aj
	u = ak
	v = al
	w = aS
	x = am
	goto b
c:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cZ = m.G16
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[167])))
	if bd == cZ {
		goto U
	}
	c1 = m.G35
	if bd != c1 {
		goto V
	}
U:
	c2 = Fn5253(m, n, be)
	a = m.M
	e = c2
W:
	if e == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
X:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[168])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto Y
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	E = c6
Z:
	if E != 0 {
		goto aa
	}
	aN = 0
	ah = aN
	ai = e
	N = e
	aj = aN
	ak = c
	al = 414
	am = aN
	goto q
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[169])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = m.G27
	if cV == cW {
		D = ad
		goto ac
	}
	a9 = 0
	ba = Fn5241(m, ad, cU)
	a = m.M
	if ba == a9 {
		h = a9
		i = a7
		j = a6
		goto a
	}
	D = ba
ac:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[179])))
	ae = m.Env.PyUnicode_Concat(m, cY, D)
	a = m.M
	if ae != 0 {
		goto ad
	}
	H = 0
	ah = H
	ai = H
	N = D
	aj = H
	ak = H
	al = 413
	am = H
	goto q
B:
	cR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[178])))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		d = aJ
		n = aK
		c = aM
		I = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[178])))
	d = aJ
	n = aK
	c = cT
	I = aL
	goto c
h:
	cP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = b + 104
	if G == cP {
		aJ = ab
		aK = aa
		aL = ac
		goto B
	}
	cQ = m.G1
	a6 = 413
	a7 = 0
	ad = m.Env.PyObject_Repr(m, G)
	a = m.M
	if ad != 0 {
		goto ab
	}
	h = 0
	i = a7
	j = a6
	goto a
r:
	switch l2 + -2 {
	case 0:
		aG = aA
		goto C
	case 1:
		goto ae
	default:
		goto P
	}
s:
	cA = m.G1
	cB = Fn5240(m, l3, l1+l2<<2, b+64, b+88, l2, aB, cA+68239)
	a = m.M
	if cB < 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		Y = aX
		goto af
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto ag
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
ag:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	Y = aZ
af:
	if 1 < uint32(l2) {
		G = Y
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	aF = l2 + 1
	if aF == 2 {
		G = Y
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+88+aF<<2)))
	if cF == 0 {
		cr = aF
		goto v
	}
	G = Y
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	goto s
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	goto t
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	goto u
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if aG != 0 {
		G = aG
		goto h
	}
	cG = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a3 {
		goto am
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a3 + 1
am:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = cJ
	aK = cK
	aL = b + 104
	goto B
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aG = Z
	goto C
Q:
	a4 = F + 7219
	goto R
S:
	a5 = 2
	goto T
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		d = ab
		n = aa
		c = ae
		I = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = ab
	n = aa
	c = ae
	I = ac
	goto c
V:
	c3 = m.Env.PyObject_GetItem(m, n, be)
	a = m.M
	e = c3
	goto W
Y:
	c7 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	E = c7
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	J = m.Env.PyObject_VectorcallMethod(m, c9, b+100, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if J == 0 {
		goto x
	}
	da = m.G5
	if J != da {
		goto ao
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[172])))
	dd = m.G5
	g = Fn5192(m, dc)
	a = m.M
	if g != 0 {
		goto ap
	}
	h = dd
	i = c
	j = 416
	goto a
aq:
	aR = 0
	b0 = 416
	b1 = m.G5
	if K == aR {
		an = o
		ao = b1
		ap = c
		aq = b0
		ar = aR
		as = p
		goto z
	}
	ah = o
	ai = aR
	N = K
	aj = b1
	ak = c
	al = b0
	am = p
	goto q
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bX = m.Env.PyObject_VectorcallMethod(m, dD, b+100, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if bX != 0 {
		U = bX
		V = J
		W = c
		goto w
	}
	h = J
	i = c
	j = 419
	goto a
ap:
	de = m.G5
	if c != de {
		f = c
		goto as
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[174])))
	f = dg
as:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
at:
	dh = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[168])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bq == 0 {
		goto au
	}
	dj = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = dj
av:
	dl = m.G5
	af = 417
	aO = 0
	if k != 0 {
		goto aw
	}
	r = 0
	s = f
	t = dl
	u = c
	v = af
	w = aO
	x = g
	goto b
au:
	dk = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = dk
	goto av
aw:
	dm = m.G1
	ag = m.Env.PyObject_Repr(m, k)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[169])))
	do = m.G5
	if ag == 0 {
		r = k
		s = f
		t = do
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dq = m.G27
	if dp == dq {
		l = ag
		goto ax
	}
	dr = m.G5
	br = Fn5241(m, ag, dn)
	a = m.M
	if br == 0 {
		r = k
		s = f
		t = dr
		u = c
		v = af
		w = aO
		x = g
		goto b
	}
	l = br
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dw = m.G5
	bw = 25
	bx = 31
	by = 2
	bz = 7
	o = Fn5278(m, b+64, 3, dv+du+37, bv<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bv)>>(uint(by)%32))&bz|(bu<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(bu)>>(uint(by)%32))&bz))
	a = m.M
	if o == 0 {
		r = 0
		s = f
		t = dw
		u = c
		v = af
		w = l
		x = g
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G12
	if dx == dy {
		goto ay
	}
	K = 0
	bI = -2147483647
	bJ = I
	p = g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	bK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	if q == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
aA:
	L = m.Env.PyObject_Vectorcall(m, p, bJ, bI, q)
	a = m.M
	Fn5183(m, K)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dA = m.G5
	if L != 0 {
		goto aB
	}
	h = dA
	i = c
	j = 416
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	K = aQ
	bI = 2
	bJ = b + 100
	p = aP
	goto az
aB:
	Fn5250(m, L)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = m.G5
	if !(bS <= 1073741823) {
		h = dB
		i = c
		j = 416
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	bU = 416
	bV = m.G5
	if bT == 0 {
		cc = bV
		cd = c
		ce = bU
		cf = L
		goto y
	}
	h = bV
	i = c
	j = bU
	goto a
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cB, b, aN, S, aO, am, aP, an, aQ, ao, aR, cC, cD, ap, aS int32
	var aq, aT, ar, aU, T, cE, cF, cG, cH, cI, aV, aW, as, at, cJ, au int32
	var av, A, B, cK, cL, cM, cN, aX, aY, f, H, aZ, cO, cP, a0, a1 int32
	var U, a2, cQ, a3, aw, a4, d, ax, a5, h, g, e, cR, cS, a6, cT int32
	var ay, a7, az, a8, a9, aA, aB, ba, bb, cU, cV, cW, bc, bd, be, bf int32
	var bg, c, I, bh, bi, cX, bj, cY, bk, cZ, c0, n, bl, bm, bn, bo int32
	var bp, c1, V, c2, W, c3, c4, i, bq, br, bs, bt, bu, bv, c5, c6 int32
	var c7, c8, k, bw, bx, by, bz, C, bA, c9, aC, X, da, db, dc, bB int32
	var j, dd, bC, de, bD, df, dg, o, dh, Y, di, dj, dk, bE, l, bF int32
	var bG, aD, dl, dm, dn, bH, do, dp, bI, bJ, bK, bL, bM, J, bN, bO int32
	var bP, bQ, bR, bS, bT, K, dq, dr, L, bU, bV, Z, bW, bX, ds, dt int32
	var p, bY, bZ, du, aE, b0, b1, b2, q, r, b3, b4, b5, b6, aa, ab int32
	var ac, ad, ae, aF, aG, aH, aI, aJ, aK, aL, s, t, u, v, w, D int32
	var x, y, z, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, N int32
	var O, P, cj, E, F, G, ck, cl, cm, cn, af, co, cp, ag, cq, cr int32
	var ah, cs, ct, Q, ai, dv, dw, dx, aj, cu, cv, ak, cw, cx, al, cy int32
	var cz, cA, R int32
	var dy, dz int64
	_, _ = cG, dx
	aM = 0
	cB = m.G0
	b = cB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	if l3 == aM {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto x
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27635
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+124861, b)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cA = m.G1
	Fn5199(m, cA+22717, 494, cA+3164)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 22785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 27635
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ai+124861, b+32)
	a = m.M
	goto c
V:
	Q = B + 2
	goto b
W:
	Q = B + 3
	goto b
X:
	Q = l2 + at
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cO = m.G14
	if aZ == cO {
		goto Y
	}
	cP = m.G13
	if aZ != cP {
		goto Z
	}
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		a1 = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	a1 = 0
aa:
	a4 = 0
	d = H
	ax = a1
ab:
	a5 = 0
	h = a4
	g = a5
	e = a5
g:
	if ax != 0 {
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G14
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cR != cS {
		goto ad
	}
	if a6 <= h {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cT+h<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if a7 < 1073741824 {
		a9 = a7
		aA = ay
		goto A
	}
	aB = ay
B:
	c = aB
	I = h + 1
ae:
	if g == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	cX = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[182])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bk == 0 {
		goto af
	}
	cZ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, f, bj)
	a = m.M
	n = cZ
ag:
	bl = 499
	if n == 0 {
		b6 = bl
		goto C
	}
	bm = 0
	bn = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if bn < bm {
		b3 = n
		b4 = bl
		b5 = bm
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	c1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[182])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn != 1 {
		goto ah
	}
	if W == 0 {
		goto ai
	}
	c3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	i = c3
aj:
	bq = 0
	br = 503
	if i != 0 {
		goto ak
	}
	aF = 0
	aG = c
	aH = d
	aI = e
	aJ = br
	aK = bq
F:
	aL = 0
	s = aF
	t = aL
	u = aL
	v = aL
	w = aG
	D = aH
	x = aI
	y = aJ
	z = aK
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if s == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if z == 0 {
		N = w
		O = x
		P = y
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		N = w
		O = x
		P = y
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		N = w
		O = x
		P = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	N = w
	O = x
	P = y
i:
	cj = m.G1
	Fn5199(m, cj+22717, P, cj+3164)
	a = m.M
	E = 0
	F = N
	G = O
H:
	if F == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		R = E
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		R = E
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		R = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = E
	goto e
I:
	aV = 3
	aW = l2 & aV
	if aW == aV {
		av = l2
		goto al
	}
	as = b + 56 + l2<<2
	at = 0
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if cJ == 0 {
		goto X
	}
	au = at + 1
	if aW^au != 3 {
		as = as + 4
		at = au
		goto am
	}
	av = l2 + au
al:
	if uint32(l2) < 3 {
		goto f
	}
	A = b + 56 + av<<2
	B = av
an:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK == 0 {
		Q = B
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cL != 0 {
		goto ao
	}
	Q = B + 1
	goto b
S:
	cH = m.G1
	cI = Fn5240(m, l3, aO, b+80, b+56, l2, S, cH+22785)
	a = m.M
	if cI < 0 {
		goto c
	}
	goto I
x:
	if l2 != 3 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	goto f
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	cC = m.G1
	cD = Fn5240(m, l3, aO, b+80, b+56, l2, S, cC+22785)
	a = m.M
	if cD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto I
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto y
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto z
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cM == 0 {
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cN == 0 {
		goto W
	}
	aX = B + 4
	if aX != 3 {
		A = A + 16
		B = aX
		goto an
	}
	goto f
j:
	aF = aa
	aG = ab
	aH = ac
	aI = ad
	aJ = ae
	aK = 0
	goto F
Z:
	U = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if U == 0 {
		a2 = 0
		N = a2
		O = a2
		P = 498
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	if a3 != 0 {
		a4 = -1
		d = U
		ax = a3
		goto ab
	}
	aw = 0
	aa = aw
	ab = aw
	ac = U
	ad = aw
	ae = 498
	goto j
C:
	aa = 0
	ab = c
	ac = d
	ad = e
	ae = b6
	goto j
D:
	aF = b3
	aG = c
	aH = d
	aI = e
	aJ = b4
	aK = b5
	goto F
a:
	aa = q
	ab = c
	ac = d
	ad = k
	ae = r
	goto j
av:
	b2 = 0
	s = C
	t = b2
	u = j
	v = o
	w = c
	D = d
	x = k
	y = 507
	z = b2
	goto n
h:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		E = be
		F = g
		G = e
		goto H
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	E = bg
	F = g
	G = e
	goto H
ac:
	ba = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ba != 0 {
		c = ba
		I = h
		goto ae
	}
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto h
	}
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = Fn5256(m, bb, cV)
	a = m.M
	if cW != 0 {
		goto aw
	}
	aa = 0
	ab = g
	ac = d
	ad = e
	ae = 498
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
	aB = aA
	goto B
ad:
	if a6 <= h {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		aB = az
		goto B
	}
	a9 = a8
	aA = az
	goto A
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
af:
	c0 = m.Env.PyObject_GetAttr(m, f, bj)
	a = m.M
	n = c0
	goto ag
K:
	goto av
ah:
	if W == 0 {
		goto ax
	}
	ds = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	p = ds
ay:
	bY = 510
	if p == 0 {
		b6 = bY
		goto C
	}
	bZ = 0
	du = m.Env.PyObject_SetItem(m, p, c, aY)
	a = m.M
	if bZ <= du {
		goto az
	}
	aE = 0
	s = bZ
	t = p
	u = aE
	v = aE
	w = c
	D = d
	x = e
	y = bY
	z = aE
	goto n
ai:
	c4 = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	i = c4
	goto aj
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto L
	}
	c5 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, c)
	a = m.M
	k = c5
M:
	if k == 0 {
		b3 = i
		b4 = br
		b5 = bq
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if e == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	C = 0
	bA = Fn5259(m, k, aY)
	a = m.M
	if C <= bA {
		goto aA
	}
	q = C
	r = 504
	goto a
L:
	if bt == 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if c6 != 0 {
		c7 = Fn5254(m, i, c)
		a = m.M
		k = c7
		goto M
	}
aB:
	c8 = Fn5255(m, i, c)
	a = m.M
	k = c8
	goto M
aA:
	if bA == 0 {
		h = I
		g = c
		e = k
		goto g
	}
	c9 = m.G1
	aC = 506
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X == 0 {
		q = C
		r = aC
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[169])))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = m.G27
	if db == dc {
		j = X
		goto aC
	}
	bB = Fn5241(m, X, da)
	a = m.M
	if bB == 0 {
		q = C
		r = aC
		goto a
	}
	j = bB
aC:
	dd = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[168])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bD == 0 {
		goto aD
	}
	df = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, f, bC)
	a = m.M
	o = df
aE:
	if o != 0 {
		goto aF
	}
	bN = 507
	bO = 0
aG:
	bP = 0
	s = C
	t = bP
	u = j
	v = bP
	w = c
	D = d
	x = k
	y = bN
	z = bO
	goto n
aD:
	dg = m.Env.PyObject_GetAttr(m, f, bC)
	a = m.M
	o = dg
	goto aE
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	L = Fn5202(m, dr, b+76, -2147483647)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	Z = 505
	if L == 0 {
		q = K
		r = Z
		goto a
	}
	Fn5250(m, L)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		q = K
		r = Z
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		q = K
		r = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = K
	r = Z
	goto a
aF:
	dh = m.G1
	Y = m.Env.PyObject_Repr(m, o)
	a = m.M
	if Y == 0 {
		goto K
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[169])))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dk = m.G27
	if dj == dk {
		l = Y
		goto aI
	}
	bE = Fn5241(m, Y, di)
	a = m.M
	if bE == 0 {
		goto K
	}
	l = bE
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aD = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	J = Fn5278(m, b+80, 5, do+dp+52, bI<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bI)>>(uint(bL)%32))&bM|(bH<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bH)>>(uint(bL)%32))&bM))
	a = m.M
	if J != 0 {
		goto aH
	}
	bN = aC
	bO = l
	goto aG
ax:
	dt = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	p = dt
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		h = I
		g = c
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		h = I
		g = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = I
	g = c
	goto g
}
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, au, b5, A, av, S, aw, T, ax, b6, b7, U, ay, V, az int32
	var B, b8, b9, ca, cb, cc, aA, W, X, aB, cd, aC, aD, Y, n, o int32
	var ce, cf, cg, ch, aE, Z, aF, ci, cj, ck, aG, cl, aa, cm, s, aH int32
	var aI, cn, co, cp, ab, cq, ac, cr, t, aJ, aK, cs, ct, cu, aL, e int32
	var cv, aM, cw, aN, cx, cy, ad, aO, aP, ae, cz, cA, af, u, aQ, aR int32
	var ag, ah, ai, aS, aT, g, C, D, cB, aU, aV, aW, aj, aX, aY, j int32
	var cC, aZ, cD, a0, cE, cF, c, a1, a2, a3, cG, E, cH, cI, cJ, a4 int32
	var cK, cL, k, ak, a5, a6, a7, a8, cM, al, cN, F, a9, ba, cO, cP int32
	var cQ, bb, cR, cS, am, an, bc, bd, be, bf, bg, v, p, bh, cT, G int32
	var bi, bj, bk, bl, ao, bm, bn, bo, bp, bq, br, bs, cU, ap, cV, w int32
	var bt, bu, cW, cX, cY, aq, H, cZ, bv, c0, bw, c1, c2, f, bx, ar int32
	var by, bz, c3, c4, as, at, bA, bB, bC, bD, x, bE, bF, q, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, I, J, K, L, bO, bP, h, l, i, bQ int32
	var bR, bS, bT, d, bU, r, N, bV, bW, O, bX, bY, y, P, c5, c6 int32
	var c7, Q, bZ, b0, R, b1, b2, b3, z int32
	var c8 int64
	_, _ = ca, c7
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	c8 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	av = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 83031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, B+124861, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	b3 = m.G1
	Fn5700(m, b3+82980, 778, b3+3818)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 83031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27635
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, P+124861, b+32)
	a = m.M
	goto c
P:
	y = n + 2
	goto b
Q:
	y = n + 3
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[188])))
	if cj < aF {
		goto R
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[189])))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cm)
	a = m.M
	if s == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
U:
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[190])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto V
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	c = cE
W:
	a1 = 780
	if c == 0 {
		I = a1
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cG = m.G1
	E = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if E != 0 {
		goto X
	}
	bM = 0
	bN = 781
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h = bM
	l = c
	i = bN
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if h == 0 {
		d = i
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		d = i
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = i
a:
	bU = m.G1
	Fn5700(m, bU+82980, d, bU+3818)
	a = m.M
	r = 0
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		z = r
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		z = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = r
	goto e
v:
	aA = (2 - l2) & 3
	if aA == 0 {
		Y = l2
		goto Z
	}
	W = l2
	X = b + 56 + l2<<2
	aB = aA
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if cd == 0 {
		y = W
		goto b
	}
	aC = W + 1
	aD = aB + -1
	if aD != 0 {
		W = aC
		X = X + 4
		aB = aD
		goto aa
	}
	Y = aC
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Y
	o = b + 56 + Y<<2
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if ce == 0 {
		y = n
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cf != 0 {
		goto ac
	}
	y = n + 1
	goto b
M:
	cb = m.G1
	cc = Fn5903(m, l3, av, b+64, b+56, l2, A, cb+83031)
	a = m.M
	if cc < 0 {
		goto c
	}
	goto v
q:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	b6 = m.G1
	b7 = Fn5903(m, l3, av, b+64, b+56, l2, A, b6+83031)
	a = m.M
	if b7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto r
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cg == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ch == 0 {
		goto Q
	}
	aE = n + 4
	if aE != 2 {
		n = aE
		o = o + 16
		goto ab
	}
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if J == 0 {
		d = K
		goto a
	}
	h = 0
	l = J
	i = K
	goto h
R:
	cq = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[191])))
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cr)
	a = m.M
	if t == 0 {
		goto ah
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		e = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	e = t
w:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[192])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aN == 0 {
		goto ai
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	ad = cx
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	if ad != 0 {
		goto ak
	}
	h = 0
	l = e
	i = 788
	goto h
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aI, co)
	a = m.M
	if cp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 780
	goto a
x:
	ab = Fn5703(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		j = ab
		goto U
	}
	d = 780
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	J = 0
	K = 788
	goto k
ah:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aK, ct)
	a = m.M
	if cu == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn5703(m, ac)
	a = m.M
	if aL == 0 {
		goto y
	}
	e = aL
	goto w
ai:
	cy = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	ad = cy
	goto aj
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cA = m.G12
	if cz == cA {
		goto an
	}
	g = 0
	C = -2147483647
	D = b + 68
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = Fn5687(m, cB, D, C)
	a = m.M
	if g == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aU != 0 {
		r = aU
		goto u
	}
	d = 788
	goto a
an:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ah = 2
	ai = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		g = u
		C = ah
		D = ai
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT
	if aT != 0 {
		g = u
		C = ah
		D = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = u
	C = ah
	D = ai
	goto m
V:
	cF = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	c = cF
	goto W
g:
	J = 0
	K = I
	goto k
X:
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[193])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cJ = m.G27
	if cI != cJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
ar:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[194])))
	k = Fn6025(m, b+76, cL)
	a = m.M
	if k != 0 {
		goto as
	}
	J = c
	K = 781
	goto k
aq:
	a4 = Fn6024(m, E, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 != 0 {
		goto ar
	}
	h = 0
	l = c
	i = 781
	goto h
as:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188])))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[195])))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, al, cN)
	a = m.M
	if F == a7 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
av:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G12
	if cR == cS {
		goto aw
	}
	bg = b + 68
	v = c
	p = 0
	bh = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	G = Fn5687(m, v, bg, bh)
	a = m.M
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
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if G == 0 {
		I = a1
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bs = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[188])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[191])))
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ap, cV)
	a = m.M
	if w == 0 {
		goto ay
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	H = w
aA:
	cZ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[196])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bw == 0 {
		goto aB
	}
	c1 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, H, bv)
	a = m.M
	f = c1
aC:
	bx = 787
	if f == 0 {
		I = bx
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G12
	if c3 == c4 {
		goto aD
	}
	x = f
	bE = -2147483648
	bF = b + 68
	q = 0
aE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bH = Fn5687(m, x, bF, bE)
	a = m.M
	if q == bG {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bH == 0 {
		I = bx
		goto g
	}
	r = bH
	goto u
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, ba, cP)
	a = m.M
	if cQ != 0 {
		goto aF
	}
	bM = k
	bN = 785
	goto Y
I:
	bb = Fn5703(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	if bb != 0 {
		goto av
	}
	h = k
	l = c
	i = 785
	goto h
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aw:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bg = b + 64
	v = am
	p = an
	bh = 3
	goto ax
ay:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto K
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bu, cX)
	a = m.M
	if cY != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 787
	goto a
K:
	aq = Fn5703(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if aq != 0 {
		H = aq
		goto aA
	}
	d = 787
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aB:
	c2 = m.Env.PyObject_GetAttr(m, H, bv)
	a = m.M
	f = c2
	goto aC
aD:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + 1
aJ:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	x = as
	bE = 1
	bF = b + 64
	q = at
	goto aE
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, Q, aB, ae, aC, af, aD, cm, cn, ag, aE, ah, aF int32
	var R, co, cp, cq, cr, cs, aG, ai, aj, aH, ct, aI, aJ, ak, n, o int32
	var cu, cv, cw, cx, aK, aL, cy, d, cz, al, cA, t, aM, aN, cB, cC int32
	var cD, aO, f, cE, cF, am, an, aP, aQ, aR, aS, u, aT, p, aU, aV int32
	var v, aW, aX, aY, aZ, a0, cG, cH, l, a1, cI, cJ, q, a2, a3, a4 int32
	var a5, e, S, a6, a7, cK, cL, g, c, a8, a9, ba, cM, cN, bb, ao int32
	var bc, bd, be, bf, ap, bg, bh, cO, cP, cQ, T, bi, bj, bk, bl, bm int32
	var cR, cS, cT, aq, bn, bo, cU, ar, as, w, bp, i, cV, j, bq, br int32
	var bs, cW, bt, cX, at, cY, x, bu, bv, cZ, c0, c1, bw, h, c2, c3 int32
	var au, av, bx, by, bz, bA, y, r, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, aw, bK, c4, c5, bL, ax, z, bM, bN, bO, bP, s, ay, az, bQ int32
	var bR, bS, A, B, C, D, E, F, bT, bU, G, H, bV, bW, bX, bY int32
	var bZ, U, V, W, X, Y, b0, I, J, K, L, N, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, k, Z, cb, cc, aa, cd, ce, O, ab, c6 int32
	var c7, c8, ac, cf, cg, ad, ch, ci, cj, P int32
	var c9 int64
	_, _, _ = cq, cT, c8
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	c9 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	if l3 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto u
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto v
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 85317
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 27635
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, R+124861, b+16)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cj = m.G1
	Fn5700(m, cj+85266, 2328, cj+3818)
	a = m.M
	P = 0
f:
	m.G0 = b + 96
	return P
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 85317
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 27635
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ab+124861, b+48)
	a = m.M
	goto d
S:
	O = n + 2
	goto a
T:
	O = n + 3
	goto a
g:
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[188])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[199])))
	cA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cz, al, cA)
	a = m.M
	if t == 0 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		f = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	f = t
w:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G12
	if cE == cF {
		goto V
	}
	u = f
	aT = b + 84
	p = 0
	aU = -2147483648
W:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	v = Fn5687(m, u, aT, aU)
	a = m.M
	if p == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if v == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
X:
	cG = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cH = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[200])))
	if l == 0 {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
Z:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[201])))
	q = m.Env.PyObject_VectorcallMethod(m, cJ, b+80, int32(-2147483646), l)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	e = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if e != 0 {
		goto aa
	}
	S = 0
	A = S
	B = S
	C = q
	D = S
	E = 2331
	F = S
B:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if bT <= 1073741823 {
		goto ab
	}
	U = A
	V = B
	W = D
	X = E
	Y = F
m:
	b0 = m.G1
	Fn5700(m, b0+85266, X, b0+3818)
	a = m.M
	I = U
	J = V
	K = W
	L = 0
	N = Y
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if N == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if K == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if J == 0 {
		k = L
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		k = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		k = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = L
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		P = k
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		P = k
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		P = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	P = k
	goto f
D:
	aG = (2 - l2) & 3
	if aG == 0 {
		ak = l2
		goto ad
	}
	ai = l2
	aj = b + 72 + l2<<2
	aH = aG
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ct == 0 {
		O = ai
		goto a
	}
	aI = ai + 1
	aJ = aH + -1
	if aJ != 0 {
		ai = aI
		aj = aj + 4
		aH = aJ
		goto ae
	}
	ak = aI
ad:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = ak
	o = b + 72 + ak<<2
af:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if cu == 0 {
		O = n
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cv != 0 {
		goto ag
	}
	O = n + 1
	goto a
P:
	cr = m.G1
	cs = Fn5903(m, l3, aB, b+80, b+72, l2, Q, cr+85317)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto D
u:
	if l2 != 2 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto g
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	cm = m.G1
	cn = Fn5903(m, l3, aB, b+80, b+72, l2, Q, cm+85317)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto v
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cx == 0 {
		goto T
	}
	aK = n + 4
	if aK != 2 {
		n = aK
		o = o + 16
		goto af
	}
	goto g
E:
	U = bW
	V = 0
	W = bX
	X = bY
	Y = bZ
	goto m
b:
	bV = 0
	bW = bV
	bX = bV
	bY = G
	bZ = H
	goto E
A:
	G = 2331
	H = 0
	goto b
r:
	A = c
	B = j
	C = c
	D = i
	E = 2340
	F = g
	goto B
l:
	bS = m.G1
	Fn5700(m, bS+85266, 2330, bS+3818)
	a = m.M
	k = 0
	goto h
U:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto al
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aN, cC)
	a = m.M
	if cD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aO = Fn5703(m, al)
	a = m.M
	if aO == 0 {
		goto l
	}
	f = aO
	goto w
V:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
an:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	u = am
	aT = b + 80
	p = an
	aU = 1
	goto W
i:
	ay = 2331
	az = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		G = ay
		H = az
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		G = ay
		H = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = ay
	H = az
	goto b
Y:
	s = d
	goto i
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+112))
	g = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		goto ao
	}
	c = m.Env.PySequence_List(m, e)
	a = m.M
	if c == 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bb = 0
	ao = m.Env.PyObject_VectorcallMethod(m, cN, b+80, int32(-2147483645), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if ao != 0 {
		goto ar
	}
	bW = c
	bX = bb
	bY = 2335
	bZ = g
	goto E
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		s = e
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		s = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = e
	goto i
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		bo = aq
		goto as
	}
	bn = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = bn
as:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= cU {
		goto at
	}
	bL = 0
	ax = bo
	z = ao
au:
	if 1073741823 < ax {
		goto J
	}
	bM = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
av:
	I = c
	J = bL
	K = z
	L = z
	N = g
	goto ac
ao:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if bg == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if bh == 0 {
		goto c
	}
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = Fn5724(m, bh, cP)
	a = m.M
	if cQ == 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = bi
	if T == bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm + 27635
	cR = m.G9
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, bm+53039, b)
	a = m.M
	G = 2331
	H = bl
	goto b
at:
	ar = 0
	as = ar
	w = ar
	bp = ar
	i = ao
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(cV+as)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
ax:
	if w == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	cW = m.Env.PyObject_IsInstance(m, j, v)
	a = m.M
	switch cW + 1 {
	case 0:
		A = c
		B = j
		C = c
		D = i
		E = 2339
		F = g
		goto B
	case 1:
		aw = i
		goto ay
	default:
	}
	bt = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[188])))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[203])))
	cY = *(*int32)(unsafe.Add(a, uint32(at)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cX, at, cY)
	a = m.M
	if x == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		h = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bu + 1
	h = x
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G12
	if c2 == c3 {
		goto aA
	}
	y = h
	r = 0
	bB = -2147483646
	bC = b + 84
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bD = Fn5687(m, y, bC, bB)
	a = m.M
	if r == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if bD == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	aw = bD
ay:
	bK = bp + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK < c4 {
		as = as + 4
		w = j
		bp = bK
		i = aw
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = j
	ax = c5
	z = aw
	goto au
az:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aC
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bv, c0)
	a = m.M
	if c1 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bw = Fn5703(m, at)
	a = m.M
	if bw == 0 {
		goto r
	}
	h = bw
	goto L
aA:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bx + 1
aD:
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < by {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = by + 1
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	y = au
	r = av
	bB = 3
	bC = b + 80
	goto aB
ab:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		U = A
		V = B
		W = D
		X = E
		Y = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	U = A
	V = B
	W = D
	X = E
	Y = F
	goto m
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bP, b, bQ, V, W, aq, bR, bS, r, H, bT, bU, bV, I, ar int32
	var J, bW, c, B, K, bX, bY, bZ, as, at, b0, au, b1, f, b2, b3 int32
	var b4, X, Y, av, aw, ax, ay, az, C, v, aA, b5, aB, aC, aD, aE int32
	var aF, b6, L, aG, b7, n, b8, b9, Z, aa, aH, aI, aJ, aK, aL, D int32
	var w, aM, g, aN, aO, aP, aQ, ca, h, aR, aS, aT, cb, cc, cd, aU int32
	var aV, ce, cf, cg, ch, s, aW, ci, cj, o, aX, aY, aZ, a0, a1, a2 int32
	var ck, p, a3, a4, a5, cl, cm, cn, co, cp, a6, N, a7, a8, a9, ba int32
	var d, bb, cq, ab, cr, E, bc, bd, cs, ct, cu, be, i, cv, bf, cw int32
	var cx, cy, cz, cA, ac, ad, bg, bh, bi, bj, bk, F, x, bl, cB, e int32
	var bm, bn, bo, bp, cC, cD, q, cE, cF, bq, O, br, cG, cH, cI, cJ int32
	var P, bs, bt, bu, bv, y, z, A, ae, bw, bx, by, cK, cL, cM, af int32
	var bz, Q, bA, bB, bC, ag, bD, ah, ai, aj, ak, cN, cO, cP, cQ, j int32
	var k, l, bE, al, bF, cR, am, R, an, S, bG, t, T, bH, bI, bJ int32
	var bK, bL, cS, cT, cU, cV, ao, bM, u, U, bN, bO, G int32
	var cW int64
	_, _, _, _, _, _, _, _, _ = bV, bZ, cd, cg, cn, cy, cM, cQ, cV
	ap = 0
	bP = m.G0
	b = bP - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bQ = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	if l3 == ap {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K + 42245
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K + 125320
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+124861, b+112)
	a = m.M
b:
	bJ = m.G1
	Fn5700(m, bJ+42168, 2531, bJ+3818)
	a = m.M
	G = 0
d:
	m.G0 = b + 192
	return G
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if U == 0 {
		G = u
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		G = u
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		G = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	G = u
	goto d
i:
	bM = m.G1
	Fn5700(m, bM+42168, ao, bM+3818)
	a = m.M
	u = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	cS = m.G1
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+62705, b)
	a = m.M
	ao = bL
	goto i
L:
	b0 = m.G5
	if B == b0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		f = B
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = b1
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b2 == 0 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G12
	if b3 == b4 {
		goto P
	}
	az = b + 180
	C = f
	v = 0
	aA = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = v
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	aB = Fn5687(m, C, az, aA)
	a = m.M
	if v == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if aB != 0 {
		d = aB
		goto f
	}
	ao = 2533
	goto i
R:
	if r == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
k:
	bW = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto L
	}
	bK = bW + 76127
	bL = 2532
	goto s
q:
	if l2 != 1 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	J = I
	goto k
r:
	bR = m.G1
	bS = Fn5903(m, l3, l1+l2<<2, b+176, b+172, l2, V, bR+42245)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bS < 0 {
		goto R
	}
	if l2 != 0 {
		J = r
		goto k
	}
	if r != 0 {
		J = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H + 42245
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H + 125320
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+124861, b+144)
	a = m.M
	goto b
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	goto r
g:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = T
	goto e
u:
	if 1073741823 < an {
		t = R
		T = S
		goto g
	}
	bG = an + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bG
	if bG != 0 {
		t = R
		T = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	t = R
	T = S
	goto g
v:
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	R = bF
	an = cR
	S = 0
	goto u
a:
	bE = m.G1
	Fn5700(m, bE+42168, l, bE+3818)
	a = m.M
	al = j
	bF = k
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cN = m.G1
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+62705, b+16)
	a = m.M
	j = ah
	k = ai
	l = aj
	goto a
n:
	j = d
	k = 0
	l = 2543
	goto a
U:
	bD = m.G1
	Fn5700(m, bD+42168, 2533, bD+3818)
	a = m.M
	u = 0
	goto e
w:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	bC = m.G1
	Fn5700(m, bC+42168, bz, bC+3818)
	a = m.M
	ag = 0
	if af == ag {
		u = ag
		goto e
	}
	al = af
	bF = ag
	goto v
O:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by + 78508
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, by+62705, b+96)
	a = m.M
	if f == 0 {
		goto U
	}
	af = 0
	bz = 2533
	Q = f
	goto w
h:
	ae = 0
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		j = y
		k = ae
		l = z
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		j = y
		k = ae
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = y
	k = ae
	l = z
	goto a
V:
	y = g
	z = 2536
	A = h
	goto h
f:
	bb = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[188])))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[208])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ab, cr)
	a = m.M
	if E == 0 {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		i = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	i = E
y:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != 0 {
		goto X
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf + 48537
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bf+62705, b+80)
	a = m.M
	y = d
	z = 2543
	A = i
	goto h
M:
	b6 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L != 0 {
		goto Y
	}
	bK = b6 + 78508
	bL = 2535
	goto s
P:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	az = b + 176
	C = X
	v = Y
	aA = 3
	goto Q
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aG {
		n = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = b7
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = m.G12
	if b8 == b9 {
		goto ac
	}
	aL = b + 180
	D = n
	w = 0
	aM = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	g = Fn5687(m, D, aL, aM)
	a = m.M
	if w == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if g != 0 {
		goto ae
	}
	ao = 2535
	goto i
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aL = b + 176
	D = Z
	w = aa
	aM = 2
	goto ad
ae:
	ca = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h == 0 {
		ah = g
		ai = 0
		aj = 2536
		ak = ca + 57040
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS == 0 {
		aT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 48537
		cb = m.G11
		cc = *(*int32)(unsafe.Add(a, uint32(cb)))
		cd = m.Env.PyErr_Format(m, cc, aT+62705, b+32)
		a = m.M
		y = g
		z = 2538
		A = h
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 23488
		ce = m.G11
		cf = *(*int32)(unsafe.Add(a, uint32(ce)))
		cg = m.Env.PyErr_Format(m, cf, aV+62705, b+48)
		a = m.M
		y = g
		z = 2539
		A = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	ch = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[205])))
	if s == 0 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
ai:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[206])))
	o = m.Env.PyObject_VectorcallMethod(m, cj, b+176, int32(-2147483645), s)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if o == 0 {
		j = g
		k = 0
		l = 2536
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ck = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		ah = o
		ai = 0
		aj = 2541
		ak = ck + 57040
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 0 {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 48537
		cl = m.G11
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, a5+62705, b+64)
		a = m.M
		af = o
		bz = 2541
		Q = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	a6 = 0
	N = m.Env.PyObject_VectorcallMethod(m, cp, b+176, int32(-2147483645), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if N == 0 {
		j = o
		k = a6
		l = 2541
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		d = N
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		d = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = N
	goto f
W:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ak
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, bd, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	be = Fn5703(m, ab)
	a = m.M
	if be == 0 {
		goto n
	}
	i = be
	goto y
X:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cA = m.G12
	if cz == cA {
		goto al
	}
	bk = b + 180
	F = i
	x = 0
	bl = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	e = Fn5687(m, F, bk, bl)
	a = m.M
	if x == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if e == 0 {
		goto n
	}
	cC = m.G5
	if e == cC {
		goto c
	}
	cD = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto an
	}
	ah = d
	ai = e
	aj = 2545
	ak = cD + 19305
	goto m
al:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bg + 1
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bk = b + 176
	F = ac
	x = ad
	bl = 2
	goto am
c:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu <= 1073741823 {
		goto aq
	}
	t = e
	T = d
	goto g
an:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = m.G14
	if cE != cF {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bq <= O {
		goto I
	}
	if O <= bq>>1 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O + 1
	cG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(cG+O<<2))) = e
	goto c
ar:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	P = m.Env.PyObject_VectorcallMethod(m, cJ, b+176, int32(-2147483646), int32(0))
	a = m.M
	if P != 0 {
		goto at
	}
	j = d
	k = e
	l = 2545
	goto a
I:
	cH = m.Env.PyList_Append(m, q, e)
	a = m.M
	if 0 <= cH {
		goto c
	}
	j = d
	k = e
	l = 2545
	goto a
at:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
aq:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	am = d
	R = e
	an = bv
	S = d
	goto u
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b3, b, aq, J, ar, V, as, W, at, X, au, Y, b4, b5, Z int32
	var av, aa, aw, ab, ax, K, b6, b7, b8, ac, b9, ca, ay, az, ad, ae int32
	var cb, af, ag, r, s, cc, cd, ce, cf, aA, cg, ch, t, aB, aC, ci int32
	var ah, cj, A, aD, aE, ck, cl, cm, aF, g, cn, aG, co, aH, cp, cq int32
	var c, aI, aJ, aK, aL, cr, aM, cs, aN, ct, cu, h, cv, aO, cw, aP int32
	var cx, cy, k, aQ, aR, aS, cz, L, cA, cB, cC, aT, i, aU, aV, aW int32
	var cD, cE, cF, aX, l, aY, aZ, a0, cG, ai, cH, B, a1, a2, cI, cJ int32
	var cK, a3, n, cL, cM, aj, ak, a4, a5, a6, a7, u, e, a8, a9, ba int32
	var cN, o, bb, N, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var cO, bo, cP, bp, cQ, cR, d, al, bq, cS, cT, j, br, am, bs, bt int32
	var bu, cU, cV, an, ao, bv, bw, bx, by, bz, v, C, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, w, D, E, F, bJ, bK, x, y, z, bL, bM int32
	var p, q, bN, bO, f, bP, G, O, bQ, bR, P, bS, bT, Q, bU, bV int32
	var H, R, cW, cX, cY, S, bW, bX, T, bY, bZ, U, b0, b1, b2, I int32
	var cZ, c0 int64
	_, _ = b8, cY
	ap = 0
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	if l3 == ap {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+124861, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b2 = m.G1
	Fn7353(m, b2+94403, 425, b2+2057)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27635
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, R+124861, b+32)
	a = m.M
	goto c
Q:
	H = s + 2
	goto b
R:
	H = s + 3
	goto b
S:
	H = l2 + ae
	goto b
f:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cg == aB {
		goto g
	}
	aC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[212])))
	ah = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ah, cj)
	a = m.M
	if A == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		g = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	g = A
v:
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[214])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aH == 0 {
		goto U
	}
	cp = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	c = cp
V:
	aI = 427
	if c != 0 {
		goto W
	}
	aJ = 0
	w = g
	D = aJ
	E = aI
	F = aJ
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if D == 0 {
		p = E
		q = F
		goto k
	}
	x = D
	y = E
	z = F
l:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		p = y
		q = z
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		p = y
		q = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = y
	q = z
k:
	if q == 0 {
		f = p
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		f = p
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
a:
	bP = m.G1
	Fn7353(m, bP+94403, f, bP+2057)
	a = m.M
	G = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		I = G
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		I = G
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		I = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto e
x:
	ay = 3
	az = l2 & ay
	if az == ay {
		ag = l2
		goto Y
	}
	ad = b + 64 + l2<<2
	ae = 0
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == 0 {
		goto S
	}
	af = ae + 1
	if az^af != 3 {
		ad = ad + 4
		ae = af
		goto Z
	}
	ag = l2 + af
Y:
	if uint32(l2) < 3 {
		goto f
	}
	r = b + 64 + ag<<2
	s = ag
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if cc == 0 {
		H = s
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cd != 0 {
		goto ab
	}
	H = s + 1
	goto b
N:
	ac = 0
	b9 = m.G1
	ca = Fn7404(m, l3, ar, b+80, ac, b+64, l2, J, b9+94621, ac)
	a = m.M
	if ca < ac {
		goto c
	}
	goto x
s:
	if l2 != 3 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto f
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	b4 = m.G1
	b5 = Fn7404(m, l3, ar, b+80, Y, b+64, l2, J, b4+94621, Y)
	a = m.M
	if b5 < Y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if ce == 0 {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cf == 0 {
		goto R
	}
	aA = s + 4
	if aA != 3 {
		r = r + 16
		s = aA
		goto aa
	}
	goto f
y:
	x = c
	y = 428
	z = k
	goto l
z:
	x = c
	y = 430
	z = l
	goto l
ai:
	if e == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	w = n
	D = u
	E = aI
	F = l
	goto j
g:
	cO = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[215])))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bp == 0 {
		goto aj
	}
	cQ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, t, bo)
	a = m.M
	d = cQ
ak:
	al = 433
	if d == 0 {
		f = al
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483645), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto p
	}
	am = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		bt = am
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
am:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if j == 0 {
		f = al
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G12
	if cU == cV {
		goto an
	}
	bz = b + 84
	v = 0
	C = j
	bA = -2147483648
ao:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bC = Fn7346(m, C, bz, bA)
	a = m.M
	if v == bB {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if bC == 0 {
		f = al
		goto a
	}
	G = bC
	goto X
T:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	ck = m.G22
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aE, cl)
	a = m.M
	if cm != 0 {
		goto ap
	}
	f = 427
	goto a
B:
	aF = Fn7355(m, ah)
	a = m.M
	if aF != 0 {
		g = aF
		goto v
	}
	f = 427
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	cq = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	c = cq
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	cr = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[215])))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aN == 0 {
		goto aq
	}
	ct = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, t, aM)
	a = m.M
	h = ct
ar:
	if h != 0 {
		goto as
	}
	x = c
	y = 428
	z = 0
	goto l
aq:
	cu = m.Env.PyObject_GetAttr(m, t, aM)
	a = m.M
	h = cu
	goto ar
as:
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[217])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto at
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	k = cx
au:
	aQ = 0
	if k != 0 {
		goto av
	}
	w = h
	D = c
	E = 428
	F = aQ
	goto j
at:
	cy = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	k = cy
	goto au
av:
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
	cz = m.G1
	L = m.Env.PyObject_Repr(m, k)
	a = m.M
	if L == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[218])))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cC = m.G27
	if cB == cC {
		i = L
		goto aw
	}
	aT = Fn7457(m, L, cA)
	a = m.M
	if aT == 0 {
		goto y
	}
	i = aT
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aW = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = Fn7446(m, b+100, 3, cF+119, aX<<25>>31+int32(uint32(aX)>>2)&7)
	a = m.M
	if l == 0 {
		w = i
		D = c
		E = 428
		F = aQ
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	a0 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[212])))
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[221])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ai, cH)
	a = m.M
	if B == 0 {
		goto ax
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		n = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
	n = B
G:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G12
	if cL == cM {
		goto ay
	}
	u = c
	e = 0
	a8 = b + 80 | 4
	a9 = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ba = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	o = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[223])))
	if o == 0 {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
aA:
	N = m.Env.PyObject_Vectorcall(m, u, a8, a9, o)
	a = m.M
	if e == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if N != 0 {
		goto aB
	}
	f = 427
	goto a
ax:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aC
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a2, cJ)
	a = m.M
	if cK == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a3 = Fn7355(m, ai)
	a = m.M
	if a3 == 0 {
		goto z
	}
	n = a3
	goto G
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	u = aj
	e = ak
	a8 = b + 80
	a9 = 2
	goto az
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
aj:
	cR = m.Env.PyObject_GetAttr(m, t, bo)
	a = m.M
	d = cR
	goto ak
an:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv + 1
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bz = b + 80
	v = ao
	C = an
	bA = 1
	goto ao
}
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, ca, W, X, av, Y, aw, cb, cc, cd, P, ce, cf, cg, Q int32
	var ax, ay, Z, az, aa, aA, e, aB, ab, aC, ch, i, o, q, R, ci int32
	var cj, ck, S, aD, aE, aF, cl, aG, cm, cn, co, aH, cp, cq, aI, aJ int32
	var aK, ac, cr, cs, j, ad, l, ct, aL, cu, aM, cv, cw, y, cx, cy int32
	var cz, B, aN, aO, aP, aQ, ae, aR, aS, aT, af, aU, aV, aW, cA, cB int32
	var ag, ah, aX, aY, aZ, a0, a1, ai, F, a2, a3, cC, cD, G, a4, a5 int32
	var a6, a7, aj, ak, a8, a9, ba, bb, cE, bc, bd, be, d, bf, cF, cG int32
	var al, am, bg, bh, bi, bj, C, H, bk, bl, c, bm, bn, bo, bp, cH int32
	var bq, cI, cJ, br, cK, cL, cM, bs, bt, bu, bv, cN, an, cO, I, bw int32
	var bx, cP, cQ, cR, by, p, cS, cT, ao, ap, bz, bA, bB, bC, bD, J int32
	var D, bE, n, bF, bG, bH, bI, cU, cV, cW, cX, bJ, bK, bL, bM, cY int32
	var cZ, bN, bO, bP, bQ, k, c0, bR, aq, c1, c2, bS, c3, c4, c5, c6 int32
	var bT, T, bU, bV, r, s, t, u, bW, bX, ar, as, at, au, f, g int32
	var h, bY, v, w, x, K, L, N, bZ, b0, E, z, A, b1, b2, b3 int32
	var b4, U, b5, b6, V, b7, b8, O int32
	var c7 int64
	_, _ = cg, ck
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ca = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto p
	}
	switch l2 + -1 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 38491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aF = m.G1
	Fn7487(m, aF+38460, 28, aF+1676)
	a = m.M
	O = 0
e:
	m.G0 = b + 80
	return O
f:
	if z == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		O = A
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		O = A
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		O = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = A
	goto e
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		E = K
		z = L
		A = N
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		E = K
		z = L
		A = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = K
	z = L
	A = N
	goto f
b:
	if i == 0 {
		E = v
		z = w
		A = x
		goto f
	}
	K = v
	L = w
	N = x
	goto k
a:
	bY = m.G1
	Fn7487(m, bY+38460, g, bY+1676)
	a = m.M
	v = f
	w = h
	x = 0
	goto b
Q:
	cl = m.G27
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aG {
		goto R
	}
	cm = m.G27
	*(*int32)(unsafe.Add(a, uint32(cm))) = aG + 1
R:
	cn = m.G27
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cn
	co = m.G31
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto S
	}
	cp = m.G31
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
S:
	cq = m.G31
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cq
	aI = m.Env.PyObject_IsSubclass(m, i, q)
	a = m.M
	if aI != -1 {
		goto T
	}
	r = q
	s = e
	t = 38
	u = 0
c:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		f = s
		g = t
		h = u
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		f = s
		g = t
		h = u
		goto a
	}
	ar = r
	as = s
	at = t
	au = u
s:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
	g = at
	h = au
	goto a
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
U:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		i = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ch
V:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto Q
	}
	f = e
	g = 38
	h = 0
	goto a
p:
	if l2 != 2 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cb = m.G1
	cc = Fn7579(m, l3, l1+l2<<2, b+64, b+56|4, l2+-1, W, cb+38491)
	a = m.M
	if cc < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 38491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, P+124861, b+32)
	a = m.M
	goto g
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aI == 0 {
		goto aa
	}
	ac = 39
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[227])))
	j = Fn7483(m, cs)
	a = m.M
	if j != 0 {
		goto ab
	}
	f = e
	g = ac
	h = 0
	goto a
aa:
	cE = m.G13
	if i != cE {
		d = e
		goto u
	}
	bc = m.Env.PySequence_List(m, e)
	a = m.M
	if bc != 0 {
		goto ac
	}
	f = e
	g = 51
	h = 0
	goto a
ab:
	ad = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == ad {
		B = ad
		goto v
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[228])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ad
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	y = cv
ae:
	if y == 0 {
		B = ad
		goto v
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[229])))
	cz = m.Env.PyDict_SetItem(m, l, cy, y)
	a = m.M
	if 0 <= cz {
		goto af
	}
	B = y
v:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if l == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ae = 0
	aR = 42
	if B == ae {
		f = e
		g = aR
		h = ae
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		f = e
		g = aR
		h = ae
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	af = 0
	aU = 42
	if aT == af {
		ar = B
		as = e
		at = aU
		au = af
		goto s
	}
	f = e
	g = aU
	h = af
	goto a
af:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G12
	if cA == cB {
		goto ag
	}
	a1 = b + 64 | 4
	ai = 0
	F = j
	a2 = -2147483645
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	a3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	G = Fn7484(m, F, a1, a2)
	a = m.M
	Fn7470(m, ai)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	aj = 0
	if G == aj {
		f = e
		g = ac
		h = aj
		goto a
	}
	ak = 0
	Fn7520(m, G, ak, ak, ak)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		f = e
		g = ac
		h = aj
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	ba = 0
	bb = 39
	if a9 != 0 {
		f = e
		g = bb
		h = ba
		goto a
	}
	ar = G
	as = e
	at = bb
	au = ba
	goto s
ad:
	cw = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	y = cw
	goto ae
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a1 = b + 64
	ai = ah
	F = ag
	a2 = 4
	goto ah
u:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bf + 1
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cG = m.G12
	if cF == cG {
		goto al
	}
	C = 0
	H = o
	bk = b + 68
	bl = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn7484(m, H, bk, bl)
	a = m.M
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
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if c != 0 {
		goto an
	}
	f = d
	g = 53
	h = 0
	goto a
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	d = bc
	goto u
al:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	C = am
	H = al
	bk = b + 64
	bl = 2
	goto am
an:
	cH = m.G14
	if i != cH {
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq < 1073741824 {
		bt = bq
		goto E
	}
F:
	K = d
	L = c
	N = c
	goto k
ar:
	bv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[225])))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[226])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cN, an, cO)
	a = m.M
	if I == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		p = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
	p = I
G:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = m.G12
	if cS == cT {
		goto at
	}
	bD = b + 68
	J = p
	D = 0
	bE = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	n = Fn7484(m, J, bD, bE)
	a = m.M
	if D == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if n != 0 {
		goto av
	}
	f = d
	g = 63
	h = c
	goto a
aw:
	bu = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bu == 0 {
		goto ax
	}
	K = d
	L = c
	N = bu
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
	goto F
aq:
	cI = m.G46
	cJ = m.Env.PyObject_IsSubclass(m, i, cI)
	a = m.M
	switch cJ + 1 {
	case 0:
		f = d
		g = 58
		h = c
		goto a
	case 1:
		goto ay
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br <= 1073741823 {
		goto az
	}
	v = d
	w = c
	x = c
	goto b
ay:
	cK = m.G13
	if i != cK {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G13
	if cL != cM {
		goto aw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bs {
		goto F
	}
	bt = bs
	goto E
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	v = d
	w = c
	x = c
	goto b
ax:
	f = d
	g = 62
	h = c
	goto a
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto I
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bx, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	f = d
	g = 63
	h = c
	goto a
I:
	by = Fn7494(m, an)
	a = m.M
	if by != 0 {
		p = by
		goto G
	}
	f = d
	g = 63
	h = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
at:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bD = b + 64
	J = ao
	D = ap
	bE = 2
	goto au
av:
	cU = m.G18
	if n == cU {
		goto K
	}
	cV = m.G17
	if n == cV {
		goto K
	}
	cW = m.G5
	if n != cW {
		goto aD
	}
K:
	cX = m.G18
	bK = base.B2i32(n == cX)
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if bK == 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = m.G13
	if cY != cZ {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		k = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	k = c
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bR == 0 {
		goto aH
	}
	aq = 64
	c1 = m.G1
	c2 = m.Env.Py_EnterRecursiveCall(m, c1+12782)
	a = m.M
	if c2 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		T = bS
		goto N
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	c4 = m.G1
	c5 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+51519)
	a = m.M
	r = k
	s = d
	t = aq
	u = c
	goto c
aD:
	bJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aE
	}
	r = n
	s = d
	t = 63
	u = c
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = Fn7484(m, i, b+68, -2147483647)
	a = m.M
	if bQ == bP {
		goto aI
	}
	v = d
	w = c
	x = bQ
	goto b
aG:
	bO = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bO != 0 {
		k = bO
		goto M
	}
	f = d
	g = 64
	h = c
	goto a
aI:
	f = d
	g = 67
	h = c
	goto a
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU <= 1073741823 {
		goto aJ
	}
	v = d
	w = c
	x = T
	goto b
aH:
	bT = m.Env.PyObject_Call(m, i, k, int32(0))
	a = m.M
	if bT != 0 {
		T = bT
		goto N
	}
	r = k
	s = d
	t = 64
	u = c
	goto c
aJ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		v = d
		w = c
		x = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = d
	w = c
	x = T
	goto b
}
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cn, b, aE, ak, al, aF, am, aG, an, aH, co, cp, aI, cq, aJ int32
	var cr, aK, N, cs, ao, ct, O, aL, ap, aq, aM, ar, aN, cu, aO, cv int32
	var aP, B, cw, aQ, aR, cx, cy, cz, c, h, o, j, aS, aT, C, cA int32
	var cB, e, aU, aV, as, aW, P, cC, D, cD, cE, at, cF, cG, cH, cI int32
	var aX, k, cJ, cK, cL, cM, cN, au, aY, aZ, a0, a1, cO, cP, E, cQ int32
	var cR, av, cS, cT, cU, a2, l, cV, cW, cX, cY, cZ, aw, a3, a4, a5 int32
	var c0, F, a6, a7, y, a8, c1, a9, ba, bb, G, bc, bd, be, d, bf int32
	var c2, c3, bg, bh, bi, Q, c4, bj, f, ax, R, i, n, c5, c6, bk int32
	var c7, ay, bl, az, bm, aA, bn, aB, bo, bp, c8, c9, da, bq, br, bs int32
	var bt, g, S, bu, bv, bw, bx, by, bz, bA, db, dc, dd, de, p, aC int32
	var bB, df, r, bC, dg, dh, z, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, di, bN, bO, H, I, J, K, bP, bQ, bR, bS, bT, bU, s, T int32
	var U, A, t, V, u, bV, bW, bX, bY, bZ, b0, b1, b2, W, X, Y int32
	var b3, dj, Z, aa, ab, aD, b4, v, w, x, b5, b6, b7, b8, q, ac int32
	var b9, ca, ad, cb, cc, ae, cd, ce, cf, af, dk, dl, dm, ag, cg, ch int32
	var ah, ci, cj, ai, ck, cl, cm, L int32
	var dn, do int64
	_, _, _ = cw, cz, dm
	aj = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == aj {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto k
	}
	if ak == 0 {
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
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7268
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	cw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aQ = B + 6745
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto ad
	}
	aR = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, B+124861, b)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	cm = m.G1
	Fn8765(m, cm+7228, 593, cm+3787)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 7268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27635
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+124861, b+32)
	a = m.M
	goto k
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto af
	}
	aS = m.G1
	Fn8765(m, aS+7228, 599, aS+3787)
	a = m.M
	q = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		L = q
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		L = q
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
z:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto E
	case 1:
		goto ag
	default:
		goto aa
	}
A:
	co = m.G1
	cp = Fn8903(m, l3, l1+l2<<2, b+64, b+80, l2, ak, co+7268)
	a = m.M
	if cp < 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		N = aI
		goto ah
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
ai:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	N = aK
ah:
	if 1 < uint32(l2) {
		c = N
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cs == 0 {
		cf = l2
		goto D
	}
	ao = l2 + 1
	if ao == 2 {
		c = N
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+80+ao<<2)))
	if ct == 0 {
		cf = ao
		goto D
	}
	c = N
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto B
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto C
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	if ap != 0 {
		c = ap
		goto a
	}
	cu = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aO {
		goto ao
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aO + 1
ao:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	c = aP
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ap = O
	goto E
ab:
	aQ = B + 7219
	goto ac
ad:
	aR = 2
	goto ae
af:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
aq:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), C)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if e != 0 {
		goto ar
	}
	W = C
	X = 0
	Y = 600
p:
	b3 = m.G1
	Fn8765(m, b3+7228, Y, b3+3787)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = W
	aa = 0
	ab = X
	aD = dj
as:
	if 1073741823 < aD {
		v = Z
		w = aa
		x = ab
		goto q
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		v = Z
		w = aa
		x = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = Z
	w = aa
	x = ab
q:
	if x == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if v == 0 {
		q = w
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		q = w
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto f
ar:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		P = as
		goto at
	}
	aW = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	P = aW
at:
	cC = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[235])))
	cD = m.G5
	if D != cD {
		goto au
	}
	cE = m.G5
	if c != cE {
		goto g
	}
	G = P
s:
	if G <= 1073741823 {
		goto av
	}
	d = e
b:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G14
	if bf == c2 {
		goto aw
	}
	c3 = m.G13
	if bf != c3 {
		goto ax
	}
aw:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		f = d
		ax = bg
		R = bg
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	bi = 0
	f = d
	ax = bi
	R = bi
G:
	i = 0
	n = ax
t:
	if R != 0 {
		goto ay
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto az
	}
	if bk <= n {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c7+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bl < 1073741824 {
		aA = ay
		bn = bl
		goto H
	}
	aB = ay
I:
	g = aB
	S = n + 1
aA:
	if i == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bw + 1
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if bz == 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto J
	}
	db = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	p = db
K:
	aC = 604
	bB = 0
	if p != 0 {
		goto aC
	}
	s = 0
	T = g
	U = d
	A = f
	t = o
	V = aC
	u = bB
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if u == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	W = T
	X = U
	Y = V
	goto p
M:
	bU = 0
	s = bU
	T = bP
	U = bQ
	A = bR
	t = bU
	V = bS
	u = bT
	goto v
c:
	bP = H
	bQ = I
	bR = J
	bS = K
	bT = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	d = be
	goto b
O:
	H = 0
	I = e
	J = c
	K = bb
	goto c
P:
	if a1 != 0 {
		goto aD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	G = cO
	goto s
g:
	aX = 601
	k = m.Env.PyObject_RichCompare(m, c, D, int32(3))
	a = m.M
	if k == 0 {
		bb = aX
		goto O
	}
	cJ = m.G18
	if k == cJ {
		goto Q
	}
	cK = m.G17
	if k == cK {
		goto Q
	}
	cL = m.G5
	if k != cL {
		goto aE
	}
Q:
	cM = m.G18
	au = base.B2i32(k == cM)
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto R
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	a0 = 0
	if au < a0 {
		H = a0
		I = e
		J = c
		K = aX
		goto c
	}
	a1 = au
	goto P
au:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G10
	if at == cF {
		goto g
	}
	cG = m.G26
	if at != cG {
		goto aG
	}
	if c == D {
		G = P
		goto s
	}
	goto g
aG:
	cH = m.G27
	if at != cH {
		goto g
	}
	if c == D {
		G = P
		goto s
	}
	cI = m.Env.PyUnicode_Equal(m, c, D)
	a = m.M
	a1 = base.B2i32(cI == 0)
	goto P
aE:
	cN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	au = cN
	goto aF
aD:
	cP = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[236])))
	cQ = m.G5
	if E != cQ {
		goto aH
	}
	cR = m.G5
	if c != cR {
		goto i
	}
	F = 0
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto S
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if F != 0 {
		goto aI
	}
	d = e
	goto b
aJ:
	c0 = m.Env.PyUnicode_Equal(m, c, E)
	a = m.M
	F = base.B2i32(c0 == 0)
	goto j
i:
	a2 = 601
	l = m.Env.PyObject_RichCompare(m, c, E, int32(3))
	a = m.M
	if l == 0 {
		bb = a2
		goto O
	}
	cV = m.G18
	if l == cV {
		goto T
	}
	cW = m.G17
	if l == cW {
		goto T
	}
	cX = m.G5
	if l != cX {
		goto aK
	}
T:
	cY = m.G18
	aw = base.B2i32(l == cY)
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto U
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	a5 = 0
	if aw < a5 {
		H = a5
		I = e
		J = c
		K = a2
		goto c
	}
	F = aw
	goto j
aH:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G10
	if av == cS {
		goto i
	}
	cT = m.G26
	if av != cT {
		goto aM
	}
	if c != E {
		goto i
	}
	F = 0
	goto j
aM:
	cU = m.G27
	if av != cU {
		goto i
	}
	if c != E {
		goto aJ
	}
	F = 0
	goto j
aK:
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aw = cZ
	goto aL
aI:
	y = m.Env.PySequence_List(m, e)
	a = m.M
	if y == 0 {
		W = C
		X = e
		Y = 602
		goto p
	}
	a8 = 0
	c1 = m.Env.PyList_Sort(m, y)
	a = m.M
	if !(a8 <= c1) {
		H = a8
		I = e
		J = y
		K = 602
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		d = y
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bd = e
		be = y
		goto N
	}
	d = y
	goto b
av:
	bc = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		d = e
		goto b
	}
	bd = c
	be = e
	goto N
ax:
	Q = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if Q == 0 {
		W = C
		X = d
		Y = 603
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	if bj != 0 {
		f = Q
		ax = -1
		R = bj
		goto G
	}
	H = 0
	I = d
	J = Q
	K = 603
	goto c
h:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto V
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aN
	}
	v = i
	w = j
	x = d
	goto q
ay:
	bo = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bo != 0 {
		g = bo
		S = n
		goto aA
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto h
	}
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn8789(m, bp, c9)
	a = m.M
	if da != 0 {
		goto aO
	}
	bP = i
	bQ = d
	bR = f
	bS = 603
	bT = 0
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn + 1
	aB = aA
	goto I
az:
	if bk <= n {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16+n<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bm {
		aB = az
		goto I
	}
	aA = az
	bn = bm
	goto H
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aN:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	Z = i
	aa = j
	ab = d
	aD = bt
	goto as
J:
	if by == 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if dc != 0 {
		dd = Fn8769(m, h, g)
		a = m.M
		p = dd
		goto K
	}
aP:
	de = Fn8770(m, h, g)
	a = m.M
	p = de
	goto K
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	df = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[237])))
	if r == 0 {
		bK = p
		bL = o
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + 1
aR:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[238])))
	z = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), r)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto Y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if z != 0 {
		goto aS
	}
	bJ = 0
	bK = bJ
	bL = bJ
aQ:
	s = bK
	T = g
	U = d
	A = f
	t = bL
	V = aC
	u = bB
	goto v
aS:
	bM = 0
	di = m.Env.PyDict_SetItem(m, j, g, z)
	a = m.M
	if !(bM <= di) {
		s = bM
		T = g
		U = d
		A = f
		t = 0
		V = aC
		u = z
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		i = g
		n = S
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		i = g
		n = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = g
	n = S
	goto t
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cy, b, T, U, az, cz, cA, o, cB, aA, cC, aB, V, aC, cD int32
	var aD, cE, aE, W, aF, cF, aG, cG, aH, X, aI, cH, aJ, cI, aK, Y int32
	var aL, cJ, aM, cK, aN, cL, e, cM, aO, cN, aP, cO, aQ, cP, aR, cQ int32
	var p, H, cR, cS, cT, aS, aT, I, aU, aV, J, aW, aX, K, aY, aZ int32
	var L, a0, a1, a2, Z, N, aa, ab, ac, a3, cU, ad, cV, u, a4, a5 int32
	var cW, cX, cY, a6, c, a7, cZ, ae, c0, v, a8, a9, c1, c2, c3, ba int32
	var f, c4, bb, c5, af, c6, w, bc, bd, c7, c8, c9, be, g, da, db int32
	var ag, ah, bf, bg, bh, bi, x, bj, q, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, j, bt, dc, ai, dd, y, bu, bv, de, df, dg, bw, h, dh int32
	var bx, di, by, dj, dk, i, aj, ak, bz, bA, dl, dm, al, am, bB, bC int32
	var bD, bE, r, k, bF, bG, dn, l, bH, an, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, d, bQ, bR, bS, bT, do, dp, dq, dr, s, ao, bU, bV, bW int32
	var bX, ap, aq, ar, as, at, bY, bZ, b0, au, av, aw, ax, b1, b2, b3 int32
	var b4, b5, b6, b7, z, A, B, C, D, E, F, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, t, cm, n, O, cn, co, P int32
	var cp, cq, Q, cr, cs, R, ct, cu, S, cv, cw, G int32
	var cx, ds, dt, du int64
	_ = cT
	ay = 0
	cy = m.G0
	b = cy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	T = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	if l3 == ay {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U <= -1 {
		goto a
	}
	if U == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	az = 0
	cz = m.G1
	cA = Fn9762(m, l3, l1+l2<<2, b+32, b+64, az, U, cz+60396)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cA < az {
		goto U
	}
	if o != 0 {
		V = o
		goto V
	}
	cB = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aA {
		goto W
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA + 1
W:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	V = aB
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC != 0 {
		W = aC
		goto X
	}
	cD = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aD {
		goto Y
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aD + 1
Y:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	W = aE
X:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF != 0 {
		X = aF
		goto Z
	}
	cF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aG {
		goto aa
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG + 1
aa:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	X = aH
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI != 0 {
		Y = aI
		goto ab
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto ac
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
ac:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	Y = aK
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aL != 0 {
		Z = aL
		N = V
		aa = W
		ab = X
		ac = Y
		goto x
	}
	cJ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aM {
		goto ad
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aM + 1
ad:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Z = aN
	N = V
	aa = W
	ab = X
	ac = Y
x:
	a3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[242])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[243])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ad, cV)
	a = m.M
	if u == 0 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	c = u
y:
	a7 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[242])))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[244])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ae, c0)
	a = m.M
	if v == 0 {
		goto af
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		f = v
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
	f = v
z:
	c4 = m.G5
	if N == c4 {
		goto ag
	}
	bb = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[242])))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[245])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, c5, af, c6)
	a = m.M
	if w == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		g = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bc + 1
	g = w
A:
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	db = m.G12
	if da == db {
		goto ai
	}
	x = g
	bj = -2147483647
	q = 0
	bk = b + 36
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bl = Fn9643(m, x, bk, bj)
	a = m.M
	if q == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bl == 0 {
		goto e
	}
	j = bl
C:
	bt = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[242])))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[246])))
	dd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ai, dd)
	a = m.M
	if y == 0 {
		goto ak
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		h = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bu + 1
	h = y
D:
	dh = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[247])))
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if by == 0 {
		goto al
	}
	dj = m.T0[by].(func(*base.Module, int32, int32) int32)(m, h, bx)
	a = m.M
	i = dj
am:
	aj = 2308
	if i != 0 {
		goto an
	}
	ak = 0
	z = ak
	A = h
	B = ak
	C = aj
	D = f
	E = ak
	F = j
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if F == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if B == 0 {
		t = C
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		t = C
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		t = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = C
b:
	cm = m.G1
	Fn9657(m, cm+60381, t, cm+2429)
	a = m.M
	n = 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		G = n
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		G = n
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		G = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = n
c:
	m.G0 = b + 96
	return G
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	a2 = m.G1
	Fn9657(m, a2+60381, 2285, a2+2429)
	a = m.M
	G = 0
	goto c
U:
	if o == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 60396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, H+124861, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	cL = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	if e < 1073741824 {
		goto ap
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
aq:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
ar:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
as:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
F:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	Z = p
	N = p
	aa = p
	ab = p
	ac = p
	goto x
at:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = e + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if 1073741819 < e {
		goto F
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e + 5
	goto F
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	if e != 1073741821 {
		goto at
	}
	goto as
av:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if e < 1073741822 {
		goto au
	}
	goto ar
ap:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if e != 1073741823 {
		goto av
	}
	goto aq
ae:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto G
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY != 0 {
		goto aw
	}
	t = 2305
	goto b
G:
	a6 = Fn9660(m, ad)
	a = m.M
	if a6 != 0 {
		c = a6
		goto y
	}
	t = 2305
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
H:
	z = b2
	A = 0
	B = b3
	C = b4
	D = b5
	E = b6
	F = b7
	goto ao
t:
	b1 = 0
	b2 = au
	b3 = b1
	b4 = av
	b5 = aw
	b6 = b1
	b7 = ax
	goto H
I:
	b0 = 0
	au = b0
	av = bY
	aw = bZ
	ax = b0
	goto t
J:
	bY = 2306
	bZ = 0
	goto I
af:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto ax
	}
	c1 = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a9, c2)
	a = m.M
	if c3 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	ba = Fn9660(m, ae)
	a = m.M
	if ba == 0 {
		goto J
	}
	f = ba
	goto z
e:
	bY = 2307
	bZ = f
	goto I
ag:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		j = bq
		goto C
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	j = bs
	goto C
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ay
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bd, c8)
	a = m.M
	if c9 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	be = Fn9660(m, af)
	a = m.M
	if be == 0 {
		goto e
	}
	g = be
	goto A
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	x = ag
	bj = 2
	q = ah
	bk = b + 32
	goto aj
L:
	au = 0
	av = 2308
	aw = f
	ax = j
	goto t
ak:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aB
	}
	de = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bv, df)
	a = m.M
	if dg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bw = Fn9660(m, ai)
	a = m.M
	if bw == 0 {
		goto L
	}
	h = bw
	goto D
al:
	dk = m.Env.PyObject_GetAttr(m, h, bx)
	a = m.M
	i = dk
	goto am
an:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G12
	if dl == dm {
		goto aC
	}
	r = i
	k = 0
	bF = b + 32 | 4
	bG = -2147483648
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	dn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[248])))
	if l == 0 {
		ap = r
		aq = aj
		ar = f
		as = k
		at = j
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
aE:
	an = m.Env.PyObject_Vectorcall(m, r, bF, bG, l)
	a = m.M
	if k == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if an != 0 {
		goto aF
	}
	bO = 0
	ap = bO
	aq = aj
	ar = f
	as = bO
	at = j
N:
	b2 = 0
	b3 = ap
	b4 = aq
	b5 = ar
	b6 = as
	b7 = at
	goto H
aC:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	r = al
	k = am
	bF = b + 32
	bG = 1
	goto aD
aF:
	bP = 2305
	d = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if d == 0 {
		au = an
		av = bP
		aw = f
		ax = j
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	if bS == 0 {
		goto R
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto R
	}
	do = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	s = do
S:
	if s != 0 {
		goto aI
	}
	ao = 0
	ap = d
	aq = bP
	ar = ao
	as = ao
	at = ao
	goto N
R:
	if bR == 0 {
		goto aJ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if dp != 0 {
		dq = Fn9665(m, c, d)
		a = m.M
		s = dq
		goto S
	}
aJ:
	dr = Fn9666(m, c, d)
	a = m.M
	s = dr
	goto S
aI:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		n = s
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		n = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = s
	goto k
}
func Fn11754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cn, b, ah, I, aM, ai, aN, aj, aO, ak, aP, al, aQ, am, aR int32
	var an, co, cp, ao, aS, ap, aT, aq, aU, ar, aV, as, aW, J, cq, cr int32
	var cs, at, ct, cu, aX, au, aY, av, cv, aZ, a0, aw, u, v, cw, cx int32
	var cy, cz, a1, cA, K, a2, a3, w, cB, ax, r, cC, a4, ay, a5, az int32
	var a6, cD, e, f, g, h, cE, cF, cG, a7, a8, a9, ba, bb, bc, x int32
	var bd, be, bf, aA, aB, cH, c, bg, cI, cJ, i, cK, bh, cL, bi, cM int32
	var cN, d, bj, bk, cO, cP, y, z, bl, bm, aC, aD, bn, bo, L, s int32
	var A, N, bp, B, bq, br, cQ, cR, C, D, bs, bt, aE, aF, bu, bv int32
	var O, t, P, E, aG, bw, bx, by, bz, bA, Q, bB, aH, bC, bD, aI int32
	var bE, bF, aJ, bG, bH, bI, cS, bJ, cT, cU, bK, bL, j, k, l, R int32
	var S, bM, bN, F, n, o, p, T, bO, bP, U, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, aK, V, bZ, b0, q, W, b1, b2, X, b3, b4, Y int32
	var b5, b6, Z, b7, b8, aa, b9, ca, G, ab, cV, cW, cX, ac, cb, cc int32
	var ad, cd, ce, ae, cf, cg, af, ch, ci, ag, cj, ck, cl, H int32
	var cm, cY, cZ, c0 int64
	_, _ = cs, cX
	aL = 0
	cn = m.G0
	b = cn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	ah = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == aL {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto A
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 65756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27635
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+124861, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cl = m.G1
	Fn11546(m, cl+65726, 955, cl+2541)
	a = m.M
	H = 0
e:
	m.G0 = b + 128
	return H
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 65756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 27635
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ab+124861, b+32)
	a = m.M
	goto c
R:
	G = v + 2
	goto a
S:
	G = v + 3
	goto a
f:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = b + 68
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ax = cB
T:
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	if r == 0 {
		goto U
	}
	cC = m.G5
	if r != cC {
		goto V
	}
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a4 != 0 {
		ax = a4
		goto T
	}
	ay = 0
	e = ay
	f = ay
	g = ay
W:
	h = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if h != 0 {
		goto X
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn11700(m, w, cF)
	a = m.M
	if cG != 0 {
		goto Y
	}
	Fn11701(m, w, e, f, g)
	a = m.M
	bd = 965
	be = 0
Z:
	bf = 0
	F = bd
	n = be
	o = bf
	p = bf
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bY = m.G1
	Fn11546(m, bY+65726, F, bY+2541)
	a = m.M
	aK = 0
	if h == aK {
		q = aK
		goto h
	}
	V = aK
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		q = V
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		q = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		H = q
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		H = q
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca
	if ca != 0 {
		H = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = q
	goto e
F:
	aX = (1 - l2) & 3
	if aX == 0 {
		aw = l2
		goto ab
	}
	au = b + 96 + l2<<2
	aY = aX
	av = l2
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if cv == 0 {
		G = av
		goto a
	}
	aZ = av + 1
	a0 = aY + -1
	if a0 != 0 {
		au = au + 4
		aY = a0
		av = aZ
		goto ac
	}
	aw = aZ
ab:
	if uint32(l2+-2) < 3 {
		goto f
	}
	u = b + 96 + aw<<2
	v = aw
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if cw == 0 {
		G = v
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cx != 0 {
		goto ae
	}
	G = v + 1
	goto a
O:
	at = 0
	ct = m.G1
	cu = Fn11665(m, l3, aM, b+64, at, b+96, l2, I, ct+65756, at)
	a = m.M
	if cu < at {
		goto c
	}
	goto F
A:
	if l2 != 5 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = 0
	co = m.G1
	cp = Fn11665(m, l3, aM, b+64, an, b+96, l2, I, co+65756, an)
	a = m.M
	if cp < an {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto F
C:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	goto C
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto D
P:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	goto E
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cy == 0 {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cz == 0 {
		goto S
	}
	a1 = v + 4
	if a1 != 5 {
		u = u + 16
		v = a1
		goto ad
	}
	goto f
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
ap:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aq:
	cD = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	e = az
	f = r
	g = cD
	goto W
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11701(m, w, e, f, g)
	a = m.M
	S = 967
	if R == 0 {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = S
	n = j
	o = k
	p = l
	goto g
G:
	j = bK
	k = bL
	l = 0
	goto b
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	cS = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bJ {
		goto at
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bJ + 1
at:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cU
	V = x
	goto aa
Y:
	aA = m.G1
	Fn11546(m, aA+65726, 965, aA+2541)
	a = m.M
	Fn11693(m, w, b+124, b+120, b+116)
	a = m.M
	aB = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[252])))
	c = Fn11532(m, cH)
	a = m.M
	if c != 0 {
		goto au
	}
	bg = 0
	j = bg
	k = bg
	l = aB
	goto b
X:
	if e == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x != 0 {
		goto ar
	}
	bd = 968
	be = 0
	goto Z
au:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[253])))
	i = Fn11532(m, cJ)
	a = m.M
	if i == 0 {
		j = 0
		k = c
		l = aB
		goto b
	}
	cK = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[254])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bi == 0 {
		goto av
	}
	cM = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	d = cM
aw:
	if d == 0 {
		j = i
		k = c
		l = aB
		goto b
	}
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
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G12
	if cO == cP {
		goto ax
	}
	L = a3
	s = d
	A = 0
	N = -2147483648
y:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	B = Fn11533(m, s, L, N, bp)
	a = m.M
	Fn11515(m, A)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if B != 0 {
		goto ay
	}
	bK = 0
	bL = c
	goto G
av:
	cN = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	d = cN
	goto aw
ax:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
aA:
	aC = 1
	aD = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		L = aD
		s = y
		A = z
		N = aC
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		L = aD
		s = y
		A = z
		N = aC
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = aD
	s = y
	A = z
	N = aC
	goto y
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G12
	if cQ == cR {
		goto aB
	}
	O = a3
	t = c
	P = -2147483646
	E = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aG = Fn11533(m, t, O, P, 0)
	a = m.M
	Fn11515(m, E)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bA = 0
	if aG != 0 {
		goto aC
	}
	bK = bA
	bL = 0
	goto G
aB:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bt + 1
aE:
	aE = 3
	aF = b + 64
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		O = aF
		t = C
		P = aE
		E = D
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		O = aF
		t = C
		P = aE
		E = D
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = aF
	t = C
	P = aE
	E = D
	goto z
aC:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		j = bA
		k = 0
		l = aG
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	Fn11701(m, w, e, f, g)
	a = m.M
	q = Q
	goto h
}
