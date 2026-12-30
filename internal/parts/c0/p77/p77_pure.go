//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p76"
	"unsafe"
)

func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cf, b, ah, L, N, ai, O, aj, P, ak, Q, cg, ch, al, ci int32
	var am, cj, an, R, ao, ck, ap, cl, aq, S, cm, C, cn, co, cp, D int32
	var ar, as, E, at, au, F, av, T, U, V, aw, cq, ax, cr, ay, W int32
	var cs, az, ct, aA, h, j, k, aB, aC, aD, cu, cv, i, aE, aF, cw int32
	var aG, aH, aI, s, cx, aJ, aK, aL, cy, cz, cA, G, aM, aN, H, aO int32
	var aP, aQ, aR, aS, cB, cC, aT, aU, aV, aW, c, cD, cE, cF, aX, cG int32
	var aY, aZ, cH, cI, cJ, cK, a0, a1, cL, a2, cM, X, cN, w, a3, a4 int32
	var cO, cP, cQ, cR, cS, a5, cT, Y, a6, cU, cV, p, cW, cX, Z, aa int32
	var a7, a8, a9, ba, t, x, bb, bc, bd, be, bf, bg, bh, bi, cY, cZ int32
	var bj, c0, bk, c1, d, c2, ab, bl, c3, c4, c5, c6, c7, bm, ac, c8 int32
	var c9, ad, bn, bo, da, ae, db, y, bp, bq, dc, dd, de, br, u, bs int32
	var df, dg, bt, bu, bv, bw, bx, by, dh, di, dj, dk, dl, bz, bA, bB int32
	var bC, af, dm, bD, bE, bF, dn, do, bG, bH, bI, bJ, dp, dq, bK, bL int32
	var bM, bN, bO, dr, ag, ds, z, bP, bQ, dt, du, dv, bR, v, bS, dw int32
	var dx, bT, bU, bV, bW, bX, bY, bZ, b0, b1, e, f, g, b2, l, n int32
	var o, b3, b4, b5, b6, r, q, b7, b8, I, b9, ca, J, cb, cc, K int32
	var cd, ce, A int32
	var dy, dz int64
	var dA, dB float64
	_, _, _ = cp, cx, cA
	B = 0
	cf = m.G0
	b = cf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	if l3 == B {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 25278
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aJ = s + 6331
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto X
	}
	aK = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto Z
	}
	aL = s + 30434
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, s+123345, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	aQ = m.G1
	Fn388(m, aQ+25259, 790, aQ+2422)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		A = q
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		A = q
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		A = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = q
	goto e
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if n == 0 {
		r = l
		q = o
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		r = l
		q = o
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		r = l
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = l
	q = o
	goto c
a:
	b2 = m.G1
	Fn388(m, b2+25259, e, b2+2422)
	a = m.M
	l = f
	n = g
	o = 0
	goto b
l:
	cD = m.G5
	cE = m.G30
	cF = m.G31
	aX = base.B2i32(i == cF) | (base.B2i32(i == cE) | base.B2i32(i == cD))
	if aX != 1 {
		goto ab
	}
	cG = m.G31
	aZ = base.B2i32(i == cG)
ac:
	if aZ != 0 {
		goto ad
	}
	cH = m.G31
	if c == cH {
		goto u
	}
	cI = m.G30
	if c == cI {
		goto u
	}
	cJ = m.G5
	if c != cJ {
		goto ae
	}
u:
	cK = m.G31
	a1 = base.B2i32(c == cK)
af:
	if a1 == 0 {
		goto ag
	}
ad:
	cL = m.G5
	if j != cL {
		d = j
		goto v
	}
	a2 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[8])))
	cN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cM, X, cN)
	a = m.M
	if w == 0 {
		goto ah
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		p = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
	p = w
w:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G43
	if cW == cX {
		goto ai
	}
	t = 0
	x = p
	bb = b + 84
	bc = -2147483648
aj:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	be = Fn399(m, x, bb, bc)
	a = m.M
	if t == bd {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cY = m.G5
	if be != 0 {
		goto ak
	}
	e = 808
	f = cY
	g = c
	goto a
al:
	aW = m.G1
	Fn388(m, aW+25259, 800, aW+2422)
	a = m.M
	r = j
	q = 0
	goto c
am:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
an:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aT = m.Env.PyObject_VectorcallMethod(m, cC, b+80, int32(-2147483647), aS)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aT != 0 {
		c = aT
		goto l
	}
	e = 804
	f = j
	g = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
ap:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	i = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if i == 0 {
		goto al
	}
	cw = m.G5
	if h != cw {
		goto am
	}
	aG = m.G30
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		c = aG
		goto l
	}
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	c = aI
	goto l
o:
	switch l2 + -1 {
	case 0:
		T = 0
		U = B
		goto A
	case 1:
		au = B
		goto B
	case 2:
		goto aq
	default:
		goto U
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
p:
	Q = 0
	cg = m.G1
	ch = Fn524(m, l3, l1+l2<<2, b+80, Q, b+64, l2, L, cg+25278, Q)
	a = m.M
	if ch < Q {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al != 0 {
		R = al
		goto ar
	}
	ci = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < am {
		goto as
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = am + 1
as:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	R = an
ar:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		S = ao
		goto at
	}
	ck = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ap {
		goto au
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ap + 1
au:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	S = aq
at:
	if l2 != 0 {
		h = R
		j = S
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cm != 0 {
		h = R
		j = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 25278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 123923
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, C+123345, b+32)
	a = m.M
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto q
T:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto r
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	if T != 0 {
		W = T
		goto az
	}
	cq = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ax {
		goto aA
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = ax + 1
aA:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	W = ay
az:
	if U != 0 {
		h = W
		j = U
		goto f
	}
	cs = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < az {
		goto aB
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = az + 1
aB:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	h = W
	j = aA
	goto f
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	T = F
	U = au
	goto A
aq:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	au = E
	goto B
V:
	aJ = s + 7301
	goto W
X:
	aK = 1
	goto Y
Z:
	aL = s + 123923
	goto aa
ab:
	aY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aY {
		aZ = aY
		goto ac
	}
	e = 806
	f = j
	g = c
	goto a
v:
	c2 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[3])))
	if i == ab {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c3 = m.G36
	if bl != c3 {
		goto aE
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c4&-6 != 8 {
		ad = ab
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = base.B2i32(c5 == 2)
D:
	if ac != 0 {
		goto C
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[3])))
	ad = c9
aF:
	if c != ad {
		goto aG
	}
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aI:
	bO = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	ds = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dr, ag, ds)
	a = m.M
	if z == 0 {
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		v = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bP + 1
	v = z
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	bS = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bT = m.Env.PyObject_VectorcallMethod(m, dx, b+80, int32(-2147483644), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto F
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	if bT != 0 {
		l = d
		n = c
		o = bT
		goto b
	}
	e = 814
	f = d
	g = c
	goto a
ag:
	cT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		l = j
		n = c
		o = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[9])))
	l = j
	n = c
	o = cV
	goto b
ae:
	a0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto af
	}
	e = 806
	f = j
	g = c
	goto a
ah:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto H
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.G5
	cR = m.Env.PyErr_GivenExceptionMatches(m, a4, cP)
	a = m.M
	if cR != 0 {
		goto aK
	}
	e = 808
	f = cQ
	g = c
	goto a
H:
	cS = m.G5
	a5 = Fn410(m, X)
	a = m.M
	if a5 != 0 {
		p = a5
		goto w
	}
	e = 808
	f = cS
	g = c
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
aM:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	t = aa
	x = Z
	bb = b + 80
	bc = 1
	goto aj
ak:
	cZ = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bj {
		goto J
	}
	c0 = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = bk
	if bk != 0 {
		goto J
	}
	c1 = m.G5
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
J:
	d = be
	goto v
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = b1
	f = d
	g = c
	goto a
L:
	if aX == 0 {
		goto aN
	}
	dm = m.G31
	bE = base.B2i32(i == dm)
aO:
	if bE == 0 {
		goto aP
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bF + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bG = m.Env.PyObject_VectorcallMethod(m, do, b+80, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if bG != 0 {
		l = d
		n = c
		o = bG
		goto b
	}
	e = 817
	f = d
	g = c
	goto a
n:
	if af != 0 {
		goto aH
	}
	goto L
N:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA <= 1073741823 {
		goto aR
	}
	e = 811
	f = d
	g = c
	goto a
aG:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = m.G36
	if by != dh {
		goto aS
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if di&-6 != 8 {
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = base.B2i32(dj == 2)
	goto n
C:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
aT:
	bo = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	db = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, da, ae, db)
	a = m.M
	if y == 0 {
		goto aU
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		u = y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bp + 1
	u = y
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	bs = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bt = m.Env.PyObject_VectorcallMethod(m, dg, b+80, int32(-2147483644), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if bt != 0 {
		l = d
		n = c
		o = bt
		goto b
	}
	e = 811
	f = d
	g = c
	goto a
aE:
	c6 = m.G35
	if bl == c6 {
		dA = *(*float64)(unsafe.Add(a, uint32(i)+8))
		ac = base.F64_eq(dA, float64(2))
		goto D
	}
	c7 = m.Env.PyObject_RichCompare(m, i, ab, int32(2))
	a = m.M
	bm = Fn423(m, c7)
	a = m.M
	if 0 <= bm {
		ac = bm
		goto D
	}
	e = 810
	f = d
	g = c
	goto a
aU:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aV
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bq, dd)
	a = m.M
	if de == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	br = Fn410(m, ae)
	a = m.M
	if br == 0 {
		goto N
	}
	u = br
	goto O
aS:
	dk = m.G35
	if by == dk {
		dB = *(*float64)(unsafe.Add(a, uint32(c)+8))
		af = base.F64_eq(dB, float64(2))
		goto n
	}
	dl = m.Env.PyObject_RichCompare(m, c, ad, int32(2))
	a = m.M
	bz = Fn423(m, dl)
	a = m.M
	if 0 <= bz {
		af = bz
		goto n
	}
	e = 813
	f = d
	g = c
	goto a
aR:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	bC = 811
	if bB != 0 {
		e = bC
		f = d
		g = c
		goto a
	}
	b1 = bC
	goto K
aN:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aO
	}
	e = 816
	f = d
	g = c
	goto a
aP:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bK = m.Env.PyObject_VectorcallMethod(m, dq, b+80, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if bK != 0 {
		l = d
		n = c
		o = bK
		goto b
	}
	e = 819
	f = d
	g = c
	goto a
S:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto aX
	}
	e = 814
	f = d
	g = c
	goto a
aJ:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aY
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bQ, du)
	a = m.M
	if dv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bR = Fn410(m, ag)
	a = m.M
	if bR == 0 {
		goto S
	}
	v = bR
	goto E
aX:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	b0 = 814
	if bZ != 0 {
		e = b0
		f = d
		g = c
		goto a
	}
	b1 = b0
	goto K
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cQ, b, aJ, ai, aj, aK, ak, aL, al, aM, am, cR, cS, aN, cT int32
	var aO, cU, aP, W, cV, an, cW, X, aQ, ao, ap, aR, aq, aS, cX, aT int32
	var cY, aU, E, cZ, aV, aW, c0, c1, c2, F, f, g, aX, aY, aZ, c3 int32
	var ar, c4, G, a0, a1, c5, c6, c7, a2, l, c8, c9, as, at, a3, a4 int32
	var a5, a6, a7, H, w, a8, d, a9, ba, bb, bc, bd, da, db, be, bf int32
	var Y, bg, dc, bh, au, bi, bj, I, dd, de, df, dg, av, bk, bl, bm int32
	var dh, di, dj, Z, bn, aw, bo, bp, ax, bq, J, K, br, bs, h, bt int32
	var bu, dk, ay, n, v, dl, dm, bv, bw, bx, by, bz, c, e, bA, bB int32
	var bC, bD, dn, do, bE, bF, dp, dq, bG, k, bH, bI, dr, ds, dt, du int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, dv, dw, i, bR, bS, dx, t, dy int32
	var dz, bT, dA, az, dB, dC, dD, bU, dE, dF, dG, dH, L, aA, dI, bV int32
	var aB, bW, bX, bY, bZ, N, dJ, b0, aC, aD, aE, dK, dL, aF, b1, dM int32
	var dN, O, dO, b2, b3, dP, dQ, u, b4, b5, j, b6, b7, P, aG, aH int32
	var b8, b9, ca, dR, cb, cc, dS, dT, dU, cd, Q, ce, cf, aI, cg, ch int32
	var ci, cj, ck, x, y, z, A, B, cl, cm, cn, co, cp, cq, cr, o int32
	var p, q, r, cs, ct, cu, cv, R, cw, cx, S, s, C, T, cy, cz int32
	var cA, cB, aa, cC, cD, ab, cE, cF, ac, cG, cH, cI, ad, dV, dW, dX int32
	var ae, cJ, cK, af, cL, cM, ag, cN, cO, cP, U, V int32
	var dY, dZ int64
	var D float64
	_, _, _, _, _, _ = cZ, c2, dg, dj, dU, dX
	ah = 0
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aJ = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	if l3 == ah {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto l
	}
	if ai == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 113184
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30434
	cZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	aV = E + 6331
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto ae
	}
	aW = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, E+123345, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cP = m.G1
	Fn388(m, cP+113099, 943, cP+2422)
	a = m.M
	U = b
	V = 0
e:
	m.G0 = U + 144
	return V
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 113184
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 30434
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+123345, b+80)
	a = m.M
	goto l
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX + 1
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aY + 1
ah:
	aZ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if G == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		l = G
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a0 + 1
	l = G
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c9 = m.G43
	if c8 == c9 {
		goto aj
	}
	a7 = b + 116
	H = l
	w = 0
	a8 = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	d = Fn399(m, H, a7, a8)
	a = m.M
	if w == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	if d == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = m.G21
	if bd == da {
		goto al
	}
	db = m.G20
	if bd != db {
		goto am
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != 2 {
		I = be
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bg {
		bh = bf
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = dc
an:
	au = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if bi <= 1073741823 {
		bp = Y
		ax = au
		bq = bi
		goto C
	}
	J = Y
	K = au
D:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		c = J
		e = K
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs == 0 {
		bx = d
		by = J
		bz = K
		goto E
	}
	c = J
	e = K
f:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[12])))
	if e != do {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE <= 1073741823 {
		goto ap
	}
	S = c
	s = b
	C = e
	T = e
H:
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto I
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto J
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	if cB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if aa == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+132))
	if ab == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+136))
	if ac == 0 {
		U = s
		V = C
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		U = s
		V = C
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cH
	if cH != 0 {
		U = s
		V = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	U = s
	V = C
	goto e
u:
	switch l2 + -2 {
	case 0:
		ao = ah
		goto K
	case 1:
		goto aq
	default:
		goto ab
	}
v:
	am = 0
	cR = m.G1
	cS = Fn524(m, l3, l1+l2<<2, b+112, am, b+128, l2, ai, cR+113184, am)
	a = m.M
	if cS < am {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN != 0 {
		W = aN
		goto ar
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto as
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
as:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	W = aP
ar:
	if 1 < uint32(l2) {
		F = W
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cV == 0 {
		cI = l2
		goto y
	}
	an = l2 + 1
	if an == 2 {
		F = W
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+128+an<<2)))
	if cW == 0 {
		cI = an
		goto y
	}
	F = W
	goto c
w:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	goto v
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	goto w
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	goto x
K:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	if ao != 0 {
		F = ao
		goto c
	}
	cX = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aT {
		goto ay
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aT + 1
ay:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	F = aU
	goto c
aq:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	ao = X
	goto K
ac:
	aV = E + 7301
	goto ad
ae:
	aW = 2
	goto af
L:
	if R == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	S = cv
	s = b
	C = cu
	T = ct
	goto H
a:
	cs = m.G1
	Fn388(m, cs+113099, p, cs+2422)
	a = m.M
	ct = o
	cu = 0
	cv = q
	R = r
	goto L
p:
	o = f
	p = 944
	q = g
	r = 0
	goto a
ai:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aA
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a1, c6)
	a = m.M
	if c7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a2 = Fn410(m, ar)
	a = m.M
	if a2 == 0 {
		goto p
	}
	l = a2
	goto z
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	a7 = b + 112
	H = as
	w = at
	a8 = 3
	goto ak
N:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	o = co
	p = cp
	q = cq
	r = cr
	goto a
g:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		o = y
		p = z
		q = A
		r = B
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		o = y
		p = z
		q = A
		r = B
		goto a
	}
	cn = x
	co = y
	cp = z
	cq = A
	cr = B
	goto N
aD:
	o = f
	p = 944
	q = g
	r = cd
	goto a
O:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	aI = 0
	cg = 944
	if Q == aI {
		o = f
		p = cg
		q = g
		r = aI
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		o = f
		p = cg
		q = g
		r = aI
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	cj = 0
	ck = 944
	if ci != 0 {
		o = f
		p = ck
		q = g
		r = cj
		goto a
	}
	cn = Q
	co = f
	cp = ck
	cq = g
	cr = cj
	goto N
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	dR = Fn553(m)
	a = m.M
	if dR != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	cb = m.G1
	if n != 0 {
		goto aF
	}
	cc = 30434
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cb+59554, b+64)
	a = m.M
aE:
	cd = 0
	if n == cd {
		goto aD
	}
	Q = 0
	goto O
t:
	o = e
	p = aG
	q = c
	r = aH
	goto a
S:
	if bM == 0 {
		goto aH
	}
	bN = m.G30
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		P = bN
		goto h
	}
	bP = m.G30
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	P = bP
h:
	ct = e
	cu = P
	cv = c
	R = k
	goto L
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	Q = h
	goto O
E:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	c = by
	e = bz
	goto f
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	n = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto aK
	}
	b8 = 0
	goto Q
V:
	x = d
	y = f
	z = 944
	A = g
	B = 0
	goto g
am:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aJ
	}
	goto V
C:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
	J = bp
	K = ax
	goto D
aL:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bn + 1
aM:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bo {
		J = Z
		K = aw
		goto D
	}
	bp = Z
	ax = aw
	bq = bo
	goto C
B:
	if I < 3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dd = m.G1
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+123429, b+32)
	a = m.M
	goto V
al:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj == 2 {
		goto aL
	}
	I = bj
	goto B
aN:
	av = 0
	bk = 944
	if I < av {
		x = d
		y = f
		z = bk
		A = g
		B = av
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bl = m.G1
	if I == 1 {
		goto aO
	}
	bm = 30434
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + bm
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bl+59554, b+48)
	a = m.M
	x = d
	y = f
	z = bk
	A = g
	B = av
	goto g
aO:
	bm = 123923
	goto aP
aK:
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if v == 0 {
		b8 = 1
		goto Q
	}
	dl = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dm = Fn556(m, dl)
	a = m.M
	if dm < 0 {
		goto aI
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		c = n
		e = v
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		c = n
		e = v
		goto f
	}
	bx = h
	by = n
	bz = v
	goto E
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bG = 0
	k = m.Env.PyObject_VectorcallMethod(m, dq, b+112, int32(-2147483645), bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto W
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if k != 0 {
		goto aR
	}
	aG = 947
	aH = bG
	goto t
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
	S = c
	s = b
	C = e
	T = e
	goto H
aR:
	dr = m.G31
	if k == dr {
		goto X
	}
	ds = m.G30
	if k == ds {
		goto X
	}
	dt = m.G5
	if k != dt {
		goto aS
	}
X:
	du = m.G31
	bM = base.B2i32(k == du)
	goto S
aS:
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bJ {
		bM = bJ
		goto S
	}
	aG = 948
	aH = k
	goto t
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	i = m.Env.PyObject_VectorcallMethod(m, dw, b+112, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if i == 0 {
		aG = 950
		aH = k
		goto t
	}
	dx = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[9])))
	dy = m.G5
	if t == dy {
		goto i
	}
	dz = m.G31
	if i == t {
		j = dz
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G35
	if bT != dA {
		goto aU
	}
	D = *(*float64)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(az) {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dC = m.G31
	if base.F64_le(D, base.F64_convert_i32_s(dB*(1-az&3))) == 0 {
		goto j
	}
	j = dC
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		P = j
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		P = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	P = j
	goto h
i:
	b5 = m.Env.PyObject_RichCompare(m, i, t, int32(1))
	a = m.M
	if b5 != 0 {
		j = b5
		goto b
	}
	x = i
	y = e
	z = 950
	A = c
	B = k
	goto g
aU:
	dH = m.G36
	if bT != dH {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if L != aA {
		goto aW
	}
	N = int32(uint32(L) >> 3)
aX:
	dJ = m.G31
	if N == 0 {
		u = dJ
		goto k
	}
	if N == 1 {
		goto aY
	}
	b0 = N<<2 + 8
	aC = N
	aD = t + b0
	aE = i + b0
aZ:
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = dK - dL
	if uint32(aC) < 2 {
		O = aF
		goto Z
	}
	b1 = -4
	if aF == 0 {
		aC = aC + -1
		aD = aD + b1
		aE = aE + b1
		goto aZ
	}
	O = aF
Z:
	dO = m.G31
	if O == 0 {
		u = dO
		goto k
	}
	if L&2 != 0 {
		goto a0
	}
	b2 = O
a1:
	b3 = b2
a2:
	dP = m.G31
	if b3 < 1 {
		u = dP
		goto k
	}
a3:
	dQ = m.G30
	u = dQ
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		j = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b4 + 1
	j = u
	goto b
j:
	dG = m.G30
	j = dG
	goto b
aV:
	if uint64(base.I64_reinterpret_f64(D)<<1) < 18437736874454810624 {
		goto a4
	}
	dD = m.G31
	if base.F64_le(D, float64(0)) == 0 {
		goto j
	}
	j = dD
	goto b
a4:
	bU = az & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto a5
	}
	if 1 < uint32(bU) {
		goto j
	}
	dE = m.G31
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		j = dE
		goto b
	}
	goto i
a5:
	dF = m.G31
	if bU == 0 {
		j = dF
		goto b
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	goto j
aW:
	dI = m.G31
	bV = 3
	aB = L & bV
	bW = aA & bV
	if uint32(bW) < uint32(aB) {
		u = dI
		goto k
	}
	if uint32(aB) < uint32(bW) {
		goto a3
	}
	bX = 3
	bY = int32(uint32(L) >> (uint(bX) % 32))
	bZ = (bY - int32(uint32(aA)>>(uint(bX)%32))) * (1 - aB)
	if bZ != 0 {
		b3 = bZ
		goto a2
	}
	N = bY
	goto aX
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	O = dM - dN
	goto Z
a0:
	b2 = 0 - O
	goto a1
aF:
	cc = 123923
	goto aG
}
func Fn1131(m *base.Module, l0 int32) int32 {
	a := m.M
	var cl, i, cm, aB, cn, co, cp, aC, aD, L, Z, aE, aF, aG, aH, aI int32
	var aJ, aa, cq, cr, cs, ct, ab, aK, ac, aL, cu, aM, ad, cv, aN, cw int32
	var aO, aP, aQ, aR, aS, aT, aU, ae, j, x, aV, aW, af, cx, cy, v int32
	var N, t, cz, cA, aX, aY, cB, aZ, a0, ag, y, cC, cD, ah, O, ai int32
	var aj, P, Q, ak, R, al, am, cE, cF, a1, a2, S, cG, T, a3, a4 int32
	var cH, a5, a6, cI, U, a7, cJ, a8, a9, cK, ba, cL, bb, bc, bd, an int32
	var cM, cN, cO, be, cP, bf, z, bg, bh, bi, bj, cQ, cR, bk, cS, cT int32
	var cU, cV, ao, cW, cX, cY, cZ, ap, c0, c1, bl, c2, c3, c4, c5, c6 int32
	var aq, c7, c8, c9, b, A, k, bm, bn, da, db, dc, ar, bo, dd, de int32
	var df, B, dg, dh, di, dj, n, dk, C, dl, dm, dn, bp, do, dp, bq int32
	var br, bs, bt, V, o, as, bu, dq, dr, ds, D, dt, du, dv, dw, p int32
	var dx, E, dy, dz, dA, bv, dB, dC, bw, bx, by, bz, W, q, at, bA int32
	var dD, dE, dF, F, dG, dH, dI, dJ, r, dK, G, dL, dM, dN, bB, dO int32
	var dP, bC, bD, bE, bF, H, l, bG, bH, dQ, dR, dS, au, bI, dT, dU int32
	var dV, I, dW, dX, dY, dZ, s, d0, J, d1, d2, d3, bJ, d4, d5, bK int32
	var bL, bM, bN, bO, bP, d6, d7, u, d8, bQ, bR, d9, ea, eb, bS, bT int32
	var bU, bV, w, bW, bX, ec, ed, ee, bY, bZ, K, b0, b1, b2, e, f int32
	var g, h, b3, b4, b5, b6, X, b7, b8, b9, av, aw, ca, cb, ef, eg int32
	var eh, ax, ay, cc, cd, ce, cf, c, d, ei, cg, ej, ek, az, ch, Y int32
	var el, ci, cj, em, en, eo, ep, eq, er, ck, aA int32
	_, _, _, _, _, _ = cu, dk, dx, dK, d0, d8
	cl = m.G0
	i = cl - 256
	m.G0 = i
	cm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15])))
	if aB == 0 {
		goto A
	}
	if aB != l0 {
		goto B
	}
	aA = 0
m:
	m.G0 = i + 256
	return aA
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
C:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15]))) = l0
	L = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16]))) = L
	Z = 0
	if L != 0 {
		goto D
	}
	c = Z
	d = 1
a:
	ei = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[15])))
	if cg == 0 {
		goto E
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[16])))
	if c^1|base.B2i32(ek == 0) != 0 {
		Y = cg
		goto F
	}
	az = m.G1
	Fn1139(m, az+51454, d, az+2368)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
	if ch == 0 {
		goto d
	}
	Y = ch
F:
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[15]))) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[15])))
	if er != 0 {
		goto G
	}
	ck = -1
H:
	aA = ck
	goto m
B:
	cn = m.G1
	co = m.G6
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+121582)
	a = m.M
	aA = -1
	goto m
D:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
I:
	aF = m.G1
	aG = m.Env.PyImport_AddModuleRef(m, aF+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17]))) = aG
	if aG == 0 {
		c = Z
		d = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[18]))) = aI
	if aI == 0 {
		c = Z
		d = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	cs = m.Env.PyObject_SetAttrString(m, cq, aa+104650, cr)
	a = m.M
	if !(aJ <= cs) {
		c = aJ
		d = 1
		goto a
	}
	ct = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ab&-65536 == 51314688 {
		goto J
	}
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(ab)>>(uint(aK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac + 51459
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ac + 61061
	aL = i + 48
	cu = m.Env.PyOS_snprintf(m, aL, int32(200), ac+91543, i+aK)
	a = m.M
	aM = 1
	ad = 0
	cv = m.Env.PyErr_WarnEx(m, ad, aL, aM)
	a = m.M
	if cv < ad {
		c = ad
		d = aM
		goto a
	}
J:
	aN = 0
	cw = m.G1
	aO = m.Env.PyTuple_New(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19]))) = aO
	if aO == 0 {
		c = aN
		d = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+123923, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20]))) = aR
	if aR == 0 {
		c = aP
		d = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+123923, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21]))) = aU
	if aU == 0 {
		c = aS
		d = 1
		goto a
	}
	ae = 0
	j = m.Env.PyBytes_FromStringAndSize(m, ae, int32(1096))
	a = m.M
	if j == ae {
		c = ae
		d = 1
		goto a
	}
	x = j + 16
	aV = 0
	aW = aV
	af = aV
K:
	cx = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+254880+af))))
	v = aW
	N = cy | 65280
	t = af + 1
L:
	if N&1 == 0 {
		goto M
	}
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+254880+t))))
	*(*uint8)(unsafe.Add(a, uint32(x+v))) = uint8(cA)
	aX = 1
	P = v + aX
	Q = t + aX
N:
	if 1096 <= uint32(P) {
		goto O
	}
	if N&512 == 0 {
		aW = P
		af = Q
		goto K
	}
	v = P
	N = int32(uint32(N) >> 1)
	t = Q
	goto L
O:
	if Q != 822 {
		goto P
	}
	ak = 0
	R = ak
	al = ak
	am = ak
Q:
	cE = m.G1
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE+254704+R))))
	a1 = cF & 1023
	a2 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, x+al, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = S
	if S == a2 {
		T = S
		goto n
	}
	if uint32(am) < 5 {
		T = S
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(i)+48))
	T = cG
n:
	if T != 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	c = 0
	d = 1
	goto a
M:
	aY = t + 2
	cB = m.G1
	aZ = cB + 254880 + t
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ag = a0 & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if a0 <= -1 {
		goto S
	}
	ah = aY
	O = y
	ai = ag
o:
	aj = O + 3
	if aj == 0 {
		goto T
	}
	base.MemoryCopy(m, x+v, x+(v-(ai+O))+-3, aj)
T:
	P = aj + v
	Q = ah
	goto N
S:
	if !(base.I32_extend8_s(y) < 0) {
		ah = aY
		O = y & 31
		ai = y<<2&384 + ag
		goto o
	}
	cC = m.G1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+254880+t+2))))
	ah = t + 3
	O = cD
	ai = y<<7&16256 + ag
	goto o
p:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ce
	d = cf
	goto a
P:
	ef = m.G1
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+89834)
	a = m.M
	ax = 1
	ay = 0
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		c = ay
		d = ax
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		c = ay
		d = ax
		goto a
	}
	ce = ay
	cf = ax
	goto p
U:
	cI = m.G1
	U = x + a5
	a7 = m.Env.PyBytes_FromStringAndSize(m, U, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22]))) = a7
	if a7 == 0 {
		goto f
	}
	cJ = m.G1
	a8 = 16
	a9 = m.Env.PyBytes_FromStringAndSize(m, U+a8, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23]))) = a9
	if a9 == 0 {
		goto f
	}
	cK = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, U+32, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[24]))) = ba
	if ba == 0 {
		goto f
	}
	cL = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, U+70, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[25]))) = bb
	if bb == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	an = 100
V:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM+909028+an)))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		goto g
	}
	be = an + 4
	if be != 288 {
		an = be
		goto V
	}
	cP = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	bf = 1
	z = m.Env.PyTuple_Pack(m, bf, i)
	a = m.M
	if z == 0 {
		goto W
	}
	bg = m.G1
	bh = Fn1132(m, 0, bg+657232, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		bk = bh
		goto X
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[26])))
	bk = cR
X:
	if bk != 0 {
		goto r
	}
W:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto r
	}
	c = bf
	d = 1
	goto a
R:
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(cH+909028+R+100))) = T
	a5 = al + a1
	a6 = am + 1
	if a6 != 43 {
		R = R + 4
		al = a5
		am = a6
		goto Q
	}
	goto U
f:
	av = 1
	aw = 0
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		c = aw
		d = av
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb == 0 {
		ce = aw
		cf = av
		goto p
	}
	c = aw
	d = av
	goto a
r:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		goto c
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[27])))
	if cV == 0 {
		goto Z
	}
	ao = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	cX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	cZ = m.Env.PyObject_SetAttr(m, cW, cX, cY)
	a = m.M
	if cZ < 0 {
		goto c
	}
Z:
	ap = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	c0 = m.G1
	c1 = m.Env.PyDict_GetItemString(m, ap, c0+51459)
	a = m.M
	if c1 != 0 {
		goto aa
	}
	bl = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	c3 = m.Env.PyDict_SetItemString(m, ap, bl+51459, c2)
	a = m.M
	if c3 < 0 {
		goto c
	}
aa:
	c4 = Fn1133(m)
	a = m.M
	if c4 < 0 {
		goto c
	}
	c5 = Fn1134(m)
	a = m.M
	if c5 < 0 {
		goto c
	}
	c6 = Fn1135(m)
	a = m.M
	if c6 < 0 {
		goto c
	}
	aq = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	b = Fn1136(m, c7, c8, c9)
	a = m.M
	if b == 0 {
		goto c
	}
	A = 24
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		K = A
		goto e
	}
	bm = 0
	bn = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	db = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	dc = m.Env.PyDict_SetItem(m, k, da, db)
	a = m.M
	if dc < bm {
		e = k
		f = bm
		g = A
		h = b
		goto b
	}
	ar = 0
	bo = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	de = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[36])))
	df = m.Env.PyDict_SetItem(m, k, dd, de)
	a = m.M
	if df < ar {
		e = k
		f = ar
		g = A
		h = b
		goto b
	}
	B = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	n = Fn1137(m, B+657168, dg, dh, di, dj)
	a = m.M
	if n == 0 {
		e = k
		f = ar
		g = A
		h = b
		goto b
	}
	dk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = k
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	if C == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = m.G9
	dn = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[39])))
	if dl != dm {
		goto ab
	}
	do = m.Env.PyDict_SetItem(m, b, bp, n)
	a = m.M
	bq = do
ac:
	br = 0
	if br <= bq {
		goto ad
	}
	e = br
	f = n
	g = A
	h = b
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if e == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	X = 1
	if f == 0 {
		c = X
		d = g
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		c = X
		d = g
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		c = X
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = X
	d = g
	goto a
c:
	b9 = 1
	c = b9
	d = b9
	goto a
t:
	e = b0
	f = 0
	g = b1
	h = b2
	goto b
e:
	b0 = 0
	b1 = K
	b2 = b
	goto t
ab:
	dp = m.Env.PyObject_SetItem(m, b, bp, n)
	a = m.M
	bq = dp
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	V = 27
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		K = V
		goto e
	}
	as = 0
	bu = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[35])))
	dr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[34])))
	ds = m.Env.PyDict_SetItem(m, o, dq, dr)
	a = m.M
	if ds < as {
		e = as
		f = o
		g = V
		h = b
		goto b
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	p = Fn1137(m, D+657184, dt, du, dv, dw)
	a = m.M
	if p == 0 {
		e = as
		f = o
		g = V
		h = b
		goto b
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	if E == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = m.G9
	dA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	if dy != dz {
		goto ae
	}
	dB = m.Env.PyDict_SetItem(m, b, bv, p)
	a = m.M
	bw = dB
af:
	bx = 0
	if bx <= bw {
		goto ag
	}
	e = p
	f = bx
	g = V
	h = b
	goto b
ae:
	dC = m.Env.PyObject_SetItem(m, b, bv, p)
	a = m.M
	bw = dC
	goto af
ag:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	W = 30
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		K = W
		goto e
	}
	at = 0
	bA = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	dE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	dF = m.Env.PyDict_SetItem(m, q, dD, dE)
	a = m.M
	if dF < at {
		e = q
		f = at
		g = W
		h = b
		goto b
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	r = Fn1137(m, F+657200, dG, dH, dI, dJ)
	a = m.M
	if r == 0 {
		e = q
		f = at
		g = W
		h = b
		goto b
	}
	dK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = q
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = m.G9
	dN = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[46])))
	if dL != dM {
		goto ah
	}
	dO = m.Env.PyDict_SetItem(m, b, bB, r)
	a = m.M
	bC = dO
ai:
	bD = 0
	if bD <= bC {
		goto aj
	}
	e = bD
	f = r
	g = W
	h = b
	goto b
ah:
	dP = m.Env.PyObject_SetItem(m, b, bB, r)
	a = m.M
	bC = dP
	goto ai
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	H = 33
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		K = H
		goto e
	}
	bG = 0
	bH = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	dR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
	dS = m.Env.PyDict_SetItem(m, l, dQ, dR)
	a = m.M
	if dS < bG {
		e = bG
		f = l
		g = H
		h = b
		goto b
	}
	au = 0
	bI = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	dU = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[49])))
	dV = m.Env.PyDict_SetItem(m, l, dT, dU)
	a = m.M
	if dV < au {
		e = au
		f = l
		g = H
		h = b
		goto b
	}
	I = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
	s = Fn1137(m, I+657216, dW, dX, dY, dZ)
	a = m.M
	if s == 0 {
		e = au
		f = l
		g = H
		h = b
		goto b
	}
	d0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	if J == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = m.G9
	d3 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	if d1 != d2 {
		goto ak
	}
	d4 = m.Env.PyDict_SetItem(m, b, bJ, s)
	a = m.M
	bK = d4
al:
	bL = 0
	if bL <= bK {
		goto am
	}
	e = s
	f = bL
	g = H
	h = b
	goto b
ak:
	d5 = m.Env.PyObject_SetItem(m, b, bJ, s)
	a = m.M
	bK = d5
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bO = 1
	bP = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[30])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[19])))
	u = Fn1138(m, d6, d7, b)
	a = m.M
	if u == 0 {
		K = bO
		goto e
	}
	d8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bQ = 0
	bR = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[16])))
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, u)
	a = m.M
	if eb < bQ {
		e = u
		f = bQ
		g = bO
		h = b
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto c
	}
	bW = 0
	bX = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[16])))
	ed = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[53])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, w)
	a = m.M
	if !(bW <= ee) {
		b0 = bW
		b1 = 1
		b2 = w
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
E:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto d
	}
	en = m.G1
	eo = m.G3
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+51454)
	a = m.M
	goto d
G:
	ck = 0
	goto H
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cN, b, aK, am, an, aL, ao, aM, ap, aN, aq, cO, cP, aO, cQ int32
	var aP, cR, aQ, T, cS, ar, cT, U, aR, as, at, aS, au, aT, cU, aU int32
	var cV, aV, O, cW, aW, aX, cX, cY, cZ, K, c0, c, e, c1, aY, c2 int32
	var aZ, c3, c4, L, a0, a1, c5, c6, a2, c7, a3, c8, c9, A, V, N int32
	var a4, a5, a6, a7, da, W, a8, a9, ba, db, av, dc, P, bb, bc, dd int32
	var de, df, bd, f, dg, be, dh, bf, di, dj, h, X, dk, bg, dl, bh int32
	var dm, dn, k, Y, do, bi, dp, bj, dq, dr, l, aw, ds, bk, dt, bl int32
	var du, dv, o, bm, dw, dx, dy, dz, bn, bo, bp, bq, br, ax, bs, bt int32
	var ay, x, dA, dB, az, aA, bu, bv, bw, bx, B, by, y, bz, dC, C int32
	var bA, d, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, dD, bR, dE, bS, dF, dG, n, bT, dH, bU, dI, bV, dJ, dK int32
	var g, Z, bW, dL, dM, bX, aa, bY, dN, bZ, dO, dP, dQ, aB, ab, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ac, aC, aD, ad int32
	var aE, aF, aG, aH, aI, cd, ce, aJ, p, q, r, s, t, u, v, w int32
	var cf, cg, D, E, F, G, H, I, J, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, i, j, cu, Q, R, cv, cw, cx, cy, z int32
	var ae, cz, cA, af, cB, cC, ag, cD, cE, cF, ah, dR, dS, dT, ai, cG int32
	var cH, aj, cI, cJ, ak, cK, cL, cM, S int32
	var dU, dV int64
	_, _, _ = cW, cZ, dT
	al = 0
	cN = m.G0
	b = cN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if l3 == al {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto k
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 4768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 30434
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aW = O + 6331
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ad
	}
	aX = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+123345, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	cM = m.G1
	Fn1370(m, cM+4741, 466, cM+2819)
	a = m.M
	S = 0
e:
	m.G0 = b + 112
	return S
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 4768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 30434
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ah+123345, b+32)
	a = m.M
	goto k
c:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto af
	}
	c1 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[56])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aZ == 0 {
		goto ag
	}
	c3 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	L = c3
ah:
	if L != 0 {
		goto ai
	}
	i = 0
	j = 468
a:
	cu = m.G1
	Fn1370(m, cu+4741, j, cu+2819)
	a = m.M
	Q = i
	R = 0
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if Q == 0 {
		z = R
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		z = R
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cy
	if cy != 0 {
		z = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = R
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		S = z
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		S = z
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE
	if cE != 0 {
		S = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	S = z
	goto e
u:
	switch l2 + -2 {
	case 0:
		as = al
		goto A
	case 1:
		goto ak
	default:
		goto aa
	}
v:
	aq = 0
	cO = m.G1
	cP = Fn1495(m, l3, l1+l2<<2, b+80, aq, b+64, l2, am, cO+4768, aq)
	a = m.M
	if cP < aq {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		T = aO
		goto al
	}
	cQ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aP {
		goto am
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aP + 1
am:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	T = aQ
al:
	if 1 < uint32(l2) {
		K = T
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cS == 0 {
		cF = l2
		goto y
	}
	ar = l2 + 1
	if ar == 2 {
		K = T
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+64+ar<<2)))
	if cT == 0 {
		cF = ar
		goto y
	}
	K = T
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto v
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto w
Z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	goto x
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if as != 0 {
		K = as
		goto c
	}
	cU = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aU {
		goto as
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU + 1
as:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	K = aV
	goto c
ak:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	as = U
	goto A
ab:
	aW = O + 7301
	goto ac
ad:
	aX = 2
	goto ae
B:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	i = cr
	j = ct
	goto a
g:
	if J == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if H == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if E == 0 {
		i = D
		j = F
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		i = D
		j = F
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		i = D
		j = F
		goto a
	}
	cr = D
	cs = E
	ct = F
	goto B
b:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		D = q
		E = r
		F = s
		G = t
		H = u
		I = v
		J = w
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		D = q
		E = r
		F = s
		G = t
		H = u
		I = v
		J = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	D = q
	E = r
	F = s
	G = t
	H = u
	I = v
	J = w
	goto g
C:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto D
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	aJ = 0
	if aC == aJ {
		D = aJ
		E = aD
		F = aE
		G = aF
		H = aG
		I = aH
		J = aI
		goto g
	}
	p = aC
	q = aJ
	r = aD
	s = aE
	t = aF
	u = aG
	v = aH
	w = aI
	goto b
E:
	i = 0
	j = 472
	goto a
F:
	ac = 0
	p = b9
	q = ca
	r = cb
	s = cc
	t = ac
	u = ac
	v = ac
	w = ac
	goto b
G:
	if bq == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		bt = br
		ay = e
		goto H
	}
	x = e
I:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G43
	if dA == dB {
		goto av
	}
	B = f
	by = b + 80 | 4
	y = 0
	bz = -2147483644
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	dC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[63])))
	if C == 0 {
		goto ax
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
ay:
	d = m.Env.PyObject_Vectorcall(m, B, by, bz, C)
	a = m.M
	if y == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if d != 0 {
		goto az
	}
	i = 0
	j = 472
	goto a
af:
	bp = m.G1
	Fn1370(m, bp+4741, 467, bp+2819)
	a = m.M
	z = 0
	goto f
ag:
	c4 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	L = c4
	goto ah
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto Q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	c5 = m.G5
	if L == c5 {
		goto h
	}
	c6 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[56])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a3 == 0 {
		goto aA
	}
	c8 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	A = c8
aB:
	if A != 0 {
		goto aC
	}
	i = 0
	j = 469
	goto a
h:
	da = m.G5
	if K == da {
		goto i
	}
	W = Fn1549(m, e, K)
	a = m.M
	if W != 0 {
		goto aD
	}
	i = 0
	j = 471
	goto a
aA:
	c9 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	A = c9
	goto aB
aC:
	V = Fn1549(m, e, A)
	a = m.M
	if V == 0 {
		N = 0
		aC = N
		aD = N
		ad = A
		aE = 469
		aF = N
		aG = N
		aH = N
		aI = N
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto R
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
i:
	ba = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57])))
	av = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if P == 0 {
		goto aE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		f = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bb + 1
	f = P
S:
	dg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[59])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bf == 0 {
		goto aF
	}
	di = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	h = di
aG:
	X = 0
	if h != 0 {
		goto aH
	}
	b9 = f
	ca = X
	cb = 0
	cc = 474
	goto F
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
aE:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aI
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bc, de)
	a = m.M
	if df == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bd = Fn1373(m, av)
	a = m.M
	if bd == 0 {
		goto E
	}
	f = bd
	goto S
aF:
	dj = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	h = dj
	goto aG
aH:
	dk = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[60])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bh == 0 {
		goto aJ
	}
	dm = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	k = dm
aK:
	if k != 0 {
		goto aL
	}
	Y = 0
	p = f
	q = X
	r = Y
	s = 475
	t = Y
	u = Y
	v = Y
	w = h
	goto b
aJ:
	dn = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	k = dn
	goto aK
aL:
	do = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[61])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bj == 0 {
		goto aM
	}
	dq = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	l = dq
aN:
	if l != 0 {
		goto aO
	}
	aw = 0
	p = f
	q = X
	r = aw
	s = 476
	t = aw
	u = aw
	v = k
	w = h
	goto b
aM:
	dr = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	l = dr
	goto aN
aO:
	ds = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[62])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bl == 0 {
		goto aP
	}
	du = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	o = du
aQ:
	if o != 0 {
		goto aR
	}
	bm = 0
	p = f
	q = X
	r = bm
	s = 477
	t = bm
	u = l
	v = k
	w = h
	goto b
aP:
	dv = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	o = dv
	goto aQ
aR:
	dw = m.G31
	if e == dw {
		goto T
	}
	dx = m.G30
	if e == dx {
		goto T
	}
	dy = m.G5
	if e != dy {
		goto aS
	}
T:
	dz = m.G31
	bq = base.B2i32(e == dz)
	goto G
aS:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bn <= bo {
		bq = bo
		goto G
	}
	p = f
	q = bn
	r = 0
	s = 478
	t = o
	u = l
	v = k
	w = h
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
	x = ay
	goto I
au:
	ax = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		x = ax
		goto I
	}
	bt = bs
	ay = ax
	goto H
av:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aU:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	B = az
	by = b + 80
	y = aA
	bz = 5
	goto aw
V:
	b9 = g
	ca = d
	cb = b8
	cc = 480
	goto F
aV:
	if 1073741823 < Z {
		i = d
		j = bT
		goto a
	}
	b6 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	b7 = 480
	if b6 != 0 {
		i = d
		j = b7
		goto a
	}
	cr = d
	cs = n
	ct = b7
	goto B
ax:
	b5 = 472
	if y != 0 {
		aC = B
		aD = x
		ad = y
		aE = b5
		aF = o
		aG = l
		aH = k
		aI = h
		goto C
	}
	p = B
	q = 0
	r = x
	s = b5
	t = o
	u = l
	v = k
	w = h
	goto b
az:
	dD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[62])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bS == 0 {
		goto aW
	}
	dF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	n = dF
aX:
	bT = 480
	if n == 0 {
		i = d
		j = bT
		goto a
	}
	dH = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[64])))
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bV == 0 {
		goto aY
	}
	dJ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, n, bU)
	a = m.M
	g = dJ
aZ:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto aV
	}
	if 1073741823 < Z {
		goto W
	}
	bW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G20
	if dL != dM {
		goto a0
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bX <= aa {
		goto X
	}
	if aa <= bX>>1 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(dN+aa<<2))) = d
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto Y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a2:
	Q = d
	R = d
	goto aj
aW:
	dG = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	n = dG
	goto aX
aY:
	dK = m.Env.PyObject_GetAttr(m, n, bU)
	a = m.M
	g = dK
	goto aZ
a0:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aB = 0
	ab = m.Env.PyObject_VectorcallMethod(m, dQ, b+80, int32(-2147483646), aB)
	a = m.M
	if ab == aB {
		b8 = aB
		goto V
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
X:
	bZ = 0
	dO = m.Env.PyList_Append(m, g, d)
	a = m.M
	if bZ <= dO {
		goto j
	}
	b8 = bZ
	goto V
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, ay, cn, I, az, ag, aA, ah, aB, co, cp, ai, aC, aj, aD int32
	var J, cq, cr, cs, ct, cu, aE, ak, al, aF, cv, aG, aH, am, w, x int32
	var cw, cx, cy, cz, aI, cA, aJ, K, c, cB, aK, cC, cD, d, cE, cF int32
	var cG, cH, aL, aM, cI, aN, cJ, aO, cK, cL, k, aP, cM, cN, cO, cP int32
	var aQ, aR, aS, aT, aU, cQ, aV, cR, aW, cS, cT, l, cU, cV, cW, cX int32
	var aX, aY, aZ, a0, a1, cY, a2, cZ, a3, c0, c1, p, c2, a4, c3, a5 int32
	var c4, c5, f, L, a6, a7, an, c6, a8, a9, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, N, di, ao, O, ba, h, dj, bb, dk, bc, dl int32
	var dm, g, ap, dn, bd, be, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, P, dz, aq, Q, bf, o, dA, dB, bg, dC, dD, ar, bh, bi, bj int32
	var bk, R, bl, bm, bn, bo, bp, bq, dE, br, dF, bs, dG, dH, q, dI int32
	var bt, dJ, bu, dK, dL, e, bv, bw, dM, dN, dO, dP, bx, by, bz, u int32
	var bA, dQ, bB, dR, bC, dS, dT, r, y, as, s, bD, bE, bF, t, v int32
	var dU, dV, dW, bG, bH, bI, S, at, dX, dY, dZ, bJ, bK, d0, d1, n int32
	var bL, bM, bN, bO, d2, d3, T, bP, au, bQ, bR, bS, bT, bU, d4, bV int32
	var d5, bW, d6, d7, bX, bY, bZ, b0, b1, U, b2, b3, z, A, B, V int32
	var av, aw, ax, b4, b5, W, X, Y, b6, b7, C, D, Z, aa, b8, b9 int32
	var i, j, ca, E, F, cb, cc, ab, cd, ce, ac, cf, cg, G, ad, d8 int32
	var d9, ea, ae, ch, ci, af, cj, ck, cl, H int32
	var eb int64
	_, _ = cs, ea
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	eb = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eb
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto r
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30434
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+123345, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	cl = m.G1
	Fn2182(m, cl+100616, 32, cl+1291)
	a = m.M
	H = 0
h:
	m.G0 = b + 96
	return H
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 30434
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ad+123345, b+32)
	a = m.M
	goto f
X:
	G = w + 2
	goto c
Y:
	G = w + 3
	goto c
i:
	cA = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[68])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aK == 0 {
		goto Z
	}
	cC = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cC
aa:
	if d != 0 {
		goto ab
	}
	i = 0
	j = 34
a:
	ca = m.G1
	Fn2182(m, ca+100616, j, ca+1291)
	a = m.M
	E = i
	F = 0
ac:
	if E == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		H = F
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		H = F
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		H = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = F
	goto h
t:
	aE = (2 - l2) & 3
	if aE == 0 {
		am = l2
		goto ad
	}
	ak = l2
	al = b + 56 + l2<<2
	aF = aE
ae:
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if cv == 0 {
		G = ak
		goto c
	}
	aG = ak + 1
	aH = aF + -1
	if aH != 0 {
		ak = aG
		al = al + 4
		aF = aH
		goto ae
	}
	am = aG
ad:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = am
	x = b + 56 + am<<2
af:
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	if cw == 0 {
		G = w
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cx != 0 {
		goto ag
	}
	G = w + 1
	goto c
U:
	ct = m.G1
	cu = Fn2258(m, l3, az, b+80, b+56, l2, I, ct+103078)
	a = m.M
	if cu < 0 {
		goto f
	}
	goto t
r:
	if l2 != 2 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto i
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	co = m.G1
	cp = Fn2258(m, l3, az, b+80, b+56, l2, I, co+103078)
	a = m.M
	if cp < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto t
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cy == 0 {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cz == 0 {
		goto Y
	}
	aI = w + 4
	if aI != 2 {
		w = aI
		x = x + 16
		goto af
	}
	goto i
Z:
	cD = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cD
	goto aa
ab:
	cE = m.G31
	if d == cE {
		goto u
	}
	cF = m.G30
	if d == cF {
		goto u
	}
	cG = m.G5
	if d != cG {
		goto al
	}
u:
	cH = m.G31
	aM = base.B2i32(d == cH)
am:
	if aM == 0 {
		goto an
	}
	t = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto ao
	}
	dU = m.G1
	dV = m.G6
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+54851)
	a = m.M
	U = 41
n:
	i = t
	j = U
	goto a
al:
	aL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto am
	}
	i = d
	j = 35
	goto a
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		i = d
		j = aa
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		i = d
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	i = d
	j = aa
	goto a
j:
	if C == 0 {
		i = d
		j = D
		goto a
	}
	Z = C
	aa = D
	goto v
w:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		C = W
		D = X
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 != 0 {
		C = W
		D = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = W
	D = X
	goto j
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if ax == 0 {
		C = av
		D = aw
		goto j
	}
	W = av
	X = aw
	Y = ax
	goto w
e:
	V = z
	av = A
	aw = B
	ax = 0
	goto x
z:
	z = b2
	A = b3
	B = 36
	goto e
an:
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aO == 0 {
		goto ap
	}
	cK = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cK
aq:
	aP = 36
	if k == 0 {
		i = d
		j = aP
		goto a
	}
	cM = m.G31
	if k == cM {
		goto A
	}
	cN = m.G30
	if k == cN {
		goto A
	}
	cO = m.G5
	if k != cO {
		goto ar
	}
A:
	cP = m.G31
	aS = base.B2i32(k == cP)
as:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aS == 0 {
		goto C
	}
	cQ = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[70])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aW == 0 {
		goto at
	}
	cS = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	l = cS
au:
	if l == 0 {
		i = d
		j = aP
		goto a
	}
	cU = m.G31
	if l == cU {
		goto D
	}
	cV = m.G30
	if l == cV {
		goto D
	}
	cW = m.G5
	if l != cW {
		goto av
	}
D:
	cX = m.G31
	aZ = base.B2i32(l == cX)
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if aZ == 0 {
		goto C
	}
	cY = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[69])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a3 == 0 {
		goto ax
	}
	c0 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	p = c0
ay:
	if p != 0 {
		goto az
	}
	i = d
	j = 37
	goto a
ap:
	cL = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cL
	goto aq
ar:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aR < aQ {
		b2 = k
		b3 = aQ
		goto z
	}
	aS = aR
	goto as
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = bF
	goto d
C:
	dE = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[69])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bs == 0 {
		goto aA
	}
	dG = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	q = dG
aB:
	if q != 0 {
		goto aC
	}
	i = d
	j = 39
	goto a
at:
	cT = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	l = cT
	goto au
av:
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aY < aX {
		b2 = l
		b3 = aX
		goto z
	}
	aZ = aY
	goto aw
ax:
	c1 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	p = c1
	goto ay
az:
	c2 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a5 == 0 {
		goto aD
	}
	c4 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, p, a4)
	a = m.M
	f = c4
aE:
	L = 37
	if f != 0 {
		goto aF
	}
	z = p
	A = 0
	B = L
	goto e
aD:
	c5 = m.Env.PyObject_GetAttr(m, p, a4)
	a = m.M
	f = c5
	goto aE
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G17
	if an != c6 {
		goto aG
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 <= 1073741823 {
		goto aH
	}
	h = f
o:
	dj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[70])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bc == 0 {
		goto aI
	}
	dl = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	g = dl
aJ:
	if g != 0 {
		goto aK
	}
	z = h
	A = 0
	B = L
	goto e
H:
	if 1073741823 < ao {
		h = O
		goto o
	}
	ba = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		h = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = O
	goto o
aG:
	c7 = m.G36
	if an != c7 {
		goto aL
	}
	c8 = m.G36
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = da
I:
	if N != 0 {
		goto aM
	}
	W = 0
	X = 37
	Y = f
	goto w
aH:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	ao = a9
	O = f
	goto H
aL:
	db = m.G35
	if an == db {
		dc = m.G35
		dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
		de = m.T0[dd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = de
		goto I
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[72])))
	dh = m.Env.PyObject_Format(m, f, dg)
	a = m.M
	N = dh
	goto I
aM:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = di
	O = N
	goto H
aI:
	dm = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	g = dm
	goto aJ
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G17
	if ap != dn {
		goto aN
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd <= 1073741823 {
		goto aO
	}
	o = g
p:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	dC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = 2
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bi = 25
	bj = 31
	bk = 7
	R = Fn2259(m, b+80, 3, dC+dD+ar, bh<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bh)>>(uint(ar)%32))&bk|(bg<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bg)>>(uint(ar)%32))&bk))
	a = m.M
	if R != 0 {
		goto aP
	}
	z = h
	A = o
	B = L
	goto e
J:
	if 1073741823 < aq {
		o = Q
		goto p
	}
	bf = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		o = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = Q
	goto p
aN:
	do = m.G36
	if ap != do {
		goto aQ
	}
	dp = m.G36
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = dr
K:
	if P != 0 {
		goto aR
	}
	V = h
	av = 0
	aw = L
	ax = g
	goto x
aO:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	aq = be
	Q = g
	goto J
aQ:
	ds = m.G35
	if ap == ds {
		dt = m.G35
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = dv
		goto K
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[72])))
	dy = m.Env.PyObject_Format(m, g, dx)
	a = m.M
	P = dy
	goto K
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = dz
	Q = P
	goto J
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		t = R
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq == 0 {
		bF = R
		goto F
	}
	t = R
	goto d
aA:
	dH = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	q = dH
	goto aB
aC:
	dI = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[71])))
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bu == 0 {
		goto aS
	}
	dK = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, q, bt)
	a = m.M
	e = dK
aT:
	if e != 0 {
		goto aU
	}
	Z = q
	aa = 39
	goto v
aS:
	dL = m.Env.PyObject_GetAttr(m, q, bt)
	a = m.M
	e = dL
	goto aT
aU:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	dM = m.G31
	if e == dM {
		goto O
	}
	dN = m.G30
	if e == dN {
		goto O
	}
	dO = m.G5
	if e != dO {
		goto aV
	}
O:
	dP = m.G31
	bz = base.B2i32(e == dP)
aW:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz != 0 {
		goto aX
	}
	if 1073741823 < u {
		goto P
	}
	bA = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dQ = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[70])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bC == 0 {
		goto aY
	}
	dS = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	r = dS
aZ:
	if r != 0 {
		goto a0
	}
	i = d
	j = 39
	goto a
aV:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bx <= by {
		bz = by
		goto aW
	}
	z = e
	A = bx
	B = 39
	goto e
b:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		t = s
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		t = s
		goto d
	}
	bF = s
	goto F
Q:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	s = as
	goto b
a0:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
	if y == 1073741823 {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	if y != 0 {
		s = r
		goto b
	}
	as = r
	goto Q
aX:
	if 1073741823 < u {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		as = e
		goto Q
	}
	s = e
	goto b
aY:
	dT = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	r = dT
	goto aZ
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bH = b + 72
	bI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[74])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[75])))
	if at != dX {
		goto a2
	}
	bJ = 24
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(S+bJ)))
	if bK == 0 {
		goto R
	}
	d0 = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, bH, -2147483646, 0)
	a = m.M
	n = d0
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	bN = 41
	if n == 0 {
		U = bN
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d3, b+68, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto q
	}
	au = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		bR = au
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ
a6:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if T == 0 {
		U = bN
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	d4 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[77])))
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bW == 0 {
		goto a7
	}
	d6 = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, K, bV, c)
	a = m.M
	bX = d6
a8:
	if 0 <= bX {
		goto a9
	}
	U = 42
	goto n
R:
	d1 = m.Env.PyObject_VectorcallDict(m, S, bH, int32(-2147483646), int32(0))
	a = m.M
	n = d1
	goto a4
a2:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(at)+85)))
	if dY&8 == 0 {
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+28))
	bJ = dZ
	goto a3
a7:
	d7 = m.Env.PyObject_SetAttr(m, K, bV, c)
	a = m.M
	bX = d7
	goto a8
a9:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		b1 = bY
		goto ba
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	b1 = b0
ba:
	E = t
	F = b1
	goto ac
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c6, b, c, c7, c8, a6, c9, da, db, j, a7, a8, a9, dc, dd int32
	var de, ay, H, df, dg, dh, di, az, I, dj, ba, aA, dk, bb, dl, dm int32
	var g, bc, bd, dn, do, dp, dq, dr, be, bf, aB, bg, bh, bi, bj, bk int32
	var ds, aC, dt, J, bl, bm, du, dv, dw, bn, k, dx, bo, dy, bp, dz int32
	var dA, h, bq, br, dB, bs, aD, dC, bt, dD, dE, n, dF, dG, aE, aF int32
	var bu, bv, bw, bx, x, by, o, bz, dH, dI, p, bA, K, bB, bC, bD int32
	var bE, bF, bG, bH, bI, aG, bJ, bK, bL, bM, bN, bO, aa, bP, bQ, dJ int32
	var L, ab, bR, bS, dK, e, dL, bT, bU, dM, bV, dN, dO, bW, bX, ac int32
	var bY, dP, aH, ad, bZ, dQ, b0, ae, b1, b2, N, dR, dS, dT, dU, b3 int32
	var b4, b5, dV, dW, dX, af, b6, ag, b7, ah, b8, f, dY, dZ, ai, y int32
	var b9, d0, z, d1, O, ca, d2, d3, cb, cc, q, r, s, aj, cd, ce int32
	var ak, cf, cg, al, ch, ci, cj, aI, ck, cl, d4, aJ, i, d5, cm, cn int32
	var d6, d7, t, aK, d8, d9, aL, aM, co, cp, cq, cr, u, cs, A, ct int32
	var ea, eb, v, cu, aN, cv, cw, cx, cy, cz, cA, cB, cC, aO, cD, cE int32
	var cF, aP, aQ, aR, aS, aT, aU, l, aV, cG, ec, cH, aW, cI, ed, cJ int32
	var am, cK, cL, ee, cM, cN, cO, cP, ef, eg, cQ, aX, cR, cS, an, aY int32
	var aZ, a0, cT, cU, eh, ei, ej, ek, el, a1, a2, a3, a4, P, Q, R int32
	var S, T, U, cV, cW, B, C, D, E, F, ao, ap, aq, ar, as, cX int32
	var cY, V, W, w, X, cZ, c0, at, au, av, c1, c2, Y, Z, aw, ax int32
	var c3, c4, d, em, c5, en, G int32
	_, _, _ = dU, dX, el
	a5 = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		G = a5
	}
c:
	m.G0 = b + 80
	return G
v:
	en = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = en
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto v
a:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if em == 0 {
		goto e
	}
	Fn2880(m, 1)
	a = m.M
	c5 = m.G1
	Fn2373(m, c5+58644, d, c5+2299)
	a = m.M
	goto e
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		d = aw
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		d = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aw
	goto a
f:
	if Z == 0 {
		d = Y
		goto a
	}
	aw = Y
	ax = Z
	goto w
x:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		Y = au
		Z = av
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		Y = au
		Z = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = au
	Z = av
	goto f
g:
	if w == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if V == 0 {
		Y = W
		Z = X
		goto f
	}
	at = V
	au = W
	av = X
	goto x
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = ao
	W = ap
	w = ar
	X = as
	goto g
d:
	if D == 0 {
		V = B
		W = C
		w = E
		X = F
		goto g
	}
	ao = B
	ap = C
	aq = D
	ar = E
	as = F
	goto y
i:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	C = R
	D = S
	E = T
	F = U
	goto d
j:
	a4 = 0
	P = a1
	Q = a4
	R = a2
	S = a3
	T = a4
	U = a4
	goto i
k:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	eh = Fn3073(m)
	a = m.M
	if eh != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	ei = m.G1
	ej = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+59554, b+32)
	a = m.M
T:
	B = aY
	C = 996
	D = y
	E = 0
	F = 0
	goto d
U:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto V
	}
	aw = 997
	ax = aN
	goto w
A:
	aU = 0
	if aP == aU {
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		goto d
	}
	P = aP
	Q = aQ
	R = aR
	S = aS
	T = aT
	U = aU
	goto i
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	if ab == 0 {
		e = L
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		e = L
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = dK
B:
	dL = m.G5
	if e != dL {
		goto X
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		goto e
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bU + 1
	goto e
C:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[82])))
	aC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	dt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aC, dt)
	a = m.M
	if J == 0 {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		k = J
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl + 1
	k = J
D:
	dx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bp == 0 {
		goto Z
	}
	dz = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, bo)
	a = m.M
	h = dz
aa:
	if h != 0 {
		goto ab
	}
	a1 = k
	a2 = 992
	a3 = 0
	goto j
S:
	if l2 != 0 {
		goto C
	}
	d = 997
	goto a
R:
	if l2 != 0 {
		goto ac
	}
	d = 992
	goto a
Q:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	a6 = 978
	if l2 == 0 {
		d = a6
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+34428)
	a = m.M
	d = a6
	goto a
ad:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		d = 984
		goto a
	}
	a7 = 0
	a8 = 984
	a9 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[78])))
	dd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[79])))
	de = m.Env.PyDict_SetItem(m, j, dc, dd)
	a = m.M
	if de < a7 {
		a1 = j
		a2 = a8
		a3 = a7
		goto j
	}
	ay = 0
	H = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	az = Fn2368(m, H+697444, ay, df, c, dg, dh, di)
	a = m.M
	if az == ay {
		a1 = j
		a2 = a8
		a3 = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = j
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	dj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bb == 0 {
		goto ae
	}
	dl = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aA, ba)
	a = m.M
	g = dl
af:
	bc = 990
	if g == 0 {
		d = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483644), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	aB = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		bh = aB
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg
ah:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if be == 0 {
		d = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be
	goto C
ae:
	dm = m.Env.PyObject_GetAttr(m, aA, ba)
	a = m.M
	g = dm
	goto af
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		L = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 1
	L = l2
	goto l
Y:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw != 0 {
		goto ai
	}
	d = 992
	goto a
E:
	bn = Fn2376(m, aC)
	a = m.M
	if bn != 0 {
		k = bn
		goto D
	}
	d = 992
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Z:
	dA = m.Env.PyObject_GetAttr(m, k, bo)
	a = m.M
	h = dA
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dB = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[88])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bt == 0 {
		goto aj
	}
	dD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aD, bs)
	a = m.M
	n = dD
ak:
	if n != 0 {
		goto al
	}
	at = h
	au = 992
	av = 0
	goto x
aj:
	dE = m.Env.PyObject_GetAttr(m, aD, bs)
	a = m.M
	n = dE
	goto ak
al:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G43
	if dF == dG {
		goto am
	}
	x = h
	by = -2147483647
	o = 0
	bz = b + 52
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	dI = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[89])))
	if p == 0 {
		bJ = n
		bK = x
		bL = o
		goto ao
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
ap:
	K = m.Env.PyObject_Vectorcall(m, x, bz, by, p)
	a = m.M
	if o == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if K != 0 {
		goto aq
	}
	aG = 0
	bJ = aG
	bK = aG
	bL = aG
ao:
	aP = bJ
	aQ = bK
	aR = 992
	aS = 0
	aT = bL
	goto A
am:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bu + 1
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	x = aE
	by = 2
	o = aF
	bz = b + 48
	goto an
aq:
	bM = Fn2879(m, l0, K, b+76)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if bM == 1 {
		goto at
	}
	if bM != 0 {
		d = 992
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	L = dJ
	goto l
at:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G21
	if bV == dN {
		goto au
	}
	dO = m.G20
	if bV != dO {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bW != 3 {
		N = bW
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		aH = bX
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = dP
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		b0 = aH
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = dQ
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		q = ad
		r = ac
		s = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
	q = ad
	r = ac
	s = ae
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if aj == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if ak == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	if al == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ck {
		aJ = cj
		i = aI
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ck + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aJ = cl
	i = d4
ay:
	d5 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[88])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if cn == 0 {
		goto az
	}
	d6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aJ, cm)
	a = m.M
	t = d6
aA:
	if t != 0 {
		goto aB
	}
	aK = 0
	ao = aK
	ap = 997
	aq = i
	ar = aK
	as = aK
	goto y
av:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aC
	}
	d = 996
	goto a
aD:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aE:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7 + 1
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		q = ag
		r = af
		s = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
	q = ag
	r = af
	s = ah
	goto b
L:
	if N < 4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dR = m.G1
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+123429, b)
	a = m.M
	d = 996
	goto a
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 3 {
		goto aD
	}
	N = b2
	goto L
aG:
	b3 = 996
	if N < 0 {
		d = b3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	b4 = m.G1
	if N == 1 {
		goto aH
	}
	b5 = 30434
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	dV = m.G25
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, b4+59554, b+16)
	a = m.M
	d = b3
	goto a
aH:
	b5 = 123923
	goto aI
aC:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	y = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if y == 0 {
		b9 = 0
		aY = b9
		aZ = dY + 30434
		a0 = b9
		goto k
	}
	d0 = m.G1
	z = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		aY = 0
		aZ = d0 + 123923
		a0 = 1
		goto k
	}
	d1 = m.G1
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		aY = z
		aZ = d1 + 30434
		a0 = 2
		goto k
	}
	ca = 0
	d2 = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn3072(m, d2)
	a = m.M
	if !(ca <= d3) {
		P = f
		Q = z
		R = 996
		S = y
		T = ca
		U = O
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		q = z
		r = y
		s = O
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		q = z
		r = y
		s = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = z
	r = y
	s = O
	goto b
az:
	d7 = m.Env.PyObject_GetAttr(m, aJ, cm)
	a = m.M
	t = d7
	goto aA
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aJ
	}
	u = 0
	cs = -2147483647
	A = i
	ct = b + 52
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ea = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	eb = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[89])))
	if v == 0 {
		cD = t
		cE = u
		cF = A
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
aM:
	aN = m.Env.PyObject_Vectorcall(m, A, ct, cs, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if aN != 0 {
		goto U
	}
	aO = 0
	cD = aO
	cE = aO
	cF = aO
aL:
	aP = cD
	aQ = cE
	aR = 997
	aS = cF
	aT = 0
	goto A
aJ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < co {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = co + 1
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp + 1
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	u = aM
	cs = 2
	A = aL
	ct = b + 48
	goto aK
V:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aN
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		cH = aV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cG + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = ec
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cH
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cI {
		cJ = aW
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = ed
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cJ
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ee = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[90])))
	if cM == 0 {
		goto aR
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[90]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cN+917812+cO<<2)+uint32(_consts[91])))
	m.Env.X_Py_NewReference(m, cP)
	a = m.M
	an = cP
aS:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	G = an
	goto c
aR:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[92])))
	cQ = m.Env.X_PyObject_GC_New(m, eg)
	a = m.M
	if cQ != 0 {
		an = cQ
		goto aS
	}
	aX = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		G = aX
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		G = aX
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = aX
	goto c
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, b, N, cI, O, aE, ag, aF, ah, aG, ai, aH, aj, aI, ak, aJ int32
	var al, aK, cJ, cK, am, aL, an, aM, ao, aN, ap, aO, aq, aP, ar, aQ int32
	var P, cL, cM, cN, cO, cP, aR, as, aS, at, cQ, aT, aU, au, x, y int32
	var cR, cS, cT, cU, aV, aW, cV, cW, cX, cY, cZ, i, c0, av, c1, B int32
	var aX, aY, c2, c3, c4, aZ, c, a0, c5, aw, c6, C, a1, a2, c7, c8 int32
	var c9, a3, d, da, a4, db, a5, dc, dd, j, ax, a6, a7, de, a8, df int32
	var a9, dg, dh, s, ba, bb, di, dj, ay, az, bc, bd, be, bf, z, bg int32
	var t, bh, dk, u, bi, e, bj, bk, bl, bm, bn, bo, bp, bq, aA, br int32
	var bs, bt, bu, dl, bv, dm, bw, dn, do, f, bx, dp, by, dq, bz, dr int32
	var ds, g, dt, du, aB, aC, bA, bB, bC, bD, k, bE, h, bF, dv, v int32
	var bG, Q, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, R, D, bY, bZ, b0, b1, b2, b3, b4, l, n, o, p int32
	var q, r, E, S, F, G, H, I, J, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, w, ch, A, T, ci, cj, U, ck, cl, V, cm int32
	var cn, W, co, cp, X, cq, cr, Y, cs, ct, K, Z, dw, dx, dy, aa int32
	var cu, cv, ab, cw, cx, ac, cy, cz, ad, cA, cB, ae, cC, cD, af, cE int32
	var cF, cG, L int32
	var aD, dz, dA, dB int64
	_, _ = cN, dy
	cH = m.G0
	b = cH - 128
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	N = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	dz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	if l3 == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto x
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 91015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30434
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, P+123345, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	cG = m.G1
	Fn6319(m, cG+90982, 291, cG+2770)
	a = m.M
	L = 0
f:
	m.G0 = b + 128
	return L
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 91015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30434
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+123345, b+32)
	a = m.M
	goto d
aa:
	K = y + 2
	goto c
ab:
	K = y + 3
	goto c
g:
	aW = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[97])))
	av = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	c1 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c0, av, c1)
	a = m.M
	if B == 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		c = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	c = B
D:
	a0 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c5, aw, c6)
	a = m.M
	if C == 0 {
		goto ad
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		d = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 + 1
	d = C
E:
	da = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[100])))
	db = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a5 == 0 {
		goto ae
	}
	dc = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	j = dc
af:
	ax = 311
	a6 = 0
	if j != 0 {
		goto ag
	}
	a7 = 0
	l = d
	n = c
	o = a7
	p = a6
	q = a7
	r = ax
a:
	E = l
	S = n
	F = o
	G = p
	H = q
	I = 0
	J = r
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto F
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if G == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if I == 0 {
		w = J
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		w = J
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		w = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = J
b:
	ch = m.G1
	Fn6319(m, ch+90982, w, ch+2770)
	a = m.M
	A = 0
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		L = A
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		L = A
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		L = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = A
	goto f
H:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto ai
	}
	as = b + 64 + l2<<2
	aS = aR
	at = l2
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if cQ == 0 {
		K = at
		goto c
	}
	aT = at + 1
	aU = aS + -1
	if aU != 0 {
		as = as + 4
		aS = aU
		at = aT
		goto aj
	}
	au = aT
ai:
	if uint32(l2+-3) < 3 {
		goto g
	}
	x = b + 64 + au<<2
	y = au
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if cR == 0 {
		K = y
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cS != 0 {
		goto al
	}
	K = y + 1
	goto c
X:
	cO = m.G1
	cP = Fn6475(m, l3, aE, b+96, b+64, l2, O, cO+91015)
	a = m.M
	if cP < 0 {
		goto d
	}
	goto H
x:
	if l2 != 6 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto g
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cJ = m.G1
	cK = Fn6475(m, l3, aE, b+96, b+64, l2, O, cJ+91015)
	a = m.M
	if cK < 0 {
		goto d
	}
	if 5 < uint32(l2) {
		goto g
	}
	goto H
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto y
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	goto B
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	goto C
al:
	cT = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cT == 0 {
		goto aa
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cU == 0 {
		goto ab
	}
	aV = y + 4
	if aV != 6 {
		x = x + 16
		y = aV
		goto ak
	}
	goto g
ac:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto I
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aY, c3)
	a = m.M
	if c4 != 0 {
		goto ay
	}
	w = 310
	goto b
I:
	aZ = Fn6322(m, av)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto D
	}
	w = 310
	goto b
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	b4 = 0
	l = b4
	n = c
	o = b4
	p = b1
	q = b2
	r = b3
	goto a
K:
	b0 = 0
	b1 = b0
	b2 = b0
	b3 = 311
	goto J
ad:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto az
	}
	c7 = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a2, c8)
	a = m.M
	if c9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a3 = Fn6322(m, aw)
	a = m.M
	if a3 == 0 {
		goto K
	}
	d = a3
	goto E
ae:
	dd = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	j = dd
	goto af
ag:
	de = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[101])))
	df = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a9 == 0 {
		goto aA
	}
	dg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	s = dg
aB:
	if s != 0 {
		goto aC
	}
	l = d
	n = c
	o = j
	p = a6
	q = 0
	r = ax
	goto a
aA:
	dh = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	s = dh
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G43
	if di == dj {
		goto aD
	}
	z = d
	bg = b + 100
	t = 0
	bh = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	dk = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	if u == 0 {
		br = z
		bs = t
		bt = s
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bi + 1
aG:
	e = m.Env.PyObject_Vectorcall(m, z, bg, bh, u)
	a = m.M
	if t == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	if e != 0 {
		goto aH
	}
	aA = 0
	br = aA
	bs = aA
	bt = aA
aF:
	bu = 0
	E = br
	S = c
	F = bu
	G = bu
	H = bs
	I = bt
	J = ax
	goto ah
aD:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bc + 1
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd + 1
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	z = ay
	bg = b + 96
	t = az
	bh = 2
	goto aE
aH:
	dl = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[103])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bw == 0 {
		goto aK
	}
	dn = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, i, bv)
	a = m.M
	f = dn
aL:
	bx = 0
	if f != 0 {
		goto aM
	}
	b1 = e
	b2 = bx
	b3 = 312
	goto J
aK:
	do = m.Env.PyObject_GetAttr(m, i, bv)
	a = m.M
	f = do
	goto aL
aM:
	dp = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[104])))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bz == 0 {
		goto aN
	}
	dr = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	g = dr
aO:
	if g != 0 {
		goto aP
	}
	l = f
	n = c
	o = 0
	p = e
	q = bx
	r = 317
	goto a
aN:
	ds = m.Env.PyObject_GetAttr(m, i, by)
	a = m.M
	g = ds
	goto aO
aP:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G43
	if dt == du {
		goto aQ
	}
	k = c
	bE = b + 96 | 4
	h = 0
	bF = -2147483642
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	dv = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	if v == 0 {
		goto aS
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bG + 1
aT:
	Q = m.Env.PyObject_Vectorcall(m, k, bE, bF, v)
	a = m.M
	if h == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto U
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if Q != 0 {
		goto aU
	}
	w = 310
	goto b
aQ:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bA {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bA + 1
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB + 1
aW:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	k = aB
	bE = b + 96
	h = aC
	bF = 7
	goto aR
aS:
	R = 310
	D = 0
	if h == D {
		l = f
		n = k
		o = g
		p = e
		q = D
		r = R
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		l = f
		n = k
		o = g
		p = e
		q = D
		r = R
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		l = f
		n = k
		o = g
		p = e
		q = D
		r = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = f
	n = k
	o = g
	p = e
	q = D
	r = R
	goto a
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		A = bV
		goto G
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	A = bX
	goto G
}
func Fn6552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, cz, b, k, v, av, cA, cB, cC, aw, ac, cD, cE, g, ax, ay int32
	var az, cF, cG, cH, cI, aA, aB, aC, aD, aE, aF, I, cJ, ad, w, cK int32
	var aG, ae, aH, af, aI, cL, x, c, e, aJ, cM, ag, cN, J, aK, aL int32
	var cO, cP, cQ, ah, l, cR, cS, cT, cU, cV, cW, cX, cY, O, ai, aM int32
	var aN, aO, aP, n, aQ, h, aR, cZ, c0, c1, c2, p, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var P, bb, bc, aj, c3, c4, c5, c6, z, A, bd, be, q, F, Q, bf int32
	var bg, bh, bi, c7, B, r, c8, bj, c9, da, db, dc, dd, ak, bk, al int32
	var bl, de, bm, am, bn, df, dg, an, bo, d, bp, C, bq, br, dh, di int32
	var f, bs, bt, dj, dk, dl, dm, dn, bu, bv, bw, bx, D, by, do, dp int32
	var R, bz, bA, dq, bB, bC, bD, bE, S, bF, bG, bH, bI, T, bJ, bK int32
	var bL, U, bM, bN, bO, bP, bQ, bR, ao, ap, bS, bT, bU, bV, dr, ds int32
	var dt, du, i, G, bW, o, aq, dv, bX, bY, ar, bZ, K, b0, as, b1 int32
	var L, N, b2, b3, b4, b5, V, b6, b7, b8, b9, ca, cb, H, W, X int32
	var dw, dx, Y, cc, cd, ce, cf, cg, ch, at, s, t, ci, Z, cj, ck int32
	var cl, cm, cn, co, j, E, aa, cp, cq, cr, cs, ab, ct, cu, cv, cw int32
	var cx, cy, au int32
	_, _, _, _ = cC, c6, dt, dx
	u = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v != 0 {
		goto Y
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 75139
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, av+76954, b)
	a = m.M
	j = u
	E = 637
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	cv = m.G1
	Fn6319(m, cv+56507, E, cv+2770)
	a = m.M
	au = 0
E:
	m.G0 = b + 96
	return au
a:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		au = cw
		goto E
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	au = cy
	goto E
F:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
Z:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	g = m.Env.PyObject_VectorcallMethod(m, cE, b+48, int32(-2147483647), ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	az = 637
	if g == 0 {
		j = ac
		E = az
		goto b
	}
	cF = m.G31
	if g == cF {
		goto H
	}
	cG = m.G30
	if g == cG {
		goto H
	}
	cH = m.G5
	if g != cH {
		goto aa
	}
H:
	cI = m.G31
	aC = base.B2i32(g == cI)
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if aC == aF {
		goto a
	}
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ad = cJ
ac:
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	if w == 0 {
		goto ad
	}
	cK = m.G5
	if w != cK {
		goto ae
	}
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aG != 0 {
		ad = aG
		goto ac
	}
	ae = 0
	x = ae
	c = ae
	e = ae
af:
	aJ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[97])))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ag, cN)
	a = m.M
	if J == 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	l = J
ai:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if cS != 0 {
		goto aj
	}
	aj = cR + 56394
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	c3 = m.G1
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+76954, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = l
	A = 640
e:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		q = A
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		q = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
l:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == F {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(I)+88))
	c7 = m.G70
	if bi == bh {
		s = F
		t = q
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c7)))
	if B == r {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	if bj&67108864 == 0 {
		goto ak
	}
	c9 = Fn6484(m, B, r)
	a = m.M
	an = c9
K:
	if an == 0 {
		s = F
		t = q
		goto f
	}
n:
	bo = m.G1
	Fn6319(m, bo+56507, q, bo+2770)
	a = m.M
	Fn6478(m, I, b+92, b+88, b+84)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
al:
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if C != 0 {
		goto am
	}
	bU = 643
an:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 75139
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, bV+76954, b+16)
	a = m.M
	du = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i = du
	G = bU
d:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+92))
	o = *(*int32)(unsafe.Add(a, uint32(bW)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = aq
	if o == aq {
		goto ao
	}
	dv = m.G5
	if o != dv {
		goto ap
	}
ao:
	if o == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	b1 = 0
	L = b1
	N = b1
	b2 = aq
aq:
	Fn6478(m, i, b+80, b+76, b+72)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	if V == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if dw == H {
		goto M
	}
	dx = m.Env.PyException_SetTraceback(m, X, H)
	a = m.M
M:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = X
	if Y == 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	s = d
	t = G
f:
	ci = *(*int32)(unsafe.Add(a, uint32(I)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = x
	if Z == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if c == 0 {
		goto w
	}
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
	if e == 0 {
		j = s
		E = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		j = s
		E = t
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		j = s
		E = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = s
	E = t
	goto b
aa:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aB < aA {
		j = aA
		E = az
		goto b
	}
	aC = aB
	goto ab
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ar:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
as:
	cL = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	c = af
	e = cL
	goto af
at:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	P = 639
	if h == ba {
		z = n
		A = P
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		z = n
		A = P
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		z = n
		A = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = n
	A = P
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	q = 639
	goto l
ag:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto au
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aL, cP)
	a = m.M
	if cQ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	ah = Fn6322(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	if ah == 0 {
		goto c
	}
	l = ah
	goto ai
aj:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU == 0 {
		aj = cT + 86201
		goto J
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cW == 0 {
		aj = cV + 24175
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cY = m.G43
	if cX == cY {
		goto av
	}
	n = l
	aQ = b + 48 | 4
	h = 0
	aR = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	c2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	if p == 0 {
		goto at
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
ax:
	aT = m.Env.PyObject_Vectorcall(m, n, aQ, aR, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	if h == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto N
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto O
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		goto ay
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto P
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if c == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if x == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if e == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto a
	}
	goto F
av:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
az:
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto Q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	n = O
	aQ = b + 48
	h = ai
	aR = 2
	goto aw
ay:
	if y == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
ak:
	da = *(*int32)(unsafe.Add(a, uint32(B)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if -1 < db {
		goto g
	}
	if -1 < bj {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dc&1073741824 == 0 {
		goto g
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if dd&64 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if ak == 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bk < 1 {
		s = F
		t = q
		goto f
	}
	al = ak + 16
	bl = bk
aC:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if de == r {
		goto n
	}
	bm = bl + -1
	if bm == 0 {
		s = F
		t = q
		goto f
	}
	al = al + 4
	bl = bm
	goto aC
g:
	dg = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	an = dg
	goto K
aB:
	am = B
aD:
	if am == 0 {
		goto aE
	}
	bn = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bn != r {
		am = bn
		goto aD
	}
	goto n
aE:
	df = m.G14
	an = base.B2i32(r == df)
	goto K
am:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
aF:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	f = m.Env.PyObject_VectorcallMethod(m, di, b+48, int32(-2147483647), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if f == 0 {
		dj = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = dj
		G = 643
		goto d
	}
	dk = m.G31
	if f == dk {
		goto S
	}
	dl = m.G30
	if f == dl {
		goto S
	}
	dm = m.G5
	if f != dm {
		goto aG
	}
S:
	dn = m.G31
	bv = base.B2i32(f == dn)
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	if bv != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D != 0 {
		goto aI
	}
	bU = 644
	goto an
aJ:
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 643
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		i = ao
		G = ap
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		i = ao
		G = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = ao
	G = ap
	goto d
aG:
	bu = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bu < 0 {
		goto aJ
	}
	bv = bu
	goto aH
h:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto B
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	bL = *(*int32)(unsafe.Add(a, uint32(I)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = x
	if U == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if c == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto D
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e == 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR == 0 {
		goto F
	}
	goto a
aI:
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	R = m.Env.PyObject_VectorcallMethod(m, dp, b+48, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto W
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if R == 0 {
		dq = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = dq
		G = 644
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ + 1
aL:
	K = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if K != 0 {
		goto aM
	}
	as = 0
X:
	L = as
	N = ar
	b2 = o
	goto aq
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		as = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
	as = K
	goto X
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, y, cB, z, aA, S, aB, T, aC, U, aD, V, aE, W, aF int32
	var X, aG, Y, cC, cD, Z, aH, aa, aI, ab, aJ, ac, aK, ad, aL, ae int32
	var aM, A, cE, cF, cG, af, cH, cI, aN, ag, aO, ah, cJ, aP, aQ, ai int32
	var j, k, cK, cL, cM, cN, aR, cO, aS, aT, aU, aV, d, aj, c, cP int32
	var aW, cQ, cR, aX, aY, aZ, a0, a1, cS, a2, cT, cU, a3, a4, a5, a6 int32
	var cV, a7, cW, cX, a8, cY, a9, ak, g, cZ, al, ba, c0, p, am, bb int32
	var an, bc, bd, be, bf, q, bg, ao, ap, aq, c1, c2, ar, bh, c3, c4 int32
	var c5, c6, as, bi, bj, bk, c7, c8, r, bl, B, s, bm, bn, at, bo int32
	var c9, l, bp, bq, au, br, bs, bt, bu, av, h, bv, t, f, da, bw int32
	var db, bx, dc, dd, by, C, bz, bA, bB, bC, de, bD, df, dg, bE, dh int32
	var bF, di, bG, dj, dk, bH, dl, bI, dm, bJ, dn, do, bK, dp, bL, dq int32
	var bM, dr, ds, bN, bO, dt, aw, du, u, bP, bQ, dv, dw, dx, bR, bS int32
	var bT, bU, i, dy, dz, ax, ay, bV, bW, bX, bY, v, n, bZ, b0, D int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, e, ca, o, E, cb, cc, F int32
	var cd, ce, G, cf, cg, H, ch, ci, I, cj, ck, J, cl, cm, w, K int32
	var dA, dB, dC, L, cn, co, N, cp, cq, O, cr, cs, P, ct, cu, Q int32
	var cv, cw, R, cx, cy, cz, x int32
	var az, dD, dE, dF int64
	_, _ = cG, dC
	cA = m.G0
	b = cA - 128
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	y = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	dD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	if l3 == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto w
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, A+123345, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cq
	if cq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	cz = m.G1
	Fn6585(m, cz+100673, 101, cz+1532)
	a = m.M
	x = 0
f:
	m.G0 = b + 128
	return x
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30434
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, K+123345, b+32)
	a = m.M
	goto d
T:
	w = k + 2
	goto c
U:
	w = k + 3
	goto c
g:
	cO = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[115])))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if aW == 0 {
		goto V
	}
	cQ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, aj)
	a = m.M
	aX = cQ
W:
	aY = 0
	if aY <= aX {
		goto X
	}
	e = 109
a:
	ca = m.G1
	Fn6585(m, ca+100673, e, ca+1532)
	a = m.M
	o = aY
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		x = o
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		x = o
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		x = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = o
	goto f
D:
	aN = (2 - l2) & 3
	if aN == 0 {
		ai = l2
		goto Y
	}
	ag = b + 96 + l2<<2
	aO = aN
	ah = l2
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cJ == 0 {
		w = ah
		goto c
	}
	aP = ah + 1
	aQ = aO + -1
	if aQ != 0 {
		ag = ag + 4
		aO = aQ
		ah = aP
		goto Z
	}
	ai = aP
Y:
	if uint32(l2+-3) < 3 {
		goto g
	}
	j = b + 96 + ai<<2
	k = ai
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK == 0 {
		w = k
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cL != 0 {
		goto ab
	}
	w = k + 1
	goto c
Q:
	af = 0
	cH = m.G1
	cI = Fn6721(m, l3, aA, b+64, af, b+96, l2, z, cH+103078, af)
	a = m.M
	if cI < af {
		goto d
	}
	goto D
w:
	if l2 != 6 {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	goto g
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	Y = 0
	cC = m.G1
	cD = Fn6721(m, l3, aA, b+64, Y, b+96, l2, z, cC+103078, Y)
	a = m.M
	if cD < Y {
		goto d
	}
	if 5 < uint32(l2) {
		goto g
	}
	goto D
y:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto x
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto y
A:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto z
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto A
R:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto B
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cM == 0 {
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cN == 0 {
		goto U
	}
	aR = k + 4
	if aR != 6 {
		j = j + 16
		k = aR
		goto aa
	}
	goto g
V:
	cR = m.Env.PyObject_SetAttr(m, c, aS, aj)
	a = m.M
	aX = cR
	goto W
X:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[116])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[117])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if a2 == 0 {
		goto ao
	}
	cT = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, a0)
	a = m.M
	a3 = cT
ap:
	if 0 <= a3 {
		goto aq
	}
	e = 110
	goto a
ao:
	cU = m.Env.PyObject_SetAttr(m, c, a1, a0)
	a = m.M
	a3 = cU
	goto ap
aq:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[116])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[118])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if a7 == 0 {
		goto ar
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, a5)
	a = m.M
	a8 = cW
as:
	if 0 <= a8 {
		goto at
	}
	e = 111
	goto a
ar:
	cX = m.Env.PyObject_SetAttr(m, c, a6, a5)
	a = m.M
	a8 = cX
	goto as
at:
	cY = m.G5
	if d == cY {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
av:
	ak = 0
	g = m.Env.PyLong_FromLong(m, ak)
	a = m.M
	if g == ak {
		l = ak
		goto s
	}
	cZ = m.G5
	if g == cZ {
		goto E
	}
	al = 0
	if g == d {
		s = al
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G36
	if ba != c0 {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != am {
		goto ax
	}
	q = int32(uint32(p) >> 3)
ay:
	if q == 0 {
		s = al
		goto h
	}
	if q == 1 {
		goto az
	}
	bg = q<<2 + 8
	ao = q
	ap = g + bg
	aq = d + bg
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = c1 - c2
	if uint32(ao) < 2 {
		r = ar
		goto F
	}
	bh = -4
	if ar == 0 {
		ao = ao + -1
		ap = ap + bh
		aq = aq + bh
		goto aA
	}
	r = ar
F:
	if r == 0 {
		s = al
		goto h
	}
	if p&2 != 0 {
		goto aB
	}
	bl = r
aC:
	B = bl
t:
	s = base.B2i32(0 < B)
h:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if s == 0 {
		goto aD
	}
	at = 0
	bo = m.Env.PyLong_FromLong(m, at)
	a = m.M
	if bo == at {
		l = at
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	av = c9
	h = bo
aE:
	if 1073741823 < av {
		goto H
	}
	bv = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t <= 1073741823 {
		goto aF
	}
	f = h
b:
	da = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[119])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if bx == 0 {
		goto aG
	}
	dc = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, f)
	a = m.M
	by = dc
aH:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if by < 0 {
		goto aI
	}
	if 1073741823 < C {
		goto I
	}
	bz = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[116])))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[120])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bD == 0 {
		goto aJ
	}
	df = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, bB)
	a = m.M
	bE = df
aK:
	if 0 <= bE {
		goto aL
	}
	e = 113
	goto a
u:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G43
	if dy == dz {
		goto aM
	}
	v = i
	n = 0
	bZ = b + 68
	b0 = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	D = Fn6577(m, v, bZ, b0)
	a = m.M
	if n == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if D != 0 {
		goto aO
	}
	e = 117
	goto a
K:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = 112
	goto a
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt <= 1073741823 {
		goto aP
	}
	f = d
	goto b
s:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	au = 112
	if l == 0 {
		e = au
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		e = au
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs == 0 {
		bU = l
		goto K
	}
	e = au
	goto a
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = c7 - c8
	goto F
au:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		f = bi
		goto b
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	f = bk
	goto b
M:
	if 0 <= as {
		s = as
		goto h
	}
	l = g
	goto s
E:
	c5 = m.Env.PyObject_RichCompare(m, g, d, int32(4))
	a = m.M
	c6 = Fn6739(m, c5)
	a = m.M
	as = c6
	goto M
aw:
	c3 = m.G35
	if ba != c3 {
		goto E
	}
	c4 = Fn6738(m, g, d)
	a = m.M
	as = c4
	goto M
ax:
	bb = 3
	an = p & bb
	bc = am & bb
	if !(uint32(an) <= uint32(bc)) {
		B = -1
		goto t
	}
	if !(uint32(bc) <= uint32(an)) {
		B = 1
		goto t
	}
	bd = 3
	be = int32(uint32(p) >> (uint(bd) % 32))
	bf = (be - int32(uint32(am)>>(uint(bd)%32))) * (1 - an)
	if bf != 0 {
		B = bf
		goto t
	}
	q = be
	goto ay
aB:
	bl = 0 - r
	goto aC
aP:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	av = bu
	h = d
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	if t == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
aG:
	dd = m.Env.PyObject_SetAttr(m, c, bw, f)
	a = m.M
	by = dd
	goto aH
aI:
	bS = 112
	if 1073741823 < C {
		e = bS
		goto a
	}
	bT = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		e = bS
		goto a
	}
	bU = f
	goto K
aJ:
	dg = m.Env.PyObject_SetAttr(m, c, bC, bB)
	a = m.M
	bE = dg
	goto aK
aL:
	dh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[121])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bG == 0 {
		goto aQ
	}
	dj = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, aV)
	a = m.M
	bH = dj
aR:
	if 0 <= bH {
		goto aS
	}
	e = 114
	goto a
aQ:
	dk = m.Env.PyObject_SetAttr(m, c, bF, aV)
	a = m.M
	bH = dk
	goto aR
aS:
	dl = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[122])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if bJ == 0 {
		goto aT
	}
	dn = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, aU)
	a = m.M
	bK = dn
aU:
	if 0 <= bK {
		goto aV
	}
	e = 115
	goto a
aT:
	do = m.Env.PyObject_SetAttr(m, c, bI, aU)
	a = m.M
	bK = do
	goto aU
aV:
	dp = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[123])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bM == 0 {
		goto aW
	}
	dr = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, aT)
	a = m.M
	bN = dr
aX:
	if 0 <= bN {
		goto aY
	}
	e = 116
	goto a
aW:
	ds = m.Env.PyObject_SetAttr(m, c, bL, aT)
	a = m.M
	bN = ds
	goto aX
aY:
	bO = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
	aw = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[125])))
	du = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aw, du)
	a = m.M
	if u == 0 {
		goto aZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		i = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bP + 1
	i = u
	goto u
aZ:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto N
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bQ, dw)
	a = m.M
	if dx != 0 {
		goto a0
	}
	e = 117
	goto a
N:
	bR = Fn6588(m, aw)
	a = m.M
	if bR != 0 {
		i = bR
		goto u
	}
	e = 117
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aM:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bV + 1
a1:
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
a2:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	v = ax
	n = ay
	bZ = b + 64
	b0 = 3
	goto aN
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		o = b7
		goto C
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	o = b9
	goto C
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, n, R, S, ay, T, az, U, aA, V, aB, W, aC, X int32
	var aD, Y, aE, Z, aF, aa, aG, ab, ch, ci, aH, cj, aI, ck, aJ, i int32
	var aK, cl, aL, cm, aM, j, aN, cn, aO, co, aP, k, aQ, cp, aR, cq int32
	var aS, l, cr, ac, cs, ad, ct, ae, cu, af, cv, ag, aT, ah, aU, ai int32
	var aV, aj, aW, ak, aX, al, aY, am, aZ, an, a0, ao, a1, a2, cw, a3 int32
	var cx, a4, ap, a5, cy, a6, cz, a7, aq, a8, cA, a9, cB, ba, ar, bb int32
	var cC, bc, cD, bd, o, cE, be, bf, cF, cG, cH, d, e, f, g, bg int32
	var t, as, at, au, av, aw, bh, cI, bi, bj, u, cJ, cK, bk, bl, bm int32
	var bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw, cL, p, cM, cN, cO int32
	var cP, cQ, v, bx, by, q, bz, bA, bB, bC, bD, bE, h, w, bF, bG int32
	var x, bH, bI, y, bJ, bK, z, bL, bM, A, bN, bO, B, bP, bQ, C int32
	var bR, bS, D, bT, bU, E, bV, bW, r, F, cR, cS, cT, G, bX, bY int32
	var H, bZ, b0, I, b1, b2, J, b3, b4, K, b5, b6, L, b7, b8, N int32
	var b9, ca, O, cb, cc, P, cd, ce, cf, s int32
	var Q, cU, cV, cW, cX, cY int64
	_, _, _, _ = cE, cH, cJ, cT
	ax = 0
	cg = m.G0
	b = cg - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	n = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == ax {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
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
		goto F
	case 8:
		goto G
	case 9:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8094
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	cE = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto P
	}
	be = o + 6331
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l2 < 5 {
		goto R
	}
	bf = 9
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, o+123345, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if P == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cf = m.G1
	Fn8947(m, cf+8060, 1215, cf+967)
	a = m.M
	s = 0
d:
	m.G0 = b + 160
	return s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 8094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30434
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, F+123345, b+32)
	a = m.M
	goto f
a:
	bg = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[131])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[132])))
	if bh < 1 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cI != 72 {
		goto H
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132]))) = bj
	u = *(*int32)(unsafe.Add(a, uint32(bi+963908+bj<<2)+uint32(_consts[138])))
	base.MemoryFill(m, u, int32(0), int32(72))
	cJ = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
ac:
	cL = m.G2
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	v = Fn9271(m, cM, cL+5625, cN, c, cO, cP, cQ)
	a = m.M
	if v == 0 {
		q = c
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		h = v
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by == 0 {
		bD = c
		bE = v
		goto I
	}
	h = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		s = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		s = h
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = h
	goto d
x:
	switch l2 + -5 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto ad
	default:
		goto O
	}
y:
	ab = 0
	ch = m.G1
	ci = Fn9245(m, l3, l1+l2<<2, b+64, ab, b+112, l2, R, ch+8094, ab)
	a = m.M
	if ci < ab {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH != 0 {
		i = aH
		goto ae
	}
	cj = m.G30
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aI {
		goto af
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = aI + 1
af:
	aJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	i = aJ
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK != 0 {
		j = aK
		goto ag
	}
	cl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aL {
		goto ah
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL + 1
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	j = aM
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN != 0 {
		k = aN
		goto ai
	}
	cn = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aO {
		goto aj
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	k = aP
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ != 0 {
		l = aQ
		goto ak
	}
	cp = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aR {
		goto al
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aR + 1
al:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	l = aS
ak:
	if 4 < uint32(l2) {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cr != 0 {
		goto am
	}
	r = l2
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto F
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto G
am:
	ac = l2 + 1
	if ac == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if cs == 0 {
		r = ac
		goto b
	}
	ad = l2 + 2
	if ad == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+112+ad<<2)))
	if ct == 0 {
		r = ad
		goto b
	}
	ae = l2 + 3
	if ae == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+112+ae<<2)))
	if cu == 0 {
		r = ae
		goto b
	}
	af = l2 + 4
	if af == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if cv == 0 {
		r = af
		goto b
	}
	d = j
	e = i
	f = k
	g = l
	goto a
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 != 0 {
		ap = a2
		goto aB
	}
	cw = m.G30
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a3 {
		goto aC
	}
	cx = m.G30
	*(*int32)(unsafe.Add(a, uint32(cx))) = a3 + 1
aC:
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	ap = a4
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 != 0 {
		aq = a5
		goto aD
	}
	cy = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a6 {
		goto aE
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6 + 1
aE:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	aq = a7
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		ar = a8
		goto aF
	}
	cA = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < a9 {
		goto aG
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = a9 + 1
aG:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	ar = ba
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		d = aq
		e = ap
		f = ar
		g = bb
		goto a
	}
	cC = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bc {
		goto aH
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bc + 1
aH:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	d = aq
	e = ap
	f = ar
	g = bd
	goto a
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	goto J
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	goto K
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	goto L
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	goto M
P:
	be = o + 7301
	goto Q
R:
	bf = 5
	goto S
I:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = bE
	goto e
o:
	bz = m.G1
	Fn8947(m, bz+8060, 1215, bz+967)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		h = 0
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	bC = 0
	if bB != 0 {
		h = bC
		goto e
	}
	bD = q
	bE = bC
	goto I
H:
	cK = *(*int32)(unsafe.Add(a, uint32(t)+152))
	bk = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto T
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		q = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	q = bn
	goto o
}
func Fn10564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, ak, cq, U, V, al, W, am, cr, cs, an, ct, E, ao, X int32
	var cu, F, cv, cw, cx, G, ap, aq, H, ar, Y, Z, as, cy, I, at int32
	var p, cz, au, c, cA, av, cB, q, cC, aw, ax, ay, cD, cE, cF, J int32
	var az, aA, aB, cG, aC, aD, aE, cH, aa, cI, v, aF, aG, cJ, cK, cL int32
	var aH, f, cM, aI, cN, aJ, cO, cP, i, K, aK, cQ, cR, ab, ac, aL int32
	var aM, aN, aO, w, aP, r, aQ, aR, l, aS, aT, aU, aV, cS, aW, cT int32
	var aX, cU, cV, aY, aZ, a0, a1, cW, ad, cX, x, a2, a3, cY, cZ, c0 int32
	var a4, a5, a6, g, c1, a7, c2, a8, c3, c4, j, L, a9, c5, c6, ae int32
	var af, ba, bb, bc, bd, y, be, s, bf, bg, n, bh, bi, bj, bk, c7 int32
	var bl, c8, bm, c9, da, bn, bo, bp, bq, br, bs, db, bt, dc, dd, bu int32
	var bv, de, ag, df, z, bw, bx, dg, dh, di, by, bz, bA, h, dj, bB int32
	var dk, bC, dl, dm, k, N, bD, dn, do, ah, ai, bE, bF, bG, bH, A int32
	var bI, t, bJ, bK, o, bL, bM, bN, bO, dp, bP, dq, bQ, dr, ds, bR int32
	var bS, bT, dt, bU, du, bV, dv, dw, e, bW, bX, bY, dx, dy, O, bZ int32
	var aj, b0, b1, b2, b3, b4, b5, dz, dA, P, b6, b7, b8, b9, dB, ca int32
	var dC, cb, dD, dE, dF, dG, cc, cd, ce, cf, cg, ch, B, C, ci, cj int32
	var Q, R, d, ck, u, S, cl, cm, T, cn, co, D int32
	var dH int64
	_, _, _ = cx, cC, cF
	cp = m.G0
	b = cp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	dH = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103078
	cC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aw = q + 6331
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto S
	}
	ax = 2
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto U
	}
	ay = q + 30434
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, q+123345, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	aB = m.G1
	Fn10459(m, aB+102204, 45, aB+1804)
	a = m.M
	D = 0
c:
	m.G0 = b + 80
	return D
s:
	aD = 0
	if aD <= aC {
		goto W
	}
	d = 46
a:
	ck = m.G1
	Fn10459(m, ck+102204, d, ck+1804)
	a = m.M
	u = aD
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		D = u
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		D = u
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		D = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = u
	goto c
X:
	cG = m.Env.PyObject_SetAttr(m, c, au, p)
	a = m.M
	aC = cG
	goto s
d:
	cz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[142])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if av == 0 {
		goto X
	}
	cB = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, p)
	a = m.M
	aC = cB
	goto s
p:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto u
	case 1:
		goto Y
	default:
		goto P
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
q:
	cr = m.G1
	cs = Fn10565(m, l3, l1+l2<<2, b+56, b+72, l2, U, cr+103078)
	a = m.M
	if cs < 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		X = an
		goto Z
	}
	ct = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[141])))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	X = E
Z:
	if l2 != 0 {
		p = X
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cu != 0 {
		p = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, F+123345, b+32)
	a = m.M
	goto f
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto q
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto r
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if Y != 0 {
		p = Y
		goto d
	}
	cy = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	p = I
	goto d
Y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Y = H
	goto u
Q:
	aw = q + 7301
	goto R
S:
	ax = 1
	goto T
U:
	ay = q + 123923
	goto V
W:
	aE = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[143])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[144])))
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cH, aa, cI)
	a = m.M
	if v == 0 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
	f = v
v:
	cM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[145])))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aJ == 0 {
		goto ah
	}
	cO = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	i = cO
ai:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto aj
	}
	if 1073741823 < K {
		goto w
	}
	aK = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cR = m.G43
	if cQ == cR {
		goto ak
	}
	w = i
	aP = b + 60
	r = 0
	aQ = -2147483648
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	l = Fn10456(m, w, aP, aQ)
	a = m.M
	if r == aR {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if l != 0 {
		goto am
	}
	d = 49
	goto a
ag:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto y
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, aG, cK)
	a = m.M
	if cL != 0 {
		goto an
	}
	d = 49
	goto a
y:
	aH = Fn10462(m, aa)
	a = m.M
	if aH != 0 {
		f = aH
		goto v
	}
	d = 49
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ah:
	cP = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	i = cP
	goto ai
e:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto a
j:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		d = B
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		d = B
		goto a
	}
	Q = B
	R = C
	goto e
k:
	c1 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[145])))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if a8 == 0 {
		goto ao
	}
	c3 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, a7)
	a = m.M
	j = c3
ap:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto aq
	}
	if 1073741823 < L {
		goto z
	}
	a9 = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c6 = m.G43
	if c5 == c6 {
		goto ar
	}
	y = j
	be = b + 60
	s = 0
	bf = -2147483648
as:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	n = Fn10456(m, y, be, bf)
	a = m.M
	if s == bg {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if n != 0 {
		goto at
	}
	d = 51
	goto a
aj:
	if K <= 1073741823 {
		goto au
	}
	d = 49
	goto a
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
av:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	w = ab
	aP = b + 56
	r = ac
	aQ = 1
	goto al
am:
	cS = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[146])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if aX == 0 {
		goto ax
	}
	cU = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, l)
	a = m.M
	aY = cU
ay:
	if 0 <= aY {
		goto az
	}
	B = 49
	C = l
	goto j
ax:
	cV = m.Env.PyObject_SetAttr(m, c, aW, l)
	a = m.M
	aY = cV
	goto ay
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a1 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[143])))
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[144])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ad, cX)
	a = m.M
	if x == 0 {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		g = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	g = x
	goto k
aA:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto D
	}
	cY = m.G11
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, a3, cZ)
	a = m.M
	if c0 != 0 {
		goto aB
	}
	d = 51
	goto a
D:
	a4 = Fn10462(m, ad)
	a = m.M
	if a4 != 0 {
		g = a4
		goto k
	}
	d = 51
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
au:
	a5 = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	a6 = 49
	if a5 == 0 {
		Q = a6
		R = f
		goto e
	}
	d = a6
	goto a
ao:
	c4 = m.Env.PyObject_GetAttr(m, g, a7)
	a = m.M
	j = c4
	goto ap
m:
	dj = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[147])))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bC == 0 {
		goto aC
	}
	dl = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, h, bB)
	a = m.M
	k = dl
aD:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto aE
	}
	if 1073741823 < N {
		goto E
	}
	bD = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	do = m.G43
	if dn == do {
		goto aF
	}
	A = k
	bI = b + 60
	t = 0
	bJ = -2147483648
aG:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	o = Fn10456(m, A, bI, bJ)
	a = m.M
	if t == bK {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if o != 0 {
		goto aH
	}
	d = 53
	goto a
aq:
	if L <= 1073741823 {
		goto aI
	}
	d = 51
	goto a
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ba {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ba + 1
aJ:
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	y = ae
	be = b + 56
	s = af
	bf = 1
	goto as
at:
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[148])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bm == 0 {
		goto aL
	}
	c9 = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, n)
	a = m.M
	bn = c9
aM:
	if 0 <= bn {
		goto aN
	}
	B = 51
	C = n
	goto j
aL:
	da = m.Env.PyObject_SetAttr(m, c, bl, n)
	a = m.M
	bn = da
	goto aM
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[141])))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[149])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if bt == 0 {
		goto aO
	}
	dc = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, br)
	a = m.M
	bu = dc
aP:
	if 0 <= bu {
		goto aQ
	}
	d = 52
	goto a
aO:
	dd = m.Env.PyObject_SetAttr(m, c, bs, br)
	a = m.M
	bu = dd
	goto aP
aQ:
	bv = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[143])))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[150])))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, de, ag, df)
	a = m.M
	if z == 0 {
		goto aR
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		h = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
	h = z
	goto m
aR:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto I
	}
	dg = m.G11
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bx, dh)
	a = m.M
	if di != 0 {
		goto aS
	}
	d = 53
	goto a
I:
	by = Fn10462(m, ag)
	a = m.M
	if by != 0 {
		h = by
		goto m
	}
	d = 53
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aI:
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	bA = 51
	if bz == 0 {
		Q = bA
		R = g
		goto e
	}
	d = bA
	goto a
aC:
	dm = m.Env.PyObject_GetAttr(m, h, bB)
	a = m.M
	k = dm
	goto aD
aE:
	if N <= 1073741823 {
		goto aT
	}
	d = 53
	goto a
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	A = ah
	bI = b + 56
	t = ai
	bJ = 1
	goto aG
aH:
	dp = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[151])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bQ == 0 {
		goto aW
	}
	dr = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, o)
	a = m.M
	bR = dr
aX:
	if 0 <= bR {
		goto aY
	}
	B = 53
	C = o
	goto j
aW:
	ds = m.Env.PyObject_SetAttr(m, c, bP, o)
	a = m.M
	bR = ds
	goto aX
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	dt = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[151])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bV == 0 {
		goto aZ
	}
	dv = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	e = dv
a0:
	bW = 54
	if e == 0 {
		d = bW
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bX + 1
a1:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	O = m.Env.PyObject_VectorcallMethod(m, dy, b+56, int32(-2147483647), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto o
	}
	aj = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		b1 = aj
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0
a2:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if O == 0 {
		d = bW
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483646), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if P != 0 {
		goto a4
	}
	d = 55
	goto a
aZ:
	dw = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	e = dw
	goto a0
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	dB = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[154])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if cb == 0 {
		goto a5
	}
	dD = m.G30
	dE = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, dD)
	a = m.M
	cc = dE
a6:
	if 0 <= cc {
		goto a7
	}
	d = 56
	goto a
a5:
	dF = m.G30
	dG = m.Env.PyObject_SetAttr(m, c, ca, dF)
	a = m.M
	cc = dG
	goto a6
a7:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		u = cd
		goto t
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	u = cf
	goto t
aT:
	cg = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	ch = 53
	if cg != 0 {
		d = ch
		goto a
	}
	Q = ch
	R = h
	goto e
}
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, c, aM, cH, U, aN, ai, aO, aj, aP, cI, cJ, ak, aQ, al, aR int32
	var V, cK, cL, cM, cN, cO, aS, am, an, aT, cP, aU, aV, ao, q, r int32
	var cQ, cR, cS, cT, aW, j, n, aX, cU, aY, cV, aZ, cW, cX, o, p int32
	var ap, a0, a1, cY, a2, cZ, a3, c0, c1, a4, a5, a6, a7, a8, a9, ba int32
	var c2, bb, c3, bc, c4, c5, W, aq, bd, i, h, d, b, f, c6, c7 int32
	var c8, c9, be, bf, bg, bh, da, db, g, bi, bj, bk, bl, bm, bn, X int32
	var dc, dd, de, df, e, bo, bp, dg, ar, Y, dh, D, as, bq, at, br int32
	var bs, bt, bu, E, bv, bw, au, av, aw, di, dj, ax, bx, dk, dl, dm int32
	var dn, ay, do, dp, dq, dr, F, by, Z, bz, bA, ds, dt, bB, du, bC int32
	var bD, dv, dw, dx, dy, bE, bF, dz, dA, bG, dB, bH, dC, bI, dD, dE int32
	var dF, dG, dH, bJ, bK, az, dI, bL, bM, G, dJ, H, bN, bO, dK, dL int32
	var I, bP, bQ, bR, bS, bT, bU, aA, aB, bV, bW, bX, dM, dN, dO, dP int32
	var dQ, aC, bY, dR, J, bZ, b0, dS, b1, b2, dT, b3, dU, b4, b5, dV int32
	var aD, dW, b6, b7, dX, b8, dY, b9, dZ, ca, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, k, aE, aa, cb, cc, cd, ce, cf, cg, ch, ab int32
	var ci, cj, ck, aF, aG, aH, aI, aJ, aK, K, L, N, s, O, P, ac int32
	var cl, cm, t, u, v, w, x, y, cn, z, Q, l, A, B, C, co int32
	var cp, cq, cr, cs, ct, cu, cv, ad, cw, cx, ae, cy, cz, R, af, eb int32
	var ec, ed, ag, cA, cB, ah, cC, cD, cE, S, T int32
	var ee int64
	var cF, aL, ef float64
	_, _, _, _ = cM, dQ, d8, ed
	cG = m.G0
	c = cG - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	aM = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cH
	ee = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ee
	if l3 == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto C
	}
	aN = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto D
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + 41209
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V + 30434
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+123345, c+32)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah == 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto m
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	cE = m.G1
	Fn10781(m, cE+41160, 1134, cE+933)
	a = m.M
	S = 0
	T = c
g:
	m.G0 = T + 128
	return S
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ag == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af + 41209
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af + 30434
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, af+123345, c+64)
	a = m.M
	goto e
ac:
	R = q + 2
	goto b
ad:
	R = q + 3
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+112))
	n = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 1
ae:
	cU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[157])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aZ == 0 {
		goto af
	}
	cW = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, j, aY)
	a = m.M
	o = cW
ag:
	if o != 0 {
		goto ah
	}
	a6 = 1135
	a7 = 0
ai:
	a8 = 0
	K = a8
	L = a8
	N = n
	s = c
	O = a6
	P = a7
i:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+124))
	if ac == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	t = N
	u = s
	v = L
	w = O
	x = P
	y = K
c:
	cn = m.G1
	Fn10781(m, cn+41160, w, cn+933)
	a = m.M
	z = 0
	Q = t
	l = u
	A = v
	B = x
	C = y
E:
	if B == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if ad == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+116))
	if ae == 0 {
		S = z
		T = l
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		S = z
		T = l
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		S = z
		T = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = z
	T = l
	goto g
G:
	aS = (2 - l2) & 3
	if aS == 0 {
		ao = l2
		goto aj
	}
	am = l2
	an = c + 112 + l2<<2
	aT = aS
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP == 0 {
		R = am
		goto b
	}
	aU = am + 1
	aV = aT + -1
	if aV != 0 {
		am = aU
		an = an + 4
		aT = aV
		goto ak
	}
	ao = aU
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = ao
	r = c + 112 + ao<<2
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if cQ == 0 {
		R = q
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cR != 0 {
		goto am
	}
	R = q + 1
	goto b
Z:
	cN = m.G1
	cO = Fn10947(m, l3, aN, c+96, c+112, l2, U, cN+41209)
	a = m.M
	if cO < 0 {
		goto e
	}
	goto G
C:
	if l2 != 2 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = al
	goto h
D:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aj
	cI = m.G1
	cJ = Fn10947(m, l3, aN, c+96, c+112, l2, U, cI+41209)
	a = m.M
	if cJ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ai
	goto D
am:
	cS = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cS == 0 {
		goto ac
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cT == 0 {
		goto ad
	}
	aW = q + 4
	if aW != 2 {
		q = aW
		r = r + 16
		goto al
	}
	goto h
af:
	cX = m.Env.PyObject_GetAttr(m, j, aY)
	a = m.M
	o = cX
	goto ag
s:
	K = aK
	L = aH
	N = aF
	s = aG
	O = aI
	P = aJ
	goto i
H:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	aF = ce
	aG = cf
	aH = cg
	aI = ch
	aJ = cd
	aK = ci
	goto s
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[158])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bc == 0 {
		goto as
	}
	c4 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, j, bb)
	a = m.M
	W = c4
at:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = W
	if W != 0 {
		goto au
	}
	aq = 0
	t = n
	u = c
	v = aq
	w = 1136
	x = aq
	y = aq
	goto c
ah:
	p = Fn11068(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = p
	if p == 0 {
		ap = 0
		cd = ap
		ce = n
		cf = c
		cg = ap
		ch = 1135
		ab = o
		ci = ap
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cY = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[157])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if a3 == 0 {
		goto av
	}
	c0 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, j, a2, p)
	a = m.M
	a4 = c0
aw:
	a5 = 0
	if a5 <= a4 {
		goto ar
	}
	a6 = 1135
	a7 = a5
	goto ai
av:
	c1 = m.Env.PyObject_SetAttr(m, j, a2, p)
	a = m.M
	a4 = c1
	goto aw
as:
	c5 = m.Env.PyObject_GetAttr(m, j, bb)
	a = m.M
	W = c5
	goto at
au:
	bd = 0
	i = bd
	h = bd
	d = c
	b = n
	f = W
t:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	c6 = m.G31
	if b == c6 {
		goto L
	}
	c7 = m.G30
	if b == c7 {
		goto L
	}
	c8 = m.G5
	if b != c8 {
		goto ax
	}
L:
	c9 = m.G31
	bf = base.B2i32(b == c9)
ay:
	if bf != 0 {
		goto az
	}
	aA = h
	aB = i
aA:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		z = bV
		Q = b
		l = d
		A = aA
		B = f
		C = aB
		goto E
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	z = bX
	Q = b
	l = d
	A = aA
	B = f
	C = aB
	goto E
ax:
	be = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= be {
		bf = be
		goto ay
	}
	K = i
	L = h
	N = b
	s = d
	O = 1137
	P = f
	goto i
M:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cb {
		i = g
		h = e
		b = aa
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	if cc != 0 {
		i = g
		h = e
		b = aa
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	i = g
	h = e
	b = aa
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = b
	aa = b
	goto M
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 1
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = k
	if k != 0 {
		aa = k
		goto M
	}
	t = b
	u = d
	v = e
	w = 1141
	x = f
	y = g
	goto c
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = m.Env.PyLong_FromSsize_t(m, d9*(1-bZ&3)-b1)
	a = m.M
	k = ea
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	t = b
	u = d
	v = e
	w = 1141
	x = f
	y = g
	goto c
w:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+48))
	if b6 == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b7 == 0 {
		goto j
	}
	dX = m.G41
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	if dX != b8 {
		k = b8
		goto a
	}
	dY = m.G41
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < b9 {
		goto j
	}
	dZ = m.G41
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ca
	if ca != 0 {
		goto j
	}
	d0 = m.G41
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15661
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d2
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 96
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+123706, d+16)
	a = m.M
	goto v
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bZ) {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(b0) {
		goto N
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = dS * (1 - b0&3)
	if b1 != 0 {
		goto aB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= b2 {
		goto d
	}
	aE = b2
	goto u
aD:
	bY = b + 4
	dR = m.G5
	if e == dR {
		aD = bY
		goto w
	}
	J = bY
	goto k
x:
	cd = f
	ce = b
	cf = d
	cg = e
	ch = aC
	ab = f
	ci = g
	goto H
O:
	dM = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	dN = m.G1
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+81690, d)
	a = m.M
	aC = 1143
	goto x
az:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bh
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f
	g = m.Env.PyObject_VectorcallMethod(m, db, d+96, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	if g == 0 {
		K = i
		L = h
		N = b
		s = d
		O = 1138
		P = f
		goto i
	}
	if i == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	bm = 1139
	bn = m.Env.PyObject_Size(m, g)
	a = m.M
	if bn == -1 {
		t = b
		u = d
		v = h
		w = bm
		x = f
		y = g
		goto c
	}
	X = m.Env.PyLong_FromSsize_t(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = X
	if X == 0 {
		t = b
		u = d
		v = h
		w = bm
		x = f
		y = g
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dd = m.G36
	if dc == dd {
		e = X
		goto Q
	}
	de = Fn11069(m, d+124)
	a = m.M
	if 0 <= de {
		goto aF
	}
	K = g
	L = h
	N = b
	s = d
	O = 1139
	P = f
	goto i
Q:
	if h == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	dg = m.G5
	if e == dg {
		goto R
	}
	ar = b + 4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == b {
		goto aG
	}
	dh = m.G36
	if Y != dh {
		goto aH
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != as {
		goto aI
	}
	E = int32(uint32(D) >> 3)
aJ:
	if E == 0 {
		J = ar
		goto k
	}
	if E == 1 {
		goto aK
	}
	bv = E << 2
	bw = 8
	au = E
	av = e + bv + bw
	aw = b + bv + bw
aL:
	di = *(*int32)(unsafe.Add(a, uint32(av)))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = di - dj
	if uint32(au) < 2 {
		F = ax
		goto S
	}
	bx = -4
	if ax == 0 {
		au = au + -1
		av = av + bx
		aw = aw + bx
		goto aL
	}
	F = ax
S:
	if F == 0 {
		J = ar
		goto k
	}
	if D&2 != 0 {
		goto aM
	}
	by = F
aN:
	Z = by
A:
	bz = base.B2i32(Z < 1)
aO:
	if bz == 0 {
		goto aP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = m.G35
	if bA != ds {
		goto aQ
	}
	dt = m.G5
	if e == dt {
		goto aR
	}
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bB) {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = du * (1 - bB&3)
	if bC != 0 {
		goto aU
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD < 1073741824 {
		aE = bD
		goto u
	}
	goto d
aF:
	df = *(*int32)(unsafe.Add(a, uint32(d)+124))
	e = df
	goto Q
aP:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if az == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if dI == 0 {
		goto O
	}
	bL = 1143
	bM = m.G5
	G = m.Env.PySlice_New(m, b, bM, bM)
	a = m.M
	if G == 0 {
		aC = bL
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	H = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	if H == 0 {
		aC = bL
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = H
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = f
	I = m.Env.PyObject_VectorcallMethod(m, dL, d+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = I
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	if I != 0 {
		goto aW
	}
	aF = b
	aG = d
	aH = e
	aI = 1143
	aJ = f
	aK = g
	goto s
W:
	dH = m.Env.PyNumber_InPlaceSubtract(m, b, e)
	a = m.M
	k = dH
	goto a
aQ:
	dG = m.G36
	if bA == dG {
		goto aD
	}
	goto W
aR:
	dx = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dy)+48))
	if bE == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto l
	}
	dz = m.G41
	dA = m.G5
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, dA)
	a = m.M
	if dz != bG {
		k = bG
		goto a
	}
	dB = m.G41
	bH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bH {
		goto l
	}
	dC = m.G41
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = bI
	if bI != 0 {
		goto l
	}
	dD = m.G41
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
l:
	dE = m.G1
	dF = m.G5
	Fn10953(m, b, dF, dE+123300, 1)
	a = m.M
	goto v
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = dq - dr
	goto S
aG:
	do = m.G35
	if Y == do {
		goto aS
	}
	dp = m.G36
	if Y == dp {
		J = ar
		goto k
	}
	goto W
X:
	if 0 <= ay {
		bz = ay
		goto aO
	}
	aF = b
	aG = d
	aH = e
	aI = 1140
	aJ = f
	aK = g
	goto s
R:
	dm = m.Env.PyObject_RichCompare(m, e, b, int32(1))
	a = m.M
	dn = Fn10977(m, dm)
	a = m.M
	ay = dn
	goto X
aH:
	dk = m.G35
	if Y != dk {
		goto R
	}
	dl = Fn11070(m, e, b)
	a = m.M
	ay = dl
	goto X
aI:
	bq = 3
	at = D & bq
	br = as & bq
	if !(uint32(at) <= uint32(br)) {
		Z = -1
		goto A
	}
	if !(uint32(br) <= uint32(at)) {
		Z = 1
		goto A
	}
	bs = 3
	bt = int32(uint32(D) >> (uint(bs) % 32))
	bu = (bt - int32(uint32(as)>>(uint(bs)%32))) * (1 - at)
	if bu != 0 {
		Z = bu
		goto A
	}
	E = bt
	goto aJ
aM:
	by = 0 - F
	goto aN
B:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dw = m.Env.PyFloat_FromDouble(m, base.F64_sub(ef, aL))
	a = m.M
	k = dw
	goto a
aT:
	cF = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(cF, float64(-1)) != 0 {
		aL = cF
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto v
	}
	aL = float64(-1)
	goto B
aU:
	aL = base.F64_convert_i32_s(bC)
	goto B
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	aA = e
	aB = g
	goto aA
N:
	dU = m.G36
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	if b4 == 0 {
		aD = J
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		aD = J
		goto w
	}
	dV = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	k = dV
	goto a
aC:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dT&1 == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b3 < 1073741824 {
		aE = b3
		goto u
	}
	goto d
	goto d
}
func Fn11499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, cB, b, d, cC, cD, av, cE, cF, cG, cH, aw, Z, cI, ax, cJ int32
	var cK, p, ay, az, cL, g, H, cM, cN, cO, aA, aB, aC, aD, cP, cQ int32
	var aE, aF, aG, aH, cR, aI, aa, cS, aJ, cT, cU, q, aK, aL, cV, h int32
	var I, aM, cW, cX, aN, aO, aP, aQ, cY, cZ, aR, aS, aT, aU, c0, aV int32
	var ab, c1, aW, c2, c3, r, aX, aY, c4, i, J, aZ, c5, c6, a0, a1 int32
	var a2, a3, c7, c8, a4, a5, a6, a7, a8, c9, ac, da, v, a9, ba, db int32
	var dc, dd, bb, bc, j, de, bd, df, be, dg, dh, k, bf, bg, bh, di int32
	var dj, ad, ae, bi, bj, bk, bl, w, s, bm, bn, dk, bo, x, bp, bq int32
	var br, bs, bt, bu, bv, bw, dl, K, bx, by, e, bz, dm, dn, bA, bB int32
	var L, bC, do, af, N, bD, dp, bE, ag, bF, bG, y, dq, dr, ds, dt int32
	var bH, bI, du, dv, dw, O, bJ, P, bK, ah, bL, ai, bM, bN, bO, z int32
	var A, B, bP, bQ, f, bR, bS, dx, bT, dy, Q, o, dz, t, dA, C int32
	var dB, dC, bU, bV, bW, bX, bY, bZ, D, E, F, aj, b0, b1, ak, b2 int32
	var b3, al, b4, b5, u, b6, b7, dD, dE, G, b8, b9, ca, cb, cc, cd int32
	var am, ce, cf, R, S, cg, ch, an, ci, dF, cj, ao, ck, dG, cl, ap int32
	var aq, T, cm, cn, dH, dI, dJ, dK, dL, co, ar, as, U, cp, cq, V int32
	var W, X, cr, cs, l, n, ct, cu, Y, cv, cw, at, cx, cy, c, dM int32
	var cz, dN, cA int32
	var dO int64
	_, _, _ = dt, dw, dL
	au = 0
	cB = m.G0
	b = cB - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cC {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		cA = au
	}
X:
	m.G0 = b + 80
	return cA
e:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cA = dN
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11344(m, l0)
	a = m.M
	goto e
a:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		goto f
	}
	cz = m.G1
	Fn11484(m)
	a = m.M
	Fn11333(m, cz+71989, c, cz+1119)
	a = m.M
	goto f
c:
	at = 201
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		c = at
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		c = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = at
	goto a
b:
	if l == 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto g
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	Y = 201
	if n == 0 {
		c = Y
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		c = Y
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = Y
	goto a
n:
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		l = W
		n = X
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		l = W
		n = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = W
	n = X
	goto b
o:
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if ar == 0 {
		l = o
		n = as
		goto b
	}
	V = ar
	W = o
	X = as
	goto n
h:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	dH = Fn11501(m)
	a = m.M
	if dH != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	dI = m.G1
	dJ = m.G25
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+59554, b+32)
	a = m.M
Y:
	co = 0
	if T != 0 {
		ar = co
		as = co
		U = T
		goto o
	}
	l = o
	n = 0
	goto b
Z:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ci {
		cj = an
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ci + 1
	dF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = dF
aa:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cj
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ck {
		cl = ao
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ck + 1
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = dG
ab:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
ac:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
r:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto Z
	}
	c = 203
	goto a
j:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G21
	if bz == dm {
		goto ad
	}
	dn = m.G20
	if bz != dn {
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA != 3 {
		y = bA
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		af = bB
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = do
af:
	N = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		bE = af
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = dp
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bF <= 1073741823 {
		ai = ag
		bM = L
		bN = N
		bO = bF
		goto t
	}
	z = ag
	A = L
	B = N
u:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		D = z
		E = A
		F = B
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		bW = e
		bX = z
		bY = A
		bZ = B
		goto v
	}
	D = z
	E = A
	F = B
d:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b6 + 1
ah:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	G = m.Env.PyObject_VectorcallMethod(m, dE, b+48, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	ca = 202
	if G == 0 {
		c = ca
		goto a
	}
	cb = Fn11483(m, l0, G, b+76)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if cb == 1 {
		goto ac
	}
	if cb != 0 {
		c = ca
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto r
k:
	de = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[167])))
	df = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if be == 0 {
		goto ai
	}
	dg = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	k = dg
aj:
	if k != 0 {
		goto ak
	}
	bf = 0
	V = j
	W = bf
	X = bf
	goto n
W:
	if l2 != 0 {
		goto r
	}
	c = 202
	goto a
V:
	if l2 != 0 {
		goto al
	}
	c = 201
	goto a
U:
	cD = m.G5
	if l2 == cD {
		goto am
	}
	av = 188
	if l2 == 0 {
		c = av
		goto a
	}
	cE = m.G1
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+78268)
	a = m.M
	c = av
	goto a
am:
	cH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[161])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if ax == 0 {
		goto an
	}
	cJ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, Z, aw)
	a = m.M
	p = cJ
ao:
	if p != 0 {
		goto ap
	}
	c = 189
	goto a
an:
	cK = m.Env.PyObject_GetAttr(m, Z, aw)
	a = m.M
	p = cK
	goto ao
ap:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cL = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == cL {
		goto aq
	}
	if 1073741823 < H {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aA = m.Env.PyObject_VectorcallMethod(m, cO, b+48, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if aA != 0 {
		aH = aA
		goto E
	}
	c = 190
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aH
	cR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[163])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aJ == 0 {
		goto as
	}
	cT = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aa, aI)
	a = m.M
	q = cT
at:
	if q != 0 {
		goto au
	}
	c = 193
	goto a
aq:
	if 1073741823 < H {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
av:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, cQ, b+48, int32(-2147483647), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto F
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if aE != 0 {
		aH = aE
		goto E
	}
	c = 192
	goto a
as:
	cU = m.Env.PyObject_GetAttr(m, aa, aI)
	a = m.M
	q = cU
	goto at
au:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto G
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	cV = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == cV {
		goto aw
	}
	if 1073741823 < I {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
ax:
	aM = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	aN = m.Env.PyObject_VectorcallMethod(m, cX, b+48, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if aN != 0 {
		aU = aN
		goto I
	}
	c = 194
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU
	c0 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[164])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aW == 0 {
		goto ay
	}
	c2 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ab, aV)
	a = m.M
	r = c2
az:
	if r != 0 {
		goto aA
	}
	c = 197
	goto a
aw:
	if 1073741823 < I {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
aB:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	aR = m.Env.PyObject_VectorcallMethod(m, cZ, b+48, int32(-2147483647), aQ)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if aR != 0 {
		aU = aR
		goto I
	}
	c = 196
	goto a
ay:
	c3 = m.Env.PyObject_GetAttr(m, ab, aV)
	a = m.M
	r = c3
	goto az
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	c4 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == c4 {
		goto aC
	}
	if 1073741823 < J {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
aD:
	aZ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	a0 = m.Env.PyObject_VectorcallMethod(m, c6, b+48, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if a0 != 0 {
		a7 = a0
		goto M
	}
	c = 198
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a7
	a8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[165])))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[166])))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ac, da)
	a = m.M
	if v == 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		j = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	j = v
	goto k
aC:
	if 1073741823 < J {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
aF:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	a4 = m.Env.PyObject_VectorcallMethod(m, c8, b+48, int32(-2147483647), a3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto N
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if a4 != 0 {
		a7 = a4
		goto M
	}
	c = 200
	goto a
aE:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto O
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, ba, dc)
	a = m.M
	if dd != 0 {
		goto aG
	}
	c = 201
	goto a
O:
	bb = Fn11336(m, ac)
	a = m.M
	if bb != 0 {
		j = bb
		goto k
	}
	c = 201
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
al:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bc {
		e = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc + 1
	e = l2
	goto j
ai:
	dh = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	k = dh
	goto aj
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = m.G43
	if di == dj {
		goto aH
	}
	w = k
	s = 0
	bm = b + 48 | 4
	bn = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	dO = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = dO
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	bo = 0
	x = Fn11330(m, w, bm, bn, bo)
	a = m.M
	if s == bo {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bt = 201
	if x == 0 {
		c = bt
		goto a
	}
	bu = Fn11483(m, l0, x, b+76)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if bu == 1 {
		goto aJ
	}
	if bu != 0 {
		c = bt
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e = dl
	goto j
aH:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	w = ad
	s = ae
	bm = b + 48
	bn = 4
	goto aI
aJ:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
v:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	D = bX
	E = bY
	F = bZ
	goto d
ae:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	dx = m.G1
	bT = 0
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	o = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aM
	}
	ap = dx + 30434
	aq = 0
	T = bT
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO + 1
	z = ai
	A = bM
	B = bN
	goto u
aN:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
aO:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
aP:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= bL {
		z = ah
		A = O
		B = P
		goto u
	}
	ai = ah
	bM = O
	bN = P
	bO = bL
	goto t
s:
	if y < 4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dq = m.G1
	dr = m.G25
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, dq+123429, b)
	a = m.M
	goto c
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG == 3 {
		goto aN
	}
	y = bG
	goto s
aQ:
	if y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bH = m.G1
	if y == 1 {
		goto aR
	}
	bI = 30434
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	du = m.G25
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bH+59554, b+16)
	a = m.M
	goto c
aR:
	bI = 123923
	goto aS
aM:
	dz = m.G1
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if t == 0 {
		ap = dz + 123923
		aq = 1
		T = bT
		goto h
	}
	dA = m.G1
	C = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		ap = dA + 30434
		aq = 2
		T = t
		goto h
	}
	dB = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dC = Fn11500(m, dB, 3)
	a = m.M
	if !(0 <= dC) {
		ar = C
		as = f
		U = t
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		D = C
		E = o
		F = t
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		D = C
		E = o
		F = t
		goto d
	}
	bW = f
	bX = C
	bY = o
	bZ = t
	goto v
}
func Fn12323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cz, b, cA, ad, ae, aE, cB, cC, t, N, cD, cE, cF, O, aF int32
	var c, n, cG, aG, cH, aH, cI, P, cJ, cK, cL, aI, aJ, cM, j, cN int32
	var cO, cP, cQ, aK, aL, aM, aN, aO, aP, cR, cS, E, aQ, aR, aS, af int32
	var cT, aT, cU, aU, cV, cW, u, aV, aW, aX, aY, aZ, a0, cX, a1, cY int32
	var a2, cZ, c0, c1, c2, a3, v, c3, ag, w, c4, a4, ah, a5, ai, a6 int32
	var c5, x, o, p, c6, a7, c7, a8, c8, c9, k, a9, ba, da, db, Q int32
	var bb, aj, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, H, bn, dc int32
	var e, dd, y, de, l, df, dg, dh, I, ak, al, bo, bp, am, an, bq int32
	var ao, di, ap, br, dj, bs, aq, bt, ar, as, bu, bv, at, bw, dk, g int32
	var R, dl, dm, bx, by, bz, F, S, T, dn, do, U, bA, bB, bC, bD int32
	var bE, bF, au, bG, dp, bH, r, q, dq, bI, dr, ds, dt, du, dv, bJ int32
	var av, bK, aw, ax, bL, bM, ay, bN, dw, J, bO, dx, az, bP, h, bQ int32
	var dy, bR, dz, bS, dA, dB, d, bT, f, bU, bV, bW, dC, dD, dE, bX int32
	var dF, dG, dH, aA, dI, dJ, dK, dL, bY, dM, bZ, dN, dO, z, dP, dQ int32
	var dR, b0, b1, dS, dT, V, b2, b3, b4, b5, b6, b7, aB, b8, b9, ca int32
	var cb, dU, cc, cd, dV, dW, ce, dX, dY, s, A, B, C, W, G, cf int32
	var cg, dZ, d0, d1, d2, d3, d4, D, ch, X, ci, cj, ck, cl, cm, cn int32
	var i, Y, co, cp, K, Z, cq, cr, aa, cs, ct, cu, aC, cv, ab, ac int32
	var cw, cx, cy, L int32
	var d5 int64
	_, _, _ = cF, cL, do
	aD = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cA = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == aD {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 54073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 123923
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, P+123345, b)
	a = m.M
e:
	cy = m.G1
	Fn12236(m, cy+54036, 297, cy+874)
	a = m.M
	L = 0
g:
	m.G0 = b + 112
	return L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	if j != 0 {
		goto V
	}
	K = 298
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	cu = m.G1
	Fn12236(m, cu+54036, K, cu+874)
	a = m.M
	aC = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cv == aC {
		L = aC
		goto g
	}
	ab = aC
	ac = cv
W:
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		L = ab
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		L = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = ab
	goto g
X:
	cM = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = cM
	goto A
Y:
	if t == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	cG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[174])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aH == n {
		goto X
	}
	cI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cI
	goto A
y:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	c = O
	goto m
z:
	cB = m.G1
	cC = Fn12277(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cB+54073)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cC < 0 {
		goto Y
	}
	if l2 != 0 {
		c = t
		goto m
	}
	if t != 0 {
		c = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 54073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 123923
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, N+123345, b+32)
	a = m.M
	goto e
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto z
V:
	cN = m.G31
	if j == cN {
		goto B
	}
	cO = m.G30
	if j == cO {
		goto B
	}
	cP = m.G5
	if j != cP {
		goto ab
	}
B:
	cQ = m.G31
	aL = base.B2i32(j == cQ)
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aL == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ad:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	af = 299
	if E == aS {
		i = af
		goto b
	}
	cT = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[176])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aU == 0 {
		goto ae
	}
	cV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	u = cV
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if u == 0 {
		i = af
		goto b
	}
	aV = Fn12309(m, E, u)
	a = m.M
	if aV < 0 {
		i = af
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if aV == a0 {
		goto c
	}
	cX = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[174])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if a2 == 0 {
		goto ag
	}
	cZ = m.G30
	c0 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cZ)
	a = m.M
	a3 = c0
ah:
	if 0 <= a3 {
		goto ai
	}
	i = 300
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		K = i
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		K = i
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		K = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	K = i
	goto h
ab:
	aK = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aK {
		aL = aK
		goto ac
	}
	i = 298
	goto b
i:
	ch = *(*int32)(unsafe.Add(a, uint32(v)+92))
	X = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = x
	if X == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		i = D
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		i = D
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		i = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = D
	goto b
d:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	Fn12222(m, s)
	a = m.M
	Fn12222(m, s)
	a = m.M
	Fn12222(m, B)
	a = m.M
	Fn12222(m, C)
	a = m.M
	Fn12315(m, W, b+84, b+80, b+76)
	a = m.M
	Fn12311(m, W, b+96, b+92, b+88)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto G
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12314(m, W, dZ, d0, d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12312(m, W, d2, d3, d4)
	a = m.M
	D = A
	goto i
c:
	dW = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ce {
		goto aj
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = ce + 1
aj:
	dY = m.G5
	ab = dY
	ac = c
	goto W
ae:
	cW = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	u = cW
	goto af
ag:
	c1 = m.G30
	c2 = m.Env.PyObject_SetAttr(m, c, a1, c1)
	a = m.M
	a3 = c2
	goto ah
ai:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ag = c3
ak:
	w = *(*int32)(unsafe.Add(a, uint32(ag)))
	if w == 0 {
		goto al
	}
	c4 = m.G5
	if w != c4 {
		goto am
	}
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a4 != 0 {
		ag = a4
		goto ak
	}
	ah = 0
	x = ah
	o = ah
	p = ah
an:
	c6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[177])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a8 == 0 {
		goto ao
	}
	c8 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	k = c8
ap:
	if k == 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
aq:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	Q = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto p
	}
	aj = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bd = aj
as:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if Q == 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	if o == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if p == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
au:
	c5 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	o = ai
	p = c5
	goto an
ao:
	c9 = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	k = c9
	goto ap
H:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bn = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bn == H {
		e = H
		goto av
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	e = dc
av:
	dd = m.G74
	y = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = m.G75
	if e == y {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(de)))
	if e == l {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if -1 < dg {
		goto J
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dh&64 == 0 {
		goto J
	}
	if y == 0 {
		goto aw
	}
	I = 1
	if e == y {
		g = I
		goto a
	}
	if e == l {
		g = I
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ak != 0 {
		goto ax
	}
	al = e
ay:
	if al == 0 {
		goto az
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al)+128))
	if bo != y {
		al = bo
		goto ay
	}
	g = I
a:
	R = g
t:
	bx = R
aA:
	if bx == 0 {
		goto aB
	}
s:
	by = m.G1
	Fn12236(m, by+54036, 302, by+874)
	a = m.M
	Fn12311(m, v, b+104, b+100, b+108)
	a = m.M
	bz = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto K
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if dn == F {
		goto K
	}
	do = m.Env.PyException_SetTraceback(m, T, F)
	a = m.M
K:
	U = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	*(*int32)(unsafe.Add(a, uint32(bz)+88)) = T
	if U == 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if S == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	D = 304
	goto i
ar:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc
	goto as
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+88))
	dp = m.G70
	bH = 302
	if bG == 0 {
		D = bH
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	q = *(*int32)(unsafe.Add(a, uint32(dp)))
	if r == q {
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dq)+84))
	if bI&67108864 == 0 {
		goto aD
	}
	dr = Fn12320(m, r, q)
	a = m.M
	az = dr
L:
	if az == 0 {
		D = bH
		goto i
	}
aC:
	bP = m.G1
	Fn12236(m, bP+54036, 302, bP+874)
	a = m.M
	Fn12311(m, v, b+108, b+100, b+104)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
aE:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[179])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bS == 0 {
		goto aF
	}
	dA = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	d = dA
aG:
	if d == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
aH:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aI
	}
	bU = 0
	s = d
	A = 307
	B = bU
	C = bU
	goto d
J:
	dl = m.Env.PyErr_GivenExceptionMatches(m, e, y)
	a = m.M
	if dl != 0 {
		goto s
	}
	dm = m.Env.PyErr_GivenExceptionMatches(m, e, l)
	a = m.M
	bx = dm
	goto aA
aw:
	bs = 1
	if e == l {
		g = bs
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aq == 0 {
		goto aJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 1 <= bt {
		goto aK
	}
	R = 0
	goto t
az:
	di = m.G14
	if y == di {
		g = I
		goto a
	}
	ap = e
aL:
	if ap == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	if br != l {
		ap = br
		goto aL
	}
	g = I
	goto a
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if !(1 <= bp) {
		R = 0
		goto t
	}
	am = ak + 16
	an = bp + -1
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = base.B2i32(bq == y) | base.B2i32(bq == l)
	if ao != 0 {
		g = ao
		goto a
	}
	if an != 0 {
		am = am + 4
		an = an + -1
		goto aN
	}
	g = ao
	goto a
aM:
	dj = m.G14
	R = base.B2i32(l == dj)
	goto t
aJ:
	at = e
aO:
	if at == 0 {
		goto aP
	}
	bw = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bw != l {
		at = bw
		goto aO
	}
	g = bs
	goto a
aK:
	ar = aq + 16
	as = bt + -1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	bv = base.B2i32(bu == l)
	if bu == l {
		g = bv
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aQ
	}
	g = bv
	goto a
aP:
	dk = m.G14
	g = base.B2i32(l == dk)
	goto a
aD:
	ds = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if -1 < dt {
		goto j
	}
	if -1 < bI {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if du&1073741824 == 0 {
		goto j
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if dv&64 == 0 {
		goto j
	}
	bJ = 1
	if r == q {
		J = bJ
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if av == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bK {
		goto aS
	}
	bO = 0
aT:
	az = bO
	goto L
j:
	dx = m.Env.PyErr_GivenExceptionMatches(m, r, q)
	a = m.M
	az = dx
	goto L
f:
	bO = J
	goto aT
aR:
	ay = r
aU:
	if ay == 0 {
		goto aV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bN != q {
		ay = bN
		goto aU
	}
	J = bJ
	goto f
aS:
	aw = av + 16
	ax = bK + -1
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	bM = base.B2i32(bL == q)
	if bL == q {
		J = bM
		goto f
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aW
	}
	J = bM
	goto f
aV:
	dw = m.G14
	J = base.B2i32(q == dw)
	goto f
aF:
	dB = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	d = dB
	goto aG
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12222(m, dU)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12222(m, dV)
	a = m.M
	Fn12314(m, v, o, x, p)
	a = m.M
	goto c
x:
	aB = 0
	s = aB
	A = 306
	B = aB
	C = aB
	goto d
aI:
	bV = 0
	bW = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[180])))
	dD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[181])))
	dE = m.Env.PyDict_SetItem(m, f, dC, dD)
	a = m.M
	if !(bV <= dE) {
		s = d
		A = 307
		B = f
		C = bV
		goto d
	}
	bX = 0
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[182])))
	dH = m.Env.PyDict_SetItem(m, f, dG, h)
	a = m.M
	if !(bX <= dH) {
		s = d
		A = 307
		B = f
		C = bX
		goto d
	}
	aA = 0
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[183])))
	dK = m.Env.PyDict_SetItem(m, f, dJ, c)
	a = m.M
	if !(aA <= dK) {
		s = d
		A = 307
		B = f
		C = aA
		goto d
	}
	dL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[177])))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bZ == 0 {
		goto aY
	}
	dN = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	z = dN
aZ:
	if z != 0 {
		goto a0
	}
	s = d
	A = 310
	B = f
	C = aA
	goto d
aY:
	dO = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	z = dO
	goto aZ
a0:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[184])))
	dR = m.Env.PyDict_SetItem(m, f, dQ, z)
	a = m.M
	if !(0 <= dR) {
		s = d
		A = 307
		B = f
		C = z
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	V = m.Env.PyObject_VectorcallMethod(m, dT, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if V != 0 {
		goto aX
	}
	goto x
	goto x
}
func Fn12774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, b, ao, cN, ap, aq, aF, ar, aG, cO, cP, aH, cQ, aI, cR, aJ int32
	var as, aK, cS, aL, cT, aM, at, aN, cU, O, aO, au, cV, P, cW, cX int32
	var cY, Q, aP, aQ, R, aR, av, aw, aS, cZ, aT, c0, aU, aV, c1, aW int32
	var c2, c3, c4, S, aX, c5, r, T, U, c6, aY, aZ, s, c7, a0, a1 int32
	var a2, c8, c9, da, V, a3, a4, W, a5, a6, X, a7, a8, a9, db, ba int32
	var Y, dc, dd, de, bb, t, df, dg, y, bc, bd, dh, di, z, be, bf int32
	var Z, bg, bh, bi, dj, ax, dk, A, bj, bk, dl, dm, dn, bl, bm, do int32
	var ay, dp, B, bn, bo, dq, dr, ds, bp, f, dt, bq, du, br, dv, dw int32
	var g, bs, bt, dx, dy, az, aA, bu, bv, bw, bx, u, by, k, bz, dz int32
	var dA, l, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, h, dB, bL int32
	var dC, bM, dD, dE, d, bN, bO, bP, bQ, bR, bS, bT, dF, dG, dH, dI int32
	var dJ, dK, dL, v, bU, bV, bW, n, bX, bY, bZ, dM, aB, dN, C, b0 int32
	var b1, dO, dP, dQ, b2, i, dR, b3, dS, b4, dT, dU, j, aa, ab, ac int32
	var b5, b6, b7, b8, dV, dW, aC, aD, b9, ca, cb, cc, w, o, cd, ce int32
	var dX, dY, p, cf, cg, ch, ci, cj, ck, cl, cm, cn, ad, ae, af, ag int32
	var D, E, F, G, co, cp, H, I, J, ah, ai, aj, cq, cr, cs, ct int32
	var cu, q, x, cv, aE, cw, K, L, cx, cy, cz, cA, cB, c, cC, e int32
	var ak, cD, cE, al, cF, cG, am, cH, cI, an, cJ, cK, N int32
	var cL, dZ, d0 int64
	_, _, _, _ = cY, c7, da, dJ
	cM = m.G0
	b = cM - 128
	m.G0 = b
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	ao = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	dZ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	if l3 == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 82884
	c7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	a0 = s + 6331
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto Z
	}
	a1 = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ab
	}
	a2 = s + 30434
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, s+123345, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	a9 = m.G1
	Fn12714(m, a9+82877, 49, a9+3029)
	a = m.M
	N = 0
e:
	m.G0 = b + 128
	return N
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto k
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto l
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		N = e
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		N = e
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		N = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = e
	goto e
a:
	cC = m.G1
	Fn12714(m, cC+82877, c, cC+3029)
	a = m.M
	e = 0
	goto b
x:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cB = m.G1
	Fn12714(m, cB+82877, 64, cB+3029)
	a = m.M
	e = 0
	goto b
n:
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		e = K
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		e = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = K
	goto b
z:
	cw = m.G1
	Fn12714(m, cw+82877, 65, cw+3029)
	a = m.M
	K = 0
	L = n
	goto n
c:
	cv = m.G1
	Fn12714(m, cv+82877, x, cv+3029)
	a = m.M
	aE = 0
	if q == aE {
		e = aE
		goto b
	}
	K = aE
	L = q
	goto n
A:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	q = ct
	x = cu
	goto c
B:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		q = ai
		x = aj
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		q = ai
		x = aj
		goto c
	}
	cs = ah
	ct = ai
	cu = aj
	goto A
f:
	if H == 0 {
		q = I
		x = J
		goto c
	}
	ah = H
	ai = I
	aj = J
	goto B
o:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		H = E
		I = F
		J = G
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		H = E
		I = F
		J = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	J = G
	goto f
p:
	if ad == 0 {
		H = ae
		I = af
		J = ag
		goto f
	}
	D = ad
	E = ae
	F = af
	G = ag
	goto o
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dW = m.G43
	if dV == dW {
		goto ae
	}
	w = j
	o = 0
	cd = b + 96 | 4
	ce = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	dX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	dY = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[194])))
	if p != 0 {
		goto ag
	}
	ad = o
	ae = w
	af = n
	ag = 65
	goto p
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b5 {
		q = ab
		x = ac
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 == 0 {
		cs = aa
		ct = ab
		cu = ac
		goto A
	}
	q = ab
	x = ac
	goto c
q:
	dB = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[195])))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bM == 0 {
		goto ah
	}
	dD = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, h, bL)
	a = m.M
	d = dD
ai:
	bN = 64
	if d != 0 {
		goto aj
	}
	bO = 0
	D = h
	E = bO
	F = bO
	G = bN
	goto o
ak:
	bm = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[190])))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[191])))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, do, ay, dp)
	a = m.M
	if B == 0 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		f = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
	f = B
E:
	dt = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[192])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if br == 0 {
		goto am
	}
	dv = m.T0[br].(func(*base.Module, int32, int32) int32)(m, f, bq)
	a = m.M
	g = dv
an:
	if g != 0 {
		goto ao
	}
	aa = f
	ab = 0
	ac = 67
	goto D
ap:
	bi = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[190])))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[191])))
	dk = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dj, ax, dk)
	a = m.M
	if A == 0 {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
	h = A
	goto q
ar:
	db = m.G1
	ba = 63
	Y = m.Env.PyObject_Repr(m, r)
	a = m.M
	if Y == 0 {
		c = ba
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[196])))
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	de = m.G17
	if dd == de {
		t = Y
		goto as
	}
	bb = Fn12775(m, Y, dc)
	a = m.M
	if bb == 0 {
		c = ba
		goto a
	}
	t = bb
as:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[197])))
	y = m.Env.PyUnicode_Concat(m, dg, t)
	a = m.M
	if y != 0 {
		goto at
	}
	ah = t
	ai = 0
	aj = 63
	goto B
r:
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == c6 {
		goto ak
	}
	aZ = m.Env.PyObject_Size(m, r)
	a = m.M
	if aZ == 2 {
		goto ap
	}
	if aZ != -1 {
		goto ar
	}
	c = 62
	goto a
u:
	switch l2 + -1 {
	case 0:
		av = 0
		goto F
	case 1:
		goto au
	default:
		goto W
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
v:
	cO = m.G1
	cP = Fn12760(m, l3, l1+l2<<2, b+96, b+80, l2, ap, cO+82884)
	a = m.M
	if cP < 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH != 0 {
		as = aH
		goto av
	}
	cQ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aI {
		goto aw
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aI + 1
aw:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	as = aJ
av:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK != 0 {
		at = aK
		goto ax
	}
	cS = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aL {
		goto ay
	}
	cT = m.G31
	*(*int32)(unsafe.Add(a, uint32(cT))) = aL + 1
ay:
	aM = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	at = aM
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN != 0 {
		au = aN
		goto az
	}
	cU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[189])))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aO + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	au = O
az:
	if l2 != 0 {
		r = as
		T = au
		U = at
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cV != 0 {
		r = as
		T = au
		U = at
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 82884
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 123923
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, P+123345, b+48)
	a = m.M
	goto g
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	goto v
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	goto w
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	if av != 0 {
		aV = av
		goto aE
	}
	cZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aT {
		goto aF
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aT + 1
aF:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = aU
aE:
	c1 = m.G31
	aW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aW {
		goto aG
	}
	c2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW + 1
aG:
	c3 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[189])))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	c5 = m.G31
	r = aV
	T = S
	U = c5
	goto r
au:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	av = R
	goto F
X:
	a0 = s + 7301
	goto Y
Z:
	a1 = 1
	goto aa
ab:
	a2 = s + 123923
	goto ac
at:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	z = Fn12713(m, di, b+100, -2147483647)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	Z = 63
	if z == 0 {
		c = Z
		goto a
	}
	Fn12763(m, z, 0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		c = Z
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = Z
	goto a
aq:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto I
	}
	dl = m.G11
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bk, dm)
	a = m.M
	if dn != 0 {
		goto aJ
	}
	c = 64
	goto a
I:
	bl = Fn12720(m, ax)
	a = m.M
	if bl != 0 {
		h = bl
		goto q
	}
	c = 64
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
al:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto J
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bo, dr)
	a = m.M
	if ds != 0 {
		goto aK
	}
	c = 67
	goto a
J:
	bp = Fn12720(m, ay)
	a = m.M
	if bp != 0 {
		f = bp
		goto E
	}
	c = 67
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
am:
	dw = m.Env.PyObject_GetAttr(m, f, bq)
	a = m.M
	g = dw
	goto an
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G43
	if dx == dy {
		goto aL
	}
	u = g
	by = b + 96 | 4
	k = 0
	bz = -2147483647
aM:
	dz = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	dA = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[193])))
	if l == 0 {
		bJ = u
		bK = k
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bA + 1
aO:
	bB = m.Env.PyObject_Vectorcall(m, u, by, bz, l)
	a = m.M
	if k == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bB != 0 {
		e = bB
		goto b
	}
	bI = 0
	bJ = bI
	bK = bI
aN:
	ad = bJ
	ae = bK
	af = 0
	ag = 67
	goto p
aL:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aP:
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	u = az
	by = b + 96
	k = aA
	bz = 2
	goto aM
ah:
	dE = m.Env.PyObject_GetAttr(m, h, bL)
	a = m.M
	d = dE
	goto ai
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS == 0 {
		goto aR
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 0 {
		goto aS
	}
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = m.G1
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+81690, b+32)
	a = m.M
	goto x
aS:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[198])))
	v = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, dL)
	a = m.M
	if v == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bW = 0
	n = Fn12776(m, v, r, bW)
	a = m.M
	if n == 0 {
		D = v
		E = bW
		F = 0
		G = bN
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bZ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[190])))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[191])))
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aB, dN)
	a = m.M
	if C == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		i = C
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
	i = C
R:
	dR = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[192])))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b4 == 0 {
		goto aU
	}
	dT = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, i, b3)
	a = m.M
	j = dT
aV:
	if j != 0 {
		goto ad
	}
	aa = i
	ab = n
	ac = 65
	goto D
aT:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aW
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b1, dP)
	a = m.M
	if dQ == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b2 = Fn12720(m, aB)
	a = m.M
	if b2 == 0 {
		goto z
	}
	i = b2
	goto R
aU:
	dU = m.Env.PyObject_GetAttr(m, i, b3)
	a = m.M
	j = dU
	goto aV
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b9 + 1
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ca {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca + 1
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	w = aC
	o = aD
	cd = b + 96
	ce = 2
	goto af
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
aZ:
	cg = m.Env.PyObject_Vectorcall(m, w, cd, ce, p)
	a = m.M
	if o == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if cg != 0 {
		K = cg
		L = n
		goto n
	}
	cn = 0
	ad = cn
	ae = cn
	af = n
	ag = 65
	goto p
}
func Fn13716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, dO, c, n, bz, bA, dP, a3, dQ, Y, bB, bC, dR, dS, dT, bD int32
	var q, dU, bE, dV, bF, dW, dX, r, w, bG, bH, dY, dZ, a4, a5, bI int32
	var bJ, bK, bL, bM, Z, bN, U, bO, p, bP, bQ, bR, bS, bT, d0, d1 int32
	var bU, bV, bW, bX, bY, av, aw, d2, bZ, a6, d3, a7, ax, ay, az, b0 int32
	var b, aA, aa, aB, i, j, k, f, u, d4, d5, b1, d6, a8, b2, a9 int32
	var b3, ba, b4, bb, b5, b6, d7, d8, d9, b7, b8, b9, ca, cb, e, bc int32
	var cc, ea, eb, cd, ce, aC, cf, ec, bd, aD, cg, ed, ch, be, ci, cj int32
	var ab, ee, ef, eg, eh, ck, cl, cm, ei, ej, ek, aE, cn, aF, co, bf int32
	var cp, cq, cr, bg, cs, ac, ad, ae, ct, cu, o, cv, cw, el, em, aG int32
	var v, cx, en, V, eo, af, ep, eq, cy, cz, cA, cB, cC, cD, h, l int32
	var g, cE, cF, cG, cH, cI, cJ, cK, er, bh, es, ag, cL, cM, et, eu int32
	var ev, cN, s, ew, ex, bi, bj, cO, cP, cQ, cR, ah, cS, W, cT, d int32
	var cU, cV, cW, cX, ai, cY, cZ, ey, ez, eA, c0, eB, eC, aH, c1, c2 int32
	var c3, c4, eD, eE, eF, c5, eG, c6, eH, eI, x, c7, X, c8, c9, da int32
	var db, dc, dd, de, eJ, eK, df, aI, dg, eL, eM, aJ, bk, bl, dh, di int32
	var eN, eO, eP, eQ, eR, aj, dj, dk, dl, dm, dn, bm, bn, bo, do, bp int32
	var ak, bq, br, bs, bt, bu, bv, bw, dp, dq, t, y, z, A, B, C int32
	var D, dr, ds, E, F, G, H, I, J, K, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, al, am, an, ao, ap, aq, ar, as, dt, du, L, aS, aT, N int32
	var aU, aV, aW, dv, dw, dx, dy, aX, dz, dA, dB, dC, dD, dE, eS, aY int32
	var bx, aZ, a0, a1, a2, dF, O, P, Q, R, S, T, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, at, au int32
	_, _, _ = eh, ek, eR
	by = 0
	dO = m.G0
	c = dO - 48
	m.G0 = c
	n = m.Env.PyList_New(m, by)
	a = m.M
	if n != 0 {
		goto ac
	}
	bz = m.G1
	Fn13657(m, bz+55574, 84, bz+1762)
	a = m.M
	at = c
	au = by
d:
	m.G0 = at + 48
	return au
ac:
	bA = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[199])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[200])))
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dP, a3, dQ)
	a = m.M
	if Y == 0 {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
w:
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[201])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bF == 0 {
		goto ae
	}
	dW = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	r = dW
af:
	if r != 0 {
		goto ag
	}
	w = 0
	bp = w
	ak = q
	bq = 85
	br = w
	bs = w
	bt = w
	bu = w
	bv = w
	bw = w
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	aK = bp
	aL = bu
	aM = bq
	aN = bv
	aO = bw
	aP = br
	aQ = bt
	aR = bs
z:
	if aN == 0 {
		L = aK
		aS = aL
		aT = aM
		N = aO
		aU = aP
		aV = aQ
		aW = aR
		goto g
	}
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
A:
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	L = al
	aS = am
	aT = an
	N = ap
	aU = aq
	aV = ar
	aW = as
g:
	if N == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if L == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	dz = aT
	dA = aU
	dB = aW
	dC = aV
	dD = aS
ah:
	dE = m.G1
	Fn13657(m, dE+55574, dz, dE+1762)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = 0
	bx = eS
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
ai:
	if 1073741823 < bx {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	dF = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	O = c
	P = aY
	Q = aZ
	R = a0
	S = a1
	T = a2
j:
	if Q == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if R == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if S == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if T == 0 {
		at = O
		au = P
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dM {
		at = O
		au = P
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	if dN != 0 {
		at = O
		au = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	at = O
	au = P
	goto d
n:
	aX = 0
	dz = 85
	dA = aX
	dB = aX
	dC = aX
	dD = aX
	goto ah
ad:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aj
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bC, dS)
	a = m.M
	if dT == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bD = Fn13659(m, a3)
	a = m.M
	if bD == 0 {
		goto n
	}
	q = bD
	goto w
ae:
	dX = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	r = dX
	goto af
a:
	aK = 0
	aL = E
	aM = F
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	goto z
b:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	E = C
	F = y
	G = D
	H = 0
	I = z
	J = B
	K = A
	goto a
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G43
	if dY == dZ {
		goto ak
	}
	bM = c + 44
	Z = r
	bN = -2147483648
	U = 0
al:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	p = Fn13652(m, Z, bM, bN)
	a = m.M
	if U == bO {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if p == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d0 = m.G20
	if bT == d0 {
		goto am
	}
	d1 = m.G21
	if bT != d1 {
		goto an
	}
am:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU <= 1073741823 {
		goto ao
	}
	b = p
	aA = 0
	aa = 0
p:
	aB = 0
	i = aB
	j = aB
	k = aB
	f = aB
	u = aA
E:
	if aa != 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d4 != d5 {
		goto aq
	}
	if b1 <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b2 < 1073741824 {
		ba = a8
		b4 = b2
		goto F
	}
	bb = a8
G:
	e = bb
	bc = u + 1
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G21
	if cc == ea {
		goto as
	}
	eb = m.G20
	if cc != eb {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd != 3 {
		ab = cd
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cf {
		bd = ce
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = ec
au:
	aD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		ch = bd
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = ed
av:
	be = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(be)))
	if ci <= 1073741823 {
		cq = ci
		cr = aC
		bg = be
		cs = aD
		goto I
	}
	ac = aC
	ad = be
	ae = aD
J:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		h = ac
		l = ad
		g = ae
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = ac
		cC = ad
		cD = ae
		goto K
	}
	h = ac
	l = ad
	g = ae
f:
	if i == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	cK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[199])))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[202])))
	es = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, er, bh, es)
	a = m.M
	if ag == 0 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		s = ag
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL + 1
	s = ag
L:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G43
	if ew == ex {
		goto ax
	}
	ah = s
	cS = -2147483647
	W = 0
	cT = c + 44
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	d = Fn13652(m, ah, cT, cS)
	a = m.M
	if W == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		goto t
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = 0
	if d != 0 {
		goto az
	}
	E = f
	F = 86
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bI + 1
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bJ + 1
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bM = c + 40
	Z = a4
	bN = 1
	U = a5
	goto al
O:
	if 1073741823 < a7 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	b0 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = ax
	aA = ay
	aa = az
	goto p
an:
	bX = 85
	bY = 0
	av = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if av != 0 {
		goto aC
	}
	aw = 0
	t = p
	y = bX
	z = bY
	A = aw
	B = aw
	C = aw
	D = aw
	goto b
ao:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	bW = 0
	a7 = bV
	ax = p
	ay = bW
	az = bW
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bZ == 0 {
		a6 = 0
		t = p
		y = bX
		z = bY
		A = a6
		B = a6
		C = a6
		D = av
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = d3
	ax = av
	ay = -1
	az = bZ
	goto O
P:
	do = 85
	if bn == 0 {
		al = bm
		am = f
		an = do
		ao = b
		ap = bo
		aq = i
		ar = k
		as = j
		goto A
	}
	bp = bm
	ak = bn
	bq = do
	br = i
	bs = j
	bt = k
	bu = f
	bv = b
	bw = bo
	goto x
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bm = dk
	bn = dl
	bo = dj
	goto P
u:
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	eN = Fn13711(m)
	a = m.M
	if eN != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	eO = m.G1
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, eO+59554, c+32)
	a = m.M
aD:
	aj = 0
	if v == aj {
		bm = aj
		bn = aJ
		bo = aj
		goto P
	}
	dj = aj
	dk = aj
	dl = aJ
	goto Q
T:
	E = f
	F = 86
	G = b
	H = 0
	I = h
	J = l
	K = g
	goto a
U:
	E = d
	F = 91
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca <= 1073741823 {
		goto aE
	}
	O = c
	P = n
	Q = i
	R = j
	S = k
	T = f
	goto j
ap:
	b5 = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if b5 != 0 {
		e = b5
		bc = u
		goto ar
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto e
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn13712(m, b6, d8)
	a = m.M
	if d9 != 0 {
		goto aF
	}
	b7 = 0
	al = b7
	am = f
	an = 85
	ao = b
	ap = b7
	aq = i
	ar = k
	as = j
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
	bb = ba
	goto G
aq:
	if b1 <= u {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16+u<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b3 {
		bb = a9
		goto G
	}
	ba = a9
	b4 = b3
	goto F
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aE:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	aY = n
	bx = cb
	aZ = i
	a0 = j
	a1 = k
	a2 = f
	goto ai
K:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	h = cB
	l = cC
	g = cD
	goto f
at:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto aG
	}
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
	ac = cr
	ad = bg
	ae = cs
	goto J
aH:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn + 1
aI:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < co {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = co + 1
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cp {
		ac = aE
		ad = bf
		ae = aF
		goto J
	}
	cq = cp
	cr = aE
	bg = bf
	cs = aF
	goto I
H:
	if ab < 4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	ee = m.G1
	ef = m.G25
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ee+123429, c)
	a = m.M
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
as:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cj == 3 {
		goto aH
	}
	ab = cj
	goto H
aK:
	ck = 85
	if ab < 0 {
		t = e
		y = ck
		z = i
		A = j
		B = k
		C = f
		D = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	cl = m.G1
	if ab == 1 {
		goto aL
	}
	cm = 30434
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl + cm
	ei = m.G25
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cl+59554, c+16)
	a = m.M
	t = e
	y = ck
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
aL:
	cm = 123923
	goto aM
aG:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(em)+112))
	v = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if v == 0 {
		cx = 0
		aJ = cx
		bk = el + 30434
		bl = cx
		goto u
	}
	en = m.G1
	V = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		aJ = 0
		bk = en + 123923
		bl = 1
		goto u
	}
	eo = m.G1
	af = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if af == 0 {
		aJ = V
		bk = eo + 30434
		bl = 2
		goto u
	}
	ep = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eq = Fn13710(m, ep, 3)
	a = m.M
	if !(0 <= eq) {
		dj = af
		dk = o
		dl = V
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		h = v
		l = af
		g = V
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		h = v
		l = af
		g = V
		goto f
	}
	cA = o
	cB = v
	cC = af
	cD = V
	goto K
aw:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aN
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, cM, eu)
	a = m.M
	if ev == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cN = Fn13659(m, bh)
	a = m.M
	if cN == 0 {
		goto T
	}
	s = cN
	goto L
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
aO:
	cP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cP + 1
aP:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	ah = bi
	cS = 2
	W = bj
	cT = c + 40
	goto ay
az:
	if f == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[203])))
	eA = m.Env.PyObject_HasAttrWithError(m, d, ez)
	a = m.M
	switch eA + 1 {
	case 0:
		aK = 0
		aL = d
		aM = 87
		aN = b
		aO = ai
		aP = h
		aQ = l
		aR = g
		goto z
	case 1:
		goto aQ
	default:
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[204])))
	if eE == 0 {
		goto c
	}
	eF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[203])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if c6 == 0 {
		goto aR
	}
	eH = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	x = eH
aS:
	if x != 0 {
		goto aT
	}
	E = d
	F = 90
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
c:
	df = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if df <= aI {
		goto Y
	}
	if aI <= df>>1 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI + 1
	eL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eL+aI<<2))) = d
	i = h
	j = g
	k = l
	f = d
	u = bc
	goto E
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, eC, c+40, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if aH == 0 {
		E = d
		F = 88
		G = b
		H = ai
		I = h
		J = l
		K = g
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto c
aR:
	eI = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	x = eI
	goto aS
aT:
	c7 = 0
	X = Fn13717(m, x, c7, c7)
	a = m.M
	if X == 0 {
		t = x
		y = 90
		z = h
		A = g
		B = l
		C = d
		D = b
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	da = 0
	db = Fn13718(m, X, g)
	a = m.M
	if !(da <= db) {
		bp = da
		ak = X
		bq = 90
		br = h
		bs = g
		bt = l
		bu = d
		bv = b
		bw = 0
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	if db != 0 {
		goto c
	}
	de = 0
	eJ = m.G23
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	Fn13719(m, eK, de)
	a = m.M
	E = d
	F = 90
	G = b
	H = de
	I = h
	J = l
	K = g
	goto a
Y:
	eM = m.Env.PyList_Append(m, n, d)
	a = m.M
	if eM != -1 {
		i = h
		j = g
		k = l
		f = d
		u = bc
		goto E
	}
	goto U
	goto U
}
