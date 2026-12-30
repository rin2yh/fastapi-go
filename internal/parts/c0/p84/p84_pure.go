//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p83"
	"unsafe"
)

func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 20716
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aJ = s + 5792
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
	aL = s + 24710
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, s+98279, b)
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
	Fn393(m, aQ+20697, 790, aQ+1936)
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
	Fn393(m, b2+20697, e, b2+1936)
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
	be = Fn404(m, x, bb, bc)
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
	Fn393(m, aW+20697, 800, aW+1936)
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
	ch = Fn529(m, l3, l1+l2<<2, b+80, Q, b+64, l2, L, cg+20716, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, C+98279, b+32)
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
	aJ = s + 6863
	goto W
X:
	aK = 1
	goto Y
Z:
	aL = s + 98896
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
	a5 = Fn415(m, X)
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
	bm = Fn428(m, c7)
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
	br = Fn415(m, ae)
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
	bz = Fn428(m, dl)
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
	bR = Fn415(m, ag)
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
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 89939
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	cZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	aV = E + 5792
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
	c2 = m.Env.PyErr_Format(m, c1, E+98279, b)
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
	Fn393(m, cP+89886, 943, cP+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 89939
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+98279, b+80)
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
	d = Fn404(m, H, a7, a8)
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
	cS = Fn529(m, l3, l1+l2<<2, b+112, am, b+128, l2, ai, cR+89939, am)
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
	aV = E + 6863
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
	Fn393(m, cs+89886, p, cs+1936)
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
	a2 = Fn415(m, ar)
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
	dR = Fn558(m)
	a = m.M
	if dR != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	cb = m.G1
	if n != 0 {
		goto aF
	}
	cc = 24710
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + cc
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cb+49421, b+64)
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
	dg = m.Env.PyErr_Format(m, df, dd+98363, b+32)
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
	bm = 24710
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + bm
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bl+49421, b+48)
	a = m.M
	x = d
	y = f
	z = bk
	A = g
	B = av
	goto g
aO:
	bm = 98896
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
	dm = Fn561(m, dl)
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
	cc = 98896
	goto aG
}
func Fn1136(m *base.Module, l0 int32) int32 {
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
	Fn1144(m, az+43240, d, az+1907)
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
	m.Env.PyErr_SetString(m, cp, cn+96762)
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
	aG = m.Env.PyImport_AddModuleRef(m, aF+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17]))) = aG
	if aG == 0 {
		c = Z
		d = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+64981)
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
	cs = m.Env.PyObject_SetAttrString(m, cq, aa+83040, cr)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac + 43245
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ac + 50801
	aL = i + 48
	cu = m.Env.PyOS_snprintf(m, aL, int32(200), ac+74492, i+aK)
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
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+98896, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20]))) = aR
	if aR == 0 {
		c = aP
		d = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+98896, aS)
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+229856+af))))
	v = aW
	N = cy | 65280
	t = af + 1
L:
	if N&1 == 0 {
		goto M
	}
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+229856+t))))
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
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE+229680+R))))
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
	aZ = cB + 229856 + t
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
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+229856+t+2))))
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
	m.Env.PyErr_SetString(m, eh, ef+73750)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM+780964+an)))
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
	bh = Fn1137(m, 0, bg+627168, z)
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
	*(*int32)(unsafe.Add(a, uint32(cH+780964+R+100))) = T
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
	c1 = m.Env.PyDict_GetItemString(m, ap, c0+43245)
	a = m.M
	if c1 != 0 {
		goto aa
	}
	bl = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	c3 = m.Env.PyDict_SetItemString(m, ap, bl+43245, c2)
	a = m.M
	if c3 < 0 {
		goto c
	}
aa:
	c4 = Fn1138(m)
	a = m.M
	if c4 < 0 {
		goto c
	}
	c5 = Fn1139(m)
	a = m.M
	if c5 < 0 {
		goto c
	}
	c6 = Fn1140(m)
	a = m.M
	if c6 < 0 {
		goto c
	}
	aq = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	b = Fn1141(m, c7, c8, c9)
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
	n = Fn1142(m, B+627104, dg, dh, di, dj)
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
	p = Fn1142(m, D+627120, dt, du, dv, dw)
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
	r = Fn1142(m, F+627136, dG, dH, dI, dJ)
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
	s = Fn1142(m, I+627152, dW, dX, dY, dZ)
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
	u = Fn1143(m, d6, d7, b)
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
	m.Env.PyErr_SetString(m, ep, en+43240)
	a = m.M
	goto d
G:
	ck = 0
	goto H
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aI, cJ, W, aJ, aj, aK, ak, aL, al, cK, cL, am, aM, an int32
	var aN, X, cM, cN, cO, ao, cP, cQ, aO, ap, aq, aP, cR, aQ, aR, ar int32
	var D, E, cS, cT, cU, cV, aS, cW, as, c, aT, cX, cY, d, aU, aV int32
	var aW, cZ, c0, aX, aY, Y, aZ, c1, a0, at, a1, a2, G, c2, c3, c4 int32
	var c5, a3, a4, c6, c7, c8, Z, a5, au, a6, a7, a8, av, H, I, a9 int32
	var ba, g, bb, bc, c9, aw, j, J, da, db, bd, be, bf, bg, bh, e int32
	var h, bi, bj, dc, ax, dd, K, bk, bl, de, df, dg, bm, k, dh, bn int32
	var di, bo, dj, dk, i, ay, aa, bp, bq, br, L, dl, dm, o, bs, bt int32
	var dn, bu, do, dp, dq, p, bv, az, bw, dr, bx, ds, q, by, dt, du int32
	var dv, aA, aB, bz, bA, bB, bC, r, F, bD, bE, dw, s, bF, N, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, O, dx, dy, bS, bT int32
	var bU, bV, bW, bX, bY, aC, bZ, b0, b1, b2, b3, b4, b5, b6, dz, b7 int32
	var b8, dA, dB, dC, b9, ca, aD, aE, cb, cc, cd, f, t, u, v, l int32
	var w, x, y, z, A, ce, cf, P, aF, aG, cg, Q, R, S, T, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aH, ab, ac, ad, cs, ct int32
	var B, C, cu, cv, cw, cx, cy, n, ae, cz, cA, af, cB, cC, U, ag int32
	var dD, dE, dF, ah, cD, cE, ai, cF, cG, cH, V int32
	var dG int64
	_, _, _, _, _, _ = cO, c5, c8, dq, dC, dF
	cI = m.G0
	b = cI - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	dG = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	if l3 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto t
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 24710
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, X+98279, b+64)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cH = m.G1
	Fn1375(m, cH+62528, 588, cH+2201)
	a = m.M
	V = 0
f:
	m.G0 = b + 144
	return V
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 24710
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ag+98279, b+96)
	a = m.M
	goto d
X:
	U = D + 2
	goto b
Y:
	U = D + 3
	goto b
g:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cY, b+128, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G21
	if aW == cZ {
		goto aa
	}
	c0 = m.G20
	if aW != c0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 2 {
		G = aX
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aZ {
		a0 = aY
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = c1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a1 <= 1073741823 {
		a7 = a1
		a8 = Y
		av = at
		goto x
	}
	H = Y
	I = at
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		e = H
		h = I
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba == 0 {
		bf = d
		bg = H
		bh = I
		goto z
	}
	e = H
	h = I
i:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
ad:
	bj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ax, dd)
	a = m.M
	if K == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		k = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bk + 1
	k = K
A:
	dh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[59])))
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bo == 0 {
		goto af
	}
	dj = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, k, bn)
	a = m.M
	i = dj
ag:
	ay = 591
	if i != 0 {
		goto ah
	}
	aa = 0
	t = aa
	u = k
	v = aa
	l = c
	w = e
	x = aa
	y = h
	z = ay
	A = aa
a:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	P = t
	aF = w
	aG = y
	cg = z
	Q = A
	R = x
	S = v
	T = u
ai:
	if P == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if R == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	cr = m.G1
	Fn1375(m, cr+62528, cg, cr+2201)
	a = m.M
	aH = 0
	if aF == aH {
		B = aH
		C = aG
		goto q
	}
	ab = aH
	ac = aF
	ad = aG
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		B = ab
		C = ad
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		B = ab
		C = ad
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ab
	C = ad
q:
	if C == 0 {
		n = B
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		n = B
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		n = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = B
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if af == 0 {
		V = n
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		V = n
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		V = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	V = n
	goto f
C:
	aO = (2 - l2) & 3
	if aO == 0 {
		ar = l2
		goto ak
	}
	ap = l2
	aq = b + 120 + l2<<2
	aP = aO
al:
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cR == 0 {
		U = ap
		goto b
	}
	aQ = ap + 1
	aR = aP + -1
	if aR != 0 {
		ap = aQ
		aq = aq + 4
		aP = aR
		goto al
	}
	ar = aQ
ak:
	if uint32(l2+1) < 3 {
		goto g
	}
	D = ar
	E = b + 120 + ar<<2
am:
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if cS == 0 {
		U = D
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cT != 0 {
		goto an
	}
	U = D + 1
	goto b
U:
	ao = 0
	cP = m.G1
	cQ = Fn1500(m, l3, aJ, b+128, ao, b+120, l2, W, cP+62569, ao)
	a = m.M
	if cQ < ao {
		goto d
	}
	goto C
t:
	if l2 != 2 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	goto g
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = 0
	cK = m.G1
	cL = Fn1500(m, l3, aJ, b+128, al, b+120, l2, W, cK+62569, al)
	a = m.M
	if cL < al {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto u
an:
	cU = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cU == 0 {
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cV == 0 {
		goto Y
	}
	aS = D + 4
	if aS != 2 {
		D = aS
		E = E + 16
		goto am
	}
	goto g
h:
	cy = m.G1
	Fn1375(m, cy+62528, 589, cy+2201)
	a = m.M
	n = 0
	goto c
j:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
D:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	cd = 589
	f = 0
	if aE == f {
		P = aD
		aF = f
		aG = f
		cg = cd
		Q = f
		R = f
		S = f
		T = f
		goto ai
	}
	t = aD
	u = f
	v = f
	l = aE
	w = f
	x = f
	y = f
	z = cd
	A = f
	goto a
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dz = Fn1525(m)
	a = m.M
	if dz != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	b7 = m.G1
	if j != 0 {
		goto at
	}
	b8 = 24710
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7 + b8
	dA = m.G25
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, b7+49421, b+48)
	a = m.M
as:
	b9 = 0
	if j != 0 {
		aD = b9
		aE = b9
		goto D
	}
	ca = m.G1
	Fn1375(m, ca+62528, 589, ca+2201)
	a = m.M
	n = 0
	goto c
z:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	h = bh
	goto i
ab:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c9)+112))
	j = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if j != 0 {
		goto av
	}
	b4 = 0
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
	H = a8
	I = av
	goto y
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
ax:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= a6 {
		H = Z
		I = au
		goto y
	}
	a7 = a6
	a8 = Z
	av = au
	goto x
w:
	if G < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c2 = m.G1
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+98363, b+16)
	a = m.M
	goto j
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 == 2 {
		goto aw
	}
	G = a2
	goto w
ay:
	if G < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a3 = m.G1
	if G == 1 {
		goto az
	}
	a4 = 24710
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + a4
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, a3+49421, b+32)
	a = m.M
	goto j
az:
	a4 = 98896
	goto aA
av:
	J = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		b4 = 1
		goto F
	}
	da = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	db = Fn1531(m, da)
	a = m.M
	if !(0 <= db) {
		aD = g
		aE = J
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		e = j
		h = J
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		e = j
		h = J
		goto i
	}
	bf = g
	bg = j
	bh = J
	goto z
I:
	b3 = 0
	t = b3
	u = b3
	v = bZ
	l = c
	w = e
	x = b0
	y = h
	z = b1
	A = b2
	goto a
J:
	aC = 0
	bZ = aC
	b0 = aC
	b1 = 591
	b2 = aC
	goto I
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aB
	}
	de = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bl, df)
	a = m.M
	if dg == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bm = Fn1378(m, ax)
	a = m.M
	if bm == 0 {
		goto J
	}
	k = bm
	goto A
af:
	dk = m.Env.PyObject_GetAttr(m, k, bn)
	a = m.M
	i = dk
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aC:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	o = m.Env.PyObject_VectorcallMethod(m, dm, b+128, int32(-2147483647), L)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if o == 0 {
		bZ = i
		b0 = 0
		b1 = 592
		b2 = L
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if dn != 0 {
		goto aD
	}
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 37902
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, bu+63452, b)
	a = m.M
aE:
	bv = 0
	t = bv
	u = o
	v = i
	l = c
	w = e
	x = bv
	y = h
	z = 593
	A = L
	goto a
aF:
	az = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bw {
		bx = az
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bw + 1
	dr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bx = dr
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bx
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto aH
	}
	t = 0
	u = o
	v = i
	l = c
	w = e
	x = p
	y = h
	z = 594
	A = L
	goto a
aD:
	p = m.Env.PyList_New(m, int32(1))
	a = m.M
	if p != 0 {
		goto aF
	}
	goto aE
aH:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by + 1
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(dt))) = e
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = m.G43
	if du == dv {
		goto aJ
	}
	r = 0
	F = i
	bD = b + 128 | 4
	bE = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dw = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[61])))
	if s != 0 {
		goto aL
	}
	t = r
	u = o
	v = F
	l = c
	w = e
	x = p
	y = h
	z = ay
	A = q
	goto a
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aM:
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bA {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + 1
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	r = aB
	F = aA
	bD = b + 128
	bE = 1
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bF + 1
aO:
	N = m.Env.PyObject_Vectorcall(m, F, bD, bE, s)
	a = m.M
	if r == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if N == 0 {
		O = 0
		t = O
		u = O
		v = O
		l = c
		w = e
		x = O
		y = h
		z = ay
		A = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bS = m.Env.PyObject_VectorcallMethod(m, dy, b+128, int32(-2147483645), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if bS != 0 {
		bY = bS
		goto aP
	}
	bX = m.G1
	Fn1375(m, bX+62528, 590, bX+2201)
	a = m.M
	bY = 0
aP:
	ab = bY
	ac = e
	ad = h
	goto aj
at:
	b8 = 98896
	goto au
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cp, b, ay, F, az, Z, aA, aa, aB, ab, aC, ac, cq, cr, ad int32
	var aD, ae, aE, af, aF, G, cs, ct, cu, ag, cv, cw, aG, aH, ah, ai int32
	var cx, aj, ak, o, p, cy, cz, cA, cB, aI, aJ, d, H, cC, al, cD int32
	var t, aK, aL, cE, cF, cG, aM, i, cH, aN, cI, aO, cJ, cK, j, aP int32
	var aQ, cL, cM, am, an, aR, aS, aT, aU, aV, u, q, aW, aX, e, aY int32
	var aZ, a0, a1, cN, cO, cP, cQ, a2, a3, a4, a5, a6, cR, ao, cS, v int32
	var a7, a8, cT, cU, cV, a9, f, cW, ba, cX, bb, cY, cZ, k, I, bc int32
	var c0, c1, ap, aq, bd, be, bf, bg, bh, r, w, bi, bj, g, bk, bl int32
	var bm, bn, c2, c3, c4, c5, bo, bp, bq, br, bs, bt, ar, c6, bu, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, J, di, dj, as, dk, bv int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, K, bw, bx, by, h int32
	var dw, L, dx, dy, dz, bz, n, bA, dA, dB, bB, dC, dD, bC, bD, bE int32
	var bF, bG, x, bH, bI, bJ, bK, bL, dE, dF, y, bM, bN, bO, at, bP int32
	var bQ, bR, l, bS, dG, dH, dI, bT, z, bU, bV, bW, dJ, dK, A, bX int32
	var bY, bZ, au, b0, b1, b2, N, O, b3, b4, b5, b6, av, aw, P, b7 int32
	var b8, Q, R, b9, ca, B, C, c, cb, s, S, cc, cd, T, ce, cf int32
	var U, cg, ch, D, V, dL, dM, dN, W, ci, cj, X, ck, cl, Y, cm int32
	var cn, co, E int32
	var dO, dP int64
	_, _ = cu, dN
	ax = 0
	cp = m.G0
	b = cp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dP
	if l3 == ax {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto o
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 50041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24710
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, G+98279, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	co = m.G1
	Fn1958(m, co+50007, 841, co+1003)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 50041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, V+98279, b+32)
	a = m.M
	goto c
X:
	D = p + 2
	goto b
Y:
	D = p + 3
	goto b
Z:
	D = l2 + ai
	goto b
f:
	aJ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[66])))
	cD = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cC, al, cD)
	a = m.M
	if t == 0 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		i = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aK + 1
	i = t
r:
	cH = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[67])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aO == 0 {
		goto ab
	}
	cJ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, i, aN)
	a = m.M
	j = cJ
ac:
	if j != 0 {
		goto ad
	}
	b5 = 842
	b6 = i
ae:
	av = 0
	aw = b5
	P = b6
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if av == 0 {
		c = aw
		goto a
	}
	Q = av
	R = aw
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		c = R
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		c = R
		goto a
	}
	B = Q
	C = R
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
a:
	cb = m.G1
	Fn1958(m, cb+50007, c, cb+1003)
	a = m.M
	s = 0
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		E = s
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		E = s
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		E = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = s
	goto e
u:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		ak = l2
		goto ah
	}
	ah = b + 56 + l2<<2
	ai = 0
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cx == 0 {
		goto Z
	}
	aj = ai + 1
	if aH^aj != 3 {
		ah = ah + 4
		ai = aj
		goto ai
	}
	ak = l2 + aj
ah:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 56 + ak<<2
	p = ak
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if cy == 0 {
		D = p
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cz != 0 {
		goto ak
	}
	D = p + 1
	goto b
U:
	ag = 0
	cv = m.G1
	cw = Fn2256(m, l3, az, b+80, ag, b+56, l2, F, cv+50041, ag)
	a = m.M
	if cw < ag {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	goto f
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	cq = m.G1
	cr = Fn2256(m, l3, az, b+80, ac, b+56, l2, F, cq+50041, ac)
	a = m.M
	if cr < ac {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto p
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	goto q
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cA == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cB == 0 {
		goto Y
	}
	aI = p + 4
	if aI != 3 {
		o = o + 16
		p = aI
		goto aj
	}
	goto f
aa:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto v
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aL, cF)
	a = m.M
	if cG != 0 {
		goto ar
	}
	c = 842
	goto a
v:
	aM = Fn1978(m, al)
	a = m.M
	if aM != 0 {
		i = aM
		goto r
	}
	c = 842
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ab:
	cK = m.Env.PyObject_GetAttr(m, i, aN)
	a = m.M
	j = cK
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = m.G43
	if cL == cM {
		goto as
	}
	aV = b + 84
	u = j
	q = 0
	aW = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aX = 0
	e = Fn1968(m, u, aV, aW, aX)
	a = m.M
	if q == aX {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if e != 0 {
		goto au
	}
	c = 842
	goto a
as:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aV = b + 80
	u = am
	q = an
	aW = 2
	goto at
au:
	cN = m.G31
	if e == cN {
		goto z
	}
	cO = m.G30
	if e == cO {
		goto z
	}
	cP = m.G5
	if e != cP {
		goto ax
	}
z:
	cQ = m.G31
	a3 = base.B2i32(e == cQ)
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if a3 != 0 {
		goto B
	}
	a6 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65])))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[66])))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ao, cS)
	a = m.M
	if v == 0 {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		f = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a7 + 1
	f = v
C:
	cW = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[68])))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bb == 0 {
		goto aA
	}
	cY = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, f, ba)
	a = m.M
	k = cY
aB:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto aC
	}
	if 1073741823 < I {
		goto D
	}
	bc = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G43
	if c0 == c1 {
		goto aD
	}
	bh = b + 84
	r = 0
	w = k
	bi = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bj = 0
	g = Fn1968(m, w, bh, bi, bj)
	a = m.M
	if r == bj {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if g != 0 {
		goto aF
	}
	c = 843
	goto a
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		c = O
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 == 0 {
		B = N
		C = O
		goto g
	}
	c = O
	goto a
ax:
	a2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto ay
	}
	N = e
	O = 842
	goto F
n:
	bS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	z = Fn2311(m, b+80, 3, dI+33, bT<<25>>31+int32(uint32(bT)>>2)&7)
	a = m.M
	if z != 0 {
		goto aG
	}
	Q = l
	R = 845
	goto ag
aH:
	di = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if dj != 0 {
		goto aI
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G17
	if as != dk {
		goto aJ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		h = d
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
	h = d
G:
	dw = m.G1
	L = m.Env.PyObject_Repr(m, H)
	a = m.M
	if L == 0 {
		goto H
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[71])))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dz = m.G17
	if dy == dz {
		n = L
		goto aK
	}
	bz = Fn2310(m, L, dx)
	a = m.M
	if bz == 0 {
		goto H
	}
	n = bz
aK:
	bA = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	dC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	x = Fn2311(m, b+80, 4, dC+dD+42, bC<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(bC)>>(uint(bF)%32))&bG|(bB<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(bB)>>(uint(bF)%32))&bG))
	a = m.M
	if x != 0 {
		goto aL
	}
	av = n
	aw = 848
	P = h
	goto af
B:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G17
	if ar != c6 {
		goto aM
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		l = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	l = d
	goto n
az:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto I
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a8, cU)
	a = m.M
	if cV != 0 {
		goto aN
	}
	c = 843
	goto a
I:
	a9 = Fn1978(m, ao)
	a = m.M
	if a9 != 0 {
		f = a9
		goto C
	}
	c = 843
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	cZ = m.Env.PyObject_GetAttr(m, f, ba)
	a = m.M
	k = cZ
	goto aB
J:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if br == 0 {
		goto aH
	}
	goto B
aC:
	if I <= 1073741823 {
		goto aO
	}
	c = 843
	goto a
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
aP:
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < be {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = be + 1
aQ:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bh = b + 80
	r = aq
	w = ap
	bi = 2
	goto aE
aF:
	c2 = m.G31
	if g == c2 {
		goto M
	}
	c3 = m.G30
	if g == c3 {
		goto M
	}
	c4 = m.G5
	if g != c4 {
		goto aR
	}
M:
	c5 = m.G31
	br = base.B2i32(g == c5)
	goto J
aR:
	bo = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bo {
		br = bo
		goto J
	}
	N = g
	O = 843
	goto F
aO:
	bp = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	bq = 843
	if bp != 0 {
		c = bq
		goto a
	}
	B = f
	C = bq
	goto g
aM:
	c7 = m.G36
	if ar != c7 {
		goto aS
	}
	c8 = m.G36
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = da
N:
	if J != 0 {
		l = J
		goto n
	}
	c = 845
	goto a
aS:
	db = m.G35
	if ar == db {
		dc = m.G35
		dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
		de = m.T0[dd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		J = de
		goto N
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[71])))
	dh = m.Env.PyObject_Format(m, d, dg)
	a = m.M
	J = dh
	goto N
aI:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		s = bw
		goto t
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	s = by
	goto t
aJ:
	dl = m.G36
	if as != dl {
		goto aT
	}
	dm = m.G36
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = do
O:
	if K != 0 {
		h = K
		goto G
	}
	c = 848
	goto a
aT:
	dp = m.G35
	if as == dp {
		dq = m.G35
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		K = ds
		goto O
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[71])))
	dv = m.Env.PyObject_Format(m, d, du)
	a = m.M
	K = dv
	goto O
H:
	b5 = 849
	b6 = h
	goto ae
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	y = Fn1968(m, dF, b+76, -2147483647, bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	bO = 847
	if y == 0 {
		c = bO
		goto a
	}
	at = 0
	Fn2007(m, y, at, at, at)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		c = bO
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	bR = 847
	if bQ == 0 {
		B = y
		C = bR
		goto g
	}
	c = bR
	goto a
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	A = Fn1968(m, dK, b+76, -2147483647, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bZ = 844
	if A == 0 {
		c = bZ
		goto a
	}
	au = 0
	Fn2007(m, A, au, au, au)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		c = bZ
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	b2 = 844
	if b1 == 0 {
		B = A
		C = b2
		goto g
	}
	c = b2
	goto a
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	dH = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81865
	cC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aw = q + 5792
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
	ay = q + 24710
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, q+98279, b)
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
	Fn3470(m, aB+81373, 45, aB+1529)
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
	Fn3470(m, ck+81373, d, ck+1529)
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
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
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
	cs = Fn3576(m, l3, l1+l2<<2, b+56, b+72, l2, U, cr+81865)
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
	E = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, F+98279, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[76])))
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
	aw = q + 6863
	goto R
S:
	ax = 1
	goto T
U:
	ay = q + 98896
	goto V
W:
	aE = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[78])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[79])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[80])))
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
	l = Fn3467(m, w, aP, aQ)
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
	aH = Fn3473(m, aa)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[80])))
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
	n = Fn3467(m, y, be, bf)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[81])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[78])))
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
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
	a4 = Fn3473(m, ad)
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
	bB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[82])))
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
	o = Fn3467(m, A, bI, bJ)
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
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[83])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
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
	de = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[78])))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[85])))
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
	by = Fn3473(m, ag)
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
	bP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[86])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[86])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[87])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[88])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[89])))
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
func Fn4510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4355(m, l0)
	a = m.M
	goto e
a:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		goto f
	}
	cz = m.G1
	Fn4495(m)
	a = m.M
	Fn4344(m, cz+59820, c, cz+1095)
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
	dH = Fn4512(m)
	a = m.M
	if dH != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	dI = m.G1
	dJ = m.G25
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+49421, b+32)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[97])))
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
	cb = Fn4494(m, l0, G, b+76)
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
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[96])))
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
	m.Env.PyErr_SetString(m, cG, cE+64609)
	a = m.M
	c = av
	goto a
am:
	cH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[90])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[98])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[92])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[91])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[100])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[93])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[91])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[95])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[91])))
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
	bb = Fn4347(m, ac)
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
	x = Fn4341(m, w, bm, bn, bo)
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
	bu = Fn4494(m, l0, x, b+76)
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
	ap = dx + 24710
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
	dt = m.Env.PyErr_Format(m, ds, dq+98363, b)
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
	bI = 24710
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	du = m.G25
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bH+49421, b+16)
	a = m.M
	goto c
aR:
	bI = 98896
	goto aS
aM:
	dz = m.G1
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if t == 0 {
		ap = dz + 98896
		aq = 1
		T = bT
		goto h
	}
	dA = m.G1
	C = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		ap = dA + 24710
		aq = 2
		T = t
		goto h
	}
	dB = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dC = Fn4511(m, dB, 3)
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
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bL, b, bM, L, N, Y, O, bN, bO, l, C, bP, bQ, bR, D int32
	var Z, d, e, j, aa, bS, bT, bU, E, bV, bW, bX, ab, ac, ad, bY int32
	var bZ, ae, P, b0, af, ag, b1, b2, b3, b4, b5, b6, b7, b8, ah, ai int32
	var b9, n, F, aj, ak, ca, cb, cc, al, cd, am, ce, cf, cg, an, ch int32
	var Q, ci, x, ao, ap, cj, ck, cl, aq, o, cm, ar, as, at, cn, au int32
	var co, cp, cq, av, cr, R, cs, y, aw, ax, ct, cu, cv, ay, p, cw int32
	var az, aA, aB, aC, aD, cx, cy, g, aE, aF, cz, cA, cB, cC, aG, aH int32
	var aI, aJ, aK, aL, cD, cE, s, aM, aN, aO, aP, cF, cG, k, aQ, cH int32
	var cI, cJ, cK, aR, aS, cL, cM, G, aT, aU, aV, aW, q, aX, cN, cO int32
	var cP, aY, aZ, cQ, cR, h, a0, a1, cS, cT, cU, cV, a2, a3, a4, a5 int32
	var r, a6, cW, cX, cY, a7, cZ, c0, c1, H, a8, a9, ba, bb, bc, c2 int32
	var S, c3, z, bd, be, c4, c5, c6, bf, i, c7, bg, c8, bh, c9, da int32
	var f, I, bi, db, dc, dd, T, U, bj, bk, bl, bm, A, t, bn, bo int32
	var de, bp, J, bq, br, bs, bt, bu, bv, bw, bx, by, V, bz, bA, df int32
	var dg, dh, W, bB, bC, u, v, bD, bE, c, bF, w, K, bG, bH, bI int32
	var B int32
	var di, dj, dk, bJ, bK int64
	var dl float64
	_, _, _, _, _, _, _, _, _ = bR, bU, bX, cg, cq, cJ, cP, cY, dh
	X = 0
	bL = m.G0
	b = bL - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	bM = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	if l3 == X {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E + 41278
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E + 98896
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, E+98279, b+112)
	a = m.M
c:
	bI = m.G1
	Fn4709(m, bI+41258, 510, bI+1425)
	a = m.M
	B = 0
e:
	m.G0 = b + 192
	return B
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		B = w
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		B = w
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		B = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = w
	goto e
a:
	bF = m.G1
	Fn4709(m, bF+41258, c, bF+1425)
	a = m.M
	w = 0
	goto i
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = m.G36
	bZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[103])))
	if ad != bY {
		goto N
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if P&1 == 0 {
		goto O
	}
	b0 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = b0
d:
	if n != 0 {
		goto P
	}
	c = 512
	goto a
Q:
	if l == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto M
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 31693
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aa+63452, b)
	a = m.M
	c = 512
	goto a
m:
	if l2 != 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	d = D
	goto j
n:
	O = 0
	bN = m.G1
	bO = Fn4877(m, l3, l1+l2<<2, b+176, O, b+172, l2, L, bN+41278, O)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO < O {
		goto Q
	}
	if l2 != 0 {
		d = l
		goto j
	}
	if l != 0 {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C + 41278
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C + 98896
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, C+98279, b+144)
	a = m.M
	goto c
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	goto n
T:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != 0 {
		goto U
	}
	ai = ah
V:
	b9 = m.Env.PyLong_FromLong(m, ai+-1)
	a = m.M
	n = b9
	goto d
N:
	b6 = m.G35
	if ad != b6 {
		goto W
	}
	dl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_add(dl, float64(-1)))
	a = m.M
	n = b7
	goto d
O:
	af = P & 2
	ag = int32(uint32(P) >> 3)
	if ag == 1 {
		goto T
	}
	if ag != 2 {
		goto X
	}
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bJ = dj<<30 | dk
	if af != 0 {
		goto Y
	}
	bK = bJ
Z:
	b1 = m.Env.PyLong_FromLongLong(m, bK+-1)
	a = m.M
	n = b1
	goto d
X:
	b2 = m.G36
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, j, ae)
	a = m.M
	n = b5
	goto d
Y:
	bK = 0 - bJ
	goto Z
W:
	b8 = m.Env.PyNumber_InPlaceSubtract(m, j, ae)
	a = m.M
	n = b8
	goto d
U:
	ai = 0 - ah
	goto V
P:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if F == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	al = Fn4934(m, cb, cc)
	a = m.M
	if !(0 <= al) {
		c = 513
		goto a
	}
	if al != 0 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cd != 0 {
		goto aa
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 43524
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, am+63452, b+16)
	a = m.M
	c = 514
	goto a
g:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		c = u
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		c = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = u
	goto a
b:
	bc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[106])))
	S = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[107])))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c2, S, c3)
	a = m.M
	if z == 0 {
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		i = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bd + 1
	i = z
o:
	c7 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[108])))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bh == 0 {
		goto ac
	}
	c9 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	f = c9
ad:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto ae
	}
	if 1073741823 < I {
		goto p
	}
	bi = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if db == 0 {
		goto af
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G43
	if dc == dd {
		goto ag
	}
	A = f
	t = 0
	bn = b + 180
	bo = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = de
	bp = 0
	J = Fn4697(m, A, bn, bo, bp)
	a = m.M
	if t == bp {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if J != 0 {
		goto ai
	}
	c = 521
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if k != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 66597
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aQ+63452, b+64)
	a = m.M
	c = 517
	goto a
aa:
	an = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, Q, ci)
	a = m.M
	if x == 0 {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		o = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	o = x
r:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ar = Fn4890(m, cm, o)
	a = m.M
	if 0 <= ar {
		goto al
	}
	u = 514
	v = o
	goto g
ak:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto s
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, ap, ck)
	a = m.M
	if cl != 0 {
		goto am
	}
	c = 514
	goto a
s:
	aq = Fn4712(m, Q)
	a = m.M
	if aq != 0 {
		o = aq
		goto r
	}
	c = 514
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
al:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if ar != 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cn == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 43524
		co = m.G15
		cp = *(*int32)(unsafe.Add(a, uint32(co)))
		cq = m.Env.PyErr_Format(m, cp, au+63452, b+32)
		a = m.M
		c = 515
		goto a
	}
	av = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[110])))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cr, R, cs)
	a = m.M
	if y == 0 {
		goto an
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		p = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
	p = y
u:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	az = Fn4890(m, cw, p)
	a = m.M
	if 0 <= az {
		goto ao
	}
	u = 515
	v = p
	goto g
an:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto v
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ax, cu)
	a = m.M
	if cv != 0 {
		goto ap
	}
	c = 515
	goto a
v:
	ay = Fn4712(m, R)
	a = m.M
	if ay != 0 {
		p = ay
		goto u
	}
	c = 515
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if az == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
aq:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cy, b+176, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if g == 0 {
		c = 515
		goto a
	}
	cz = m.G31
	if g == cz {
		goto y
	}
	cA = m.G30
	if g == cA {
		goto y
	}
	cB = m.G5
	if g != cB {
		goto ar
	}
y:
	cC = m.G31
	aH = base.B2i32(g == cC)
as:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if aH != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
at:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	s = m.Env.PyObject_VectorcallMethod(m, cE, b+176, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if s != 0 {
		goto au
	}
	c = 516
	goto a
ar:
	aG = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto as
	}
	u = 515
	v = g
	goto g
au:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cF = m.G5
	if s != cF {
		goto f
	}
	goto b
B:
	cG = m.G5
	if s == cG {
		goto b
	}
	goto f
aj:
	cK = m.G5
	if k == cK {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
av:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	G = m.Env.PyObject_VectorcallMethod(m, cM, b+176, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if G != 0 {
		goto aw
	}
	c = 518
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if q != 0 {
		goto ax
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 32258
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aX+63452, b+80)
	a = m.M
	c = 519
	goto a
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
ay:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	h = m.Env.PyObject_VectorcallMethod(m, cR, b+176, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if h == 0 {
		c = 519
		goto a
	}
	cS = m.G31
	if h == cS {
		goto E
	}
	cT = m.G30
	if h == cT {
		goto E
	}
	cU = m.G5
	if h != cU {
		goto az
	}
E:
	cV = m.G31
	a3 = base.B2i32(h == cV)
aA:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a3 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if r != 0 {
		goto aB
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6 + 32258
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, a6+63452, b+96)
	a = m.M
	c = 520
	goto a
az:
	a2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto aA
	}
	u = 519
	v = h
	goto g
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
aC:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	H = m.Env.PyObject_VectorcallMethod(m, c1, b+176, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if H == 0 {
		c = 520
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
ab:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, be, c5)
	a = m.M
	if c6 != 0 {
		goto aD
	}
	c = 521
	goto a
H:
	bf = Fn4712(m, S)
	a = m.M
	if bf != 0 {
		i = bf
		goto o
	}
	c = 521
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ac:
	da = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	f = da
	goto ad
af:
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA + 48320
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, bA+63452, b+48)
	a = m.M
	W = 521
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		c = W
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = W
	goto a
ae:
	V = 521
	if 1073741823 < I {
		c = V
		goto a
	}
	bz = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = V
	goto a
ag:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	A = T
	t = U
	bn = b + 176
	bo = 3
	goto ah
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		w = bw
		goto i
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	w = by
	goto i
}
func Fn5334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d5 = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 45797
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, P+98279, b)
	a = m.M
e:
	cy = m.G1
	Fn5247(m, cy+45760, 297, cy+910)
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
	Fn5247(m, cu+45760, K, cu+910)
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
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[116])))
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
	cC = Fn5288(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cB+45797)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 45797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, N+98279, b+32)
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[117])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[118])))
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
	aV = Fn5320(m, E, u)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[116])))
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
	Fn5233(m, s)
	a = m.M
	Fn5233(m, s)
	a = m.M
	Fn5233(m, B)
	a = m.M
	Fn5233(m, C)
	a = m.M
	Fn5326(m, W, b+84, b+80, b+76)
	a = m.M
	Fn5322(m, W, b+96, b+92, b+88)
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
	Fn5325(m, W, dZ, d0, d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5323(m, W, d2, d3, d4)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[119])))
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[120])))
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
	dd = m.G64
	y = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = m.G65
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
	Fn5247(m, by+45760, 302, by+910)
	a = m.M
	Fn5322(m, v, b+104, b+100, b+108)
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
	dp = m.G71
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
	dr = Fn5331(m, r, q)
	a = m.M
	az = dr
L:
	if az == 0 {
		D = bH
		goto i
	}
aC:
	bP = m.G1
	Fn5247(m, bP+45760, 302, bP+910)
	a = m.M
	Fn5322(m, v, b+108, b+100, b+104)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
aE:
	dy = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[121])))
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
	Fn5233(m, dU)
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
	Fn5233(m, dV)
	a = m.M
	Fn5325(m, v, o, x, p)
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
	dC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[122])))
	dD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[123])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[124])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[125])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[119])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[126])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[127])))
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
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	dZ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68626
	c7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	a0 = s + 5792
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
	a2 = s + 24710
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, s+98279, b)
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
	Fn5725(m, a9+68619, 49, a9+2436)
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
	Fn5725(m, cC+68619, c, cC+2436)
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
	Fn5725(m, cB+68619, 64, cB+2436)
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
	Fn5725(m, cw+68619, 65, cw+2436)
	a = m.M
	K = 0
	L = n
	goto n
c:
	cv = m.G1
	Fn5725(m, cv+68619, x, cv+2436)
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
	p = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[136])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[137])))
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
	do = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[134])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132])))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[133])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[138])))
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	de = m.G17
	if dd == de {
		t = Y
		goto as
	}
	bb = Fn5786(m, Y, dc)
	a = m.M
	if bb == 0 {
		c = ba
		goto a
	}
	t = bb
as:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[139])))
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
	cP = Fn5771(m, l3, l1+l2<<2, b+96, b+80, l2, ap, cO+68626)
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
	O = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 68626
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 98896
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, P+98279, b+48)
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
	S = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[131])))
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
	a0 = s + 6863
	goto Y
Z:
	a1 = 1
	goto aa
ab:
	a2 = s + 98896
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
	z = Fn5724(m, di, b+100, -2147483647)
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
	Fn5774(m, z, 0)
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
	bl = Fn5731(m, ax)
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
	bp = Fn5731(m, ay)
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
	l = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[135])))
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
	dJ = m.Env.PyErr_Format(m, dI, dG+67404, b+32)
	a = m.M
	goto x
aS:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[140])))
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
	n = Fn5787(m, v, r, bW)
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
	dM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[134])))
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
	b2 = Fn5731(m, aB)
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
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b9, b, ca, Z, aa, ax, cb, ay, cc, o, K, cd, ce, cf, L int32
	var az, k, ab, cg, aA, ch, aB, ci, N, cj, ck, cl, aC, aD, cm, g int32
	var cn, aE, aF, p, co, aG, aH, aI, f, cp, aJ, aK, q, aL, aM, aN int32
	var O, cq, r, aO, cr, P, ac, aP, aQ, aR, aS, z, v, aT, aU, aV int32
	var A, aW, aX, aY, aZ, a0, a1, a2, a3, a4, B, cs, ad, s, ct, a5 int32
	var ae, a6, af, a7, cu, Q, t, u, cv, a8, cw, a9, cx, cy, d, ba int32
	var bb, cz, ag, cA, C, bc, bd, cB, cC, cD, be, ah, bf, c, D, cE int32
	var bg, cF, cG, cH, ai, cI, cJ, bh, cK, cL, bi, cM, R, aj, bj, bk int32
	var bl, bm, E, cN, bn, ak, al, am, cO, cP, an, bo, cQ, ao, cR, cS int32
	var bp, cT, cU, cV, cW, cX, cY, cZ, c0, bq, c1, c2, br, c3, c4, c5 int32
	var c6, c7, c8, bs, c9, da, db, dc, dd, de, ap, bt, bu, df, dg, dh int32
	var di, aq, ar, dj, dk, w, bv, e, bw, bx, by, bz, bA, S, as, bB int32
	var bC, bD, bE, bF, bG, dl, bH, dm, bI, dn, do, dp, bJ, dq, dr, ds int32
	var dt, x, bK, bL, bM, bN, T, bO, du, bP, y, at, au, F, i, bQ int32
	var bR, bS, bT, dv, dw, dx, dy, dz, av, bU, bV, dA, U, V, bW, bX int32
	var bY, l, W, bZ, b0, n, X, b1, b2, b3, b4, b5, h, j, Y, b6 int32
	var b7, b8, G, H int32
	var dB int64
	var dC, dD, I, J float64
	_, _ = cf, cl
	aw = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ca = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == aw {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto d
	}
	if Z == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 53396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, N+98279, b)
	a = m.M
d:
	b8 = m.G1
	Fn6214(m, b8+53315, 383, b8+2050)
	a = m.M
	G = b
	H = 0
g:
	m.G0 = G + 80
	return H
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g != 0 {
		goto Q
	}
	n = 0
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	b5 = m.G1
	Fn6214(m, b5+53315, 385, b5+2050)
	a = m.M
	h = b
	j = 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if Y == 0 {
		G = h
		H = j
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		G = h
		H = j
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 != 0 {
		G = h
		H = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = h
	H = j
	goto g
R:
	cm = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	g = cm
	goto y
S:
	if o == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
l:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cg = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[142])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aB == ab {
		goto R
	}
	ci = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	g = ci
	goto y
w:
	if l2 != 1 {
		goto P
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	k = L
	goto l
x:
	cb = m.G1
	ay = 0
	cc = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, Z, cb+53396, ay)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cc < ay {
		goto S
	}
	if l2 != 0 {
		k = o
		goto l
	}
	if o != 0 {
		k = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 53396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 98896
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, K+98279, b+32)
	a = m.M
	goto d
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	goto x
Q:
	cn = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[143])))
	p = m.Env.X_PyType_Lookup(m, aE, aF)
	a = m.M
	if p == 0 {
		goto V
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		f = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	f = p
z:
	cp = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[144])))
	q = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if q == 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+136))
	if aM != 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	aO = aL
aa:
	cr = m.G43
	if aO == cr {
		goto ab
	}
	z = r
	v = 0
	aT = b + 60
	aU = -2147483648
ac:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	A = Fn6204(m, z, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if v == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if A == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ad = cs
ad:
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	if s == 0 {
		goto ae
	}
	ct = m.G5
	if s != ct {
		goto af
	}
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 != 0 {
		ad = a5
		goto ad
	}
	ae = 0
	Q = ae
	t = ae
	u = ae
ag:
	cv = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[145])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a9 == 0 {
		goto ah
	}
	cx = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	d = cx
ai:
	ba = 0
	if d == ba {
		T = ba
		goto i
	}
	bb = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[147])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if C == 0 {
		goto aj
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = C
al:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G35
	if D != cE {
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G35
	if bg != cF {
		goto an
	}
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cG = m.G31
	if base.F64_ne(dD, dC) != 0 {
		goto b
	}
	e = cG
a:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = Q
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if S == as {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	dl = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[148])))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+64))
	if bI != 0 {
		goto ao
	}
	dn = m.Env.PyObject_Call(m, f, bH, int32(0))
	a = m.M
	x = dn
F:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if x == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		h = b
		j = e
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		h = b
		j = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = b
	j = e
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		n = l
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		n = l
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = l
	goto h
i:
	Fn6185(m, d)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	Fn6185(m, T)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6185(m, du)
	a = m.M
	bP = m.G1
	Fn6214(m, bP+53315, 386, bP+2050)
	a = m.M
	Fn6345(m, B, b+68, b+72, b+76)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == bO {
		V = y
		goto s
	}
	i = Fn6211(m, f, F)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if i == 0 {
		V = y
		goto s
	}
	dv = m.G31
	if i == dv {
		goto J
	}
	dw = m.G30
	if i == dw {
		goto J
	}
	dx = m.G5
	if i != dx {
		goto ap
	}
J:
	dy = m.G31
	av = base.B2i32(i == dy)
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if av < 0 {
		V = y
		goto s
	}
	if av != 0 {
		goto ar
	}
	dA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, dA, y, at, au)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
s:
	Fn6346(m, B, t, Q, u)
	a = m.M
	l = V
	goto f
r:
	l = 0
	goto f
t:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
	e = w
	goto a
u:
	dk = m.G30
	w = dk
	goto t
v:
	dj = m.G31
	if ar == 0 {
		w = dj
		goto t
	}
	goto u
c:
	aq = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq != 0 {
		e = aq
		goto a
	}
	T = c
	goto i
as:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = dh - di
	goto v
V:
	df = m.G4
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	m.Env.PyErr_SetObject(m, dg, aF)
	a = m.M
	goto r
W:
	aI = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, p, g, aE)
	a = m.M
	if aI == 0 {
		goto r
	}
	f = aI
	goto z
n:
	ap = 0
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		l = ap
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		l = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = ap
	goto f
X:
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetObject(m, de, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
Y:
	O = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, q, g, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if O == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = O
	aO = cq
	goto aa
ab:
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto L
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	z = P
	v = ac
	aT = b + 56
	aU = 1
	goto ac
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
av:
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
aw:
	cu = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	t = af
	u = cu
	goto ag
ah:
	cy = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	d = cy
	goto ai
aj:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto M
	}
	cB = m.G11
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, bd, cC)
	a = m.M
	if cD != 0 {
		goto ax
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	T = be
	goto i
M:
	ah = Fn6217(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bf = 0
	if ah == bf {
		T = bf
		goto i
	}
	c = ah
	goto al
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ay:
	cU = m.G17
	if D != cU {
		goto az
	}
	cV = m.G31
	if d == c {
		e = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G17
	if cW != cX {
		goto c
	}
	cY = m.G30
	cZ = m.G31
	c0 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if c0 != 0 {
		goto aA
	}
	bq = cY
aB:
	e = bq
	goto a
b:
	cT = m.G30
	e = cT
	goto a
am:
	cK = m.G36
	if D != cK {
		goto ay
	}
	cL = m.G31
	if d == c {
		e = cL
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G36
	if bi != cM {
		goto aC
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != aj {
		goto aD
	}
	E = int32(uint32(R) >> 3)
aE:
	cN = m.G31
	if E == 0 {
		w = cN
		goto t
	}
	if E == 1 {
		goto as
	}
	bn = E<<2 + 8
	ak = d + bn
	al = E
	am = c + bn
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	an = cO - cP
	if uint32(al) < 2 {
		ar = an
		goto v
	}
	bo = -4
	if an == 0 {
		ak = ak + bo
		al = al + -1
		am = am + bo
		goto aF
	}
	ar = an
	goto v
an:
	cH = m.G36
	if bg != cH {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ai) {
		goto aG
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = m.G31
	if base.F64_ne(I, base.F64_convert_i32_s(cI*(1-ai&3))) != 0 {
		goto b
	}
	e = cJ
	goto a
aG:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto b
	}
	bh = ai & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bh) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aH:
	if bh == 0 {
		goto b
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aC:
	cQ = m.G35
	if bi != cQ {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ao) {
		goto aI
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = m.G31
	if base.F64_ne(J, base.F64_convert_i32_s(cR*(1-ao&3))) != 0 {
		goto b
	}
	e = cS
	goto a
aD:
	bj = 3
	bk = R & bj
	if bk != aj&bj {
		goto u
	}
	bl = 3
	bm = int32(uint32(R) >> (uint(bl) % 32))
	if base.B2i32(bm-int32(uint32(aj)>>(uint(bl)%32)) != 0)&base.B2i32(bk != 1) != 0 {
		goto u
	}
	E = bm
	goto aE
aI:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		goto b
	}
	bp = ao & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aJ
	}
	if 1 < uint32(bp) {
		goto b
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aJ:
	if bp == 0 {
		goto b
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
az:
	c1 = m.G37
	if D != c1 {
		goto aK
	}
	c2 = m.G31
	if d == c {
		e = c2
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G37
	if br != c3 {
		goto aL
	}
	c4 = Fn6411(m, d, c)
	a = m.M
	e = c4
	goto a
aA:
	bq = cZ
	goto aB
aK:
	c7 = m.G38
	if D != c7 {
		goto c
	}
	c8 = m.G31
	if d == c {
		e = c8
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G38
	if bs != c9 {
		goto aM
	}
	da = Fn6413(m, d, c)
	a = m.M
	e = da
	goto a
aL:
	c5 = m.G38
	if br != c5 {
		goto c
	}
	c6 = Fn6412(m, d, c)
	a = m.M
	e = c6
	goto a
aM:
	db = m.G37
	if bs != db {
		goto c
	}
	dc = Fn6414(m, d, c)
	a = m.M
	e = dc
	goto a
ao:
	do = m.G1
	dp = m.Env.Py_EnterRecursiveCall(m, do+15237)
	a = m.M
	if dp != 0 {
		goto N
	}
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, f, bH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bJ != 0 {
		x = bJ
		goto F
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq != 0 {
		goto N
	}
	dr = m.G1
	ds = m.G12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.Env.PyErr_SetString(m, dt, dr+46857)
	a = m.M
N:
	x = 0
	goto F
ar:
	Fn6185(m, y)
	a = m.M
	Fn6185(m, at)
	a = m.M
	Fn6185(m, au)
	a = m.M
	Fn6346(m, B, t, Q, u)
	a = m.M
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		h = b
		j = bW
		goto e
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	h = b
	j = bY
	goto e
ap:
	dz = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	av = dz
	goto aq
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cA, b, aS, U, aT, aj, aU, ak, aV, al, aW, am, cB, cC, an int32
	var aX, ao, aY, ap, aZ, V, cD, cE, cF, aq, cG, cH, a0, a1, ar, as int32
	var cI, at, au, t, u, cJ, cK, cL, cM, a2, cN, B, c, C, cO, D int32
	var cP, cQ, v, a3, a4, a5, a6, cR, cS, w, a7, a8, a9, ba, cT, cU int32
	var x, bb, bc, bd, be, W, cV, cW, bf, cX, av, cY, E, bg, bh, cZ int32
	var c0, c1, bi, p, bj, bk, bl, bm, bn, bo, c2, aw, c3, F, bp, bq int32
	var c4, c5, c6, br, q, ax, bs, bt, bu, c7, r, c8, bv, c9, G, ay int32
	var bw, az, bx, by, bz, bA, H, bB, aA, aB, aC, da, db, aD, bC, dc int32
	var dd, de, df, aE, bD, bE, dg, aF, dh, I, bF, bG, di, dj, dk, bH int32
	var s, dl, bI, bJ, bK, bL, dm, dn, do, dp, y, bM, bN, l, bO, bP int32
	var dq, dr, J, bQ, X, bR, ds, h, dt, bS, du, aG, dv, bT, i, dw int32
	var dx, dy, dz, dA, Y, bU, bV, dB, K, aH, bW, aI, bX, bY, bZ, b0 int32
	var L, b1, aJ, aK, aL, dC, dD, aM, b2, dE, dF, N, b3, dG, dH, O int32
	var b4, Z, b5, b6, dI, aN, dJ, P, b7, b8, dK, dL, dM, b9, f, ca int32
	var cb, cc, cd, dN, dO, dP, dQ, z, ce, cf, cg, ch, dR, aO, dS, Q int32
	var ci, cj, dT, dU, dV, ck, j, k, n, o, g, cl, dW, aP, aQ, aa int32
	var ab, cm, e, d, ac, cn, co, ad, cp, cq, ae, cr, cs, R, af, dX int32
	var dY, dZ, ag, ct, cu, ah, cv, cw, ai, cx, cy, cz, S, T int32
	var d0, d1 int64
	var A float64
	_, _ = cF, dZ
	aR = 0
	cA = m.G0
	b = cA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aS = m.G1
	d0 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == aR {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
		goto w
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 57148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 24710
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+98279, b)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	cz = m.G1
	Fn7465(m, cz+57144, 689, cz+1473)
	a = m.M
	S = 0
	T = b
i:
	m.G0 = T + 96
	return S
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 57148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24710
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+98279, b+32)
	a = m.M
	goto g
ac:
	R = u + 2
	goto e
ad:
	R = u + 3
	goto e
ae:
	R = l2 + as
	goto e
j:
	cN = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[151])))
	if cO == 0 {
		goto k
	}
	D = 696
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[152])))
	v = Fn7447(m, cQ)
	a = m.M
	if v == 0 {
		goto p
	}
	a3 = 0
	a4 = m.Env.PySequence_Contains(m, v, C)
	a = m.M
	if a4 < a3 {
		n = v
		o = D
		g = a3
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if a4 == 1 {
		goto k
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[153])))
	w = Fn7447(m, cS)
	a = m.M
	if w == 0 {
		goto p
	}
	a7 = 0
	a8 = Fn7627(m, C, w)
	a = m.M
	if a8 < a7 {
		n = w
		o = D
		g = a7
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if a8 != 0 {
		goto k
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[154])))
	x = Fn7447(m, cU)
	a = m.M
	if x == 0 {
		goto p
	}
	bb = 0
	bc = Fn7627(m, C, x)
	a = m.M
	if bc < bb {
		n = x
		o = D
		g = bb
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bc != 0 {
		goto k
	}
	W = 0
	cV = m.G23
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Fn7453(m, cW, W, W, W)
	a = m.M
	j = W
	k = D
b:
	n = j
	o = k
	g = 0
d:
	Fn7424(m, n)
	a = m.M
	cl = m.G1
	Fn7465(m, cl+57144, o, cl+1473)
	a = m.M
	if g != 0 {
		goto af
	}
	e = 0
	d = b
a:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ac == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ad == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ae == 0 {
		S = e
		T = d
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		S = e
		T = d
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		S = e
		T = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = e
	T = d
	goto i
C:
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		au = l2
		goto ag
	}
	ar = b + 80 + l2<<2
	as = 0
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cI == 0 {
		goto ae
	}
	at = as + 1
	if a1^at != 3 {
		ar = ar + 4
		as = at
		goto ah
	}
	au = l2 + at
ag:
	if uint32(l2) < 3 {
		goto j
	}
	t = b + 80 + au<<2
	u = au
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cJ == 0 {
		R = u
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cK != 0 {
		goto aj
	}
	R = u + 1
	goto e
Z:
	aq = 0
	cG = m.G1
	cH = Fn7598(m, l3, aT, b+64, aq, b+80, l2, U, cG+57148, aq)
	a = m.M
	if cH < aq {
		goto g
	}
	goto C
w:
	if l2 != 3 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto j
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = 0
	cB = m.G1
	cC = Fn7598(m, l3, aT, b+64, am, b+80, l2, U, cB+57148, am)
	a = m.M
	if cC < am {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto C
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto x
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto y
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cL == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cM == 0 {
		goto ad
	}
	a2 = u + 4
	if a2 != 3 {
		t = t + 16
		u = a2
		goto ai
	}
	goto j
D:
	if 1073741823 < aQ {
		e = aa
		d = ab
		goto a
	}
	cm = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cm
	if cm != 0 {
		e = aa
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = aa
	d = ab
	goto a
p:
	j = 0
	k = D
	goto b
k:
	bf = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[153])))
	cY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cX, av, cY)
	a = m.M
	if E == 0 {
		goto aq
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		p = E
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
	p = E
E:
	bj = 0
	bk = Fn7627(m, C, p)
	a = m.M
	if bj <= bk {
		goto ar
	}
	n = p
	o = 698
	g = bj
	goto d
F:
	j = 0
	k = 698
	goto b
aq:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto as
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bh, c0)
	a = m.M
	if c1 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bi = Fn7466(m, av)
	a = m.M
	if bi == 0 {
		goto F
	}
	p = bi
	goto E
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	if bk == 0 {
		goto at
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		e = c
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	e = c
	d = b
	goto a
at:
	bo = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[155])))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[154])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aw, c3)
	a = m.M
	if F == 0 {
		goto au
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		q = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
	q = F
H:
	ax = 0
	bs = Fn7627(m, C, q)
	a = m.M
	if ax <= bs {
		goto av
	}
	n = q
	o = 700
	g = ax
	goto d
I:
	j = 0
	k = 700
	goto b
au:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aw
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bq, c5)
	a = m.M
	if c6 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	br = Fn7466(m, aw)
	a = m.M
	if br == 0 {
		goto I
	}
	q = br
	goto H
av:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bs == 0 {
		goto ax
	}
	c7 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[156])))
	c8 = m.G5
	if r == c8 {
		goto K
	}
	if r == c {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G36
	if bv != c9 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != ay {
		goto az
	}
	H = int32(uint32(G) >> 3)
aA:
	if H == 0 {
		goto s
	}
	if H == 1 {
		goto aB
	}
	bB = H<<2 + 8
	aA = H
	aB = r + bB
	aC = c + bB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = da - db
	if uint32(aA) < 2 {
		J = aD
		goto L
	}
	bC = -4
	if aD == 0 {
		aA = aA + -1
		aB = aB + bC
		aC = aC + bC
		goto aC
	}
	J = aD
L:
	if J == 0 {
		goto s
	}
	if G&2 != 0 {
		goto aD
	}
	bQ = J
aE:
	X = bQ
t:
	bR = base.B2i32(X < 1)
aF:
	if bR == 0 {
		goto f
	}
s:
	ds = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[157])))
	dt = m.G5
	if h == dt {
		goto M
	}
	if c == h {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G35
	if bS != du {
		goto aG
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(aG) {
		goto aH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_le(A, base.F64_convert_i32_s(dv*(1-aG&3))) != 0 {
		goto c
	}
f:
	ch = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[155])))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[158])))
	dS = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aO, dS)
	a = m.M
	if Q == 0 {
		goto aI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		e = Q
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci + 1
	e = Q
	d = b
	goto a
N:
	j = cg
	k = 702
	goto b
O:
	j = 0
	k = 705
	goto b
aB:
	dq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = dq - dr
	goto L
ax:
	bE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[155])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[158])))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aF, dh)
	a = m.M
	if I == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		s = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	s = I
P:
	dl = m.G5
	if B != dl {
		goto aK
	}
	l = s
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO <= 1073741823 {
		goto aL
	}
	e = l
	d = b
	goto a
Q:
	bD = 0
	if bD <= aE {
		bR = aE
		goto aF
	}
	cg = bD
	goto N
K:
	de = m.Env.PyObject_RichCompare(m, r, c, int32(1))
	a = m.M
	df = Fn7472(m, de)
	a = m.M
	aE = df
	goto Q
ay:
	dc = m.G35
	if bv != dc {
		goto K
	}
	dd = Fn7676(m, r, c)
	a = m.M
	aE = dd
	goto Q
az:
	bw = 3
	az = G & bw
	bx = ay & bw
	if !(uint32(az) <= uint32(bx)) {
		X = -1
		goto t
	}
	if !(uint32(bx) <= uint32(az)) {
		X = 1
		goto t
	}
	by = 3
	bz = int32(uint32(G) >> (uint(by) % 32))
	bA = (bz - int32(uint32(ay)>>(uint(by)%32))) * (1 - az)
	if bA != 0 {
		X = bA
		goto t
	}
	H = bz
	goto aA
aJ:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aM
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bG, dj)
	a = m.M
	if dk == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bH = Fn7466(m, aF)
	a = m.M
	if bH == 0 {
		goto O
	}
	s = bH
	goto P
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bK == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto R
	}
	dm = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, B, c)
	a = m.M
	y = dm
S:
	if y != 0 {
		goto aN
	}
	n = 0
	o = 707
	g = s
	goto d
R:
	if bJ == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if dn != 0 {
		do = Fn7617(m, B, c)
		a = m.M
		y = do
		goto S
	}
aO:
	dp = Fn7618(m, B, c)
	a = m.M
	y = dp
	goto S
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		l = y
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		l = y
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = y
	goto u
aL:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	aP = l
	aQ = bP
	aa = l
	ab = b
	goto D
aD:
	bQ = 0 - J
	goto aE
c:
	b6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[155])))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[159])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aN, dJ)
	a = m.M
	if P == 0 {
		goto aP
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		f = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b7 + 1
	f = P
T:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if cc == 0 {
		goto U
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto U
	}
	dN = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	z = dN
V:
	if z != 0 {
		goto aQ
	}
	n = f
	o = 703
	g = ax
	goto d
W:
	if b5 == 0 {
		goto f
	}
	goto c
l:
	b5 = base.B2i32(Z < 1)
	goto W
v:
	if O == 0 {
		goto c
	}
	if K&2 != 0 {
		goto aR
	}
	b4 = O
aS:
	Z = b4
	goto l
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = dG - dH
	goto v
m:
	b3 = 0
	if N < b3 {
		cg = b3
		goto N
	}
	b5 = N
	goto W
M:
	dE = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	dF = Fn7472(m, dE)
	a = m.M
	N = dF
	goto m
aG:
	dB = m.G36
	if bS != dB {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K != aH {
		goto aU
	}
	L = int32(uint32(K) >> 3)
aV:
	if L == 0 {
		goto c
	}
	if L == 1 {
		goto aT
	}
	b1 = L<<2 + 8
	aJ = L
	aK = c + b1
	aL = h + b1
aW:
	dC = *(*int32)(unsafe.Add(a, uint32(aK)))
	dD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dC - dD
	if uint32(aJ) < 2 {
		O = aM
		goto v
	}
	b2 = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + b2
		aL = aL + b2
		goto aW
	}
	O = aM
	goto v
aH:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto aX
	}
	if base.F64_le(A, float64(0)) == 0 {
		goto f
	}
	goto c
aX:
	bT = aG & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto aY
	}
	if 1 < uint32(bT) {
		goto f
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		goto c
	}
aZ:
	i = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	if i != 0 {
		goto a0
	}
	j = 0
	k = 702
	goto b
aY:
	if bT == 0 {
		goto c
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto aZ
a0:
	dw = m.G31
	if i == dw {
		goto X
	}
	dx = m.G30
	if i == dx {
		goto X
	}
	dy = m.G5
	if i != dy {
		goto a1
	}
X:
	dz = m.G31
	Y = base.B2i32(i == dz)
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		N = Y
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		N = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	N = Y
	goto m
a1:
	dA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Y = dA
	goto a2
aU:
	bW = 3
	aI = K & bW
	bX = aH & bW
	if !(uint32(aI) <= uint32(bX)) {
		Z = -1
		goto l
	}
	if !(uint32(bX) <= uint32(aI)) {
		Z = 1
		goto l
	}
	bY = 3
	bZ = int32(uint32(K) >> (uint(bY) % 32))
	b0 = (bZ - int32(uint32(aH)>>(uint(bY)%32))) * (1 - aI)
	if b0 != 0 {
		Z = b0
		goto l
	}
	L = bZ
	goto aV
aR:
	b4 = 0 - O
	goto aS
Y:
	j = 0
	k = 703
	goto b
aP:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto a3
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, b8, dL)
	a = m.M
	if dM == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	b9 = Fn7466(m, aN)
	a = m.M
	if b9 == 0 {
		goto Y
	}
	f = b9
	goto T
U:
	if cb == 0 {
		goto a4
	}
	dO = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if dO != 0 {
		dP = Fn7617(m, f, c)
		a = m.M
		z = dP
		goto V
	}
a4:
	dQ = Fn7618(m, f, c)
	a = m.M
	z = dQ
	goto V
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		e = z
		d = b
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		e = z
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = z
	d = b
	goto a
aI:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a5
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, cj, dU)
	a = m.M
	if dV == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ck = Fn7466(m, aO)
	a = m.M
	if ck != 0 {
		e = ck
		d = b
		goto a
	}
a6:
	j = 0
	k = 704
	goto b
af:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = g
	aQ = dW
	aa = 0
	ab = b
	goto D
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7482(m, l0)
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
	Fn7662(m)
	a = m.M
	Fn7465(m, dv+23934, h, dv+1473)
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
	ek = m.G20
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
	ep = m.G21
	if cg == ep {
		goto ah
	}
	eq = m.G20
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
	cY = Fn7716(m, cU, cV)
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
	dJ = m.G9
	dK = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	if bi == dJ {
		goto am
	}
	dL = m.G28
	if bi != dL {
		goto an
	}
am:
	dM = Fn7448(m, l, bj)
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
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+30419)
	a = m.M
	h = bc
	goto a
ar:
	bd = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	aK = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[161])))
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
	dE = m.G11
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bf, dF)
	a = m.M
	if dG != 0 {
		goto at
	}
	h = 1039
	goto a
J:
	bg = Fn7466(m, aK)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[161])))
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
	dT = m.G9
	dU = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[162])))
	if br == dT {
		goto av
	}
	dV = m.G28
	if br != dV {
		goto aw
	}
av:
	dW = Fn7448(m, n, bs)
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
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bp, dR)
	a = m.M
	if dS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bq = Fn7466(m, aM)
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
	bC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[163])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[155])))
	aP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[164])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[165])))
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
	d6 = m.G11
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bG, d7)
	a = m.M
	if d8 != 0 {
		goto aH
	}
	h = 1044
	goto a
Q:
	bH = Fn7466(m, aP)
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
	ee = m.G43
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
	g = Fn7449(m, J, bO, bP, bQ)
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
	ef = m.G20
	if bX == ef {
		goto aN
	}
	eg = m.G21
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
	eM = Fn7469(m)
	a = m.M
	if eM != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	eN = m.G1
	eO = m.G25
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, eN+49421, e+32)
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
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = Fn7464(m, ca, en)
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
	ao = eB + 24710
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
	ev = m.G25
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+98363, e)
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
	cr = 24710
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cq + cr
	ey = m.G25
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cq+49421, e+16)
	a = m.M
	i = c
	p = cp
	q = d
	r = a2
	goto b
a2:
	cr = 98896
	goto a3
aW:
	eD = m.G1
	cE = 0
	u = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if u == 0 {
		an = 1
		ao = eD + 98896
		ap = 0
		aq = cE
		goto i
	}
	eE = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		an = 2
		ao = eE + 24710
		ap = u
		aq = cE
		goto i
	}
	eF = m.G1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if S == 0 {
		an = 3
		ao = eF + 24710
		ap = u
		aq = F
		goto i
	}
	eG = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eH = Fn7596(m, eG, 4)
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
		eK = Fn7617(m, ak, a7)
		a = m.M
		al = eK
		goto X
	}
a4:
	eL = Fn7618(m, ak, a7)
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
func Fn8635(m *base.Module, l0 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[166]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[167]))) = E
	N = 0
	if E != 0 {
		goto x
	}
	b = N
	c = 1
a:
	d2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[166])))
	if bS == 0 {
		goto y
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[167])))
	if b^1|base.B2i32(d4 == 0) != 0 {
		L = bS
		goto z
	}
	aj = m.G1
	Fn8647(m, aj+65099, c, aj+2104)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[166])))
	if bT == 0 {
		goto c
	}
	L = bT
z:
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[166]))) = 0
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[166])))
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
	m.Env.PyErr_SetString(m, b1, bZ+97478)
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
	aq = m.Env.PyImport_AddModuleRef(m, ap+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[168]))) = aq
	if aq == 0 {
		b = N
		c = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[169]))) = as
	if as == 0 {
		b = N
		c = 1
		goto a
	}
	at = 0
	O = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[168])))
	b4 = m.Env.PyObject_SetAttrString(m, b2, O+83040, b3)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q + 65104
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q + 50801
	av = d + 48
	b6 = m.Env.PyOS_snprintf(m, av, int32(200), Q+74492, d+au)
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
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[170]))) = ay
	if ay == 0 {
		b = ax
		c = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+98896, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[171]))) = aB
	if aB == 0 {
		b = az
		c = 1
		goto a
	}
	S = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+98896, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172]))) = aD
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+542944+F))))
	aF = b9 & 31
	aG = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aE+543200+U, aF, aG)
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
	I = aJ + 543200 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, I, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[173]))) = aK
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
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[174]))) = aL
	if aL == 0 {
		b = j
		c = l
		goto a
	}
	cd = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, I+94, int32(96))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[175]))) = aM
	if aM == 0 {
		b = j
		c = l
		goto a
	}
	ce = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, I+190, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[176]))) = aN
	if aN == 0 {
		b = j
		c = l
		goto a
	}
	W = 120
H:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+843524+W)))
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177]))) = aP
	if aP == 0 {
		b = j
		c = l
		goto a
	}
	cj = m.G1
	aQ = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[178]))) = aQ
	if aQ == 0 {
		b = j
		c = l
		goto a
	}
	ck = m.G1
	aR = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[179]))) = aR
	if aR == 0 {
		b = j
		c = l
		goto a
	}
	cl = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	aS = 1
	z = m.Env.PyTuple_Pack(m, aS, d)
	a = m.M
	if z == 0 {
		goto I
	}
	aT = m.G1
	aU = Fn8636(m, 0, aT+748576, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[180]))) = aU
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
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
	*(*int32)(unsafe.Add(a, uint32(cb+843524+F+120))) = H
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[181])))
	if cr == 0 {
		goto L
	}
	X = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[182])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[183])))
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
	cx = m.Env.PyDict_GetItemString(m, Y, cw+65104)
	a = m.M
	if cx != 0 {
		goto M
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[166])))
	cz = m.Env.PyDict_SetItemString(m, Y, aY+65104, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
M:
	k = m.G1
	Z = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187]))) = k + 843892
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188]))) = k + 843872
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189]))) = k + 843852
	cA = Fn8637(m)
	a = m.M
	if cA < 0 {
		goto d
	}
	cB = Fn8638(m)
	a = m.M
	if cB < 0 {
		goto d
	}
	cC = Fn8639(m)
	a = m.M
	if cC < 0 {
		goto d
	}
	r = 1
	cD = Fn8640(m)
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
	ec = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ee
	s = Fn8641(m, d+48, 6)
	a = m.M
	if s == 0 {
		b = r
		c = 27
		goto a
	}
	ab = 0
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[167])))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[193])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[195])))
	o = Fn8642(m, cI, d+48, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 37
		goto a
	}
	a3 = 37
	cJ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[194])))
	t = Fn8643(m, o, a4)
	a = m.M
	if t == 0 {
		g = o
		e = a3
		f = ab
		goto b
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[167])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[198])))
	i = Fn8642(m, cP, d+48, 2)
	a = m.M
	if i == 0 {
		b = 1
		c = 38
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[197])))
	J = 38
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[196])))
	u = Fn8643(m, i, bb)
	a = m.M
	if u == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[167])))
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
	v = Fn8643(m, i, ba)
	a = m.M
	if v == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[167])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200])))
	cZ = m.Env.PyDict_SetItem(m, cW, cX, cY)
	a = m.M
	if !(0 <= cZ) {
		b = 1
		c = 40
		goto a
	}
	ae = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	c3 = m.Env.PyDict_SetItem(m, c0, c1, c2)
	a = m.M
	if !(0 <= c3) {
		b = 1
		c = 41
		goto a
	}
	af = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[167])))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[203])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	c7 = m.Env.PyDict_SetItem(m, c4, c5, c6)
	a = m.M
	if !(0 <= c7) {
		b = 1
		c = 42
		goto a
	}
	ag = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[205])))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[178])))
	db = m.Env.PyDict_SetItem(m, c8, c9, da)
	a = m.M
	if !(0 <= db) {
		b = 1
		c = 45
		goto a
	}
	A = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	p = Fn8644(m, A+748512, dc, dd, de, df)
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
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[167])))
	di = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[206])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	n = Fn8644(m, B+748528, dk, dl, dm, dn)
	a = m.M
	if n == 0 {
		b = 1
		c = 59
		goto a
	}
	do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dp = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
P:
	bn = 0
	bo = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[167])))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[192])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[211])))
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	h = Fn8644(m, C+748544, dt, du, dv, dw)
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[213])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[201])))
	bs = Fn8645(m, dB)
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
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = dD + 4926
	bt = 0
	bu = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[211])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[214])))
	q = Fn8644(m, D+748560, dH, dI, dJ, dK)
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
	dM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[167])))
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[191])))
	w = Fn8645(m, dQ)
	a = m.M
	if w == 0 {
		b = 1
		c = 113
		goto a
	}
	bB = 0
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[167])))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[190])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[191])))
	x = Fn8645(m, dV)
	a = m.M
	if x == 0 {
		b = 1
		c = 114
		goto a
	}
	bF = 0
	bG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[167])))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[215])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[167])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[216])))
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
	m.Env.PyErr_SetString(m, d9, d7+65099)
	a = m.M
	goto c
A:
	bW = 0
	goto B
}
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 14206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, E+98279, b)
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
	Fn8843(m, cu+14185, 115, cu+1735)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 14206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, V+98279, b+32)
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
	as = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[220])))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		F = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[220])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[221])))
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
	Fn8843(m, b3+14185, N, b3+1735)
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
	cD = Fn8889(m, l3, aL, b+64, an, b+96, l2, D, cC+14206, an)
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
	cy = Fn8889(m, l3, aL, b+64, ah, b+96, l2, D, cx+14206, ah)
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
	cW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	at = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[223])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[224])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[225])))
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
	c6 = m.G9
	c7 = m.G1
	if bi == c6 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[226])))
	c8 = m.G28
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
	m.Env.PyErr_SetString(m, df, dd+42035)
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[224])))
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
	c9 = m.G21
	if bp == c9 {
		goto T
	}
	da = m.G20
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
	dj = m.G21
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
	do = Fn8922(m)
	a = m.M
	J = do
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	g = aF
	goto k
aK:
	dl = m.G20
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
	dr = Fn8924(m, g, b+132, b+136)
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
	Fn8923(m, g)
	a = m.M
	l = e
	n = f
	o = bK
	goto i
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 98896
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+98279, b+16)
	a = m.M
b:
	cv = m.G1
	Fn9448(m, cv+83831, 135, cv+741)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[229])))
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
	Fn9448(m, cm+83831, g, cm+741)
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
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[228])))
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
	cA = Fn9537(m, l3, l1+l2<<2, b+80, aj, b+76, l2, ah, cz+84124, aj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 98896
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, V+98279, b+48)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[228])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[229])))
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
	j = Fn9539(m, v, al, al)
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
	cV = m.G17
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
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[237])))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[238])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[239])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[229])))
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
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn9455(m, an)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[240])))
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
	dc = m.G31
	if l == dc {
		goto C
	}
	dd = m.G30
	if l == dd {
		goto C
	}
	de = m.G5
	if l != de {
		goto ay
	}
C:
	df = m.G31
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
	dg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[237])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[238])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[241])))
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
	di = m.G11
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
	bm = Fn9455(m, ap)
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
	dq = m.G43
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
	aa = Fn9439(m, H, bv, bw, bx)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[230])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[231])))
	if bH < 1 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dv != 16 {
		goto J
	}
	bI = m.G1
	bJ = bH + -1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[231]))) = bJ
	I = *(*int32)(unsafe.Add(a, uint32(bI+850100+bJ<<2)+1668))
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
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	s = Fn9568(m, dz, dy+5335, dA, w, dB, dC, dD)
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
	dH = m.G25
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+51657)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[242])))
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
	dK = Fn9464(m, s, dJ, b+80)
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
	Fn9448(m, bU+29086, bT, bU+741)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[243])))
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
	E = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[244])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[245])))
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
	dY = m.G17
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, cc+24481, b)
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
